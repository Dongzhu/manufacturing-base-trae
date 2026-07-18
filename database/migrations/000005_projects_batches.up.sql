-- Phase 2: 项目 / 批次容器与全链路隔离 (MySQL 8)

CREATE TABLE projects (
  id CHAR(36) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  customer_id CHAR(36) NULL,
  customer_name VARCHAR(200) NULL,
  flow_line_id VARCHAR(30) NOT NULL DEFAULT 'standard',
  status VARCHAR(20) NOT NULL DEFAULT 'planning',
  current_stage VARCHAR(30) NULL,
  root_correlation_id CHAR(36) NOT NULL,
  remark TEXT NULL,
  ext_attrs JSON NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_projects_status (status),
  INDEX idx_projects_customer (customer_id),
  INDEX idx_projects_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE goods_batches (
  id CHAR(36) PRIMARY KEY,
  lot_no VARCHAR(50) NOT NULL,
  project_id CHAR(36) NOT NULL,
  material_id CHAR(36) NULL,
  material_name VARCHAR(200) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL DEFAULT 0,
  unit VARCHAR(20) DEFAULT 'pcs',
  flow_line_id VARCHAR(30) NOT NULL DEFAULT 'standard',
  lifecycle VARCHAR(20) NOT NULL DEFAULT 'active',
  current_stage VARCHAR(30) NOT NULL DEFAULT 'procurement',
  correlation_id CHAR(36) NOT NULL,
  parent_batch_id CHAR(36) NULL,
  merged_from JSON NULL,
  remark TEXT NULL,
  ext_attrs JSON NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  UNIQUE KEY uk_batch_lot_project (project_id, lot_no),
  INDEX idx_batches_project (project_id),
  INDEX idx_batches_parent (parent_batch_id),
  INDEX idx_batches_correlation (correlation_id),
  INDEX idx_batches_lifecycle (lifecycle),
  CONSTRAINT fk_batch_project FOREIGN KEY (project_id) REFERENCES projects(id),
  CONSTRAINT fk_batch_parent FOREIGN KEY (parent_batch_id) REFERENCES goods_batches(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE batch_lineage_events (
  id CHAR(36) PRIMARY KEY,
  event_type VARCHAR(30) NOT NULL,
  source_batch_ids JSON NOT NULL,
  target_batch_id CHAR(36) NULL,
  project_id CHAR(36) NOT NULL,
  quantity DECIMAL(12,3) NULL,
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_lineage_project (project_id),
  INDEX idx_lineage_target (target_batch_id),
  CONSTRAINT fk_lineage_project FOREIGN KEY (project_id) REFERENCES projects(id),
  CONSTRAINT fk_lineage_target FOREIGN KEY (target_batch_id) REFERENCES goods_batches(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
