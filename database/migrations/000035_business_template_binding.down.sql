-- 000035 回滚
DROP TABLE IF EXISTS business_object_reports;
DROP TABLE IF EXISTS template_required_fields;
DROP TABLE IF EXISTS template_bindings;
DROP TABLE IF EXISTS entity_types;

ALTER TABLE production_orders DROP COLUMN report_template_id;
ALTER TABLE production_orders DROP COLUMN last_report_at;
ALTER TABLE purchase_orders   DROP COLUMN report_template_id;
ALTER TABLE purchase_orders   DROP COLUMN last_report_at;
ALTER TABLE shipments         DROP COLUMN report_template_id;
ALTER TABLE shipments         DROP COLUMN last_report_at;
ALTER TABLE goods_batches     DROP COLUMN report_template_id;
ALTER TABLE goods_batches     DROP COLUMN last_report_at;
ALTER TABLE materials         DROP COLUMN report_template_id;
ALTER TABLE materials         DROP COLUMN last_report_at;
ALTER TABLE field_documents   DROP COLUMN report_template_id;
ALTER TABLE field_documents   DROP COLUMN last_report_at;

DROP INDEX idx_production_orders_rpt ON production_orders;
DROP INDEX idx_purchase_orders_rpt   ON purchase_orders;
DROP INDEX idx_shipments_rpt         ON shipments;
DROP INDEX idx_goods_batches_rpt     ON goods_batches;
DROP INDEX idx_materials_rpt         ON materials;
DROP INDEX idx_field_documents_rpt   ON field_documents;
