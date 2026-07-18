-- 为 BOM 表添加批次和追溯链字段，使其与项目/批次/追溯链体系完全对齐
-- 与生产工单(production_orders)、质检单(quality_inspections)等模块保持一致的scope三字段设计

ALTER TABLE boms
  ADD COLUMN batch_id VARCHAR(20) NULL AFTER project_id,
  ADD COLUMN correlation_id VARCHAR(36) NULL AFTER batch_id,
  ADD INDEX idx_boms_batch (batch_id),
  ADD INDEX idx_boms_correlation (correlation_id);

-- 为已存在的BOM回填correlation_id（使用project_id关联项目的root_correlation_id）
UPDATE boms b
JOIN projects p ON b.project_id = p.id
SET b.correlation_id = p.root_correlation_id
WHERE b.project_id IS NOT NULL AND b.correlation_id IS NULL;
