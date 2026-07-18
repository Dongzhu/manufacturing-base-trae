-- 交叉节点增强：采购拆分子单、库存调拨、流水项目隔离

ALTER TABLE purchase_orders
  ADD COLUMN parent_order_id CHAR(36) NULL AFTER id,
  ADD INDEX idx_po_parent (parent_order_id);

ALTER TABLE inventory_transactions
  ADD COLUMN project_id VARCHAR(20) NULL AFTER reference_no,
  ADD COLUMN batch_id VARCHAR(20) NULL AFTER project_id,
  ADD INDEX idx_inv_tx_project (project_id),
  ADD INDEX idx_inv_tx_batch (batch_id);

CREATE TABLE IF NOT EXISTS transfer_orders (
  id CHAR(36) PRIMARY KEY,
  transfer_no VARCHAR(50) NOT NULL,
  from_project_id VARCHAR(20) NOT NULL,
  to_project_id VARCHAR(20) NOT NULL,
  material_id CHAR(36) NOT NULL,
  warehouse_id CHAR(36) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  lot_no VARCHAR(50) NOT NULL DEFAULT '',
  status VARCHAR(20) NOT NULL DEFAULT 'completed',
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_transfer_no (transfer_no),
  INDEX idx_transfer_from (from_project_id),
  INDEX idx_transfer_to (to_project_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
