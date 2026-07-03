-- MySQL user group_id migration check and fix for new-api
--
-- Usage:
--   mysql -h127.0.0.1 -P3306 -uroot -p new_api < docs/installation/mysql-group-id-migration-check-fix.sql
--
-- This script is idempotent for MySQL 8.x:
--   1. Prints current schema state.
--   2. Creates/mends user_groups and users.group_id only when missing.
--   3. Migrates users.group -> users.group_id.
--   4. Prints final verification.
--
-- Always back up the database before running migration scripts in production.

USE new_api;

SELECT
  DATABASE() AS current_database,
  VERSION() AS mysql_version,
  @@global.time_zone AS global_time_zone,
  @@session.time_zone AS session_time_zone,
  NOW() AS current_time;

-- ============================================================
-- 1. Pre-check: tables, columns, indexes, and unmigrated users
-- ============================================================

SELECT
  e.table_name,
  CASE WHEN t.table_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name
  UNION ALL SELECT 'user_groups'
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
  UNION ALL SELECT 'user_groups', 'id'
  UNION ALL SELECT 'user_groups', 'name'
  UNION ALL SELECT 'user_groups', 'ratio'
  UNION ALL SELECT 'user_groups', 'status'
  UNION ALL SELECT 'user_groups', 'remark'
  UNION ALL SELECT 'user_groups', 'created_at'
  UNION ALL SELECT 'user_groups', 'updated_at'
) e
LEFT JOIN information_schema.columns c
  ON c.table_schema = DATABASE()
 AND c.table_name = e.table_name
 AND c.column_name = e.column_name
ORDER BY e.table_name, e.column_name;

SELECT
  'idx_users_group_id' AS index_name,
  CASE WHEN COUNT(*) > 0 THEN 'OK' ELSE 'MISSING' END AS status
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'users'
  AND index_name = 'idx_users_group_id';

-- ============================================================
-- 2. Idempotent fix
-- ============================================================

DELIMITER $$

DROP PROCEDURE IF EXISTS fix_user_group_id_migration $$

CREATE PROCEDURE fix_user_group_id_migration()
BEGIN
  DECLARE users_table_exists INT DEFAULT 0;
  DECLARE user_groups_table_exists INT DEFAULT 0;
  DECLARE col_exists INT DEFAULT 0;
  DECLARE idx_exists INT DEFAULT 0;

  SELECT COUNT(*) INTO users_table_exists
  FROM information_schema.tables
  WHERE table_schema = DATABASE()
    AND table_name = 'users';

  IF users_table_exists = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'users table does not exist';
  END IF;

  SELECT COUNT(*) INTO user_groups_table_exists
  FROM information_schema.tables
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups';

  IF user_groups_table_exists = 0 THEN
    CREATE TABLE user_groups (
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
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'name';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN name VARCHAR(64) NOT NULL;
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'ratio';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN ratio DECIMAL(10,4) NOT NULL DEFAULT 1.0000;
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'status';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN status INT NOT NULL DEFAULT 1;
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'remark';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN remark VARCHAR(255);
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'created_at';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN created_at BIGINT;
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND column_name = 'updated_at';
  IF col_exists = 0 THEN
    ALTER TABLE user_groups ADD COLUMN updated_at BIGINT;
  END IF;

  SELECT COUNT(*) INTO idx_exists
  FROM information_schema.statistics
  WHERE table_schema = DATABASE()
    AND table_name = 'user_groups'
    AND index_name = 'idx_user_groups_name';
  IF idx_exists = 0 THEN
    ALTER TABLE user_groups ADD UNIQUE INDEX idx_user_groups_name (name);
  END IF;

  SELECT COUNT(*) INTO col_exists
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'users'
    AND column_name = 'group_id';
  IF col_exists = 0 THEN
    ALTER TABLE users ADD COLUMN group_id INT NULL DEFAULT 0;
  END IF;

  SELECT COUNT(*) INTO idx_exists
  FROM information_schema.statistics
  WHERE table_schema = DATABASE()
    AND table_name = 'users'
    AND index_name = 'idx_users_group_id';
  IF idx_exists = 0 THEN
    CREATE INDEX idx_users_group_id ON users (group_id);
  END IF;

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

CALL fix_user_group_id_migration() $$

DROP PROCEDURE IF EXISTS fix_user_group_id_migration $$

DELIMITER ;

-- ============================================================
-- 3. Final verification
-- ============================================================

SELECT
  e.table_name,
  e.column_name,
  CASE WHEN c.column_name IS NULL THEN 'MISSING' ELSE 'OK' END AS status
FROM (
  SELECT 'users' AS table_name, 'group' AS column_name
  UNION ALL SELECT 'users', 'group_id'
  UNION ALL SELECT 'user_groups', 'id'
  UNION ALL SELECT 'user_groups', 'name'
  UNION ALL SELECT 'user_groups', 'ratio'
  UNION ALL SELECT 'user_groups', 'status'
  UNION ALL SELECT 'user_groups', 'remark'
  UNION ALL SELECT 'user_groups', 'created_at'
  UNION ALL SELECT 'user_groups', 'updated_at'
) e
LEFT JOIN information_schema.columns c
  ON c.table_schema = DATABASE()
 AND c.table_name = e.table_name
 AND c.column_name = e.column_name
ORDER BY e.table_name, e.column_name;

SELECT
  'idx_users_group_id' AS index_name,
  CASE WHEN COUNT(*) > 0 THEN 'OK' ELSE 'MISSING' END AS status
FROM information_schema.statistics
WHERE table_schema = DATABASE()
  AND table_name = 'users'
  AND index_name = 'idx_users_group_id';

SELECT COUNT(*) AS users_total FROM users;

SELECT COUNT(*) AS users_missing_group_id
FROM users
WHERE group_id IS NULL OR group_id = 0;

SELECT
  g.id,
  g.name,
  COUNT(u.id) AS users_count
FROM user_groups g
LEFT JOIN users u ON u.group_id = g.id
GROUP BY g.id, g.name
ORDER BY g.id;
