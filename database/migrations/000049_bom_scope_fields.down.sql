-- 回滚 BOM scope 字段

ALTER TABLE boms
  DROP INDEX idx_boms_batch,
  DROP INDEX idx_boms_correlation,
  DROP COLUMN batch_id,
  DROP COLUMN correlation_id;
