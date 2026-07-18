-- 物流签收管理与签收回单（POD）增强
-- Fixed: 外键列类型与引用表一致（业务表主键为VARCHAR(20)，users表主键保持CHAR(36)）

CREATE TABLE IF NOT EXISTS delivery_receipts (
  id VARCHAR(20) PRIMARY KEY,
  receipt_no VARCHAR(50) NOT NULL UNIQUE,
  shipment_id VARCHAR(20) NOT NULL,
  sales_order_id VARCHAR(20) NULL,
  customer_id VARCHAR(20) NULL,
  correlation_id CHAR(36) NOT NULL,
  project_id VARCHAR(20) NULL,
  batch_id VARCHAR(20) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  sign_method VARCHAR(30) NOT NULL DEFAULT 'manual',
  signer_name VARCHAR(100) NOT NULL,
  signer_phone VARCHAR(50) NULL,
  signer_role VARCHAR(100) NULL,
  signed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  received_quantity DECIMAL(15,4) NOT NULL DEFAULT 0,
  exception_quantity DECIMAL(15,4) NOT NULL DEFAULT 0,
  package_count INT NOT NULL DEFAULT 0,
  cargo_condition VARCHAR(30) NOT NULL DEFAULT 'intact',
  exception_reason VARCHAR(500) NULL,
  sign_location VARCHAR(200) NULL,
  proof_url VARCHAR(500) NULL,
  attachment_url VARCHAR(500) NULL,
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_delivery_receipts_shipment (shipment_id),
  INDEX idx_delivery_receipts_status (status),
  INDEX idx_delivery_receipts_customer (customer_id),
  INDEX idx_delivery_receipts_scope (project_id, batch_id, correlation_id),
  CONSTRAINT fk_dr_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id),
  CONSTRAINT fk_dr_sales_order FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id),
  CONSTRAINT fk_dr_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_dr_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), parent.id, 'delivery-receipts', '签收回单', '/logistics/receipts', 'FileCheck', 4, 0, 1
FROM navigation_menus parent
WHERE parent.code = 'shipping-group'
  AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'delivery-receipts');

UPDATE navigation_menus
SET name = '签收回单', path = '/logistics/receipts', icon = 'FileCheck', is_active = 1
WHERE code = 'delivery-receipts';

UPDATE state_machine_configs
SET states = '["created", "picking", "shipped", "in_transit", "delivered", "received", "exception", "closed", "cancelled"]',
    transitions = '{"created": ["picking", "shipped", "cancelled"], "picking": ["shipped", "cancelled"], "shipped": ["in_transit", "delivered"], "in_transit": ["delivered", "exception"], "delivered": ["received"], "received": ["closed"], "exception": ["in_transit", "delivered", "cancelled"]}',
    initial_state = 'created',
    is_active = 1
WHERE entity_type = 'shipment';

INSERT INTO entity_capabilities (id, entity_type, capability_key, capability_name, capability_type, icon, sort_order, is_active, config_json)
SELECT UUID(), 'delivery_receipt', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/traceability/graph?id={correlation_id}"}'
WHERE NOT EXISTS (
  SELECT 1 FROM entity_capabilities WHERE entity_type = 'delivery_receipt' AND capability_key = 'trace'
);

INSERT INTO entity_links (id, source_entity_type, target_entity_type, link_type, link_name, display_order, is_active, config_json)
SELECT UUID(), 'project', 'delivery_receipt', 'child', '签收回单', 5, 1, '{"displayField": "receipt_no", "api": "/api/v1/logistics/receipts?project_id={source_id}"}'
WHERE NOT EXISTS (
  SELECT 1 FROM entity_links WHERE source_entity_type = 'project' AND target_entity_type = 'delivery_receipt'
);
