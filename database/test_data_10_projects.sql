-- =====================================================
-- 制造业管理系统 - 测试数据生成脚本
-- 创建10个完整项目及完整业务数据
-- =====================================================

-- 设置变量
SET @now = NOW();
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';

-- =====================================================
-- 第1部分：清理现有测试数据
-- =====================================================

-- 清理相关业务数据（按依赖关系逆序）
DELETE FROM quality_inspections WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM outbound_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM shipments WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM production_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM purchase_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM sales_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM invoices WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM payments WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM approval_records WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM contracts WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM goods_batches WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM document_files WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM project_relations WHERE parent_project_id LIKE 'TEST-PROJ-%' OR child_project_id LIKE 'TEST-PROJ-%';
DELETE FROM projects WHERE project_code LIKE 'TEST-PROJ-%';

-- =====================================================
-- 第2部分：创建项目基础数据
-- =====================================================

-- 项目1：精密机械零件制造项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-001', 'PRJ-2024-MCH-001', '精密机械零件制造项目', 'manufacturing', 'in_progress', 'high', '2024-01-15', '2024-12-31', 65, 5000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目2：电子元器件组装项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-002', 'PRJ-2024-ELE-001', '电子元器件组装项目', 'assembly', 'in_progress', 'high', '2024-02-01', '2024-11-30', 45, 3500000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目3：塑料制品生产项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-003', 'PRJ-2024-PLS-001', '塑料制品生产项目', 'processing', 'completed', 'medium', '2024-01-01', '2024-06-30', 100, 2000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目4：钣金件加工项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-004', 'PRJ-2024-SHT-001', '钣金件加工项目', 'processing', 'in_progress', 'high', '2024-03-01', '2024-09-30', 55, 2800000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目5：复合材料研发项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-005', 'PRJ-2024-CMP-001', '复合材料研发项目', 'rd', 'in_progress', 'critical', '2024-01-20', '2024-12-31', 35, 8000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目6：汽车零部件制造项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-006', 'PRJ-2024-AUT-001', '汽车零部件制造项目', 'manufacturing', 'in_progress', 'high', '2024-02-15', '2024-10-31', 70, 12000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目7：医疗器械部件项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-007', 'PRJ-2024-MED-001', '医疗器械部件项目', 'manufacturing', 'in_progress', 'critical', '2024-03-15', '2024-08-31', 50, 6000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目8：航空航天配件项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-008', 'PRJ-2024-AER-001', '航空航天配件项目', 'manufacturing', 'in_progress', 'critical', '2024-01-10', '2024-12-31', 40, 15000000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目9：LED照明产品项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-009', 'PRJ-2024-LED-001', 'LED照明产品项目', 'manufacturing', 'completed', 'medium', '2024-01-01', '2024-05-31', 100, 1500000.00, @admin_user_id, @admin_user_id, @now, @now);

-- 项目10：智能传感器项目
INSERT INTO projects (id, project_code, name, project_type, status, priority, start_date, target_date, progress, budget, manager_id, created_by, created_at, updated_at)
VALUES
('TEST-PROJ-010', 'PRJ-2024-SEN-001', '智能传感器项目', 'rd', 'in_progress', 'high', '2024-04-01', '2024-12-31', 25, 4500000.00, @admin_user_id, @admin_user_id, @now, @now);

-- =====================================================
-- 第3部分：创建销售订单
-- =====================================================

-- 项目1 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-001-001', 'SO-2024-001', 'CUST-001', 'TEST-PROJ-001', '2024-01-20', '2024-06-30', 'confirmed', 500000.00, 200000.00, 'partial', @admin_user_id, @now, @now);

-- 项目2 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-002-001', 'SO-2024-002', 'CUST-002', 'TEST-PROJ-002', '2024-02-10', '2024-07-31', 'confirmed', 350000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

-- 项目3 销售订单（已完成）
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-003-001', 'SO-2024-003', 'CUST-003', 'TEST-PROJ-003', '2024-01-05', '2024-06-30', 'delivered', 200000.00, 200000.00, 'paid', @admin_user_id, @now, @now);

-- 项目4 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-004-001', 'SO-2024-004', 'CUST-004', 'TEST-PROJ-004', '2024-03-15', '2024-09-30', 'confirmed', 280000.00, 100000.00, 'partial', @admin_user_id, @now, @now);

-- 项目5 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-005-001', 'SO-2024-005', 'CUST-005', 'TEST-PROJ-005', '2024-01-25', '2024-12-31', 'draft', 800000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

-- 项目6 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-006-001', 'SO-2024-006', 'CUST-001', 'TEST-PROJ-006', '2024-02-20', '2024-10-31', 'confirmed', 1200000.00, 400000.00, 'partial', @admin_user_id, @now, @now);

-- 项目7 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-007-001', 'SO-2024-007', 'CUST-006', 'TEST-PROJ-007', '2024-03-20', '2024-08-31', 'confirmed', 600000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

-- 项目8 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-008-001', 'SO-2024-008', 'CUST-007', 'TEST-PROJ-008', '2024-01-15', '2024-12-31', 'confirmed', 1500000.00, 500000.00, 'partial', @admin_user_id, @now, @now);

-- 项目9 销售订单（已完成）
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-009-001', 'SO-2024-009', 'CUST-008', 'TEST-PROJ-009', '2024-01-08', '2024-05-31', 'delivered', 150000.00, 150000.00, 'paid', @admin_user_id, @now, @now);

-- 项目10 销售订单
INSERT INTO sales_orders (id, order_number, customer_id, project_id, order_date, delivery_date, status, total_amount, paid_amount, payment_status, created_by, created_at, updated_at)
VALUES
('TEST-SO-010-001', 'SO-2024-010', 'CUST-009', 'TEST-PROJ-010', '2024-04-10', '2024-12-31', 'draft', 450000.00, 0.00, 'unpaid', @admin_user_id, @now, @now);

-- =====================================================
-- 第4部分：创建生产订单
-- =====================================================

-- 项目1 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-001-001', 'PO-2024-001', 'TEST-PROJ-001', 'TEST-SO-001-001', 'in_production', '2024-02-01', '2024-06-15', '2024-02-01', NULL, 65, 650, 623, @admin_user_id, @now, @now);

-- 项目2 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-002-001', 'PO-2024-002', 'TEST-PROJ-002', 'TEST-SO-002-001', 'in_production', '2024-03-01', '2024-07-15', '2024-03-01', NULL, 45, 450, 441, @admin_user_id, @now, @now);

-- 项目3 生产订单（已完成）
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-003-001', 'PO-2024-003', 'TEST-PROJ-003', 'TEST-SO-003-001', 'completed', '2024-01-15', '2024-06-20', '2024-01-15', '2024-06-18', 100, 1000, 985, @admin_user_id, @now, @now);

-- 项目4 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-004-001', 'PO-2024-004', 'TEST-PROJ-004', 'TEST-SO-004-001', 'in_production', '2024-04-01', '2024-09-15', '2024-04-01', NULL, 55, 550, 538, @admin_user_id, @now, @now);

-- 项目5 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-005-001', 'PO-2024-005', 'TEST-PROJ-005', 'TEST-SO-005-001', 'planned', '2024-02-01', '2024-12-15', NULL, NULL, 35, 0, 0, @admin_user_id, @now, @now);

-- 项目6 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-006-001', 'PO-2024-006', 'TEST-PROJ-006', 'TEST-SO-006-001', 'in_production', '2024-03-15', '2024-10-15', '2024-03-15', NULL, 70, 700, 686, @admin_user_id, @now, @now);

-- 项目7 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-007-001', 'PO-2024-007', 'TEST-PROJ-007', 'TEST-SO-007-001', 'in_production', '2024-04-01', '2024-08-15', '2024-04-01', NULL, 50, 500, 495, @admin_user_id, @now, @now);

-- 项目8 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-008-001', 'PO-2024-008', 'TEST-PROJ-008', 'TEST-SO-008-001', 'in_production', '2024-02-15', '2024-12-15', '2024-02-15', NULL, 40, 400, 396, @admin_user_id, @now, @now);

-- 项目9 生产订单（已完成）
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-009-001', 'PO-2024-009', 'TEST-PROJ-009', 'TEST-SO-009-001', 'completed', '2024-01-20', '2024-05-25', '2024-01-20', '2024-05-22', 100, 1500, 1485, @admin_user_id, @now, @now);

-- 项目10 生产订单
INSERT INTO production_orders (id, order_number, project_id, sales_order_id, status, planned_start_date, planned_end_date, actual_start_date, actual_end_date, progress, output_quantity, qualified_quantity, created_by, created_at, updated_at)
VALUES
('TEST-PO-010-001', 'PO-2024-010', 'TEST-PROJ-010', 'TEST-SO-010-001', 'planned', '2024-05-01', '2024-12-15', NULL, NULL, 25, 0, 0, @admin_user_id, @now, @now);

-- =====================================================
-- 第5部分：创建物料和采购订单
-- =====================================================

-- 项目1 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-001-001', 'PO-2024-MCH-001', 'SUP-001', 'TEST-PROJ-001', 'received', '2024-01-25', '2024-03-15', 150000.00, 150000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-001-001', 'TEST-PURCH-001-001', 'MAT-001', 100, 500.00, 50000.00, 100, @now),
('TEST-PURCH-ITEM-001-002', 'TEST-PURCH-001-001', 'MAT-002', 200, 250.00, 50000.00, 200, @now),
('TEST-PURCH-ITEM-001-003', 'TEST-PURCH-001-001', 'MAT-003', 50, 1000.00, 50000.00, 50, @now);

-- 项目2 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-002-001', 'PO-2024-ELE-001', 'SUP-002', 'TEST-PROJ-002', 'partial', '2024-02-15', '2024-04-30', 120000.00, 80000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-002-001', 'TEST-PURCH-002-001', 'MAT-004', 500, 100.00, 50000.00, 500, @now),
('TEST-PURCH-ITEM-002-002', 'TEST-PURCH-002-001', 'MAT-005', 400, 75.00, 30000.00, 300, @now),
('TEST-PURCH-ITEM-002-003', 'TEST-PURCH-002-001', 'MAT-006', 200, 100.00, 20000.00, 0, @now);

-- 项目3 采购订单（已完成）
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-003-001', 'PO-2024-PLS-001', 'SUP-003', 'TEST-PROJ-003', 'received', '2024-01-10', '2024-03-01', 80000.00, 80000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-003-001', 'TEST-PURCH-003-001', 'MAT-007', 1000, 40.00, 40000.00, 1000, @now),
('TEST-PURCH-ITEM-003-002', 'TEST-PURCH-003-001', 'MAT-008', 400, 100.00, 40000.00, 400, @now);

-- 项目4 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-004-001', 'PO-2024-SHT-001', 'SUP-001', 'TEST-PROJ-004', 'confirmed', '2024-03-20', '2024-05-30', 100000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-004-001', 'TEST-PURCH-004-001', 'MAT-009', 500, 200.00, 100000.00, 0, @now);

-- 项目5 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-005-001', 'PO-2024-CMP-001', 'SUP-004', 'TEST-PROJ-005', 'draft', '2024-02-01', '2024-04-15', 200000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-005-001', 'TEST-PURCH-005-001', 'MAT-010', 100, 1000.00, 100000.00, 0, @now),
('TEST-PURCH-ITEM-005-002', 'TEST-PURCH-005-001', 'MAT-011', 100, 1000.00, 100000.00, 0, @now);

-- 项目6 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-006-001', 'PO-2024-AUT-001', 'SUP-002', 'TEST-PROJ-006', 'partial', '2024-03-01', '2024-06-30', 350000.00, 200000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-006-001', 'TEST-PURCH-006-001', 'MAT-001', 300, 500.00, 150000.00, 300, @now),
('TEST-PURCH-ITEM-006-002', 'TEST-PURCH-006-001', 'MAT-012', 200, 500.00, 100000.00, 100, @now),
('TEST-PURCH-ITEM-006-003', 'TEST-PURCH-006-001', 'MAT-013', 100, 1000.00, 100000.00, 0, @now);

-- 项目7 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-007-001', 'PO-2024-MED-001', 'SUP-005', 'TEST-PROJ-007', 'confirmed', '2024-04-01', '2024-06-30', 180000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-007-001', 'TEST-PURCH-007-001', 'MAT-014', 60, 1500.00, 90000.00, 0, @now),
('TEST-PURCH-ITEM-007-002', 'TEST-PURCH-007-001', 'MAT-015', 90, 1000.00, 90000.00, 0, @now);

-- 项目8 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-008-001', 'PO-2024-AER-001', 'SUP-004', 'TEST-PROJ-008', 'partial', '2024-02-10', '2024-05-30', 400000.00, 250000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-008-001', 'TEST-PURCH-008-001', 'MAT-016', 50, 2000.00, 100000.00, 50, @now),
('TEST-PURCH-ITEM-008-002', 'TEST-PURCH-008-001', 'MAT-017', 100, 1500.00, 150000.00, 100, @now),
('TEST-PURCH-ITEM-008-003', 'TEST-PURCH-008-001', 'MAT-018', 200, 750.00, 150000.00, 0, @now);

-- 项目9 采购订单（已完成）
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-009-001', 'PO-2024-LED-001', 'SUP-003', 'TEST-PROJ-009', 'received', '2024-01-15', '2024-03-15', 60000.00, 60000.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-009-001', 'TEST-PURCH-009-001', 'MAT-019', 2000, 15.00, 30000.00, 2000, @now),
('TEST-PURCH-ITEM-009-002', 'TEST-PURCH-009-001', 'MAT-020', 300, 100.00, 30000.00, 300, @now);

-- 项目10 采购订单
INSERT INTO purchase_orders (id, order_number, supplier_id, project_id, status, order_date, expected_date, total_amount, received_amount, created_by, created_at, updated_at)
VALUES
('TEST-PURCH-010-001', 'PO-2024-SEN-001', 'SUP-002', 'TEST-PROJ-010', 'draft', '2024-04-15', '2024-07-31', 150000.00, 0.00, @admin_user_id, @now, @now);

INSERT INTO purchase_order_items (id, purchase_order_id, material_id, quantity, unit_price, total_price, received_quantity, created_at)
VALUES
('TEST-PURCH-ITEM-010-001', 'TEST-PURCH-010-001', 'MAT-021', 100, 800.00, 80000.00, 0, @now),
('TEST-PURCH-ITEM-010-002', 'TEST-PURCH-010-001', 'MAT-022', 70, 1000.00, 70000.00, 0, @now);

-- =====================================================
-- 第6部分：创建物料批次
-- =====================================================

INSERT INTO goods_batches (id, batch_number, material_id, project_id, quantity, unit, production_date, expiry_date, warehouse_id, location, status, created_by, created_at)
VALUES
('BATCH-001-001', 'BATCH-2024-001', 'MAT-001', 'TEST-PROJ-001', 100, 'PCS', '2024-02-01', '2025-02-01', 'WH-001', 'A-01-01', 'available', @admin_user_id, @now),
('BATCH-001-002', 'BATCH-2024-002', 'MAT-002', 'TEST-PROJ-001', 200, 'PCS', '2024-02-01', '2025-02-01', 'WH-001', 'A-01-02', 'available', @admin_user_id, @now),
('BATCH-002-001', 'BATCH-2024-003', 'MAT-004', 'TEST-PROJ-002', 500, 'PCS', '2024-03-01', '2025-03-01', 'WH-001', 'A-02-01', 'available', @admin_user_id, @now),
('BATCH-003-001', 'BATCH-2024-004', 'MAT-007', 'TEST-PROJ-003', 1000, 'PCS', '2024-01-20', '2025-01-20', 'WH-001', 'B-01-01', 'available', @admin_user_id, @now),
('BATCH-006-001', 'BATCH-2024-005', 'MAT-001', 'TEST-PROJ-006', 300, 'PCS', '2024-03-15', '2025-03-15', 'WH-001', 'A-03-01', 'available', @admin_user_id, @now),
('BATCH-008-001', 'BATCH-2024-006', 'MAT-016', 'TEST-PROJ-008', 50, 'PCS', '2024-02-15', '2025-02-15', 'WH-001', 'C-01-01', 'available', @admin_user_id, @now),
('BATCH-009-001', 'BATCH-2024-007', 'MAT-019', 'TEST-PROJ-009', 2000, 'PCS', '2024-01-25', '2025-01-25', 'WH-001', 'D-01-01', 'available', @admin_user_id, @now);

-- =====================================================
-- 第7部分：创建质检记录和报告
-- =====================================================

-- 项目1 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-001-001', 'QI-2024-001', 'TEST-PROJ-001', 'TEST-PO-001-001', 'ipqc', 'completed', '质检员A', '2024-04-15', 50, 48, 2, 'qualified', '/reports/qi-001.pdf', '/reports/qi-001-pdf.pdf', '第二批生产抽检', @admin_user_id, @now, @now);

INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-001-002', 'QI-2024-002', 'TEST-PROJ-001', 'TEST-PO-001-001', 'final', 'pending', '质检员B', @now, 100, 0, 0, 'pending', NULL, NULL, '待最终检验', @admin_user_id, @now, @now);

-- 项目2 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-002-001', 'QI-2024-003', 'TEST-PROJ-002', 'TEST-PO-002-001', 'ipqc', 'completed', '质检员A', '2024-05-10', 30, 30, 0, 'qualified', '/reports/qi-003.pdf', '/reports/qi-003-pdf.pdf', '组装工序检验', @admin_user_id, @now, @now);

-- 项目3 质检记录（已完成）
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-003-001', 'QI-2024-004', 'TEST-PROJ-003', 'TEST-PO-003-001', 'final', 'completed', '质检员C', '2024-06-20', 100, 98, 2, 'qualified', '/reports/qi-004.pdf', '/reports/qi-004-pdf.pdf', '最终产品检验-已通过', @admin_user_id, @now, @now);

-- 项目4 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-004-001', 'QI-2024-005', 'TEST-PROJ-004', 'TEST-PO-004-001', 'ipqc', 'completed', '质检员A', '2024-05-20', 40, 39, 1, 'qualified', '/reports/qi-005.pdf', '/reports/qi-005-pdf.pdf', '钣金折弯工序检验', @admin_user_id, @now, @now);

-- 项目5 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-005-001', 'QI-2024-006', 'TEST-PROJ-005', 'TEST-PO-005-001', 'material', 'pending', '质检员B', @now, 10, 0, 0, 'pending', NULL, NULL, '原材料检验', @admin_user_id, @now, @now);

-- 项目6 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-006-001', 'QI-2024-007', 'TEST-PROJ-006', 'TEST-PO-006-001', 'ipqc', 'completed', '质检员A', '2024-05-25', 60, 59, 1, 'qualified', '/reports/qi-007.pdf', '/reports/qi-007-pdf.pdf', '汽车零部件工序检验', @admin_user_id, @now, @now);

-- 项目7 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-007-001', 'QI-2024-008', 'TEST-PROJ-007', 'TEST-PO-007-001', 'final', 'completed', '质检员C', '2024-05-30', 50, 50, 0, 'qualified', '/reports/qi-008.pdf', '/reports/qi-008-pdf.pdf', '医疗器械部件检验', @admin_user_id, @now, @now);

-- 项目8 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-008-001', 'QI-2024-009', 'TEST-PROJ-008', 'TEST-PO-008-001', 'ipqc', 'completed', '质检员A', '2024-04-20', 25, 25, 0, 'qualified', '/reports/qi-009.pdf', '/reports/qi-009-pdf.pdf', '航空航天配件工序检验', @admin_user_id, @now, @now);

-- 项目9 质检记录（已完成）
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-009-001', 'QI-2024-010', 'TEST-PROJ-009', 'TEST-PO-009-001', 'final', 'completed', '质检员C', '2024-05-25', 100, 99, 1, 'qualified', '/reports/qi-010.pdf', '/reports/qi-010-pdf.pdf', 'LED产品最终检验-已通过', @admin_user_id, @now, @now);

-- 项目10 质检记录
INSERT INTO quality_inspections (id, inspection_number, project_id, production_order_id, inspection_type, status, inspector, inspection_date, sample_size, accepted_quantity, rejected_quantity, result, report_url, pdf_report_url, notes, created_by, created_at, updated_at)
VALUES
('TEST-QI-010-001', 'QI-2024-011', 'TEST-PROJ-010', 'TEST-PO-010-001', 'material', 'pending', '质检员B', @now, 5, 0, 0, 'pending', NULL, NULL, '传感器原材料检验', @admin_user_id, @now, @now);

-- =====================================================
-- 第8部分：创建出库记录
-- =====================================================

-- 项目1 出库记录
INSERT INTO outbound_orders (id, order_number, project_id, production_order_id, outbound_type, status, outbound_date, recipient, recipient_contact, total_quantity, notes, created_by, created_at, updated_at)
VALUES
('TEST-OB-001-001', 'OB-2024-001', 'TEST-PROJ-001', 'TEST-PO-001-001', 'production', 'shipped', '2024-05-15', '客户A', '13800138001', 650, '第一批出货', @admin_user_id, @now, @now);

-- 项目2 出库记录
INSERT INTO outbound_orders (id, order_number, project_id, production_order_id, outbound_type, status, outbound_date, recipient, recipient_contact, total_quantity, notes, created_by, created_at, updated_at)
VALUES
('TEST-OB-002-001', 'OB-2024-002', 'TEST-PROJ-002', 'TEST-PO-002-001', 'production', 'draft', NULL, '', '', 450, '待确认出库', @admin_user_id, @now, @now);

-- 项目3 出库记录（已完成）
INSERT INTO outbound_orders (id, order_number, project_id, production_order_id, outbound_type, status, outbound_date, recipient, recipient_contact, total_quantity, notes, created_by, created_at, updated_at)
VALUES
('TEST-OB-003-001', 'OB-2024-003', 'TEST-PROJ-003', 'TEST-PO-003-001', 'production', 'shipped', '2024-06-25', '客户C', '13800338003', 985, '项目3完成出货', @admin_user_id, @now, @now);

-- 项目6 出库记录
INSERT INTO outbound_orders (id, order_number, project_id, production_order_id, outbound_type, status, outbound_date, recipient, recipient_contact, total_quantity, notes, created_by, created_at, updated_at)
VALUES
('TEST-OB-006-001', 'OB-2024-004', 'TEST-PROJ-006', 'TEST-PO-006-001', 'production', 'confirmed', NULL, '客户A', '13800138001', 700, '待出库', @admin_user_id, @now, @now);

-- 项目9 出库记录（已完成）
INSERT INTO outbound_orders (id, order_number, project_id, production_order_id, outbound_type, status, outbound_date, recipient, recipient_contact, total_quantity, notes, created_by, created_at, updated_at)
VALUES
('TEST-OB-009-001', 'OB-2024-005', 'TEST-PROJ-009', 'TEST-PO-009-001', 'production', 'shipped', '2024-05-28', '客户H', '13800838008', 1485, 'LED产品完成出货', @admin_user_id, @now, @now);

-- =====================================================
-- 第9部分：创建发货记录
-- =====================================================

-- 项目1 发货记录
INSERT INTO shipments (id, tracking_number, project_id, sales_order_id, outbound_order_id, status, shipped_at, carrier, recipient, recipient_contact, recipient_address, items_json, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-001-001', 'SF-2024-001', 'TEST-PROJ-001', 'TEST-SO-001-001', 'TEST-OB-001-001', 'in_transit', '2024-05-16', '顺丰速运', '客户A', '13800138001', '深圳市南山区科技园', '{"items": [{"name": "精密机械零件", "quantity": 650}]}', @admin_user_id, @now, @now);

-- 项目3 发货记录（已完成）
INSERT INTO shipments (id, tracking_number, project_id, sales_order_id, outbound_order_id, status, shipped_at, carrier, recipient, recipient_contact, recipient_address, items_json, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-003-001', 'SF-2024-002', 'TEST-PROJ-003', 'TEST-SO-003-001', 'TEST-OB-003-001', 'delivered', '2024-06-26', '德邦物流', '客户C', '13800338003', '广州市天河区天河城', '{"items": [{"name": "塑料制品", "quantity": 985}]}', @admin_user_id, @now, @now);

-- 项目9 发货记录（已完成）
INSERT INTO shipments (id, tracking_number, project_id, sales_order_id, outbound_order_id, status, shipped_at, carrier, recipient, recipient_contact, recipient_address, items_json, created_by, created_at, updated_at)
VALUES
('TEST-SHIP-009-001', 'SF-2024-003', 'TEST-PROJ-009', 'TEST-SO-009-001', 'TEST-OB-009-001', 'delivered', '2024-05-29', '中通快递', '客户H', '13800838008', '上海市浦东新区张江高科', '{"items": [{"name": "LED照明产品", "quantity": 1485}]}', @admin_user_id, @now, @now);

-- =====================================================
-- 第10部分：创建发票
-- =====================================================

-- 项目1 发票
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-001-001', 'INV-2024-001', 'TEST-PROJ-001', 'TEST-SO-001-001', 'CUST-001', 'vat_special', 176991.15, 23004.85, 200000.00, 'paid', '2024-02-20', '2024-03-20', '2024-03-15', 'bank_transfer', '第一笔预付款发票', @admin_user_id, @now, @now);

INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-001-002', 'INV-2024-002', 'TEST-PROJ-001', 'TEST-SO-001-001', 'CUST-001', 'vat_special', 265000.00, 34450.00, 299450.00, 'issued', '2024-05-15', '2024-06-15', NULL, NULL, '第二批出货发票', @admin_user_id, @now, @now);

-- 项目3 发票（已完成）
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-003-001', 'INV-2024-003', 'TEST-PROJ-003', 'TEST-SO-003-001', 'CUST-003', 'vat_special', 176991.15, 23004.85, 200000.00, 'paid', '2024-06-30', '2024-07-30', '2024-07-25', 'bank_transfer', '项目3完成发票-已结清', @admin_user_id, @now, @now);

-- 项目4 发票
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-004-001', 'INV-2024-004', 'TEST-PROJ-004', 'TEST-SO-004-001', 'CUST-004', 'vat_special', 88495.58, 11504.42, 100000.00, 'paid', '2024-04-15', '2024-05-15', '2024-05-10', 'bank_transfer', '预付款发票', @admin_user_id, @now, @now);

-- 项目6 发票
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-006-001', 'INV-2024-005', 'TEST-PROJ-006', 'TEST-SO-006-001', 'CUST-001', 'vat_special', 353982.30, 46017.70, 400000.00, 'paid', '2024-03-20', '2024-04-20', '2024-04-15', 'bank_transfer', '第一笔预付款发票', @admin_user_id, @now, @now);

-- 项目8 发票
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-008-001', 'INV-2024-006', 'TEST-PROJ-008', 'TEST-SO-008-001', 'CUST-007', 'vat_special', 442477.88, 57522.12, 500000.00, 'paid', '2024-02-15', '2024-03-15', '2024-03-10', 'bank_transfer', '预付款发票', @admin_user_id, @now, @now);

-- 项目9 发票（已完成）
INSERT INTO invoices (id, invoice_number, project_id, sales_order_id, customer_id, invoice_type, amount, tax_amount, total_amount, status, issue_date, due_date, paid_date, payment_method, notes, created_by, created_at, updated_at)
VALUES
('TEST-INV-009-001', 'INV-2024-007', 'TEST-PROJ-009', 'TEST-SO-009-001', 'CUST-008', 'vat_special', 132743.36, 17256.64, 150000.00, 'paid', '2024-05-31', '2024-06-30', '2024-06-28', 'bank_transfer', 'LED项目完成发票-已结清', @admin_user_id, @now, @now);

-- =====================================================
-- 第11部分：创建付款记录
-- =====================================================

-- 项目1 付款
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-001-001', 'PAY-2024-001', 'TEST-PROJ-001', 'TEST-PURCH-001-001', 'SUP-001', 150000.00, 'material', 'bank_transfer', 'paid', '2024-03-10', '2024-03-10', 'TXN-2024-001', '原材料付款', @admin_user_id, @now, @now);

-- 项目2 付款
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-002-001', 'PAY-2024-002', 'TEST-PROJ-002', 'TEST-PURCH-002-001', 'SUP-002', 80000.00, 'material', 'bank_transfer', 'paid', '2024-04-25', '2024-04-25', 'TXN-2024-002', '部分原材料付款', @admin_user_id, @now, @now);

-- 项目3 付款（已完成）
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-003-001', 'PAY-2024-003', 'TEST-PROJ-003', 'TEST-PURCH-003-001', 'SUP-003', 80000.00, 'material', 'bank_transfer', 'paid', '2024-03-05', '2024-03-05', 'TXN-2024-003', '塑料原材料付款-已结清', @admin_user_id, @now, @now);

-- 项目6 付款
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-006-001', 'PAY-2024-004', 'TEST-PROJ-006', 'TEST-PURCH-006-001', 'SUP-002', 200000.00, 'material', 'bank_transfer', 'paid', '2024-05-30', '2024-05-30', 'TXN-2024-004', '部分汽车零部件材料付款', @admin_user_id, @now, @now);

-- 项目8 付款
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-008-001', 'PAY-2024-005', 'TEST-PROJ-008', 'TEST-PURCH-008-001', 'SUP-004', 250000.00, 'material', 'bank_transfer', 'paid', '2024-04-28', '2024-04-28', 'TXN-2024-005', '部分航空航天材料付款', @admin_user_id, @now, @now);

-- 项目9 付款（已完成）
INSERT INTO payments (id, payment_number, project_id, purchase_order_id, supplier_id, amount, payment_type, payment_method, status, payment_date, paid_date, transaction_id, notes, created_by, created_at, updated_at)
VALUES
('TEST-PAY-009-001', 'PAY-2024-006', 'TEST-PROJ-009', 'TEST-PURCH-009-001', 'SUP-003', 60000.00, 'material', 'bank_transfer', 'paid', '2024-03-10', '2024-03-10', 'TXN-2024-006', 'LED原材料付款-已结清', @admin_user_id, @now, @now);

-- =====================================================
-- 第12部分：创建审批记录
-- =====================================================

-- 项目1 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-001-001', 'TEST-PROJ-001', 'purchase', 'purchase_order', 'TEST-PURCH-001-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-24', '2024-01-24', 'approved', '原材料采购审批通过', @now),
('TEST-AR-001-002', 'TEST-PROJ-001', 'production', 'production_order', 'TEST-PO-001-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-28', '2024-01-28', 'approved', '生产订单审批通过', @now);

-- 项目2 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-002-001', 'TEST-PROJ-002', 'purchase', 'purchase_order', 'TEST-PURCH-002-001', 'approved', @admin_user_id, @admin_user_id, '2024-02-12', '2024-02-12', 'approved', '电子元器件采购审批通过', @now);

-- 项目3 审批记录（已完成）
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-003-001', 'TEST-PROJ-003', 'purchase', 'purchase_order', 'TEST-PURCH-003-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-08', '2024-01-08', 'approved', '塑料原材料采购审批通过', @now),
('TEST-AR-003-002', 'TEST-PROJ-003', 'production', 'production_order', 'TEST-PO-003-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-12', '2024-01-12', 'approved', '生产订单审批通过', @now),
('TEST-AR-003-003', 'TEST-PROJ-003', 'shipment', 'sales_order', 'TEST-SO-003-001', 'approved', @admin_user_id, @admin_user_id, '2024-06-28', '2024-06-28', 'approved', '发货审批通过', @now);

-- 项目4 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-004-001', 'TEST-PROJ-004', 'purchase', 'purchase_order', 'TEST-PURCH-004-001', 'approved', @admin_user_id, @admin_user_id, '2024-03-18', '2024-03-18', 'approved', '钣金材料采购审批通过', @now);

-- 项目5 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-005-001', 'TEST-PROJ-005', 'purchase', 'purchase_order', 'TEST-PURCH-005-001', 'pending', @admin_user_id, NULL, @now, NULL, 'pending', '复合材料研发采购待审批', @now);

-- 项目6 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-006-001', 'TEST-PROJ-006', 'purchase', 'purchase_order', 'TEST-PURCH-006-001', 'approved', @admin_user_id, @admin_user_id, '2024-02-26', '2024-02-26', 'approved', '汽车零部件材料采购审批通过', @now);

-- 项目7 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-007-001', 'TEST-PROJ-007', 'purchase', 'purchase_order', 'TEST-PURCH-007-001', 'approved', @admin_user_id, @admin_user_id, '2024-03-28', '2024-03-28', 'approved', '医疗器械材料采购审批通过', @now);

-- 项目8 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-008-001', 'TEST-PROJ-008', 'purchase', 'purchase_order', 'TEST-PURCH-008-001', 'approved', @admin_user_id, @admin_user_id, '2024-02-08', '2024-02-08', 'approved', '航空航天材料采购审批通过', @now);

-- 项目9 审批记录（已完成）
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-009-001', 'TEST-PROJ-009', 'purchase', 'purchase_order', 'TEST-PURCH-009-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-12', '2024-01-12', 'approved', 'LED原材料采购审批通过', @now),
('TEST-AR-009-002', 'TEST-PROJ-009', 'production', 'production_order', 'TEST-PO-009-001', 'approved', @admin_user_id, @admin_user_id, '2024-01-18', '2024-01-18', 'approved', 'LED生产订单审批通过', @now),
('TEST-AR-009-003', 'TEST-PROJ-009', 'shipment', 'sales_order', 'TEST-SO-009-001', 'approved', @admin_user_id, @admin_user_id, '2024-05-30', '2024-05-30', 'approved', 'LED发货审批通过', @now);

-- 项目10 审批记录
INSERT INTO approval_records (id, project_id, approval_type, entity_type, entity_id, status, applicant, approver, submitted_at, decided_at, decision, comments, created_at)
VALUES
('TEST-AR-010-001', 'TEST-PROJ-010', 'purchase', 'purchase_order', 'TEST-PURCH-010-001', 'pending', @admin_user_id, NULL, @now, NULL, 'pending', '传感器材料采购待审批', @now);

-- =====================================================
-- 第13部分：创建合同
-- =====================================================

INSERT INTO contracts (id, contract_number, project_id, customer_id, title, contract_type, status, total_amount, signed_date, start_date, end_date, created_by, created_at, updated_at)
VALUES
('TEST-CON-001', 'CON-2024-001', 'TEST-PROJ-001', 'CUST-001', '精密机械零件制造合同', 'sales', 'active', 5000000.00, '2024-01-18', '2024-01-20', '2024-12-31', @admin_user_id, @now, @now),
('TEST-CON-002', 'CON-2024-002', 'TEST-PROJ-002', 'CUST-002', '电子元器件组装合同', 'sales', 'active', 3500000.00, '2024-02-08', '2024-02-10', '2024-11-30', @admin_user_id, @now, @now),
('TEST-CON-003', 'CON-2024-003', 'TEST-PROJ-003', 'CUST-003', '塑料制品生产合同', 'sales', 'completed', 2000000.00, '2024-01-03', '2024-01-05', '2024-06-30', @admin_user_id, @now, @now),
('TEST-CON-004', 'CON-2024-004', 'TEST-PROJ-004', 'CUST-004', '钣金件加工合同', 'sales', 'active', 2800000.00, '2024-03-10', '2024-03-15', '2024-09-30', @admin_user_id, @now, @now),
('TEST-CON-005', 'CON-2024-005', 'TEST-PROJ-005', 'CUST-005', '复合材料研发合同', 'sales', 'active', 8000000.00, '2024-01-22', '2024-01-25', '2024-12-31', @admin_user_id, @now, @now),
('TEST-CON-006', 'CON-2024-006', 'TEST-PROJ-006', 'CUST-001', '汽车零部件制造合同', 'sales', 'active', 12000000.00, '2024-02-18', '2024-02-20', '2024-10-31', @admin_user_id, @now, @now),
('TEST-CON-007', 'CON-2024-007', 'TEST-PROJ-007', 'CUST-006', '医疗器械部件合同', 'sales', 'active', 6000000.00, '2024-03-18', '2024-03-20', '2024-08-31', @admin_user_id, @now, @now),
('TEST-CON-008', 'CON-2024-008', 'TEST-PROJ-008', 'CUST-007', '航空航天配件合同', 'sales', 'active', 15000000.00, '2024-01-12', '2024-01-15', '2024-12-31', @admin_user_id, @now, @now),
('TEST-CON-009', 'CON-2024-009', 'TEST-PROJ-009', 'CUST-008', 'LED照明产品合同', 'sales', 'completed', 1500000.00, '2024-01-05', '2024-01-08', '2024-05-31', @admin_user_id, @now, @now),
('TEST-CON-010', 'CON-2024-010', 'TEST-PROJ-010', 'CUST-009', '智能传感器研发合同', 'sales', 'active', 4500000.00, '2024-04-08', '2024-04-10', '2024-12-31', @admin_user_id, @now, @now);

-- =====================================================
-- 第14部分：创建文档文件记录
-- =====================================================

INSERT INTO document_files (id, document_number, project_id, document_type, title, file_path, file_size, status, version, created_by, created_at, updated_at)
VALUES
('DOC-001-001', 'DOC-2024-001', 'TEST-PROJ-001', 'design', '精密机械零件设计图纸', '/docs/prj001/design.pdf', 2048576, 'active', 'V1.0', @admin_user_id, @now, @now),
('DOC-001-002', 'DOC-2024-002', 'TEST-PROJ-001', 'process', '精密机械零件工艺规程', '/docs/prj001/process.pdf', 1048576, 'active', 'V1.0', @admin_user_id, @now, @now),
('DOC-002-001', 'DOC-2024-003', 'TEST-PROJ-002', 'design', '电子元器件组装图纸', '/docs/prj002/design.pdf', 1536000, 'active', 'V1.0', @admin_user_id, @now, @now),
('DOC-003-001', 'DOC-2024-004', 'TEST-PROJ-003', 'design', '塑料制品设计图纸', '/docs/prj003/design.pdf', 1024000, 'active', 'V1.2', @admin_user_id, @now, @now),
('DOC-006-001', 'DOC-2024-005', 'TEST-PROJ-006', 'design', '汽车零部件设计图纸', '/docs/prj006/design.pdf', 3072000, 'active', 'V1.1', @admin_user_id, @now, @now),
('DOC-008-001', 'DOC-2024-006', 'TEST-PROJ-008', 'design', '航空航天配件设计图纸', '/docs/prj008/design.pdf', 4096000, 'active', 'V1.0', @admin_user_id, @now, @now),
('DOC-009-001', 'DOC-2024-007', 'TEST-PROJ-009', 'design', 'LED产品设计图纸', '/docs/prj009/design.pdf', 819200, 'active', 'V2.0', @admin_user_id, @now, @now);

-- =====================================================
-- 完成提示
-- =====================================================
SELECT '测试数据创建完成！共创建：' AS message;
SELECT CONCAT('10个项目 (TEST-PROJ-001 到 TEST-PROJ-010)') AS projects;
SELECT CONCAT('10个销售订单') AS sales_orders;
SELECT CONCAT('10个生产订单') AS production_orders;
SELECT CONCAT('10个采购订单及相关明细') AS purchase_orders;
SELECT CONCAT('10个质检记录') AS quality_inspections;
SELECT CONCAT('5个出库记录') AS outbound_orders;
SELECT CONCAT('3个发货记录') AS shipments;
SELECT CONCAT('7个发票') AS invoices;
SELECT CONCAT('6个付款记录') AS payments;
SELECT CONCAT('18个审批记录') AS approval_records;
SELECT CONCAT('10个合同') AS contracts;
SELECT CONCAT('7个文档记录') AS documents;
