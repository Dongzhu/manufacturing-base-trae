-- Migration 000022: Optimize ID format from CHAR(36) UUID to VARCHAR(20) short IDs
-- Fixed: removed MODIFY for non-existent columns (operator_id on inventory_transactions/batch_lineage_events/traceability_events)
-- Fixed: removed MODIFY for columns added in later migrations (inventory_transactions.project_id/batch_id/correlation_id added in 000024/000038)
-- Fixed: user-referencing columns (created_by/inspector_id/actor_id/uploaded_by) remain CHAR(36) - removed their VARCHAR(20) conversion
-- Fixed: added missing FK column conversions (project_id/batch_id on purchase_orders/shipments/invoices/quality_inspections, warehouse_id on outbound_orders)
-- Fixed: work_reports column is 'order_id' (created in 000002), not 'production_order_id'

-- BOM tables
ALTER TABLE bom_items MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN bom_id VARCHAR(20) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN material_id VARCHAR(20) NOT NULL;

ALTER TABLE boms MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE boms MODIFY COLUMN product_id VARCHAR(20) NOT NULL;

ALTER TABLE products MODIFY COLUMN id VARCHAR(20) NOT NULL;

ALTER TABLE materials MODIFY COLUMN id VARCHAR(20) NOT NULL;

ALTER TABLE projects MODIFY COLUMN id VARCHAR(20) NOT NULL;
-- parent_project_id already exists from 000008 (CHAR(36)), modify to VARCHAR(20)
ALTER TABLE projects MODIFY COLUMN parent_project_id VARCHAR(20) NULL;
ALTER TABLE projects MODIFY COLUMN root_correlation_id VARCHAR(36) NULL;

ALTER TABLE goods_batches MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE goods_batches MODIFY COLUMN project_id VARCHAR(20) NOT NULL;
ALTER TABLE goods_batches MODIFY COLUMN parent_batch_id VARCHAR(20) NULL;
ALTER TABLE goods_batches MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;

ALTER TABLE field_documents MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE field_documents MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE field_documents MODIFY COLUMN batch_id VARCHAR(20) NULL;
ALTER TABLE field_documents MODIFY COLUMN correlation_id VARCHAR(36) NULL;
-- created_by references users(id), stays CHAR(36)

ALTER TABLE outbound_orders MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE outbound_orders MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN batch_id VARCHAR(20) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN correlation_id VARCHAR(36) NULL;
ALTER TABLE outbound_orders MODIFY COLUMN material_id VARCHAR(20) NOT NULL;
ALTER TABLE outbound_orders MODIFY COLUMN shipment_id VARCHAR(20) NULL;
-- warehouse_id references warehouses(id) which becomes VARCHAR(20) - added missing conversion
ALTER TABLE outbound_orders MODIFY COLUMN warehouse_id VARCHAR(20) NOT NULL;
-- created_by references users(id), stays CHAR(36)

ALTER TABLE purchase_orders MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE purchase_orders MODIFY COLUMN supplier_id VARCHAR(20) NOT NULL;
ALTER TABLE purchase_orders MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;
-- project_id/batch_id reference projects/goods_batches which become VARCHAR(20) - added missing conversions
ALTER TABLE purchase_orders MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE purchase_orders MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- created_by/approved_by reference users(id), stay CHAR(36)

ALTER TABLE sales_orders MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE sales_orders MODIFY COLUMN customer_id VARCHAR(20) NOT NULL;
ALTER TABLE sales_orders MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;
-- created_by references users(id), stays CHAR(36)

ALTER TABLE sales_order_items MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE sales_order_items MODIFY COLUMN order_id VARCHAR(20) NOT NULL;
-- Correct column name is product_id, not material_id (per 000003)
ALTER TABLE sales_order_items MODIFY COLUMN product_id VARCHAR(20) NOT NULL;

-- shipments: correct column is sales_order_id, not order_id
ALTER TABLE shipments MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE shipments MODIFY COLUMN sales_order_id VARCHAR(20) NULL;
ALTER TABLE shipments MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;
-- project_id/batch_id reference projects/goods_batches which become VARCHAR(20) - added missing conversions
ALTER TABLE shipments MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE shipments MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- created_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

-- invoices: uses reference_type/reference_id polymorphic, no order_id column
ALTER TABLE invoices MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE invoices MODIFY COLUMN reference_id VARCHAR(20) NOT NULL;
ALTER TABLE invoices MODIFY COLUMN customer_id VARCHAR(20) NULL;
ALTER TABLE invoices MODIFY COLUMN correlation_id VARCHAR(36) NULL;
-- project_id/batch_id reference projects/goods_batches which become VARCHAR(20) - added missing conversions
ALTER TABLE invoices MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE invoices MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- created_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

-- payments: no correlation_id column exists (per 000003)
ALTER TABLE payments MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE payments MODIFY COLUMN invoice_id VARCHAR(20) NOT NULL;
-- created_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

ALTER TABLE production_orders MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN product_id VARCHAR(20) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN bom_id VARCHAR(20) NULL;
ALTER TABLE production_orders MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;
ALTER TABLE production_orders MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE production_orders MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- created_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

-- work_reports: correct column name is 'order_id' (from 000002), not 'production_order_id'
ALTER TABLE work_reports MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE work_reports MODIFY COLUMN order_id VARCHAR(20) NOT NULL;
-- reported_by references users(id), stays CHAR(36)

-- quality_inspections: uses source_type/source_id polymorphic, no order_id
ALTER TABLE quality_inspections MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE quality_inspections MODIFY COLUMN source_id VARCHAR(20) NOT NULL;
ALTER TABLE quality_inspections MODIFY COLUMN correlation_id VARCHAR(36) NULL;
-- project_id/batch_id reference projects/goods_batches which become VARCHAR(20) - added missing conversions
ALTER TABLE quality_inspections MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE quality_inspections MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- inspector_id references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion
-- template_id references quality_templates(id) which stays CHAR(36) (system table)

ALTER TABLE warehouses MODIFY COLUMN id VARCHAR(20) NOT NULL;

-- inventory: no batch_id column at this point (added later in 000038)
ALTER TABLE inventory MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE inventory MODIFY COLUMN warehouse_id VARCHAR(20) NOT NULL;
ALTER TABLE inventory MODIFY COLUMN material_id VARCHAR(20) NOT NULL;

-- inventory_transactions:
--   - project_id/batch_id are added later in 000024 (as VARCHAR(20)), not modified here
--   - correlation_id is added later in 000038 (as VARCHAR(36)), not modified here
--   - operator_id does NOT exist (the user column is 'created_by' which references users, stays CHAR(36))
ALTER TABLE inventory_transactions MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE inventory_transactions MODIFY COLUMN material_id VARCHAR(20) NOT NULL;
ALTER TABLE inventory_transactions MODIFY COLUMN warehouse_id VARCHAR(20) NOT NULL;
-- source_id is polymorphic, may reference business entities now VARCHAR(20)
ALTER TABLE inventory_transactions MODIFY COLUMN source_id VARCHAR(20) NULL;
-- created_by references users(id), stays CHAR(36)

ALTER TABLE customers MODIFY COLUMN id VARCHAR(20) NOT NULL;

ALTER TABLE suppliers MODIFY COLUMN id VARCHAR(20) NOT NULL;
-- created_by references users(id), stays CHAR(36)

ALTER TABLE contracts MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE contracts MODIFY COLUMN correlation_id VARCHAR(36) NULL;
ALTER TABLE contracts MODIFY COLUMN project_id VARCHAR(20) NULL;
ALTER TABLE contracts MODIFY COLUMN batch_id VARCHAR(20) NULL;
-- created_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

-- approval_records: no correlation_id column at this point
ALTER TABLE approval_records MODIFY COLUMN id VARCHAR(20) NOT NULL;
-- entity_id is polymorphic, may reference business entities now VARCHAR(20)
ALTER TABLE approval_records MODIFY COLUMN entity_id VARCHAR(20) NOT NULL;
-- actor_id references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

-- Correct table name is document_files, not documents
ALTER TABLE document_files MODIFY COLUMN id VARCHAR(20) NOT NULL;
-- entity_id is polymorphic, may reference business entities now VARCHAR(20)
ALTER TABLE document_files MODIFY COLUMN entity_id VARCHAR(20) NOT NULL;
-- uploaded_by references users(id), stays CHAR(36) -- removed incorrect VARCHAR(20) conversion

ALTER TABLE custom_templates MODIFY COLUMN id VARCHAR(20) NOT NULL;

-- project_relations: correct columns are source_project_id/target_project_id (from 000008)
ALTER TABLE project_relations MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE project_relations MODIFY COLUMN source_project_id VARCHAR(20) NOT NULL;
ALTER TABLE project_relations MODIFY COLUMN target_project_id VARCHAR(20) NOT NULL;

-- batch_lineage_events: batch_id/parent_batch_id/operator_id are added in 000023, don't modify here
-- The column 'operator_id' does NOT exist at this point (added in 000023); 'created_by' references users, stays CHAR(36)
ALTER TABLE batch_lineage_events MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE batch_lineage_events MODIFY COLUMN target_batch_id VARCHAR(20) NULL;
ALTER TABLE batch_lineage_events MODIFY COLUMN project_id VARCHAR(20) NOT NULL;

-- traceability_events: 'operator_id' does NOT exist (the user column is 'user_id' which references users, stays CHAR(36))
ALTER TABLE traceability_events MODIFY COLUMN id VARCHAR(20) NOT NULL;
ALTER TABLE traceability_events MODIFY COLUMN correlation_id VARCHAR(36) NOT NULL;
ALTER TABLE traceability_events MODIFY COLUMN aggregate_id VARCHAR(20) NOT NULL;
