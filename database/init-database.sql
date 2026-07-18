-- MySQL Database Initialization Script for Manufacturing System
-- Admin credentials: admin / admin123

SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DROP DATABASE IF EXISTS manufacturing;
CREATE DATABASE manufacturing CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE manufacturing;

-- System / RBAC Tables
CREATE TABLE organizations (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_organizations_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE users (
  id VARCHAR(20) PRIMARY KEY,
  org_id VARCHAR(20) NULL,
  username VARCHAR(50) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  display_name VARCHAR(100) NOT NULL,
  email VARCHAR(100) NULL,
  is_active TINYINT(1) DEFAULT 1,
  last_login_at DATETIME(3) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_users_org (org_id),
  INDEX idx_users_deleted (deleted_at),
  CONSTRAINT fk_users_org FOREIGN KEY (org_id) REFERENCES organizations(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE roles (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  description TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE permissions (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(100) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  module VARCHAR(50) NOT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE role_permissions (
  role_id VARCHAR(20) NOT NULL,
  permission_id VARCHAR(20) NOT NULL,
  PRIMARY KEY (role_id, permission_id),
  CONSTRAINT fk_rp_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
  CONSTRAINT fk_rp_perm FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE user_roles (
  user_id VARCHAR(20) NOT NULL,
  role_id VARCHAR(20) NOT NULL,
  PRIMARY KEY (user_id, role_id),
  CONSTRAINT fk_ur_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_ur_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE audit_logs (
  id VARCHAR(20) PRIMARY KEY,
  user_id VARCHAR(20) NULL,
  action VARCHAR(50) NOT NULL,
  resource_type VARCHAR(50) NOT NULL,
  resource_id VARCHAR(20) NULL,
  before_data JSON NULL,
  after_data JSON NULL,
  ip VARCHAR(45) NULL,
  user_agent TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_audit_logs_user (user_id),
  INDEX idx_audit_logs_resource (resource_type, resource_id),
  CONSTRAINT fk_audit_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Master Data Tables
CREATE TABLE suppliers (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  contact_name VARCHAR(100) NULL,
  contact_phone VARCHAR(50) NULL,
  contact_email VARCHAR(100) NULL,
  address TEXT NULL,
  rating DECIMAL(3,1) DEFAULT 0,
  status VARCHAR(20) DEFAULT 'active',
  ext_attrs JSON NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_suppliers_name (name),
  INDEX idx_suppliers_status (status),
  INDEX idx_suppliers_deleted (deleted_at),
  CONSTRAINT fk_suppliers_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE materials (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  spec VARCHAR(200) NULL,
  unit VARCHAR(20) NOT NULL DEFAULT 'pcs',
  category VARCHAR(50) NULL,
  safety_stock DECIMAL(12,3) DEFAULT 0,
  ext_attrs JSON NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_materials_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Purchase Tables
CREATE TABLE purchase_orders (
  id VARCHAR(20) PRIMARY KEY,
  order_no VARCHAR(50) NOT NULL UNIQUE,
  supplier_id VARCHAR(20) NOT NULL,
  correlation_id VARCHAR(36) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  order_date DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  expected_date DATE NULL,
  total_amount DECIMAL(15,2) DEFAULT 0,
  currency VARCHAR(3) DEFAULT 'CNY',
  remark TEXT NULL,
  ext_attrs JSON NULL,
  created_by VARCHAR(20) NULL,
  approved_by VARCHAR(20) NULL,
  approved_at DATETIME(3) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_po_supplier (supplier_id),
  INDEX idx_po_status (status),
  INDEX idx_po_correlation (correlation_id),
  INDEX idx_po_order_date (order_date),
  INDEX idx_po_deleted (deleted_at),
  INDEX idx_po_project (project_id),
  INDEX idx_po_batch (batch_id),
  CONSTRAINT fk_po_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
  CONSTRAINT fk_po_created_by FOREIGN KEY (created_by) REFERENCES users(id),
  CONSTRAINT fk_po_approved_by FOREIGN KEY (approved_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE purchase_order_items (
  id VARCHAR(20) PRIMARY KEY,
  order_id VARCHAR(20) NOT NULL,
  material_id VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  unit_price DECIMAL(15,2) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  lot_no VARCHAR(50) NULL,
  expected_date DATE NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_poi_order (order_id),
  CONSTRAINT fk_poi_order FOREIGN KEY (order_id) REFERENCES purchase_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_poi_material FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Traceability
CREATE TABLE traceability_events (
  id VARCHAR(20) PRIMARY KEY,
  event_id VARCHAR(20) NOT NULL,
  event_type VARCHAR(80) NOT NULL,
  aggregate_type VARCHAR(50) NOT NULL,
  aggregate_id VARCHAR(20) NOT NULL,
  correlation_id VARCHAR(36) NULL,
  causation_id VARCHAR(20) NULL,
  event_data JSON NOT NULL,
  metadata JSON NULL,
  user_id VARCHAR(20) NULL,
  source_ip VARCHAR(45) NULL,
  user_agent TEXT NULL,
  occurred_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_trace_agg (aggregate_type, aggregate_id),
  INDEX idx_trace_corr (correlation_id),
  INDEX idx_trace_time (occurred_at),
  CONSTRAINT fk_trace_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Templates
CREATE TABLE custom_templates (
  id VARCHAR(20) PRIMARY KEY,
  template_code VARCHAR(50) NOT NULL UNIQUE,
  template_name VARCHAR(100) NOT NULL,
  entity_type VARCHAR(50) NOT NULL,
  template_type VARCHAR(20) NOT NULL,
  content TEXT NOT NULL,
  data_mapping JSON NULL,
  version INT DEFAULT 1,
  is_default TINYINT(1) DEFAULT 0,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Production Tables
CREATE TABLE products (
  id VARCHAR(20) PRIMARY KEY,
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
  id VARCHAR(20) PRIMARY KEY,
  product_id VARCHAR(20) NOT NULL,
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  is_active TINYINT(1) DEFAULT 0,
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_bom_product_version (product_id, version),
  CONSTRAINT fk_bom_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE bom_items (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  material_id VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  unit VARCHAR(20) DEFAULT 'pcs',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_bom_item_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
  CONSTRAINT fk_bom_item_material FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE production_orders (
  id VARCHAR(20) PRIMARY KEY,
  order_no VARCHAR(50) NOT NULL UNIQUE,
  product_id VARCHAR(20) NOT NULL,
  bom_id VARCHAR(20) NULL,
  correlation_id VARCHAR(36) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'planned',
  planned_qty INT NOT NULL DEFAULT 1,
  actual_qty INT DEFAULT 0,
  start_date DATETIME(3) NULL,
  end_date DATETIME(3) NULL,
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_production_orders_status (status),
  INDEX idx_production_orders_product (product_id),
  INDEX idx_production_orders_deleted (deleted_at),
  INDEX idx_prod_project (project_id),
  INDEX idx_prod_batch (batch_id),
  CONSTRAINT fk_po_product FOREIGN KEY (product_id) REFERENCES products(id),
  CONSTRAINT fk_po_bom FOREIGN KEY (bom_id) REFERENCES boms(id),
  CONSTRAINT fk_po_created FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE work_reports (
  id VARCHAR(20) PRIMARY KEY,
  order_id VARCHAR(20) NOT NULL,
  operation_seq INT DEFAULT 1,
  qty INT NOT NULL,
  remark TEXT NULL,
  reported_by VARCHAR(20) NULL,
  reported_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_wr_order FOREIGN KEY (order_id) REFERENCES production_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_wr_reporter FOREIGN KEY (reported_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Quality Tables
CREATE TABLE quality_templates (
  id VARCHAR(20) PRIMARY KEY,
  template_code VARCHAR(50) NOT NULL UNIQUE,
  template_name VARCHAR(100) NOT NULL,
  template_type VARCHAR(20) NOT NULL,
  description TEXT NULL COMMENT '模板描述/用途说明',
  category VARCHAR(50) NOT NULL DEFAULT 'custom' COMMENT '分类: preset(预置)/custom(自定义)',
  schema_definition JSON NOT NULL,
  layout_config JSON NULL COMMENT '拖放布局配置(JSON): 组件树/栅格/样式',
  html_template LONGTEXT NULL COMMENT 'HTML源码模板(支持HTML标签/元素/内联样式)',
  is_default TINYINT(1) DEFAULT 0,
  is_preset TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否系统预置模板(预置模板不可删除)',
  is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '启用状态(0=停用/1=启用)',
  tags VARCHAR(255) NULL COMMENT '标签(逗号分隔): 如 电子,机加工,焊接',
  version INT DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_quality_templates_category (category),
  INDEX idx_quality_templates_is_preset (is_preset),
  INDEX idx_quality_templates_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE quality_inspections (
  id VARCHAR(20) PRIMARY KEY,
  inspection_no VARCHAR(50) NOT NULL UNIQUE,
  template_id VARCHAR(20) NULL,
  inspection_type VARCHAR(20) NOT NULL,
  source_type VARCHAR(30) NOT NULL,
  source_id VARCHAR(20) NOT NULL,
  correlation_id VARCHAR(36) NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  result VARCHAR(20) DEFAULT 'pending',
  measurements JSON NULL,
  defect_count INT DEFAULT 0,
  inspector_id VARCHAR(20) NULL,
  inspection_date DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  report_generated TINYINT(1) DEFAULT 0,
  report_url TEXT NULL,
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_qi_source (source_type, source_id),
  INDEX idx_qi_type (inspection_type),
  INDEX idx_qi_project (project_id),
  INDEX idx_qi_batch (batch_id),
  CONSTRAINT fk_qi_template FOREIGN KEY (template_id) REFERENCES quality_templates(id),
  CONSTRAINT fk_qi_inspector FOREIGN KEY (inspector_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Warehouse Tables
CREATE TABLE warehouses (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(20) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  type VARCHAR(20) NOT NULL DEFAULT 'raw',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE inventory (
  id VARCHAR(20) PRIMARY KEY,
  material_id VARCHAR(20) NOT NULL,
  warehouse_id VARCHAR(20) NOT NULL,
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
  id VARCHAR(20) PRIMARY KEY,
  transaction_no VARCHAR(50) NOT NULL UNIQUE,
  material_id VARCHAR(20) NOT NULL,
  warehouse_id VARCHAR(20) NOT NULL,
  lot_no VARCHAR(50) NOT NULL DEFAULT '',
  transaction_type VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  before_qty DECIMAL(12,3) NULL,
  after_qty DECIMAL(12,3) NULL,
  source_type VARCHAR(30) NULL,
  source_id VARCHAR(20) NULL,
  reference_no VARCHAR(50) NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_it_material FOREIGN KEY (material_id) REFERENCES materials(id),
  CONSTRAINT fk_it_warehouse FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
  CONSTRAINT fk_it_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Sales/Logistics/Finance Tables
CREATE TABLE customers (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  contact_name VARCHAR(100) NULL,
  contact_phone VARCHAR(50) NULL,
  address TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sales_orders (
  id VARCHAR(20) PRIMARY KEY,
  order_no VARCHAR(50) NOT NULL UNIQUE,
  customer_id VARCHAR(20) NOT NULL,
  correlation_id VARCHAR(36) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  total_amount DECIMAL(15,2) DEFAULT 0,
  currency VARCHAR(3) DEFAULT 'CNY',
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_so_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_so_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sales_order_items (
  id VARCHAR(20) PRIMARY KEY,
  order_id VARCHAR(20) NOT NULL,
  product_id VARCHAR(20) NOT NULL,
  quantity INT NOT NULL,
  unit_price DECIMAL(15,2) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  CONSTRAINT fk_soi_order FOREIGN KEY (order_id) REFERENCES sales_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_soi_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE shipments (
  id VARCHAR(20) PRIMARY KEY,
  shipment_no VARCHAR(50) NOT NULL UNIQUE,
  sales_order_id VARCHAR(20) NULL,
  correlation_id VARCHAR(36) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  carrier VARCHAR(100) NULL,
  tracking_no VARCHAR(100) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'created',
  shipping_date DATETIME(3) NULL,
  estimated_arrival DATE NULL,
  actual_arrival DATETIME(3) NULL,
  delivery_proof_url TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_shipments_status (status),
  INDEX idx_shipments_tracking (tracking_no),
  INDEX idx_ship_project (project_id),
  INDEX idx_ship_batch (batch_id),
  CONSTRAINT fk_ship_so FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id),
  CONSTRAINT fk_ship_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE shipment_tracks (
  id VARCHAR(20) PRIMARY KEY,
  shipment_id VARCHAR(20) NOT NULL,
  status VARCHAR(50) NOT NULL,
  location VARCHAR(200) NULL,
  description TEXT NULL,
  tracked_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_st_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE delivery_confirmations (
  id VARCHAR(20) PRIMARY KEY,
  shipment_id VARCHAR(20) NOT NULL,
  signer_name VARCHAR(100) NULL,
  signed_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_dc_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE invoices (
  id VARCHAR(20) PRIMARY KEY,
  invoice_no VARCHAR(50) NOT NULL UNIQUE,
  invoice_type VARCHAR(20) NOT NULL DEFAULT 'sales',
  reference_type VARCHAR(30) NOT NULL,
  reference_id VARCHAR(20) NOT NULL,
  correlation_id VARCHAR(36) NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  customer_id VARCHAR(20) NULL,
  total_amount DECIMAL(15,2) NOT NULL,
  tax_amount DECIMAL(15,2) DEFAULT 0,
  currency VARCHAR(3) DEFAULT 'CNY',
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  issue_date DATE NULL,
  due_date DATE NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_inv_project (project_id),
  INDEX idx_inv_batch (batch_id),
  CONSTRAINT fk_inv_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_inv_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payments (
  id VARCHAR(20) PRIMARY KEY,
  payment_no VARCHAR(50) NOT NULL UNIQUE,
  invoice_id VARCHAR(20) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  payment_method VARCHAR(30) DEFAULT 'bank_transfer',
  paid_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_pay_invoice FOREIGN KEY (invoice_id) REFERENCES invoices(id),
  CONSTRAINT fk_pay_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Documents/DataIO
CREATE TABLE document_files (
  id VARCHAR(20) PRIMARY KEY,
  file_no VARCHAR(50) NOT NULL UNIQUE,
  original_name VARCHAR(255) NOT NULL,
  storage_path VARCHAR(500) NOT NULL,
  mime_type VARCHAR(100) NOT NULL,
  file_size BIGINT NOT NULL DEFAULT 0,
  checksum VARCHAR(64) NULL,
  entity_type VARCHAR(50) NOT NULL,
  entity_id VARCHAR(20) NOT NULL,
  file_category VARCHAR(30) NOT NULL DEFAULT 'attachment',
  is_backup TINYINT(1) DEFAULT 1,
  uploaded_by VARCHAR(20) NULL,
  metadata JSON NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_doc_entity (entity_type, entity_id),
  INDEX idx_doc_category (file_category),
  CONSTRAINT fk_doc_user FOREIGN KEY (uploaded_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE data_operations (
  id VARCHAR(20) PRIMARY KEY,
  operation_no VARCHAR(50) NOT NULL UNIQUE,
  operation_type VARCHAR(20) NOT NULL,
  entity_type VARCHAR(50) NOT NULL,
  file_name VARCHAR(255) NULL,
  total_rows INT DEFAULT 0,
  success_rows INT DEFAULT 0,
  failed_rows INT DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  error_log JSON NULL,
  result_file_id VARCHAR(20) NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  completed_at DATETIME(3) NULL,
  INDEX idx_data_ops_entity (entity_type, operation_type),
  INDEX idx_data_ops_status (status),
  CONSTRAINT fk_data_ops_user FOREIGN KEY (created_by) REFERENCES users(id),
  CONSTRAINT fk_data_ops_file FOREIGN KEY (result_file_id) REFERENCES document_files(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE template_field_mappings (
  id VARCHAR(20) PRIMARY KEY,
  entity_type VARCHAR(50) NOT NULL,
  source_field VARCHAR(100) NOT NULL,
  target_field VARCHAR(100) NOT NULL,
  transform_rule VARCHAR(50) NULL,
  is_required TINYINT(1) DEFAULT 0,
  sort_order INT DEFAULT 0,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_mapping (entity_type, source_field),
  INDEX idx_mapping_entity (entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Projects/Batches
CREATE TABLE projects (
  id VARCHAR(20) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  customer_id VARCHAR(20) NULL,
  customer_name VARCHAR(200) NULL,
  flow_line_id VARCHAR(30) NOT NULL DEFAULT 'standard',
  status VARCHAR(20) NOT NULL DEFAULT 'planning',
  current_stage VARCHAR(30) NULL,
  root_correlation_id VARCHAR(36) NOT NULL,
  parent_project_id VARCHAR(20) NULL,
  remark TEXT NULL,
  ext_attrs JSON NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  INDEX idx_projects_status (status),
  INDEX idx_projects_customer (customer_id),
  INDEX idx_projects_deleted (deleted_at),
  INDEX idx_projects_parent (parent_project_id),
  CONSTRAINT fk_project_parent FOREIGN KEY (parent_project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE goods_batches (
  id VARCHAR(20) PRIMARY KEY,
  lot_no VARCHAR(50) NOT NULL,
  project_id VARCHAR(20) NOT NULL,
  material_id VARCHAR(20) NULL,
  material_name VARCHAR(200) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL DEFAULT 0,
  unit VARCHAR(20) DEFAULT 'pcs',
  flow_line_id VARCHAR(30) NOT NULL DEFAULT 'standard',
  lifecycle VARCHAR(20) NOT NULL DEFAULT 'active',
  current_stage VARCHAR(30) NOT NULL DEFAULT 'procurement',
  correlation_id VARCHAR(36) NOT NULL,
  parent_batch_id VARCHAR(20) NULL,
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
  id VARCHAR(20) PRIMARY KEY,
  event_type VARCHAR(30) NOT NULL,
  source_batch_ids JSON NOT NULL,
  target_batch_id VARCHAR(20) NULL,
  project_id VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NULL,
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_lineage_project (project_id),
  INDEX idx_lineage_target (target_batch_id),
  CONSTRAINT fk_lineage_project FOREIGN KEY (project_id) REFERENCES projects(id),
  CONSTRAINT fk_lineage_target FOREIGN KEY (target_batch_id) REFERENCES goods_batches(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Field Documents
CREATE TABLE field_documents (
  id VARCHAR(20) PRIMARY KEY,
  module_type VARCHAR(30) NOT NULL,
  doc_no VARCHAR(50) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  correlation_id VARCHAR(36) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  ext_data JSON NULL,
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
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
  id VARCHAR(20) PRIMARY KEY,
  doc_no VARCHAR(50) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  correlation_id VARCHAR(36) NOT NULL,
  material_id VARCHAR(20) NOT NULL,
  warehouse_id VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  lot_no VARCHAR(50) NOT NULL,
  shipment_id VARCHAR(20) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  remark TEXT NULL,
  created_by VARCHAR(20) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  UNIQUE KEY uk_outbound_doc_no (doc_no),
  INDEX idx_ob_project (project_id),
  INDEX idx_ob_batch (batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Project Relations
CREATE TABLE project_relations (
  id VARCHAR(20) PRIMARY KEY,
  source_project_id VARCHAR(20) NOT NULL,
  target_project_id VARCHAR(20) NOT NULL,
  relation_type VARCHAR(30) NOT NULL DEFAULT 'related',
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_project_relation (source_project_id, target_project_id, relation_type),
  INDEX idx_rel_source (source_project_id),
  INDEX idx_rel_target (target_project_id),
  CONSTRAINT fk_rel_source FOREIGN KEY (source_project_id) REFERENCES projects(id),
  CONSTRAINT fk_rel_target FOREIGN KEY (target_project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Contracts
CREATE TABLE contracts (
    id VARCHAR(20) PRIMARY KEY,
    contract_no VARCHAR(50) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    contract_type VARCHAR(30) NOT NULL,
    stage VARCHAR(30) NULL,
    reference_type VARCHAR(30) NULL,
    reference_id VARCHAR(20) NULL,
    party_type VARCHAR(20) NULL,
    party_id VARCHAR(20) NULL,
    party_name VARCHAR(200) NULL,
    material_id VARCHAR(20) NULL,
    material_name VARCHAR(200) NULL,
    correlation_id VARCHAR(36) NOT NULL,
    project_id VARCHAR(20) NULL,
    batch_id VARCHAR(20) NULL,
    total_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'CNY',
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    sign_date DATE NULL,
    effective_date DATE NULL,
    expiry_date DATE NULL,
    remark TEXT NULL,
    created_by VARCHAR(20) NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_contracts_correlation (correlation_id),
    INDEX idx_contracts_project (project_id),
    INDEX idx_contracts_batch (batch_id),
    INDEX idx_contracts_reference (reference_type, reference_id),
    INDEX idx_contracts_type (contract_type),
    INDEX idx_contracts_stage (stage),
    INDEX idx_contracts_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Approval Records
CREATE TABLE approval_records (
    id VARCHAR(20) PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id VARCHAR(20) NOT NULL,
    approval_type VARCHAR(30) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    approver_id VARCHAR(20) NULL,
    approver_name VARCHAR(100) NULL,
    comment TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at DATETIME NULL,
    INDEX idx_approval_entity (entity_type, entity_id),
    INDEX idx_approval_status (status),
    CONSTRAINT fk_approval_approver FOREIGN KEY (approver_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- System Settings
CREATE TABLE system_settings (
    id VARCHAR(20) PRIMARY KEY,
    `key` VARCHAR(100) NOT NULL UNIQUE,
    `value` TEXT NOT NULL,
    label VARCHAR(200) NOT NULL,
    category VARCHAR(50) NOT NULL,
    value_type VARCHAR(20) NOT NULL DEFAULT 'string',
    description TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_settings_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Initial Data (Short ID format: [PREFIX 2-4][YYMMDD 6][HEX] = 12 chars total)

INSERT INTO organizations (id, code, name, is_active) VALUES
('ORG2601010A1', 'DEFAULT', 'Default Organization', 1);

INSERT INTO users (id, org_id, username, password_hash, display_name, email, is_active) VALUES
('USR2601010A1', 'ORG2601010A1', 'admin', '$2a$10$00saUYCZSURdVf6XV/9NQOi1NuO2MrhPSrFJahY9yQrQJaCjETI6a', 'Admin User', 'admin@example.com', 1);

INSERT INTO roles (id, code, name, description) VALUES
('ROL2601010A1', 'admin', 'Administrator', 'System administrator with all permissions'),
('ROL2601010A2', 'user', 'User', 'Regular business user');

INSERT INTO permissions (id, code, name, module) VALUES
('PEM260101001', 'system:admin', 'System Admin', 'system'),
('PEM260101002', 'projects:manage', 'Project Management', 'projects'),
('PEM260101003', 'purchase:manage', 'Purchase Management', 'purchase'),
('PEM260101004', 'production:manage', 'Production Management', 'production'),
('PEM260101005', 'quality:manage', 'Quality Management', 'quality'),
('PEM260101006', 'warehouse:manage', 'Warehouse Management', 'warehouse'),
('PEM260101007', 'logistics:manage', 'Logistics Management', 'logistics'),
('PEM260101008', 'finance:manage', 'Finance Management', 'finance');

INSERT INTO role_permissions (role_id, permission_id) VALUES
('ROL2601010A1', 'PEM260101001'),
('ROL2601010A1', 'PEM260101002'),
('ROL2601010A1', 'PEM260101003'),
('ROL2601010A1', 'PEM260101004'),
('ROL2601010A1', 'PEM260101005'),
('ROL2601010A1', 'PEM260101006'),
('ROL2601010A1', 'PEM260101007'),
('ROL2601010A1', 'PEM260101008');

INSERT INTO user_roles (user_id, role_id) VALUES
('USR2601010A1', 'ROL2601010A1');

INSERT INTO suppliers (id, code, name, contact_name, contact_phone, address, status, created_by) VALUES
('SUP2601010A1', 'SUP-001', '上海精密电子有限公司', '张经理', '13800138001', '上海市浦东新区张江高科技园区', 'active', 'USR2601010A1'),
('SUP2601010A2', 'SUP-002', '深圳新材料科技有限公司', '李经理', '13900139002', '深圳市南山区科技园', 'active', 'USR2601010A1'),
('SUP2601010A3', 'SUP-003', '杭州电子元器件制造有限公司', '王经理', '13700137003', '杭州市滨江区高新开发区', 'active', 'USR2601010A1');

INSERT INTO materials (id, code, name, spec, unit, category) VALUES
('MAT260101001', 'MAT-001', '电路板组件', 'PCB-A1', 'pcs', '电子件'),
('MAT260101002', 'MAT-002', '外壳组件', 'CASE-B2', 'pcs', '结构件'),
('MAT260101003', 'MAT-003', '电源模块', 'PWR-C3', 'pcs', '电源件'),
('MAT260101004', 'MAT-004', '传感器模块', 'SENSOR-D4', 'pcs', '传感件'),
('MAT260101005', 'MAT-005', '线缆组件', '1.5m', 'pcs', '配件'),
('MAT260101006', 'MAT-006', '多层电路板', 'V2.0', 'pcs', '电子件'),
('MAT260101007', 'MAT-007', '精密铝合金外壳', '铝制', 'pcs', '结构件'),
('MAT260101008', 'MAT-008', '大功率电源模块', '500W', 'pcs', '电源件'),
('MAT260101009', 'MAT-009', '工业级传感芯片', '工业型', 'pcs', '传感件'),
('MAT26010100A', 'MAT-010', '标准线缆组件', '5m', 'pcs', '配件');

INSERT INTO products (id, code, name, spec, unit, category) VALUES
('PRD260101001', 'PRD-001', '智能控制器', 'CTR-2024', 'pcs', '成品'),
('PRD260101002', 'PRD-002', '工业传感器终端', 'ST-3000', 'pcs', '成品');

INSERT INTO warehouses (id, code, name, type, is_active) VALUES
('WH2601010001', 'WH-A', '原材料仓', 'raw', 1),
('WH2601010002', 'WH-B', '成品仓', 'finished', 1),
('WH2601010003', 'WH-C', '半成品仓', 'work_in_progress', 1);

INSERT INTO customers (id, code, name, contact_name, contact_phone, address) VALUES
('CUS260101001', 'CUS-001', '北京智能科技有限公司', '赵经理', '13600136001', '北京市中关村科技园'),
('CUS260101002', 'CUS-002', '广州智造电子有限公司', '孙经理', '13500135002', '广州市天河区科技园');

INSERT INTO system_settings (id, `key`, `value`, label, category, value_type, description) VALUES
('SET260101001', 'numbering.po_prefix', 'PO', '采购单号前缀', 'numbering', 'string', '采购订单编号前缀'),
('SET260101002', 'numbering.mo_prefix', 'MO', '生产工单前缀', 'numbering', 'string', '生产工单编号前缀'),
('SET260101003', 'numbering.so_prefix', 'SO', '销售单号前缀', 'numbering', 'string', '销售订单编号前缀'),
('SET260101004', 'numbering.sh_prefix', 'SH', '发货单号前缀', 'numbering', 'string', '物流发货单编号前缀'),
('SET260101005', 'numbering.pi_prefix', 'PI', '采购发票前缀', 'numbering', 'string', '采购发票编号前缀'),
('SET260101006', 'numbering.si_prefix', 'SI', '销售发票前缀', 'numbering', 'string', '销售发票编号前缀'),
('SET260101007', 'numbering.co_prefix', 'CO', '合同编号前缀', 'numbering', 'string', '合同编号前缀'),
('SET260101008', 'numbering.pr_prefix', 'PR', '项目编号前缀', 'numbering', 'string', '项目编号前缀'),
('SET260101009', 'numbering.ba_prefix', 'BA', '批次编号前缀', 'numbering', 'string', '批次编号前缀'),
('SET26010100A', 'numbering.qr_prefix', 'QR', '质检报告前缀', 'numbering', 'string', '质检报告编号前缀');

INSERT INTO quality_templates (id, template_code, template_name, template_type, schema_definition, is_default, version) VALUES
('QTP260101001', 'RPT-QC-IQC', '来料检验报告', 'IQC', '{"fields":[{"name":"外观检查","type":"boolean"},{"name":"尺寸测量","type":"number"},{"name":"性能测试","type":"boolean"}]}', 1, 1),
('QTP260101002', 'RPT-QC-FQC', '成品终检报告', 'FQC', '{"fields":[{"name":"外观检查","type":"boolean"},{"name":"功能测试","type":"boolean"},{"name":"包装检查","type":"boolean"}]}', 1, 1);

SELECT 'Database initialized successfully' AS result;
SHOW TABLES;