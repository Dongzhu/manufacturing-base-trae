-- Migration 000050 DOWN: Drop performance indexes

-- contracts
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_status;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_type;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_stage;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_reference;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_project;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_batch;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_correlation;
ALTER TABLE contracts DROP INDEX IF EXISTS idx_contracts_created;

-- goods_batches
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_project;
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_lifecycle;
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_stage;
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_correlation;
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_parent;
ALTER TABLE goods_batches DROP INDEX IF EXISTS idx_batches_created;

-- purchase_orders
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_status;
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_supplier;
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_project;
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_batch;
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_correlation;
ALTER TABLE purchase_orders DROP INDEX IF EXISTS idx_po_created;

-- purchase_order_items
ALTER TABLE purchase_order_items DROP INDEX IF EXISTS idx_poi_order;
ALTER TABLE purchase_order_items DROP INDEX IF EXISTS idx_poi_material;

-- production_orders
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_status;
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_product;
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_project;
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_batch;
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_correlation;
ALTER TABLE production_orders DROP INDEX IF EXISTS idx_prod_created;

-- quality_inspections
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_type;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_result;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_source;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_project;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_batch;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_correlation;
ALTER TABLE quality_inspections DROP INDEX IF EXISTS idx_qi_created;

-- shipments
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_status;
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_so;
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_project;
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_batch;
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_correlation;
ALTER TABLE shipments DROP INDEX IF EXISTS idx_shipments_customer;

-- invoices
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_status;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_customer;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_project;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_batch;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_correlation;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_direction;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_reference;
ALTER TABLE invoices DROP INDEX IF EXISTS idx_invoices_created;

-- inventory_transactions
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_material;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_warehouse;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_type;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_project;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_batch;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_correlation;
ALTER TABLE inventory_transactions DROP INDEX IF EXISTS idx_it_created;

-- delivery_receipts
ALTER TABLE delivery_receipts DROP INDEX IF EXISTS idx_dr_shipment;
ALTER TABLE delivery_receipts DROP INDEX IF EXISTS idx_dr_status;
ALTER TABLE delivery_receipts DROP INDEX IF EXISTS idx_dr_customer;
ALTER TABLE delivery_receipts DROP INDEX IF EXISTS idx_dr_correlation;

-- traceability_events
ALTER TABLE traceability_events DROP INDEX IF EXISTS idx_te_correlation;
ALTER TABLE traceability_events DROP INDEX IF EXISTS idx_te_aggregate;
ALTER TABLE traceability_events DROP INDEX IF EXISTS idx_te_event_type;
ALTER TABLE traceability_events DROP INDEX IF EXISTS idx_te_occurred;

-- contract_parties/items
ALTER TABLE contract_parties DROP INDEX IF EXISTS idx_cp_contract;
ALTER TABLE contract_items DROP INDEX IF EXISTS idx_ci_contract;

-- sales_orders
ALTER TABLE sales_orders DROP INDEX IF EXISTS idx_so_status;
ALTER TABLE sales_orders DROP INDEX IF EXISTS idx_so_customer;
ALTER TABLE sales_orders DROP INDEX IF EXISTS idx_so_correlation;
ALTER TABLE sales_orders DROP INDEX IF EXISTS idx_so_project;

-- approval_records
ALTER TABLE approval_records DROP INDEX IF EXISTS idx_ar_target;
ALTER TABLE approval_records DROP INDEX IF EXISTS idx_ar_actor;
ALTER TABLE approval_records DROP INDEX IF EXISTS idx_ar_created;

-- outbound_orders
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_status;
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_material;
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_warehouse;
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_project;
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_batch;
ALTER TABLE outbound_orders DROP INDEX IF EXISTS idx_oo_correlation;

-- transfer_orders
ALTER TABLE transfer_orders DROP INDEX IF EXISTS idx_to_status;
ALTER TABLE transfer_orders DROP INDEX IF EXISTS idx_to_material;
ALTER TABLE transfer_orders DROP INDEX IF EXISTS idx_to_from_project;
ALTER TABLE transfer_orders DROP INDEX IF EXISTS idx_to_to_project;
ALTER TABLE transfer_orders DROP INDEX IF EXISTS idx_to_correlation;

-- boms/bom_items
ALTER TABLE boms DROP INDEX IF EXISTS idx_boms_product;
ALTER TABLE boms DROP INDEX IF EXISTS idx_boms_type;
ALTER TABLE boms DROP INDEX IF EXISTS idx_boms_correlation;
ALTER TABLE boms DROP INDEX IF EXISTS idx_boms_batch;
ALTER TABLE bom_items DROP INDEX IF EXISTS idx_bi_bom;
ALTER TABLE bom_items DROP INDEX IF EXISTS idx_bi_material;

-- document_files
ALTER TABLE document_files DROP INDEX IF EXISTS idx_df_entity;
ALTER TABLE document_files DROP INDEX IF EXISTS idx_df_uploaded;

-- cash_receipts
ALTER TABLE cash_receipts DROP INDEX IF EXISTS idx_cr_status;
ALTER TABLE cash_receipts DROP INDEX IF EXISTS idx_cr_customer;
ALTER TABLE cash_receipts DROP INDEX IF EXISTS idx_cr_project;
ALTER TABLE cash_receipts DROP INDEX IF EXISTS idx_cr_date;
ALTER TABLE cash_receipts DROP INDEX IF EXISTS idx_cr_correlation;

-- customs_payments
ALTER TABLE customs_payments DROP INDEX IF EXISTS idx_cp_status;
ALTER TABLE customs_payments DROP INDEX IF EXISTS idx_cp_invoice;
ALTER TABLE customs_payments DROP INDEX IF EXISTS idx_cp_project;
