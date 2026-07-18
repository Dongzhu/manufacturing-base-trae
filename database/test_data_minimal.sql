-- =====================================================
-- 制造业管理系统 - 最小测试数据
-- =====================================================

SET @now = NOW();
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';

-- 使用已存在的客户ID
SET @CUSTOMER_1 = '550e8400-e29b-41d4-a716-446655440014';
SET @CUSTOMER_2 = '550e8400-e29b-41d4-a716-446655440015';

-- 使用已存在的供应商ID
SET @SUPPLIER_1 = '550e8400-e29b-41d4-a716-446655440001';
SET @SUPPLIER_2 = '550e8400-e29b-41d4-a716-446655440002';
SET @SUPPLIER_3 = '550e8400-e29b-41d4-a716-446655440003';

-- 使用已存在的物料ID (materials表中)
SET @MATERIAL_1 = '550e8400-e29b-41d4-a716-446655440004';
SET @MATERIAL_2 = '550e8400-e29b-41d4-a716-446655440005';

-- 使用已存在的产品ID (products表中)
SET @PRODUCT_1 = '550e8400-e29b-41d4-a716-446655440009';
SET @PRODUCT_2 = '550e8400-e29b-41d4-a716-446655440010';

-- 使用已存在的仓库ID
SET @WAREHOUSE_1 = '550e8400-e29b-41d4-a716-446655440011';

-- =====================================================
-- 清理测试数据
-- =====================================================

DELETE FROM quality_inspections WHERE project_id LIKE 'TEST-%';
DELETE FROM outbound_orders WHERE project_id LIKE 'TEST-%';
DELETE FROM shipments WHERE project_id LIKE 'TEST-%';
DELETE FROM production_orders WHERE project_id LIKE 'TEST-%';
DELETE FROM purchase_order_items WHERE order_id LIKE 'TEST-%';
DELETE FROM purchase_orders WHERE project_id LIKE 'TEST-%';
DELETE FROM sales_order_items WHERE order_id LIKE 'TEST-%';
DELETE FROM sales_orders WHERE project_id LIKE 'TEST-%';
DELETE FROM contracts WHERE project_id LIKE 'TEST-%';
DELETE FROM projects WHERE code LIKE 'TEST-%';

-- =====================================================
-- 创建项目
-- =====================================================

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PROJ-001', 'TEST-PRJ-001', 'Test Project 1 - Machining', @CUSTOMER_1, 'Beijing Technology Co.', 'standard', 'in_progress', 'process', 'TEST-PROJ-001', NULL, '首批小批量试制项目', '{"priority":"high","industry":"electronics"}', @admin_user_id, @now, @now, NULL);

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PROJ-002', 'TEST-PRJ-002', 'Test Project 2 - Assembly', @CUSTOMER_2, 'Guangzhou Smart Manufacturing', 'standard', 'in_progress', 'process', 'TEST-PROJ-002', NULL, '装配测试项目', '{"priority":"medium","industry":"manufacturing"}', @admin_user_id, @now, @now, NULL);

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PROJ-003', 'TEST-PRJ-003', 'Test Project 3 - Completed', @CUSTOMER_1, 'Beijing Technology Co.', 'standard', 'completed', 'shipped', 'TEST-PROJ-003', NULL, '已完成项目', '{"priority":"low","industry":"electronics"}', @admin_user_id, @now, @now, NULL);

-- =====================================================
-- 创建销售订单
-- =====================================================

INSERT INTO sales_orders (id, order_no, customer_id, project_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('TEST-SO-001', 'TEST-SO-001', @CUSTOMER_1, 'TEST-PROJ-001', 'TEST-SO-001', 'confirmed', 100000.00, 'CNY', '机加工订单', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('TEST-SO-002', 'TEST-SO-002', @CUSTOMER_2, 'TEST-PROJ-002', 'TEST-SO-002', 'confirmed', 80000.00, 'CNY', '装配订单', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, order_no, customer_id, project_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at)
VALUES
('TEST-SO-003', 'TEST-SO-003', @CUSTOMER_1, 'TEST-PROJ-003', 'TEST-SO-003', 'delivered', 50000.00, 'CNY', '已交付订单', @admin_user_id, @now, @now);

-- =====================================================
-- 创建销售订单明细
-- =====================================================

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES
('TEST-SOI-001', 'TEST-SO-001', @PRODUCT_1, 100, 1000.00, 100000.00),
('TEST-SOI-002', 'TEST-SO-002', @PRODUCT_2, 80, 1000.00, 80000.00),
('TEST-SOI-003', 'TEST-SO-003', @PRODUCT_1, 50, 1000.00, 50000.00);

-- =====================================================
-- 创建生产订单
-- =====================================================

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PO-001', 'TEST-PO-001', @PRODUCT_1, NULL, 'TEST-SO-001', 'TEST-PROJ-001', NULL, 'in_progress', 100, 60, @now, NULL, '机加工生产订单', @admin_user_id, @now, @now, NULL);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PO-002', 'TEST-PO-002', @PRODUCT_2, NULL, 'TEST-SO-002', 'TEST-PROJ-002', NULL, 'in_progress', 80, 35, @now, NULL, '装配生产订单', @admin_user_id, @now, @now, NULL);

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-PO-003', 'TEST-PO-003', @PRODUCT_1, NULL, 'TEST-SO-003', 'TEST-PROJ-003', NULL, 'completed', 50, 50, '2024-01-15', '2024-06-18', '已完成生产', @admin_user_id, @now, @now, NULL);

-- =====================================================
-- 创建采购订单
-- =====================================================

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('TEST-PURCH-001', 'TEST-PURCH-001', @SUPPLIER_1, 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'received', @now, '2024-03-15', 30000.00, 'CNY', '电子元器件采购', '{"payment_terms":"30_days"}', @admin_user_id, @admin_user_id, @now, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES
('TEST-POI-001-001', 'TEST-PURCH-001', @MATERIAL_1, 50, 300.00, 15000.00, NULL, NULL, @now),
('TEST-POI-001-002', 'TEST-PURCH-001', @MATERIAL_2, 50, 300.00, 15000.00, NULL, NULL, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('TEST-PURCH-002', 'TEST-PURCH-002', @SUPPLIER_2, 'TEST-PO-002', 'TEST-PROJ-002', NULL, 'partial', @now, '2024-04-30', 20000.00, 'CNY', '结构件采购', '{"payment_terms":"45_days"}', @admin_user_id, @admin_user_id, @now, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES
('TEST-POI-002-001', 'TEST-PURCH-002', @MATERIAL_1, 40, 250.00, 10000.00, NULL, NULL, @now),
('TEST-POI-002-002', 'TEST-PURCH-002', @MATERIAL_2, 40, 250.00, 10000.00, NULL, NULL, @now);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at)
VALUES
('TEST-PURCH-003', 'TEST-PURCH-003', @SUPPLIER_3, 'TEST-PO-003', 'TEST-PROJ-003', NULL, 'received', @now, '2024-03-01', 15000.00, 'CNY', '原材料采购', '{"payment_terms":"30_days"}', @admin_user_id, @admin_user_id, @now, @now, @now, NULL);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES
('TEST-POI-003-001', 'TEST-PURCH-003', @MATERIAL_1, 30, 250.00, 7500.00, NULL, NULL, @now),
('TEST-POI-003-002', 'TEST-PURCH-003', @MATERIAL_2, 30, 250.00, 7500.00, NULL, NULL, @now);

-- =====================================================
-- 创建质检记录
-- =====================================================

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-001', 'TEST-QI-001', NULL, 'ipqc', 'production_order', 'TEST-PO-001', 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'qualified', '{"dimension":"10.02mm","surface_roughness":"Ra1.6"}', 0, @admin_user_id, @now, 1, '/reports/qi-001.pdf', '/reports/qi-001-pdf.pdf', 'First batch inspection passed', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-002', 'TEST-QI-002', NULL, 'final', 'production_order', 'TEST-PO-001', 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'pending', NULL, 0, @admin_user_id, @now, 0, NULL, NULL, 'Pending final inspection', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-003', 'TEST-QI-003', NULL, 'ipqc', 'production_order', 'TEST-PO-002', 'TEST-PO-002', 'TEST-PROJ-002', NULL, 'qualified', '{"assembly_quality":"good","torque":"5Nm"}', 0, @admin_user_id, @now, 1, '/reports/qi-003.pdf', '/reports/qi-003-pdf.pdf', 'Assembly process inspection passed', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-004', 'TEST-QI-004', NULL, 'final', 'production_order', 'TEST-PO-003', 'TEST-PO-003', 'TEST-PROJ-003', NULL, 'qualified', '{"final_check":"passed","packaging":"ok"}', 0, @admin_user_id, @now, 1, '/reports/qi-004.pdf', '/reports/qi-004-pdf.pdf', 'Final inspection completed', @now, @now);

-- =====================================================
-- 创建出库记录
-- =====================================================

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-OB-001', 'TEST-OB-001', 'TEST-PROJ-001', NULL, 'TEST-PO-001', @MATERIAL_1, @WAREHOUSE_1, 60, 'LOT-001', NULL, 'shipped', '成品出库', @admin_user_id, @now, @now, NULL);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-OB-002', 'TEST-OB-002', 'TEST-PROJ-002', NULL, 'TEST-PO-002', @MATERIAL_2, @WAREHOUSE_1, 35, 'LOT-002', NULL, 'draft', '待出库', @admin_user_id, @now, @now, NULL);

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at)
VALUES
('TEST-OB-003', 'TEST-OB-003', 'TEST-PROJ-003', NULL, 'TEST-PO-003', @MATERIAL_1, @WAREHOUSE_1, 50, 'LOT-003', NULL, 'shipped', '已完成出库', @admin_user_id, @now, @now, NULL);

-- =====================================================
-- 创建发货记录
-- =====================================================

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-001', 'TEST-SHIP-001', 'TEST-SO-001', 'TEST-OB-001', 'TEST-PROJ-001', NULL, 'SF Express', 'SF-001', 'in_transit', @now, '2024-03-20', NULL, NULL, @admin_user_id, @now, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-002', 'TEST-SHIP-002', 'TEST-SO-003', 'TEST-OB-003', 'TEST-PROJ-003', NULL, 'Deppon', 'DB-002', 'delivered', '2024-06-26', '2024-06-28', '2024-06-28', '/proofs/ship-002.jpg', @admin_user_id, @now, @now);

-- =====================================================
-- 创建发票
-- =====================================================

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-001', 'TEST-INV-001', 'vat_special', 'sales_order', 'TEST-SO-001', 'TEST-SO-001', 'TEST-PROJ-001', NULL, @CUSTOMER_1, 50000.00, 6500.00, 'CNY', 'paid', '2024-02-20', '2024-03-20', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-002', 'TEST-INV-002', 'vat_special', 'sales_order', 'TEST-SO-003', 'TEST-SO-003', 'TEST-PROJ-003', NULL, @CUSTOMER_1, 50000.00, 6500.00, 'CNY', 'paid', '2024-06-30', '2024-07-30', @admin_user_id, @now, @now);

-- =====================================================
-- 创建合同
-- =====================================================

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, material_id, material_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('TEST-CON-001', 'TEST-CON-001', 'Test Contract 1', 'sales', 'execution', 'project', 'TEST-PROJ-001', 'TEST-CON-001', 'customer', @CUSTOMER_1, 'Beijing Technology Co.', NULL, NULL, 'TEST-PROJ-001', NULL, 100000.00, 'CNY', 'active', '2024-01-18', '2024-01-20', '2024-12-31', '机加工项目合同', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, material_id, material_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('TEST-CON-002', 'TEST-CON-002', 'Test Contract 2', 'sales', 'execution', 'project', 'TEST-PROJ-002', 'TEST-CON-002', 'customer', @CUSTOMER_2, 'Guangzhou Smart Manufacturing', NULL, NULL, 'TEST-PROJ-002', NULL, 80000.00, 'CNY', 'active', '2024-02-08', '2024-02-10', '2024-11-30', '装配项目合同', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, material_id, material_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at)
VALUES
('TEST-CON-003', 'TEST-CON-003', 'Test Contract 3', 'sales', 'closed', 'project', 'TEST-PROJ-003', 'TEST-CON-003', 'customer', @CUSTOMER_1, 'Beijing Technology Co.', NULL, NULL, 'TEST-PROJ-003', NULL, 50000.00, 'CNY', 'completed', '2024-01-03', '2024-01-05', '2024-06-30', '已完成项目合同', @admin_user_id, @now, @now);

-- =====================================================
-- 输出统计信息
-- =====================================================
SELECT '=== Test Data Created Successfully ===' AS message;
SELECT '3 projects' AS data_type, COUNT(*) AS count FROM projects WHERE code LIKE 'TEST-%';
SELECT '3 sales orders' AS data_type, COUNT(*) AS count FROM sales_orders WHERE project_id LIKE 'TEST-%';
SELECT '3 sales order items' AS data_type, COUNT(*) AS count FROM sales_order_items WHERE order_id LIKE 'TEST-SO-%';
SELECT '3 production orders' AS data_type, COUNT(*) AS count FROM production_orders WHERE project_id LIKE 'TEST-%';
SELECT '3 purchase orders' AS data_type, COUNT(*) AS count FROM purchase_orders WHERE project_id LIKE 'TEST-%';
SELECT '6 purchase items' AS data_type, COUNT(*) AS count FROM purchase_order_items WHERE order_id LIKE 'TEST-PURCH-%';
SELECT '4 quality inspections' AS data_type, COUNT(*) AS count FROM quality_inspections WHERE project_id LIKE 'TEST-%';
SELECT '3 outbound orders' AS data_type, COUNT(*) AS count FROM outbound_orders WHERE project_id LIKE 'TEST-%';
SELECT '2 shipments' AS data_type, COUNT(*) AS count FROM shipments WHERE project_id LIKE 'TEST-%';
SELECT '2 invoices' AS data_type, COUNT(*) AS count FROM invoices WHERE project_id LIKE 'TEST-%';
SELECT '3 contracts' AS data_type, COUNT(*) AS count FROM contracts WHERE project_id LIKE 'TEST-%';
