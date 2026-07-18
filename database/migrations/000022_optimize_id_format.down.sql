-- Migration 000022 DOWN: Revert ID format from VARCHAR(20) back to CHAR(36) UUID
-- Note: This is a best-effort down migration. Data loss may occur if short IDs
-- cannot be converted back to UUID format.
-- Fixed: removed entries for non-existent columns and user-referencing columns that were never converted

ALTER TABLE bom_items MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN material_id CHAR(36) NOT NULL;

ALTER TABLE boms MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE boms MODIFY COLUMN product_id CHAR(36) NOT NULL;

ALTER TABLE products MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE materials MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE projects MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE projects MODIFY COLUMN parent_project_id CHAR(36) NULL;
ALTER TABLE projects MODIFY COLUMN root_correlation_id CHAR(36) NULL;

ALTER TABLE goods_batches MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE goods_batches MODIFY COLUMN project_id CHAR(36) NOT NULL;
ALTER TABLE goods_batches MODIFY COLUMN parent_batch_id CHAR(36) NULL;
ALTER TABLE goods_batches MODIFY COLUMN correlation_id CHAR(36) NOT NULL;

ALTER TABLE field_documents MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE field_documents MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE field_documents MODIFY COLUMN batch_id CHAR(36) NULL;
ALTER TABLE field_documents MODIFY COLUMN correlation_id CHAR(36) NULL;

ALTER TABLE outbound_orders MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE outbound_orders MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN batch_id CHAR(36) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN correlation_id CHAR(36) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN material_id CHAR(36) NOT NULL;
ALTER TABLE outbound_orders MODIFY COLUMN shipment_id CHAR(36) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN warehouse_id CHAR(36) NOT NULL;

ALTER TABLE purchase_orders MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE purchase_orders MODIFY COLUMN supplier_id CHAR(36) NOT NULL;
ALTER TABLE purchase_orders MODIFY COLUMN correlation_id CHAR(36) NOT NULL;
ALTER TABLE purchase_orders MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE purchase_orders MODIFY COLUMN batch_id CHAR(36) NULL;

ALTER TABLE sales_orders MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE sales_orders MODIFY COLUMN customer_id CHAR(36) NOT NULL;
ALTER TABLE sales_orders MODIFY COLUMN correlation_id CHAR(36) NOT NULL;

ALTER TABLE sales_order_items MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE sales_order_items MODIFY COLUMN order_id CHAR(36) NOT NULL;
ALTER TABLE sales_order_items MODIFY COLUMN product_id CHAR(36) NOT NULL;

ALTER TABLE shipments MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE shipments MODIFY COLUMN sales_order_id CHAR(36) NULL;
ALTER TABLE shipments MODIFY COLUMN correlation_id CHAR(36) NOT NULL;
ALTER TABLE shipments MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE shipments MODIFY COLUMN batch_id CHAR(36) NULL;

ALTER TABLE invoices MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE invoices MODIFY COLUMN reference_id CHAR(36) NOT NULL;
ALTER TABLE invoices MODIFY COLUMN customer_id CHAR(36) NULL;
ALTER TABLE invoices MODIFY COLUMN correlation_id CHAR(36) NULL;
ALTER TABLE invoices MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE invoices MODIFY COLUMN batch_id CHAR(36) NULL;

ALTER TABLE payments MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE payments MODIFY COLUMN invoice_id CHAR(36) NOT NULL;

ALTER TABLE production_orders MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN product_id CHAR(36) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN bom_id CHAR(36) NULL;
ALTER TABLE production_orders MODIFY COLUMN correlation_id CHAR(36) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE production_orders MODIFY COLUMN batch_id CHAR(36) NULL;

-- work_reports: correct column name is 'order_id'
ALTER TABLE work_reports MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE work_reports MODIFY COLUMN order_id CHAR(36) NOT NULL;

ALTER TABLE quality_inspections MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE quality_inspections MODIFY COLUMN source_id CHAR(36) NOT NULL;
ALTER TABLE quality_inspections MODIFY COLUMN correlation_id CHAR(36) NULL;
ALTER TABLE quality_inspections MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE quality_inspections MODIFY COLUMN batch_id CHAR(36) NULL;

ALTER TABLE warehouses MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE inventory MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE inventory MODIFY COLUMN warehouse_id CHAR(36) NOT NULL;
ALTER TABLE inventory MODIFY COLUMN material_id CHAR(36) NOT NULL;

-- inventory_transactions: project_id/batch_id/correlation_id added in later migrations, not reverted here
-- operator_id never existed
ALTER TABLE inventory_transactions MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE inventory_transactions MODIFY COLUMN material_id CHAR(36) NOT NULL;
ALTER TABLE inventory_transactions MODIFY COLUMN warehouse_id CHAR(36) NOT NULL;
ALTER TABLE inventory_transactions MODIFY COLUMN source_id CHAR(36) NULL;

ALTER TABLE customers MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE suppliers MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE contracts MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE contracts MODIFY COLUMN correlation_id CHAR(36) NULL;
ALTER TABLE contracts MODIFY COLUMN project_id CHAR(36) NULL;
ALTER TABLE contracts MODIFY COLUMN batch_id CHAR(36) NULL;

ALTER TABLE approval_records MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE approval_records MODIFY COLUMN entity_id CHAR(36) NOT NULL;

ALTER TABLE document_files MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE document_files MODIFY COLUMN entity_id CHAR(36) NOT NULL;

ALTER TABLE custom_templates MODIFY COLUMN id CHAR(36) NOT NULL;

ALTER TABLE project_relations MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE project_relations MODIFY COLUMN source_project_id CHAR(36) NOT NULL;
ALTER TABLE project_relations MODIFY COLUMN target_project_id CHAR(36) NOT NULL;

ALTER TABLE batch_lineage_events MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE batch_lineage_events MODIFY COLUMN target_batch_id CHAR(36) NULL;
ALTER TABLE batch_lineage_events MODIFY COLUMN project_id CHAR(36) NOT NULL;

ALTER TABLE traceability_events MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE traceability_events MODIFY COLUMN correlation_id CHAR(36) NOT NULL;
ALTER TABLE traceability_events MODIFY COLUMN aggregate_id CHAR(36) NOT NULL;
