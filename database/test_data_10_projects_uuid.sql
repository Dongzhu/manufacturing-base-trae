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
('550e8400-e29b-41d4-a716-446655440014', 'CUST-BJ', '北京科技有限公司', 'Mr. Wang', '13800001111', 'Beijing'),
('550e8400-e29b-41d4-a716-446655440015', 'CUST-GZ', '广州智能制造有限公司', 'Mr. Li', '13900002222', 'Guangzhou');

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
-- Project 1: 智能控制器生产
-- Status: in_progress, Stage: production
-- =====================================================
SET @PROJ1_ID = 'a1000000-0000-0000-0000-000000000001';
SET @PROJ1_BATCH = 'a1000000-0000-0000-0000-000000000011';
SET @PROJ1_CORR = 'a1000000-0000-0000-0000-000000000021';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ1_ID, '994257c9-2ece-45d1-8f84-0603ea0b4edc', '智能控制器生产项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', '进行中', '生产', @PROJ1_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ1_BATCH, '32904bfc-d4b5-4bea-8b21-f84204da1541', @PROJ1_ID, @product_id, '智能控制器V3', 100, 'pcs', 'standard', '活跃', '生产', @PROJ1_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('1fd35f1c-95ec-4497-809c-820b18b3f574', '1fd35f1c-95ec-4497-809c-820b18b3f574', '智能控制器供货合同', 'sales', 'execution', 'project', @PROJ1_ID, @PROJ1_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', @PROJ1_ID, 500000.00, 'CNY', '执行中', '2024-01-15', '2024-02-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('6621727e-05d4-4c5a-82b9-498877fd1822', '6621727e-05d4-4c5a-82b9-498877fd1822', '550e8400-e29b-41d4-a716-446655440014', @PROJ1_CORR, '已审批', 500000.00, 'CNY', '智能控制器批量订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('3af22836-84ae-42a1-80ed-d130b2d90359', '6621727e-05d4-4c5a-82b9-498877fd1822', @product_id, 100, 5000.00, 500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('d0276bec-6bc9-496f-8893-cd8f8b479dd6', '090f37c2-ec2b-458d-84c5-94fb55bdf582', @product_id, NULL, @PROJ1_CORR, '生产中', 100, 85, '2024-03-01', '2024-04-15', '智能控制器生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('6232afda-a1fd-4ec4-8c79-d031b395d595', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', @sup1, @PROJ1_CORR, '已入库', '2024-02-20', '2024-03-10', 150000.00, 'CNY', '电子元器件采购', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('482eca6b-a79f-42c8-82e5-9981778bdca5', '6232afda-a1fd-4ec4-8c79-d031b395d595', '10000000-0000-0000-0000-000000000004', 50, 1500.00, 75000.00, NULL, NULL),
('5f41df7b-ace6-4880-8cd9-548cb807efa6', '6232afda-a1fd-4ec4-8c79-d031b395d595', '10000000-0000-0000-0000-000000000006', 30, 2500.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('1ad9c7ba-d198-49e2-89eb-0298fd31ea87', '1ad9c7ba-d198-49e2-89eb-0298fd31ea87', NULL, '来料', 'purchase_order', '6232afda-a1fd-4ec4-8c79-d031b395d595', @PROJ1_CORR, 'passed', 0, @admin_user_id, '2024-03-10 10:00:00', 1, '/reports/QI-2024-001.html', '/reports/QI-2024-001.pdf', '来料检验合格', @now),
('a16e2a17-e699-41e7-839f-4fe66ede5718', 'a16e2a17-e699-41e7-839f-4fe66ede5718', NULL, '生产', 'production_order', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', @PROJ1_CORR, 'passed', 2, @admin_user_id, '2024-04-10 14:30:00', 1, '/reports/QI-2024-002.html', '/reports/QI-2024-002.pdf', '生产质检通过，少量瑕疵', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('ef481180-ce9c-420c-8b9d-9525123558dd', 'cbca829a-314f-40d6-8154-eda6ef776737', @PROJ1_CORR, @mat_fg, @wh_fg, 85, '32904bfc-d4b5-4bea-8b21-f84204da1541', '已完成', '成品出库', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by, created_at)
VALUES
('60a22f42-7262-4ddb-8361-df70785ac53e', '60a22f42-7262-4ddb-8361-df70785ac53e', '6621727e-05d4-4c5a-82b9-498877fd1822', @PROJ1_CORR, 'SF Express', 'SF1234567890', '已发货', '2024-04-20 09:00:00', '2024-04-25', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('4406f659-97e5-4e88-8ad0-08823e4039a4', '60a22f42-7262-4ddb-8361-df70785ac53e', '已揽收', '北京仓库', '包裹已揽收', '2024-04-20 09:00:00'),
('4b43c348-6d83-4f8e-808d-f07a7d94ef5e', '60a22f42-7262-4ddb-8361-df70785ac53e', '运输中', '北京转运中心', '离开始发地', '2024-04-21 14:00:00'),
('c3dc554a-33ac-47fb-8462-d8d272290bcf', '60a22f42-7262-4ddb-8361-df70785ac53e', '已发货', '客户地址', '已送达客户', '2024-04-25 10:30:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('e7852227-9920-44fc-8699-64450e8589ec', '60a22f42-7262-4ddb-8361-df70785ac53e', 'Mr. Wang', '2024-04-25 10:30:00', '签收，货物完好', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('a411ac06-fbdf-4800-891e-be77374d57d5', 'a411ac06-fbdf-4800-891e-be77374d57d5', 'sales', 'sales_order', '6621727e-05d4-4c5a-82b9-498877fd1822', @PROJ1_CORR, '550e8400-e29b-41d4-a716-446655440014', 500000.00, 65000.00, 'CNY', '已开具', '2024-04-25', '2024-05-25', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('41b94403-8ce5-447a-8004-88cfab5bde2d', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', 1, 30, 'First batch assembly completed', @admin_user_id, '2024-03-10'),
('658c8aa4-9247-4473-8f48-3871def41b94', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', 2, 30, 'Second batch assembly completed', @admin_user_id, '2024-03-25'),
('9f4dedd4-c275-437d-8e03-4214934207fe', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', 3, 25, 'Final batch assembly completed', @admin_user_id, '2024-04-05');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES
('1a4aa320-d208-40fb-8db1-8062817da9ca', '1a4aa320-d208-40fb-8db1-8062817da9ca', '10000000-0000-0000-0000-000000000004', @wh_raw, '32904bfc-d4b5-4bea-8b21-f84204da1541', '入库', 50, 'purchase_order', '6232afda-a1fd-4ec4-8c79-d031b395d595', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', @admin_user_id, '2024-03-10'),
('520f7d70-4da4-4884-8395-1037b577c9bd', '520f7d70-4da4-4884-8395-1037b577c9bd', @mat_fg, @wh_fg, '32904bfc-d4b5-4bea-8b21-f84204da1541', '出库', 85, 'outbound_order', 'ef481180-ce9c-420c-8b9d-9525123558dd', 'cbca829a-314f-40d6-8154-eda6ef776737', @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('e2945207-eaab-486a-8a52-3e5b9eaa0519', '20dd9475-33c5-472f-8cc8-1742d4c61f0b', 'project_created', 'project', @PROJ1_ID, @PROJ1_CORR, JSON_OBJECT('code', '994257c9-2ece-45d1-8f84-0603ea0b4edc', 'name', '智能控制器生产项目'), @admin_user_id, '2024-01-10 09:00:00'),
('6a0b2f84-60bd-49e7-8a6e-5186763d15b8', 'f34f6bd5-3fb0-4cef-8eb5-d4377b37a3d8', 'sales_order_created', 'sales_order', '6621727e-05d4-4c5a-82b9-498877fd1822', @PROJ1_CORR, JSON_OBJECT('order_no', '6621727e-05d4-4c5a-82b9-498877fd1822', 'amount', 500000), @admin_user_id, '2024-01-20 10:00:00'),
('c9b8d46c-bb85-4cda-87d0-e5a775612f5b', '33327d3f-f103-41e1-8e6d-601d383394e2', 'purchase_order_received', 'purchase_order', '6232afda-a1fd-4ec4-8c79-d031b395d595', @PROJ1_CORR, JSON_OBJECT('order_no', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', 'status', '已入库'), @admin_user_id, '2024-03-10 14:00:00'),
('f22e6257-da1e-4f81-8f44-dcb970a8f5c1', '9d6ab134-678d-4f41-8be9-e5e535c7f2b2', 'production_started', 'production_order', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', @PROJ1_CORR, JSON_OBJECT('order_no', '090f37c2-ec2b-458d-84c5-94fb55bdf582', 'qty', 100), @admin_user_id, '2024-03-01 08:00:00'),
('d557c6fe-5292-471f-8df9-a953637f6792', '411b07e7-0d5f-42a9-87ba-1c3c0c9511cf', 'shipment_delivered', 'shipment', '60a22f42-7262-4ddb-8361-df70785ac53e', @PROJ1_CORR, JSON_OBJECT('shipment_no', '60a22f42-7262-4ddb-8361-df70785ac53e', 'status', '已发货'), @admin_user_id, '2024-04-25 10:30:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('492d59eb-4d82-47e4-80eb-63e3ee2c625e', 'sales_order', '6621727e-05d4-4c5a-82b9-498877fd1822', 'approve', '待处理', '已审批', @admin_user_id, '销售订单已审批', @now),
('68803e42-1755-4dc3-8b89-acbd3a5f0d63', '生产', 'd0276bec-6bc9-496f-8893-cd8f8b479dd6', 'start', '已排程', '生产中', @admin_user_id, '生产已启动', @now),
('4f5bd23e-9693-43a5-8d83-81fbeeaec178', 'shipment', '60a22f42-7262-4ddb-8361-df70785ac53e', 'approve', '待处理', '已审批', @admin_user_id, '发货单已审批', @now);

-- =====================================================
-- Project 2: Industrial Sensor Terminal
-- Status: in_progress, Stage: delivery
-- =====================================================
SET @PROJ2_ID = 'a2000000-0000-0000-0000-000000000002';
SET @PROJ2_BATCH = 'a2000000-0000-0000-0000-000000000012';
SET @PROJ2_CORR = 'a2000000-0000-0000-0000-000000000022';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ2_ID, 'ed4b130e-42d2-42b5-8af7-016bdafa6a12', '工业传感器终端项目', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', 'standard', '进行中', '配送', @PROJ2_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ2_BATCH, '86492787-dab9-4d46-8eb9-bc83e6804b1d', @PROJ2_ID, @product_id, '智能控制器V3', 200, 'pcs', 'standard', '活跃', '配送', @PROJ2_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('97710d33-f82d-442b-8548-ac1b4f265f94', '97710d33-f82d-442b-8548-ac1b4f265f94', '传感器终端供货合同', 'sales', 'execution', 'project', @PROJ2_ID, @PROJ2_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', @PROJ2_ID, 800000.00, 'CNY', '执行中', '2024-02-01', '2024-02-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('b715b0cf-0892-41ee-8ff8-d6e3eecf3367', 'b715b0cf-0892-41ee-8ff8-d6e3eecf3367', '550e8400-e29b-41d4-a716-446655440015', @PROJ2_CORR, '已审批', 800000.00, 'CNY', '传感器终端订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('40ced490-7a00-4665-8ab1-98e6f1175ffb', 'b715b0cf-0892-41ee-8ff8-d6e3eecf3367', @product_id, 200, 4000.00, 800000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('d2f85e7a-8848-40c8-8460-33411335660b', '43f7aad4-0cfd-4184-80c2-812954a5934b', @product_id, NULL, @PROJ2_CORR, '已完成', 200, 200, '2024-02-20', '2024-04-01', '传感器终端生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('6fb69cfc-edd2-489f-8058-065d925aea20', 'd2f85e7a-8848-40c8-8460-33411335660b', @sup2, @PROJ2_CORR, '已入库', '2024-02-25', '2024-03-15', 240000.00, 'CNY', '传感器元器件采购', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('3c36c729-980f-4c93-8472-aa9d604eab44', '6fb69cfc-edd2-489f-8058-065d925aea20', '10000000-0000-0000-0000-000000000007', 100, 1200.00, 120000.00, NULL, NULL),
('94495678-d2eb-4635-8671-54be0fc65019', '6fb69cfc-edd2-489f-8058-065d925aea20', '10000000-0000-0000-0000-000000000008', 100, 1200.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('8f90de95-e4f6-49dd-85b9-4c3d2da4391b', '8f90de95-e4f6-49dd-85b9-4c3d2da4391b', NULL, '来料', 'purchase_order', '6fb69cfc-edd2-489f-8058-065d925aea20', @PROJ2_CORR, 'passed', 1, @admin_user_id, '2024-03-15 11:00:00', 1, '/reports/QI-2024-003.html', '/reports/QI-2024-003.pdf', '来料检验合格', @now),
('db87c5e2-bbd1-4c3d-8877-9410cb138e8c', 'db87c5e2-bbd1-4c3d-8877-9410cb138e8c', NULL, '终检', 'production_order', 'd2f85e7a-8848-40c8-8460-33411335660b', @PROJ2_CORR, 'passed', 0, @admin_user_id, '2024-04-01 15:00:00', 1, '/reports/QI-2024-004.html', '/reports/QI-2024-004.pdf', '终检合格', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('c4454601-4bd0-4316-8816-28ec512efab0', 'bc2798d8-c57f-4e77-82c3-a78071f8477c', @PROJ2_CORR, @mat_fg, @wh_fg, 200, '86492787-dab9-4d46-8eb9-bc83e6804b1d', '已完成', 'Finished goods delivery', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('190fcf20-9015-46b4-8ab9-a3d4f80860f8', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', 'b715b0cf-0892-41ee-8ff8-d6e3eecf3367', @PROJ2_CORR, 'DHL', 'DHL9876543210', '已发货', '2024-04-05 10:00:00', '2024-04-10', '2024-04-09 14:00:00', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('edf26040-255a-483e-8be3-afcb310ac85c', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', '已揽收', 'Shenzhen Warehouse', '包裹已揽收', '2024-04-05 10:00:00'),
('c88bfea3-a4ad-45f3-889c-3e40077adca3', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', '运输中', 'Guangzhou Hub', '已送达客户', '2024-04-09 14:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('ece11a67-18cf-4119-8b2c-cfc84ea6e103', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', 'Mr. Li', '2024-04-09 14:00:00', 'Signed by customer', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('0ee1d224-a47d-470e-8053-22882be4e92a', '0ee1d224-a47d-470e-8053-22882be4e92a', 'sales', 'sales_order', 'b715b0cf-0892-41ee-8ff8-d6e3eecf3367', @PROJ2_CORR, '550e8400-e29b-41d4-a716-446655440015', 800000.00, 104000.00, 'CNY', '已开具', '2024-04-10', '2024-05-10', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('190d681d-9586-43d2-843f-9537cf89403c', 'd2f85e7a-8848-40c8-8460-33411335660b', 1, 80, 'First batch production', @admin_user_id, '2024-02-28'),
('2f44b98f-1dd5-47ed-8a9c-031cd1bfa4c1', 'd2f85e7a-8848-40c8-8460-33411335660b', 2, 80, 'Second batch production', @admin_user_id, '2024-03-15'),
('5a2d5450-582f-4add-8dd7-875b52910154', 'd2f85e7a-8848-40c8-8460-33411335660b', 3, 40, 'Final batch production', @admin_user_id, '2024-03-28');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('66d25146-0ad0-4247-8d0e-204f2b01ef05', '886d55de-7d2c-4dfb-8893-56c237e04c1d', 'project_created', 'project', @PROJ2_ID, @PROJ2_CORR, JSON_OBJECT('code', 'ed4b130e-42d2-42b5-8af7-016bdafa6a12'), @admin_user_id, '2024-01-25 09:00:00'),
('9679942b-5ba5-4eaa-82bc-2a4364640394', 'b239c93d-d99c-406d-8e81-382197ced107', 'production_completed', 'production_order', 'd2f85e7a-8848-40c8-8460-33411335660b', @PROJ2_CORR, JSON_OBJECT('order_no', '43f7aad4-0cfd-4184-80c2-812954a5934b', 'qty', 200), @admin_user_id, '2024-04-01 17:00:00'),
('87561ef5-c9a1-4c04-816a-37f350b699e3', '82fae070-8c22-4b53-8abc-36b19057c387', 'shipment_delivered', 'shipment', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', @PROJ2_CORR, JSON_OBJECT('shipment_no', '190fcf20-9015-46b4-8ab9-a3d4f80860f8'), @admin_user_id, '2024-04-09 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('ddda45dd-a593-46f3-8d10-894967195110', 'sales_order', 'b715b0cf-0892-41ee-8ff8-d6e3eecf3367', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('0dd72589-6fbc-482d-8ec9-f40d52ca823f', '生产', 'd2f85e7a-8848-40c8-8460-33411335660b', 'complete', '生产中', '已完成', @admin_user_id, '生产已完成', @now),
('6b26ce4f-34ce-4cae-82b8-7c89ccefae47', 'shipment', '190fcf20-9015-46b4-8ab9-a3d4f80860f8', 'approve', '待处理', '已审批', @admin_user_id, 'Delivery completed', @now);

-- =====================================================
-- Project 3: 智能控制器升级版
-- Status: planning, Stage: procurement
-- =====================================================
SET @PROJ3_ID = 'a3000000-0000-0000-0000-000000000003';
SET @PROJ3_BATCH = 'a3000000-0000-0000-0000-000000000013';
SET @PROJ3_CORR = 'a3000000-0000-0000-0000-000000000023';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ3_ID, '80fbd422-40f3-487b-8aca-0834404f05a9', '智能控制器升级项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', '计划中', '采购', @PROJ3_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ3_BATCH, '1bf0f988-246d-47d7-8ad0-e6443900eaf3', @PROJ3_ID, @product_id, '智能控制器V3 Upgrade', 50, 'pcs', 'standard', '活跃', '采购', @PROJ3_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('469c6353-56ad-4e68-8c4f-67902f412f3d', '469c6353-56ad-4e68-8c4f-67902f412f3d', '智能控制器升级版 Contract', 'sales', 'negotiation', 'project', @PROJ3_ID, @PROJ3_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', @PROJ3_ID, 350000.00, 'CNY', '待处理', '2024-03-01', '2024-03-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('f571f5e2-240a-4025-8e1f-95890d523232', 'f571f5e2-240a-4025-8e1f-95890d523232', '550e8400-e29b-41d4-a716-446655440014', @PROJ3_CORR, '草稿', 350000.00, 'CNY', '控制器升级订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('61184dc0-2d7c-4d18-8350-4c3d412b5b8a', 'f571f5e2-240a-4025-8e1f-95890d523232', @product_id, 50, 7000.00, 350000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('5339fd0f-b3a4-43ff-8525-473e81bd0709', '483fddee-71fd-4e0c-8c95-eb60808399d0', @product_id, NULL, @PROJ3_CORR, '已排程', 50, 0, '2024-05-01', '2024-06-15', 'Upgrade version production', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('93d674a2-cc9b-402d-8cdd-57ddd7e2f469', '5339fd0f-b3a4-43ff-8525-473e81bd0709', @sup1, @PROJ3_CORR, '已审批', '2024-04-01', '2024-04-20', 120000.00, 'CNY', 'Components for upgrade', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('6e122e75-94b0-4d69-87c7-52d01c621720', '93d674a2-cc9b-402d-8cdd-57ddd7e2f469', '10000000-0000-0000-0000-000000000005', 50, 1200.00, 60000.00, NULL, NULL),
('b2564262-9c55-4858-8790-857d13cf5828', '93d674a2-cc9b-402d-8cdd-57ddd7e2f469', '10000000-0000-0000-0000-000000000004', 40, 1500.00, 60000.00, NULL, NULL);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('9586de04-6c8b-46c1-873e-41f797c49694', '52b6ad8f-4e1b-4c90-8fdf-b9d76513a4ea', 'project_created', 'project', @PROJ3_ID, @PROJ3_CORR, JSON_OBJECT('code', '80fbd422-40f3-487b-8aca-0834404f05a9'), @admin_user_id, '2024-02-25 09:00:00'),
('63c1b39b-2ed2-4f82-8941-5a29168dc52f', '068d339d-14d4-4108-8c20-f0142ab3e62f', 'purchase_order_approved', 'purchase_order', '93d674a2-cc9b-402d-8cdd-57ddd7e2f469', @PROJ3_CORR, JSON_OBJECT('order_no', '5339fd0f-b3a4-43ff-8525-473e81bd0709'), @admin_user_id, '2024-04-01 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('568811fb-4581-4a27-8b2c-6a03ba0ff0bc', 'sales_order', 'f571f5e2-240a-4025-8e1f-95890d523232', 'submit', '草稿', '待处理', @admin_user_id, 'Sales order submitted for approval', @now),
('32061c3e-89fd-40bf-85c2-1215779ab708', 'purchase', '93d674a2-cc9b-402d-8cdd-57ddd7e2f469', 'approve', '待处理', '已审批', @admin_user_id, 'Purchase order approved', @now);

-- =====================================================
-- Project 4: Industrial IoT Platform
-- Status: in_progress, Stage: production
-- =====================================================
SET @PROJ4_ID = 'a4000000-0000-0000-0000-000000000004';
SET @PROJ4_BATCH = 'a4000000-0000-0000-0000-000000000014';
SET @PROJ4_CORR = 'a4000000-0000-0000-0000-000000000024';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ4_ID, 'bb4a0c26-df75-4f89-804e-32ba34203850', '工业物联网平台项目', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', 'standard', '进行中', '生产', @PROJ4_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ4_BATCH, '6ce53342-ef37-4c0b-8e52-2ae2f63b1044', @PROJ4_ID, @product_id, '物联网智能控制器', 150, 'pcs', 'standard', '活跃', '生产', @PROJ4_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('0fa83f0b-6416-485d-8b11-9fff5e9117a4', '0fa83f0b-6416-485d-8b11-9fff5e9117a4', '物联网平台供货合同', 'sales', 'execution', 'project', @PROJ4_ID, @PROJ4_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', @PROJ4_ID, 1200000.00, 'CNY', '执行中', '2024-01-20', '2024-02-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('fa1b6349-412c-44b6-8415-1cb7bf91d88e', 'fa1b6349-412c-44b6-8415-1cb7bf91d88e', '550e8400-e29b-41d4-a716-446655440015', @PROJ4_CORR, '已审批', 1200000.00, 'CNY', '物联网平台订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('069b70bd-0a42-4e08-8c56-c179af7b1b44', 'fa1b6349-412c-44b6-8415-1cb7bf91d88e', @product_id, 150, 8000.00, 1200000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', '0e6dcc11-5b73-4bc1-8a0b-0236ed8b7ad1', @product_id, NULL, @PROJ4_CORR, '生产中', 150, 120, '2024-03-15', '2024-05-30', '物联网终端生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('3d0d8c8c-7934-46d5-8c41-1fa258fcf3f3', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', @sup1, @PROJ4_CORR, '已入库', '2024-03-01', '2024-03-20', 360000.00, 'CNY', '物联网元器件', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('58a73ff3-0326-41f0-8c10-4a5468d3e3a2', '3d0d8c8c-7934-46d5-8c41-1fa258fcf3f3', '10000000-0000-0000-0000-000000000004', 80, 2000.00, 160000.00, NULL, NULL),
('bd9461cc-5e25-4c69-896b-ad4a4e988434', '3d0d8c8c-7934-46d5-8c41-1fa258fcf3f3', '10000000-0000-0000-0000-000000000007', 100, 2000.00, 200000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('3d00ffe1-e641-4499-88a4-28f107a62965', '3d00ffe1-e641-4499-88a4-28f107a62965', NULL, '来料', 'purchase_order', '3d0d8c8c-7934-46d5-8c41-1fa258fcf3f3', @PROJ4_CORR, 'passed', 0, @admin_user_id, '2024-03-20 09:30:00', 1, '/reports/QI-2024-006.html', '/reports/QI-2024-006.pdf', '元器件检验合格', @now),
('9c262286-5ad9-4e3b-879b-c0eb246bdfb9', '9c262286-5ad9-4e3b-879b-c0eb246bdfb9', NULL, '生产', 'production_order', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', @PROJ4_CORR, 'passed', 3, @admin_user_id, '2024-04-25 13:00:00', 1, '/reports/QI-2024-007.html', '/reports/QI-2024-007.pdf', '生产过程质检', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('e5b081d6-0f47-4fc8-84e3-72c6a4f06ce6', 'c8492656-4a9b-4695-8f74-9a661d58f47e', @PROJ4_CORR, @mat_fg, @wh_fg, 120, '6ce53342-ef37-4c0b-8e52-2ae2f63b1044', '已完成', '部分发货', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by, created_at)
VALUES
('ea7e038d-a09d-46a9-82a5-d65a9d7764de', 'ea7e038d-a09d-46a9-82a5-d65a9d7764de', 'fa1b6349-412c-44b6-8415-1cb7bf91d88e', @PROJ4_CORR, 'SF Express', 'SF9876543210', '运输中', '2024-04-28 11:00:00', '2024-05-03', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('150c79d6-c83e-48d5-8974-36ba69684c60', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', 1, 50, 'First phase production', @admin_user_id, '2024-03-25'),
('42927bd9-5bcf-42e6-8dc6-61b0db6674e7', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', 2, 70, 'Second phase production', @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('4743d56f-1656-49f7-85d4-fd7d55b5af2b', '03955e9a-727e-45ee-899b-3c5ee9562605', 'project_created', 'project', @PROJ4_ID, @PROJ4_CORR, JSON_OBJECT('code', 'bb4a0c26-df75-4f89-804e-32ba34203850'), @admin_user_id, '2024-01-15 09:00:00'),
('e0365fd6-0dad-4915-8acd-1bcd8bc0652c', '0e04bbdb-0d48-42f2-897f-34e62e561423', 'production_in_progress', 'production_order', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', @PROJ4_CORR, JSON_OBJECT('order_no', '0e6dcc11-5b73-4bc1-8a0b-0236ed8b7ad1', 'actual_qty', 120), @admin_user_id, '2024-04-25 17:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('86d89f76-f0d9-4e90-877c-8addb13afbff', 'sales_order', 'fa1b6349-412c-44b6-8415-1cb7bf91d88e', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('437db7bc-a71b-48c7-8c92-050bc37a528d', '生产', '5bfc9fd0-fbf0-4bfa-84c6-8674b837047b', 'start', '已排程', '生产中', @admin_user_id, '生产进行中', @now);

-- =====================================================
-- Project 5: Power Module (fully completed with payment)
-- =====================================================
SET @PROJ5_ID = 'a5000000-0000-0000-0000-000000000005';
SET @PROJ5_BATCH = 'a5000000-0000-0000-0000-000000000015';
SET @PROJ5_CORR = 'a5000000-0000-0000-0000-000000000025';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ5_ID, 'dd495dd8-1146-4431-80f7-1c20427775c2', '电源模块开发项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', '已完成', '配送', @PROJ5_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ5_BATCH, 'a5a8474d-d277-49e5-85c3-006f8f5a3620', @PROJ5_ID, @product_id, '电源模块智能控制器', 300, 'pcs', 'standard', '已完成', '配送', @PROJ5_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('d46b8ac6-4b8b-4469-835a-03360a20c294', 'd46b8ac6-4b8b-4469-835a-03360a20c294', '电源模块供货合同', 'sales', '已完成', 'project', @PROJ5_ID, @PROJ5_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', @PROJ5_ID, 900000.00, 'CNY', '已完成', '2024-01-10', '2024-01-25', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('9b91b017-f6f6-4df6-8b0a-97565232c460', '9b91b017-f6f6-4df6-8b0a-97565232c460', '550e8400-e29b-41d4-a716-446655440014', @PROJ5_CORR, '已发货', 900000.00, 'CNY', '电源模块订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('75325b5b-6f89-4486-8892-82cb207bc26c', '9b91b017-f6f6-4df6-8b0a-97565232c460', @product_id, 300, 3000.00, 900000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('3d466a64-a848-436c-870e-08df1d51f66f', 'ccdca516-5e1b-4bf8-897a-821fc34342a6', @product_id, NULL, @PROJ5_CORR, '已完成', 300, 300, '2024-01-28', '2024-03-15', '电源模块生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('f9973c86-f7d4-4bdf-8666-57493e7b8dcd', '3d466a64-a848-436c-870e-08df1d51f66f', @sup2, @PROJ5_CORR, '已入库', '2024-02-01', '2024-02-20', 270000.00, 'CNY', '电源元器件', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('2e459f2c-b536-4b46-8b86-d3a880fc5dd7', 'f9973c86-f7d4-4bdf-8666-57493e7b8dcd', '10000000-0000-0000-0000-000000000004', 150, 1800.00, 270000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('3f47c904-0adc-4797-8dee-77171b74bb1c', '3f47c904-0adc-4797-8dee-77171b74bb1c', NULL, '终检', 'production_order', '3d466a64-a848-436c-870e-08df1d51f66f', @PROJ5_CORR, 'passed', 0, @admin_user_id, '2024-03-15 16:00:00', 1, '/reports/QI-2024-008.html', '/reports/QI-2024-008.pdf', '终检合格', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('6049d1aa-c2a8-4663-8451-f2562cec248e', 'b04c8aaf-b74e-47f3-8248-102b3444278e', @PROJ5_CORR, @mat_fg, @wh_fg, 300, 'a5a8474d-d277-49e5-85c3-006f8f5a3620', '已完成', '完成全部发货', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('237d9cce-dfce-4423-89bf-3ab854e6f3fe', '237d9cce-dfce-4423-89bf-3ab854e6f3fe', '9b91b017-f6f6-4df6-8b0a-97565232c460', @PROJ5_CORR, 'DHL', 'DHL1231231234', '已发货', '2024-03-20 08:00:00', '2024-03-25', '2024-03-24 15:00:00', @admin_user_id, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('e0303ad1-977c-420c-80bd-c237d5792395', '237d9cce-dfce-4423-89bf-3ab854e6f3fe', '已揽收', 'Shanghai Warehouse', '包裹已揽收', '2024-03-20 08:00:00'),
('18977246-b887-4966-87b7-2e6640348488', '237d9cce-dfce-4423-89bf-3ab854e6f3fe', '已发货', '客户地址', '已送达客户', '2024-03-24 15:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('d4de1e22-dbc4-4b06-8287-7b6e013df978', '237d9cce-dfce-4423-89bf-3ab854e6f3fe', 'Mr. Zhao', '2024-03-24 15:00:00', '所有物品完好签收', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('8afab055-0cb8-4128-8b53-8298e9f45d33', '8afab055-0cb8-4128-8b53-8298e9f45d33', 'sales', 'sales_order', '9b91b017-f6f6-4df6-8b0a-97565232c460', @PROJ5_CORR, '550e8400-e29b-41d4-a716-446655440014', 900000.00, 117000.00, 'CNY', '已付款', '2024-03-25', '2024-04-25', @admin_user_id, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('e6498540-e032-4eac-8257-c84f60664d62', 'e6498540-e032-4eac-8257-c84f60664d62', '8afab055-0cb8-4128-8b53-8298e9f45d33', 900000.00, 'bank_transfer', '2024-04-15 14:00:00', 'Full payment received', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('3ab65b47-288e-4628-810a-2f96773d91df', '3d466a64-a848-436c-870e-08df1d51f66f', 1, 150, 'First phase production', @admin_user_id, '2024-02-15'),
('194b7f2e-7f75-430b-8b36-0f814d19f161', '3d466a64-a848-436c-870e-08df1d51f66f', 2, 150, 'Second phase production', @admin_user_id, '2024-03-05');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('70fc0360-39f2-48df-873b-ed5725977fa9', '8ecc6ddc-9767-4fe4-816b-87b76f02de37', 'project_completed', 'project', @PROJ5_ID, @PROJ5_CORR, JSON_OBJECT('code', 'dd495dd8-1146-4431-80f7-1c20427775c2', 'status', '已完成'), @admin_user_id, '2024-03-24 15:00:00'),
('5f599fe3-2b41-4d70-81a9-5e440d275e69', 'b93ff158-70eb-492c-8dc3-73ac7865ada5', 'payment_received', 'invoice', '8afab055-0cb8-4128-8b53-8298e9f45d33', @PROJ5_CORR, JSON_OBJECT('amount', 900000, 'method', 'bank_transfer'), @admin_user_id, '2024-04-15 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('ba52b22e-67df-4235-801d-4dbeb5b24f13', 'sales_order', '9b91b017-f6f6-4df6-8b0a-97565232c460', 'approve', '待处理', '已审批', @admin_user_id, '订单已完成', @now),
('eb9d4fd9-9d3b-4f1b-887c-424db32df9f8', '生产', '3d466a64-a848-436c-870e-08df1d51f66f', 'complete', '生产中', '已完成', @admin_user_id, '生产已完成', @now),
('3235f277-e80e-4793-801a-392b5f86e65d', 'shipment', '237d9cce-dfce-4423-89bf-3ab854e6f3fe', 'approve', '待处理', '已审批', @admin_user_id, '已发货', @now);

-- =====================================================
-- Project 6: 传感器网络系统
-- =====================================================
SET @PROJ6_ID = 'a6000000-0000-0000-0000-000000000006';
SET @PROJ6_BATCH = 'a6000000-0000-0000-0000-000000000016';
SET @PROJ6_CORR = 'a6000000-0000-0000-0000-000000000026';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ6_ID, '9672ba37-3bad-4fbb-884d-0a14f3ffe7a5', '传感器网络系统', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', 'standard', '进行中', '质检', @PROJ6_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ6_BATCH, '915a55e8-eb2f-4603-8f87-eaa608462a6c', @PROJ6_ID, @product_id, '传感器网络控制器', 80, 'pcs', 'standard', '活跃', '质检', @PROJ6_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('ed4aac53-0835-459a-84de-594c4097d540', 'ed4aac53-0835-459a-84de-594c4097d540', '传感器网络合同', 'sales', 'execution', 'project', @PROJ6_ID, @PROJ6_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', @PROJ6_ID, 640000.00, 'CNY', '执行中', '2024-02-15', '2024-03-01', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('9c675752-890e-4ae8-89eb-123e19867d3b', '9c675752-890e-4ae8-89eb-123e19867d3b', '550e8400-e29b-41d4-a716-446655440015', @PROJ6_CORR, '已审批', 640000.00, 'CNY', '传感器网络订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('82e00da4-8c4f-415b-8861-e7d6b8800392', '9c675752-890e-4ae8-89eb-123e19867d3b', @product_id, 80, 8000.00, 640000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('57d856de-4d55-4d17-8963-12427dd6d215', '2b7b7f27-1865-4b8b-806b-68e749eceb70', @product_id, NULL, @PROJ6_CORR, '生产中', 80, 80, '2024-03-10', '2024-04-25', '传感器网络生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('2bdbc702-e9db-4b8b-8c2f-cca74940f94a', '57d856de-4d55-4d17-8963-12427dd6d215', @sup1, @PROJ6_CORR, '已入库', '2024-03-05', '2024-03-25', 192000.00, 'CNY', '传感器元器件', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('fe6c75f9-7073-49a6-8691-eb149db1770e', '2bdbc702-e9db-4b8b-8c2f-cca74940f94a', '10000000-0000-0000-0000-000000000007', 60, 1600.00, 96000.00, NULL, NULL),
('e9867e4e-eb4c-4e93-818f-ea25f3f3667e', '2bdbc702-e9db-4b8b-8c2f-cca74940f94a', '10000000-0000-0000-0000-000000000008', 80, 1200.00, 96000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('35e8d25f-4e4e-402b-89ee-534de462172b', '35e8d25f-4e4e-402b-89ee-534de462172b', NULL, '来料', 'purchase_order', '2bdbc702-e9db-4b8b-8c2f-cca74940f94a', @PROJ6_CORR, 'passed', 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-009.html', '/reports/QI-2024-009.pdf', '来料检验合格', @now),
('bcf23856-f816-47b4-8a81-8e738daf9289', 'bcf23856-f816-47b4-8a81-8e738daf9289', NULL, '终检', 'production_order', '57d856de-4d55-4d17-8963-12427dd6d215', @PROJ6_CORR, 'passed', 1, @admin_user_id, '2024-04-25 14:00:00', 1, '/reports/QI-2024-010.html', '/reports/QI-2024-010.pdf', '终检合格', @now);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('c1ac082f-e9af-4f85-81f2-4ab3ff01acde', 'db7f369c-0932-4480-854e-25370552c73e', 'project_created', 'project', @PROJ6_ID, @PROJ6_CORR, JSON_OBJECT('code', '9672ba37-3bad-4fbb-884d-0a14f3ffe7a5'), @admin_user_id, '2024-02-10 09:00:00'),
('74a0974a-048d-4320-8ccb-7d9288281ff8', '3cb116da-fdc7-41ad-88ca-f92305044255', 'production_completed', 'production_order', '57d856de-4d55-4d17-8963-12427dd6d215', @PROJ6_CORR, JSON_OBJECT('order_no', '2b7b7f27-1865-4b8b-806b-68e749eceb70', 'actual_qty', 80), @admin_user_id, '2024-04-25 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('562275ce-2db3-438c-8be8-eb85bf13b10e', 'sales_order', '9c675752-890e-4ae8-89eb-123e19867d3b', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('30f74838-2274-4f1e-83a1-7f9ff6c1549e', '生产', '57d856de-4d55-4d17-8963-12427dd6d215', 'complete', '生产中', '已完成', @admin_user_id, '生产完成，待质检', @now);

-- =====================================================
-- Project 7: 线缆组装项目
-- =====================================================
SET @PROJ7_ID = 'a7000000-0000-0000-0000-000000000007';
SET @PROJ7_BATCH = 'a7000000-0000-0000-0000-000000000017';
SET @PROJ7_CORR = 'a7000000-0000-0000-0000-000000000027';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ7_ID, '2edd8ce9-b6a2-4faa-8f96-3715af010bf4', '线缆组装项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', '进行中', '采购', @PROJ7_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ7_BATCH, '00ab74b9-5b47-45a1-860a-98c34b975ae7', @PROJ7_ID, @product_id, '线缆组装控制器', 500, 'pcs', 'standard', '活跃', '采购', @PROJ7_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('07378a32-f188-4c8d-8c64-8b16274bf3c5', '07378a32-f188-4c8d-8c64-8b16274bf3c5', '线缆组装供货合同', 'sales', 'execution', 'project', @PROJ7_ID, @PROJ7_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', @PROJ7_ID, 250000.00, 'CNY', '执行中', '2024-03-01', '2024-03-15', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('3ece76c7-6c5f-4ce1-8b83-45aa5f7c1ac5', '3ece76c7-6c5f-4ce1-8b83-45aa5f7c1ac5', '550e8400-e29b-41d4-a716-446655440014', @PROJ7_CORR, '已审批', 250000.00, 'CNY', '线缆组装订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('efd36742-2c03-4d40-8808-c54d784d067e', '3ece76c7-6c5f-4ce1-8b83-45aa5f7c1ac5', @product_id, 500, 500.00, 250000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('d43e480c-b13d-49e6-8ce3-4fcab841a811', '04881482-b40d-4c11-8dfa-311352c89b69', @product_id, NULL, @PROJ7_CORR, '已排程', 500, 0, '2024-05-01', '2024-06-15', '线缆组装排程', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('1697dfd8-0288-44ed-843b-52ecba25bf71', 'd43e480c-b13d-49e6-8ce3-4fcab841a811', @sup1, @PROJ7_CORR, '已审批', '2024-04-01', '2024-04-15', 75000.00, 'CNY', '线缆材料', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('d38bfa96-27be-4804-87e2-f67cdd31ecaf', '1697dfd8-0288-44ed-843b-52ecba25bf71', '10000000-0000-0000-0000-000000000005', 50, 1500.00, 75000.00, NULL, NULL);

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('a8193726-9dbc-4920-86af-ebebf78d9b63', 'sales_order', '3ece76c7-6c5f-4ce1-8b83-45aa5f7c1ac5', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('58809cba-9f01-4d32-8d8c-305fb55b2415', 'purchase', '1697dfd8-0288-44ed-843b-52ecba25bf71', 'approve', '待处理', '已审批', @admin_user_id, '采购已审批', @now);

-- =====================================================
-- Project 8: 外壳组装项目
-- =====================================================
SET @PROJ8_ID = 'a8000000-0000-0000-0000-000000000008';
SET @PROJ8_BATCH = 'a8000000-0000-0000-0000-000000000018';
SET @PROJ8_CORR = 'a8000000-0000-0000-0000-000000000028';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ8_ID, 'e97da9c9-61c0-4bae-8964-c7c6adfe3dad', '外壳组装项目', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', 'standard', '进行中', '生产', @PROJ8_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ8_BATCH, '6c29692a-42f2-400c-8837-9d3d6afc5baf', @PROJ8_ID, @product_id, '外壳控制器', 120, 'pcs', 'standard', '活跃', '生产', @PROJ8_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('3e1a851d-5cb3-4d6c-8e9d-1ce1077dcb88', '3e1a851d-5cb3-4d6c-8e9d-1ce1077dcb88', '外壳组装合同', 'sales', 'execution', 'project', @PROJ8_ID, @PROJ8_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', @PROJ8_ID, 360000.00, 'CNY', '执行中', '2024-02-20', '2024-03-05', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('c089edad-0d19-4fba-817c-40ce2a4f728c', 'c089edad-0d19-4fba-817c-40ce2a4f728c', '550e8400-e29b-41d4-a716-446655440015', @PROJ8_CORR, '已审批', 360000.00, 'CNY', '外壳组装订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('9751a0fd-789f-4538-88ff-c2ee64b81dc2', 'c089edad-0d19-4fba-817c-40ce2a4f728c', @product_id, 120, 3000.00, 360000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('49cc0d96-e2f6-4d02-8d80-2f8a4b4b8172', 'f4e9df4e-7a1a-4c51-8632-791fe65540c7', @product_id, NULL, @PROJ8_CORR, '生产中', 120, 90, '2024-03-08', '2024-04-30', '外壳生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('2d4fc5b9-f324-4338-83a0-afe5ad0e2a29', '49cc0d96-e2f6-4d02-8d80-2f8a4b4b8172', @sup2, @PROJ8_CORR, '已入库', '2024-02-25', '2024-03-15', 108000.00, 'CNY', '外壳材料', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('4e0f9a94-c8d4-4fde-8bc9-417a87f3ed75', '2d4fc5b9-f324-4338-83a0-afe5ad0e2a29', '10000000-0000-0000-0000-000000000004', 60, 1800.00, 108000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('a78c54cb-9341-4d02-82ba-4b9547b9fef2', 'a78c54cb-9341-4d02-82ba-4b9547b9fef2', NULL, '来料', 'purchase_order', '2d4fc5b9-f324-4338-83a0-afe5ad0e2a29', @PROJ8_CORR, 'passed', 0, @admin_user_id, '2024-03-15 09:00:00', 1, '/reports/QI-2024-011.html', '/reports/QI-2024-011.pdf', '材料检验合格', @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('05c195ee-73f0-4e25-8e30-e87a3cca6cab', '49cc0d96-e2f6-4d02-8d80-2f8a4b4b8172', 1, 50, 'First phase production', @admin_user_id, '2024-03-20'),
('86c2121c-acba-4987-87f4-bec92a720ea5', '49cc0d96-e2f6-4d02-8d80-2f8a4b4b8172', 2, 40, 'Second phase production', @admin_user_id, '2024-04-10');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('1907da89-4ab0-42b2-8fad-0bdd47dc18e4', 'sales_order', 'c089edad-0d19-4fba-817c-40ce2a4f728c', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('a91c09ca-765e-481f-84be-7f85891f74d6', '生产', '49cc0d96-e2f6-4d02-8d80-2f8a4b4b8172', 'start', '已排程', '生产中', @admin_user_id, '生产进行中', @now);

-- =====================================================
-- Project 9: 电路板生产项目 (fully completed)
-- =====================================================
SET @PROJ9_ID = 'a9000000-0000-0000-0000-000000000009';
SET @PROJ9_BATCH = 'a9000000-0000-0000-0000-000000000019';
SET @PROJ9_CORR = 'a9000000-0000-0000-0000-000000000029';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ9_ID, 'c12398e8-72c2-42b3-8d77-cda3eb197596', '电路板生产项目', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', 'standard', '已完成', '配送', @PROJ9_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ9_BATCH, 'a87c5324-d33d-49b5-8e62-b1c8d5528255', @PROJ9_ID, @product_id, '电路板控制器', 200, 'pcs', 'standard', '已完成', '配送', @PROJ9_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('36662463-2816-4aa1-8150-0d0e75309b92', '36662463-2816-4aa1-8150-0d0e75309b92', '电路板供货合同', 'sales', '已完成', 'project', @PROJ9_ID, @PROJ9_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京科技有限公司', @PROJ9_ID, 400000.00, 'CNY', '已完成', '2024-01-05', '2024-01-20', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('1ffcfa38-07be-4ffe-8c52-11a91509cb18', '1ffcfa38-07be-4ffe-8c52-11a91509cb18', '550e8400-e29b-41d4-a716-446655440014', @PROJ9_CORR, '已发货', 400000.00, 'CNY', '电路板订单', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('87b350fa-cf8c-459c-8120-80aedb701733', '1ffcfa38-07be-4ffe-8c52-11a91509cb18', @product_id, 200, 2000.00, 400000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('440dd755-d1b5-41e7-871a-2f8b8b342820', 'b4478752-fd15-4c06-89ca-097ba559238b', @product_id, NULL, @PROJ9_CORR, '已完成', 200, 200, '2024-01-22', '2024-03-01', '电路板生产', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('42fbb01b-b3d4-47ba-8503-1433bfb1cae2', '440dd755-d1b5-41e7-871a-2f8b8b342820', @sup2, @PROJ9_CORR, '已入库', '2024-01-25', '2024-02-10', 120000.00, 'CNY', 'PCB板材料', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('3b864dc7-811b-41fb-80c5-2ec56736f0cb', '42fbb01b-b3d4-47ba-8503-1433bfb1cae2', '10000000-0000-0000-0000-000000000006', 40, 3000.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('68db8b93-76b4-4301-8ef7-96c0606da947', '68db8b93-76b4-4301-8ef7-96c0606da947', NULL, '终检', 'production_order', '440dd755-d1b5-41e7-871a-2f8b8b342820', @PROJ9_CORR, 'passed', 0, @admin_user_id, '2024-03-01 15:00:00', 1, '/reports/QI-2024-013.html', '/reports/QI-2024-013.pdf', '终检合格', @now);

INSERT INTO outbound_orders (id, doc_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES
('fefacece-01af-4181-8c06-47ed3c1bace8', '3cecb8e2-32bf-49e2-8e67-338e387bd47a', @PROJ9_CORR, @mat_fg, @wh_fg, 200, 'a87c5324-d33d-49b5-8e62-b1c8d5528255', '已完成', '完成发货', @admin_user_id, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES
('ec7258e9-5fd6-42e1-8c0f-3b0af7f95a7d', 'ec7258e9-5fd6-42e1-8c0f-3b0af7f95a7d', '1ffcfa38-07be-4ffe-8c52-11a91509cb18', @PROJ9_CORR, 'SF Express', 'SF5556667778', '已发货', '2024-03-05 09:00:00', '2024-03-10', '2024-03-09 11:30:00', @admin_user_id, @now);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('50a4e811-5a4a-4d09-8d0c-9a6aeeb3d947', 'ec7258e9-5fd6-42e1-8c0f-3b0af7f95a7d', 'Mr. Liu', '2024-03-09 11:30:00', '完好签收', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES
('8c5085da-5434-46c2-80bb-c1806280f4da', '8c5085da-5434-46c2-80bb-c1806280f4da', 'sales', 'sales_order', '1ffcfa38-07be-4ffe-8c52-11a91509cb18', @PROJ9_CORR, '550e8400-e29b-41d4-a716-446655440014', 400000.00, 52000.00, 'CNY', '已付款', '2024-03-10', '2024-04-10', @admin_user_id, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('5c0f0ac1-fcf0-45e2-8bec-ddb7e821aed2', '5c0f0ac1-fcf0-45e2-8bec-ddb7e821aed2', '8c5085da-5434-46c2-80bb-c1806280f4da', 400000.00, 'bank_transfer', '2024-03-30 10:00:00', 'Full payment received', @admin_user_id, @now);

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('1eca4334-64ef-413d-8d11-9beac128bb38', 'sales_order', '1ffcfa38-07be-4ffe-8c52-11a91509cb18', 'approve', '待处理', '已审批', @admin_user_id, '订单已完成', @now),
('3e0e78bc-efef-466f-8529-60ef3c75d3c1', '生产', '440dd755-d1b5-41e7-871a-2f8b8b342820', 'complete', '生产中', '已完成', @admin_user_id, '生产已完成', @now),
('2c4c00a0-0fcf-4760-853f-8aac3604fea2', 'shipment', 'ec7258e9-5fd6-42e1-8c0f-3b0af7f95a7d', 'approve', '待处理', '已审批', @admin_user_id, '已发货', @now);

-- =====================================================
-- Project 10: 控制系统集成项目
-- =====================================================
SET @PROJ10_ID = 'aa000000-0000-0000-0000-00000000000a';
SET @PROJ10_BATCH = 'aa000000-0000-0000-0000-00000000001a';
SET @PROJ10_CORR = 'aa000000-0000-0000-0000-00000000002a';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES
(@PROJ10_ID, '3753045d-8d5c-4df8-8801-48d113d6d1e2', '控制系统集成项目', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', 'standard', '进行中', '生产', @PROJ10_CORR, @admin_user_id, @now);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES
(@PROJ10_BATCH, '1d547e06-cf48-4c77-82de-ec110038e1d9', @PROJ10_ID, @product_id, '集成控制系统', 30, 'sets', 'standard', '活跃', '生产', @PROJ10_CORR, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES
('9bf1d67e-a625-4fdd-8454-139c38d6923b', '9bf1d67e-a625-4fdd-8454-139c38d6923b', '控制系统集成项目 Contract', 'sales', 'execution', 'project', @PROJ10_ID, @PROJ10_CORR, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智能制造有限公司', @PROJ10_ID, 1500000.00, 'CNY', '执行中', '2024-02-25', '2024-03-10', '2024-12-31', @admin_user_id, @now);

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES
('a484c7b9-a212-47f8-8291-e6fa852996b2', 'a484c7b9-a212-47f8-8291-e6fa852996b2', '550e8400-e29b-41d4-a716-446655440015', @PROJ10_CORR, '已审批', 1500000.00, 'CNY', '控制系统集成项目 Order', @admin_user_id, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('e0cc64cc-4f5d-4208-85a0-592268409177', 'a484c7b9-a212-47f8-8291-e6fa852996b2', @product_id, 30, 50000.00, 1500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES
('9bb5da67-a8b9-4e2b-80f9-f0b6ee32aab5', '9d9c7b04-5be4-4d88-8fdd-7e47b5029307', @product_id, NULL, @PROJ10_CORR, '生产中', 30, 20, '2024-03-15', '2024-06-15', '控制系统集成', @admin_user_id, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES
('93e3d594-ccd2-4ce6-83c4-77f7fd56d287', '9bb5da67-a8b9-4e2b-80f9-f0b6ee32aab5', @sup1, @PROJ10_CORR, '已入库', '2024-03-05', '2024-03-25', 450000.00, 'CNY', '系统元器件', @admin_user_id, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('e2e92b92-29db-49e2-8511-2ce6f620afff', '93e3d594-ccd2-4ce6-83c4-77f7fd56d287', '10000000-0000-0000-0000-000000000004', 50, 4500.00, 225000.00, NULL, NULL),
('febc9007-f6bf-4455-8e88-29849ad55159', '93e3d594-ccd2-4ce6-83c4-77f7fd56d287', '10000000-0000-0000-0000-000000000006', 30, 5000.00, 150000.00, NULL, NULL),
('f1c547a0-379e-43b1-892a-4f53f5d39566', '93e3d594-ccd2-4ce6-83c4-77f7fd56d287', '10000000-0000-0000-0000-000000000007', 20, 3750.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at)
VALUES
('b4776bfb-08fb-4680-8743-f26b459775ea', 'b4776bfb-08fb-4680-8743-f26b459775ea', NULL, '来料', 'purchase_order', '93e3d594-ccd2-4ce6-83c4-77f7fd56d287', @PROJ10_CORR, 'passed', 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-014.html', '/reports/QI-2024-014.pdf', '元器件检验合格', @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('cf1410d5-0568-4216-8259-d0e1a9996074', '9bb5da67-a8b9-4e2b-80f9-f0b6ee32aab5', 1, 10, 'First integration batch', @admin_user_id, '2024-04-05'),
('083a4dc5-99b3-434e-8a68-5ad8b5de75ce', '9bb5da67-a8b9-4e2b-80f9-f0b6ee32aab5', 2, 10, 'Second integration batch', @admin_user_id, '2024-05-05');

INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('448e6189-92ef-4d67-8463-28dbf953da15', 'sales_order', 'a484c7b9-a212-47f8-8291-e6fa852996b2', 'approve', '待处理', '已审批', @admin_user_id, '订单已审批', @now),
('1c6cf8ce-8485-4b89-810d-894a1be8c2c7', '生产', '9bb5da67-a8b9-4e2b-80f9-f0b6ee32aab5', 'start', '已排程', '生产中', @admin_user_id, '生产进行中', @now);

-- =====================================================
-- Batch Lineage Events
-- =====================================================
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_by, created_at)
VALUES
('a83a0dfe-eeb0-44b8-8b44-b6a1024b0a9c', 'create', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 100, 'Initial batch creation', @admin_user_id, '2024-01-10 09:30:00'),
('3baee936-44f4-4369-8765-e7dd7bd1950e', 'split', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 85, 'Split for outbound', @admin_user_id, '2024-04-20 09:00:00'),
('ec3cba2a-8f64-4a08-8806-581eb5992b8c', 'create', JSON_ARRAY(@PROJ2_BATCH), @PROJ2_BATCH, @PROJ2_ID, 200, 'Initial batch creation', @admin_user_id, '2024-01-25 09:30:00'),
('bdf2c778-b0ff-4e72-896d-8dd620ad1c52', 'create', JSON_ARRAY(@PROJ5_BATCH), @PROJ5_BATCH, @PROJ5_ID, 300, 'Initial batch creation', @admin_user_id, '2024-01-10 09:30:00');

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
