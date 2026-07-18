DROP TABLE IF EXISTS outbound_orders;
DROP TABLE IF EXISTS field_documents;

ALTER TABLE invoices DROP COLUMN batch_id, DROP COLUMN project_id;
ALTER TABLE shipments DROP COLUMN batch_id, DROP COLUMN project_id;
ALTER TABLE quality_inspections DROP COLUMN batch_id, DROP COLUMN project_id;
ALTER TABLE production_orders DROP COLUMN batch_id, DROP COLUMN project_id;
ALTER TABLE purchase_orders DROP COLUMN batch_id, DROP COLUMN project_id;
