ALTER TABLE sales_orders
  DROP INDEX idx_so_batch,
  DROP INDEX idx_so_project,
  DROP COLUMN batch_id,
  DROP COLUMN project_id;
