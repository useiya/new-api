-- ==========================================
-- 渠道级并发控制 - 数据库迁移
-- 创建时间: 2026-06-28
-- 描述: 添加 Channel 表的并发控制字段
-- ==========================================

-- Channel 表添加并发限制字段
ALTER TABLE channels
ADD COLUMN max_concurrent_requests INT DEFAULT NULL;

-- 添加索引（可选，用于查询优化）
-- CREATE INDEX idx_channels_concurrent ON channels(max_concurrent_requests);

-- ==========================================
-- 回滚脚本（如需回滚，执行以下语句）
-- ==========================================
-- ALTER TABLE channels DROP COLUMN max_concurrent_requests;
