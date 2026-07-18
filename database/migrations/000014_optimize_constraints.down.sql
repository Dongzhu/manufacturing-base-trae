-- 回滚数据库约束优化

-- ========== 恢复冗余字段 ==========
ALTER TABLE projects ADD COLUMN customer_name VARCHAR(200) NULL;
ALTER TABLE goods_batches ADD COLUMN material_name VARCHAR(200) NOT NULL DEFAULT '';
ALTER TABLE contracts ADD COLUMN party_name VARCHAR(200) NULL;
ALTER TABLE contracts ADD COLUMN material_name VARCHAR(200) NULL;

-- ========== 删除索引 ==========
DROP INDEX IF EXISTS idx_po_project ON purchase_orders;
DROP INDEX IF EXISTS idx_prod_project ON production_orders;
DROP INDEX IF EXISTS idx_qi_project ON quality_inspections;
DROP INDEX IF EXISTS idx_ship_project ON shipments;
DROP INDEX IF EXISTS idx_inv_project ON invoices;
DROP INDEX IF EXISTS idx_contract_project ON contracts;

DROP INDEX IF EXISTS idx_po_supplier_status ON purchase_orders;
DROP INDEX IF EXISTS idx_prod_status_date ON production_orders;
DROP INDEX IF EXISTS idx_inv_status_date ON invoices;
DROP INDEX IF EXISTS idx_batch_project_stage ON goods_batches;
DROP INDEX IF EXISTS idx_ship_status_date ON shipments;

-- ========== 删除外键约束 ==========
ALTER TABLE purchase_orders DROP FOREIGN KEY IF EXISTS fk_po_project;
ALTER TABLE purchase_orders DROP FOREIGN KEY IF EXISTS fk_po_batch;

ALTER TABLE production_orders DROP FOREIGN KEY IF EXISTS fk_prod_project;
ALTER TABLE production_orders DROP FOREIGN KEY IF EXISTS fk_prod_batch;

ALTER TABLE quality_inspections DROP FOREIGN KEY IF EXISTS fk_qi_project;
ALTER TABLE quality_inspections DROP FOREIGN KEY IF EXISTS fk_qi_batch;

ALTER TABLE shipments DROP FOREIGN KEY IF EXISTS fk_ship_project;
ALTER TABLE shipments DROP FOREIGN KEY IF EXISTS fk_ship_batch;

ALTER TABLE invoices DROP FOREIGN KEY IF EXISTS fk_inv_project;
ALTER TABLE invoices DROP FOREIGN KEY IF EXISTS fk_inv_batch;

ALTER TABLE contracts DROP FOREIGN KEY IF EXISTS fk_contract_project;
ALTER TABLE contracts DROP FOREIGN KEY IF EXISTS fk_contract_batch;

ALTER TABLE field_documents DROP FOREIGN KEY IF EXISTS fk_field_project;
ALTER TABLE field_documents DROP FOREIGN KEY IF EXISTS fk_field_batch;

ALTER TABLE outbound_orders DROP FOREIGN KEY IF EXISTS fk_ob_project;
ALTER TABLE outbound_orders DROP FOREIGN KEY IF EXISTS fk_ob_batch;
ALTER TABLE outbound_orders DROP FOREIGN KEY IF EXISTS fk_ob_shipment;