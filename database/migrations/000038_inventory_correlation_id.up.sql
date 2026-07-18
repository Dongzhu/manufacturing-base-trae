-- 为 inventory_transactions 与其他历史缺失的表补充 correlation_id 列
-- 用于跨节点工作上下文一致性 (与 query.ApplyScope 兼容)
-- 使用存储过程安全添加列和索引（兼容 MariaDB）

-- 添加 correlation_id 列（如果不存在）
SET @dbname = DATABASE();
SET @tablename = 'inventory_transactions';
SET @columnname = 'correlation_id';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (column_name = @columnname)
  ) > 0,
  'SELECT 1',
  'ALTER TABLE `inventory_transactions` ADD COLUMN `correlation_id` VARCHAR(36) NULL AFTER `project_id`'
));
PREPARE alterIfNotExists FROM @preparedStatement;
EXECUTE alterIfNotExists;
DEALLOCATE PREPARE alterIfNotExists;

-- 添加索引（如果不存在）
SET @indexname = 'idx_inv_tx_correlation';
SET @preparedStatement = (SELECT IF(
  (
    SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS
    WHERE
      (table_schema = @dbname)
      AND (table_name = @tablename)
      AND (index_name = @indexname)
  ) > 0,
  'SELECT 1',
  'CREATE INDEX `idx_inv_tx_correlation` ON `inventory_transactions` (`correlation_id`)'
));
PREPARE addIndexIfNotExists FROM @preparedStatement;
EXECUTE addIndexIfNotExists;
DEALLOCATE PREPARE addIndexIfNotExists;
