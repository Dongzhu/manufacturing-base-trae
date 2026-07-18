-- Phase 1B: 生产 / 质量 / 仓储 (MySQL 8)

CREATE TABLE products (
  id CHAR(36) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  spec VARCHAR(200) NULL,
  unit VARCHAR(20) DEFAULT 'pcs',
  category VARCHAR(50) NULL,
  ext_attrs JSON NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_products_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE boms (
  id CHAR(36) PRIMARY KEY,
  product_id CHAR(36) NOT NULL,
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  is_active TINYINT(1) DEFAULT 0,
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_bom_product_version (product_id, version),
  CONSTRAINT fk_bom_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE bom_items (
  id CHAR(36) PRIMARY KEY,
  bom_id CHAR(36) NOT NULL,
  material_id CHAR(36) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  unit VARCHAR(20) DEFAULT 'pcs',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_bom_item_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
  CONSTRAINT fk_bom_item_material FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE production_orders (
  id CHAR(36) PRIMARY KEY,
  order_no VARCHAR(50) NOT NULL UNIQUE,
  product_id CHAR(36) NOT NULL,
  bom_id CHAR(36) NULL,
  correlation_id CHAR(36) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'planned',
  planned_qty INT NOT NULL DEFAULT 1,
  actual_qty INT DEFAULT 0,
  start_date DATETIME(3) NULL,
  end_date DATETIME(3) NULL,
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_production_orders_status (status),
  INDEX idx_production_orders_product (product_id),
  INDEX idx_production_orders_deleted (deleted_at),
  CONSTRAINT fk_po_product FOREIGN KEY (product_id) REFERENCES products(id),
  CONSTRAINT fk_po_bom FOREIGN KEY (bom_id) REFERENCES boms(id),
  CONSTRAINT fk_po_created FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE work_reports (
  id CHAR(36) PRIMARY KEY,
  order_id CHAR(36) NOT NULL,
  operation_seq INT DEFAULT 1,
  qty INT NOT NULL,
  remark TEXT NULL,
  reported_by CHAR(36) NULL,
  reported_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_wr_order FOREIGN KEY (order_id) REFERENCES production_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_wr_reporter FOREIGN KEY (reported_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE quality_templates (
  id CHAR(36) PRIMARY KEY,
  template_code VARCHAR(50) NOT NULL UNIQUE,
  template_name VARCHAR(100) NOT NULL,
  template_type VARCHAR(20) NOT NULL,
  schema_definition JSON NOT NULL,
  is_default TINYINT(1) DEFAULT 0,
  version INT DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE quality_inspections (
  id CHAR(36) PRIMARY KEY,
  inspection_no VARCHAR(50) NOT NULL UNIQUE,
  template_id CHAR(36) NULL,
  inspection_type VARCHAR(20) NOT NULL,
  source_type VARCHAR(30) NOT NULL,
  source_id CHAR(36) NOT NULL,
  correlation_id CHAR(36) NULL,
  result VARCHAR(20) DEFAULT 'pending',
  measurements JSON NULL,
  defect_count INT DEFAULT 0,
  inspector_id CHAR(36) NULL,
  inspection_date DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  report_generated TINYINT(1) DEFAULT 0,
  report_url TEXT NULL,
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_qi_source (source_type, source_id),
  INDEX idx_qi_type (inspection_type),
  CONSTRAINT fk_qi_template FOREIGN KEY (template_id) REFERENCES quality_templates(id),
  CONSTRAINT fk_qi_inspector FOREIGN KEY (inspector_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE warehouses (
  id CHAR(36) PRIMARY KEY,
  code VARCHAR(20) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  type VARCHAR(20) NOT NULL DEFAULT 'raw',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE inventory (
  id CHAR(36) PRIMARY KEY,
  material_id CHAR(36) NOT NULL,
  warehouse_id CHAR(36) NOT NULL,
  lot_no VARCHAR(50) NOT NULL DEFAULT '',
  quantity DECIMAL(12,3) NOT NULL DEFAULT 0,
  reserved_qty DECIMAL(12,3) NOT NULL DEFAULT 0,
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_inventory (material_id, warehouse_id, lot_no),
  INDEX idx_inventory_material (material_id),
  INDEX idx_inventory_warehouse (warehouse_id),
  CONSTRAINT fk_inv_material FOREIGN KEY (material_id) REFERENCES materials(id),
  CONSTRAINT fk_inv_warehouse FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE inventory_transactions (
  id CHAR(36) PRIMARY KEY,
  transaction_no VARCHAR(50) NOT NULL UNIQUE,
  material_id CHAR(36) NOT NULL,
  warehouse_id CHAR(36) NOT NULL,
  lot_no VARCHAR(50) NOT NULL DEFAULT '',
  transaction_type VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  before_qty DECIMAL(12,3) NULL,
  after_qty DECIMAL(12,3) NULL,
  source_type VARCHAR(30) NULL,
  source_id CHAR(36) NULL,
  reference_no VARCHAR(50) NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_it_material FOREIGN KEY (material_id) REFERENCES materials(id),
  CONSTRAINT fk_it_warehouse FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
  CONSTRAINT fk_it_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
