-- 回滚: 删除 correlation_id 列与索引

DROP INDEX IF EXISTS `idx_inv_tx_correlation` ON `inventory_transactions`;
ALTER TABLE `inventory_transactions` DROP COLUMN IF EXISTS `correlation_id`;
