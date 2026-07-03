-- MySQL schema check and idempotent fix for new-api upgrades
--
-- Usage:
--   mysql -h127.0.0.1 -P3306 -uroot -p new_api < docs/installation/mysql-schema-check-fix.sql
--
-- Scope:
--   - Fixes missing columns observed when old databases run newer images, including:
--     users.max_concurrent_requests, users.group_id, tokens max fields,
--     channel retry/reliability fields, quota_data dimensions, subscription flags,
--     logs.upstream_request_id.
--   - Creates newer support tables if missing: system_instances, system_tasks,
--     system_task_locks, geo_ip_country_ranges, casbin_rule, authz_roles.
--   - Migrates legacy users.`group` values into users.group_id.
--
-- Safety:
--   - This script only creates missing tables/columns/indexes and updates users with
--     empty group_id. It does not drop tables/columns.
--   - Back up the database before running in production.

USE new_api;

SELECT
  DATABASE() AS current_database,
  VERSION() AS mysql_version,
  @@global.time_zone AS global_time_zone,
  @@session.time_zone AS session_time_zone,
  NOW() AS current_time;

-- ============================================================
-- 1. Pre-check
-- ============================================================

SELECT
  e.table_name,
  CASE WHEN t.table_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name
  UNION ALL SELECT 'user_groups'
  UNION ALL SELECT 'channels'
  UNION ALL SELECT 'tokens'
  UNION ALL SELECT 'logs'
  UNION ALL SELECT 'quota_data'
  UNION ALL SELECT 'subscription_plans'
  UNION ALL SELECT 'user_subscriptions'
  UNION ALL SELECT 'system_instances'
  UNION ALL SELECT 'system_tasks'
  UNION ALL SELECT 'system_task_locks'
  UNION ALL SELECT 'geo_ip_country_ranges'
  UNION ALL SELECT 'casbin_rule'
  UNION ALL SELECT 'authz_roles'
) e
LEFT JOIN information_schema.tables t
  ON t.table_schema = DATABASE()
 AND t.table_name = e.table_name
ORDER BY e.table_name;

SELECT
  e.table_name,
  e.column_name,
  CASE WHEN c.column_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name, 'group' AS column_name
  UNION ALL SELECT 'users', 'group_id'
  UNION ALL SELECT 'users', 'max_concurrent_requests'
  UNION ALL SELECT 'tokens', 'max_channel_attempts'
  UNION ALL SELECT 'tokens', 'max_concurrent_requests'
  UNION ALL SELECT 'channels', 'last_no_usage_time'
  UNION ALL SELECT 'channels', 'max_concurrent_requests'
  UNION ALL SELECT 'channels', 'no_usage_count'
  UNION ALL SELECT 'channels', 'reliability_score'
  UNION ALL SELECT 'channels', 'retry_delay_ms'
  UNION ALL SELECT 'channels', 'retry_times'
  UNION ALL SELECT 'logs', 'upstream_request_id'
  UNION ALL SELECT 'quota_data', 'channel_id'
  UNION ALL SELECT 'quota_data', 'node_name'
  UNION ALL SELECT 'quota_data', 'token_id'
  UNION ALL SELECT 'quota_data', 'use_group'
  UNION ALL SELECT 'subscription_plans', 'allow_balance_pay'
  UNION ALL SELECT 'subscription_plans', 'allow_wallet_overflow'
  UNION ALL SELECT 'subscription_plans', 'downgrade_group'
  UNION ALL SELECT 'subscription_plans', 'waffo_pancake_product_id'
  UNION ALL SELECT 'user_subscriptions', 'allow_wallet_overflow'
  UNION ALL SELECT 'user_subscriptions', 'downgrade_group'
) e
LEFT JOIN information_schema.columns c
  ON c.table_schema = DATABASE()
 AND c.table_name = e.table_name
 AND c.column_name = e.column_name
ORDER BY e.table_name, e.column_name;

SELECT
  e.table_name,
  e.index_name,
  CASE WHEN s.index_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name, 'idx_users_group_id' AS index_name
  UNION ALL SELECT 'user_groups', 'idx_user_groups_name'
) e
LEFT JOIN information_schema.statistics s
  ON s.table_schema = DATABASE()
 AND s.table_name = e.table_name
 AND s.index_name = e.index_name
GROUP BY e.table_name, e.index_name, s.index_name
ORDER BY e.table_name, e.index_name;

-- ============================================================
-- 2. Idempotent fix helpers
-- ============================================================

DELIMITER $$

DROP PROCEDURE IF EXISTS add_column_if_missing $$
CREATE PROCEDURE add_column_if_missing(
  IN p_table_name VARCHAR(128),
  IN p_column_name VARCHAR(128),
  IN p_column_definition TEXT
)
BEGIN
  DECLARE col_exists INT DEFAULT 0;
  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = p_table_name
    AND column_name = p_column_name;

  IF col_exists = 0 THEN
    SET @ddl = CONCAT('ALTER TABLE `', REPLACE(p_table_name, '`', '``'), '` ADD COLUMN ', p_column_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END $$

DROP PROCEDURE IF EXISTS add_index_if_missing $$
CREATE PROCEDURE add_index_if_missing(
  IN p_table_name VARCHAR(128),
  IN p_index_name VARCHAR(128),
  IN p_index_definition TEXT
)
BEGIN
  DECLARE idx_exists INT DEFAULT 0;
  SELECT COUNT(*) INTO idx_exists
  FROM information_schema.statistics
  WHERE table_schema = DATABASE()
    AND table_name = p_table_name
    AND index_name = p_index_name;

  IF idx_exists = 0 THEN
    SET @ddl = CONCAT('ALTER TABLE `', REPLACE(p_table_name, '`', '``'), '` ADD ', p_index_definition);
    PREPARE stmt FROM @ddl;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
  END IF;
END $$

DROP PROCEDURE IF EXISTS fix_new_api_schema $$
CREATE PROCEDURE fix_new_api_schema()
BEGIN
  DECLARE users_table_exists INT DEFAULT 0;

  SELECT COUNT(*) INTO users_table_exists
  FROM information_schema.tables
  WHERE table_schema = DATABASE()
    AND table_name = 'users';

  IF users_table_exists = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'users table does not exist';
  END IF;

  CREATE TABLE IF NOT EXISTS user_groups (
    id INT NOT NULL AUTO_INCREMENT,
    name VARCHAR(64) NOT NULL,
    ratio DECIMAL(10,4) NOT NULL DEFAULT 1.0000,
    status INT NOT NULL DEFAULT 1,
    remark VARCHAR(255),
    created_at BIGINT,
    updated_at BIGINT,
    PRIMARY KEY (id),
    UNIQUE KEY idx_user_groups_name (name)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS system_instances (
    node_name VARCHAR(128) NOT NULL,
    info TEXT,
    started_at BIGINT DEFAULT NULL,
    last_seen_at BIGINT DEFAULT NULL,
    created_at BIGINT DEFAULT NULL,
    updated_at BIGINT DEFAULT NULL,
    PRIMARY KEY (node_name),
    KEY idx_system_instances_started_at (started_at),
    KEY idx_system_instances_last_seen_at (last_seen_at),
    KEY idx_system_instances_created_at (created_at),
    KEY idx_system_instances_updated_at (updated_at)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS system_tasks (
    id BIGINT NOT NULL AUTO_INCREMENT,
    task_id VARCHAR(64) DEFAULT NULL,
    type VARCHAR(64) DEFAULT NULL,
    status VARCHAR(32) DEFAULT NULL,
    active_key VARCHAR(64) DEFAULT NULL,
    payload TEXT,
    state TEXT,
    result TEXT,
    error TEXT,
    locked_by VARCHAR(128) DEFAULT NULL,
    created_at BIGINT DEFAULT NULL,
    updated_at BIGINT DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY idx_system_tasks_task_id (task_id),
    UNIQUE KEY idx_system_tasks_active_key (active_key),
    KEY idx_system_tasks_locked_by (locked_by),
    KEY idx_system_tasks_created_at (created_at),
    KEY idx_system_tasks_updated_at (updated_at),
    KEY idx_system_tasks_type (type),
    KEY idx_system_tasks_status (status)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS system_task_locks (
    type VARCHAR(64) NOT NULL,
    task_id VARCHAR(64) DEFAULT NULL,
    locked_by VARCHAR(128) DEFAULT NULL,
    locked_until BIGINT DEFAULT NULL,
    updated_at BIGINT DEFAULT NULL,
    PRIMARY KEY (type),
    KEY idx_system_task_locks_task_id (task_id),
    KEY idx_system_task_locks_locked_by (locked_by),
    KEY idx_system_task_locks_locked_until (locked_until),
    KEY idx_system_task_locks_updated_at (updated_at)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS geo_ip_country_ranges (
    id BIGINT NOT NULL AUTO_INCREMENT,
    ip_version BIGINT DEFAULT NULL,
    start_key VARCHAR(32) DEFAULT NULL,
    end_key VARCHAR(32) DEFAULT NULL,
    prefix_len BIGINT DEFAULT NULL,
    c_id_r VARCHAR(64) DEFAULT NULL,
    country_code VARCHAR(2) DEFAULT NULL,
    created_at BIGINT DEFAULT NULL,
    updated_at BIGINT DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY idx_geo_ip_country_ranges_c_id_r (c_id_r),
    KEY idx_geo_ip_country_ranges_start_key (start_key),
    KEY idx_geo_ip_country_ranges_end_key (end_key),
    KEY idx_geo_ip_country_ranges_prefix_len (prefix_len),
    KEY idx_geo_ip_country_ranges_country_code (country_code),
    KEY idx_geoip_lookup (ip_version, start_key, end_key),
    KEY idx_geo_ip_country_ranges_ip_version (ip_version)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS casbin_rule (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ptype VARCHAR(100) DEFAULT NULL,
    v0 VARCHAR(100) DEFAULT NULL,
    v1 VARCHAR(100) DEFAULT NULL,
    v2 VARCHAR(100) DEFAULT NULL,
    v3 VARCHAR(100) DEFAULT NULL,
    v4 VARCHAR(100) DEFAULT NULL,
    v5 VARCHAR(100) DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY idx_casbin_rule_unique (ptype, v0, v1, v2, v3, v4, v5),
    KEY idx_casbin_rule (ptype, v0, v1, v2, v3, v4, v5)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CREATE TABLE IF NOT EXISTS authz_roles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `key` VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    built_in TINYINT(1) DEFAULT NULL,
    enabled TINYINT(1) DEFAULT NULL,
    sort BIGINT DEFAULT NULL,
    created_at BIGINT DEFAULT NULL,
    updated_at BIGINT DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY idx_authz_roles_key (`key`)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  CALL add_column_if_missing('users', 'group_id', '`group_id` INT NULL DEFAULT 0');
  CALL add_column_if_missing('users', 'max_concurrent_requests', '`max_concurrent_requests` BIGINT NULL DEFAULT NULL');

  CALL add_column_if_missing('tokens', 'max_channel_attempts', '`max_channel_attempts` BIGINT NULL DEFAULT NULL');
  CALL add_column_if_missing('tokens', 'max_concurrent_requests', '`max_concurrent_requests` BIGINT NULL DEFAULT NULL');

  CALL add_column_if_missing('channels', 'last_no_usage_time', '`last_no_usage_time` BIGINT NULL DEFAULT 0');
  CALL add_column_if_missing('channels', 'max_concurrent_requests', '`max_concurrent_requests` BIGINT NULL DEFAULT NULL');
  CALL add_column_if_missing('channels', 'no_usage_count', '`no_usage_count` BIGINT NULL DEFAULT 0');
  CALL add_column_if_missing('channels', 'reliability_score', '`reliability_score` DOUBLE NULL DEFAULT 1');
  CALL add_column_if_missing('channels', 'retry_delay_ms', '`retry_delay_ms` BIGINT NULL DEFAULT 1000');
  CALL add_column_if_missing('channels', 'retry_times', '`retry_times` BIGINT NULL DEFAULT 1');

  CALL add_column_if_missing('logs', 'upstream_request_id', '`upstream_request_id` VARCHAR(128) NULL DEFAULT NULL');

  CALL add_column_if_missing('quota_data', 'channel_id', '`channel_id` BIGINT NULL DEFAULT 0');
  CALL add_column_if_missing('quota_data', 'node_name', '`node_name` VARCHAR(64) NULL DEFAULT NULL');
  CALL add_column_if_missing('quota_data', 'token_id', '`token_id` BIGINT NULL DEFAULT 0');
  CALL add_column_if_missing('quota_data', 'use_group', '`use_group` VARCHAR(64) NULL DEFAULT NULL');

  CALL add_column_if_missing('subscription_plans', 'allow_balance_pay', '`allow_balance_pay` TINYINT(1) NULL DEFAULT NULL');
  CALL add_column_if_missing('subscription_plans', 'allow_wallet_overflow', '`allow_wallet_overflow` TINYINT(1) NULL DEFAULT NULL');
  CALL add_column_if_missing('subscription_plans', 'downgrade_group', '`downgrade_group` VARCHAR(64) NULL DEFAULT NULL');
  CALL add_column_if_missing('subscription_plans', 'waffo_pancake_product_id', '`waffo_pancake_product_id` VARCHAR(128) NULL DEFAULT NULL');

  CALL add_column_if_missing('user_subscriptions', 'allow_wallet_overflow', '`allow_wallet_overflow` TINYINT(1) NULL DEFAULT NULL');
  CALL add_column_if_missing('user_subscriptions', 'downgrade_group', '`downgrade_group` VARCHAR(64) NULL DEFAULT NULL');

  CALL add_index_if_missing('users', 'idx_users_group_id', 'INDEX idx_users_group_id (`group_id`)');
  CALL add_index_if_missing('user_groups', 'idx_user_groups_name', 'UNIQUE INDEX idx_user_groups_name (`name`)');

  INSERT IGNORE INTO user_groups (name, ratio, status, remark, created_at, updated_at)
  SELECT DISTINCT
    COALESCE(NULLIF(TRIM(`group`), ''), 'default') AS name,
    1.0000,
    1,
    CONCAT('自动创建自旧分组: ', COALESCE(NULLIF(TRIM(`group`), ''), 'default')),
    UNIX_TIMESTAMP(),
    UNIX_TIMESTAMP()
  FROM users;

  UPDATE users u
  JOIN user_groups g
    ON g.name = COALESCE(NULLIF(TRIM(u.`group`), ''), 'default')
  SET u.group_id = g.id,
      u.`group` = g.name
  WHERE u.group_id IS NULL OR u.group_id = 0;
END $$

CALL fix_new_api_schema() $$

DROP PROCEDURE IF EXISTS fix_new_api_schema $$
DROP PROCEDURE IF EXISTS add_index_if_missing $$
DROP PROCEDURE IF EXISTS add_column_if_missing $$

DELIMITER ;

-- ============================================================
-- 3. Final verification
-- ============================================================

SELECT
  e.table_name,
  CASE WHEN t.table_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name
  UNION ALL SELECT 'user_groups'
  UNION ALL SELECT 'channels'
  UNION ALL SELECT 'tokens'
  UNION ALL SELECT 'logs'
  UNION ALL SELECT 'quota_data'
  UNION ALL SELECT 'subscription_plans'
  UNION ALL SELECT 'user_subscriptions'
  UNION ALL SELECT 'system_instances'
  UNION ALL SELECT 'system_tasks'
  UNION ALL SELECT 'system_task_locks'
  UNION ALL SELECT 'geo_ip_country_ranges'
  UNION ALL SELECT 'casbin_rule'
  UNION ALL SELECT 'authz_roles'
) e
LEFT JOIN information_schema.tables t
  ON t.table_schema = DATABASE()
 AND t.table_name = e.table_name
ORDER BY e.table_name;

SELECT
  e.table_name,
  e.column_name,
  CASE WHEN c.column_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name, 'group' AS column_name
  UNION ALL SELECT 'users', 'group_id'
  UNION ALL SELECT 'users', 'max_concurrent_requests'
  UNION ALL SELECT 'tokens', 'max_channel_attempts'
  UNION ALL SELECT 'tokens', 'max_concurrent_requests'
  UNION ALL SELECT 'channels', 'last_no_usage_time'
  UNION ALL SELECT 'channels', 'max_concurrent_requests'
  UNION ALL SELECT 'channels', 'no_usage_count'
  UNION ALL SELECT 'channels', 'reliability_score'
  UNION ALL SELECT 'channels', 'retry_delay_ms'
  UNION ALL SELECT 'channels', 'retry_times'
  UNION ALL SELECT 'logs', 'upstream_request_id'
  UNION ALL SELECT 'quota_data', 'channel_id'
  UNION ALL SELECT 'quota_data', 'node_name'
  UNION ALL SELECT 'quota_data', 'token_id'
  UNION ALL SELECT 'quota_data', 'use_group'
  UNION ALL SELECT 'subscription_plans', 'allow_balance_pay'
  UNION ALL SELECT 'subscription_plans', 'allow_wallet_overflow'
  UNION ALL SELECT 'subscription_plans', 'downgrade_group'
  UNION ALL SELECT 'subscription_plans', 'waffo_pancake_product_id'
  UNION ALL SELECT 'user_subscriptions', 'allow_wallet_overflow'
  UNION ALL SELECT 'user_subscriptions', 'downgrade_group'
) e
LEFT JOIN information_schema.columns c
  ON c.table_schema = DATABASE()
 AND c.table_name = e.table_name
 AND c.column_name = e.column_name
ORDER BY e.table_name, e.column_name;

SELECT COUNT(*) AS users_missing_group_id
FROM users
WHERE group_id IS NULL OR group_id = 0;
