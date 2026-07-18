-- ============================================================
-- 10 项目全链路补全脚本（test_data_10_projects_complete.sql 续集）
-- 文件：complete_10_projects_chain.sql
-- 用途：补齐 PROJ-2024-001 ~ PROJ-2024-010 缺失的环节和记录表
-- 风格：使用 INSERT ... ON DUPLICATE KEY UPDATE 模式，幂等可重跑
-- 依赖：必须先执行 test_data_10_projects_complete.sql 加载基础 10 项目骨架
-- 覆盖：质量检验IQC/FQC、出库、物流轨迹、签收、4联单、发票/付款、
--       追溯事件、批次谱系、审批记录、文档附件
-- ============================================================

SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @product_id = '20000000-0000-0000-0000-000000000001';
SET @wh_raw = '30000000-0000-0000-0000-000000000001';
SET @wh_wip = '30000000-0000-0000-0000-000000000002';
SET @wh_fg = '30000000-0000-0000-0000-000000000003';
SET @now = NOW();

-- 客户
SET @cust_bj = '550e8400-e29b-41d4-a716-446655440014';
SET @cust_gz = '550e8400-e29b-41d4-a716-446655440015';

-- 物料
SET @mat_pcb = '10000000-0000-0000-0000-000000000004';
SET @mat_housing = '10000000-0000-0000-0000-000000000005';
SET @mat_pwr = '10000000-0000-0000-0000-000000000006';
SET @mat_sensor = '10000000-0000-0000-0000-000000000007';
SET @mat_cable = '10000000-0000-0000-0000-000000000008';
SET @mat_fg = '10000000-0000-0000-0000-000000000010';

-- ============================================================
-- 项目1：PROJ-2024-001（智能控制器生产项目）
-- 现状：缺 出库流水、付款、现场4联、批次谱系
-- 目标：补全到 delivery-receipt 全部完成
-- ============================================================
SET @P1_ID = 'a1000000-0000-0000-0000-000000000001';
SET @P1_BATCH = 'a1000000-0000-0000-0000-000000000011';
SET @P1_CORR = 'a1000000-0000-0000-0000-000000000021';

-- 1.1 关联补全（id 不变，仅补 project_id/batch_id）
UPDATE sales_orders SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='SO-2024-001' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='PO-2024-001' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='SUP-2024-001' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id IN ('QI-2024-001','QI-2024-002') AND (project_id IS NULL OR project_id='');
UPDATE outbound_orders SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='OO-2024-001' AND (project_id IS NULL OR project_id='');
UPDATE shipments SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='SHIP-2024-001' AND (project_id IS NULL OR project_id='');
UPDATE invoices SET project_id=@P1_ID, batch_id=@P1_BATCH WHERE id='INV-2024-001' AND (project_id IS NULL OR project_id='');

-- 1.2 补全库存流水（已存在 2 条，补 1 条）
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-001-3', 'IT-2024-001-3', @product_id, @wh_fg, 'BATCH-2024-001', 'in', 85, 0, 85, 'production_order', 'PO-2024-001', 'PO-2024-001', @admin_user_id, '2024-04-15 16:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 1.3 付款（INV-2024-001 部分回款）
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-003', 'PAY-2024-003', 'INV-2024-001', 500000.00, 'bank_transfer', '2024-05-20 14:00:00', '智能控制器项目全额回款', @admin_user_id, '2024-05-20 14:00:00')
ON DUPLICATE KEY UPDATE amount=VALUES(amount);

-- 1.4 现场4联单
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-001-DR', 'delivery_receipt', 'DR-2024-001', @P1_ID, @P1_BATCH, @P1_CORR, 'confirmed',
 JSON_OBJECT('signer','王经理','sign_date','2024-04-25','items','智能控制器85台','carrier','SF Express','quality_status','合格'),
 '智能控制器现场签收单', @admin_user_id, '2024-04-25 11:00:00', '2024-04-25 11:00:00'),
('FD-2024-001-INS', 'installation', 'INS-2024-001', @P1_ID, @P1_BATCH, @P1_CORR, 'in_progress',
 JSON_OBJECT('install_date','2024-04-28','installer','李工','content','智能控制器安装调试中','equipment_count',85),
 '智能控制器安装调试单', @admin_user_id, '2024-04-28 09:00:00', '2024-04-28 09:00:00'),
('FD-2024-001-ACC', 'acceptance', 'ACC-2024-001', @P1_ID, @P1_BATCH, @P1_CORR, 'draft',
 JSON_OBJECT('acceptance_date','2024-05-15','acceptance_type','初步验收','total_items',20,'pass_items',18),
 '智能控制器验收报告', @admin_user_id, '2024-05-10 09:00:00', '2024-05-10 09:00:00'),
('FD-2024-001-AST', 'asset', 'AST-2024-001', @P1_ID, @P1_BATCH, @P1_CORR, 'active',
 JSON_OBJECT('asset_code','ZC-BJ-20240520-001','use_life',10,'depreciation','直线法','original_value',500000),
 '智能控制器资产登记', @admin_user_id, '2024-05-20 09:00:00', '2024-05-20 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status), ext_data=VALUES(ext_data);

-- 1.5 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-001-6', 'EVT-2024-001-6', 'production_completed', 'production_order', 'PO-2024-001', @P1_CORR, JSON_OBJECT('order_no','PRD-2024-001','actual_qty',85), @admin_user_id, '2024-04-15 16:00:00'),
('TE-2024-001-7', 'EVT-2024-001-7', 'outbound_confirmed', 'outbound_order', 'OO-2024-001', @P1_CORR, JSON_OBJECT('qty',85), @admin_user_id, '2024-04-20 09:00:00'),
('TE-2024-001-8', 'EVT-2024-001-8', 'field_delivery_receipt', 'field_document', 'FD-2024-001-DR', @P1_CORR, JSON_OBJECT('signer','王经理'), @admin_user_id, '2024-04-25 11:00:00'),
('TE-2024-001-9', 'EVT-2024-001-9', 'field_installation_started', 'field_document', 'FD-2024-001-INS', @P1_CORR, JSON_OBJECT('installer','李工'), @admin_user_id, '2024-04-28 09:00:00'),
('TE-2024-001-10', 'EVT-2024-001-10', 'invoice_paid', 'invoice', 'INV-2024-001', @P1_CORR, JSON_OBJECT('amount',500000,'method','bank_transfer'), @admin_user_id, '2024-05-20 14:00:00'),
('TE-2024-001-11', 'EVT-2024-001-11', 'field_asset_registered', 'field_document', 'FD-2024-001-AST', @P1_CORR, JSON_OBJECT('asset_code','ZC-BJ-20240520-001'), @admin_user_id, '2024-05-20 09:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 1.6 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-001-A', 'create', JSON_ARRAY(@P1_BATCH), @P1_BATCH, @P1_ID, @P1_BATCH, NULL, JSON_ARRAY(@P1_BATCH), 'procurement', 100, @admin_user_id, '管理员', NULL, '批次创建', @admin_user_id, '2024-01-10 09:30:00'),
('BLE-2024-001-B', 'split', JSON_ARRAY(@P1_BATCH), @P1_BATCH, @P1_ID, @P1_BATCH, @P1_BATCH, JSON_ARRAY(@P1_BATCH), 'production', 85, @admin_user_id, '管理员', NULL, '生产领料拆分', @admin_user_id, '2024-03-01 08:00:00'),
('BLE-2024-001-C', 'merge', JSON_ARRAY(@P1_BATCH), @P1_BATCH, @P1_ID, @P1_BATCH, @P1_BATCH, JSON_ARRAY(@P1_BATCH), 'outbound', 85, @admin_user_id, '管理员', NULL, '成品入库合并', @admin_user_id, '2024-04-15 16:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 1.7 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-001-A', 'shipment', 'SHIP-2024-001', 'deliver', 'shipped', 'delivered', @admin_user_id, '已送达客户', '2024-04-25 10:30:00'),
('APR-2024-001-B', 'production', 'PO-2024-001', 'complete', 'in_production', 'completed', @admin_user_id, '生产完工', '2024-04-15 16:00:00'),
('APR-2024-001-C', 'invoice', 'INV-2024-001', 'pay', 'issued', 'paid', @admin_user_id, '已收款', '2024-05-20 14:00:00'),
('APR-2024-001-D', 'field_document', 'FD-2024-001-ACC', 'submit', 'draft', 'pending', @admin_user_id, '验收报告提交', '2024-05-10 09:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目2：PROJ-2024-002（工业传感器终端项目）
-- 现状：缺 库存流水、付款、签收后现场单据、批次谱系
-- 目标：补全到 assets 全部完成
-- ============================================================
SET @P2_ID = 'a2000000-0000-0000-0000-000000000002';
SET @P2_BATCH = 'a2000000-0000-0000-0000-000000000012';
SET @P2_CORR = 'a2000000-0000-0000-0000-000000000022';

-- 2.1 关联补全
UPDATE sales_orders SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='SO-2024-002' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='PO-2024-002' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='SUP-2024-002' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id IN ('QI-2024-003','QI-2024-004') AND (project_id IS NULL OR project_id='');
UPDATE outbound_orders SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='OO-2024-002' AND (project_id IS NULL OR project_id='');
UPDATE shipments SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='SHIP-2024-002' AND (project_id IS NULL OR project_id='');
UPDATE invoices SET project_id=@P2_ID, batch_id=@P2_BATCH WHERE id='INV-2024-002' AND (project_id IS NULL OR project_id='');

-- 2.2 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-002-1', 'IT-2024-002-1', @mat_sensor, @wh_raw, 'BATCH-2024-002', 'in', 100, 0, 100, 'purchase_order', 'SUP-2024-002', 'PO-2024-002', @admin_user_id, '2024-03-15 14:00:00'),
('IT-2024-002-2', 'IT-2024-002-2', @mat_fg, @wh_fg, 'BATCH-2024-002', 'in', 200, 0, 200, 'production_order', 'PO-2024-002', 'PO-2024-002', @admin_user_id, '2024-04-01 17:00:00'),
('IT-2024-002-3', 'IT-2024-002-3', @mat_fg, @wh_fg, 'BATCH-2024-002', 'out', 200, 200, 0, 'outbound_order', 'OO-2024-002', 'OUT-2024-002', @admin_user_id, '2024-04-05 09:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 2.3 付款
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES
('PAY-2024-004', 'PAY-2024-004', 'INV-2024-002', 800000.00, 'bank_transfer', '2024-05-15 10:00:00', '传感器终端项目全额回款', @admin_user_id, '2024-05-15 10:00:00')
ON DUPLICATE KEY UPDATE amount=VALUES(amount);

-- 2.4 现场4联（全部完成）
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-002-DR', 'delivery_receipt', 'DR-2024-002', @P2_ID, @P2_BATCH, @P2_CORR, 'confirmed',
 JSON_OBJECT('signer','李经理','sign_date','2024-04-09','items','传感器终端200台','carrier','DHL','quality_status','合格'),
 '传感器终端现场签收单', @admin_user_id, '2024-04-09 15:00:00', '2024-04-09 15:00:00'),
('FD-2024-002-INS', 'installation', 'INS-2024-002', @P2_ID, @P2_BATCH, @P2_CORR, 'completed',
 JSON_OBJECT('install_date','2024-04-12','installer','王工','content','传感器终端安装调试完成','equipment_count',200),
 '传感器终端安装调试单', @admin_user_id, '2024-04-12 09:00:00', '2024-04-15 17:00:00'),
('FD-2024-002-ACC', 'acceptance', 'ACC-2024-002', @P2_ID, @P2_BATCH, @P2_CORR, 'passed',
 JSON_OBJECT('acceptance_date','2024-04-25','acceptance_type','竣工验收','total_items',25,'pass_items',25,'acceptance_score',98),
 '传感器终端验收报告', @admin_user_id, '2024-04-25 09:00:00', '2024-04-25 17:00:00'),
('FD-2024-002-AST', 'asset', 'AST-2024-002', @P2_ID, @P2_BATCH, @P2_CORR, 'active',
 JSON_OBJECT('asset_code','ZC-GZ-20240515-001','use_life',8,'depreciation','直线法','original_value',800000),
 '传感器终端资产登记', @admin_user_id, '2024-05-15 09:00:00', '2024-05-15 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 2.5 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-002-4', 'EVT-2024-002-4', 'field_delivery_receipt', 'field_document', 'FD-2024-002-DR', @P2_CORR, JSON_OBJECT('signer','李经理'), @admin_user_id, '2024-04-09 15:00:00'),
('TE-2024-002-5', 'EVT-2024-002-5', 'field_installation_completed', 'field_document', 'FD-2024-002-INS', @P2_CORR, JSON_OBJECT('installer','王工'), @admin_user_id, '2024-04-15 17:00:00'),
('TE-2024-002-6', 'EVT-2024-002-6', 'field_acceptance_passed', 'field_document', 'FD-2024-002-ACC', @P2_CORR, JSON_OBJECT('score',98), @admin_user_id, '2024-04-25 17:00:00'),
('TE-2024-002-7', 'EVT-2024-002-7', 'invoice_paid', 'invoice', 'INV-2024-002', @P2_CORR, JSON_OBJECT('amount',800000), @admin_user_id, '2024-05-15 10:00:00'),
('TE-2024-002-8', 'EVT-2024-002-8', 'field_asset_registered', 'field_document', 'FD-2024-002-AST', @P2_CORR, JSON_OBJECT('asset_code','ZC-GZ-20240515-001'), @admin_user_id, '2024-05-15 09:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 2.6 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-002-A', 'create', JSON_ARRAY(@P2_BATCH), @P2_BATCH, @P2_ID, @P2_BATCH, NULL, JSON_ARRAY(@P2_BATCH), 'procurement', 200, @admin_user_id, '管理员', NULL, '批次创建', @admin_user_id, '2024-01-25 09:30:00'),
('BLE-2024-002-B', 'split', JSON_ARRAY(@P2_BATCH), @P2_BATCH, @P2_ID, @P2_BATCH, @P2_BATCH, JSON_ARRAY(@P2_BATCH), 'production', 200, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-02-20 08:00:00'),
('BLE-2024-002-C', 'merge', JSON_ARRAY(@P2_BATCH), @P2_BATCH, @P2_ID, @P2_BATCH, @P2_BATCH, JSON_ARRAY(@P2_BATCH), 'outbound', 200, @admin_user_id, '管理员', NULL, '成品入库合并', @admin_user_id, '2024-04-01 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 2.7 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-002-A', 'field_document', 'FD-2024-002-INS', 'complete', 'in_progress', 'completed', @admin_user_id, '安装调试完工', '2024-04-15 17:00:00'),
('APR-2024-002-B', 'field_document', 'FD-2024-002-ACC', 'pass', 'pending', 'passed', @admin_user_id, '验收通过', '2024-04-25 17:00:00'),
('APR-2024-002-C', 'invoice', 'INV-2024-002', 'pay', 'issued', 'paid', @admin_user_id, '已收款', '2024-05-15 10:00:00'),
('APR-2024-002-D', 'field_document', 'FD-2024-002-AST', 'register', 'pending', 'active', @admin_user_id, '资产登记', '2024-05-15 09:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目3：PROJ-2024-003（智能控制器升级项目）—— procurement 阶段
-- 现状：缺 IQC、库存流水、批次谱系、现场预留
-- 目标：补全 IQC，阶段保持 procurement
-- ============================================================
SET @P3_ID = 'a3000000-0000-0000-0000-000000000003';
SET @P3_BATCH = 'a3000000-0000-0000-0000-000000000013';
SET @P3_CORR = 'a3000000-0000-0000-0000-000000000023';

-- 3.1 关联
UPDATE sales_orders SET project_id=@P3_ID, batch_id=@P3_BATCH WHERE id='SO-2024-003' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P3_ID, batch_id=@P3_BATCH WHERE id='PO-2024-003' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P3_ID, batch_id=@P3_BATCH WHERE id='SUP-2024-003' AND (project_id IS NULL OR project_id='');

-- 3.2 IQC 来料检验
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-005', 'QI-2024-005', 'incoming', 'purchase_order', 'SUP-2024-003', @P3_CORR, @P3_ID, @P3_BATCH, 'passed', 1, @admin_user_id, '2024-04-20 10:00:00', 1, '/reports/QI-2024-005.pdf', '来料检验通过，1项轻微瑕疵', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 3.3 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-003-1', 'IT-2024-003-1', @mat_housing, @wh_raw, 'BATCH-2024-003', 'in', 50, 0, 50, 'purchase_order', 'SUP-2024-003', 'PO-2024-003', @admin_user_id, '2024-04-20 11:00:00'),
('IT-2024-003-2', 'IT-2024-003-2', @mat_pcb, @wh_raw, 'BATCH-2024-003', 'in', 40, 0, 40, 'purchase_order', 'SUP-2024-003', 'PO-2024-003', @admin_user_id, '2024-04-20 11:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 3.4 现场4联（全部 draft 预留）
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-003-DR', 'delivery_receipt', 'DR-2024-003', @P3_ID, @P3_BATCH, @P3_CORR, 'draft',
 JSON_OBJECT('items','智能控制器升级版50台','note','待出库后填签收信息'),
 '预留签收单', @admin_user_id, @now, @now),
('FD-2024-003-INS', 'installation', 'INS-2024-003', @P3_ID, @P3_BATCH, @P3_CORR, 'draft',
 JSON_OBJECT('content','升级版设备安装','note','待出库后填安装信息'),
 '预留安装单', @admin_user_id, @now, @now),
('FD-2024-003-ACC', 'acceptance', 'ACC-2024-003', @P3_ID, @P3_BATCH, @P3_CORR, 'draft',
 JSON_OBJECT('note','升级版待验收'),
 '预留验收单', @admin_user_id, @now, @now),
('FD-2024-003-AST', 'asset', 'AST-2024-003', @P3_ID, @P3_BATCH, @P3_CORR, 'draft',
 JSON_OBJECT('note','升级版待登记资产'),
 '预留资产单', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 3.5 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-003-3', 'EVT-2024-003-3', 'purchase_received', 'purchase_order', 'SUP-2024-003', @P3_CORR, JSON_OBJECT('order_no','PO-2024-003','status','已入库'), @admin_user_id, '2024-04-20 11:00:00'),
('TE-2024-003-4', 'EVT-2024-003-4', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-005', @P3_CORR, JSON_OBJECT('type','IQC','result','passed'), @admin_user_id, '2024-04-20 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 3.6 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-003-A', 'create', JSON_ARRAY(@P3_BATCH), @P3_BATCH, @P3_ID, @P3_BATCH, NULL, JSON_ARRAY(@P3_BATCH), 'procurement', 50, @admin_user_id, '管理员', NULL, '升级版批次创建', @admin_user_id, '2024-02-25 09:30:00'),
('BLE-2024-003-B', 'split', JSON_ARRAY(@P3_BATCH), @P3_BATCH, @P3_ID, @P3_BATCH, @P3_BATCH, JSON_ARRAY(@P3_BATCH), 'procurement', 90, @admin_user_id, '管理员', NULL, '采购入库拆分', @admin_user_id, '2024-04-20 11:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 3.7 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-003-A', 'purchase_order', 'SUP-2024-003', 'receive', 'approved', 'received', @admin_user_id, '采购入库', '2024-04-20 11:00:00'),
('APR-2024-003-B', 'quality_inspection', 'QI-2024-005', 'inspect', 'pending', 'passed', @admin_user_id, '来料检验', '2024-04-20 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目4：PROJ-2024-004（工业物联网平台项目）
-- 现状：缺 物流轨迹、签收、库存出库流水、付款、现场4联、发票
-- 目标：补全到 delivery-receipt
-- ============================================================
SET @P4_ID = 'a4000000-0000-0000-0000-000000000004';
SET @P4_BATCH = 'a4000000-0000-0000-0000-000000000014';
SET @P4_CORR = 'a4000000-0000-0000-0000-000000000024';

-- 4.1 关联
UPDATE sales_orders SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id='SO-2024-004' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id='PO-2024-004' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id='SUP-2024-004' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id IN ('QI-2024-006','QI-2024-007') AND (project_id IS NULL OR project_id='');
UPDATE outbound_orders SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id='OO-2024-003' AND (project_id IS NULL OR project_id='');
UPDATE shipments SET project_id=@P4_ID, batch_id=@P4_BATCH WHERE id='SHIP-2024-003' AND (project_id IS NULL OR project_id='');

-- 4.2 发票
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-005', 'INV-2024-005', 'sales', 'sales_order', 'SO-2024-004', @P4_CORR, @P4_ID, @P4_BATCH, @cust_gz, 1200000.00, 156000.00, 'CNY', 'issued', '2024-05-05', '2024-06-04', @admin_user_id, '2024-05-05 10:00:00', '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE total_amount=VALUES(total_amount);

-- 4.3 物流轨迹补全
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-003-1', 'SHIP-2024-003', 'picked_up', '广州仓库', '已揽收', '2024-04-28 11:00:00'),
('ST-2024-003-2', 'SHIP-2024-003', 'in_transit', '广州转运中心', '运输中', '2024-04-29 14:00:00'),
('ST-2024-003-3', 'SHIP-2024-003', 'in_transit', '武汉转运中心', '继续运输', '2024-04-30 09:00:00'),
('ST-2024-003-4', 'SHIP-2024-003', 'delivered', '客户现场', '已送达', '2024-05-02 15:00:00')
ON DUPLICATE KEY UPDATE tracked_at=VALUES(tracked_at);

UPDATE shipments SET actual_arrival='2024-05-02 15:00:00', status='delivered' WHERE id='SHIP-2024-003';

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-003', 'SHIP-2024-003', '陈经理', '2024-05-02 15:00:00', '货物完好签收', '2024-05-02 15:00:00')
ON DUPLICATE KEY UPDATE signed_at=VALUES(signed_at);

-- 4.4 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-004-1', 'IT-2024-004-1', @mat_fg, @wh_fg, 'BATCH-2024-004', 'in', 120, 0, 120, 'production_order', 'PO-2024-004', 'PO-2024-004', @admin_user_id, '2024-04-25 16:00:00'),
('IT-2024-004-2', 'IT-2024-004-2', @mat_fg, @wh_fg, 'BATCH-2024-004', 'out', 120, 120, 0, 'outbound_order', 'OO-2024-003', 'OUT-2024-003', @admin_user_id, '2024-04-28 10:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 4.5 现场4联
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-004-DR', 'delivery_receipt', 'DR-2024-004', @P4_ID, @P4_BATCH, @P4_CORR, 'confirmed',
 JSON_OBJECT('signer','陈经理','sign_date','2024-05-02','items','IoT平台终端120台','carrier','SF Express'),
 'IoT平台现场签收单', @admin_user_id, '2024-05-02 15:30:00', '2024-05-02 15:30:00'),
('FD-2024-004-INS', 'installation', 'INS-2024-004', @P4_ID, @P4_BATCH, @P4_CORR, 'in_progress',
 JSON_OBJECT('install_date','2024-05-05','installer','张工','content','IoT平台安装调试中'),
 'IoT平台安装调试单', @admin_user_id, '2024-05-05 09:00:00', '2024-05-05 09:00:00'),
('FD-2024-004-ACC', 'acceptance', 'ACC-2024-004', @P4_ID, @P4_BATCH, @P4_CORR, 'draft',
 JSON_OBJECT('note','IoT平台待验收'),
 'IoT平台验收报告', @admin_user_id, @now, @now),
('FD-2024-004-AST', 'asset', 'AST-2024-004', @P4_ID, @P4_BATCH, @P4_CORR, 'draft',
 JSON_OBJECT('note','IoT平台待登记资产'),
 'IoT平台资产登记', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 4.6 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-004-3', 'EVT-2024-004-3', 'production_completed', 'production_order', 'PO-2024-004', @P4_CORR, JSON_OBJECT('order_no','PRD-2024-004','actual_qty',120), @admin_user_id, '2024-04-25 16:00:00'),
('TE-2024-004-4', 'EVT-2024-004-4', 'outbound_confirmed', 'outbound_order', 'OO-2024-003', @P4_CORR, JSON_OBJECT('qty',120), @admin_user_id, '2024-04-28 10:00:00'),
('TE-2024-004-5', 'EVT-2024-004-5', 'shipment_delivered', 'shipment', 'SHIP-2024-003', @P4_CORR, JSON_OBJECT('carrier','SF Express'), @admin_user_id, '2024-05-02 15:00:00'),
('TE-2024-004-6', 'EVT-2024-004-6', 'field_delivery_receipt', 'field_document', 'FD-2024-004-DR', @P4_CORR, JSON_OBJECT('signer','陈经理'), @admin_user_id, '2024-05-02 15:30:00'),
('TE-2024-004-7', 'EVT-2024-004-7', 'invoice_issued', 'invoice', 'INV-2024-005', @P4_CORR, JSON_OBJECT('amount',1200000), @admin_user_id, '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 4.7 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-004-A', 'create', JSON_ARRAY(@P4_BATCH), @P4_BATCH, @P4_ID, @P4_BATCH, NULL, JSON_ARRAY(@P4_BATCH), 'procurement', 150, @admin_user_id, '管理员', NULL, 'IoT批次创建', @admin_user_id, '2024-01-15 09:30:00'),
('BLE-2024-004-B', 'split', JSON_ARRAY(@P4_BATCH), @P4_BATCH, @P4_ID, @P4_BATCH, @P4_BATCH, JSON_ARRAY(@P4_BATCH), 'production', 120, @admin_user_id, '管理员', NULL, '生产领料拆分', @admin_user_id, '2024-03-15 08:00:00'),
('BLE-2024-004-C', 'merge', JSON_ARRAY(@P4_BATCH), @P4_BATCH, @P4_ID, @P4_BATCH, @P4_BATCH, JSON_ARRAY(@P4_BATCH), 'outbound', 120, @admin_user_id, '管理员', NULL, '成品入库合并', @admin_user_id, '2024-04-25 16:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 4.8 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-004-A', 'production', 'PO-2024-004', 'complete', 'in_production', 'completed', @admin_user_id, '生产完工', '2024-04-25 16:00:00'),
('APR-2024-004-B', 'shipment', 'SHIP-2024-003', 'deliver', 'in_transit', 'delivered', @admin_user_id, '已送达', '2024-05-02 15:00:00'),
('APR-2024-004-C', 'invoice', 'INV-2024-005', 'issue', 'draft', 'issued', @admin_user_id, '开票', '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目5：PROJ-2024-005（电源模块项目）—— 全部完成
-- 现状：缺 IQC、库存流水、现场4联、批次谱系、追溯事件补全
-- 目标：补全到 assets
-- ============================================================
SET @P5_ID = 'a5000000-0000-0000-0000-000000000005';
SET @P5_BATCH = 'a5000000-0000-0000-0000-000000000015';
SET @P5_CORR = 'a5000000-0000-0000-0000-000000000025';

-- 5.1 关联
UPDATE sales_orders SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='SO-2024-005' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='PO-2024-005' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='SUP-2024-005' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='QI-2024-008' AND (project_id IS NULL OR project_id='');
UPDATE outbound_orders SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='OO-2024-004' AND (project_id IS NULL OR project_id='');
UPDATE shipments SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='SHIP-2024-004' AND (project_id IS NULL OR project_id='');
UPDATE invoices SET project_id=@P5_ID, batch_id=@P5_BATCH WHERE id='INV-2024-003' AND (project_id IS NULL OR project_id='');

-- 5.2 IQC
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-012', 'QI-2024-012', 'incoming', 'purchase_order', 'SUP-2024-005', @P5_CORR, @P5_ID, @P5_BATCH, 'passed', 0, @admin_user_id, '2024-02-20 10:00:00', 1, '/reports/QI-2024-012.pdf', '电源模块元器件来料检验合格', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 5.3 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-005-1', 'IT-2024-005-1', @mat_pcb, @wh_raw, 'BATCH-2024-005', 'in', 150, 0, 150, 'purchase_order', 'SUP-2024-005', 'PO-2024-005', @admin_user_id, '2024-02-20 11:00:00'),
('IT-2024-005-2', 'IT-2024-005-2', @mat_fg, @wh_fg, 'BATCH-2024-005', 'in', 300, 0, 300, 'production_order', 'PO-2024-005', 'PO-2024-005', @admin_user_id, '2024-03-15 17:00:00'),
('IT-2024-005-3', 'IT-2024-005-3', @mat_fg, @wh_fg, 'BATCH-2024-005', 'out', 300, 300, 0, 'outbound_order', 'OO-2024-004', 'OUT-2024-004', @admin_user_id, '2024-03-20 08:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 5.4 现场4联（全部完成）
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-005-DR', 'delivery_receipt', 'DR-2024-005', @P5_ID, @P5_BATCH, @P5_CORR, 'confirmed',
 JSON_OBJECT('signer','赵经理','sign_date','2024-03-24','items','电源模块300台','carrier','DHL'),
 '电源模块现场签收单', @admin_user_id, '2024-03-24 15:30:00', '2024-03-24 15:30:00'),
('FD-2024-005-INS', 'installation', 'INS-2024-005', @P5_ID, @P5_BATCH, @P5_CORR, 'completed',
 JSON_OBJECT('install_date','2024-03-28','installer','王工','content','电源模块安装完成','equipment_count',300),
 '电源模块安装单', @admin_user_id, '2024-03-28 09:00:00', '2024-04-05 17:00:00'),
('FD-2024-005-ACC', 'acceptance', 'ACC-2024-005', @P5_ID, @P5_BATCH, @P5_CORR, 'passed',
 JSON_OBJECT('acceptance_date','2024-04-10','acceptance_type','竣工验收','total_items',30,'pass_items',30,'score',99),
 '电源模块验收报告', @admin_user_id, '2024-04-10 09:00:00', '2024-04-10 17:00:00'),
('FD-2024-005-AST', 'asset', 'AST-2024-005', @P5_ID, @P5_BATCH, @P5_CORR, 'active',
 JSON_OBJECT('asset_code','ZC-BJ-20240415-001','use_life',10,'depreciation','直线法','original_value',900000),
 '电源模块资产登记', @admin_user_id, '2024-04-15 09:00:00', '2024-04-15 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 5.5 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-005-3', 'EVT-2024-005-3', 'purchase_received', 'purchase_order', 'SUP-2024-005', @P5_CORR, JSON_OBJECT('status','已入库'), @admin_user_id, '2024-02-20 11:00:00'),
('TE-2024-005-4', 'EVT-2024-005-4', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-012', @P5_CORR, JSON_OBJECT('type','IQC','result','passed'), @admin_user_id, '2024-02-20 10:00:00'),
('TE-2024-005-5', 'EVT-2024-005-5', 'field_delivery_receipt', 'field_document', 'FD-2024-005-DR', @P5_CORR, JSON_OBJECT('signer','赵经理'), @admin_user_id, '2024-03-24 15:30:00'),
('TE-2024-005-6', 'EVT-2024-005-6', 'field_installation_completed', 'field_document', 'FD-2024-005-INS', @P5_CORR, JSON_OBJECT('installer','王工'), @admin_user_id, '2024-04-05 17:00:00'),
('TE-2024-005-7', 'EVT-2024-005-7', 'field_acceptance_passed', 'field_document', 'FD-2024-005-ACC', @P5_CORR, JSON_OBJECT('score',99), @admin_user_id, '2024-04-10 17:00:00'),
('TE-2024-005-8', 'EVT-2024-005-8', 'field_asset_registered', 'field_document', 'FD-2024-005-AST', @P5_CORR, JSON_OBJECT('asset_code','ZC-BJ-20240415-001'), @admin_user_id, '2024-04-15 09:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 5.6 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-005-A', 'create', JSON_ARRAY(@P5_BATCH), @P5_BATCH, @P5_ID, @P5_BATCH, NULL, JSON_ARRAY(@P5_BATCH), 'procurement', 300, @admin_user_id, '管理员', NULL, '电源模块批次创建', @admin_user_id, '2024-01-10 09:30:00'),
('BLE-2024-005-B', 'split', JSON_ARRAY(@P5_BATCH), @P5_BATCH, @P5_ID, @P5_BATCH, @P5_BATCH, JSON_ARRAY(@P5_BATCH), 'production', 300, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-01-28 08:00:00'),
('BLE-2024-005-C', 'merge', JSON_ARRAY(@P5_BATCH), @P5_BATCH, @P5_ID, @P5_BATCH, @P5_BATCH, JSON_ARRAY(@P5_BATCH), 'outbound', 300, @admin_user_id, '管理员', NULL, '成品合并', @admin_user_id, '2024-03-15 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 5.7 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-005-A', 'purchase_order', 'SUP-2024-005', 'receive', 'approved', 'received', @admin_user_id, '采购入库', '2024-02-20 11:00:00'),
('APR-2024-005-B', 'field_document', 'FD-2024-005-ACC', 'pass', 'pending', 'passed', @admin_user_id, '验收通过', '2024-04-10 17:00:00'),
('APR-2024-005-C', 'field_document', 'FD-2024-005-AST', 'register', 'pending', 'active', @admin_user_id, '资产登记', '2024-04-15 09:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目6：PROJ-2024-006（传感器网络系统）—— qc 阶段
-- 现状：缺 生产报工、出库/发货/签收/现场4联、库存流水、发票
-- 目标：补全到 delivery-receipt
-- ============================================================
SET @P6_ID = 'a6000000-0000-0000-0000-000000000006';
SET @P6_BATCH = 'a6000000-0000-0000-0000-000000000016';
SET @P6_CORR = 'a6000000-0000-0000-0000-000000000026';

-- 6.1 关联
UPDATE sales_orders SET project_id=@P6_ID, batch_id=@P6_BATCH WHERE id='SO-2024-006' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P6_ID, batch_id=@P6_BATCH WHERE id='PO-2024-006' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P6_ID, batch_id=@P6_BATCH WHERE id='SUP-2024-006' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P6_ID, batch_id=@P6_BATCH WHERE id IN ('QI-2024-009','QI-2024-010') AND (project_id IS NULL OR project_id='');

-- 6.2 补充生产报工
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-006-1', 'PO-2024-006', 1, 30, '第一阶段装配', @admin_user_id, '2024-03-20 17:00:00'),
('WR-2024-006-2', 'PO-2024-006', 2, 30, '第二阶段装配', @admin_user_id, '2024-04-05 17:00:00'),
('WR-2024-006-3', 'PO-2024-006', 3, 20, '第三阶段装配+调试', @admin_user_id, '2024-04-20 17:00:00')
ON DUPLICATE KEY UPDATE reported_at=VALUES(reported_at);

-- 6.3 出库单
INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at, updated_at)
VALUES
('OO-2024-006', 'OUT-2024-006', @P6_ID, @P6_BATCH, @P6_CORR, @mat_fg, @wh_fg, 80, 'BATCH-2024-006', 'completed', '传感器网络成品出库', @admin_user_id, '2024-04-30 09:00:00', '2024-04-30 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 6.4 发货单 + 物流轨迹 + 签收
INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at, updated_at)
VALUES
('SHIP-2024-006', 'SHIP-2024-006', 'SO-2024-006', @P6_CORR, @P6_ID, @P6_BATCH, '京东物流', 'JD2024060006', 'delivered', '2024-05-01 09:00:00', '2024-05-05', '2024-05-04 14:00:00', @admin_user_id, '2024-05-01 09:00:00', '2024-05-04 14:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-006-1', 'SHIP-2024-006', 'picked_up', '广州仓库', '已揽收', '2024-05-01 09:00:00'),
('ST-2024-006-2', 'SHIP-2024-006', 'in_transit', '广州转运中心', '运输中', '2024-05-02 10:00:00'),
('ST-2024-006-3', 'SHIP-2024-006', 'delivered', '客户现场', '已送达', '2024-05-04 14:00:00')
ON DUPLICATE KEY UPDATE tracked_at=VALUES(tracked_at);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-006', 'SHIP-2024-006', '黄经理', '2024-05-04 14:00:00', '货物签收，完好', '2024-05-04 14:00:00')
ON DUPLICATE KEY UPDATE signed_at=VALUES(signed_at);

-- 6.5 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-006-1', 'IT-2024-006-1', @mat_sensor, @wh_raw, 'BATCH-2024-006', 'in', 60, 0, 60, 'purchase_order', 'SUP-2024-006', 'PO-2024-006', @admin_user_id, '2024-03-25 11:00:00'),
('IT-2024-006-2', 'IT-2024-006-2', @mat_fg, @wh_fg, 'BATCH-2024-006', 'in', 80, 0, 80, 'production_order', 'PO-2024-006', 'PO-2024-006', @admin_user_id, '2024-04-25 17:00:00'),
('IT-2024-006-3', 'IT-2024-006-3', @mat_fg, @wh_fg, 'BATCH-2024-006', 'out', 80, 80, 0, 'outbound_order', 'OO-2024-006', 'OUT-2024-006', @admin_user_id, '2024-05-01 08:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 6.6 发票
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-006', 'INV-2024-006', 'sales', 'sales_order', 'SO-2024-006', @P6_CORR, @P6_ID, @P6_BATCH, @cust_gz, 640000.00, 83200.00, 'CNY', 'issued', '2024-05-05', '2024-06-04', @admin_user_id, '2024-05-05 10:00:00', '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE total_amount=VALUES(total_amount);

-- 6.7 现场4联
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-006-DR', 'delivery_receipt', 'DR-2024-006', @P6_ID, @P6_BATCH, @P6_CORR, 'confirmed',
 JSON_OBJECT('signer','黄经理','sign_date','2024-05-04','items','传感器网络80台','carrier','京东物流'),
 '传感器网络现场签收单', @admin_user_id, '2024-05-04 14:30:00', '2024-05-04 14:30:00'),
('FD-2024-006-INS', 'installation', 'INS-2024-006', @P6_ID, @P6_BATCH, @P6_CORR, 'in_progress',
 JSON_OBJECT('install_date','2024-05-08','installer','张工','content','传感器网络安装中','equipment_count',80),
 '传感器网络安装调试单', @admin_user_id, '2024-05-08 09:00:00', '2024-05-08 09:00:00'),
('FD-2024-006-ACC', 'acceptance', 'ACC-2024-006', @P6_ID, @P6_BATCH, @P6_CORR, 'draft',
 JSON_OBJECT('note','传感器网络待验收'),
 '传感器网络验收报告', @admin_user_id, @now, @now),
('FD-2024-006-AST', 'asset', 'AST-2024-006', @P6_ID, @P6_BATCH, @P6_CORR, 'draft',
 JSON_OBJECT('note','传感器网络待登记资产'),
 '传感器网络资产登记', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 6.8 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-006-3', 'EVT-2024-006-3', 'outbound_confirmed', 'outbound_order', 'OO-2024-006', @P6_CORR, JSON_OBJECT('qty',80), @admin_user_id, '2024-04-30 09:00:00'),
('TE-2024-006-4', 'EVT-2024-006-4', 'shipment_delivered', 'shipment', 'SHIP-2024-006', @P6_CORR, JSON_OBJECT('carrier','京东物流'), @admin_user_id, '2024-05-04 14:00:00'),
('TE-2024-006-5', 'EVT-2024-006-5', 'field_delivery_receipt', 'field_document', 'FD-2024-006-DR', @P6_CORR, JSON_OBJECT('signer','黄经理'), @admin_user_id, '2024-05-04 14:30:00'),
('TE-2024-006-6', 'EVT-2024-006-6', 'invoice_issued', 'invoice', 'INV-2024-006', @P6_CORR, JSON_OBJECT('amount',640000), @admin_user_id, '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 6.9 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-006-A', 'create', JSON_ARRAY(@P6_BATCH), @P6_BATCH, @P6_ID, @P6_BATCH, NULL, JSON_ARRAY(@P6_BATCH), 'procurement', 80, @admin_user_id, '管理员', NULL, '传感器网络批次创建', @admin_user_id, '2024-02-10 09:30:00'),
('BLE-2024-006-B', 'split', JSON_ARRAY(@P6_BATCH), @P6_BATCH, @P6_ID, @P6_BATCH, @P6_BATCH, JSON_ARRAY(@P6_BATCH), 'production', 80, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-03-10 08:00:00'),
('BLE-2024-006-C', 'merge', JSON_ARRAY(@P6_BATCH), @P6_BATCH, @P6_ID, @P6_BATCH, @P6_BATCH, JSON_ARRAY(@P6_BATCH), 'outbound', 80, @admin_user_id, '管理员', NULL, '成品合并', @admin_user_id, '2024-04-25 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 6.10 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-006-A', 'outbound_order', 'OO-2024-006', 'confirm', 'draft', 'completed', @admin_user_id, '出库确认', '2024-04-30 09:00:00'),
('APR-2024-006-B', 'shipment', 'SHIP-2024-006', 'deliver', 'in_transit', 'delivered', @admin_user_id, '已送达', '2024-05-04 14:00:00'),
('APR-2024-006-C', 'invoice', 'INV-2024-006', 'issue', 'draft', 'issued', @admin_user_id, '开票', '2024-05-05 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目7：PROJ-2024-007（线缆组件项目）—— procurement 阶段
-- 现状：缺 IQC、库存流水、批次谱系、现场预留
-- 目标：补全 IQC，阶段保持 procurement
-- ============================================================
SET @P7_ID = 'a7000000-0000-0000-0000-000000000007';
SET @P7_BATCH = 'a7000000-0000-0000-0000-000000000017';
SET @P7_CORR = 'a7000000-0000-0000-0000-000000000027';

-- 7.1 关联
UPDATE sales_orders SET project_id=@P7_ID, batch_id=@P7_BATCH WHERE id='SO-2024-007' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P7_ID, batch_id=@P7_BATCH WHERE id='PO-2024-007' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P7_ID, batch_id=@P7_BATCH WHERE id='SUP-2024-007' AND (project_id IS NULL OR project_id='');

-- 7.2 IQC
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-015', 'QI-2024-015', 'incoming', 'purchase_order', 'SUP-2024-007', @P7_CORR, @P7_ID, @P7_BATCH, 'passed', 0, @admin_user_id, '2024-04-15 10:00:00', 1, '/reports/QI-2024-015.pdf', '线缆组件来料检验合格', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 7.3 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-007-1', 'IT-2024-007-1', @mat_housing, @wh_raw, 'BATCH-2024-007', 'in', 50, 0, 50, 'purchase_order', 'SUP-2024-007', 'PO-2024-007', @admin_user_id, '2024-04-15 11:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 7.4 现场4联（全部 draft 预留）
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-007-DR', 'delivery_receipt', 'DR-2024-007', @P7_ID, @P7_BATCH, @P7_CORR, 'draft', JSON_OBJECT('note','线缆组件待出库'), '预留签收单', @admin_user_id, @now, @now),
('FD-2024-007-INS', 'installation', 'INS-2024-007', @P7_ID, @P7_BATCH, @P7_CORR, 'draft', JSON_OBJECT('note','线缆组件待安装'), '预留安装单', @admin_user_id, @now, @now),
('FD-2024-007-ACC', 'acceptance', 'ACC-2024-007', @P7_ID, @P7_BATCH, @P7_CORR, 'draft', JSON_OBJECT('note','线缆组件待验收'), '预留验收单', @admin_user_id, @now, @now),
('FD-2024-007-AST', 'asset', 'AST-2024-007', @P7_ID, @P7_BATCH, @P7_CORR, 'draft', JSON_OBJECT('note','线缆组件待资产'), '预留资产单', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 7.5 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-007-1', 'EVT-2024-007-1', 'project_created', 'project', @P7_ID, @P7_CORR, JSON_OBJECT('code','PROJ-2024-007'), @admin_user_id, '2024-03-15 09:00:00'),
('TE-2024-007-2', 'EVT-2024-007-2', 'purchase_received', 'purchase_order', 'SUP-2024-007', @P7_CORR, JSON_OBJECT('status','已入库'), @admin_user_id, '2024-04-15 11:00:00'),
('TE-2024-007-3', 'EVT-2024-007-3', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-015', @P7_CORR, JSON_OBJECT('type','IQC','result','passed'), @admin_user_id, '2024-04-15 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 7.6 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-007-A', 'create', JSON_ARRAY(@P7_BATCH), @P7_BATCH, @P7_ID, @P7_BATCH, NULL, JSON_ARRAY(@P7_BATCH), 'procurement', 500, @admin_user_id, '管理员', NULL, '线缆组件批次创建', @admin_user_id, '2024-03-15 09:30:00'),
('BLE-2024-007-B', 'split', JSON_ARRAY(@P7_BATCH), @P7_BATCH, @P7_ID, @P7_BATCH, @P7_BATCH, JSON_ARRAY(@P7_BATCH), 'procurement', 50, @admin_user_id, '管理员', NULL, '采购入库拆分', @admin_user_id, '2024-04-15 11:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 7.7 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-007-A', 'purchase_order', 'SUP-2024-007', 'receive', 'approved', 'received', @admin_user_id, '采购入库', '2024-04-15 11:00:00'),
('APR-2024-007-B', 'quality_inspection', 'QI-2024-015', 'inspect', 'pending', 'passed', @admin_user_id, '来料检验', '2024-04-15 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目8：PROJ-2024-008（壳体装配项目）—— production 阶段
-- 现状：缺 FQC终检、出库/发货/签收、现场4联、发票
-- 目标：补全 FQC + 推进到 delivery
-- ============================================================
SET @P8_ID = 'a8000000-0000-0000-0000-000000000008';
SET @P8_BATCH = 'a8000000-0000-0000-0000-000000000018';
SET @P8_CORR = 'a8000000-0000-0000-0000-000000000028';

-- 8.1 关联
UPDATE sales_orders SET project_id=@P8_ID, batch_id=@P8_BATCH WHERE id='SO-2024-008' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P8_ID, batch_id=@P8_BATCH WHERE id='PO-2024-008' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P8_ID, batch_id=@P8_BATCH WHERE id='SUP-2024-008' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P8_ID, batch_id=@P8_BATCH WHERE id='QI-2024-011' AND (project_id IS NULL OR project_id='');

-- 8.2 补充 FQC 终检
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-016', 'QI-2024-016', 'final', 'production_order', 'PO-2024-008', @P8_CORR, @P8_ID, @P8_BATCH, 'passed', 2, @admin_user_id, '2024-04-30 14:00:00', 1, '/reports/QI-2024-016.pdf', '壳体终检合格，少量瑕疵', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 8.3 出库单
INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at, updated_at)
VALUES
('OO-2024-007', 'OUT-2024-007', @P8_ID, @P8_BATCH, @P8_CORR, @mat_fg, @wh_fg, 90, 'BATCH-2024-008', 'completed', '壳体组件成品出库', @admin_user_id, '2024-05-01 09:00:00', '2024-05-01 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 8.4 发货单 + 物流轨迹 + 签收
INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at, updated_at)
VALUES
('SHIP-2024-007', 'SHIP-2024-007', 'SO-2024-008', @P8_CORR, @P8_ID, @P8_BATCH, '顺丰速运', 'SF2024050107', 'delivered', '2024-05-02 09:00:00', '2024-05-06', '2024-05-05 11:00:00', @admin_user_id, '2024-05-02 09:00:00', '2024-05-05 11:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-007-1', 'SHIP-2024-007', 'picked_up', '广州仓库', '已揽收', '2024-05-02 09:00:00'),
('ST-2024-007-2', 'SHIP-2024-007', 'in_transit', '广州转运中心', '运输中', '2024-05-03 10:00:00'),
('ST-2024-007-3', 'SHIP-2024-007', 'delivered', '客户现场', '已送达', '2024-05-05 11:00:00')
ON DUPLICATE KEY UPDATE tracked_at=VALUES(tracked_at);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-007', 'SHIP-2024-007', '何经理', '2024-05-05 11:00:00', '货物签收', '2024-05-05 11:00:00')
ON DUPLICATE KEY UPDATE signed_at=VALUES(signed_at);

-- 8.5 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-008-1', 'IT-2024-008-1', @mat_pcb, @wh_raw, 'BATCH-2024-008', 'in', 60, 0, 60, 'purchase_order', 'SUP-2024-008', 'PO-2024-008', @admin_user_id, '2024-03-15 11:00:00'),
('IT-2024-008-2', 'IT-2024-008-2', @mat_fg, @wh_fg, 'BATCH-2024-008', 'in', 90, 0, 90, 'production_order', 'PO-2024-008', 'PO-2024-008', @admin_user_id, '2024-04-30 17:00:00'),
('IT-2024-008-3', 'IT-2024-008-3', @mat_fg, @wh_fg, 'BATCH-2024-008', 'out', 90, 90, 0, 'outbound_order', 'OO-2024-007', 'OUT-2024-007', @admin_user_id, '2024-05-02 08:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 8.6 发票
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-007', 'INV-2024-007', 'sales', 'sales_order', 'SO-2024-008', @P8_CORR, @P8_ID, @P8_BATCH, @cust_gz, 360000.00, 46800.00, 'CNY', 'issued', '2024-05-06', '2024-06-05', @admin_user_id, '2024-05-06 10:00:00', '2024-05-06 10:00:00')
ON DUPLICATE KEY UPDATE total_amount=VALUES(total_amount);

-- 8.7 现场4联
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-008-DR', 'delivery_receipt', 'DR-2024-008', @P8_ID, @P8_BATCH, @P8_CORR, 'confirmed',
 JSON_OBJECT('signer','何经理','sign_date','2024-05-05','items','壳体组件90台','carrier','顺丰速运'),
 '壳体组件现场签收单', @admin_user_id, '2024-05-05 11:30:00', '2024-05-05 11:30:00'),
('FD-2024-008-INS', 'installation', 'INS-2024-008', @P8_ID, @P8_BATCH, @P8_CORR, 'in_progress',
 JSON_OBJECT('install_date','2024-05-08','installer','张工','content','壳体组件安装中'),
 '壳体组件安装调试单', @admin_user_id, '2024-05-08 09:00:00', '2024-05-08 09:00:00'),
('FD-2024-008-ACC', 'acceptance', 'ACC-2024-008', @P8_ID, @P8_BATCH, @P8_CORR, 'draft',
 JSON_OBJECT('note','壳体组件待验收'),
 '壳体组件验收报告', @admin_user_id, @now, @now),
('FD-2024-008-AST', 'asset', 'AST-2024-008', @P8_ID, @P8_BATCH, @P8_CORR, 'draft',
 JSON_OBJECT('note','壳体组件待资产'),
 '壳体组件资产登记', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 8.8 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-008-1', 'EVT-2024-008-1', 'project_created', 'project', @P8_ID, @P8_CORR, JSON_OBJECT('code','PROJ-2024-008'), @admin_user_id, '2024-02-15 09:00:00'),
('TE-2024-008-2', 'EVT-2024-008-2', 'production_completed', 'production_order', 'PO-2024-008', @P8_CORR, JSON_OBJECT('order_no','PRD-2024-008','actual_qty',90), @admin_user_id, '2024-04-30 17:00:00'),
('TE-2024-008-3', 'EVT-2024-008-3', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-016', @P8_CORR, JSON_OBJECT('type','FQC','result','passed'), @admin_user_id, '2024-04-30 14:00:00'),
('TE-2024-008-4', 'EVT-2024-008-4', 'outbound_confirmed', 'outbound_order', 'OO-2024-007', @P8_CORR, JSON_OBJECT('qty',90), @admin_user_id, '2024-05-01 09:00:00'),
('TE-2024-008-5', 'EVT-2024-008-5', 'shipment_delivered', 'shipment', 'SHIP-2024-007', @P8_CORR, JSON_OBJECT('carrier','顺丰速运'), @admin_user_id, '2024-05-05 11:00:00'),
('TE-2024-008-6', 'EVT-2024-008-6', 'field_delivery_receipt', 'field_document', 'FD-2024-008-DR', @P8_CORR, JSON_OBJECT('signer','何经理'), @admin_user_id, '2024-05-05 11:30:00'),
('TE-2024-008-7', 'EVT-2024-008-7', 'invoice_issued', 'invoice', 'INV-2024-007', @P8_CORR, JSON_OBJECT('amount',360000), @admin_user_id, '2024-05-06 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 8.9 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-008-A', 'create', JSON_ARRAY(@P8_BATCH), @P8_BATCH, @P8_ID, @P8_BATCH, NULL, JSON_ARRAY(@P8_BATCH), 'procurement', 120, @admin_user_id, '管理员', NULL, '壳体批次创建', @admin_user_id, '2024-02-15 09:30:00'),
('BLE-2024-008-B', 'split', JSON_ARRAY(@P8_BATCH), @P8_BATCH, @P8_ID, @P8_BATCH, @P8_BATCH, JSON_ARRAY(@P8_BATCH), 'production', 90, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-03-08 08:00:00'),
('BLE-2024-008-C', 'merge', JSON_ARRAY(@P8_BATCH), @P8_BATCH, @P8_ID, @P8_BATCH, @P8_BATCH, JSON_ARRAY(@P8_BATCH), 'outbound', 90, @admin_user_id, '管理员', NULL, '成品合并', @admin_user_id, '2024-04-30 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 8.10 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-008-A', 'production', 'PO-2024-008', 'complete', 'in_production', 'completed', @admin_user_id, '生产完工', '2024-04-30 17:00:00'),
('APR-2024-008-B', 'outbound_order', 'OO-2024-007', 'confirm', 'draft', 'completed', @admin_user_id, '出库确认', '2024-05-01 09:00:00'),
('APR-2024-008-C', 'shipment', 'SHIP-2024-007', 'deliver', 'in_transit', 'delivered', @admin_user_id, '已送达', '2024-05-05 11:00:00'),
('APR-2024-008-D', 'invoice', 'INV-2024-007', 'issue', 'draft', 'issued', @admin_user_id, '开票', '2024-05-06 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目9：PROJ-2024-009（电路板项目）—— 全部完成
-- 现状：缺 IQC、生产报工、出库流水、物流轨迹、追溯事件、现场4联、批次谱系
-- ============================================================
SET @P9_ID = 'a9000000-0000-0000-0000-000000000009';
SET @P9_BATCH = 'a9000000-0000-0000-0000-000000000019';
SET @P9_CORR = 'a9000000-0000-0000-0000-000000000029';

-- 9.1 关联
UPDATE sales_orders SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='SO-2024-009' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='PO-2024-009' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='SUP-2024-009' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='QI-2024-013' AND (project_id IS NULL OR project_id='');
UPDATE outbound_orders SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='OO-2024-005' AND (project_id IS NULL OR project_id='');
UPDATE shipments SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='SHIP-2024-005' AND (project_id IS NULL OR project_id='');
UPDATE invoices SET project_id=@P9_ID, batch_id=@P9_BATCH WHERE id='INV-2024-004' AND (project_id IS NULL OR project_id='');

-- 9.2 IQC
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-017', 'QI-2024-017', 'incoming', 'purchase_order', 'SUP-2024-009', @P9_CORR, @P9_ID, @P9_BATCH, 'passed', 0, @admin_user_id, '2024-02-10 10:00:00', 1, '/reports/QI-2024-017.pdf', 'PCB物料来料检验合格', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 9.3 生产报工
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES
('WR-2024-009-1', 'PO-2024-009', 1, 100, '第一阶段贴片', @admin_user_id, '2024-02-05 17:00:00'),
('WR-2024-009-2', 'PO-2024-009', 2, 100, '第二阶段回流焊', @admin_user_id, '2024-02-20 17:00:00')
ON DUPLICATE KEY UPDATE reported_at=VALUES(reported_at);

-- 9.4 物流轨迹
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-005-1', 'SHIP-2024-005', 'picked_up', '上海仓库', '已揽收', '2024-03-05 09:00:00'),
('ST-2024-005-2', 'SHIP-2024-005', 'in_transit', '上海转运中心', '运输中', '2024-03-06 10:00:00'),
('ST-2024-005-3', 'SHIP-2024-005', 'delivered', '客户现场', '已送达', '2024-03-09 11:30:00')
ON DUPLICATE KEY UPDATE tracked_at=VALUES(tracked_at);

-- 9.5 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-009-1', 'IT-2024-009-1', @mat_pwr, @wh_raw, 'BATCH-2024-009', 'in', 40, 0, 40, 'purchase_order', 'SUP-2024-009', 'PO-2024-009', @admin_user_id, '2024-02-10 11:00:00'),
('IT-2024-009-2', 'IT-2024-009-2', @mat_fg, @wh_fg, 'BATCH-2024-009', 'in', 200, 0, 200, 'production_order', 'PO-2024-009', 'PO-2024-009', @admin_user_id, '2024-03-01 17:00:00'),
('IT-2024-009-3', 'IT-2024-009-3', @mat_fg, @wh_fg, 'BATCH-2024-009', 'out', 200, 200, 0, 'outbound_order', 'OO-2024-005', 'OUT-2024-005', @admin_user_id, '2024-03-05 08:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 9.6 现场4联（全部完成）
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-009-DR', 'delivery_receipt', 'DR-2024-009', @P9_ID, @P9_BATCH, @P9_CORR, 'confirmed',
 JSON_OBJECT('signer','刘经理','sign_date','2024-03-09','items','电路板200台','carrier','SF Express'),
 '电路板现场签收单', @admin_user_id, '2024-03-09 12:00:00', '2024-03-09 12:00:00'),
('FD-2024-009-INS', 'installation', 'INS-2024-009', @P9_ID, @P9_BATCH, @P9_CORR, 'completed',
 JSON_OBJECT('install_date','2024-03-12','installer','赵工','content','电路板安装完成','equipment_count',200),
 '电路板安装单', @admin_user_id, '2024-03-12 09:00:00', '2024-03-20 17:00:00'),
('FD-2024-009-ACC', 'acceptance', 'ACC-2024-009', @P9_ID, @P9_BATCH, @P9_CORR, 'passed',
 JSON_OBJECT('acceptance_date','2024-03-25','acceptance_type','竣工验收','total_items',20,'pass_items',20,'score',97),
 '电路板验收报告', @admin_user_id, '2024-03-25 09:00:00', '2024-03-25 17:00:00'),
('FD-2024-009-AST', 'asset', 'AST-2024-009', @P9_ID, @P9_BATCH, @P9_CORR, 'active',
 JSON_OBJECT('asset_code','ZC-BJ-20240330-001','use_life',10,'depreciation','直线法','original_value',400000),
 '电路板资产登记', @admin_user_id, '2024-03-30 09:00:00', '2024-03-30 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 9.7 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-009-1', 'EVT-2024-009-1', 'project_created', 'project', @P9_ID, @P9_CORR, JSON_OBJECT('code','PROJ-2024-009'), @admin_user_id, '2024-01-05 09:00:00'),
('TE-2024-009-2', 'EVT-2024-009-2', 'purchase_received', 'purchase_order', 'SUP-2024-009', @P9_CORR, JSON_OBJECT('status','已入库'), @admin_user_id, '2024-02-10 11:00:00'),
('TE-2024-009-3', 'EVT-2024-009-3', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-017', @P9_CORR, JSON_OBJECT('type','IQC','result','passed'), @admin_user_id, '2024-02-10 10:00:00'),
('TE-2024-009-4', 'EVT-2024-009-4', 'production_completed', 'production_order', 'PO-2024-009', @P9_CORR, JSON_OBJECT('order_no','PRD-2024-009','actual_qty',200), @admin_user_id, '2024-03-01 17:00:00'),
('TE-2024-009-5', 'EVT-2024-009-5', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-013', @P9_CORR, JSON_OBJECT('type','FQC','result','passed'), @admin_user_id, '2024-03-01 15:00:00'),
('TE-2024-009-6', 'EVT-2024-009-6', 'outbound_confirmed', 'outbound_order', 'OO-2024-005', @P9_CORR, JSON_OBJECT('qty',200), @admin_user_id, '2024-03-05 08:00:00'),
('TE-2024-009-7', 'EVT-2024-009-7', 'shipment_delivered', 'shipment', 'SHIP-2024-005', @P9_CORR, JSON_OBJECT('carrier','SF Express'), @admin_user_id, '2024-03-09 11:30:00'),
('TE-2024-009-8', 'EVT-2024-009-8', 'field_delivery_receipt', 'field_document', 'FD-2024-009-DR', @P9_CORR, JSON_OBJECT('signer','刘经理'), @admin_user_id, '2024-03-09 12:00:00'),
('TE-2024-009-9', 'EVT-2024-009-9', 'field_installation_completed', 'field_document', 'FD-2024-009-INS', @P9_CORR, JSON_OBJECT('installer','赵工'), @admin_user_id, '2024-03-20 17:00:00'),
('TE-2024-009-10', 'EVT-2024-009-10', 'field_acceptance_passed', 'field_document', 'FD-2024-009-ACC', @P9_CORR, JSON_OBJECT('score',97), @admin_user_id, '2024-03-25 17:00:00'),
('TE-2024-009-11', 'EVT-2024-009-11', 'invoice_paid', 'invoice', 'INV-2024-004', @P9_CORR, JSON_OBJECT('amount',400000), @admin_user_id, '2024-03-30 10:00:00'),
('TE-2024-009-12', 'EVT-2024-009-12', 'field_asset_registered', 'field_document', 'FD-2024-009-AST', @P9_CORR, JSON_OBJECT('asset_code','ZC-BJ-20240330-001'), @admin_user_id, '2024-03-30 09:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 9.8 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-009-A', 'create', JSON_ARRAY(@P9_BATCH), @P9_BATCH, @P9_ID, @P9_BATCH, NULL, JSON_ARRAY(@P9_BATCH), 'procurement', 200, @admin_user_id, '管理员', NULL, '电路板批次创建', @admin_user_id, '2024-01-05 09:30:00'),
('BLE-2024-009-B', 'split', JSON_ARRAY(@P9_BATCH), @P9_BATCH, @P9_ID, @P9_BATCH, @P9_BATCH, JSON_ARRAY(@P9_BATCH), 'production', 200, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-01-22 08:00:00'),
('BLE-2024-009-C', 'merge', JSON_ARRAY(@P9_BATCH), @P9_BATCH, @P9_ID, @P9_BATCH, @P9_BATCH, JSON_ARRAY(@P9_BATCH), 'outbound', 200, @admin_user_id, '管理员', NULL, '成品合并', @admin_user_id, '2024-03-01 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 9.9 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-009-A', 'purchase_order', 'SUP-2024-009', 'receive', 'approved', 'received', @admin_user_id, '采购入库', '2024-02-10 11:00:00'),
('APR-2024-009-B', 'field_document', 'FD-2024-009-ACC', 'pass', 'pending', 'passed', @admin_user_id, '验收通过', '2024-03-25 17:00:00'),
('APR-2024-009-C', 'field_document', 'FD-2024-009-AST', 'register', 'pending', 'active', @admin_user_id, '资产登记', '2024-03-30 09:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- 项目10：PROJ-2024-010（控制系统集成）—— production 阶段
-- 现状：缺 FQC终检、出库/发货/签收、现场4联、发票、批次谱系
-- ============================================================
SET @P10_ID = 'aa000000-0000-0000-0000-00000000000a';
SET @P10_BATCH = 'aa000000-0000-0000-0000-00000000001a';
SET @P10_CORR = 'aa000000-0000-0000-0000-00000000002a';

-- 10.1 关联
UPDATE sales_orders SET project_id=@P10_ID, batch_id=@P10_BATCH WHERE id='SO-2024-010' AND (project_id IS NULL OR project_id='');
UPDATE production_orders SET project_id=@P10_ID, batch_id=@P10_BATCH WHERE id='PO-2024-010' AND (project_id IS NULL OR project_id='');
UPDATE purchase_orders SET project_id=@P10_ID, batch_id=@P10_BATCH WHERE id='SUP-2024-010' AND (project_id IS NULL OR project_id='');
UPDATE quality_inspections SET project_id=@P10_ID, batch_id=@P10_BATCH WHERE id='QI-2024-014' AND (project_id IS NULL OR project_id='');

-- 10.2 补充 FQC 终检
INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at)
VALUES
('QI-2024-018', 'QI-2024-018', 'final', 'production_order', 'PO-2024-010', @P10_CORR, @P10_ID, @P10_BATCH, 'passed', 1, @admin_user_id, '2024-05-10 15:00:00', 1, '/reports/QI-2024-018.pdf', '控制系统终检合格', @now, @now)
ON DUPLICATE KEY UPDATE updated_at=VALUES(updated_at);

-- 10.3 出库单
INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at, updated_at)
VALUES
('OO-2024-008', 'OUT-2024-008', @P10_ID, @P10_BATCH, @P10_CORR, @mat_fg, @wh_fg, 20, 'BATCH-2024-010', 'completed', '控制系统成品出库', @admin_user_id, '2024-05-15 09:00:00', '2024-05-15 09:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 10.4 发货单 + 物流轨迹 + 签收
INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, created_by, created_at, updated_at)
VALUES
('SHIP-2024-008', 'SHIP-2024-008', 'SO-2024-010', @P10_CORR, @P10_ID, @P10_BATCH, '德邦物流', 'DB2024051508', 'delivered', '2024-05-16 09:00:00', '2024-05-20', '2024-05-19 14:00:00', @admin_user_id, '2024-05-16 09:00:00', '2024-05-19 14:00:00')
ON DUPLICATE KEY UPDATE status=VALUES(status);

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES
('ST-2024-008-1', 'SHIP-2024-008', 'picked_up', '上海仓库', '已揽收', '2024-05-16 09:00:00'),
('ST-2024-008-2', 'SHIP-2024-008', 'in_transit', '上海转运中心', '运输中', '2024-05-17 10:00:00'),
('ST-2024-008-3', 'SHIP-2024-008', 'delivered', '客户现场', '已送达', '2024-05-19 14:00:00')
ON DUPLICATE KEY UPDATE tracked_at=VALUES(tracked_at);

INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at)
VALUES
('DC-2024-008', 'SHIP-2024-008', '马经理', '2024-05-19 14:00:00', '货物签收', '2024-05-19 14:00:00')
ON DUPLICATE KEY UPDATE signed_at=VALUES(signed_at);

-- 10.5 库存流水
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at)
VALUES
('IT-2024-010-1', 'IT-2024-010-1', @mat_fg, @wh_fg, 'BATCH-2024-010', 'in', 20, 0, 20, 'production_order', 'PO-2024-010', 'PO-2024-010', @admin_user_id, '2024-05-10 17:00:00'),
('IT-2024-010-2', 'IT-2024-010-2', @mat_fg, @wh_fg, 'BATCH-2024-010', 'out', 20, 20, 0, 'outbound_order', 'OO-2024-008', 'OUT-2024-008', @admin_user_id, '2024-05-16 08:00:00')
ON DUPLICATE KEY UPDATE after_qty=VALUES(after_qty);

-- 10.6 发票
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by, created_at, updated_at)
VALUES
('INV-2024-008', 'INV-2024-008', 'sales', 'sales_order', 'SO-2024-010', @P10_CORR, @P10_ID, @P10_BATCH, @cust_gz, 1000000.00, 130000.00, 'CNY', 'issued', '2024-05-20', '2024-06-19', @admin_user_id, '2024-05-20 10:00:00', '2024-05-20 10:00:00')
ON DUPLICATE KEY UPDATE total_amount=VALUES(total_amount);

-- 10.7 现场4联
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at)
VALUES
('FD-2024-010-DR', 'delivery_receipt', 'DR-2024-010', @P10_ID, @P10_BATCH, @P10_CORR, 'confirmed',
 JSON_OBJECT('signer','马经理','sign_date','2024-05-19','items','控制系统20套','carrier','德邦物流'),
 '控制系统现场签收单', @admin_user_id, '2024-05-19 14:30:00', '2024-05-19 14:30:00'),
('FD-2024-010-INS', 'installation', 'INS-2024-010', @P10_ID, @P10_BATCH, @P10_CORR, 'in_progress',
 JSON_OBJECT('install_date','2024-05-22','installer','李工','content','控制系统集成安装中','equipment_count',20),
 '控制系统安装单', @admin_user_id, '2024-05-22 09:00:00', '2024-05-22 09:00:00'),
('FD-2024-010-ACC', 'acceptance', 'ACC-2024-010', @P10_ID, @P10_BATCH, @P10_CORR, 'draft',
 JSON_OBJECT('note','控制系统待验收'),
 '控制系统验收报告', @admin_user_id, @now, @now),
('FD-2024-010-AST', 'asset', 'AST-2024-010', @P10_ID, @P10_BATCH, @P10_CORR, 'draft',
 JSON_OBJECT('note','控制系统待资产'),
 '控制系统资产登记', @admin_user_id, @now, @now)
ON DUPLICATE KEY UPDATE status=VALUES(status);

-- 10.8 追溯事件
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, event_data, user_id, occurred_at)
VALUES
('TE-2024-010-1', 'EVT-2024-010-1', 'project_created', 'project', @P10_ID, @P10_CORR, JSON_OBJECT('code','PROJ-2024-010'), @admin_user_id, '2024-03-01 09:00:00'),
('TE-2024-010-2', 'EVT-2024-010-2', 'production_completed', 'production_order', 'PO-2024-010', @P10_CORR, JSON_OBJECT('order_no','PRD-2024-010','actual_qty',20), @admin_user_id, '2024-05-10 17:00:00'),
('TE-2024-010-3', 'EVT-2024-010-3', 'quality_inspection_passed', 'quality_inspection', 'QI-2024-018', @P10_CORR, JSON_OBJECT('type','FQC','result','passed'), @admin_user_id, '2024-05-10 15:00:00'),
('TE-2024-010-4', 'EVT-2024-010-4', 'outbound_confirmed', 'outbound_order', 'OO-2024-008', @P10_CORR, JSON_OBJECT('qty',20), @admin_user_id, '2024-05-15 09:00:00'),
('TE-2024-010-5', 'EVT-2024-010-5', 'shipment_delivered', 'shipment', 'SHIP-2024-008', @P10_CORR, JSON_OBJECT('carrier','德邦物流'), @admin_user_id, '2024-05-19 14:00:00'),
('TE-2024-010-6', 'EVT-2024-010-6', 'field_delivery_receipt', 'field_document', 'FD-2024-010-DR', @P10_CORR, JSON_OBJECT('signer','马经理'), @admin_user_id, '2024-05-19 14:30:00'),
('TE-2024-010-7', 'EVT-2024-010-7', 'invoice_issued', 'invoice', 'INV-2024-008', @P10_CORR, JSON_OBJECT('amount',1000000), @admin_user_id, '2024-05-20 10:00:00')
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);

-- 10.9 批次谱系
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, batch_id, parent_batch_id, source_ids, stage, quantity, operator_id, operator_name, extra, remark, created_by, created_at)
VALUES
('BLE-2024-010-A', 'create', JSON_ARRAY(@P10_BATCH), @P10_BATCH, @P10_ID, @P10_BATCH, NULL, JSON_ARRAY(@P10_BATCH), 'procurement', 30, @admin_user_id, '管理员', NULL, '控制系统批次创建', @admin_user_id, '2024-03-01 09:30:00'),
('BLE-2024-010-B', 'split', JSON_ARRAY(@P10_BATCH), @P10_BATCH, @P10_ID, @P10_BATCH, @P10_BATCH, JSON_ARRAY(@P10_BATCH), 'production', 20, @admin_user_id, '管理员', NULL, '生产拆分', @admin_user_id, '2024-03-15 08:00:00'),
('BLE-2024-010-C', 'merge', JSON_ARRAY(@P10_BATCH), @P10_BATCH, @P10_ID, @P10_BATCH, @P10_BATCH, JSON_ARRAY(@P10_BATCH), 'outbound', 20, @admin_user_id, '管理员', NULL, '成品合并', @admin_user_id, '2024-05-10 17:00:00')
ON DUPLICATE KEY UPDATE remark=VALUES(remark);

-- 10.10 审批记录
INSERT INTO approval_records (id, entity_type, entity_id, action, from_status, to_status, actor_id, comment, created_at)
VALUES
('APR-2024-010-A', 'production', 'PO-2024-010', 'complete', 'in_production', 'completed', @admin_user_id, '生产完工', '2024-05-10 17:00:00'),
('APR-2024-010-B', 'outbound_order', 'OO-2024-008', 'confirm', 'draft', 'completed', @admin_user_id, '出库确认', '2024-05-15 09:00:00'),
('APR-2024-010-C', 'shipment', 'SHIP-2024-008', 'deliver', 'in_transit', 'delivered', @admin_user_id, '已送达', '2024-05-19 14:00:00'),
('APR-2024-010-D', 'invoice', 'INV-2024-008', 'issue', 'draft', 'issued', @admin_user_id, '开票', '2024-05-20 10:00:00')
ON DUPLICATE KEY UPDATE comment=VALUES(comment);

-- ============================================================
-- document_files：补全所有项目的关键单据附件
-- ============================================================
INSERT INTO document_files (id, file_no, original_name, storage_path, mime_type, file_size, checksum, entity_type, entity_id, file_category, is_backup, uploaded_by, created_at)
VALUES
('DF-2024-001-C', 'DF-2024-001-C', '智能控制器销售合同.pdf', '/uploads/2024/04/CON-2024-001.pdf', 'application/pdf', 524288, 'sha256:abc001', 'contract', 'CON-2024-001', 'contract', 1, @admin_user_id, '2024-01-15 10:00:00'),
('DF-2024-002-C', 'DF-2024-002-C', '传感器终端销售合同.pdf', '/uploads/2024/02/CON-2024-002.pdf', 'application/pdf', 524288, 'sha256:abc002', 'contract', 'CON-2024-002', 'contract', 1, @admin_user_id, '2024-02-01 10:00:00'),
('DF-2024-005-C', 'DF-2024-005-C', '电源模块销售合同.pdf', '/uploads/2024/01/CON-2024-005.pdf', 'application/pdf', 524288, 'sha256:abc005', 'contract', 'CON-2024-005', 'contract', 1, @admin_user_id, '2024-01-10 10:00:00'),
('DF-2024-001-INS', 'DF-2024-001-INS', '智能控制器安装报告.pdf', '/uploads/2024/04/INS-2024-001.pdf', 'application/pdf', 1048576, 'sha256:ins001', 'field_document', 'FD-2024-001-INS', 'field_report', 1, @admin_user_id, '2024-04-28 17:00:00'),
('DF-2024-002-INS', 'DF-2024-002-INS', '传感器终端安装报告.pdf', '/uploads/2024/04/INS-2024-002.pdf', 'application/pdf', 1048576, 'sha256:ins002', 'field_document', 'FD-2024-002-INS', 'field_report', 1, @admin_user_id, '2024-04-15 17:00:00'),
('DF-2024-005-INS', 'DF-2024-005-INS', '电源模块安装报告.pdf', '/uploads/2024/04/INS-2024-005.pdf', 'application/pdf', 1048576, 'sha256:ins005', 'field_document', 'FD-2024-005-INS', 'field_report', 1, @admin_user_id, '2024-04-05 17:00:00'),
('DF-2024-009-INS', 'DF-2024-009-INS', '电路板安装报告.pdf', '/uploads/2024/03/INS-2024-009.pdf', 'application/pdf', 1048576, 'sha256:ins009', 'field_document', 'FD-2024-009-INS', 'field_report', 1, @admin_user_id, '2024-03-20 17:00:00'),
('DF-2024-001-AST', 'DF-2024-001-AST', '智能控制器资产登记.pdf', '/uploads/2024/05/AST-2024-001.pdf', 'application/pdf', 524288, 'sha256:ast001', 'field_document', 'FD-2024-001-AST', 'field_report', 1, @admin_user_id, '2024-05-20 09:00:00'),
('DF-2024-002-AST', 'DF-2024-002-AST', '传感器终端资产登记.pdf', '/uploads/2024/05/AST-2024-002.pdf', 'application/pdf', 524288, 'sha256:ast002', 'field_document', 'FD-2024-002-AST', 'field_report', 1, @admin_user_id, '2024-05-15 09:00:00'),
('DF-2024-005-AST', 'DF-2024-005-AST', '电源模块资产登记.pdf', '/uploads/2024/04/AST-2024-005.pdf', 'application/pdf', 524288, 'sha256:ast005', 'field_document', 'FD-2024-005-AST', 'field_report', 1, @admin_user_id, '2024-04-15 09:00:00'),
('DF-2024-009-AST', 'DF-2024-009-AST', '电路板资产登记.pdf', '/uploads/2024/03/AST-2024-009.pdf', 'application/pdf', 524288, 'sha256:ast009', 'field_document', 'FD-2024-009-AST', 'field_report', 1, @admin_user_id, '2024-03-30 09:00:00')
ON DUPLICATE KEY UPDATE original_name=VALUES(original_name);

-- ============================================================
-- 完成度检查（输出统计）
-- ============================================================
SELECT '========= 补全后数据完整性检查 =========' AS section;

SELECT 'P1-现场4联' AS check_name, COUNT(*) AS cnt FROM field_documents WHERE project_id='a1000000-0000-0000-0000-000000000001'
UNION ALL SELECT 'P1-付款', COUNT(*) FROM payments WHERE invoice_id='INV-2024-001'
UNION ALL SELECT 'P1-库存流水', COUNT(*) FROM inventory_transactions WHERE project_id='a1000000-0000-0000-0000-000000000001'
UNION ALL SELECT 'P1-追溯事件', COUNT(*) FROM traceability_events WHERE correlation_id='a1000000-0000-0000-0000-000000000021'
UNION ALL SELECT 'P1-批次事件', COUNT(*) FROM batch_lineage_events WHERE project_id='a1000000-0000-0000-0000-000000000001'
UNION ALL SELECT 'P1-审批记录', COUNT(*) FROM approval_records WHERE actor_id='00000000-0000-0000-0000-000000000001' AND comment LIKE '%P1%' OR comment IN ('已送达客户','生产完工','已收款','验收报告提交');

SELECT 'P2-现场4联' AS check_name, COUNT(*) AS cnt FROM field_documents WHERE project_id='a2000000-0000-0000-0000-000000000002'
UNION ALL SELECT 'P2-付款', COUNT(*) FROM payments WHERE invoice_id='INV-2024-002'
UNION ALL SELECT 'P2-库存流水', COUNT(*) FROM inventory_transactions WHERE project_id='a2000000-0000-0000-0000-000000000002';

SELECT 'P5-现场4联' AS check_name, COUNT(*) AS cnt FROM field_documents WHERE project_id='a5000000-0000-0000-0000-000000000005'
UNION ALL SELECT 'P5-IQC', COUNT(*) FROM quality_inspections WHERE project_id='a5000000-0000-0000-0000-000000000005' AND inspection_type='incoming'
UNION ALL SELECT 'P5-库存流水', COUNT(*) FROM inventory_transactions WHERE project_id='a5000000-0000-0000-0000-000000000005';

SELECT 'P6-现场4联' AS check_name, COUNT(*) AS cnt FROM field_documents WHERE project_id='a6000000-0000-0000-0000-000000000006'
UNION ALL SELECT 'P6-发货', COUNT(*) FROM shipments WHERE project_id='a6000000-0000-0000-0000-000000000006'
UNION ALL SELECT 'P6-库存流水', COUNT(*) FROM inventory_transactions WHERE project_id='a6000000-0000-0000-0000-000000000006';

SELECT 'P9-现场4联' AS check_name, COUNT(*) AS cnt FROM field_documents WHERE project_id='a9000000-0000-0000-0000-000000000009'
UNION ALL SELECT 'P9-物流轨迹', COUNT(*) FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE project_id='a9000000-0000-0000-0000-000000000009');

SELECT '=== 10 项目全链路总览 ===' AS section;
SELECT code, current_stage, status FROM projects WHERE code LIKE 'PROJ-2024-%' ORDER BY code;
