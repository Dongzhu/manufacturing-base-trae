-- Phase 2: 销售 / 物流 / 财务 (MySQL 8)

CREATE TABLE customers (
  id CHAR(36) PRIMARY KEY,
  code VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(200) NOT NULL,
  contact_name VARCHAR(100) NULL,
  contact_phone VARCHAR(50) NULL,
  address TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sales_orders (
  id CHAR(36) PRIMARY KEY,
  order_no VARCHAR(50) NOT NULL UNIQUE,
  customer_id CHAR(36) NOT NULL,
  correlation_id CHAR(36) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  total_amount DECIMAL(15,2) DEFAULT 0,
  currency VARCHAR(3) DEFAULT 'CNY',
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_so_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_so_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sales_order_items (
  id CHAR(36) PRIMARY KEY,
  order_id CHAR(36) NOT NULL,
  product_id CHAR(36) NOT NULL,
  quantity INT NOT NULL,
  unit_price DECIMAL(15,2) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  CONSTRAINT fk_soi_order FOREIGN KEY (order_id) REFERENCES sales_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_soi_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE shipments (
  id CHAR(36) PRIMARY KEY,
  shipment_no VARCHAR(50) NOT NULL UNIQUE,
  sales_order_id CHAR(36) NULL,
  correlation_id CHAR(36) NOT NULL,
  carrier VARCHAR(100) NULL,
  tracking_no VARCHAR(100) NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'created',
  shipping_date DATETIME(3) NULL,
  estimated_arrival DATE NULL,
  actual_arrival DATETIME(3) NULL,
  delivery_proof_url TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_shipments_status (status),
  INDEX idx_shipments_tracking (tracking_no),
  CONSTRAINT fk_ship_so FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id),
  CONSTRAINT fk_ship_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE shipment_tracks (
  id CHAR(36) PRIMARY KEY,
  shipment_id CHAR(36) NOT NULL,
  status VARCHAR(50) NOT NULL,
  location VARCHAR(200) NULL,
  description TEXT NULL,
  tracked_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_st_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE delivery_confirmations (
  id CHAR(36) PRIMARY KEY,
  shipment_id CHAR(36) NOT NULL,
  signer_name VARCHAR(100) NULL,
  signed_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_dc_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE invoices (
  id CHAR(36) PRIMARY KEY,
  invoice_no VARCHAR(50) NOT NULL UNIQUE,
  invoice_type VARCHAR(20) NOT NULL DEFAULT 'sales',
  reference_type VARCHAR(30) NOT NULL,
  reference_id CHAR(36) NOT NULL,
  correlation_id CHAR(36) NULL,
  customer_id CHAR(36) NULL,
  total_amount DECIMAL(15,2) NOT NULL,
  tax_amount DECIMAL(15,2) DEFAULT 0,
  currency VARCHAR(3) DEFAULT 'CNY',
  status VARCHAR(20) NOT NULL DEFAULT 'draft',
  issue_date DATE NULL,
  due_date DATE NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_inv_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
  CONSTRAINT fk_inv_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payments (
  id CHAR(36) PRIMARY KEY,
  payment_no VARCHAR(50) NOT NULL UNIQUE,
  invoice_id CHAR(36) NOT NULL,
  amount DECIMAL(15,2) NOT NULL,
  payment_method VARCHAR(30) DEFAULT 'bank_transfer',
  paid_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  remark TEXT NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_pay_invoice FOREIGN KEY (invoice_id) REFERENCES invoices(id),
  CONSTRAINT fk_pay_created_by FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
