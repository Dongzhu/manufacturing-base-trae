-- 数据库字段命名规范统一：重命名编号字段
-- 遵循规范：<表名>_no 格式

-- ========== purchase_orders ==========
-- order_no -> purchase_order_no
ALTER TABLE purchase_orders ADD COLUMN purchase_order_no VARCHAR(50);
UPDATE purchase_orders SET purchase_order_no = order_no;
ALTER TABLE purchase_orders DROP COLUMN order_no;
ALTER TABLE purchase_orders CHANGE purchase_order_no purchase_order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== production_orders ==========
-- order_no -> production_order_no
ALTER TABLE production_orders ADD COLUMN production_order_no VARCHAR(50);
UPDATE production_orders SET production_order_no = order_no;
ALTER TABLE production_orders DROP COLUMN order_no;
ALTER TABLE production_orders CHANGE production_order_no production_order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== sales_orders ==========
-- order_no -> sales_order_no
ALTER TABLE sales_orders ADD COLUMN sales_order_no VARCHAR(50);
UPDATE sales_orders SET sales_order_no = order_no;
ALTER TABLE sales_orders DROP COLUMN order_no;
ALTER TABLE sales_orders CHANGE sales_order_no sales_order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== field_documents ==========
-- doc_no -> field_doc_no
ALTER TABLE field_documents ADD COLUMN field_doc_no VARCHAR(50);
UPDATE field_documents SET field_doc_no = doc_no;
ALTER TABLE field_documents DROP COLUMN doc_no;
ALTER TABLE field_documents CHANGE field_doc_no field_doc_no VARCHAR(50) NOT NULL;

-- ========== outbound_orders ==========
-- doc_no -> outbound_order_no
ALTER TABLE outbound_orders ADD COLUMN outbound_order_no VARCHAR(50);
UPDATE outbound_orders SET outbound_order_no = doc_no;
ALTER TABLE outbound_orders DROP COLUMN doc_no;
ALTER TABLE outbound_orders CHANGE outbound_order_no outbound_order_no VARCHAR(50) NOT NULL;

-- ========== document_files ==========
-- file_no -> document_file_no
ALTER TABLE document_files ADD COLUMN document_file_no VARCHAR(50);
UPDATE document_files SET document_file_no = file_no;
ALTER TABLE document_files DROP COLUMN file_no;
ALTER TABLE document_files CHANGE document_file_no document_file_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== quality_inspections ==========
-- report_generated -> is_report_generated (布尔字段命名规范)
ALTER TABLE quality_inspections CHANGE report_generated is_report_generated TINYINT(1) DEFAULT 0;

-- ========== 添加缺失的索引 ==========
-- 客户名称搜索索引
CREATE INDEX IF NOT EXISTS idx_customers_name ON customers(name);

-- 供应商名称搜索索引
CREATE INDEX IF NOT EXISTS idx_suppliers_name ON suppliers(name);

-- 销售订单复合索引
CREATE INDEX IF NOT EXISTS idx_so_customer_status ON sales_orders(customer_id, status);

-- 库存复合索引
CREATE INDEX IF NOT EXISTS idx_inv_warehouse_material ON inventory(warehouse_id, material_id);