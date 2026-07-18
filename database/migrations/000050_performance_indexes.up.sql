-- Migration 000050: Add performance indexes for all high-frequency query fields
-- This addresses severe performance issues caused by missing indexes on WHERE/ORDER BY columns

-- Use a helper procedure to add indexes safely (check if exists first)
DROP PROCEDURE IF EXISTS AddIndexIfNotExists;
DELIMITER //
CREATE PROCEDURE AddIndexIfNotExists(
    IN p_table VARCHAR(100),
    IN p_index VARCHAR(100),
    IN p_columns VARCHAR(500)
)
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS
        WHERE table_schema = DATABASE()
        AND table_name = p_table
        AND index_name = p_index
    ) THEN
        SET @sql = CONCAT('ALTER TABLE `', p_table, '` ADD INDEX `', p_index, '` (', p_columns, ')');
        PREPARE stmt FROM @sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END IF;
END //
DELIMITER ;

-- ========================
-- contracts table indexes
-- ========================
CALL AddIndexIfNotExists('contracts', 'idx_contracts_status', 'status');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_type', 'contract_type');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_stage', 'stage');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_reference', 'reference_type, reference_id');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_project', 'project_id');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_batch', 'batch_id');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_correlation', 'correlation_id');
CALL AddIndexIfNotExists('contracts', 'idx_contracts_created', 'created_at');

-- ========================
-- goods_batches table indexes
-- ========================
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_project', 'project_id');
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_lifecycle', 'lifecycle');
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_stage', 'current_stage');
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_correlation', 'correlation_id');
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_parent', 'parent_batch_id');
CALL AddIndexIfNotExists('goods_batches', 'idx_batches_created', 'created_at');

-- ========================
-- purchase_orders table indexes
-- ========================
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_status', 'status');
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_supplier', 'supplier_id');
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_project', 'project_id');
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_batch', 'batch_id');
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_correlation', 'correlation_id');
CALL AddIndexIfNotExists('purchase_orders', 'idx_po_created', 'created_at');

-- ========================
-- purchase_order_items indexes
-- ========================
CALL AddIndexIfNotExists('purchase_order_items', 'idx_poi_order', 'order_id');
CALL AddIndexIfNotExists('purchase_order_items', 'idx_poi_material', 'material_id');

-- ========================
-- production_orders table indexes
-- ========================
CALL AddIndexIfNotExists('production_orders', 'idx_prod_status', 'status');
CALL AddIndexIfNotExists('production_orders', 'idx_prod_product', 'product_id');
CALL AddIndexIfNotExists('production_orders', 'idx_prod_project', 'project_id');
CALL AddIndexIfNotExists('production_orders', 'idx_prod_batch', 'batch_id');
CALL AddIndexIfNotExists('production_orders', 'idx_prod_correlation', 'correlation_id');
CALL AddIndexIfNotExists('production_orders', 'idx_prod_created', 'created_at');

-- ========================
-- quality_inspections table indexes
-- ========================
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_type', 'inspection_type');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_result', 'result');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_source', 'source_type, source_id');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_project', 'project_id');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_batch', 'batch_id');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_correlation', 'correlation_id');
CALL AddIndexIfNotExists('quality_inspections', 'idx_qi_created', 'created_at');

-- ========================
-- shipments table indexes
-- ========================
CALL AddIndexIfNotExists('shipments', 'idx_shipments_status', 'status');
CALL AddIndexIfNotExists('shipments', 'idx_shipments_so', 'sales_order_id');
CALL AddIndexIfNotExists('shipments', 'idx_shipments_project', 'project_id');
CALL AddIndexIfNotExists('shipments', 'idx_shipments_batch', 'batch_id');
CALL AddIndexIfNotExists('shipments', 'idx_shipments_correlation', 'correlation_id');
CALL AddIndexIfNotExists('shipments', 'idx_shipments_customer', 'customer_id');

-- ========================
-- invoices table indexes
-- ========================
CALL AddIndexIfNotExists('invoices', 'idx_invoices_status', 'status');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_customer', 'customer_id');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_project', 'project_id');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_batch', 'batch_id');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_correlation', 'correlation_id');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_direction', 'invoice_direction');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_reference', 'reference_type, reference_id');
CALL AddIndexIfNotExists('invoices', 'idx_invoices_created', 'created_at');

-- ========================
-- inventory_transactions table indexes
-- ========================
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_material', 'material_id');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_warehouse', 'warehouse_id');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_type', 'transaction_type');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_project', 'project_id');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_batch', 'batch_id');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_correlation', 'correlation_id');
CALL AddIndexIfNotExists('inventory_transactions', 'idx_it_created', 'created_at');

-- ========================
-- delivery_receipts table indexes
-- ========================
CALL AddIndexIfNotExists('delivery_receipts', 'idx_dr_shipment', 'shipment_id');
CALL AddIndexIfNotExists('delivery_receipts', 'idx_dr_status', 'status');
CALL AddIndexIfNotExists('delivery_receipts', 'idx_dr_customer', 'customer_id');
CALL AddIndexIfNotExists('delivery_receipts', 'idx_dr_correlation', 'correlation_id');

-- ========================
-- traceability_events table indexes
-- ========================
CALL AddIndexIfNotExists('traceability_events', 'idx_te_correlation', 'correlation_id');
CALL AddIndexIfNotExists('traceability_events', 'idx_te_aggregate', 'aggregate_type, aggregate_id');
CALL AddIndexIfNotExists('traceability_events', 'idx_te_event_type', 'event_type');
CALL AddIndexIfNotExists('traceability_events', 'idx_te_occurred', 'occurred_at');

-- ========================
-- contract_parties and contract_items indexes
-- ========================
CALL AddIndexIfNotExists('contract_parties', 'idx_cp_contract', 'contract_id');
CALL AddIndexIfNotExists('contract_items', 'idx_ci_contract', 'contract_id');

-- ========================
-- sales_orders table indexes
-- ========================
CALL AddIndexIfNotExists('sales_orders', 'idx_so_status', 'status');
CALL AddIndexIfNotExists('sales_orders', 'idx_so_customer', 'customer_id');
CALL AddIndexIfNotExists('sales_orders', 'idx_so_correlation', 'correlation_id');
CALL AddIndexIfNotExists('sales_orders', 'idx_so_project', 'project_id');

-- ========================
-- approval_records table indexes
-- ========================
CALL AddIndexIfNotExists('approval_records', 'idx_ar_target', 'target_type, target_id');
CALL AddIndexIfNotExists('approval_records', 'idx_ar_actor', 'actor_id');
CALL AddIndexIfNotExists('approval_records', 'idx_ar_created', 'created_at');

-- ========================
-- outbound_orders table indexes
-- ========================
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_status', 'status');
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_material', 'material_id');
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_warehouse', 'warehouse_id');
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_project', 'project_id');
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_batch', 'batch_id');
CALL AddIndexIfNotExists('outbound_orders', 'idx_oo_correlation', 'correlation_id');

-- ========================
-- transfer_orders table indexes
-- ========================
CALL AddIndexIfNotExists('transfer_orders', 'idx_to_status', 'status');
CALL AddIndexIfNotExists('transfer_orders', 'idx_to_material', 'material_id');
CALL AddIndexIfNotExists('transfer_orders', 'idx_to_from_project', 'from_project_id');
CALL AddIndexIfNotExists('transfer_orders', 'idx_to_to_project', 'to_project_id');
CALL AddIndexIfNotExists('transfer_orders', 'idx_to_correlation', 'correlation_id');

-- ========================
-- boms and bom_items indexes
-- ========================
CALL AddIndexIfNotExists('boms', 'idx_boms_product', 'product_id');
CALL AddIndexIfNotExists('boms', 'idx_boms_type', 'bom_type');
CALL AddIndexIfNotExists('boms', 'idx_boms_correlation', 'correlation_id');
CALL AddIndexIfNotExists('boms', 'idx_boms_batch', 'batch_id');
CALL AddIndexIfNotExists('bom_items', 'idx_bi_bom', 'bom_id');
CALL AddIndexIfNotExists('bom_items', 'idx_bi_material', 'material_id');

-- ========================
-- document_files indexes
-- ========================
CALL AddIndexIfNotExists('document_files', 'idx_df_entity', 'entity_type, entity_id');
CALL AddIndexIfNotExists('document_files', 'idx_df_uploaded', 'uploaded_by');

-- ========================
-- cash receipts indexes
-- ========================
CALL AddIndexIfNotExists('cash_receipts', 'idx_cr_status', 'status');
CALL AddIndexIfNotExists('cash_receipts', 'idx_cr_customer', 'customer_id');
CALL AddIndexIfNotExists('cash_receipts', 'idx_cr_project', 'project_id');
CALL AddIndexIfNotExists('cash_receipts', 'idx_cr_date', 'receipt_date');
CALL AddIndexIfNotExists('cash_receipts', 'idx_cr_correlation', 'correlation_id');

-- ========================
-- customs payments indexes
-- ========================
CALL AddIndexIfNotExists('customs_payments', 'idx_cp_status', 'status');
CALL AddIndexIfNotExists('customs_payments', 'idx_cp_invoice', 'invoice_id');
CALL AddIndexIfNotExists('customs_payments', 'idx_cp_project', 'project_id');

-- Cleanup
DROP PROCEDURE IF EXISTS AddIndexIfNotExists;
