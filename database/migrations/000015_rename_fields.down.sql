-- 回滚数据库字段命名规范统一
-- 将字段名恢复为旧名称

-- ========== purchase_orders ==========
ALTER TABLE purchase_orders ADD COLUMN order_no VARCHAR(50);
UPDATE purchase_orders SET order_no = purchase_order_no;
ALTER TABLE purchase_orders DROP COLUMN purchase_order_no;
ALTER TABLE purchase_orders CHANGE order_no order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== production_orders ==========
ALTER TABLE production_orders ADD COLUMN order_no VARCHAR(50);
UPDATE production_orders SET order_no = production_order_no;
ALTER TABLE production_orders DROP COLUMN production_order_no;
ALTER TABLE production_orders CHANGE order_no order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== sales_orders ==========
ALTER TABLE sales_orders ADD COLUMN order_no VARCHAR(50);
UPDATE sales_orders SET order_no = sales_order_no;
ALTER TABLE sales_orders DROP COLUMN sales_order_no;
ALTER TABLE sales_orders CHANGE order_no order_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== field_documents ==========
ALTER TABLE field_documents ADD COLUMN doc_no VARCHAR(50);
UPDATE field_documents SET doc_no = field_doc_no;
ALTER TABLE field_documents DROP COLUMN field_doc_no;
ALTER TABLE field_documents CHANGE doc_no doc_no VARCHAR(50) NOT NULL;

-- ========== outbound_orders ==========
ALTER TABLE outbound_orders ADD COLUMN doc_no VARCHAR(50);
UPDATE outbound_orders SET doc_no = outbound_order_no;
ALTER TABLE outbound_orders DROP COLUMN outbound_order_no;
ALTER TABLE outbound_orders CHANGE doc_no doc_no VARCHAR(50) NOT NULL;

-- ========== document_files ==========
ALTER TABLE document_files ADD COLUMN file_no VARCHAR(50);
UPDATE document_files SET file_no = document_file_no;
ALTER TABLE document_files DROP COLUMN document_file_no;
ALTER TABLE document_files CHANGE file_no file_no VARCHAR(50) NOT NULL UNIQUE;

-- ========== quality_inspections ==========
ALTER TABLE quality_inspections CHANGE is_report_generated report_generated TINYINT(1) DEFAULT 0;

-- ========== 删除新增的索引 ==========
DROP INDEX IF EXISTS idx_customers_name ON customers;
DROP INDEX IF EXISTS idx_suppliers_name ON suppliers;
DROP INDEX IF EXISTS idx_so_customer_status ON sales_orders;
DROP INDEX IF EXISTS idx_inv_warehouse_material ON inventory;