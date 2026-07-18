-- =====================================================
-- Complete Test Data for 10 Projects
-- Manufacturing Base System - Full Workflow Coverage
-- Uses existing base data (products, materials, warehouses, etc.)
-- =====================================================

SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @product_id = '550e8400-e29b-41d4-a716-446655440009';
SET @mat_shell = '550e8400-e29b-41d4-a716-446655440004';
SET @mat_pcb = '550e8400-e29b-41d4-a716-446655440005';
SET @mat_screw = '550e8400-e29b-41d4-a716-446655440006';
SET @mat_fg = '550e8400-e29b-41d4-a716-446655440005';
SET @wh_raw = '550e8400-e29b-41d4-a716-446655440011';
SET @wh_wip = '550e8400-e29b-41d4-a716-446655440013';
SET @wh_fg = '550e8400-e29b-41d4-a716-446655440012';
SET @cust1 = '550e8400-e29b-41d4-a716-446655440014';
SET @now = NOW();

-- Get supplier IDs dynamically
SET @sup1 = (SELECT id FROM suppliers WHERE code = 'SUP-001' LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code = 'SUP-002' LIMIT 1);
SET @sup3 = (SELECT id FROM suppliers WHERE code = 'SUP-003' LIMIT 1);

-- Add additional materials for diversity
INSERT IGNORE INTO materials (id, code, name, spec, unit, category) VALUES
('10000000-0000-0000-0000-000000000004', 'MAT-004', '多层电路板', 'V2.0', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000005', 'MAT-005', '精密铝合金外壳', 'Aluminum', 'pcs', '结构件'),
('10000000-0000-0000-0000-000000000006', 'MAT-006', '大功率电源模块', '500W', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000007', 'MAT-007', '工业级传感芯片', 'Industrial', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000008', 'MAT-008', '标准线缆组件', '5m', 'pcs', '配件');

-- Add additional customers
INSERT IGNORE INTO customers (id, code, name, contact_name, contact_phone, address) VALUES
('550e8400-e29b-41d4-a716-446655440014', 'CUST-BJ', '北京智能科技有限公司', '王先生', '13800001111', '北京'),
('550e8400-e29b-41d4-a716-446655440015', 'CUST-GZ', '广州智造电子有限公司', '李先生', '13900002222', '广州');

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

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ1_ID, 'PROJ-2024-001', '智能控制器生产项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', '进行中', '生产', @PROJ1_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ1_BATCH, 'BATCH-2024-001', @PROJ1_ID, @product_id, '智能控制器V3', 100, 'pcs', 'standard', '活跃', '生产', @PROJ1_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-001', 'CON-2024-001', '智能控制器供货合同', 'sales', 'execution', 'project', @PROJ1_ID, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, @PROJ1_CORR, @PROJ1_ID, NULL, 500000.00, 'CNY', '执行中', '2024-01-15', '2024-02-01', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-001', 'SO-2024-001', '550e8400-e29b-41d4-a716-446655440014', @PROJ1_ID, NULL, @PROJ1_CORR, '已审批', 500000.00, 'CNY', '智能控制器批量订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-001', 'SO-2024-001', @product_id, 100, 5000.00, 500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-001', 'PRD-2024-001', @product_id, NULL, @PROJ1_CORR, NULL, NULL, '生产中', 100, 85, '2024-03-01', '2024-04-15', '智能控制器生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-001', 'PO-2024-001', @sup1, @PROJ1_CORR, NULL, NULL, '已入库', '2024-02-20', '2024-03-10', 150000.00, 'CNY', '电子元器件采购', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-001', 'SUP-2024-001', '10000000-0000-0000-0000-000000000004', 50, 1500.00, 75000.00, NULL, NULL),
('POI-2024-002', 'SUP-2024-001', '10000000-0000-0000-0000-000000000006', 30, 2500.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-001', 'QI-2024-001', NULL, '来料', 'purchase_order', 'SUP-2024-001', @PROJ1_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-10 10:00:00', 1, '/reports/QI-2024-001.html', '/reports/QI-2024-001.pdf', '来料检验合格', @now, @now),
('QI-2024-002', 'QI-2024-002', NULL, '生产', 'production_order', 'PO-2024-001', @PROJ1_CORR, NULL, NULL, 'passed', NULL, 2, @admin_user_id, '2024-04-10 14:30:00', 1, '/reports/QI-2024-002.html', '/reports/QI-2024-002.pdf', '生产质检通过，少量瑕疵', @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('OO-2024-001', 'OUT-2024-001', NULL, NULL, @PROJ1_CORR, @mat_fg, @wh_fg, 85, 'BATCH-2024-001', NULL, '已完成', '成品出库', @admin_user_id, @now, @now, NULL);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('SHIP-2024-001', 'SHIP-2024-001', 'SO-2024-001', @PROJ1_CORR, NULL, NULL, '顺丰速运', 'SF1234567890', '已发货', '2024-04-20 09:00:00', '2024-04-25', NULL, NULL, @admin_user_id, @now, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-001-1', 'SHIP-2024-001', '已揽收', '北京仓库', '包裹已揽收', '2024-04-20 09:00:00'),
('ST-2024-001-2', 'SHIP-2024-001', '运输中', '北京转运中心', '离开始发地', '2024-04-21 14:00:00'),
('ST-2024-001-3', 'SHIP-2024-001', '已发货', '客户地址', '已送达客户', '2024-04-25 10:30:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-001', 'SHIP-2024-001', '王经理', '2024-04-25 10:30:00', '签收，货物完好', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-001', 'INV-2024-001', 'sales', 'sales_order', 'SO-2024-001', @PROJ1_CORR, NULL, NULL, '550e8400-e29b-41d4-a716-446655440014', 500000.00, 65000.00, 'CNY', '已开具', '2024-04-25', '2024-05-25', @admin_user_id, @now, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-001-1', 'PO-2024-001', 1, 30, '首批装配完成', @admin_user_id, '2024-03-10'),
('WR-2024-001-2', 'PO-2024-001', 2, 30, '次批装配完成', @admin_user_id, '2024-03-25'),
('WR-2024-001-3', 'PO-2024-001', 3, 25, '终批装配完成', @admin_user_id, '2024-04-05');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, correlation_id, created_by, created_at)
VALUES
('IT-2024-001-1', 'IT-2024-001-1', '10000000-0000-0000-0000-000000000004', @wh_raw, 'BATCH-2024-001', '入库', 50, NULL, NULL, 'purchase_order', 'SUP-2024-001', 'PO-2024-001', @PROJ1_CORR, @admin_user_id, '2024-03-10'),
('IT-2024-001-2', 'IT-2024-001-2', @mat_fg, @wh_fg, 'BATCH-2024-001', '出库', 85, NULL, NULL, 'outbound_order', 'OO-2024-001', 'OUT-2024-001', @PROJ1_CORR, @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-001-1', 'EVT-2024-001-1', 'project_created', 'project', @PROJ1_ID, @PROJ1_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-001', 'name', '智能控制器生产项目'), NULL, @admin_user_id, NULL, NULL, '2024-01-10 09:00:00'),
('TE-2024-001-2', 'EVT-2024-001-2', 'sales_order_created', 'sales_order', 'SO-2024-001', @PROJ1_CORR, NULL, JSON_OBJECT('order_no', 'SO-2024-001', 'amount', 500000), NULL, @admin_user_id, NULL, NULL, '2024-01-20 10:00:00'),
('TE-2024-001-3', 'EVT-2024-001-3', 'purchase_order_received', 'purchase_order', 'SUP-2024-001', @PROJ1_CORR, NULL, JSON_OBJECT('order_no', 'PO-2024-001', 'status', '已入库'), NULL, @admin_user_id, NULL, NULL, '2024-03-10 14:00:00'),
('TE-2024-001-4', 'EVT-2024-001-4', 'production_started', 'production_order', 'PO-2024-001', @PROJ1_CORR, NULL, JSON_OBJECT('order_no', 'PRD-2024-001', 'qty', 100), NULL, @admin_user_id, NULL, NULL, '2024-03-01 08:00:00'),
('TE-2024-001-5', 'EVT-2024-001-5', 'shipment_delivered', 'shipment', 'SHIP-2024-001', @PROJ1_CORR, NULL, JSON_OBJECT('shipment_no', 'SHIP-2024-001', 'status', '已发货'), NULL, @admin_user_id, NULL, NULL, '2024-04-25 10:30:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-001', 'sales_order', 'SO-2024-001', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '销售订单已审批', @now, @now),
('APR-2024-002', '生产', 'PO-2024-001', '生产启动', '生产中', @admin_user_id, 'Admin User', '生产已启动', @now, NULL),
('APR-2024-003', 'shipment', 'SHIP-2024-001', '发货审批', '已审批', @admin_user_id, 'Admin User', '发货单已审批', @now, @now);

-- =====================================================
-- Project 2: Industrial Sensor Terminal
-- Status: in_progress, Stage: delivery
-- =====================================================
SET @PROJ2_ID = 'a2000000-0000-0000-0000-000000000002';
SET @PROJ2_BATCH = 'a2000000-0000-0000-0000-000000000012';
SET @PROJ2_CORR = 'a2000000-0000-0000-0000-000000000022';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ2_ID, 'PROJ-2024-002', '工业传感器终端项目', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', '进行中', '配送', @PROJ2_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ2_BATCH, 'BATCH-2024-002', @PROJ2_ID, @product_id, '智能控制器V3', 200, 'pcs', 'standard', '活跃', '配送', @PROJ2_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-002', 'CON-2024-002', '传感器终端供货合同', 'sales', 'execution', 'project', @PROJ2_ID, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, @PROJ2_CORR, @PROJ2_ID, NULL, 800000.00, 'CNY', '执行中', '2024-02-01', '2024-02-15', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-002', 'SO-2024-002', '550e8400-e29b-41d4-a716-446655440015', @PROJ2_ID, NULL, @PROJ2_CORR, '已审批', 800000.00, 'CNY', '传感器终端订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-002', 'SO-2024-002', @product_id, 200, 4000.00, 800000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-002', 'PRD-2024-002', @product_id, NULL, @PROJ2_CORR, NULL, NULL, '已完成', 200, 200, '2024-02-20', '2024-04-01', '传感器终端生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-002', 'PO-2024-002', @sup2, @PROJ2_CORR, NULL, NULL, '已入库', '2024-02-25', '2024-03-15', 240000.00, 'CNY', '传感器元器件采购', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-003', 'SUP-2024-002', '10000000-0000-0000-0000-000000000007', 100, 1200.00, 120000.00, NULL, NULL),
('POI-2024-004', 'SUP-2024-002', '10000000-0000-0000-0000-000000000008', 100, 1200.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-003', 'QI-2024-003', NULL, '来料', 'purchase_order', 'SUP-2024-002', @PROJ2_CORR, NULL, NULL, 'passed', NULL, 1, @admin_user_id, '2024-03-15 11:00:00', 1, '/reports/QI-2024-003.html', '/reports/QI-2024-003.pdf', '来料检验合格', @now, @now),
('QI-2024-004', 'QI-2024-004', NULL, '终检', 'production_order', 'PO-2024-002', @PROJ2_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-04-01 15:00:00', 1, '/reports/QI-2024-004.html', '/reports/QI-2024-004.pdf', '终检合格', @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('OO-2024-002', 'OUT-2024-002', NULL, NULL, @PROJ2_CORR, @mat_fg, @wh_fg, 200, 'BATCH-2024-002', NULL, '已完成', '成品出库配送', @admin_user_id, @now, @now, NULL);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('SHIP-2024-002', 'SHIP-2024-002', 'SO-2024-002', @PROJ2_CORR, NULL, NULL, '中外运敦豪', 'DHL9876543210', '已发货', '2024-04-05 10:00:00', '2024-04-10', '2024-04-09 14:00:00', NULL, @admin_user_id, @now, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-002-1', 'SHIP-2024-002', '已揽收', '深圳仓库', '包裹已揽收', '2024-04-05 10:00:00'),
('ST-2024-002-2', 'SHIP-2024-002', '运输中', '广州转运中心', '已送达客户', '2024-04-09 14:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-002', 'SHIP-2024-002', '李经理', '2024-04-09 14:00:00', '客户已签收', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-002', 'INV-2024-002', 'sales', 'sales_order', 'SO-2024-002', @PROJ2_CORR, NULL, NULL, '550e8400-e29b-41d4-a716-446655440015', 800000.00, 104000.00, 'CNY', '已开具', '2024-04-10', '2024-05-10', @admin_user_id, @now, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-002-1', 'PO-2024-002', 1, 80, '首批生产完成', @admin_user_id, '2024-02-28'),
('WR-2024-002-2', 'PO-2024-002', 2, 80, '次批生产完成', @admin_user_id, '2024-03-15'),
('WR-2024-002-3', 'PO-2024-002', 3, 40, '终批生产完成', @admin_user_id, '2024-03-28');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-002-1', 'EVT-2024-002-1', 'project_created', 'project', @PROJ2_ID, @PROJ2_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-002'), NULL, @admin_user_id, NULL, NULL, '2024-01-25 09:00:00'),
('TE-2024-002-2', 'EVT-2024-002-2', 'production_completed', 'production_order', 'PO-2024-002', @PROJ2_CORR, NULL, JSON_OBJECT('order_no', 'PRD-2024-002', 'qty', 200), NULL, @admin_user_id, NULL, NULL, '2024-04-01 17:00:00'),
('TE-2024-002-3', 'EVT-2024-002-3', 'shipment_delivered', 'shipment', 'SHIP-2024-002', @PROJ2_CORR, NULL, JSON_OBJECT('shipment_no', 'SHIP-2024-002'), NULL, @admin_user_id, NULL, NULL, '2024-04-09 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-004', 'sales_order', 'SO-2024-002', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-005', '生产', 'PO-2024-002', '生产启动', '已完成', @admin_user_id, 'Admin User', '生产已完成', @now, @now),
('APR-2024-006', 'shipment', 'SHIP-2024-002', '发货审批', '已审批', @admin_user_id, 'Admin User', '配送完成', @now, @now);

-- =====================================================
-- Project 3: 智能控制器升级版
-- Status: planning, Stage: procurement
-- =====================================================
SET @PROJ3_ID = 'a3000000-0000-0000-0000-000000000003';
SET @PROJ3_BATCH = 'a3000000-0000-0000-0000-000000000013';
SET @PROJ3_CORR = 'a3000000-0000-0000-0000-000000000023';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ3_ID, 'PROJ-2024-003', '智能控制器升级项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', '计划中', '采购', @PROJ3_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ3_BATCH, 'BATCH-2024-003', @PROJ3_ID, @product_id, '智能控制器V3 Upgrade', 50, 'pcs', 'standard', '活跃', '采购', @PROJ3_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-003', 'CON-2024-003', '智能控制器升级版 Contract', 'sales', 'negotiation', 'project', @PROJ3_ID, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, @PROJ3_CORR, @PROJ3_ID, NULL, 350000.00, 'CNY', '待处理', '2024-03-01', '2024-03-15', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-003', 'SO-2024-003', '550e8400-e29b-41d4-a716-446655440014', @PROJ3_ID, NULL, @PROJ3_CORR, '草稿', 350000.00, 'CNY', '控制器升级订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-003', 'SO-2024-003', @product_id, 50, 7000.00, 350000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-003', 'PRD-2024-003', @product_id, NULL, @PROJ3_CORR, NULL, NULL, '已排程', 50, 0, '2024-05-01', '2024-06-15', '升级版本生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-003', 'PO-2024-003', @sup1, @PROJ3_CORR, NULL, NULL, '已审批', '2024-04-01', '2024-04-20', 120000.00, 'CNY', '升级所需元器件', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-005', 'SUP-2024-003', '10000000-0000-0000-0000-000000000005', 50, 1200.00, 60000.00, NULL, NULL),
('POI-2024-006', 'SUP-2024-003', '10000000-0000-0000-0000-000000000004', 40, 1500.00, 60000.00, NULL, NULL);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-003-1', 'EVT-2024-003-1', 'project_created', 'project', @PROJ3_ID, @PROJ3_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-003'), NULL, @admin_user_id, NULL, NULL, '2024-02-25 09:00:00'),
('TE-2024-003-2', 'EVT-2024-003-2', 'purchase_order_approved', 'purchase_order', 'SUP-2024-003', @PROJ3_CORR, NULL, JSON_OBJECT('order_no', 'PO-2024-003'), NULL, @admin_user_id, NULL, NULL, '2024-04-01 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-021', 'sales_order', 'SO-2024-003', '销售订单审批', '待处理', @admin_user_id, 'Admin User', '销售订单已提交审批', @now, NULL),
('APR-2024-022', 'purchase', 'SUP-2024-003', '采购审批', '已审批', @admin_user_id, 'Admin User', '采购订单已审批', @now, @now);

-- =====================================================
-- Project 4: Industrial IoT Platform
-- Status: in_progress, Stage: production
-- =====================================================
SET @PROJ4_ID = 'a4000000-0000-0000-0000-000000000004';
SET @PROJ4_BATCH = 'a4000000-0000-0000-0000-000000000014';
SET @PROJ4_CORR = 'a4000000-0000-0000-0000-000000000024';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ4_ID, 'PROJ-2024-004', '工业物联网平台项目', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', '进行中', '生产', @PROJ4_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ4_BATCH, 'BATCH-2024-004', @PROJ4_ID, @product_id, '物联网智能控制器', 150, 'pcs', 'standard', '活跃', '生产', @PROJ4_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-004', 'CON-2024-004', '物联网平台供货合同', 'sales', 'execution', 'project', @PROJ4_ID, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, @PROJ4_CORR, @PROJ4_ID, NULL, 1200000.00, 'CNY', '执行中', '2024-01-20', '2024-02-01', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-004', 'SO-2024-004', '550e8400-e29b-41d4-a716-446655440015', @PROJ4_ID, NULL, @PROJ4_CORR, '已审批', 1200000.00, 'CNY', '物联网平台订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-004', 'SO-2024-004', @product_id, 150, 8000.00, 1200000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-004', 'PRD-2024-004', @product_id, NULL, @PROJ4_CORR, NULL, NULL, '生产中', 150, 120, '2024-03-15', '2024-05-30', '物联网终端生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-004', 'PO-2024-004', @sup1, @PROJ4_CORR, NULL, NULL, '已入库', '2024-03-01', '2024-03-20', 360000.00, 'CNY', '物联网元器件', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-007', 'SUP-2024-004', '10000000-0000-0000-0000-000000000004', 80, 2000.00, 160000.00, NULL, NULL),
('POI-2024-008', 'SUP-2024-004', '10000000-0000-0000-0000-000000000007', 100, 2000.00, 200000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-006', 'QI-2024-006', NULL, '来料', 'purchase_order', 'SUP-2024-004', @PROJ4_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-20 09:30:00', 1, '/reports/QI-2024-006.html', '/reports/QI-2024-006.pdf', '元器件检验合格', @now, @now),
('QI-2024-007', 'QI-2024-007', NULL, '生产', 'production_order', 'PO-2024-004', @PROJ4_CORR, NULL, NULL, 'passed', NULL, 3, @admin_user_id, '2024-04-25 13:00:00', 1, '/reports/QI-2024-007.html', '/reports/QI-2024-007.pdf', '生产过程质检', @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('OO-2024-003', 'OUT-2024-003', NULL, NULL, @PROJ4_CORR, @mat_fg, @wh_fg, 120, 'BATCH-2024-004', NULL, '已完成', '部分发货', @admin_user_id, @now, @now, NULL);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('SHIP-2024-003', 'SHIP-2024-003', 'SO-2024-004', @PROJ4_CORR, NULL, NULL, '顺丰速运', 'SF9876543210', '运输中', '2024-04-28 11:00:00', '2024-05-03', NULL, NULL, @admin_user_id, @now, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-004-1', 'PO-2024-004', 1, 50, '首批生产完成', @admin_user_id, '2024-03-25'),
('WR-2024-004-2', 'PO-2024-004', 2, 70, '次批生产完成', @admin_user_id, '2024-04-20');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-004-1', 'EVT-2024-004-1', 'project_created', 'project', @PROJ4_ID, @PROJ4_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-004'), NULL, @admin_user_id, NULL, NULL, '2024-01-15 09:00:00'),
('TE-2024-004-2', 'EVT-2024-004-2', 'production_in_progress', 'production_order', 'PO-2024-004', @PROJ4_CORR, NULL, JSON_OBJECT('order_no', 'PRD-2024-004', 'actual_qty', 120), NULL, @admin_user_id, NULL, NULL, '2024-04-25 17:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-007', 'sales_order', 'SO-2024-004', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-008', '生产', 'PO-2024-004', '生产启动', '生产中', @admin_user_id, 'Admin User', '生产进行中', @now, NULL);

-- =====================================================
-- Project 5: Power Module (fully completed with payment)
-- =====================================================
SET @PROJ5_ID = 'a5000000-0000-0000-0000-000000000005';
SET @PROJ5_BATCH = 'a5000000-0000-0000-0000-000000000015';
SET @PROJ5_CORR = 'a5000000-0000-0000-0000-000000000025';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ5_ID, 'PROJ-2024-005', '电源模块开发项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', '已完成', '配送', @PROJ5_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ5_BATCH, 'BATCH-2024-005', @PROJ5_ID, @product_id, '电源模块智能控制器', 300, 'pcs', 'standard', '已完成', '配送', @PROJ5_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-005', 'CON-2024-005', '电源模块供货合同', 'sales', '已完成', 'project', @PROJ5_ID, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, @PROJ5_CORR, @PROJ5_ID, NULL, 900000.00, 'CNY', '已完成', '2024-01-10', '2024-01-25', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-005', 'SO-2024-005', '550e8400-e29b-41d4-a716-446655440014', @PROJ5_ID, NULL, @PROJ5_CORR, '已发货', 900000.00, 'CNY', '电源模块订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-005', 'SO-2024-005', @product_id, 300, 3000.00, 900000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-005', 'PRD-2024-005', @product_id, NULL, @PROJ5_CORR, NULL, NULL, '已完成', 300, 300, '2024-01-28', '2024-03-15', '电源模块生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-005', 'PO-2024-005', @sup2, @PROJ5_CORR, NULL, NULL, '已入库', '2024-02-01', '2024-02-20', 270000.00, 'CNY', '电源元器件', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-009', 'SUP-2024-005', '10000000-0000-0000-0000-000000000004', 150, 1800.00, 270000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-008', 'QI-2024-008', NULL, '终检', 'production_order', 'PO-2024-005', @PROJ5_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-15 16:00:00', 1, '/reports/QI-2024-008.html', '/reports/QI-2024-008.pdf', '终检合格', @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('OO-2024-004', 'OUT-2024-004', NULL, NULL, @PROJ5_CORR, @mat_fg, @wh_fg, 300, 'BATCH-2024-005', NULL, '已完成', '完成全部发货', @admin_user_id, @now, @now, NULL);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('SHIP-2024-004', 'SHIP-2024-004', 'SO-2024-005', @PROJ5_CORR, NULL, NULL, '中外运敦豪', 'DHL1231231234', '已发货', '2024-03-20 08:00:00', '2024-03-25', '2024-03-24 15:00:00', NULL, @admin_user_id, @now, @now);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-004-1', 'SHIP-2024-004', '已揽收', '上海仓库', '包裹已揽收', '2024-03-20 08:00:00'),
('ST-2024-004-2', 'SHIP-2024-004', '已发货', '客户地址', '已送达客户', '2024-03-24 15:00:00');

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-004', 'SHIP-2024-004', '赵经理', '2024-03-24 15:00:00', '所有物品完好签收', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-003', 'INV-2024-003', 'sales', 'sales_order', 'SO-2024-005', @PROJ5_CORR, NULL, NULL, '550e8400-e29b-41d4-a716-446655440014', 900000.00, 117000.00, 'CNY', '已付款', '2024-03-25', '2024-04-25', @admin_user_id, @now, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-001', 'PAY-2024-001', 'INV-2024-003', 900000.00, 'bank_transfer', '2024-04-15 14:00:00', '全款已收讫', @admin_user_id, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-005-1', 'PO-2024-005', 1, 150, '首批生产完成', @admin_user_id, '2024-02-15'),
('WR-2024-005-2', 'PO-2024-005', 2, 150, '次批生产完成', @admin_user_id, '2024-03-05');

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-005-1', 'EVT-2024-005-1', 'project_completed', 'project', @PROJ5_ID, @PROJ5_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-005', 'status', '已完成'), NULL, @admin_user_id, NULL, NULL, '2024-03-24 15:00:00'),
('TE-2024-005-2', 'EVT-2024-005-2', 'payment_received', 'invoice', 'INV-2024-003', @PROJ5_CORR, NULL, JSON_OBJECT('amount', 900000, 'method', 'bank_transfer'), NULL, @admin_user_id, NULL, NULL, '2024-04-15 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-009', 'sales_order', 'SO-2024-005', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已完成', @now, @now),
('APR-2024-010', '生产', 'PO-2024-005', '生产启动', '已完成', @admin_user_id, 'Admin User', '生产已完成', @now, @now),
('APR-2024-011', 'shipment', 'SHIP-2024-004', '发货审批', '已审批', @admin_user_id, 'Admin User', '已发货', @now, @now);

-- =====================================================
-- Project 6: 传感器网络系统
-- =====================================================
SET @PROJ6_ID = 'a6000000-0000-0000-0000-000000000006';
SET @PROJ6_BATCH = 'a6000000-0000-0000-0000-000000000016';
SET @PROJ6_CORR = 'a6000000-0000-0000-0000-000000000026';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ6_ID, 'PROJ-2024-006', '传感器网络系统', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', '进行中', '质检', @PROJ6_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ6_BATCH, 'BATCH-2024-006', @PROJ6_ID, @product_id, '传感器网络控制器', 80, 'pcs', 'standard', '活跃', '质检', @PROJ6_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-006', 'CON-2024-006', '传感器网络合同', 'sales', 'execution', 'project', @PROJ6_ID, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, @PROJ6_CORR, @PROJ6_ID, NULL, 640000.00, 'CNY', '执行中', '2024-02-15', '2024-03-01', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-006', 'SO-2024-006', '550e8400-e29b-41d4-a716-446655440015', @PROJ6_ID, NULL, @PROJ6_CORR, '已审批', 640000.00, 'CNY', '传感器网络订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-006', 'SO-2024-006', @product_id, 80, 8000.00, 640000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-006', 'PRD-2024-006', @product_id, NULL, @PROJ6_CORR, NULL, NULL, '生产中', 80, 80, '2024-03-10', '2024-04-25', '传感器网络生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-006', 'PO-2024-006', @sup1, @PROJ6_CORR, NULL, NULL, '已入库', '2024-03-05', '2024-03-25', 192000.00, 'CNY', '传感器元器件', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-010', 'SUP-2024-006', '10000000-0000-0000-0000-000000000007', 60, 1600.00, 96000.00, NULL, NULL),
('POI-2024-011', 'SUP-2024-006', '10000000-0000-0000-0000-000000000008', 80, 1200.00, 96000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-009', 'QI-2024-009', NULL, '来料', 'purchase_order', 'SUP-2024-006', @PROJ6_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-009.html', '/reports/QI-2024-009.pdf', '来料检验合格', @now, @now),
('QI-2024-010', 'QI-2024-010', NULL, '终检', 'production_order', 'PO-2024-006', @PROJ6_CORR, NULL, NULL, 'passed', NULL, 1, @admin_user_id, '2024-04-25 14:00:00', 1, '/reports/QI-2024-010.html', '/reports/QI-2024-010.pdf', '终检合格', @now, @now);

INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent, occurred_at)
VALUES
('TE-2024-006-1', 'EVT-2024-006-1', 'project_created', 'project', @PROJ6_ID, @PROJ6_CORR, NULL, JSON_OBJECT('code', 'PROJ-2024-006'), NULL, @admin_user_id, NULL, NULL, '2024-02-10 09:00:00'),
('TE-2024-006-2', 'EVT-2024-006-2', 'production_completed', 'production_order', 'PO-2024-006', @PROJ6_CORR, NULL, JSON_OBJECT('order_no', 'PRD-2024-006', 'actual_qty', 80), NULL, @admin_user_id, NULL, NULL, '2024-04-25 14:00:00');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-012', 'sales_order', 'SO-2024-006', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-013', '生产', 'PO-2024-006', '生产启动', '已完成', @admin_user_id, 'Admin User', '生产完成，待质检', @now, @now);

-- =====================================================
-- Project 7: 线缆组装项目
-- =====================================================
SET @PROJ7_ID = 'a7000000-0000-0000-0000-000000000007';
SET @PROJ7_BATCH = 'a7000000-0000-0000-0000-000000000017';
SET @PROJ7_CORR = 'a7000000-0000-0000-0000-000000000027';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ7_ID, 'PROJ-2024-007', '线缆组装项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', '进行中', '采购', @PROJ7_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ7_BATCH, 'BATCH-2024-007', @PROJ7_ID, @product_id, '线缆组装控制器', 500, 'pcs', 'standard', '活跃', '采购', @PROJ7_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-007', 'CON-2024-007', '线缆组装供货合同', 'sales', 'execution', 'project', @PROJ7_ID, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, @PROJ7_CORR, @PROJ7_ID, NULL, 250000.00, 'CNY', '执行中', '2024-03-01', '2024-03-15', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-007', 'SO-2024-007', '550e8400-e29b-41d4-a716-446655440014', @PROJ7_ID, NULL, @PROJ7_CORR, '已审批', 250000.00, 'CNY', '线缆组装订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-007', 'SO-2024-007', @product_id, 500, 500.00, 250000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-007', 'PRD-2024-007', @product_id, NULL, @PROJ7_CORR, NULL, NULL, '已排程', 500, 0, '2024-05-01', '2024-06-15', '线缆组装排程', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-007', 'PO-2024-007', @sup1, @PROJ7_CORR, NULL, NULL, '已审批', '2024-04-01', '2024-04-15', 75000.00, 'CNY', '线缆材料', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-012', 'SUP-2024-007', '10000000-0000-0000-0000-000000000005', 50, 1500.00, 75000.00, NULL, NULL);

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-023', 'sales_order', 'SO-2024-007', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-024', 'purchase', 'SUP-2024-007', '采购审批', '已审批', @admin_user_id, 'Admin User', '采购已审批', @now, @now);

-- =====================================================
-- Project 8: 外壳组装项目
-- =====================================================
SET @PROJ8_ID = 'a8000000-0000-0000-0000-000000000008';
SET @PROJ8_BATCH = 'a8000000-0000-0000-0000-000000000018';
SET @PROJ8_CORR = 'a8000000-0000-0000-0000-000000000028';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ8_ID, 'PROJ-2024-008', '外壳组装项目', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', '进行中', '生产', @PROJ8_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ8_BATCH, 'BATCH-2024-008', @PROJ8_ID, @product_id, '外壳控制器', 120, 'pcs', 'standard', '活跃', '生产', @PROJ8_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-008', 'CON-2024-008', '外壳组装合同', 'sales', 'execution', 'project', @PROJ8_ID, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, @PROJ8_CORR, @PROJ8_ID, NULL, 360000.00, 'CNY', '执行中', '2024-02-20', '2024-03-05', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-008', 'SO-2024-008', '550e8400-e29b-41d4-a716-446655440015', @PROJ8_ID, NULL, @PROJ8_CORR, '已审批', 360000.00, 'CNY', '外壳组装订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-008', 'SO-2024-008', @product_id, 120, 3000.00, 360000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-008', 'PRD-2024-008', @product_id, NULL, @PROJ8_CORR, NULL, NULL, '生产中', 120, 90, '2024-03-08', '2024-04-30', '外壳生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-008', 'PO-2024-008', @sup2, @PROJ8_CORR, NULL, NULL, '已入库', '2024-02-25', '2024-03-15', 108000.00, 'CNY', '外壳材料', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-013', 'SUP-2024-008', '10000000-0000-0000-0000-000000000004', 60, 1800.00, 108000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-011', 'QI-2024-011', NULL, '来料', 'purchase_order', 'SUP-2024-008', @PROJ8_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-15 09:00:00', 1, '/reports/QI-2024-011.html', '/reports/QI-2024-011.pdf', '材料检验合格', @now, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-008-1', 'PO-2024-008', 1, 50, '首批生产完成', @admin_user_id, '2024-03-20'),
('WR-2024-008-2', 'PO-2024-008', 2, 40, '次批生产完成', @admin_user_id, '2024-04-10');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-014', 'sales_order', 'SO-2024-008', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-015', '生产', 'PO-2024-008', '生产启动', '生产中', @admin_user_id, 'Admin User', '生产进行中', @now, NULL);

-- =====================================================
-- Project 9: 电路板生产项目 (fully completed)
-- =====================================================
SET @PROJ9_ID = 'a9000000-0000-0000-0000-000000000009';
SET @PROJ9_BATCH = 'a9000000-0000-0000-0000-000000000019';
SET @PROJ9_CORR = 'a9000000-0000-0000-0000-000000000029';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ9_ID, 'PROJ-2024-009', '电路板生产项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', '已完成', '配送', @PROJ9_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ9_BATCH, 'BATCH-2024-009', @PROJ9_ID, @product_id, '电路板控制器', 200, 'pcs', 'standard', '已完成', '配送', @PROJ9_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-009', 'CON-2024-009', '电路板供货合同', 'sales', '已完成', 'project', @PROJ9_ID, 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, @PROJ9_CORR, @PROJ9_ID, NULL, 400000.00, 'CNY', '已完成', '2024-01-05', '2024-01-20', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-009', 'SO-2024-009', '550e8400-e29b-41d4-a716-446655440014', @PROJ9_ID, NULL, @PROJ9_CORR, '已发货', 400000.00, 'CNY', '电路板订单', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-009', 'SO-2024-009', @product_id, 200, 2000.00, 400000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-009', 'PRD-2024-009', @product_id, NULL, @PROJ9_CORR, NULL, NULL, '已完成', 200, 200, '2024-01-22', '2024-03-01', '电路板生产', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-009', 'PO-2024-009', @sup2, @PROJ9_CORR, NULL, NULL, '已入库', '2024-01-25', '2024-02-10', 120000.00, 'CNY', 'PCB板材料', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-014', 'SUP-2024-009', '10000000-0000-0000-0000-000000000006', 40, 3000.00, 120000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-013', 'QI-2024-013', NULL, '终检', 'production_order', 'PO-2024-009', @PROJ9_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-01 15:00:00', 1, '/reports/QI-2024-013.html', '/reports/QI-2024-013.pdf', '终检合格', @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('OO-2024-005', 'OUT-2024-005', NULL, NULL, @PROJ9_CORR, @mat_fg, @wh_fg, 200, 'BATCH-2024-009', NULL, '已完成', '完成发货', @admin_user_id, @now, @now, NULL);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('SHIP-2024-005', 'SHIP-2024-005', 'SO-2024-009', @PROJ9_CORR, NULL, NULL, '顺丰速运', 'SF5556667778', '已发货', '2024-03-05 09:00:00', '2024-03-10', '2024-03-09 11:30:00', NULL, @admin_user_id, @now, @now);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-005', 'SHIP-2024-005', '刘经理', '2024-03-09 11:30:00', '完好签收', @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-004', 'INV-2024-004', 'sales', 'sales_order', 'SO-2024-009', @PROJ9_CORR, NULL, NULL, '550e8400-e29b-41d4-a716-446655440014', 400000.00, 52000.00, 'CNY', '已付款', '2024-03-10', '2024-04-10', @admin_user_id, @now, @now);

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-002', 'PAY-2024-002', 'INV-2024-004', 400000.00, 'bank_transfer', '2024-03-30 10:00:00', '全款已收讫', @admin_user_id, @now);

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-016', 'sales_order', 'SO-2024-009', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已完成', @now, @now),
('APR-2024-017', '生产', 'PO-2024-009', '生产启动', '已完成', @admin_user_id, 'Admin User', '生产已完成', @now, @now),
('APR-2024-018', 'shipment', 'SHIP-2024-005', '发货审批', '已审批', @admin_user_id, 'Admin User', '已发货', @now, @now);

-- =====================================================
-- Project 10: 控制系统集成项目
-- =====================================================
SET @PROJ10_ID = 'aa000000-0000-0000-0000-00000000000a';
SET @PROJ10_BATCH = 'aa000000-0000-0000-0000-00000000001a';
SET @PROJ10_CORR = 'aa000000-0000-0000-0000-00000000002a';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
(@PROJ10_ID, 'PROJ-2024-010', '控制系统集成项目', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', '进行中', '生产', @PROJ10_CORR, NULL, NULL, NULL, @admin_user_id, @now, @now, NULL);

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at)
VALUES
(@PROJ10_BATCH, 'BATCH-2024-010', @PROJ10_ID, @product_id, '集成控制系统', 30, 'sets', 'standard', '活跃', '生产', @PROJ10_CORR, NULL, NULL, NULL, NULL, @now, @now, NULL);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('CON-2024-010', 'CON-2024-010', '控制系统集成项目 Contract', 'sales', 'execution', 'project', @PROJ10_ID, 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, @PROJ10_CORR, @PROJ10_ID, NULL, 1500000.00, 'CNY', '执行中', '2024-02-25', '2024-03-10', '2024-12-31', NULL, @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('SO-2024-010', 'SO-2024-010', '550e8400-e29b-41d4-a716-446655440015', @PROJ10_ID, NULL, @PROJ10_CORR, '已审批', 1500000.00, 'CNY', '控制系统集成项目 Order', @admin_user_id, @now, @now);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('SOI-2024-010', 'SO-2024-010', @product_id, 30, 50000.00, 1500000.00);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('PO-2024-010', 'PRD-2024-010', @product_id, NULL, @PROJ10_CORR, NULL, NULL, '生产中', 30, 20, '2024-03-15', '2024-06-15', '控制系统集成', @admin_user_id, @now, @now, NULL);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('SUP-2024-010', 'PO-2024-010', @sup1, @PROJ10_CORR, NULL, NULL, '已入库', '2024-03-05', '2024-03-25', 450000.00, 'CNY', '系统元器件', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date)
VALUES
('POI-2024-015', 'SUP-2024-010', '10000000-0000-0000-0000-000000000004', 50, 4500.00, 225000.00, NULL, NULL),
('POI-2024-016', 'SUP-2024-010', '10000000-0000-0000-0000-000000000006', 30, 5000.00, 150000.00, NULL, NULL),
('POI-2024-017', 'SUP-2024-010', '10000000-0000-0000-0000-000000000007', 20, 3750.00, 75000.00, NULL, NULL);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('QI-2024-014', 'QI-2024-014', NULL, '来料', 'purchase_order', 'SUP-2024-010', @PROJ10_CORR, NULL, NULL, 'passed', NULL, 0, @admin_user_id, '2024-03-25 10:00:00', 1, '/reports/QI-2024-014.html', '/reports/QI-2024-014.pdf', '元器件检验合格', @now, @now);

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-010-1', 'PO-2024-010', 1, 10, '首批集成完成', @admin_user_id, '2024-04-05'),
('WR-2024-010-2', 'PO-2024-010', 2, 10, '次批集成完成', @admin_user_id, '2024-05-05');

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at)
VALUES
('APR-2024-019', 'sales_order', 'SO-2024-010', '销售订单审批', '已审批', @admin_user_id, 'Admin User', '订单已审批', @now, @now),
('APR-2024-020', '生产', 'PO-2024-010', '生产启动', '生产中', @admin_user_id, 'Admin User', '生产进行中', @now, NULL);

-- =====================================================
-- Batch Lineage Events
-- =====================================================
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_by, created_at)
VALUES
('BLE-2024-001', 'create', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 100, '初始批次创建', @admin_user_id, '2024-01-10 09:30:00'),
('BLE-2024-002', 'split', JSON_ARRAY(@PROJ1_BATCH), @PROJ1_BATCH, @PROJ1_ID, 85, '分批用于出库', @admin_user_id, '2024-04-20 09:00:00'),
('BLE-2024-003', 'create', JSON_ARRAY(@PROJ2_BATCH), @PROJ2_BATCH, @PROJ2_ID, 200, '初始批次创建', @admin_user_id, '2024-01-25 09:30:00'),
('BLE-2024-004', 'create', JSON_ARRAY(@PROJ5_BATCH), @PROJ5_BATCH, @PROJ5_ID, 300, '初始批次创建', @admin_user_id, '2024-01-10 09:30:00');

-- =====================================================
-- Verification Summary
-- =====================================================
SELECT '== Final Data Summary ==' as section;
SELECT 'Projects' as entity, COUNT(*) as count FROM projects WHERE code LIKE 'PROJ-2024-%';
SELECT '商品批次' as entity, COUNT(*) as count FROM goods_batches WHERE lot_no LIKE 'BATCH-2024-%';
SELECT 'Contracts' as entity, COUNT(*) as count FROM contracts WHERE contract_no LIKE 'CON-2024-%';
SELECT '销售订单' as entity, COUNT(*) as count FROM sales_orders WHERE order_no LIKE 'SO-2024-%';
SELECT '采购订单' as entity, COUNT(*) as count FROM purchase_orders WHERE order_no LIKE 'PO-2024-%';
SELECT '生产工单' as entity, COUNT(*) as count FROM production_orders WHERE order_no LIKE 'PRD-2024-%';
SELECT '生产报工' as entity, COUNT(*) as count FROM work_reports WHERE id LIKE 'WR-2024-%';
SELECT '质量检验' as entity, COUNT(*) as count FROM quality_inspections WHERE inspection_no LIKE 'QI-2024-%';
SELECT '出库单据' as entity, COUNT(*) as count FROM outbound_orders WHERE doc_no LIKE 'OUT-2024-%';
SELECT '库存事务' as entity, COUNT(*) as count FROM inventory_transactions WHERE transaction_no LIKE 'IT-2024-%';
SELECT 'Shipments' as entity, COUNT(*) as count FROM shipments WHERE shipment_no LIKE 'SHIP-2024-%';
SELECT '物流轨迹' as entity, COUNT(*) as count FROM shipment_tracks WHERE id LIKE 'ST-2024-%';
SELECT '签收记录' as entity, COUNT(*) as count FROM delivery_confirmations WHERE id LIKE 'DC-2024-%';
SELECT 'Invoices' as entity, COUNT(*) as count FROM invoices WHERE invoice_no LIKE 'INV-2024-%';
SELECT 'Payments' as entity, COUNT(*) as count FROM payments WHERE payment_no LIKE 'PAY-2024-%';
SELECT '审批记录' as entity, COUNT(*) as count FROM approval_records WHERE id LIKE 'APR-2024-%';
SELECT '追溯事件' as entity, COUNT(*) as count FROM traceability_events WHERE event_id LIKE 'EVT-2024-%';
SELECT '批次谱系' as entity, COUNT(*) as count FROM batch_lineage_events WHERE id LIKE 'BLE-2024-%';
