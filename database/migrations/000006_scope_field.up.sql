-- 业务单据关联项目/批次 + 现场交付模块

ALTER TABLE purchase_orders
  ADD COLUMN project_id CHAR(36) NULL AFTER correlation_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_po_project (project_id),
  ADD INDEX idx_po_batch (batch_id);

ALTER TABLE production_orders
  ADD COLUMN project_id CHAR(36) NULL AFTER correlation_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_prod_project (project_id),
  ADD INDEX idx_prod_batch (batch_id);

ALTER TABLE quality_inspections
  ADD COLUMN project_id CHAR(36) NULL AFTER correlation_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_qi_project (project_id),
  ADD INDEX idx_qi_batch (batch_id);

ALTER TABLE shipments
  ADD COLUMN project_id CHAR(36) NULL AFTER correlation_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_ship_project (project_id),
  ADD INDEX idx_ship_batch (batch_id);

ALTER TABLE invoices
  ADD COLUMN project_id CHAR(36) NULL AFTER correlation_id,
  ADD COLUMN batch_id CHAR(36) NULL AFTER project_id,
  ADD INDEX idx_inv_project (project_id),
  ADD INDEX idx_inv_batch (batch_id);

CREATE TABLE field_documents (
  id CHAR(36) PRIMARY KEY,
  module_type VARCHAR(30) NOT NULL,
  doc_no VARCHAR(50) NOT NULL,
  project_id CHAR(36) NULL,
  batch_id CHAR(36) NULL,
  correlation_id CHAR(36) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  ext_data JSON NULL,
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  UNIQUE KEY uk_field_doc_no (doc_no),
  INDEX idx_field_module (module_type),
  INDEX idx_field_project (project_id),
  INDEX idx_field_batch (batch_id),
  INDEX idx_field_corr (correlation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE outbound_orders (
  id CHAR(36) PRIMARY KEY,
  doc_no VARCHAR(50) NOT NULL,
  project_id CHAR(36) NULL,
  batch_id CHAR(36) NULL,
  correlation_id CHAR(36) NOT NULL,
  material_id CHAR(36) NOT NULL,
  warehouse_id CHAR(36) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  lot_no VARCHAR(50) NOT NULL,
  shipment_id CHAR(36) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  UNIQUE KEY uk_outbound_doc_no (doc_no),
  INDEX idx_ob_project (project_id),
  INDEX idx_ob_batch (batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
