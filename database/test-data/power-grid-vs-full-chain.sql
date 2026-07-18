-- ============================================================
-- 视频监控专项联调全链路数据（PWR-2026-201~210，优化02 V6.0）
-- 前置：power-grid-vs-materials.sql → power-grid-vs-projects.sql
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-vs-full-chain.sql
-- ============================================================

SET @admin = '00000000-0000-0000-0000-000000000001';
SET @product = (SELECT id FROM products WHERE code = 'PRD-001' LIMIT 1);
SET @mat_pcb = (SELECT id FROM materials WHERE code = 'MAT-001' LIMIT 1);
SET @mat_cam = (SELECT id FROM materials WHERE code = 'HW-A-CAM' LIMIT 1);
SET @mat_nvr = (SELECT id FROM materials WHERE code = 'HW-A-NVR' LIMIT 1);
SET @wh_raw = (SELECT id FROM warehouses WHERE code IN ('RAW','WH-A') LIMIT 1);
SET @wh_fg = (SELECT id FROM warehouses WHERE code IN ('FG','WH-B') LIMIT 1);
SET @sup1 = (SELECT id FROM suppliers WHERE code IN ('SUP-001','SUP001','SUP-DEMO-001') LIMIT 1);
SET @sup2 = (SELECT id FROM suppliers WHERE code IN ('SUP-002','SUP002') LIMIT 1);

-- 清理 VS 基线业务数据（不影响 PWR-2026-101~110）
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%');
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%');
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%');
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%');
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-PWR-20%';
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-20%';
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-20%';
DELETE FROM field_documents WHERE field_doc_no LIKE '%-PWR-20%';
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%';
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%';
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%');
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%';
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-20%');
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-20%';
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-20%';
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%';
DELETE FROM traceability_events WHERE correlation_id IN (
  SELECT root_correlation_id FROM projects WHERE code LIKE 'PWR-2026-20%'
) AND event_type IN ('project_created','stage_advanced','contract_signed');


-- ========== PWR-2026-201 110kV某变电站视频监控系统建设项目 [standard / procurement] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010201-0000-4000-8000-000000000201', 'CON-PWR-201', '110kV某变电站视频监控系统建设项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900c9', 'c1000001-0000-0000-0000-000000000201', 'customer', 'd1000001-0000-0000-0000-000000000001', '华东电网有限公司', 'PRJ26061900c9', 850000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020201-0000-4000-8000-000000000201', 'SO-PWR-201', 'd1000001-0000-0000-0000-000000000001', 'PRJ26061900c9', 'BAT26061900c9', 'c1000001-0000-0000-0000-000000000201', 'confirmed', 850000.00, 'CNY', 'PWR-2026-201销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030201-0000-4000-8000-000000000201', 'b2020201-0000-4000-8000-000000000201', @product, 1, 850000.00, 850000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040201-0000-4000-8000-000000000201', 'PO-PWR-201', @sup1, 'PRJ26061900c9', 'BAT26061900c9', 'c1000001-0000-0000-0000-000000000201', 'approved', '2026-02-01', '2026-02-28', 297500.00, 'CNY', '110kV变电站视频监控系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050201-0000-4000-8000-000000000201', 'b2040201-0000-4000-8000-000000000201', @mat_pcb, 1, 297500.00, 297500.00, 'LOT-PWR-2026-201-001');
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130201-0000-4000-8000-000000000201', 'INV-PWR-201', 'sales', 'sales_order', 'b2020201-0000-4000-8000-000000000201', 'PRJ26061900c9', 'BAT26061900c9', 'c1000001-0000-0000-0000-000000000201', 'd1000001-0000-0000-0000-000000000001', 850000.00, 110500.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910201-0000-4000-8000-000000000201', 'b2910201-0000-4000-8000-000000000201', 'project_created', 'project', 'PRJ26061900c9', 'c1000001-0000-0000-0000-000000000201', '{"code":"PWR-2026-201","flow_line":"standard","name":"110kV某变电站视频监控系统建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920201-0000-4000-8000-000000000201', 'b2920201-0000-4000-8000-000000000201', 'stage_advanced', 'goods_batch', 'BAT26061900c9', 'c1000001-0000-0000-0000-000000000201', '{"lot_no":"LOT-PWR-2026-201-001","stage":"procurement","status":"planning"}', @admin, '2026-03-01 10:00:00'),
('b2930201-0000-4000-8000-000000000201', 'b2930201-0000-4000-8000-000000000201', 'contract_signed', 'contract', 'b2010201-0000-4000-8000-000000000201', 'c1000001-0000-0000-0000-000000000201', '{"amount":850000,"customer":"华东电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-202 某220kV变电站智能辅助监控系统改造项目 [standard / production] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010202-0000-4000-8000-000000000202', 'CON-PWR-202', '某220kV变电站智能辅助监控系统改造项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900ca', 'c1000001-0000-0000-0000-000000000202', 'customer', 'd1000001-0000-0000-0000-000000000002', '华北电力集团', 'PRJ26061900ca', 1280000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020202-0000-4000-8000-000000000202', 'SO-PWR-202', 'd1000001-0000-0000-0000-000000000002', 'PRJ26061900ca', 'BAT26061900ca', 'c1000001-0000-0000-0000-000000000202', 'confirmed', 1280000.00, 'CNY', 'PWR-2026-202销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030202-0000-4000-8000-000000000202', 'b2020202-0000-4000-8000-000000000202', @product, 1, 1280000.00, 1280000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040202-0000-4000-8000-000000000202', 'PO-PWR-202', @sup2, 'PRJ26061900ca', 'BAT26061900ca', 'c1000001-0000-0000-0000-000000000202', 'received', '2026-02-01', '2026-02-28', 448000.00, 'CNY', '220kV变电站智能辅助监控系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050202-0000-4000-8000-000000000202', 'b2040202-0000-4000-8000-000000000202', @mat_pcb, 1, 448000.00, 448000.00, 'LOT-PWR-2026-202-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070202-0000-4000-8000-000000000202', 'QI-PWR-202-IQC', 'IQC', 'purchase_order', 'b2040202-0000-4000-8000-000000000202', 'PRJ26061900ca', 'BAT26061900ca', 'c1000001-0000-0000-0000-000000000202', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-202-IQC.html', '/reports/QI-PWR-202-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810202-0000-4000-8000-000000000202', 'IT-PWR-202-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-202-001', 'receipt', 1, 'purchase_order', 'b2040202-0000-4000-8000-000000000202', 'PO-PWR-202', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060202-0000-4000-8000-000000000202', 'PRD-PWR-202', @product, 'c1000001-0000-0000-0000-000000000202', 'PRJ26061900ca', 'BAT26061900ca', 'in_progress', 1, 0, '2026-03-01', '2026-04-15', '220kV变电站智能辅助监控系统生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830202-0000-4000-8000-000000000202', 'b2060202-0000-4000-8000-000000000202', 1, 1, '首道工序完成', @admin, '2026-03-10');
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130202-0000-4000-8000-000000000202', 'INV-PWR-202', 'sales', 'sales_order', 'b2020202-0000-4000-8000-000000000202', 'PRJ26061900ca', 'BAT26061900ca', 'c1000001-0000-0000-0000-000000000202', 'd1000001-0000-0000-0000-000000000002', 1280000.00, 166400.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910202-0000-4000-8000-000000000202', 'b2910202-0000-4000-8000-000000000202', 'project_created', 'project', 'PRJ26061900ca', 'c1000001-0000-0000-0000-000000000202', '{"code":"PWR-2026-202","flow_line":"standard","name":"某220kV变电站智能辅助监控系统改造项目"}', @admin, '2026-01-05 09:00:00'),
('b2920202-0000-4000-8000-000000000202', 'b2920202-0000-4000-8000-000000000202', 'stage_advanced', 'goods_batch', 'BAT26061900ca', 'c1000001-0000-0000-0000-000000000202', '{"lot_no":"LOT-PWR-2026-202-001","stage":"production","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930202-0000-4000-8000-000000000202', 'b2930202-0000-4000-8000-000000000202', 'contract_signed', 'contract', 'b2010202-0000-4000-8000-000000000202', 'c1000001-0000-0000-0000-000000000202', '{"amount":1280000,"customer":"华北电力集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-203 某30万千瓦光伏电站视频监控系统采购及安装项目 [direct-ship / quality_final] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010203-0000-4000-8000-000000000203', 'CON-PWR-203', '某30万千瓦光伏电站视频监控系统采购及安装项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900cb', 'c1000001-0000-0000-0000-000000000203', 'customer', 'd1000001-0000-0000-0000-000000000003', '南方电网股份有限公司', 'PRJ26061900cb', 980000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020203-0000-4000-8000-000000000203', 'SO-PWR-203', 'd1000001-0000-0000-0000-000000000003', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'shipped', 980000.00, 'CNY', 'PWR-2026-203销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030203-0000-4000-8000-000000000203', 'b2020203-0000-4000-8000-000000000203', @product, 1, 980000.00, 980000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040203-0000-4000-8000-000000000203', 'PO-PWR-203', @sup1, 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'received', '2026-02-01', '2026-02-28', 343000.00, 'CNY', '光伏电站视频监控系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050203-0000-4000-8000-000000000203', 'b2040203-0000-4000-8000-000000000203', @mat_pcb, 1, 343000.00, 343000.00, 'LOT-PWR-2026-203-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070203-0000-4000-8000-000000000203', 'QI-PWR-203-IQC', 'IQC', 'purchase_order', 'b2040203-0000-4000-8000-000000000203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-203-IQC.html', '/reports/QI-PWR-203-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810203-0000-4000-8000-000000000203', 'IT-PWR-203-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-203-001', 'receipt', 1, 'purchase_order', 'b2040203-0000-4000-8000-000000000203', 'PO-PWR-203', @admin, '2026-02-15 14:00:00');
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090203-0000-4000-8000-000000000203', 'OUT-PWR-203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', @mat_pcb, @wh_fg, 1, 'LOT-PWR-2026-203-001', 'confirmed', '光伏电站视频监控系统成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820203-0000-4000-8000-000000000203', 'IT-PWR-203-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-203-001', 'issue', 1, 'outbound_order', 'b2090203-0000-4000-8000-000000000203', 'OUT-PWR-203', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100203-0000-4000-8000-000000000203', 'SHIP-PWR-203', 'b2020203-0000-4000-8000-000000000203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', '国网物流', 'GWPWR-2032026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110203-0000-4000-8000-000000000203', 'b2100203-0000-4000-8000-000000000203', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120203-0000-4000-8000-000000000203', 'b2100203-0000-4000-8000-000000000203', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170203-0000-4000-8000-000000000203', 'b2100203-0000-4000-8000-000000000203', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180203-0000-4000-8000-000000000203', 'delivery_receipt', 'DR-PWR-203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'confirmed', '{"carrier":"国网物流","expected_qty":1,"quality_status":"qualified","received_qty":1,"shipment_no":"SHIP-PWR-203","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190203-0000-4000-8000-000000000203', 'installation', 'INS-PWR-203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'completed', '{"construction_progress":70,"debug_result":"联调中","equipment_count":1,"equipment_type":"光伏电站视频监控系统","location":"南方电网股份有限公司监控现场","sn_samples":["SN-CAM-PWR203-20260619-001","SN-NVR-PWR203-20260619-001"],"technician":"李工","test_items":["摄像机图像质量","NVR录像回放","云台控制","报警联动"],"vs_sub_steps":[{"code":"VS-1","name":"现场勘察","progress":100,"status":"completed"},{"code":"VS-2","name":"基础施工","progress":100,"status":"completed"},{"code":"VS-3","name":"管线敷设","progress":100,"status":"completed"},{"code":"VS-4","name":"设备安装","progress":70,"status":"in_progress"},{"code":"VS-5","name":"系统调试","progress":0,"status":"pending"}]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200203-0000-4000-8000-000000000203', 'acceptance', 'ACC-PWR-203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'passed', '{"acceptance_items":["设备安装检查","实时监视","录像回放","报警联动","云台控制","图像质量","存储功能","文档移交"],"acceptance_score":96,"acceptance_standard":"DL/T 283.3-2018","acceptance_type":"竣工验收","function_tests":[{"actual":"15路画面正常","expected":"画面正常无黑屏","item":"实时监视","method":"平台预览全部摄像机","result":"合格"},{"actual":"回放流畅","expected":"流畅无丢帧","item":"录像回放","method":"随机抽取3路回放","result":"合格"},{"actual":"联动正常","expected":"录像标记+弹窗","item":"报警联动","method":"模拟移动侦测报警","result":"合格"},{"actual":"控制正常","expected":"方向/变焦正常","item":"云台控制","method":"球机远程PTZ操作","result":"合格"}],"go_live_date":"2026-05-01","image_quality_tests":[{"color":"正常","low_light":"星光级达标","point":"主变区球机#1","resolution":"≥200万像素","result":"合格"},{"color":"正常","low_light":"红外补光正常","point":"围墙枪机#3","resolution":"≥200万像素","result":"合格"},{"color":"正常","low_light":"宽动态正常","point":"大门枪机#5","resolution":"≥200万像素","result":"合格"}],"installation_checks":[{"fix_method":"立杆3.8m","item":"球型摄像机安装","location":"主变区东侧","result":"合格","wiring":"规范"},{"fix_method":"立杆+支架","item":"枪型摄像机安装","location":"围墙周界","result":"合格","wiring":"规范"},{"fix_method":"19英寸机架","item":"NVR机柜安装","location":"通信机房","result":"合格","wiring":"规范"},{"fix_method":"接地电阻≤4Ω","item":"防雷接地","location":"全部前端点位","result":"合格","wiring":"规范"}],"pass_items":18,"signoff_by":"业主代表","storage_tests":[{"duration":"≥90天","item":"NVR本地存储","playback":"流畅","policy":"循环覆盖","result":"合格"},{"duration":"72h试运行","item":"录像完整性","playback":"无中断","policy":"全时段","result":"合格"}],"total_items":20,"vs_trial_run_hours":72}', '验收报告', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2210203-0000-4000-8000-000000000203', 'asset', 'AST-PWR-203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'active', '{"asset_code":"AST-PWR-2026-203","asset_name":"光伏电站视频监控系统","asset_value":980000,"depreciation_method":"straight_line","depreciation_years":10,"warranty_end":"2029-05-01","warranty_start":"2026-05-01"}', '资产登记', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130203-0000-4000-8000-000000000203', 'INV-PWR-203', 'sales', 'sales_order', 'b2020203-0000-4000-8000-000000000203', 'PRJ26061900cb', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', 'd1000001-0000-0000-0000-000000000003', 980000.00, 127400.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910203-0000-4000-8000-000000000203', 'b2910203-0000-4000-8000-000000000203', 'project_created', 'project', 'PRJ26061900cb', 'c1000001-0000-0000-0000-000000000203', '{"code":"PWR-2026-203","flow_line":"direct-ship","name":"某30万千瓦光伏电站视频监控系统采购及安装项目"}', @admin, '2026-01-05 09:00:00'),
('b2920203-0000-4000-8000-000000000203', 'b2920203-0000-4000-8000-000000000203', 'stage_advanced', 'goods_batch', 'BAT26061900cb', 'c1000001-0000-0000-0000-000000000203', '{"lot_no":"LOT-PWR-2026-203-001","stage":"quality_final","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930203-0000-4000-8000-000000000203', 'b2930203-0000-4000-8000-000000000203', 'contract_signed', 'contract', 'b2010203-0000-4000-8000-000000000203', 'c1000001-0000-0000-0000-000000000203', '{"amount":980000,"customer":"南方电网股份有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-204 某输电线路视频在线监测装置部署项目 [direct-ship / shipping] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010204-0000-4000-8000-000000000204', 'CON-PWR-204', '某输电线路视频在线监测装置部署项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900cc', 'c1000001-0000-0000-0000-000000000204', 'customer', 'd1000001-0000-0000-0000-000000000004', '西北电网公司', 'PRJ26061900cc', 450000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020204-0000-4000-8000-000000000204', 'SO-PWR-204', 'd1000001-0000-0000-0000-000000000004', 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', 'shipped', 450000.00, 'CNY', 'PWR-2026-204销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030204-0000-4000-8000-000000000204', 'b2020204-0000-4000-8000-000000000204', @product, 10, 45000.00, 450000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040204-0000-4000-8000-000000000204', 'PO-PWR-204', @sup2, 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', 'received', '2026-02-01', '2026-02-28', 157500.00, 'CNY', '输电线路视频在线监测装置元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050204-0000-4000-8000-000000000204', 'b2040204-0000-4000-8000-000000000204', @mat_pcb, 10, 15750.00, 157500.00, 'LOT-PWR-2026-204-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070204-0000-4000-8000-000000000204', 'QI-PWR-204-IQC', 'IQC', 'purchase_order', 'b2040204-0000-4000-8000-000000000204', 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-204-IQC.html', '/reports/QI-PWR-204-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810204-0000-4000-8000-000000000204', 'IT-PWR-204-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-204-001', 'receipt', 10, 'purchase_order', 'b2040204-0000-4000-8000-000000000204', 'PO-PWR-204', @admin, '2026-02-15 14:00:00');
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090204-0000-4000-8000-000000000204', 'OUT-PWR-204', 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', @mat_pcb, @wh_fg, 10, 'LOT-PWR-2026-204-001', 'confirmed', '输电线路视频在线监测装置成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820204-0000-4000-8000-000000000204', 'IT-PWR-204-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-204-001', 'issue', 10, 'outbound_order', 'b2090204-0000-4000-8000-000000000204', 'OUT-PWR-204', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100204-0000-4000-8000-000000000204', 'SHIP-PWR-204', 'b2020204-0000-4000-8000-000000000204', 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', '国网物流', 'GWPWR-2042026', 'shipped', '2026-04-20 08:00:00', '2026-04-25', NULL, @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110204-0000-4000-8000-000000000204', 'b2100204-0000-4000-8000-000000000204', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120204-0000-4000-8000-000000000204', 'b2100204-0000-4000-8000-000000000204', 'in_transit', '客户现场', '运输途中', NULL);
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130204-0000-4000-8000-000000000204', 'INV-PWR-204', 'sales', 'sales_order', 'b2020204-0000-4000-8000-000000000204', 'PRJ26061900cc', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', 'd1000001-0000-0000-0000-000000000004', 450000.00, 58500.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910204-0000-4000-8000-000000000204', 'b2910204-0000-4000-8000-000000000204', 'project_created', 'project', 'PRJ26061900cc', 'c1000001-0000-0000-0000-000000000204', '{"code":"PWR-2026-204","flow_line":"direct-ship","name":"某输电线路视频在线监测装置部署项目"}', @admin, '2026-01-05 09:00:00'),
('b2920204-0000-4000-8000-000000000204', 'b2920204-0000-4000-8000-000000000204', 'stage_advanced', 'goods_batch', 'BAT26061900cc', 'c1000001-0000-0000-0000-000000000204', '{"lot_no":"LOT-PWR-2026-204-001","stage":"shipping","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930204-0000-4000-8000-000000000204', 'b2930204-0000-4000-8000-000000000204', 'contract_signed', 'contract', 'b2010204-0000-4000-8000-000000000204', 'c1000001-0000-0000-0000-000000000204', '{"amount":450000,"customer":"西北电网公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-205 某配电房视频监控全覆盖建设项目 [service-only / installation] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010205-0000-4000-8000-000000000205', 'CON-PWR-205', '某配电房视频监控全覆盖建设项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900cd', 'c1000001-0000-0000-0000-000000000205', 'customer', 'd1000001-0000-0000-0000-000000000007', '西南电网集团', 'PRJ26061900cd', 280000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020205-0000-4000-8000-000000000205', 'SO-PWR-205', 'd1000001-0000-0000-0000-000000000007', 'PRJ26061900cd', 'BAT26061900cd', 'c1000001-0000-0000-0000-000000000205', 'confirmed', 280000.00, 'CNY', 'PWR-2026-205销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030205-0000-4000-8000-000000000205', 'b2020205-0000-4000-8000-000000000205', @product, 1, 280000.00, 280000.00);
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190205-0000-4000-8000-000000000205', 'installation', 'INS-PWR-205', 'PRJ26061900cd', 'BAT26061900cd', 'c1000001-0000-0000-0000-000000000205', 'in_progress', '{"construction_progress":70,"debug_result":"联调中","equipment_count":1,"equipment_type":"配电房视频监控系统","location":"西南电网集团监控现场","sn_samples":["SN-CAM-PWR205-20260619-001","SN-NVR-PWR205-20260619-001"],"technician":"李工","test_items":["摄像机图像质量","NVR录像回放","云台控制","报警联动"],"vs_sub_steps":[{"code":"VS-1","name":"现场勘察","progress":100,"status":"completed"},{"code":"VS-2","name":"基础施工","progress":100,"status":"completed"},{"code":"VS-3","name":"管线敷设","progress":100,"status":"completed"},{"code":"VS-4","name":"设备安装","progress":70,"status":"in_progress"},{"code":"VS-5","name":"系统调试","progress":0,"status":"pending"}]}', '安装调试记录', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130205-0000-4000-8000-000000000205', 'INV-PWR-205', 'sales', 'sales_order', 'b2020205-0000-4000-8000-000000000205', 'PRJ26061900cd', 'BAT26061900cd', 'c1000001-0000-0000-0000-000000000205', 'd1000001-0000-0000-0000-000000000007', 280000.00, 36400.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910205-0000-4000-8000-000000000205', 'b2910205-0000-4000-8000-000000000205', 'project_created', 'project', 'PRJ26061900cd', 'c1000001-0000-0000-0000-000000000205', '{"code":"PWR-2026-205","flow_line":"service-only","name":"某配电房视频监控全覆盖建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920205-0000-4000-8000-000000000205', 'b2920205-0000-4000-8000-000000000205', 'stage_advanced', 'goods_batch', 'BAT26061900cd', 'c1000001-0000-0000-0000-000000000205', '{"lot_no":"LOT-PWR-2026-205-001","stage":"installation","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930205-0000-4000-8000-000000000205', 'b2930205-0000-4000-8000-000000000205', 'contract_signed', 'contract', 'b2010205-0000-4000-8000-000000000205', 'c1000001-0000-0000-0000-000000000205', '{"amount":280000,"customer":"西南电网集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-206 某110kV变电站综合自动化系统改造 [standard / acceptance] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010206-0000-4000-8000-000000000206', 'CON-PWR-206', '某110kV变电站综合自动化系统改造供货合同', 'sales', 'execution', 'project', 'PRJ26061900ce', 'c1000001-0000-0000-0000-000000000206', 'customer', 'd1000001-0000-0000-0000-000000000005', '华中电网有限公司', 'PRJ26061900ce', 620000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020206-0000-4000-8000-000000000206', 'SO-PWR-206', 'd1000001-0000-0000-0000-000000000005', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'shipped', 620000.00, 'CNY', 'PWR-2026-206销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030206-0000-4000-8000-000000000206', 'b2020206-0000-4000-8000-000000000206', @product, 1, 620000.00, 620000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040206-0000-4000-8000-000000000206', 'PO-PWR-206', @sup2, 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'received', '2026-02-01', '2026-02-28', 217000.00, 'CNY', '110kV变电站综合自动化系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050206-0000-4000-8000-000000000206', 'b2040206-0000-4000-8000-000000000206', @mat_pcb, 1, 217000.00, 217000.00, 'LOT-PWR-2026-206-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070206-0000-4000-8000-000000000206', 'QI-PWR-206-IQC', 'IQC', 'purchase_order', 'b2040206-0000-4000-8000-000000000206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-206-IQC.html', '/reports/QI-PWR-206-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810206-0000-4000-8000-000000000206', 'IT-PWR-206-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-206-001', 'receipt', 1, 'purchase_order', 'b2040206-0000-4000-8000-000000000206', 'PO-PWR-206', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060206-0000-4000-8000-000000000206', 'PRD-PWR-206', @product, 'c1000001-0000-0000-0000-000000000206', 'PRJ26061900ce', 'BAT26061900ce', 'completed', 1, 1, '2026-03-01', '2026-04-15', '110kV变电站综合自动化系统生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830206-0000-4000-8000-000000000206', 'b2060206-0000-4000-8000-000000000206', 1, 1, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080206-0000-4000-8000-000000000206', 'QI-PWR-206-FQC', 'FQC', 'production_order', 'b2060206-0000-4000-8000-000000000206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-206-FQC.html', '/reports/QI-PWR-206-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090206-0000-4000-8000-000000000206', 'OUT-PWR-206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', @mat_pcb, @wh_fg, 1, 'LOT-PWR-2026-206-001', 'confirmed', '110kV变电站综合自动化系统成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820206-0000-4000-8000-000000000206', 'IT-PWR-206-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-206-001', 'issue', 1, 'outbound_order', 'b2090206-0000-4000-8000-000000000206', 'OUT-PWR-206', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100206-0000-4000-8000-000000000206', 'SHIP-PWR-206', 'b2020206-0000-4000-8000-000000000206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', '国网物流', 'GWPWR-2062026', 'shipped', '2026-04-20 08:00:00', '2026-04-25', NULL, @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110206-0000-4000-8000-000000000206', 'b2100206-0000-4000-8000-000000000206', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120206-0000-4000-8000-000000000206', 'b2100206-0000-4000-8000-000000000206', 'in_transit', '客户现场', '运输途中', NULL);
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190206-0000-4000-8000-000000000206', 'installation', 'INS-PWR-206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'completed', '{"debug_result":"正常","equipment_count":1,"equipment_type":"110kV变电站综合自动化系统","location":"华中电网有限公司现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200206-0000-4000-8000-000000000206', 'acceptance', 'ACC-PWR-206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'pending', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130206-0000-4000-8000-000000000206', 'INV-PWR-206', 'sales', 'sales_order', 'b2020206-0000-4000-8000-000000000206', 'PRJ26061900ce', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', 'd1000001-0000-0000-0000-000000000005', 620000.00, 80600.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910206-0000-4000-8000-000000000206', 'b2910206-0000-4000-8000-000000000206', 'project_created', 'project', 'PRJ26061900ce', 'c1000001-0000-0000-0000-000000000206', '{"code":"PWR-2026-206","flow_line":"standard","name":"某110kV变电站综合自动化系统改造"}', @admin, '2026-01-05 09:00:00'),
('b2920206-0000-4000-8000-000000000206', 'b2920206-0000-4000-8000-000000000206', 'stage_advanced', 'goods_batch', 'BAT26061900ce', 'c1000001-0000-0000-0000-000000000206', '{"lot_no":"LOT-PWR-2026-206-001","stage":"acceptance","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930206-0000-4000-8000-000000000206', 'b2930206-0000-4000-8000-000000000206', 'contract_signed', 'contract', 'b2010206-0000-4000-8000-000000000206', 'c1000001-0000-0000-0000-000000000206', '{"amount":620000,"customer":"华中电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-207 某配电网自动化终端建设项目 [standard / delivery-receipt] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010207-0000-4000-8000-000000000207', 'CON-PWR-207', '某配电网自动化终端建设项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900cf', 'c1000001-0000-0000-0000-000000000207', 'customer', 'd1000001-0000-0000-0000-000000000006', '东北电力股份有限公司', 'PRJ26061900cf', 425000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020207-0000-4000-8000-000000000207', 'SO-PWR-207', 'd1000001-0000-0000-0000-000000000006', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'shipped', 425000.00, 'CNY', 'PWR-2026-207销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030207-0000-4000-8000-000000000207', 'b2020207-0000-4000-8000-000000000207', @product, 50, 8500.00, 425000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040207-0000-4000-8000-000000000207', 'PO-PWR-207', @sup1, 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'received', '2026-02-01', '2026-02-28', 148750.00, 'CNY', '配电网自动化终端元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050207-0000-4000-8000-000000000207', 'b2040207-0000-4000-8000-000000000207', @mat_pcb, 50, 2975.00, 148750.00, 'LOT-PWR-2026-207-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070207-0000-4000-8000-000000000207', 'QI-PWR-207-IQC', 'IQC', 'purchase_order', 'b2040207-0000-4000-8000-000000000207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-207-IQC.html', '/reports/QI-PWR-207-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810207-0000-4000-8000-000000000207', 'IT-PWR-207-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-207-001', 'receipt', 50, 'purchase_order', 'b2040207-0000-4000-8000-000000000207', 'PO-PWR-207', @admin, '2026-02-15 14:00:00');
INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('b2060207-0000-4000-8000-000000000207', 'PRD-PWR-207', @product, 'c1000001-0000-0000-0000-000000000207', 'PRJ26061900cf', 'BAT26061900cf', 'completed', 50, 50, '2026-03-01', '2026-04-15', '配电网自动化终端生产制造', @admin, NOW(3));
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('b2830207-0000-4000-8000-000000000207', 'b2060207-0000-4000-8000-000000000207', 1, 26, '首道工序完成', @admin, '2026-03-10');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2080207-0000-4000-8000-000000000207', 'QI-PWR-207-FQC', 'FQC', 'production_order', 'b2060207-0000-4000-8000-000000000207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'pass', 0, @admin, '2026-04-01 15:00:00', 1, '/reports/QI-PWR-207-FQC.html', '/reports/QI-PWR-207-FQC.pdf', '成品检验合格', NOW(3));
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090207-0000-4000-8000-000000000207', 'OUT-PWR-207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', @mat_pcb, @wh_fg, 50, 'LOT-PWR-2026-207-001', 'confirmed', '配电网自动化终端成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820207-0000-4000-8000-000000000207', 'IT-PWR-207-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-207-001', 'issue', 50, 'outbound_order', 'b2090207-0000-4000-8000-000000000207', 'OUT-PWR-207', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100207-0000-4000-8000-000000000207', 'SHIP-PWR-207', 'b2020207-0000-4000-8000-000000000207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', '国网物流', 'GWPWR-2072026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110207-0000-4000-8000-000000000207', 'b2100207-0000-4000-8000-000000000207', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120207-0000-4000-8000-000000000207', 'b2100207-0000-4000-8000-000000000207', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170207-0000-4000-8000-000000000207', 'b2100207-0000-4000-8000-000000000207', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180207-0000-4000-8000-000000000207', 'delivery_receipt', 'DR-PWR-207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'draft', '{"carrier":"国网物流","expected_qty":50,"quality_status":"qualified","received_qty":50,"shipment_no":"SHIP-PWR-207","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190207-0000-4000-8000-000000000207', 'installation', 'INS-PWR-207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'completed', '{"debug_result":"正常","equipment_count":50,"equipment_type":"配电网自动化终端","location":"东北电力股份有限公司现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200207-0000-4000-8000-000000000207', 'acceptance', 'ACC-PWR-207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'passed', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130207-0000-4000-8000-000000000207', 'INV-PWR-207', 'sales', 'sales_order', 'b2020207-0000-4000-8000-000000000207', 'PRJ26061900cf', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', 'd1000001-0000-0000-0000-000000000006', 425000.00, 55250.00, 'CNY', 'issued', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910207-0000-4000-8000-000000000207', 'b2910207-0000-4000-8000-000000000207', 'project_created', 'project', 'PRJ26061900cf', 'c1000001-0000-0000-0000-000000000207', '{"code":"PWR-2026-207","flow_line":"standard","name":"某配电网自动化终端建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920207-0000-4000-8000-000000000207', 'b2920207-0000-4000-8000-000000000207', 'stage_advanced', 'goods_batch', 'BAT26061900cf', 'c1000001-0000-0000-0000-000000000207', '{"lot_no":"LOT-PWR-2026-207-001","stage":"delivery-receipt","status":"delivering"}', @admin, '2026-03-01 10:00:00'),
('b2930207-0000-4000-8000-000000000207', 'b2930207-0000-4000-8000-000000000207', 'contract_signed', 'contract', 'b2010207-0000-4000-8000-000000000207', 'c1000001-0000-0000-0000-000000000207', '{"amount":425000,"customer":"东北电力股份有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-208 某智能电表集抄系统建设项目 [direct-ship / assets] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010208-0000-4000-8000-000000000208', 'CON-PWR-208', '某智能电表集抄系统建设项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900d0', 'c1000001-0000-0000-0000-000000000208', 'customer', 'd1000001-0000-0000-0000-000000000001', '华东电网有限公司', 'PRJ26061900d0', 320000.00, 'CNY', 'completed', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020208-0000-4000-8000-000000000208', 'SO-PWR-208', 'd1000001-0000-0000-0000-000000000001', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'closed', 320000.00, 'CNY', 'PWR-2026-208销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030208-0000-4000-8000-000000000208', 'b2020208-0000-4000-8000-000000000208', @product, 1, 320000.00, 320000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040208-0000-4000-8000-000000000208', 'PO-PWR-208', @sup2, 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'received', '2026-02-01', '2026-02-28', 112000.00, 'CNY', '智能电表集抄系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050208-0000-4000-8000-000000000208', 'b2040208-0000-4000-8000-000000000208', @mat_pcb, 1, 112000.00, 112000.00, 'LOT-PWR-2026-208-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070208-0000-4000-8000-000000000208', 'QI-PWR-208-IQC', 'IQC', 'purchase_order', 'b2040208-0000-4000-8000-000000000208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-208-IQC.html', '/reports/QI-PWR-208-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810208-0000-4000-8000-000000000208', 'IT-PWR-208-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-208-001', 'receipt', 1, 'purchase_order', 'b2040208-0000-4000-8000-000000000208', 'PO-PWR-208', @admin, '2026-02-15 14:00:00');
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090208-0000-4000-8000-000000000208', 'OUT-PWR-208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', @mat_pcb, @wh_fg, 1, 'LOT-PWR-2026-208-001', 'confirmed', '智能电表集抄系统成品出库', @admin, NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2820208-0000-4000-8000-000000000208', 'IT-PWR-208-OUT', @mat_pcb, @wh_fg, 'LOT-PWR-2026-208-001', 'issue', 1, 'outbound_order', 'b2090208-0000-4000-8000-000000000208', 'OUT-PWR-208', @admin, '2026-04-10 09:00:00');
INSERT INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at)
VALUES ('b2100208-0000-4000-8000-000000000208', 'SHIP-PWR-208', 'b2020208-0000-4000-8000-000000000208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', '国网物流', 'GWPWR-2082026', 'delivered', '2026-04-20 08:00:00', '2026-04-25', '2026-04-25 15:00:00', @admin, NOW(3));
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('b2110208-0000-4000-8000-000000000208', 'b2100208-0000-4000-8000-000000000208', 'shipped', '制造基地仓', '已揽收发出', '2026-04-20 08:00:00'),
('b2120208-0000-4000-8000-000000000208', 'b2100208-0000-4000-8000-000000000208', 'delivered', '客户现场', '已送达客户现场', '2026-04-25 15:00:00');
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES ('b2170208-0000-4000-8000-000000000208', 'b2100208-0000-4000-8000-000000000208', '现场签收员', '2026-04-25 10:30:00', '货物完好签收', NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2180208-0000-4000-8000-000000000208', 'delivery_receipt', 'DR-PWR-208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'confirmed', '{"carrier":"国网物流","expected_qty":1,"quality_status":"qualified","received_qty":1,"shipment_no":"SHIP-PWR-208","signer_name":"现场负责人","transport_type":"陆运"}', '现场签收单', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2190208-0000-4000-8000-000000000208', 'installation', 'INS-PWR-208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'completed', '{"debug_result":"正常","equipment_count":1,"equipment_type":"智能电表集抄系统","location":"华东电网有限公司现场","technician":"张工","test_items":["绝缘测试","通信联调","保护定值校验"]}', '安装调试记录', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2200208-0000-4000-8000-000000000208', 'acceptance', 'ACC-PWR-208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'passed', '{"acceptance_items":["功能测试","性能测试","安全测试","文档移交"],"acceptance_score":96,"acceptance_type":"竣工验收","go_live_date":"2026-05-01","pass_items":18,"signoff_by":"业主代表","total_items":20}', '验收报告', @admin, NOW(3));
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at)
VALUES ('b2210208-0000-4000-8000-000000000208', 'asset', 'AST-PWR-208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'active', '{"asset_code":"AST-PWR-2026-208","asset_name":"智能电表集抄系统","asset_value":320000,"depreciation_method":"straight_line","depreciation_years":10,"warranty_end":"2029-05-01","warranty_start":"2026-05-01"}', '资产登记', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130208-0000-4000-8000-000000000208', 'INV-PWR-208', 'sales', 'sales_order', 'b2020208-0000-4000-8000-000000000208', 'PRJ26061900d0', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', 'd1000001-0000-0000-0000-000000000001', 320000.00, 41600.00, 'CNY', 'paid', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('b2140208-0000-4000-8000-000000000208', 'PAY-PWR-208', 'b2130208-0000-4000-8000-000000000208', 361600.00, 'bank_transfer', '2026-05-10 14:00:00', '项目全款到账', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910208-0000-4000-8000-000000000208', 'b2910208-0000-4000-8000-000000000208', 'project_created', 'project', 'PRJ26061900d0', 'c1000001-0000-0000-0000-000000000208', '{"code":"PWR-2026-208","flow_line":"direct-ship","name":"某智能电表集抄系统建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920208-0000-4000-8000-000000000208', 'b2920208-0000-4000-8000-000000000208', 'stage_advanced', 'goods_batch', 'BAT26061900d0', 'c1000001-0000-0000-0000-000000000208', '{"lot_no":"LOT-PWR-2026-208-001","stage":"assets","status":"completed"}', @admin, '2026-03-01 10:00:00'),
('b2930208-0000-4000-8000-000000000208', 'b2930208-0000-4000-8000-000000000208', 'contract_signed', 'contract', 'b2010208-0000-4000-8000-000000000208', 'c1000001-0000-0000-0000-000000000208', '{"amount":320000,"customer":"华东电网有限公司"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-209 某新能源储能并网监控系统项目 [standard / quality_incoming] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010209-0000-4000-8000-000000000209', 'CON-PWR-209', '某新能源储能并网监控系统项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900d1', 'c1000001-0000-0000-0000-000000000209', 'customer', 'd1000001-0000-0000-0000-000000000002', '华北电力集团', 'PRJ26061900d1', 750000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020209-0000-4000-8000-000000000209', 'SO-PWR-209', 'd1000001-0000-0000-0000-000000000002', 'PRJ26061900d1', 'BAT26061900d1', 'c1000001-0000-0000-0000-000000000209', 'confirmed', 750000.00, 'CNY', 'PWR-2026-209销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030209-0000-4000-8000-000000000209', 'b2020209-0000-4000-8000-000000000209', @product, 1, 750000.00, 750000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040209-0000-4000-8000-000000000209', 'PO-PWR-209', @sup1, 'PRJ26061900d1', 'BAT26061900d1', 'c1000001-0000-0000-0000-000000000209', 'received', '2026-02-01', '2026-02-28', 262500.00, 'CNY', '新能源储能并网监控系统元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050209-0000-4000-8000-000000000209', 'b2040209-0000-4000-8000-000000000209', @mat_pcb, 1, 262500.00, 262500.00, 'LOT-PWR-2026-209-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070209-0000-4000-8000-000000000209', 'QI-PWR-209-IQC', 'IQC', 'purchase_order', 'b2040209-0000-4000-8000-000000000209', 'PRJ26061900d1', 'BAT26061900d1', 'c1000001-0000-0000-0000-000000000209', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-209-IQC.html', '/reports/QI-PWR-209-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810209-0000-4000-8000-000000000209', 'IT-PWR-209-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-209-001', 'receipt', 1, 'purchase_order', 'b2040209-0000-4000-8000-000000000209', 'PO-PWR-209', @admin, '2026-02-15 14:00:00');
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130209-0000-4000-8000-000000000209', 'INV-PWR-209', 'sales', 'sales_order', 'b2020209-0000-4000-8000-000000000209', 'PRJ26061900d1', 'BAT26061900d1', 'c1000001-0000-0000-0000-000000000209', 'd1000001-0000-0000-0000-000000000002', 750000.00, 97500.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910209-0000-4000-8000-000000000209', 'b2910209-0000-4000-8000-000000000209', 'project_created', 'project', 'PRJ26061900d1', 'c1000001-0000-0000-0000-000000000209', '{"code":"PWR-2026-209","flow_line":"standard","name":"某新能源储能并网监控系统项目"}', @admin, '2026-01-05 09:00:00'),
('b2920209-0000-4000-8000-000000000209', 'b2920209-0000-4000-8000-000000000209', 'stage_advanced', 'goods_batch', 'BAT26061900d1', 'c1000001-0000-0000-0000-000000000209', '{"lot_no":"LOT-PWR-2026-209-001","stage":"quality_incoming","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930209-0000-4000-8000-000000000209', 'b2930209-0000-4000-8000-000000000209', 'contract_signed', 'contract', 'b2010209-0000-4000-8000-000000000209', 'c1000001-0000-0000-0000-000000000209', '{"amount":750000,"customer":"华北电力集团"}', @admin, '2026-01-10 11:00:00');

-- ========== PWR-2026-210 某电力调度数据网建设项目 [direct-ship / outbound] ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('b2010210-0000-4000-8000-000000000210', 'CON-PWR-210', '某电力调度数据网建设项目供货合同', 'sales', 'execution', 'project', 'PRJ26061900d2', 'c1000001-0000-0000-0000-000000000210', 'customer', 'd1000001-0000-0000-0000-000000000003', '南方电网股份有限公司', 'PRJ26061900d2', 560000.00, 'CNY', 'executing', '2026-01-10', '2026-02-01', '2026-12-31', @admin, NOW(3));
INSERT INTO sales_orders (id, sales_order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('b2020210-0000-4000-8000-000000000210', 'SO-PWR-210', 'd1000001-0000-0000-0000-000000000003', 'PRJ26061900d2', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', 'confirmed', 560000.00, 'CNY', 'PWR-2026-210销售订单', @admin, NOW(3));
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('b2030210-0000-4000-8000-000000000210', 'b2020210-0000-4000-8000-000000000210', @product, 1, 560000.00, 560000.00);
INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('b2040210-0000-4000-8000-000000000210', 'PO-PWR-210', @sup2, 'PRJ26061900d2', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', 'received', '2026-02-01', '2026-02-28', 196000.00, 'CNY', '电力调度数据网设备元器件采购', @admin, NOW(3));
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no)
VALUES ('b2050210-0000-4000-8000-000000000210', 'b2040210-0000-4000-8000-000000000210', @mat_pcb, 1, 196000.00, 196000.00, 'LOT-PWR-2026-210-001');
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, project_id, batch_id, correlation_id, result, defect_count, inspector_id, inspection_date, is_report_generated, report_url, pdf_report_url, remark, created_at)
VALUES ('b2070210-0000-4000-8000-000000000210', 'QI-PWR-210-IQC', 'IQC', 'purchase_order', 'b2040210-0000-4000-8000-000000000210', 'PRJ26061900d2', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', 'pass', 0, @admin, '2026-02-15 10:00:00', 1, '/reports/QI-PWR-210-IQC.html', '/reports/QI-PWR-210-IQC.pdf', '来料检验合格', NOW(3));
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, source_type, source_id, reference_no, created_by, created_at)
VALUES ('b2810210-0000-4000-8000-000000000210', 'IT-PWR-210-IN', @mat_pcb, @wh_raw, 'LOT-PWR-2026-210-001', 'receipt', 1, 'purchase_order', 'b2040210-0000-4000-8000-000000000210', 'PO-PWR-210', @admin, '2026-02-15 14:00:00');
INSERT INTO outbound_orders (id, outbound_order_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('b2090210-0000-4000-8000-000000000210', 'OUT-PWR-210', 'PRJ26061900d2', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', @mat_pcb, @wh_fg, 1, 'LOT-PWR-2026-210-001', 'draft', '电力调度数据网设备成品出库', @admin, NOW(3));
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, project_id, batch_id, correlation_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at)
VALUES ('b2130210-0000-4000-8000-000000000210', 'INV-PWR-210', 'sales', 'sales_order', 'b2020210-0000-4000-8000-000000000210', 'PRJ26061900d2', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', 'd1000001-0000-0000-0000-000000000003', 560000.00, 72800.00, 'CNY', 'draft', '2026-04-26', '2026-05-26', @admin, NOW(3));
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at) VALUES
('b2910210-0000-4000-8000-000000000210', 'b2910210-0000-4000-8000-000000000210', 'project_created', 'project', 'PRJ26061900d2', 'c1000001-0000-0000-0000-000000000210', '{"code":"PWR-2026-210","flow_line":"direct-ship","name":"某电力调度数据网建设项目"}', @admin, '2026-01-05 09:00:00'),
('b2920210-0000-4000-8000-000000000210', 'b2920210-0000-4000-8000-000000000210', 'stage_advanced', 'goods_batch', 'BAT26061900d2', 'c1000001-0000-0000-0000-000000000210', '{"lot_no":"LOT-PWR-2026-210-001","stage":"outbound","status":"executing"}', @admin, '2026-03-01 10:00:00'),
('b2930210-0000-4000-8000-000000000210', 'b2930210-0000-4000-8000-000000000210', 'contract_signed', 'contract', 'b2010210-0000-4000-8000-000000000210', 'c1000001-0000-0000-0000-000000000210', '{"amount":560000,"customer":"南方电网股份有限公司"}', @admin, '2026-01-10 11:00:00');

-- VS 基线验证统计
SELECT 'VS专项-合同' AS metric, COUNT(*) AS cnt FROM contracts WHERE contract_no LIKE 'CON-PWR-20%'
UNION ALL SELECT 'VS专项-采购单', COUNT(*) FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-20%'
UNION ALL SELECT 'VS专项-生产单', COUNT(*) FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-20%'
UNION ALL SELECT 'VS专项-质检单', COUNT(*) FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-20%'
UNION ALL SELECT 'VS专项-出库单', COUNT(*) FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-20%'
UNION ALL SELECT 'VS专项-发货单', COUNT(*) FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-20%'
UNION ALL SELECT 'VS专项-现场单', COUNT(*) FROM field_documents WHERE field_doc_no LIKE '%-PWR-20%'
UNION ALL SELECT 'VS专项-发票', COUNT(*) FROM invoices WHERE invoice_no LIKE 'INV-PWR-20%';

SELECT 'VS视频监控专项联调数据导入完成' AS message, 10 AS projects, 'PWR-2026-201~210' AS baseline;
