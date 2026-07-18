-- =====================================================
-- 制造业管理系统 - 测试数据生成脚本 (修正版)
-- 创建10个完整项目及完整业务数据
-- =====================================================

SET @now = NOW();
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';

-- =====================================================
-- 第1部分：清理现有测试数据
-- =====================================================

DELETE FROM quality_inspections WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM outbound_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM shipments WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM production_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM purchase_order_items WHERE order_id LIKE 'TEST-PURCH-%';
DELETE FROM purchase_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM sales_order_items WHERE order_id LIKE 'TEST-SO-%';
DELETE FROM sales_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM contracts WHERE project_id LIKE 'TEST-PROJ-%';

-- =====================================================
-- 第2部分：创建项目基础数据
-- =====================================================

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-001', 'PRJ-2024-MCH-001', '精密机械零件制造项目', 'manufacturing', 'in_progress', 'high', '2024-01-15', '2024-12-31', 65, 5000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-002', 'PRJ-2024-ELE-001', '电子元器件组装项目', 'assembly', 'in_progress', 'high', '2024-02-01', '2024-11-30', 45, 3500000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-003', 'PRJ-2024-PLS-001', '塑料制品生产项目', 'processing', 'completed', 'medium', '2024-01-01', '2024-06-30', 100, 2000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-004', 'PRJ-2024-SHT-001', '钣金件加工项目', 'processing', 'in_progress', 'high', '2024-03-01', '2024-09-30', 55, 2800000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-005', 'PRJ-2024-CMP-001', '复合材料研发项目', 'rd', 'in_progress', 'critical', '2024-01-20', '2024-12-31', 35, 8000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-006', 'PRJ-2024-AUT-001', '汽车零部件制造项目', 'manufacturing', 'in_progress', 'high', '2024-02-15', '2024-10-31', 70, 12000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-007', 'PRJ-2024-MED-001', '医疗器械部件项目', 'manufacturing', 'in_progress', 'critical', '2024-03-15', '2024-08-31', 50, 6000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-008', 'PRJ-2024-AER-001', '航空航天配件项目', 'manufacturing', 'in_progress', 'critical', '2024-01-10', '2024-12-31', 40, 15000000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-009', 'PRJ-2024-LED-001', 'LED照明产品项目', 'manufacturing', 'completed', 'medium', '2024-01-01', '2024-05-31', 100, 1500000.00, @admin_user_id, @admin_user_id, @now, @now);

INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-010', 'PRJ-2024-SEN-001', '智能传感器项目', 'rd', 'in_progress', 'high', '2024-04-01', '2024-12-31', 25, 4500000.00, @admin_user_id, @admin_user_id, @now, @now);

-- =====================================================
-- 第3部分：创建销售订单
-- =====================================================

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-001-001', 'SO-2024-001', 'CUST-001', 'TEST-PROJ-001', '2024-01-20', '2024-06-30', 'confirmed', 500000.00, 200000.00, 'partial', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-002-001', 'SO-2024-002', 'CUST-002', 'TEST-PROJ-002', '2024-02-10', '2024-07-31', 'confirmed', 350000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-003-001', 'SO-2024-003', 'CUST-003', 'TEST-PROJ-003', '2024-01-05', '2024-06-30', 'delivered', 200000.00, 200000.00, 'paid', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-004-001', 'SO-2024-004', 'CUST-004', 'TEST-PROJ-004', '2024-03-15', '2024-09-30', 'confirmed', 280000.00, 100000.00, 'partial', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-005-001', 'SO-2024-005', 'CUST-005', 'TEST-PROJ-005', '2024-01-25', '2024-12-31', 'draft', 800000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-006-001', 'SO-2024-006', 'CUST-001', 'TEST-PROJ-006', '2024-02-20', '2024-10-31', 'confirmed', 1200000.00, 400000.00, 'partial', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-007-001', 'SO-2024-007', 'CUST-006', 'TEST-PROJ-007', '2024-03-20', '2024-08-31', 'confirmed', 600000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-008-001', 'SO-2024-008', 'CUST-007', 'TEST-PROJ-008', '2024-01-15', '2024-12-31', 'confirmed', 1500000.00, 500000.00, 'partial', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-009-001', 'SO-2024-009', 'CUST-008', 'TEST-PROJ-009', '2024-01-08', '2024-05-31', 'delivered', 150000.00, 150000.00, 'paid', @admin_user_id, @now, @now);

INSERT INTO sales_orders (id, so_no, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-010-001', 'SO-2024-010', 'CUST-009', 'TEST-PROJ-010', '2024-04-10', '2024-12-31', 'draft', 450000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

-- =====================================================
-- 第4部分：创建生产订单
-- =====================================================

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-001-001', 'PO-2024-001', 'TEST-PROJ-001', 'TEST-SO-001-001', 'in_production', '2024-02-01', '2024-06-15', '2024-02-01', 65, 650, 623, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-002-001', 'PO-2024-002', 'TEST-PROJ-002', 'TEST-SO-002-001', 'in_production', '2024-03-01', '2024-07-15', '2024-03-01', 45, 450, 441, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-003-001', 'PO-2024-003', 'TEST-PROJ-003', 'TEST-SO-003-001', 'completed', '2024-01-15', '2024-06-20', '2024-01-15', '2024-06-18', 100, 1000, 985, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-004-001', 'PO-2024-004', 'TEST-PROJ-004', 'TEST-SO-004-001', 'in_production', '2024-04-01', '2024-09-15', '2024-04-01', 55, 550, 538, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-005-001', 'PO-2024-005', 'TEST-PROJ-005', 'TEST-SO-005-001', 'planned', '2024-02-01', '2024-12-15', 35, 0, 0, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-006-001', 'PO-2024-006', 'TEST-PROJ-006', 'TEST-SO-006-001', 'in_production', '2024-03-15', '2024-10-15', '2024-03-15', 70, 700, 686, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-007-001', 'PO-2024-007', 'TEST-PROJ-007', 'TEST-SO-007-001', 'in_production', '2024-04-01', '2024-08-15', '2024-04-01', 50, 500, 495, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-008-001', 'PO-2024-008', 'TEST-PROJ-008', 'TEST-SO-008-001', 'in_production', '2024-02-15', '2024-12-15', '2024-02-15', 40, 400, 396, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-009-001', 'PO-2024-009', 'TEST-PROJ-009', 'TEST-SO-009-001', 'completed', '2024-01-20', '2024-05-25', '2024-01-20', '2024-05-22', 100, 1500, 1485, @admin_user_id, @now, @now);

INSERT INTO production_orders (id, production_order_no, project_id, sales_order_id, status, planned_start_date, planned_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-010-001', 'PO-2024-010', 'TEST-PROJ-010', 'TEST-SO-010-001', 'planned', '2024-05-01', '2024-12-15', 25, 0, 0, @admin_user_id, @now, @now);

-- =====================================================
-- 第5部分：创建采购订单
-- =====================================================

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-001-001', 'PO-2024-MCH-001', 'SUP-001', 'TEST-PROJ-001', 'received', '2024-01-25', '2024-03-15', 150000.00, 150000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-001-001', 'TEST-PURCH-001-001', 'MAT-001', 100, 500.00, 50000.00, @now),
('TEST-PURCH-ITEM-001-002', 'TEST-PURCH-001-001', 'MAT-002', 200, 250.00, 50000.00, @now),
('TEST-PURCH-ITEM-001-003', 'TEST-PURCH-001-001', 'MAT-003', 50, 1000.00, 50000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-002-001', 'PO-2024-ELE-001', 'SUP-002', 'TEST-PROJ-002', 'partial', '2024-02-15', '2024-04-30', 120000.00, 80000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-002-001', 'TEST-PURCH-002-001', 'MAT-004', 500, 100.00, 50000.00, @now),
('TEST-PURCH-ITEM-002-002', 'TEST-PURCH-002-001', 'MAT-005', 400, 75.00, 30000.00, @now),
('TEST-PURCH-ITEM-002-003', 'TEST-PURCH-002-001', 'MAT-006', 200, 100.00, 20000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-003-001', 'PO-2024-PLS-001', 'SUP-003', 'TEST-PROJ-003', 'received', '2024-01-10', '2024-03-01', 80000.00, 80000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-003-001', 'TEST-PURCH-003-001', 'MAT-007', 1000, 40.00, 40000.00, @now),
('TEST-PURCH-ITEM-003-002', 'TEST-PURCH-003-001', 'MAT-008', 400, 100.00, 40000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-004-001', 'PO-2024-SHT-001', 'SUP-001', 'TEST-PROJ-004', 'confirmed', '2024-03-20', '2024-05-30', 100000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-004-001', 'TEST-PURCH-004-001', 'MAT-009', 500, 200.00, 100000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-005-001', 'PO-2024-CMP-001', 'SUP-004', 'TEST-PROJ-005', 'draft', '2024-02-01', '2024-04-15', 200000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-005-001', 'TEST-PURCH-005-001', 'MAT-010', 100, 1000.00, 100000.00, @now),
('TEST-PURCH-ITEM-005-002', 'TEST-PURCH-005-001', 'MAT-011', 100, 1000.00, 100000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-006-001', 'PO-2024-AUT-001', 'SUP-002', 'TEST-PROJ-006', 'partial', '2024-03-01', '2024-06-30', 350000.00, 200000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-006-001', 'TEST-PURCH-006-001', 'MAT-001', 300, 500.00, 150000.00, @now),
('TEST-PURCH-ITEM-006-002', 'TEST-PURCH-006-001', 'MAT-012', 200, 500.00, 100000.00, @now),
('TEST-PURCH-ITEM-006-003', 'TEST-PURCH-006-001', 'MAT-013', 100, 1000.00, 100000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-007-001', 'PO-2024-MED-001', 'SUP-005', 'TEST-PROJ-007', 'confirmed', '2024-04-01', '2024-06-30', 180000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-007-001', 'TEST-PURCH-007-001', 'MAT-014', 60, 1500.00, 90000.00, @now),
('TEST-PURCH-ITEM-007-002', 'TEST-PURCH-007-001', 'MAT-015', 90, 1000.00, 90000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-008-001', 'PO-2024-AER-001', 'SUP-004', 'TEST-PROJ-008', 'partial', '2024-02-10', '2024-05-30', 400000.00, 250000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-008-001', 'TEST-PURCH-008-001', 'MAT-016', 50, 2000.00, 100000.00, @now),
('TEST-PURCH-ITEM-008-002', 'TEST-PURCH-008-001', 'MAT-017', 100, 1500.00, 150000.00, @now),
('TEST-PURCH-ITEM-008-003', 'TEST-PURCH-008-001', 'MAT-018', 200, 750.00, 150000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-009-001', 'PO-2024-LED-001', 'SUP-003', 'TEST-PROJ-009', 'received', '2024-01-15', '2024-03-15', 60000.00, 60000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-009-001', 'TEST-PURCH-009-001', 'MAT-019', 2000, 15.00, 30000.00, @now),
('TEST-PURCH-ITEM-009-002', 'TEST-PURCH-009-001', 'MAT-020', 300, 100.00, 30000.00, @now);

INSERT INTO purchase_orders (id, po_no, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-010-001', 'PO-2024-SEN-001', 'SUP-002', 'TEST-PROJ-010', 'draft', '2024-04-15', '2024-07-31', 150000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, created_at)
VALUES
('TEST-PURCH-ITEM-010-001', 'TEST-PURCH-010-001', 'MAT-021', 100, 800.00, 80000.00, @now),
('TEST-PURCH-ITEM-010-002', 'TEST-PURCH-010-001', 'MAT-022', 70, 1000.00, 70000.00, @now);

-- =====================================================
-- 第6部分：创建物料批次
-- =====================================================

INSERT INTO goods_batches (id, batch_no, material_id, project_id, quantity, unit, production_date, warehouse_id, location, status, created_by, created_at)
VALUES
('BATCH-001-001', 'BATCH-2024-001', 'MAT-001', 'TEST-PROJ-001', 100, 'PCS', '2024-02-01', 'WH-001', 'A-01-01', 'available', @admin_user_id, @now),
('BATCH-001-002', 'BATCH-2024-002', 'MAT-002', 'TEST-PROJ-001', 200, 'PCS', '2024-02-01', 'WH-001', 'A-01-02', 'available', @admin_user_id, @now),
('BATCH-002-001', 'BATCH-2024-003', 'MAT-004', 'TEST-PROJ-002', 500, 'PCS', '2024-03-01', 'WH-001', 'A-02-01', 'available', @admin_user_id, @now),
('BATCH-003-001', 'BATCH-2024-004', 'MAT-007', 'TEST-PROJ-003', 1000, 'PCS', '2024-01-20', 'WH-001', 'B-01-01', 'available', @admin_user_id, @now),
('BATCH-006-001', 'BATCH-2024-005', 'MAT-001', 'TEST-PROJ-006', 300, 'PCS', '2024-03-15', 'WH-001', 'A-03-01', 'available', @admin_user_id, @now),
('BATCH-008-001', 'BATCH-2024-006', 'MAT-016', 'TEST-PROJ-008', 50, 'PCS', '2024-02-15', 'WH-001', 'C-01-01', 'available', @admin_user_id, @now),
('BATCH-009-001', 'BATCH-2024-007', 'MAT-019', 'TEST-PROJ-009', 2000, 'PCS', '2024-01-25', 'WH-001', 'D-01-01', 'available', @admin_user_id, @now);

-- =====================================================
-- 第7部分：创建质检记录
-- =====================================================

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-001-001', 'QI-2024-001', NULL, 'ipqc', 'production_order', 'TEST-PO-001-001', 'TEST-PROJ-001', NULL, 'qualified', @admin_user_id, '2024-04-15', 1, '/reports/qi-001.pdf', '/reports/qi-001-pdf.pdf', '第二批生产抽检', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-001-002', 'QI-2024-002', NULL, 'final', 'production_order', 'TEST-PO-001-001', 'TEST-PROJ-001', NULL, 'pending', @admin_user_id, @now, 0, NULL, NULL, '待最终检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-002-001', 'QI-2024-003', NULL, 'ipqc', 'production_order', 'TEST-PO-002-001', 'TEST-PROJ-002', NULL, 'qualified', @admin_user_id, '2024-05-10', 1, '/reports/qi-003.pdf', '/reports/qi-003-pdf.pdf', '组装工序检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-003-001', 'QI-2024-004', NULL, 'final', 'production_order', 'TEST-PO-003-001', 'TEST-PROJ-003', NULL, 'qualified', @admin_user_id, '2024-06-20', 1, '/reports/qi-004.pdf', '/reports/qi-004-pdf.pdf', '最终产品检验-已通过', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-004-001', 'QI-2024-005', NULL, 'ipqc', 'production_order', 'TEST-PO-004-001', 'TEST-PROJ-004', NULL, 'qualified', @admin_user_id, '2024-05-20', 1, '/reports/qi-005.pdf', '/reports/qi-005-pdf.pdf', '钣金折弯工序检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-005-001', 'QI-2024-006', NULL, 'material', 'purchase_order', 'TEST-PURCH-005-001', 'TEST-PROJ-005', NULL, 'pending', @admin_user_id, @now, 0, NULL, NULL, '原材料检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-006-001', 'QI-2024-007', NULL, 'ipqc', 'production_order', 'TEST-PO-006-001', 'TEST-PROJ-006', NULL, 'qualified', @admin_user_id, '2024-05-25', 1, '/reports/qi-007.pdf', '/reports/qi-007-pdf.pdf', '汽车零部件工序检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-007-001', 'QI-2024-008', NULL, 'final', 'production_order', 'TEST-PO-007-001', 'TEST-PROJ-007', NULL, 'qualified', @admin_user_id, '2024-05-30', 1, '/reports/qi-008.pdf', '/reports/qi-008-pdf.pdf', '医疗器械部件检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-008-001', 'QI-2024-009', NULL, 'ipqc', 'production_order', 'TEST-PO-008-001', 'TEST-PROJ-008', NULL, 'qualified', @admin_user_id, '2024-04-20', 1, '/reports/qi-009.pdf', '/reports/qi-009-pdf.pdf', '航空航天配件工序检验', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-009-001', 'QI-2024-010', NULL, 'final', 'production_order', 'TEST-PO-009-001', 'TEST-PROJ-009', NULL, 'qualified', @admin_user_id, '2024-05-25', 1, '/reports/qi-010.pdf', '/reports/qi-010-pdf.pdf', 'LED产品最终检验-已通过', @now, @now);

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, project_id, batch_id, result, inspector_id, inspection_date, report_generated, report_url, pdf_report_url, remark, created_at, updated_at)
VALUES
('TEST-QI-010-001', 'QI-2024-011', NULL, 'material', 'purchase_order', 'TEST-PURCH-010-001', 'TEST-PROJ-010', NULL, 'pending', @admin_user_id, @now, 0, NULL, NULL, '传感器原材料检验', @now, @now);

-- =====================================================
-- 第8部分：创建出库记录
-- =====================================================

INSERT INTO outbound_orders (id, doc_no, project_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at)
VALUES
('TEST-OB-001-001', 'OB-2024-001', 'TEST-PROJ-001', 'TEST-PO-001-001', 'MAT-001', 'WH-001', 650, 'LOT-2024-001', NULL, 'shipped', '第一批出货', @admin_user_id, @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at)
VALUES
('TEST-OB-002-001', 'OB-2024-002', 'TEST-PROJ-002', 'TEST-PO-002-001', 'MAT-004', 'WH-001', 450, 'LOT-2024-002', NULL, 'draft', '待确认出库', @admin_user_id, @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at)
VALUES
('TEST-OB-003-001', 'OB-2024-003', 'TEST-PROJ-003', 'TEST-PO-003-001', 'MAT-007', 'WH-001', 985, 'LOT-2024-003', NULL, 'shipped', '项目3完成出货', @admin_user_id, @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at)
VALUES
('TEST-OB-006-001', 'OB-2024-004', 'TEST-PROJ-006', 'TEST-PO-006-001', 'MAT-001', 'WH-001', 700, 'LOT-2024-004', NULL, 'confirmed', '待出库', @admin_user_id, @now, @now);

INSERT INTO outbound_orders (id, doc_no, project_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at)
VALUES
('TEST-OB-009-001', 'OB-2024-005', 'TEST-PROJ-009', 'TEST-PO-009-001', 'MAT-019', 'WH-001', 1485, 'LOT-2024-005', NULL, 'shipped', 'LED产品完成出货', @admin_user_id, @now, @now);

-- =====================================================
-- 第9部分：创建发货记录
-- =====================================================

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-001-001', 'SF-2024-001', 'TEST-SO-001-001', 'TEST-OB-001-001', 'TEST-PROJ-001', NULL, '顺丰速运', 'SF-2024-001', 'in_transit', '2024-05-16', @admin_user_id, @now, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, actual_arrival, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-003-001', 'SF-2024-002', 'TEST-SO-003-001', 'TEST-OB-003-001', 'TEST-PROJ-003', NULL, '德邦物流', 'DB-2024-002', 'delivered', '2024-06-26', '2024-06-28', @admin_user_id, @now, @now);

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, actual_arrival, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-009-001', 'SF-2024-003', 'TEST-SO-009-001', 'TEST-OB-009-001', 'TEST-PROJ-009', NULL, '中通快递', 'ZT-2024-003', 'delivered', '2024-05-29', '2024-05-31', @admin_user_id, @now, @now);

-- =====================================================
-- 第10部分：创建发票
-- =====================================================

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-001-001', 'INV-2024-001', 'vat_special', 'sales_order', 'TEST-SO-001-001', 'TEST-PROJ-001', NULL, 'CUST-001', 200000.00, 26000.00, 'CNY', 'paid', '2024-02-20', '2024-03-20', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-001-002', 'INV-2024-002', 'vat_special', 'sales_order', 'TEST-SO-001-001', 'TEST-PROJ-001', NULL, 'CUST-001', 299450.00, 38929.85, 'CNY', 'issued', '2024-05-15', '2024-06-15', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-003-001', 'INV-2024-003', 'vat_special', 'sales_order', 'TEST-SO-003-001', 'TEST-PROJ-003', NULL, 'CUST-003', 200000.00, 26000.00, 'CNY', 'paid', '2024-06-30', '2024-07-30', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-004-001', 'INV-2024-004', 'vat_special', 'sales_order', 'TEST-SO-004-001', 'TEST-PROJ-004', NULL, 'CUST-004', 100000.00, 13000.00, 'CNY', 'paid', '2024-04-15', '2024-05-15', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-006-001', 'INV-2024-005', 'vat_special', 'sales_order', 'TEST-SO-006-001', 'TEST-PROJ-006', NULL, 'CUST-001', 400000.00, 52000.00, 'CNY', 'paid', '2024-03-20', '2024-04-20', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-008-001', 'INV-2024-006', 'vat_special', 'sales_order', 'TEST-SO-008-001', 'TEST-PROJ-008', NULL, 'CUST-007', 500000.00, 65000.00, 'CNY', 'paid', '2024-02-15', '2024-03-15', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('TEST-INV-009-001', 'INV-2024-007', 'vat_special', 'sales_order', 'TEST-SO-009-001', 'TEST-PROJ-009', NULL, 'CUST-008', 150000.00, 19500.00, 'CNY', 'paid', '2024-05-31', '2024-06-30', @admin_user_id, @now, @now);

-- =====================================================
-- 第11部分：创建合同
-- =====================================================

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-001', 'CON-2024-001', '精密机械零件制造合同', 'sales', 'execution', 'project', 'TEST-PROJ-001', 'customer', 'CUST-001', '客户A', 'TEST-PROJ-001', NULL, 5000000.00, 'CNY', 'active', '2024-01-18', '2024-01-20', '2024-12-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-002', 'CON-2024-002', '电子元器件组装合同', 'sales', 'execution', 'project', 'TEST-PROJ-002', 'customer', 'CUST-002', '客户B', 'TEST-PROJ-002', NULL, 3500000.00, 'CNY', 'active', '2024-02-08', '2024-02-10', '2024-11-30', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-003', 'CON-2024-003', '塑料制品生产合同', 'sales', 'closed', 'project', 'TEST-PROJ-003', 'customer', 'CUST-003', '客户C', 'TEST-PROJ-003', NULL, 2000000.00, 'CNY', 'completed', '2024-01-03', '2024-01-05', '2024-06-30', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-004', 'CON-2024-004', '钣金件加工合同', 'sales', 'execution', 'project', 'TEST-PROJ-004', 'customer', 'CUST-004', '客户D', 'TEST-PROJ-004', NULL, 2800000.00, 'CNY', 'active', '2024-03-10', '2024-03-15', '2024-09-30', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-005', 'CON-2024-005', '复合材料研发合同', 'sales', 'execution', 'project', 'TEST-PROJ-005', 'customer', 'CUST-005', '客户E', 'TEST-PROJ-005', NULL, 8000000.00, 'CNY', 'active', '2024-01-22', '2024-01-25', '2024-12-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-006', 'CON-2024-006', '汽车零部件制造合同', 'sales', 'execution', 'project', 'TEST-PROJ-006', 'customer', 'CUST-001', '客户A', 'TEST-PROJ-006', NULL, 12000000.00, 'CNY', 'active', '2024-02-18', '2024-02-20', '2024-10-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-007', 'CON-2024-007', '医疗器械部件合同', 'sales', 'execution', 'project', 'TEST-PROJ-007', 'customer', 'CUST-006', '客户F', 'TEST-PROJ-007', NULL, 6000000.00, 'CNY', 'active', '2024-03-18', '2024-03-20', '2024-08-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-008', 'CON-2024-008', '航空航天配件合同', 'sales', 'execution', 'project', 'TEST-PROJ-008', 'customer', 'CUST-007', '客户G', 'TEST-PROJ-008', NULL, 15000000.00, 'CNY', 'active', '2024-01-12', '2024-01-15', '2024-12-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-009', 'CON-2024-009', 'LED照明产品合同', 'sales', 'closed', 'project', 'TEST-PROJ-009', 'customer', 'CUST-008', '客户H', 'TEST-PROJ-009', NULL, 1500000.00, 'CNY', 'completed', '2024-01-05', '2024-01-08', '2024-05-31', @admin_user_id, @now, @now);

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-010', 'CON-2024-010', '智能传感器研发合同', 'sales', 'execution', 'project', 'TEST-PROJ-010', 'customer', 'CUST-009', '客户I', 'TEST-PROJ-010', NULL, 4500000.00, 'CNY', 'active', '2024-04-08', '2024-04-10', '2024-12-31', @admin_user_id, @now, @now);

-- =====================================================
-- 完成提示
-- =====================================================
SELECT '=== 测试数据创建完成 ===' AS message;
SELECT '10个项目' AS data_type, COUNT(*) AS count FROM projects WHERE project_code LIKE 'PRJ-2024%';
SELECT '10个销售订单' AS data_type, COUNT(*) AS count FROM sales_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '10个生产订单' AS data_type, COUNT(*) AS count FROM production_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '10个采购订单' AS data_type, COUNT(*) AS count FROM purchase_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '11个质检记录' AS data_type, COUNT(*) AS count FROM quality_inspections WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '5个出库记录' AS data_type, COUNT(*) AS count FROM outbound_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '3个发货记录' AS data_type, COUNT(*) AS count FROM shipments WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '7个发票' AS data_type, COUNT(*) AS count FROM invoices WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '10个合同' AS data_type, COUNT(*) AS count FROM contracts WHERE project_id LIKE 'TEST-PROJ-%';
