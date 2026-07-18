-- ============================================================
-- 电力电网智能化项目 PWR 业务数据完整重载脚本
-- 功能：先清理再插入完整的PWR业务链测试数据
-- 前置：先执行 power-grid-projects.sql 加载项目/批次骨架
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-reload.sql
-- ============================================================

SET FOREIGN_KEY_CHECKS = 0;

SET @admin = '00000000-0000-0000-0000-000000000001';
SET @product = '20000000-0000-0000-0000-000000000001';
SET @mat_shell = '10000000-0000-0000-0000-000000000001';
SET @mat_pcb = '10000000-0000-0000-0000-000000000002';
SET @wh_raw = (SELECT id FROM warehouses WHERE code = 'RAW' LIMIT 1);
SET @wh_fg = (SELECT id FROM warehouses WHERE code = 'FG' LIMIT 1);
SET @sup1 = (SELECT id FROM suppliers WHERE code IN ('SUP-001','SUP001','SUP-DEMO-001') LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code IN ('SUP-002','SUP002') LIMIT 1);

-- ============================================================
-- 第一部分：清理旧 PWR 全链路业务数据（保留项目/批次骨架）
-- 按正确顺序删除业务数据（从子表到父表，避免外键约束冲突）
-- ============================================================

-- 1. 删除付款记录（引用发票）
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-PWR-%');

-- 2. 删除货运追踪（引用货运单）
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');

-- 3. 删除交付确认（引用货运单）
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');

-- 4. 删除工作汇报（引用生产工单）
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%');

-- 5. 删除库存事务（引用采购/销售订单等）
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-PWR-%' OR id LIKE 'b2%';

-- 6. 删除质量检验记录
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-%';

-- 7. 删除出库单
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-%';

-- 8. 删除现场文档（送货单、安装记录、验收报告、资产登记）
DELETE FROM field_documents WHERE field_doc_no LIKE 'DR-PWR-%' OR field_doc_no LIKE 'INS-PWR-%' OR field_doc_no LIKE 'ACC-PWR-%' OR field_doc_no LIKE 'AST-PWR-%';

-- 9. 删除销售订单明细（引用销售订单）- 需要在删除销售订单前清理
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%');

-- 10. 删除货运单（引用销售订单）- 需要在删除销售订单前清理
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%';

-- 11. 删除生产工单
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%';

-- 12. 删除采购订单明细（引用采购订单）
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%');

-- 13. 删除采购订单（引用项目）
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%';

-- 14. 删除销售订单（引用项目）
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%';

-- 15. 删除合同（引用项目）
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-%';

-- 16. 删除发票（引用项目）
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-%';

-- 17. 删除审批记录（引用销售订单和采购订单）
DELETE FROM approval_records WHERE entity_id IN (
  SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%'
  UNION SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%'
);

-- 18. 删除追溯事件（引用项目）
DELETE FROM traceability_events WHERE correlation_id IN (
  SELECT root_correlation_id FROM projects WHERE code LIKE 'PWR-2026-%'
) AND event_type IN ('project_created','stage_advanced','contract_signed');

-- ============================================================
-- 第二部分：插入 PWR 业务链测试数据
-- ============================================================

-- 电力行业客户主数据
INSERT IGNORE INTO customers (id, code, name, contact_name, contact_phone, address) VALUES
('d1000001-0000-0000-0000-000000000001', 'CUST-HD', '华东电网有限公司', '陈主任', '021-58000001', '上海市浦东新区'),
('d1000001-0000-0000-0000-000000000002', 'CUST-HB', '华北电力集团', '刘经理', '010-68000002', '北京市西城区'),
('d1000001-0000-0000-0000-000000000003', 'CUST-NF', '南方电网股份有限公司', '黄工', '020-38000003', '广州市天河区'),
('d1000001-0000-0000-0000-000000000004', 'CUST-XB', '西北电网公司', '马主管', '029-88000004', '西安市高新区'),
('d1000001-0000-0000-0000-000000000005', 'CUST-HZ', '华中电网有限公司', '周总', '027-66000005', '武汉市武昌区'),
('d1000001-0000-0000-0000-000000000006', 'CUST-DB', '东北电力股份有限公司', '孙经理', '024-22800006', '沈阳市和平区'),
('d1000001-0000-0000-0000-000000000007', 'CUST-XN', '西南电网集团', '何工', '028-85000007', '成都市武侯区');

-- ========== PWR-2026-101 华东电网500kV变电站智能化改造一期 [standard / procurement] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010101-0000-4000-8000-000000000101', 'CON-PWR-101', '华东电网500kV变电站智能化改造一期供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', 'customer', 'd1000001-0000-0000-0000-000000000001', '华东电网有限公司', 'a1000001-0000-0000-0000-000000000101', 1400000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020101-0000-4000-8000-000000000101', 'SO-PWR-101', 'd1000001-0000-0000-0000-000000000001', 'a1000001-0000-0000-0000-000000000101', 'b1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', 'confirmed', 1400000.00, 'CNY', 'PWR-2026-101销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030101-0000-4000-8000-000000000101', 'b2020101-0000-4000-8000-000000000101', @product, 50, 28000.00, 1400000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040101-0000-4000-8000-000000000101', 'PO-PWR-101', @sup1, 'a1000001-0000-0000-0000-000000000101', 'b1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', 'approved', '2026-02-01', '2026-02-28', 490000.00, 'CNY', '500kV变电站智能监控终端元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050101-0000-4000-8000-000000000101', 'b2040101-0000-4000-8000-000000000101', @mat_pcb, 50, 9800.00, 490000.00, 'LOT-PWR-2026-101-001');
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130101-0000-4000-8000-000000000101', 'INV-PWR-101', 'sales', 'sales_order', 'b2020101-0000-4000-8000-000000000101', 'a1000001-0000-0000-0000-000000000101', 'b1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', 'd1000001-0000-0000-0000-000000000001', 1400000.00, 182000.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150101-0000-4000-8000-000000000101', 'sales_order', 'b2020101-0000-4000-8000-000000000101', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160101-0000-4000-8000-000000000101', 'purchase_order', 'b2040101-0000-4000-8000-000000000101', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910101-0000-4000-8000-000000000101', 'b2910101-0000-4000-8000-000000000101', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', '{"code":"PWR-2026-101","flow_line":"standard","name":"华东电网500kV变电站智能化改造一期"}', @admin, '2026-01-05 09:00:00'),
('b2920101-0000-4000-8000-000000000101', 'b2920101-0000-4000-8000-000000000101', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000101', 'c1000001-0000-0000-0000-000000000101', '{"lot_no":"LOT-PWR-2026-101-001","stage":"procurement","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930101-0000-4000-8000-000000000101', 'b2930101-0000-4000-8000-000000000101', 'contract_signed', 'contract', 'b2010101-0000-4000-8000-000000000101', 'c1000001-0000-0000-0000-000000000101', '{"amount":1400000,"customer":"华东电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-102 华北电网220kV配电站数字化升级工程 [standard / production] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010102-0000-4000-8000-000000000102', 'CON-PWR-102', '华北电网220kV配电站数字化升级工程供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', 'customer', 'd1000001-0000-0000-0000-000000000002', '华北电力集团', 'a1000001-0000-0000-0000-000000000102', 900000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020102-0000-4000-8000-000000000102', 'SO-PWR-102', 'd1000001-0000-0000-0000-000000000002', 'a1000001-0000-0000-0000-000000000102', 'b1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', 'confirmed', 900000.00, 'CNY', 'PWR-2026-102销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030102-0000-4000-8000-000000000102', 'b2020102-0000-4000-8000-000000000102', @product, 20, 45000.00, 900000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040102-0000-4000-8000-000000000102', 'PO-PWR-102', @sup2, 'a1000001-0000-0000-0000-000000000102', 'b1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', 'received', '2026-02-01', '2026-02-28', 315000.00, 'CNY', '220kV配电站数字化控制柜元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050102-0000-4000-8000-000000000102', 'b2040102-0000-4000-8000-000000000102', @mat_pcb, 20, 15750.00, 315000.00, 'LOT-PWR-2026-102-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070102-0000-4000-8000-000000000102', 'QI-PWR-102-IQC', 'IQC', 'purchase_order', 'b2040102-0000-4000-8000-000000000102', 'a1000001-0000-0000-0000-000000000102', 'b1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-102-IQC.html', '/reports/QI-PWR-102-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810102-0000-4000-8000-000000000102', 'IT-PWR-102-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-102-001', 'receipt', 20, 'purchase_order', 'b2040102-0000-4000-8000-000000000102', 'PO-PWR-102', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060102-0000-4000-8000-000000000102', 'PRD-PWR-102', @product, 'c1000001-0000-0000-0000-000000000102', 'a1000001-0000-0000-0000-000000000102', 'b1000001-0000-0000-0000-000000000102', 'in_progress', 20, 14, '2026-03-01', '2026-04-15', '220kV配电站数字化控制柜生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830102-0000-4000-8000-000000000102', 'b2060102-0000-4000-8000-000000000102', 1, 8, '首道工序完成', @admin, '2026-03-10');
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130102-0000-4000-8000-000000000102', 'INV-PWR-102', 'sales', 'sales_order', 'b2020102-0000-4000-8000-000000000102', 'a1000001-0000-0000-0000-000000000102', 'b1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', 'd1000001-0000-0000-0000-000000000002', 900000.00, 117000.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150102-0000-4000-8000-000000000102', 'sales_order', 'b2020102-0000-4000-8000-000000000102', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160102-0000-4000-8000-000000000102', 'purchase_order', 'b2040102-0000-4000-8000-000000000102', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910102-0000-4000-8000-000000000102', 'b2910102-0000-4000-8000-000000000102', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', '{"code":"PWR-2026-102","flow_line":"standard","name":"华北电网220kV配电站数字化升级工程"}', @admin, '2026-01-05 09:00:00'),
('b2920102-0000-4000-8000-000000000102', 'b2920102-0000-4000-8000-000000000102', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000102', 'c1000001-0000-0000-0000-000000000102', '{"lot_no":"LOT-PWR-2026-102-001","stage":"production","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930102-0000-4000-8000-000000000102', 'b2930102-0000-4000-8000-000000000102', 'contract_signed', 'contract', 'b2010102-0000-4000-8000-000000000102', 'c1000001-0000-0000-0000-000000000102', '{"amount":900000,"customer":"华北电力集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-103 南方电网110kV智能调度系统建设项目 [standard / quality] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010103-0000-4000-8000-000000000103', 'CON-PWR-103', '南方电网110kV智能调度系统建设项目供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000103', 'c1000001-0000-0000-0000-000000000e01', 'customer', 'd1000001-0000-0000-0000-000000000003', '南方电网股份有限公司', 'a1000001-0000-0000-0000-000000000103', 1440000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020103-0000-4000-8000-000000000103', 'SO-PWR-103', 'd1000001-0000-0000-0000-000000000003', 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', 'confirmed', 1440000.00, 'CNY', 'PWR-2026-103销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030103-0000-4000-8000-000000000103', 'b2020103-0000-4000-8000-000000000103', @product, 12, 120000.00, 1440000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040103-0000-4000-8000-000000000103', 'PO-PWR-103', @sup1, 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', 'received', '2026-02-01', '2026-02-28', 504000.00, 'CNY', '智能调度与数字孪生共享服务器元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050103-0000-4000-8000-000000000103', 'b2040103-0000-4000-8000-000000000103', @mat_pcb, 12, 42000.00, 504000.00, 'LOT-PWR-MERGE-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070103-0000-4000-8000-000000000103', 'QI-PWR-103-IQC', 'IQC', 'purchase_order', 'b2040103-0000-4000-8000-000000000103', 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-103-IQC.html', '/reports/QI-PWR-103-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810103-0000-4000-8000-000000000103', 'IT-PWR-103-IN', @mat_pcb, @wh_raw, 'LOT-PWR-MERGE-001', 'receipt', 12, 'purchase_order', 'b2040103-0000-4000-8000-000000000103', 'PO-PWR-103', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060103-0000-4000-8000-000000000103', 'PRD-PWR-103', @product, 'c1000001-0000-0000-0000-000000000e01', 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'completed', 12, 12, '2026-03-01', '2026-04-15', '智能调度与数字孪生共享服务器生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830103-0000-4000-8000-000000000103', 'b2060103-0000-4000-8000-000000000103', 1, 7, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080103-0000-4000-8000-000000000103', 'QI-PWR-103-FQC', 'FQC', 'production_order', 'b2060103-0000-4000-8000-000000000103', 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-103-FQC.html', '/reports/QI-PWR-103-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130103-0000-4000-8000-000000000103', 'INV-PWR-103', 'sales', 'sales_order', 'b2020103-0000-4000-8000-000000000103', 'a1000001-0000-0000-0000-000000000103', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', 'd1000001-0000-0000-0000-000000000003', 1440000.00, 187200.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150103-0000-4000-8000-000000000103', 'sales_order', 'b2020103-0000-4000-8000-000000000103', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160103-0000-4000-8000-000000000103', 'purchase_order', 'b2040103-0000-4000-8000-000000000103', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910103-0000-4000-8000-000000000103', 'b2910103-0000-4000-8000-000000000103', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000103', 'c1000001-0000-0000-0000-000000000e01', '{"code":"PWR-2026-103","flow_line":"standard","name":"南方电网110kV智能调度系统建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920103-0000-4000-8000-000000000103', 'b2920103-0000-4000-8000-000000000103', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000e01', 'c1000001-0000-0000-0000-000000000e01', '{"lot_no":"LOT-PWR-MERGE-001","stage":"quality","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930103-0000-4000-8000-000000000103', 'b2930103-0000-4000-8000-000000000103', 'contract_signed', 'contract', 'b2010103-0000-4000-8000-000000000103', 'c1000001-0000-0000-0000-000000000e01', '{"amount":1440000,"customer":"南方电网股份有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-104 西北电网330kV输电线路在线监测改造 [direct-ship / outbound] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010104-0000-4000-8000-000000000104', 'CON-PWR-104', '西北电网330kV输电线路在线监测改造供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'customer', 'd1000001-0000-0000-0000-000000000004', '西北电网公司', 'a1000001-0000-0000-0000-000000000104', 350000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020104-0000-4000-8000-000000000104', 'SO-PWR-104', 'd1000001-0000-0000-0000-000000000004', 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'confirmed', 350000.00, 'CNY', 'PWR-2026-104销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030104-0000-4000-8000-000000000104', 'b2020104-0000-4000-8000-000000000104', @product, 100, 3500.00, 350000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040104-0000-4000-8000-000000000104', 'PO-PWR-104', @sup2, 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'received', '2026-02-01', '2026-02-28', 122500.00, 'CNY', '330kV输电线路在线监测装置元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050104-0000-4000-8000-000000000104', 'b2040104-0000-4000-8000-000000000104', @mat_pcb, 100, 1225.00, 122500.00, 'LOT-PWR-2026-104-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070104-0000-4000-8000-000000000104', 'QI-PWR-104-IQC', 'IQC', 'purchase_order', 'b2040104-0000-4000-8000-000000000104', 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-104-IQC.html', '/reports/QI-PWR-104-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810104-0000-4000-8000-000000000104', 'IT-PWR-104-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-104-001', 'receipt', 100, 'purchase_order', 'b2040104-0000-4000-8000-000000000104', 'PO-PWR-104', @admin, '2026-02-15 14:00:00');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080104-0000-4000-8000-000000000104', 'QI-PWR-104-FQC', 'FQC', 'purchase_order', 'b2040104-0000-4000-8000-000000000104', 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-104-FQC.html', '/reports/QI-PWR-104-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090104-0000-4000-8000-000000000104', 'OUT-PWR-104', 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', @mat_pcb, @wh_fg, 100, 'LOT-PWR-2026-104-001', 'draft', '330kV输电线路在线监测装置成品出库', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130104-0000-4000-8000-000000000104', 'INV-PWR-104', 'sales', 'sales_order', 'b2020104-0000-4000-8000-000000000104', 'a1000001-0000-0000-0000-000000000104', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', 'd1000001-0000-0000-0000-000000000004', 350000.00, 45500.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150104-0000-4000-8000-000000000104', 'sales_order', 'b2020104-0000-4000-8000-000000000104', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160104-0000-4000-8000-000000000104', 'purchase_order', 'b2040104-0000-4000-8000-000000000104', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910104-0000-4000-8000-000000000104', 'b2910104-0000-4000-8000-000000000104', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', '{"code":"PWR-2026-104","flow_line":"direct-ship","name":"西北电网330kV输电线路在线监测改造"}', @admin, '2026-01-05 09:00:00'),
('b2920104-0000-4000-8000-000000000104', 'b2920104-0000-4000-8000-000000000104', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000104', 'c1000001-0000-0000-0000-000000000104', '{"lot_no":"LOT-PWR-2026-104-001","stage":"outbound","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930104-0000-4000-8000-000000000104', 'b2930104-0000-4000-8000-000000000104', 'contract_signed', 'contract', 'b2010104-0000-4000-8000-000000000104', 'c1000001-0000-0000-0000-000000000104', '{"amount":350000,"customer":"西北电网公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-105 华中电网特高压直流控制保护系统升级 [standard / shipping] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010105-0000-4000-8000-000000000105', 'CON-PWR-105', '华中电网特高压直流控制保护系统升级供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'customer', 'd1000001-0000-0000-0000-000000000005', '华中电网有限公司', 'a1000001-0000-0000-0000-000000000105', 1900000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020105-0000-4000-8000-000000000105', 'SO-PWR-105', 'd1000001-0000-0000-0000-000000000005', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'shipped', 1900000.00, 'CNY', 'PWR-2026-105销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030105-0000-4000-8000-000000000105', 'b2020105-0000-4000-8000-000000000105', @product, 5, 380000.00, 1900000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040105-0000-4000-8000-000000000105', 'PO-PWR-105', @sup1, 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'received', '2026-02-01', '2026-02-28', 665000.00, 'CNY', '特高压直流控制保护装置元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050105-0000-4000-8000-000000000105', 'b2040105-0000-4000-8000-000000000105', @mat_pcb, 5, 133000.00, 665000.00, 'LOT-PWR-2026-105-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070105-0000-4000-8000-000000000105', 'QI-PWR-105-IQC', 'IQC', 'purchase_order', 'b2040105-0000-4000-8000-000000000105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-105-IQC.html', '/reports/QI-PWR-105-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810105-0000-4000-8000-000000000105', 'IT-PWR-105-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-105-001', 'receipt', 5, 'purchase_order', 'b2040105-0000-4000-8000-000000000105', 'PO-PWR-105', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060105-0000-4000-8000-000000000105', 'PRD-PWR-105', @product, 'c1000001-0000-0000-0000-000000000105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'completed', 5, 5, '2026-03-01', '2026-04-15', '特高压直流控制保护装置生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830105-0000-4000-8000-000000000105', 'b2060105-0000-4000-8000-000000000105', 1, 3, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080105-0000-4000-8000-000000000105', 'QI-PWR-105-FQC', 'FQC', 'production_order', 'b2060105-0000-4000-8000-000000000105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-105-FQC.html', '/reports/QI-PWR-105-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090105-0000-4000-8000-000000000105', 'OUT-PWR-105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', @mat_pcb, @wh_fg, 5, 'LOT-PWR-2026-105-001', 'confirmed', '特高压直流控制保护装置成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820105-0000-4000-8000-000000000105', 'IT-PWR-105-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-105-001', 'issue', 5, 'outbound_order', 'b2090105-0000-4000-8000-000000000105', 'OUT-PWR-105', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100105-0000-4000-8000-000000000105', 'SHIP-PWR-105', 'b2020105-0000-4000-8000-000000000105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', '国网物流', 'GWPWR-1052026', 'shipped', '2026-04-20 08:00:00', '2026-04-25', NULL, @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110105-0000-4000-8000-000000000105', 'b2100105-0000-4000-8000-000000000105', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120105-0000-4000-8000-000000000105', 'b2100105-0000-4000-8000-000000000105', 'in_transit', '客户现场', '运输途中', NULL);
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130105-0000-4000-8000-000000000105', 'INV-PWR-105', 'sales', 'sales_order', 'b2020105-0000-4000-8000-000000000105', 'a1000001-0000-0000-0000-000000000105', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', 'd1000001-0000-0000-0000-000000000005', 1900000.00, 247000.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150105-0000-4000-8000-000000000105', 'sales_order', 'b2020105-0000-4000-8000-000000000105', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160105-0000-4000-8000-000000000105', 'purchase_order', 'b2040105-0000-4000-8000-000000000105', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910105-0000-4000-8000-000000000105', 'b2910105-0000-4000-8000-000000000105', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', '{"code":"PWR-2026-105","flow_line":"standard","name":"华中电网特高压直流控制保护系统升级"}', @admin, '2026-01-05 09:00:00'),
('b2920105-0000-4000-8000-000000000105', 'b2920105-0000-4000-8000-000000000105', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000105', 'c1000001-0000-0000-0000-000000000105', '{"lot_no":"LOT-PWR-2026-105-001","stage":"shipping","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930105-0000-4000-8000-000000000105', 'b2930105-0000-4000-8000-000000000105', 'contract_signed', 'contract', 'b2010105-0000-4000-8000-000000000105', 'c1000001-0000-0000-0000-000000000105', '{"amount":1900000,"customer":"华中电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-106 东北电网66kV变电站综合自动化改造 [direct-ship / delivery-receipt] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010106-0000-4000-8000-000000000106', 'CON-PWR-106', '东北电网66kV变电站综合自动化改造供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'customer', 'd1000001-0000-0000-0000-000000000006', '东北电力股份有限公司', 'a1000001-0000-0000-0000-000000000106', 540000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020106-0000-4000-8000-000000000106', 'SO-PWR-106', 'd1000001-0000-0000-0000-000000000006', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'shipped', 540000.00, 'CNY', 'PWR-2026-106销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030106-0000-4000-8000-000000000106', 'b2020106-0000-4000-8000-000000000106', @product, 30, 18000.00, 540000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040106-0000-4000-8000-000000000106', 'PO-PWR-106', @sup2, 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'received', '2026-02-01', '2026-02-28', 189000.00, 'CNY', '66kV变电站自动化控制单元元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050106-0000-4000-8000-000000000106', 'b2040106-0000-4000-8000-000000000106', @mat_pcb, 30, 6300.00, 189000.00, 'LOT-PWR-2026-106-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070106-0000-4000-8000-000000000106', 'QI-PWR-106-IQC', 'IQC', 'purchase_order', 'b2040106-0000-4000-8000-000000000106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-106-IQC.html', '/reports/QI-PWR-106-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810106-0000-4000-8000-000000000106', 'IT-PWR-106-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-106-001', 'receipt', 30, 'purchase_order', 'b2040106-0000-4000-8000-000000000106', 'PO-PWR-106', @admin, '2026-02-15 14:00:00');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080106-0000-4000-8000-000000000106', 'QI-PWR-106-FQC', 'FQC', 'purchase_order', 'b2040106-0000-4000-8000-000000000106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-106-FQC.html', '/reports/QI-PWR-106-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090106-0000-4000-8000-000000000106', 'OUT-PWR-106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', @mat_pcb, @wh_fg, 30, 'LOT-PWR-2026-106-001', 'confirmed', '66kV变电站自动化控制单元成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820106-0000-4000-8000-000000000106', 'IT-PWR-106-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-106-001', 'issue', 30, 'outbound_order', 'b2090106-0000-4000-8000-000000000106', 'OUT-PWR-106', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100106-0000-4000-8000-000000000106', 'SHIP-PWR-106', 'b2020106-0000-4000-8000-000000000106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', '国网物流', 'GWPWR-1062026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110106-0000-4000-8000-000000000106', 'b2100106-0000-4000-8000-000000000106', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120106-0000-4000-8000-000000000106', 'b2100106-0000-4000-8000-000000000106', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170106-0000-4000-8000-000000000106', 'b2100106-0000-4000-8000-000000000106', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180106-0000-4000-8000-000000000106', 'delivery_receipt', 'DR-PWR-106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'draft', '{"carrier":"国网物流","expected_qty":30,"quality_status":"qualified","received_qty":30,"shipment_no":"SHIP-PWR-106","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130106-0000-4000-8000-000000000106', 'INV-PWR-106', 'sales', 'sales_order', 'b2020106-0000-4000-8000-000000000106', 'a1000001-0000-0000-0000-000000000106', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', 'd1000001-0000-0000-0000-000000000006', 540000.00, 70200.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150106-0000-4000-8000-000000000106', 'sales_order', 'b2020106-0000-4000-8000-000000000106', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160106-0000-4000-8000-000000000106', 'purchase_order', 'b2040106-0000-4000-8000-000000000106', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910106-0000-4000-8000-000000000106', 'b2910106-0000-4000-8000-000000000106', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', '{"code":"PWR-2026-106","flow_line":"direct-ship","name":"东北电网66kV变电站综合自动化改造"}', @admin, '2026-01-05 09:00:00'),
('b2920106-0000-4000-8000-000000000106', 'b2920106-0000-4000-8000-000000000106', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000106', 'c1000001-0000-0000-0000-000000000106', '{"lot_no":"LOT-PWR-2026-106-001","stage":"delivery-receipt","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930106-0000-4000-8000-000000000106', 'b2930106-0000-4000-8000-000000000106', 'contract_signed', 'contract', 'b2010106-0000-4000-8000-000000000106', 'c1000001-0000-0000-0000-000000000106', '{"amount":540000,"customer":"东北电力股份有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-107 西南电网配电网智能终端部署工程 [service-only / installation] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010107-0000-4000-8000-000000000107', 'CON-PWR-107', '西南电网配电网智能终端部署工程供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', 'customer', 'd1000001-0000-0000-0000-000000000007', '西南电网集团', 'a1000001-0000-0000-0000-000000000107', 240000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020107-0000-4000-8000-000000000107', 'SO-PWR-107', 'd1000001-0000-0000-0000-000000000007', 'a1000001-0000-0000-0000-000000000107', 'b1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', 'confirmed', 240000.00, 'CNY', 'PWR-2026-107销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030107-0000-4000-8000-000000000107', 'b2020107-0000-4000-8000-000000000107', @product, 200, 1200.00, 240000.00);
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190107-0000-4000-8000-000000000107', 'installation', 'INS-PWR-107', 'a1000001-0000-0000-0000-000000000107', 'b1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', 'in_progress', '{"debug_result":"正常","equipment_count":200,"equipment_type":"配电网智能采集终端","location":"西南电网集团现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130107-0000-4000-8000-000000000107', 'INV-PWR-107', 'sales', 'sales_order', 'b2020107-0000-4000-8000-000000000107', 'a1000001-0000-0000-0000-000000000107', 'b1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', 'd1000001-0000-0000-0000-000000000007', 240000.00, 31200.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150107-0000-4000-8000-000000000107', 'sales_order', 'b2020107-0000-4000-8000-000000000107', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910107-0000-4000-8000-000000000107', 'b2910107-0000-4000-8000-000000000107', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', '{"code":"PWR-2026-107","flow_line":"service-only","name":"西南电网配电网智能终端部署工程"}', @admin, '2026-01-05 09:00:00'),
('b2920107-0000-4000-8000-000000000107', 'b2920107-0000-4000-8000-000000000107', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000107', 'c1000001-0000-0000-0000-000000000107', '{"lot_no":"LOT-PWR-2026-107-001","stage":"installation","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930107-0000-4000-8000-000000000107', 'b2930107-0000-4000-8000-000000000107', 'contract_signed', 'contract', 'b2010107-0000-4000-8000-000000000107', 'c1000001-0000-0000-0000-000000000107', '{"amount":240000,"customer":"西南电网集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-108 华东电网储能电站智能运维系统建设 [standard / acceptance] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010108-0000-4000-8000-000000000108', 'CON-PWR-108', '华东电网储能电站智能运维系统建设供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'customer', 'd1000001-0000-0000-0000-000000000001', '华东电网有限公司', 'a1000001-0000-0000-0000-000000000108', 780000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020108-0000-4000-8000-000000000108', 'SO-PWR-108', 'd1000001-0000-0000-0000-000000000001', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'shipped', 780000.00, 'CNY', 'PWR-2026-108销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030108-0000-4000-8000-000000000108', 'b2020108-0000-4000-8000-000000000108', @product, 15, 52000.00, 780000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040108-0000-4000-8000-000000000108', 'PO-PWR-108', @sup2, 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'received', '2026-02-01', '2026-02-28', 273000.00, 'CNY', '储能电站智能运维监控柜元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050108-0000-4000-8000-000000000108', 'b2040108-0000-4000-8000-000000000108', @mat_pcb, 15, 18200.00, 273000.00, 'LOT-PWR-2026-108-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070108-0000-4000-8000-000000000108', 'QI-PWR-108-IQC', 'IQC', 'purchase_order', 'b2040108-0000-4000-8000-000000000108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-108-IQC.html', '/reports/QI-PWR-108-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810108-0000-4000-8000-000000000108', 'IT-PWR-108-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-108-001', 'receipt', 15, 'purchase_order', 'b2040108-0000-4000-8000-000000000108', 'PO-PWR-108', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060108-0000-4000-8000-000000000108', 'PRD-PWR-108', @product, 'c1000001-0000-0000-0000-000000000108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'completed', 15, 15, '2026-03-01', '2026-04-15', '储能电站智能运维监控柜生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830108-0000-4000-8000-000000000108', 'b2060108-0000-4000-8000-000000000108', 1, 8, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080108-0000-4000-8000-000000000108', 'QI-PWR-108-FQC', 'FQC', 'production_order', 'b2060108-0000-4000-8000-000000000108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-108-FQC.html', '/reports/QI-PWR-108-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090108-0000-4000-8000-000000000108', 'OUT-PWR-108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', @mat_pcb, @wh_fg, 15, 'LOT-PWR-2026-108-001', 'confirmed', '储能电站智能运维监控柜成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820108-0000-4000-8000-000000000108', 'IT-PWR-108-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-108-001', 'issue', 15, 'outbound_order', 'b2090108-0000-4000-8000-000000000108', 'OUT-PWR-108', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100108-0000-4000-8000-000000000108', 'SHIP-PWR-108', 'b2020108-0000-4000-8000-000000000108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', '国网物流', 'GWPWR-1082026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110108-0000-4000-8000-000000000108', 'b2100108-0000-4000-8000-000000000108', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120108-0000-4000-8000-000000000108', 'b2100108-0000-4000-8000-000000000108', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170108-0000-4000-8000-000000000108', 'b2100108-0000-4000-8000-000000000108', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180108-0000-4000-8000-000000000108', 'delivery_receipt', 'DR-PWR-108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'confirmed', '{"carrier":"国网物流","expected_qty":15,"quality_status":"qualified","received_qty":15,"shipment_no":"SHIP-PWR-108","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190108-0000-4000-8000-000000000108', 'installation', 'INS-PWR-108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'completed', '{"debug_result":"正常","equipment_count":15,"equipment_type":"储能电站智能运维监控柜","location":"华东电网有限公司现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200108-0000-4000-8000-000000000108', 'acceptance', 'ACC-PWR-108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'pending', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130108-0000-4000-8000-000000000108', 'INV-PWR-108', 'sales', 'sales_order', 'b2020108-0000-4000-8000-000000000108', 'a1000001-0000-0000-0000-000000000108', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', 'd1000001-0000-0000-0000-000000000001', 780000.00, 101400.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150108-0000-4000-8000-000000000108', 'sales_order', 'b2020108-0000-4000-8000-000000000108', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160108-0000-4000-8000-000000000108', 'purchase_order', 'b2040108-0000-4000-8000-000000000108', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910108-0000-4000-8000-000000000108', 'b2910108-0000-4000-8000-000000000108', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', '{"code":"PWR-2026-108","flow_line":"standard","name":"华东电网储能电站智能运维系统建设"}', @admin, '2026-01-05 09:00:00'),
('b2920108-0000-4000-8000-000000000108', 'b2920108-0000-4000-8000-000000000108', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000108', 'c1000001-0000-0000-0000-000000000108', '{"lot_no":"LOT-PWR-2026-108-001","stage":"acceptance","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930108-0000-4000-8000-000000000108', 'b2930108-0000-4000-8000-000000000108', 'contract_signed', 'contract', 'b2010108-0000-4000-8000-000000000108', 'c1000001-0000-0000-0000-000000000108', '{"amount":780000,"customer":"华东电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-109 华北电网新能源接入控制系统建设 [standard / assets] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010109-0000-4000-8000-000000000109', 'CON-PWR-109', '华北电网新能源接入控制系统建设供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'customer', 'd1000001-0000-0000-0000-000000000002', '华北电力集团', 'a1000001-0000-0000-0000-000000000109', 1480000.00, 'CNY', 'completed', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020109-0000-4000-8000-000000000109', 'SO-PWR-109', 'd1000001-0000-0000-0000-000000000002', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'closed', 1480000.00, 'CNY', 'PWR-2026-109销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030109-0000-4000-8000-000000000109', 'b2020109-0000-4000-8000-000000000109', @product, 8, 185000.00, 1480000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040109-0000-4000-8000-000000000109', 'PO-PWR-109', @sup1, 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'received', '2026-02-01', '2026-02-28', 518000.00, 'CNY', '新能源接入控制保护系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050109-0000-4000-8000-000000000109', 'b2040109-0000-4000-8000-000000000109', @mat_pcb, 8, 64750.00, 518000.00, 'LOT-PWR-2026-109-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070109-0000-4000-8000-000000000109', 'QI-PWR-109-IQC', 'IQC', 'purchase_order', 'b2040109-0000-4000-8000-000000000109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-109-IQC.html', '/reports/QI-PWR-109-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810109-0000-4000-8000-000000000109', 'IT-PWR-109-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-109-001', 'receipt', 8, 'purchase_order', 'b2040109-0000-4000-8000-000000000109', 'PO-PWR-109', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060109-0000-4000-8000-000000000109', 'PRD-PWR-109', @product, 'c1000001-0000-0000-0000-000000000109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'completed', 8, 8, '2026-03-01', '2026-04-15', '新能源接入控制保护系统生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830109-0000-4000-8000-000000000109', 'b2060109-0000-4000-8000-000000000109', 1, 5, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080109-0000-4000-8000-000000000109', 'QI-PWR-109-FQC', 'FQC', 'production_order', 'b2060109-0000-4000-8000-000000000109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-109-FQC.html', '/reports/QI-PWR-109-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090109-0000-4000-8000-000000000109', 'OUT-PWR-109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', @mat_pcb, @wh_fg, 8, 'LOT-PWR-2026-109-001', 'confirmed', '新能源接入控制保护系统成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820109-0000-4000-8000-000000000109', 'IT-PWR-109-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-109-001', 'issue', 8, 'outbound_order', 'b2090109-0000-4000-8000-000000000109', 'OUT-PWR-109', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100109-0000-4000-8000-000000000109', 'SHIP-PWR-109', 'b2020109-0000-4000-8000-000000000109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', '国网物流', 'GWPWR-1092026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110109-0000-4000-8000-000000000109', 'b2100109-0000-4000-8000-000000000109', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120109-0000-4000-8000-000000000109', 'b2100109-0000-4000-8000-000000000109', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170109-0000-4000-8000-000000000109', 'b2100109-0000-4000-8000-000000000109', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180109-0000-4000-8000-000000000109', 'delivery_receipt', 'DR-PWR-109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'confirmed', '{"carrier":"国网物流","expected_qty":8,"quality_status":"qualified","received_qty":8,"shipment_no":"SHIP-PWR-109","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190109-0000-4000-8000-000000000109', 'installation', 'INS-PWR-109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'completed', '{"debug_result":"正常","equipment_count":8,"equipment_type":"新能源接入控制保护系统","location":"华北电力集团现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200109-0000-4000-8000-000000000109', 'acceptance', 'ACC-PWR-109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'passed', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2210109-0000-4000-8000-000000000109', 'asset', 'AST-PWR-109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'active', '{"asset_code":"AST-PWR-2026-109","asset_name":"新能源接入控制保护系统","asset_value":1480000,"depreciation_method":"straight_line","depreciation_years":10,"warranty_end":"2029-05-01","warranty_start":"2026-05-01"}', '资产登记', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130109-0000-4000-8000-000000000109', 'INV-PWR-109', 'sales', 'sales_order', 'b2020109-0000-4000-8000-000000000109', 'a1000001-0000-0000-0000-000000000109', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', 'd1000001-0000-0000-0000-000000000002', 1480000.00, 192400.00, 'CNY', 'paid', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('b2140109-0000-4000-8000-000000000109', 'PAY-PWR-109', 'b2130109-0000-4000-8000-000000000109', 1672400.00, 'bank_transfer', '2026-05-10 14:00:00', '项目全款到账', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150109-0000-4000-8000-000000000109', 'sales_order', 'b2020109-0000-4000-8000-000000000109', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES ('b2160109-0000-4000-8000-000000000109', 'purchase_order', 'b2040109-0000-4000-8000-000000000109', 'approve', 'submitted', 'approved', @admin, '采购单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910109-0000-4000-8000-000000000109', 'b2910109-0000-4000-8000-000000000109', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', '{"code":"PWR-2026-109","flow_line":"standard","name":"华北电网新能源接入控制系统建设"}', @admin, '2026-01-05 09:00:00'),
('b2920109-0000-4000-8000-000000000109', 'b2920109-0000-4000-8000-000000000109', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000109', 'c1000001-0000-0000-0000-000000000109', '{"lot_no":"LOT-PWR-2026-109-001","stage":"assets","status":"completed"}', @admin, '2026-03-01 10:00:00'),
('b2930109-0000-4000-8000-000000000109', 'b2930109-0000-4000-8000-000000000109', 'contract_signed', 'contract', 'b2010109-0000-4000-8000-000000000109', 'c1000001-0000-0000-0000-000000000109', '{"amount":1480000,"customer":"华北电力集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-110 南方电网数字孪生平台建设项目 [service-only / acceptance] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010110-0000-4000-8000-000000000110', 'CON-PWR-110', '南方电网数字孪生平台建设项目供货合同', 'sales', 'execution', 'project', 'a1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', 'customer', 'd1000001-0000-0000-0000-000000000003', '南方电网股份有限公司', 'a1000001-0000-0000-0000-000000000110', 980000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020110-0000-4000-8000-000000000110', 'SO-PWR-110', 'd1000001-0000-0000-0000-000000000003', 'a1000001-0000-0000-0000-000000000110', 'b1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', 'confirmed', 980000.00, 'CNY', 'PWR-2026-110销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030110-0000-4000-8000-000000000110', 'b2020110-0000-4000-8000-000000000110', @product, 1, 980000.00, 980000.00);
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190110-0000-4000-8000-000000000110', 'installation', 'INS-PWR-110', 'a1000001-0000-0000-0000-000000000110', 'b1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', 'completed', '{"debug_result":"正常","equipment_count":1,"equipment_type":"数字孪生平台服务器集群","location":"南方电网股份有限公司现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200110-0000-4000-8000-000000000110', 'acceptance', 'ACC-PWR-110', 'a1000001-0000-0000-0000-000000000110', 'b1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', 'pending', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130110-0000-4000-8000-000000000110', 'INV-PWR-110', 'sales', 'sales_order', 'b2020110-0000-4000-8000-000000000110', 'a1000001-0000-0000-0000-000000000110', 'b1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', 'd1000001-0000-0000-0000-000000000003', 980000.00, 127400.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at) VALUES
('b2150110-0000-4000-8000-000000000110', 'sales_order', 'b2020110-0000-4000-8000-000000000110', 'approve', 'draft', 'confirmed', @admin, '销售订单已审批', NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910110-0000-4000-8000-000000000110', 'b2910110-0000-4000-8000-000000000110', 'project_created', 'project', 'a1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', '{"code":"PWR-2026-110","flow_line":"service-only","name":"南方电网数字孪生平台建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920110-0000-4000-8000-000000000110', 'b2920110-0000-4000-8000-000000000110', 'stage_advanced', 'goods_batch', 'b1000001-0000-0000-0000-000000000110', 'c1000001-0000-0000-0000-000000000110', '{"lot_no":"LOT-PWR-2026-110-001","stage":"acceptance","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930110-0000-4000-8000-000000000110', 'b2930110-0000-4000-8000-000000000110', 'contract_signed', 'contract', 'b2010110-0000-4000-8000-000000000110', 'c1000001-0000-0000-0000-000000000110', '{"amount":980000,"customer":"南方电网股份有限公司"}', @admin, '2026-01-10 11:00:00');

SET FOREIGN_KEY_CHECKS = 1;
