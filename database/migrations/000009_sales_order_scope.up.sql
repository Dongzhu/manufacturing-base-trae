ALTER TABLE sales_orders
  ADD COLUMN project_id CHAR(36) NULL AFTER customer_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_so_project (project_id),
  ADD INDEX idx_so_batch (batch_id);
