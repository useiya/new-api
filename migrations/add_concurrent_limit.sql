-- ==========================================
-- 用户级并发控制功能 - 数据库迁移
-- 创建时间: 2026-06-22
-- 描述: 添加 Token 和 User 表的并发控制字段
-- ==========================================

-- Step 1: Token 表添加并发限制字段
ALTER TABLE tokens
ADD COLUMN max_concurrent_requests INT DEFAULT NULL
COMMENT '最大并发请求数，NULL 表示不限制，0 表示禁用';

-- Step 2: User 表添加并发限制字段（可选，作为默认值）
ALTER TABLE users
ADD COLUMN max_concurrent_requests INT DEFAULT NULL
COMMENT '用户默认最大并发请求数，NULL 表示不限制';

-- Step 3: 添加索引（如果需要）
-- CREATE INDEX idx_tokens_concurrent ON tokens(max_concurrent_requests);

-- ==========================================
-- 回滚脚本（如需回滚，执行以下语句）
-- ==========================================
-- ALTER TABLE tokens DROP COLUMN max_concurrent_requests;
-- ALTER TABLE users DROP COLUMN max_concurrent_requests;
