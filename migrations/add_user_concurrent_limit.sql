-- ==========================================
-- 用户级并发控制 - 数据库迁移
-- 创建时间: 2026-06-22
-- 描述: 添加 User 表的并发控制字段
-- ==========================================

-- User 表添加并发限制字段
ALTER TABLE users
ADD COLUMN max_concurrent_requests INT DEFAULT NULL
COMMENT '用户级最大并发请求数，NULL 表示不限制，0 表示禁用';

-- 添加索引（可选，用于查询优化）
-- CREATE INDEX idx_users_concurrent ON users(max_concurrent_requests);

-- ==========================================
-- 回滚脚本（如需回滚，执行以下语句）
-- ==========================================
-- ALTER TABLE users DROP COLUMN max_concurrent_requests;
