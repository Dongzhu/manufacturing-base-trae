-- Migration 000047: v1.7.3-correction-phase2
-- 目的: 为 projects 表添加/修正 parent_project_id 字段(父子项目关系)
-- 背景: 000008 已添加 parent_project_id CHAR(36)，000022 已将其改为 VARCHAR(20)
--       此迁移确保列存在且类型正确，并补齐索引
-- Fixed: 使用 IF NOT EXISTS 避免重复添加列错误

-- 安全地添加 parent_project_id 列（如果不存在）
-- 注意：000008 已添加此列，000022 已修改类型为 VARCHAR(20)，这里仅做防御性处理
SET @dbname = DATABASE();
SET @tablename = 'projects';
SET @columnname = 'parent_project_id';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (column_name = @columnname)
  ) > 0,
  'SELECT 1',
  'ALTER TABLE projects ADD COLUMN parent_project_id VARCHAR(20) NULL AFTER root_correlation_id'
));
PREPARE alterIfNotExists FROM @preparedStatement;
EXECUTE alterIfNotExists;
DEALLOCATE PREPARE alterIfNotExists;

-- 确保列类型为 VARCHAR(20)
ALTER TABLE projects MODIFY COLUMN parent_project_id VARCHAR(20) NULL;

-- 添加索引（如果不存在）
SET @indexname = 'idx_projects_parent_project';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (index_name = @indexname)
  ) > 0,
  'SELECT 1',
  'ALTER TABLE projects ADD INDEX idx_projects_parent_project (parent_project_id)'
));
PREPARE addIndexIfNotExists FROM @preparedStatement;
EXECUTE addIndexIfNotExists;
DEALLOCATE PREPARE addIndexIfNotExists;

-- 同时为 batch_lineage_events 补齐 target_batch_id 索引(后端已有但 DB 缺索引)
SET @tablename2 = 'batch_lineage_events';
SET @indexname2 = 'idx_batch_lineage_target';
SET @preparedStatement2 = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename2)
      AND (index_name = @indexname2)
  ) > 0,
  'SELECT 1',
  'ALTER TABLE batch_lineage_events ADD INDEX idx_batch_lineage_target (target_batch_id)'
));
PREPARE addIndexIfNotExists2 FROM @preparedStatement2;
EXECUTE addIndexIfNotExists2;
DEALLOCATE PREPARE addIndexIfNotExists2;

-- 为 batch_lineage_events 添加 batch_id 索引
SET @indexname3 = 'idx_batch_lineage_batch';
SET @preparedStatement3 = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename2)
      AND (index_name = @indexname3)
  ) > 0,
  'SELECT 1',
  'ALTER TABLE batch_lineage_events ADD INDEX idx_batch_lineage_batch (batch_id)'
));
PREPARE addIndexIfNotExists3 FROM @preparedStatement3;
EXECUTE addIndexIfNotExists3;
DEALLOCATE PREPARE addIndexIfNotExists3;
