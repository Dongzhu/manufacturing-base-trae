-- =====================================================
-- Complete Test Data for 10 Projects (UUIDs for IDs, readable for doc numbers)
-- Manufacturing Base System - Full Workflow Coverage
-- =====================================================

SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @product_id = '20000000-0000-0000-0000-000000000001';
SET @mat_fg = '10000000-0000-0000-0000-000000000010';
SET @wh_fg = '30000000-0000-0000-0000-000000000003';

-- Get supplier IDs dynamically
SET @sup1 = (SELECT id FROM suppliers WHERE code = 'SUP001' LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code = 'SUP002' LIMIT 1);
SET @sup3 = (SELECT id FROM suppliers WHERE code = 'SUP003' LIMIT 1);

-- Add additional materials for diversity (using IGNORE to skip duplicates)
INSERT IGNORE INTO materials (id, code, name, spec, unit, category) VALUES
('10000000-0000-0000-0000-000000000004', 'MAT-004', 'Multi-layer PCB', 'V2.0', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000005', 'MAT-005', 'Precision Housing', 'Aluminum', 'pcs', '结构件'),
('10000000-0000-0000-0000-000000000006', 'MAT-006', 'Power Module', '500W', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000007', 'MAT-007', 'Sensor Chip', 'Industrial', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000008', 'MAT-008', 'Cable Assembly', '5m', 'pcs', '配件');

-- Add additional customers
INSERT IGNORE INTO customers (id, code, name, contact_name, contact_phone, address) VALUES
('550e8400-e29b-41d4-a716-446655440014', 'CUST-BJ', 'Beijing Technology Co.', 'Mr. Wang', '13800001111', 'Beijing'),
('550e8400-e29b-41d4-a716-446655440015', 'CUST-GZ', 'Guangzhou Smart Manufacturing', 'Mr. Li', '13900002222', 'Guangzhou');

-- =====================================================
-- Clean up existing test data (using LIKE on document numbers)
-- =====================================================
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%');
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%');
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-2024-%');
DELETE FROM work_reports WHERE id LIKE 'WR-2024-%';
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-2024-%';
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
DELETE FROM traceability_events WHERE id LIKE 'TE-2024-%';
DELETE FROM batch_lineage_events WHERE id LIKE 'BLE-2024-%';
