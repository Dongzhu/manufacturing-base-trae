-- Clean up partial test data from previous runs
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-2024-%';
DELETE FROM traceability_events WHERE event_id LIKE 'EVT-2024-%';
DELETE FROM batch_lineage_events WHERE id LIKE 'BLE-2024-%';
DELETE FROM work_reports WHERE id LIKE 'WR-2024-%';
DELETE FROM shipment_tracks WHERE id LIKE 'ST-2024-%';
DELETE FROM delivery_confirmations WHERE id LIKE 'DC-2024-%';
DELETE FROM payments WHERE id LIKE 'PAY-2024-%';
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-2024-%';
DELETE FROM outbound_orders WHERE doc_no LIKE 'OUT-2024-%';
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%';
DELETE FROM production_orders WHERE order_no LIKE 'PRD-2024-%';
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE order_no LIKE 'PO-2024-%');
DELETE FROM purchase_orders WHERE order_no LIKE 'PO-2024-%';
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE order_no LIKE 'SO-2024-%');
DELETE FROM sales_orders WHERE order_no LIKE 'SO-2024-%';
DELETE FROM contracts WHERE contract_no LIKE 'CON-2024-%';
DELETE FROM invoices WHERE invoice_no LIKE 'INV-2024-%';
DELETE FROM goods_batches WHERE lot_no LIKE 'BATCH-2024-%';
DELETE FROM projects WHERE code LIKE 'PROJ-2024-%';
DELETE FROM approval_records WHERE id LIKE 'APR-2024-%';

SELECT 'Cleanup done' AS result;
