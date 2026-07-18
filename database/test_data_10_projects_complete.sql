-- =====================================================
-- Complete Test Data for 10 Projects
-- Manufacturing Base System - Full Workflow Coverage
-- Uses existing base data (products, materials, warehouses, etc.)
-- =====================================================

SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @product_id = '20000000-0000-0000-0000-000000000001';
SET @mat_shell = '10000000-0000-0000-0000-000000000001';
SET @mat_pcb = '10000000-0000-0000-0000-000000000002';
SET @mat_screw = '10000000-0000-0000-0000-000000000003';
SET @mat_fg = '10000000-0000-0000-0000-000000000010';
SET @wh_raw = '30000000-0000-0000-0000-000000000001';
SET @wh_wip = '30000000-0000-0000-0000-000000000002';
SET @wh_fg = '30000000-0000-0000-0000-000000000003';
SET @cust1 = '40000000-0000-0000-0000-000000000001';
SET @now = NOW();

-- Get supplier IDs dynamically
SET @sup1 = (SELECT id FROM suppliers WHERE code = 'SUP001' LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code = 'SUP002' LIMIT 1);

-- Add additional materials for diversity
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
-- Clean up existing test data
-- =====================================================
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%');
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%');
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-2024-%');
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE order_no LIKE 'PRD-2024-%');
DELETE FROM inventory_transactions WHERE reference_no LIKE 'OUT-2024-%' OR reference_no LIKE 'BATCH-2024-%';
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
DELETE FROM traceability_events WHERE event_id LIKE 'EVT-2024-%';
DELETE FROM batch_lineage_events WHERE project_id IN (SELECT id FROM projects WHERE code LIKE 'PROJ-2024-%');

-- =====================================================
-- Project 1: Smart Controller Production
-- Status: in_progress, Stage: production
-- =====================================================
SET @PROJ1_ID = 'a1000000-0000-0000-0000-000000000001';
SET @PROJ1_BATCH = 'a1000000-0000-0000-0000-000000000011';
SET @PROJ1_CORR = 'a1000000-0000-0000-0000-000000000021';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ1_ID, 'PROJ-2024-001', '智能控制器生产项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', 'in_progress', 'production', @PROJ1_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ1_BATCH, 'BATCH-2024-001', @PROJ1_ID, @product_id, 'Smart Controller V3', 100, 'pcs', 'standard', 'active', 'production', @PROJ1_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-001', 'CON-2024-001', 'Smart Controller Supply Contract', 'sales', 'execution', 'project', @PROJ1_ID, @PROJ1_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', @PROJ1_ID, 500000.00, 'CNY', 'executing', '2024-01-15', '2024-02-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-001', 'SO-2024-001', '550e8400-e29b-41d4-a716-446655440014', @PROJ1_CORR, 'approved', 500000.00, 'CNY', 'Smart Controller Batch Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-001', 'SO-2024-001', @product_id, 100, 5000.00, 500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-001', 'PRD-2024-001', @product_id, NULL, @PROJ1_CORR, 'in_production', 100, 85, '2024-03-01', '2024-04-15', 'Smart Controller Production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-001', 'PO-2024-001', @sup1, @PROJ1_CORR, 'received', '2024-02-20', '2024-03-10', 150000.00, 'CNY', 'Electronic Components Procurement', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-001', 'SUP-2024-001', '10000000-0000-0000-0000-000000000004', 50, 1500.00, 75000.00, NULL, NULL),
('POI-2024-002', 'SUP-2024-001', '10000000-0000-0000-0000-000000000006', 30, 2500.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-001', 'QI-2024-001', NULL, 'incoming', 'purchase_order', 'SUP-2024-001', @PROJ1_CORR, 'passed', 0, @admin_user_id, '2024-03-10 10:00:00', 1, '/reports/QI-2024-001.html', '/reports/QI-2024-001.pdf', 'Incoming inspection passed', @now),
('QI-2024-002', 'QI-2024-002', NULL, 'production', 'production_order', 'PO-2024-001', @PROJ1_CORR, 'passed', 2, @admin_user_id, '2024-04-10 14:30:00', 1, '/reports/QI-2024-002.html', '/reports/QI-2024-002.pdf', 'Production QC passed with minor defects', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('OO-2024-001', 'OUT-2024-001', @PROJ1_CORR, @mat_fg, @wh_fg, 85, 'BATCH-2024-001', 'completed', 'Finished goods outbound', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by, created_at)
VALUES
('SHIP-2024-001', 'SHIP-2024-001', 'SO-2024-001', @PROJ1_CORR, 'SF Express', 'SF1234567890', 'delivered', '2024-04-20 09:00:00', '2024-04-25', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-001-1', 'SHIP-2024-001', 'picked_up', 'Beijing Warehouse', 'Package picked up', '2024-04-20 09:00:00'),
('ST-2024-001-2', 'SHIP-2024-001', 'in_transit', 'Beijing Hub', 'Departed origin facility', '2024-04-21 14:00:00'),
('ST-2024-001-3', 'SHIP-2024-001', 'delivered', 'Customer Address', 'Delivered to customer', '2024-04-25 10:30:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-001', 'SHIP-2024-001', 'Mr. Wang', '2024-04-25 10:30:00', 'Signed and received in good condition', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('INV-2024-001', 'INV-2024-001', 'sales', 'sales_order', 'SO-2024-001', @PROJ1_CORR, '550e8400-e29b-41d4-a716-446655440014', 500000.00, 65000.00, 'CNY', 'issued', '2024-04-25', '2024-05-25', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-001-1', 'PO-2024-001', 1, 30, 'First batch assembly completed', @admin_user_id, '2024-03-10'),
('WR-2024-001-2', 'PO-2024-001', 2, 30, 'Second batch assembly completed', @admin_user_id, '2024-03-25'),
('WR-2024-001-3', 'PO-2024-001', 3, 25, 'Final batch assembly completed', @admin_user_id, '2024-04-05');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-001-1', 'IT-2024-001-1', '10000000-0000-0000-0000-000000000004', @wh_raw, 'BATCH-2024-001', 'in', 50, 'purchase_order', 'SUP-2024-001', 'PO-2024-001', @admin_user_id, '2024-03-10'),
('IT-2024-001-2', 'IT-2024-001-2', @mat_fg, @wh_fg, 'BATCH-2024-001', 'out', 85, 'outbound_order', 'OO-2024-001', 'OUT-2024-001', @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-001-1', 'EVT-2024-001-1', 'project_created', 'project', @PROJ1_ID, @PROJ1_CORR, JSON_OBJECT('code', 'PROJ-2024-001', 'name', 'Smart Controller Production Project'), @admin_user_id, '2024-01-10 09:00:00'),
('TE-2024-001-2', 'EVT-2024-001-2', 'sales_order_created', 'sales_order', 'SO-2024-001', @PROJ1_CORR, JSON_OBJECT('order_no', 'SO-2024-001', 'amount', 500000), @admin_user_id, '2024-01-20 10:00:00'),
('TE-2024-001-3', 'EVT-2024-001-3', 'purchase_order_received', 'purchase_order', 'SUP-2024-001', @PROJ1_CORR, JSON_OBJECT('order_no', 'PO-2024-001', 'status', 'received'), @admin_user_id, '2024-03-10 14:00:00'),
('TE-2024-001-4', 'EVT-2024-001-4', 'production_started', 'production_order', 'PO-2024-001', @PROJ1_CORR, JSON_OBJECT('order_no', 'PRD-2024-001', 'qty', 100), @admin_user_id, '2024-03-01 08:00:00'),
('TE-2024-001-5', 'EVT-2024-001-5', 'shipment_delivered', 'shipment', 'SHIP-2024-001', @PROJ1_CORR, JSON_OBJECT('shipment_no', 'SHIP-2024-001', 'status', 'delivered'), @admin_user_id, '2024-04-25 10:30:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-001', 'sales_order', 'SO-2024-001', 'approve', 'pending', 'approved', @admin_user_id, 'Sales order approved', @now),
('APR-2024-002', 'production', 'PO-2024-001', 'start', 'planned', 'in_production', @admin_user_id, 'Production started', @now),
('APR-2024-003', 'shipment', 'SHIP-2024-001', 'approve', 'pending', 'approved', @admin_user_id, 'Shipment approved', @now);

-- =====================================================
-- Project 2: Industrial Sensor Terminal
-- Status: in_progress, Stage: delivery
-- =====================================================
SET @PROJ2_ID = 'a2000000-0000-0000-0000-000000000002';
SET @PROJ2_BATCH = 'a2000000-0000-0000-0000-000000000012';
SET @PROJ2_CORR = 'a2000000-0000-0000-0000-000000000022';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ2_ID, 'PROJ-2024-002', 'Industrial Sensor Terminal Project', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'delivery', @PROJ2_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ2_BATCH, 'BATCH-2024-002', @PROJ2_ID, @product_id, 'Smart Controller V3', 200, 'pcs', 'standard', 'active', 'delivery', @PROJ2_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-002', 'CON-2024-002', 'Sensor Terminal Supply Contract', 'sales', 'execution', 'project', @PROJ2_ID, @PROJ2_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', @PROJ2_ID, 800000.00, 'CNY', 'executing', '2024-02-01', '2024-02-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-002', 'SO-2024-002', '550e8400-e29b-41d4-a716-446655440015', @PROJ2_CORR, 'approved', 800000.00, 'CNY', 'Sensor Terminal Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-002', 'SO-2024-002', @product_id, 200, 4000.00, 800000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-002', 'PRD-2024-002', @product_id, NULL, @PROJ2_CORR, 'completed', 200, 200, '2024-02-20', '2024-04-01', 'Sensor Terminal Production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-002', 'PO-2024-002', @sup2, @PROJ2_CORR, 'received', '2024-02-25', '2024-03-15', 240000.00, 'CNY', 'Sensor Components Procurement', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-003', 'SUP-2024-002', '10000000-0000-0000-0000-000000000007', 100, 1200.00, 120000.00, NULL, NULL),
('POI-2024-004', 'SUP-2024-002', '10000000-0000-0000-0000-000000000008', 100, 1200.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-003', 'QI-2024-003', NULL, 'incoming', 'purchase_order', 'SUP-2024-002', @PROJ2_CORR, 'passed', 1, @admin_user_id, '2024-03-15 11:00:00', 1, '/reports/QI-2024-003.html', '/reports/QI-2024-003.pdf', 'Incoming inspection passed', @now),
('QI-2024-004', 'QI-2024-004', NULL, 'final', 'production_order', 'PO-2024-002', @PROJ2_CORR, 'passed', 0, @admin_user_id, '2024-04-01 15:00:00', 1, '/reports/QI-2024-004.html', '/reports/QI-2024-004.pdf', 'Final inspection passed', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('OO-2024-002', 'OUT-2024-002', @PROJ2_CORR, @mat_fg, @wh_fg, 200, 'BATCH-2024-002', 'completed', 'Finished goods delivery', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('SHIP-2024-002', 'SHIP-2024-002', 'SO-2024-002', @PROJ2_CORR, 'DHL', 'DHL9876543210', 'delivered', '2024-04-05 10:00:00', '2024-04-10', '2024-04-09 14:00:00', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-002-1', 'SHIP-2024-002', 'picked_up', 'Shenzhen Warehouse', 'Package picked up', '2024-04-05 10:00:00'),
('ST-2024-002-2', 'SHIP-2024-002', 'in_transit', 'Guangzhou Hub', 'Delivered to customer', '2024-04-09 14:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-002', 'SHIP-2024-002', 'Mr. Li', '2024-04-09 14:00:00', 'Signed by customer', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('INV-2024-002', 'INV-2024-002', 'sales', 'sales_order', 'SO-2024-002', @PROJ2_CORR, '550e8400-e29b-41d4-a716-446655440015', 800000.00, 104000.00, 'CNY', 'issued', '2024-04-10', '2024-05-10', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-002-1', 'PO-2024-002', 1, 80, 'First batch production', @admin_user_id, '2024-02-28'),
('WR-2024-002-2', 'PO-2024-002', 2, 80, 'Second batch production', @admin_user_id, '2024-03-15'),
('WR-2024-002-3', 'PO-2024-002', 3, 40, 'Final batch production', @admin_user_id, '2024-03-28');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-002-1', 'EVT-2024-002-1', 'project_created', 'project', @PROJ2_ID, @PROJ2_CORR, JSON_OBJECT('code', 'PROJ-2024-002'), @admin_user_id, '2024-01-25 09:00:00'),
('TE-2024-002-2', 'EVT-2024-002-2', 'production_completed', 'production_order', 'PO-2024-002', @PROJ2_CORR, JSON_OBJECT('order_no', 'PRD-2024-002', 'qty', 200), @admin_user_id, '2024-04-01 17:00:00'),
('TE-2024-002-3', 'EVT-2024-002-3', 'shipment_delivered', 'shipment', 'SHIP-2024-002', @PROJ2_CORR, JSON_OBJECT('shipment_no', 'SHIP-2024-002'), @admin_user_id, '2024-04-09 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-004', 'sales_order', 'SO-2024-002', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-005', 'production', 'PO-2024-002', 'complete', 'in_production', 'completed', @admin_user_id, 'Production completed', @now),
('APR-2024-006', 'shipment', 'SHIP-2024-002', 'approve', 'pending', 'approved', @admin_user_id, 'Delivery completed', @now);

-- =====================================================
-- Project 3: Smart Controller Upgrade
-- Status: planning, Stage: procurement
-- =====================================================
SET @PROJ3_ID = 'a3000000-0000-0000-0000-000000000003';
SET @PROJ3_BATCH = 'a3000000-0000-0000-0000-000000000013';
SET @PROJ3_CORR = 'a3000000-0000-0000-0000-000000000023';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ3_ID, 'PROJ-2024-003', 'Smart Controller Upgrade Project', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', 'standard', 'planning', 'procurement', @PROJ3_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ3_BATCH, 'BATCH-2024-003', @PROJ3_ID, @product_id, 'Smart Controller V3 Upgrade', 50, 'pcs', 'standard', 'active', 'procurement', @PROJ3_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-003', 'CON-2024-003', 'Smart Controller Upgrade Contract', 'sales', 'negotiation', 'project', @PROJ3_ID, @PROJ3_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', @PROJ3_ID, 350000.00, 'CNY', 'pending', '2024-03-01', '2024-03-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-003', 'SO-2024-003', '550e8400-e29b-41d4-a716-446655440014', @PROJ3_CORR, 'draft', 350000.00, 'CNY', 'Controller Upgrade Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-003', 'SO-2024-003', @product_id, 50, 7000.00, 350000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-003', 'PRD-2024-003', @product_id, NULL, @PROJ3_CORR, 'planned', 50, 0, '2024-05-01', '2024-06-15', 'Upgrade version production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-003', 'PO-2024-003', @sup1, @PROJ3_CORR, 'approved', '2024-04-01', '2024-04-20', 120000.00, 'CNY', 'Components for upgrade', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-005', 'SUP-2024-003', '10000000-0000-0000-0000-000000000005', 50, 1200.00, 60000.00, NULL, NULL),
('POI-2024-006', 'SUP-2024-003', '10000000-0000-0000-0000-000000000004', 40, 1500.00, 60000.00, NULL, NULL);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-003-1', 'EVT-2024-003-1', 'project_created', 'project', @PROJ3_ID, @PROJ3_CORR, JSON_OBJECT('code', 'PROJ-2024-003'), @admin_user_id, '2024-02-25 09:00:00'),
('TE-2024-003-2', 'EVT-2024-003-2', 'purchase_order_approved', 'purchase_order', 'SUP-2024-003', @PROJ3_CORR, JSON_OBJECT('order_no', 'PO-2024-003'), @admin_user_id, '2024-04-01 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-021', 'sales_order', 'SO-2024-003', 'submit', 'draft', 'pending', @admin_user_id, 'Sales order submitted for approval', @now),
('APR-2024-022', 'purchase', 'SUP-2024-003', 'approve', 'pending', 'approved', @admin_user_id, 'Purchase order approved', @now);

-- =====================================================
-- Project 4: Industrial IoT Platform
-- Status: in_progress, Stage: production
-- =====================================================
SET @PROJ4_ID = 'a4000000-0000-0000-0000-000000000004';
SET @PROJ4_BATCH = 'a4000000-0000-0000-0000-000000000014';
SET @PROJ4_CORR = 'a4000000-0000-0000-0000-000000000024';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ4_ID, 'PROJ-2024-004', 'Industrial IoT Platform Project', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'production', @PROJ4_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ4_BATCH, 'BATCH-2024-004', @PROJ4_ID, @product_id, 'IoT Smart Controller', 150, 'pcs', 'standard', 'active', 'production', @PROJ4_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-004', 'CON-2024-004', 'IoT Platform Supply Contract', 'sales', 'execution', 'project', @PROJ4_ID, @PROJ4_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', @PROJ4_ID, 1200000.00, 'CNY', 'executing', '2024-01-20', '2024-02-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-004', 'SO-2024-004', '550e8400-e29b-41d4-a716-446655440015', @PROJ4_CORR, 'approved', 1200000.00, 'CNY', 'IoT Platform Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-004', 'SO-2024-004', @product_id, 150, 8000.00, 1200000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-004', 'PRD-2024-004', @product_id, NULL, @PROJ4_CORR, 'in_production', 150, 120, '2024-03-15', '2024-05-30', 'IoT Terminal Production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-004', 'PO-2024-004', @sup1, @PROJ4_CORR, 'received', '2024-03-01', '2024-03-20', 360000.00, 'CNY', 'IoT Components', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-007', 'SUP-2024-004', '10000000-0000-0000-0000-000000000004', 80, 2000.00, 160000.00, NULL, NULL),
('POI-2024-008', 'SUP-2024-004', '10000000-0000-0000-0000-000000000007', 100, 2000.00, 200000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-006', 'QI-2024-006', NULL, 'incoming', 'purchase_order', 'SUP-2024-004', @PROJ4_CORR, 'passed', 0, @admin_user_id, '2024-03-20 09:30:00', 1, '/reports/QI-2024-006.html', '/reports/QI-2024-006.pdf', 'Components inspection passed', @now),
('QI-2024-007', 'QI-2024-007', NULL, 'production', 'production_order', 'PO-2024-004', @PROJ4_CORR, 'passed', 3, @admin_user_id, '2024-04-25 13:00:00', 1, '/reports/QI-2024-007.html', '/reports/QI-2024-007.pdf', 'Mid-production QC', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('OO-2024-003', 'OUT-2024-003', @PROJ4_CORR, @mat_fg, @wh_fg, 120, 'BATCH-2024-004', 'completed', 'Partial delivery', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by, created_at)
VALUES
('SHIP-2024-003', 'SHIP-2024-003', 'SO-2024-004', @PROJ4_CORR, 'SF Express', 'SF9876543210', 'in_transit', '2024-04-28 11:00:00', '2024-05-03', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-004-1', 'PO-2024-004', 1, 50, 'First phase production', @admin_user_id, '2024-03-25'),
('WR-2024-004-2', 'PO-2024-004', 2, 70, 'Second phase production', @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-004-1', 'EVT-2024-004-1', 'project_created', 'project', @PROJ4_ID, @PROJ4_CORR, JSON_OBJECT('code', 'PROJ-2024-004'), @admin_user_id, '2024-01-15 09:00:00'),
('TE-2024-004-2', 'EVT-2024-004-2', 'production_in_progress', 'production_order', 'PO-2024-004', @PROJ4_CORR, JSON_OBJECT('order_no', 'PRD-2024-004', 'actual_qty', 120), @admin_user_id, '2024-04-25 17:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-007', 'sales_order', 'SO-2024-004', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-008', 'production', 'PO-2024-004', 'start', 'planned', 'in_production', @admin_user_id, 'Production in progress', @now);

-- =====================================================
-- Project 5: Power Module (fully completed with payment)
-- =====================================================
SET @PROJ5_ID = 'a5000000-0000-0000-0000-000000000005';
SET @PROJ5_BATCH = 'a5000000-0000-0000-0000-000000000015';
SET @PROJ5_CORR = 'a5000000-0000-0000-0000-000000000025';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ5_ID, 'PROJ-2024-005', 'Power Module Project', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', 'standard', 'completed', 'delivery', @PROJ5_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ5_BATCH, 'BATCH-2024-005', @PROJ5_ID, @product_id, 'Power Module Smart Controller', 300, 'pcs', 'standard', 'completed', 'delivery', @PROJ5_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-005', 'CON-2024-005', 'Power Module Supply Contract', 'sales', 'completed', 'project', @PROJ5_ID, @PROJ5_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', @PROJ5_ID, 900000.00, 'CNY', 'completed', '2024-01-10', '2024-01-25', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-005', 'SO-2024-005', '550e8400-e29b-41d4-a716-446655440014', @PROJ5_CORR, 'delivered', 900000.00, 'CNY', 'Power Module Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-005', 'SO-2024-005', @product_id, 300, 3000.00, 900000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-005', 'PRD-2024-005', @product_id, NULL, @PROJ5_CORR, 'completed', 300, 300, '2024-01-28', '2024-03-15', 'Power Module Production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-005', 'PO-2024-005', @sup2, @PROJ5_CORR, 'received', '2024-02-01', '2024-02-20', 270000.00, 'CNY', 'Power Components', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-009', 'SUP-2024-005', '10000000-0000-0000-0000-000000000004', 150, 1800.00, 270000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-008', 'QI-2024-008', NULL, 'final', 'production_order', 'PO-2024-005', @PROJ5_CORR, 'passed', 0, @admin_user_id, '2024-03-15 16:00:00', 1, '/reports/QI-2024-008.html', '/reports/QI-2024-008.pdf', 'Final inspection passed', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('OO-2024-004', 'OUT-2024-004', @PROJ5_CORR, @mat_fg, @wh_fg, 300, 'BATCH-2024-005', 'completed', 'Full delivery completed', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('SHIP-2024-004', 'SHIP-2024-004', 'SO-2024-005', @PROJ5_CORR, 'DHL', 'DHL1231231234', 'delivered', '2024-03-20 08:00:00', '2024-03-25', '2024-03-24 15:00:00', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-004-1', 'SHIP-2024-004', 'picked_up', 'Shanghai Warehouse', 'Package picked up', '2024-03-20 08:00:00'),
('ST-2024-004-2', 'SHIP-2024-004', 'delivered', 'Customer Address', 'Delivered to customer', '2024-03-24 15:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-004', 'SHIP-2024-004', 'Mr. Zhao', '2024-03-24 15:00:00', 'All items received in good condition', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('INV-2024-003', 'INV-2024-003', 'sales', 'sales_order', 'SO-2024-005', @PROJ5_CORR, '550e8400-e29b-41d4-a716-446655440014', 900000.00, 117000.00, 'CNY', 'paid', '2024-03-25', '2024-04-25', @admin_user_id, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-001', 'PAY-2024-001', 'INV-2024-003', 900000.00, 'bank_transfer', '2024-04-15 14:00:00', 'Full payment received', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-005-1', 'PO-2024-005', 1, 150, 'First phase production', @admin_user_id, '2024-02-15'),
('WR-2024-005-2', 'PO-2024-005', 2, 150, 'Second phase production', @admin_user_id, '2024-03-05');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-005-1', 'EVT-2024-005-1', 'project_completed', 'project', @PROJ5_ID, @PROJ5_CORR, JSON_OBJECT('code', 'PROJ-2024-005', 'status', 'completed'), @admin_user_id, '2024-03-24 15:00:00'),
('TE-2024-005-2', 'EVT-2024-005-2', 'payment_received', 'invoice', 'INV-2024-003', @PROJ5_CORR, JSON_OBJECT('amount', 900000, 'method', 'bank_transfer'), @admin_user_id, '2024-04-15 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-009', 'sales_order', 'SO-2024-005', 'approve', 'pending', 'approved', @admin_user_id, 'Order completed', @now),
('APR-2024-010', 'production', 'PO-2024-005', 'complete', 'in_production', 'completed', @admin_user_id, 'Production completed', @now),
('APR-2024-011', 'shipment', 'SHIP-2024-004', 'approve', 'pending', 'approved', @admin_user_id, 'Delivered', @now);

-- =====================================================
-- Project 6: Sensor Network System
-- =====================================================
SET @PROJ6_ID = 'a6000000-0000-0000-0000-000000000006';
SET @PROJ6_BATCH = 'a6000000-0000-0000-0000-000000000016';
SET @PROJ6_CORR = 'a6000000-0000-0000-0000-000000000026';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ6_ID, 'PROJ-2024-006', 'Sensor Network System', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'qc', @PROJ6_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ6_BATCH, 'BATCH-2024-006', @PROJ6_ID, @product_id, 'Sensor Network Controller', 80, 'pcs', 'standard', 'active', 'qc', @PROJ6_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-006', 'CON-2024-006', 'Sensor Network Contract', 'sales', 'execution', 'project', @PROJ6_ID, @PROJ6_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', @PROJ6_ID, 640000.00, 'CNY', 'executing', '2024-02-15', '2024-03-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-006', 'SO-2024-006', '550e8400-e29b-41d4-a716-446655440015', @PROJ6_CORR, 'approved', 640000.00, 'CNY', 'Sensor Network Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-006', 'SO-2024-006', @product_id, 80, 8000.00, 640000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-006', 'PRD-2024-006', @product_id, NULL, @PROJ6_CORR, 'in_production', 80, 80, '2024-03-10', '2024-04-25', 'Sensor Network Production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-006', 'PO-2024-006', @sup1, @PROJ6_CORR, 'received', '2024-03-05', '2024-03-25', 192000.00, 'CNY', 'Sensor Components', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-010', 'SUP-2024-006', '10000000-0000-0000-0000-000000000007', 60, 1600.00, 96000.00, NULL, NULL),
('POI-2024-011', 'SUP-2024-006', '10000000-0000-0000-0000-000000000008', 80, 1200.00, 96000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-009', 'QI-2024-009', NULL, 'incoming', 'purchase_order', 'SUP-2024-006', @PROJ6_CORR, 'passed', 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-009.html', '/reports/QI-2024-009.pdf', 'Incoming inspection passed', @now),
('QI-2024-010', 'QI-2024-010', NULL, 'final', 'production_order', 'PO-2024-006', @PROJ6_CORR, 'passed', 1, @admin_user_id, '2024-04-25 14:00:00', 1, '/reports/QI-2024-010.html', '/reports/QI-2024-010.pdf', 'Final inspection passed', @now);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-006-1', 'EVT-2024-006-1', 'project_created', 'project', @PROJ6_ID, @PROJ6_CORR, JSON_OBJECT('code', 'PROJ-2024-006'), @admin_user_id, '2024-02-10 09:00:00'),
('TE-2024-006-2', 'EVT-2024-006-2', 'production_completed', 'production_order', 'PO-2024-006', @PROJ6_CORR, JSON_OBJECT('order_no', 'PRD-2024-006', 'actual_qty', 80), @admin_user_id, '2024-04-25 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-012', 'sales_order', 'SO-2024-006', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-013', 'production', 'PO-2024-006', 'complete', 'in_production', 'completed', @admin_user_id, 'Production done, pending QC', @now);

-- =====================================================
-- Project 7: Cable Assembly Project
-- =====================================================
SET @PROJ7_ID = 'a7000000-0000-0000-0000-000000000007';
SET @PROJ7_BATCH = 'a7000000-0000-0000-0000-000000000017';
SET @PROJ7_CORR = 'a7000000-0000-0000-0000-000000000027';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ7_ID, 'PROJ-2024-007', 'Cable Assembly Project', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', 'standard', 'in_progress', 'procurement', @PROJ7_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ7_BATCH, 'BATCH-2024-007', @PROJ7_ID, @product_id, 'Cable Assembly Controller', 500, 'pcs', 'standard', 'active', 'procurement', @PROJ7_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-007', 'CON-2024-007', 'Cable Assembly Supply Contract', 'sales', 'execution', 'project', @PROJ7_ID, @PROJ7_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', @PROJ7_ID, 250000.00, 'CNY', 'executing', '2024-03-01', '2024-03-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-007', 'SO-2024-007', '550e8400-e29b-41d4-a716-446655440014', @PROJ7_CORR, 'approved', 250000.00, 'CNY', 'Cable Assembly Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-007', 'SO-2024-007', @product_id, 500, 500.00, 250000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-007', 'PRD-2024-007', @product_id, NULL, @PROJ7_CORR, 'planned', 500, 0, '2024-05-01', '2024-06-15', 'Cable assembly scheduled', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-007', 'PO-2024-007', @sup1, @PROJ7_CORR, 'approved', '2024-04-01', '2024-04-15', 75000.00, 'CNY', 'Cable Materials', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-012', 'SUP-2024-007', '10000000-0000-0000-0000-000000000005', 50, 1500.00, 75000.00, NULL, NULL);

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-023', 'sales_order', 'SO-2024-007', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-024', 'purchase', 'SUP-2024-007', 'approve', 'pending', 'approved', @admin_user_id, 'Purchase approved', @now);

-- =====================================================
-- Project 8: Housing Assembly Project
-- =====================================================
SET @PROJ8_ID = 'a8000000-0000-0000-0000-000000000008';
SET @PROJ8_BATCH = 'a8000000-0000-0000-0000-000000000018';
SET @PROJ8_CORR = 'a8000000-0000-0000-0000-000000000028';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ8_ID, 'PROJ-2024-008', 'Housing Assembly Project', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'production', @PROJ8_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ8_BATCH, 'BATCH-2024-008', @PROJ8_ID, @product_id, 'Housing Controller', 120, 'pcs', 'standard', 'active', 'production', @PROJ8_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-008', 'CON-2024-008', 'Housing Assembly Contract', 'sales', 'execution', 'project', @PROJ8_ID, @PROJ8_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', @PROJ8_ID, 360000.00, 'CNY', 'executing', '2024-02-20', '2024-03-05', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-008', 'SO-2024-008', '550e8400-e29b-41d4-a716-446655440015', @PROJ8_CORR, 'approved', 360000.00, 'CNY', 'Housing Assembly Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-008', 'SO-2024-008', @product_id, 120, 3000.00, 360000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-008', 'PRD-2024-008', @product_id, NULL, @PROJ8_CORR, 'in_production', 120, 90, '2024-03-08', '2024-04-30', 'Housing production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-008', 'PO-2024-008', @sup2, @PROJ8_CORR, 'received', '2024-02-25', '2024-03-15', 108000.00, 'CNY', 'Housing Materials', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-013', 'SUP-2024-008', '10000000-0000-0000-0000-000000000004', 60, 1800.00, 108000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-011', 'QI-2024-011', NULL, 'incoming', 'purchase_order', 'SUP-2024-008', @PROJ8_CORR, 'passed', 0, @admin_user_id, '2024-03-15 09:00:00', 1, '/reports/QI-2024-011.html', '/reports/QI-2024-011.pdf', 'Materials inspection passed', @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-008-1', 'PO-2024-008', 1, 50, 'First phase production', @admin_user_id, '2024-03-20'),
('WR-2024-008-2', 'PO-2024-008', 2, 40, 'Second phase production', @admin_user_id, '2024-04-10');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-014', 'sales_order', 'SO-2024-008', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-015', 'production', 'PO-2024-008', 'start', 'planned', 'in_production', @admin_user_id, 'Production in progress', @now);

-- =====================================================
-- Project 9: Circuit Board Project (fully completed)
-- =====================================================
SET @PROJ9_ID = 'a9000000-0000-0000-0000-000000000009';
SET @PROJ9_BATCH = 'a9000000-0000-0000-0000-000000000019';
SET @PROJ9_CORR = 'a9000000-0000-0000-0000-000000000029';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ9_ID, 'PROJ-2024-009', 'Circuit Board Project', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', 'standard', 'completed', 'delivery', @PROJ9_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ9_BATCH, 'BATCH-2024-009', @PROJ9_ID, @product_id, 'Circuit Board Controller', 200, 'pcs', 'standard', 'completed', 'delivery', @PROJ9_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-009', 'CON-2024-009', 'Circuit Board Supply Contract', 'sales', 'completed', 'project', @PROJ9_ID, @PROJ9_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', 'Beijing Technology Co.', @PROJ9_ID, 400000.00, 'CNY', 'completed', '2024-01-05', '2024-01-20', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-009', 'SO-2024-009', '550e8400-e29b-41d4-a716-446655440014', @PROJ9_CORR, 'delivered', 400000.00, 'CNY', 'Circuit Board Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-009', 'SO-2024-009', @product_id, 200, 2000.00, 400000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-009', 'PRD-2024-009', @product_id, NULL, @PROJ9_CORR, 'completed', 200, 200, '2024-01-22', '2024-03-01', 'Circuit board production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-009', 'PO-2024-009', @sup2, @PROJ9_CORR, 'received', '2024-01-25', '2024-02-10', 120000.00, 'CNY', 'PCB Materials', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-014', 'SUP-2024-009', '10000000-0000-0000-0000-000000000006', 40, 3000.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-013', 'QI-2024-013', NULL, 'final', 'production_order', 'PO-2024-009', @PROJ9_CORR, 'passed', 0, @admin_user_id, '2024-03-01 15:00:00', 1, '/reports/QI-2024-013.html', '/reports/QI-2024-013.pdf', 'Final inspection passed', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('OO-2024-005', 'OUT-2024-005', @PROJ9_CORR, @mat_fg, @wh_fg, 200, 'BATCH-2024-009', 'completed', 'Full delivery', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('SHIP-2024-005', 'SHIP-2024-005', 'SO-2024-009', @PROJ9_CORR, 'SF Express', 'SF5556667778', 'delivered', '2024-03-05 09:00:00', '2024-03-10', '2024-03-09 11:30:00', @admin_user_id, @now);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-005', 'SHIP-2024-005', 'Mr. Liu', '2024-03-09 11:30:00', 'Received in good condition', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('INV-2024-004', 'INV-2024-004', 'sales', 'sales_order', 'SO-2024-009', @PROJ9_CORR, '550e8400-e29b-41d4-a716-446655440014', 400000.00, 52000.00, 'CNY', 'paid', '2024-03-10', '2024-04-10', @admin_user_id, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-002', 'PAY-2024-002', 'INV-2024-004', 400000.00, 'bank_transfer', '2024-03-30 10:00:00', 'Full payment received', @admin_user_id, @now);

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-016', 'sales_order', 'SO-2024-009', 'approve', 'pending', 'approved', @admin_user_id, 'Order completed', @now),
('APR-2024-017', 'production', 'PO-2024-009', 'complete', 'in_production', 'completed', @admin_user_id, 'Production completed', @now),
('APR-2024-018', 'shipment', 'SHIP-2024-005', 'approve', 'pending', 'approved', @admin_user_id, 'Delivered', @now);

-- =====================================================
-- Project 10: Control System Integration
-- =====================================================
SET @PROJ10_ID = 'aa000000-0000-0000-0000-00000000000a';
SET @PROJ10_BATCH = 'aa000000-0000-0000-0000-00000000001a';
SET @PROJ10_CORR = 'aa000000-0000-0000-0000-00000000002a';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ10_ID, 'PROJ-2024-010', 'Control System Integration', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'production', @PROJ10_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ10_BATCH, 'BATCH-2024-010', @PROJ10_ID, @product_id, 'Integrated Control System', 30, 'sets', 'standard', 'active', 'production', @PROJ10_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('CON-2024-010', 'CON-2024-010', 'Control System Integration Contract', 'sales', 'execution', 'project', @PROJ10_ID, @PROJ10_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', 'Guangzhou Smart Manufacturing', @PROJ10_ID, 1500000.00, 'CNY', 'executing', '2024-02-25', '2024-03-10', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('SO-2024-010', 'SO-2024-010', '550e8400-e29b-41d4-a716-446655440015', @PROJ10_CORR, 'approved', 1500000.00, 'CNY', 'Control System Integration Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-010', 'SO-2024-010', @product_id, 30, 50000.00, 1500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('PO-2024-010', 'PRD-2024-010', @product_id, NULL, @PROJ10_CORR, 'in_production', 30, 20, '2024-03-15', '2024-06-15', 'Control system integration', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('SUP-2024-010', 'PO-2024-010', @sup1, @PROJ10_CORR, 'received', '2024-03-05', '2024-03-25', 450000.00, 'CNY', 'System Components', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-015', 'SUP-2024-010', '10000000-0000-0000-0000-000000000004', 50, 4500.00, 225000.00, NULL, NULL),
('POI-2024-016', 'SUP-2024-010', '10000000-0000-0000-0000-000000000006', 30, 5000.00, 150000.00, NULL, NULL),
('POI-2024-017', 'SUP-2024-010', '10000000-0000-0000-0000-000000000007', 20, 3750.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('QI-2024-014', 'QI-2024-014', NULL, 'incoming', 'purchase_order', 'SUP-2024-010', @PROJ10_CORR, 'passed', 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-014.html', '/reports/QI-2024-014.pdf', 'Components inspection passed', @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-010-1', 'PO-2024-010', 1, 10, 'First integration batch', @admin_user_id, '2024-04-05'),
('WR-2024-010-2', 'PO-2024-010', 2, 10, 'Second integration batch', @admin_user_id, '2024-05-05');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-019', 'sales_order', 'SO-2024-010', 'approve', 'pending', 'approved', @admin_user_id, 'Order approved', @now),
('APR-2024-020', 'production', 'PO-2024-010', 'start', 'planned', 'in_production', @admin_user_id, 'Production in progress', @now);

-- =====================================================
-- Batch Lineage Events
-- =====================================================
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_by, created_at)
VALUES
('BLE-2024-001', 'create', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 100, 'Initial batch creation', @admin_user_id, '2024-01-10 09:30:00'),
('BLE-2024-002', 'split', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 85, 'Split for outbound', @admin_user_id, '2024-04-20 09:00:00'),
('BLE-2024-003', 'create', JSON_ARRAY(@PROJ2_BATCH), @PROJ2_BATCH, @PROJ2_ID, 200, 'Initial batch creation', @admin_user_id, '2024-01-25 09:30:00'),
('BLE-2024-004', 'create', JSON_ARRAY(@PROJ5_BATCH), @PROJ5_BATCH, @PROJ5_ID, 300, 'Initial batch creation', @admin_user_id, '2024-01-10 09:30:00');

-- =====================================================
-- Verification Summary
-- =====================================================
SELECT '== Final Data Summary ==' as section;
SELECT 'Projects' as entity, COUNT(*) as count FROM projects WHERE code LIKE 'PROJ-2024-%';
SELECT 'Goods Batches' as entity, COUNT(*) as count FROM goods_batches WHERE lot_no LIKE 'BATCH-2024-%';
SELECT 'Contracts' as entity, COUNT(*) as count FROM contracts WHERE contract_no LIKE 'CON-2024-%';
SELECT 'Sales Orders' as entity, COUNT(*) as count FROM sales_orders WHERE order_no LIKE 'SO-2024-%';
SELECT 'Purchase Orders' as entity, COUNT(*) as count FROM purchase_orders WHERE order_no LIKE 'PO-2024-%';
SELECT 'Production Orders' as entity, COUNT(*) as count FROM production_orders WHERE order_no LIKE 'PRD-2024-%';
SELECT 'Work Reports' as entity, COUNT(*) as count FROM work_reports WHERE id LIKE 'WR-2024-%';
SELECT 'Quality Inspections' as entity, COUNT(*) as count FROM quality_inspections WHERE inspection_no LIKE 'QI-2024-%';
SELECT 'Outbound Orders' as entity, COUNT(*) as count FROM outbound_orders WHERE doc_no LIKE 'OUT-2024-%';
SELECT 'Inventory Transactions' as entity, COUNT(*) as count FROM inventory_transactions WHERE transaction_no LIKE 'IT-2024-%';
SELECT 'Shipments' as entity, COUNT(*) as count FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%';
SELECT 'Shipment Tracks' as entity, COUNT(*) as count FROM shipment_tracks WHERE id LIKE 'ST-2024-%';
SELECT 'Delivery Confirmations' as entity, COUNT(*) as count FROM delivery_confirmations WHERE id LIKE 'DC-2024-%';
SELECT 'Invoices' as entity, COUNT(*) as count FROM invoices WHERE invoice_no LIKE 'INV-2024-%';
SELECT 'Payments' as entity, COUNT(*) as count FROM payments WHERE payment_no LIKE 'PAY-2024-%';
SELECT 'Approval Records' as entity, COUNT(*) as count FROM approval_records WHERE id LIKE 'APR-2024-%';
SELECT 'Traceability Events' as entity, COUNT(*) as count FROM traceability_events WHERE event_id LIKE 'EVT-2024-%';
SELECT 'Batch Lineage Events' as entity, COUNT(*) as count FROM batch_lineage_events WHERE id LIKE 'BLE-2024-%';
