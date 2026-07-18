-- WARNING: 此文件包含测试/种子数据，请勿在生产环境执行！
-- 仅用于开发/测试环境初始化。生产部署时不应运行此脚本。
-- ========== 用户种子数据 ==========
INSERT INTO users (id, username, password_hash, display_name, email, is_active, created_at)
VALUES ('USR0001', 'admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '系统管理员', 'admin@example.com', 1, '2026-01-01 00:00:00')
ON DUPLICATE KEY UPDATE display_name = VALUES(display_name);

-- ========== 项目数据 ==========
INSERT INTO projects (id, code, name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at)
VALUES ('PRJ260101a1b2', 'PROJ-2026-001', '上海智慧工厂一期', 'standard', 'delivering', 'installation', 'c1234567-89ab-cdef-0123-456789abcdef', '标准九步全链路，含批次拆分场景', '2026-01-01 00:00:00')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO projects (id, code, name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at)
VALUES ('PRJ260105c3d4', 'PROJ-2026-002', '深圳研发中心扩容', 'direct-ship', 'executing', 'shipping', 'c1234567-89ab-cdef-0123-456789abcdee', '直发流程', '2026-01-05 00:00:00')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO projects (id, code, name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at)
VALUES ('PRJ260108e5f6', 'PROJ-2026-003', '北京产线升级改造', 'service-only', 'executing', 'acceptance', 'c1234567-89ab-cdef-0123-456789abcdee', '服务型流程', '2026-01-08 00:00:00')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, remark, created_at)
VALUES ('BAT260115g7h8', 'LOT-2026-0115-A', 'PRJ260101a1b2', '智能控制器 V3', 50, 'pcs', 'standard', 'split', 'installation', 'c1234567-89ab-cdef-0123-456789abcde1', NULL, '上海项目主批次', '2026-01-15 00:00:00')
ON DUPLICATE KEY UPDATE lot_no = VALUES(lot_no);

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, remark, created_at)
VALUES ('BAT260115i9j0', 'LOT-2026-0115-A-1', 'PRJ260101a1b2', '智能控制器 V3', 20, 'pcs', 'standard', 'active', 'shipping', 'c1234567-89ab-cdef-0123-456789abcde2', 'BAT260115g7h8', '上海项目A区批次', '2026-01-15 00:00:00')
ON DUPLICATE KEY UPDATE lot_no = VALUES(lot_no);

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, remark, created_at)
VALUES ('BAT260115k1l2', 'LOT-2026-0115-A-2', 'PRJ260101a1b2', '智能控制器 V3', 30, 'pcs', 'standard', 'active', 'quality', 'c1234567-89ab-cdef-0123-456789abcde3', 'BAT260115g7h8', '上海项目B区批次', '2026-01-15 00:00:00')
ON DUPLICATE KEY UPDATE lot_no = VALUES(lot_no);

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, remark, created_at)
VALUES ('BAT260120m3n4', 'LOT-2026-0120-B', 'PRJ260105c3d4', '主控 PCB 板', 100, 'pcs', 'direct-ship', 'merged', 'shipping', 'c1234567-89ab-cdef-0123-456789abcde4', NULL, '深圳项目批次', '2026-01-20 00:00:00')
ON DUPLICATE KEY UPDATE lot_no = VALUES(lot_no);

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, remark, created_at)
VALUES ('BAT260110o5p6', 'LOT-EXISTING-C', 'PRJ260108e5f6', '产线控制系统（既有）', 1, 'set', 'service-only', 'active', 'acceptance', 'c1234567-89ab-cdef-0123-456789abcde5', NULL, '北京项目批次', '2026-01-10 00:00:00')
ON DUPLICATE KEY UPDATE lot_no = VALUES(lot_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260120q7r8', 'delivery_receipt', 'DR-SH-202601200001', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'confirmed', '上海项目智能控制器签收', '{"carrier": "顺丰速运", "transport_type": "陆运", "signer_name": "王经理", "signer_id": "EMP-SH-001", "received_qty": 10, "expected_qty": 10, "sign_time": "2026-01-20T14:30:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-20 14:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260125s9t0', 'delivery_receipt', 'DR-SH-202601250002', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', 'confirmed', '上海项目主控制系统签收', '{"carrier": "京东物流", "transport_type": "陆运", "signer_name": "李主管", "signer_id": "EMP-SH-002", "received_qty": 1, "expected_qty": 1, "sign_time": "2026-01-25T11:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-25 10:30:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260128u1v2', 'delivery_receipt', 'DR-SH-202601280003', 'PRJ260101a1b2', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcde3', 'draft', '上海项目B区设备待签收', '{"carrier": "德邦物流", "transport_type": "陆运", "received_qty": 30, "expected_qty": 30}', 'USR0001', '2026-01-28 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260122w3x4', 'delivery_receipt', 'DR-SZ-202601220001', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'confirmed', '深圳项目PCB板签收', '{"carrier": "德邦物流", "transport_type": "海运", "signer_name": "张工程师", "signer_id": "EMP-SZ-001", "received_qty": 100, "expected_qty": 100, "sign_time": "2026-01-22T16:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-22 15:30:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260130y5z6', 'delivery_receipt', 'DR-SZ-202601300002', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'draft', '深圳项目扩容设备待签收', '{"carrier": "顺丰速运", "transport_type": "陆运", "received_qty": 50, "expected_qty": 50}', 'USR0001', '2026-01-30 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260115a7b8', 'delivery_receipt', 'DR-BJ-202601150001', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'confirmed', '北京项目产线控制系统签收', '{"carrier": "中通快递", "transport_type": "陆运", "signer_name": "赵主任", "signer_id": "EMP-BJ-001", "received_qty": 3, "expected_qty": 3, "sign_time": "2026-01-15T13:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-15 12:30:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260125c9d0', 'delivery_receipt', 'DR-BJ-202601250002', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'pending', '北京项目升级配件待签收', '{"carrier": "京东物流", "transport_type": "陆运", "received_qty": 2, "expected_qty": 2}', 'USR0001', '2026-01-25 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260120e1f2', 'installation', 'INS-SH-202601200001', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'in_progress', '上海项目A区智能控制器安装', '{"technician": "李工", "location": "上海 A 区产线", "equipment_type": "智能控制器 V3", "equipment_count": 10, "debug_result": "单机调试完成，等待联调", "test_items": ["电源测试", "通信测试", "功能测试"]}', 'USR0001', '2026-01-20 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260121g3h4', 'installation', 'INS-SH-202601210002', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', 'completed', '上海项目主控制系统安装完成', '{"technician": "王工程师", "location": "上海主控制区", "equipment_type": "主控制系统", "equipment_count": 1, "debug_result": "安装调试完成，运行正常", "test_items": ["系统联调", "负载测试", "稳定性测试"], "completion_date": "2026-01-21"}', 'USR0001', '2026-01-21 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260128i5j6', 'installation', 'INS-SH-202601280003', 'PRJ260101a1b2', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcde3', 'pending', '上海项目B区设备待安装', '{"technician": "陈技师", "location": "上海 B 区产线", "equipment_type": "智能控制器 V3", "equipment_count": 30}', 'USR0001', '2026-01-28 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260123k7l8', 'installation', 'INS-SZ-202601230001', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'in_progress', '深圳项目PCB板安装调试', '{"technician": "张工程师", "location": "深圳研发中心实验室", "equipment_type": "PCB板测试平台", "equipment_count": 100, "debug_result": "批量测试进行中，已完成60%", "test_items": ["电路测试", "信号测试", "兼容性测试"]}', 'USR0001', '2026-01-23 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260130m9n0', 'installation', 'INS-SZ-202601300002', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'pending', '深圳项目扩容设备待安装', '{"technician": "刘技师", "location": "深圳研发中心扩容区", "equipment_type": "扩容服务器组", "equipment_count": 50}', 'USR0001', '2026-01-30 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260116o1p2', 'installation', 'INS-BJ-202601160001', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'completed', '北京项目产线控制系统安装完成', '{"technician": "赵工", "location": "北京厂区 B 栋", "equipment_type": "产线控制系统", "equipment_count": 3, "debug_result": "安装调试完成，已通过初步验收", "test_items": ["系统联调", "性能测试", "安全测试"], "completion_date": "2026-01-16"}', 'USR0001', '2026-01-16 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260126q3r4', 'installation', 'INS-BJ-202601260002', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'in_progress', '北京项目升级改造进行中', '{"technician": "孙工程师", "location": "北京厂区 C 栋", "equipment_type": "升级配件模块", "equipment_count": 2, "debug_result": "正在进行安全审计整改", "test_items": ["硬件安装", "软件部署", "接口联调", "安全审计"]}', 'USR0001', '2026-01-26 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260125s5t6', 'acceptance', 'ACC-SH-202601250001', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', 'approved', '上海项目主控制系统验收通过', '{"signoff_by": "刘总工", "acceptance_score": 95, "acceptance_type": "竣工验收", "acceptance_items": ["设备安装质量", "系统功能测试", "性能指标", "文档完整性"], "pass_items": 4, "total_items": 4, "go_live_date": "2026-01-25", "signoff_date": "2026-01-25"}', 'USR0001', '2026-01-25 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260127u7v8', 'acceptance', 'ACC-SH-202601270002', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'approved', '上海项目A区智能控制器验收通过', '{"signoff_by": "陈经理", "acceptance_score": 98, "acceptance_type": "分项验收", "acceptance_items": ["智能控制器安装", "网络连接", "远程监控"], "pass_items": 3, "total_items": 3, "go_live_date": "2026-01-27", "signoff_date": "2026-01-27"}', 'USR0001', '2026-01-27 14:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260130w9x0', 'acceptance', 'ACC-SH-202601300003', 'PRJ260101a1b2', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcde3', 'pending', '上海项目B区设备待验收', '{"signoff_by": "王总监", "acceptance_type": "阶段性验收", "acceptance_items": ["设备安装", "功能测试", "安全审计"], "pass_items": 2, "total_items": 3}', 'USR0001', '2026-01-30 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260124y1z2', 'acceptance', 'ACC-SZ-202601240001', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'approved', '深圳项目PCB板阶段性验收通过', '{"signoff_by": "张总工", "acceptance_score": 92, "acceptance_type": "阶段性验收", "acceptance_items": ["PCB板测试", "电路连接", "信号传输"], "pass_items": 3, "total_items": 3, "signoff_date": "2026-01-24"}', 'USR0001', '2026-01-24 11:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260131a3b4', 'acceptance', 'ACC-SZ-202601310002', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'pending', '深圳项目扩容设备待验收', '{"signoff_by": "李总监", "acceptance_type": "扩容验收", "acceptance_items": ["服务器安装", "网络配置", "性能测试", "安全审计"], "pass_items": 2, "total_items": 4}', 'USR0001', '2026-01-31 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260117c5d6', 'acceptance', 'ACC-BJ-202601170001', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'approved', '北京项目产线控制系统初步验收通过', '{"signoff_by": "周总工", "acceptance_score": 90, "acceptance_type": "初步验收", "acceptance_items": ["系统安装", "功能测试", "性能指标"], "pass_items": 3, "total_items": 3, "signoff_date": "2026-01-17"}', 'USR0001', '2026-01-17 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260126e7f8', 'acceptance', 'ACC-BJ-202601260002', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'pending', '北京项目安全审计项需整改', '{"signoff_by": "张总监", "acceptance_score": 88, "acceptance_type": "阶段性验收", "acceptance_items": ["硬件安装", "软件部署", "接口联调", "安全审计"], "pass_items": 3, "total_items": 4}', 'USR0001', '2026-01-26 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260126g9h0', 'asset', 'AST-SH-202601260001', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', 'active', '上海项目主控制系统资产', '{"asset_name": "智能控制器 V3 - 上海项目主控", "asset_code": "AST-SH-2026-001", "asset_value": 45000, "depreciation_years": 5, "depreciation_method": "直线法", "acceptance_id": "acc-sh-001", "warranty_start": "2026-01-25", "warranty_end": "2028-01-24"}', 'USR0001', '2026-01-26 14:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260127i1j2', 'asset', 'AST-SH-202601270002', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'active', '上海项目A区远程监控模块', '{"asset_name": "远程监控模块组", "asset_code": "AST-SH-2026-002", "asset_value": 15000, "depreciation_years": 3, "depreciation_method": "直线法", "acceptance_id": "acc-sh-002", "warranty_start": "2026-01-27", "warranty_end": "2029-01-26"}', 'USR0001', '2026-01-27 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260130k3l4', 'asset', 'AST-SH-202601300003', 'PRJ260101a1b2', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcde3', 'pending', '上海项目B区设备待验收转固', '{"asset_name": "智能控制器 V3 - 上海B区", "asset_code": "AST-SH-2026-003", "asset_value": 30000, "depreciation_years": 5, "depreciation_method": "直线法"}', 'USR0001', '2026-01-30 08:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260124m5n6', 'asset', 'AST-SZ-202601240001', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'active', '深圳项目PCB板测试平台资产', '{"asset_name": "PCB板测试平台", "asset_code": "AST-SZ-2026-001", "asset_value": 50000, "depreciation_years": 5, "depreciation_method": "直线法", "acceptance_id": "acc-sz-001", "warranty_start": "2026-01-24", "warranty_end": "2028-01-23"}', 'USR0001', '2026-01-24 12:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260131o7p8', 'asset', 'AST-SZ-202601310002', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'pending', '深圳项目扩容服务器待验收转固', '{"asset_name": "扩容服务器组", "asset_code": "AST-SZ-2026-002", "asset_value": 80000, "depreciation_years": 8, "depreciation_method": "双倍余额递减法"}', 'USR0001', '2026-01-31 09:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260117q9r0', 'asset', 'AST-BJ-202601170001', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'active', '北京项目产线控制系统资产', '{"asset_name": "产线控制系统（既有）", "asset_code": "AST-BJ-2026-001", "asset_value": 120000, "depreciation_years": 8, "depreciation_method": "双倍余额递减法", "acceptance_id": "acc-bj-001", "warranty_start": "2026-01-17", "warranty_end": "2029-01-16"}', 'USR0001', '2026-01-17 11:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD260126s1t2', 'asset', 'AST-BJ-202601260002', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'pending', '北京项目升级配件待验收转固', '{"asset_name": "升级配件模块", "asset_code": "AST-BJ-2026-002", "asset_value": 25000, "depreciation_years": 5, "depreciation_method": "直线法"}', 'USR0001', '2026-01-26 10:00:00')
ON DUPLICATE KEY UPDATE field_doc_no = VALUES(field_doc_no);

-- ========== 采购订单 ==========
INSERT INTO purchase_orders (id, order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO260110a1b2', 'PO202601100001', 'SUP-001', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', 'approved', '2026-01-10 00:00:00', '2026-01-20 00:00:00', 125000.00, 'CNY', '上海项目主批次原材料采购', 'USR0001', '2026-01-10 09:00:00')
ON DUPLICATE KEY UPDATE order_no = VALUES(order_no);

INSERT INTO purchase_orders (id, order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO260112c3d4', 'PO202601120001', 'SUP-002', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'approved', '2026-01-12 00:00:00', '2026-01-22 00:00:00', 85000.00, 'CNY', '上海项目A区批次电子元器件采购', 'USR0001', '2026-01-12 10:00:00')
ON DUPLICATE KEY UPDATE order_no = VALUES(order_no);

INSERT INTO purchase_orders (id, order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO260115e5f6', 'PO202601150001', 'SUP-003', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'approved', '2026-01-15 00:00:00', '2026-01-25 00:00:00', 210000.00, 'CNY', '深圳项目PCB板采购', 'USR0001', '2026-01-15 11:00:00')
ON DUPLICATE KEY UPDATE order_no = VALUES(order_no);

INSERT INTO purchase_orders (id, order_no, supplier_id, project_id, batch_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO260118g7h8', 'PO202601180001', 'SUP-004', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'approved', '2026-01-18 00:00:00', '2026-01-28 00:00:00', 350000.00, 'CNY', '北京项目产线控制系统配件采购', 'USR0001', '2026-01-18 14:00:00')
ON DUPLICATE KEY UPDATE order_no = VALUES(order_no);

-- ========== 采购订单明细 ==========
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260110a1b2', 'PO260110a1b2', 'MAT-001', 100, 500.00, 50000.00, 'LOT-MAT-001', '2026-01-20 00:00:00', '2026-01-10 09:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260110c3d4', 'PO260110a1b2', 'MAT-002', 150, 500.00, 75000.00, 'LOT-MAT-002', '2026-01-20 00:00:00', '2026-01-10 09:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260112e5f6', 'PO260112c3d4', 'MAT-008', 200, 250.00, 50000.00, 'LOT-MAT-008', '2026-01-22 00:00:00', '2026-01-12 10:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260112g7h8', 'PO260112c3d4', 'MAT-009', 100, 350.00, 35000.00, 'LOT-MAT-009', '2026-01-22 00:00:00', '2026-01-12 10:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260115i9j0', 'PO260115e5f6', 'MAT-008', 500, 300.00, 150000.00, 'LOT-MAT-008-SZ', '2026-01-25 00:00:00', '2026-01-15 11:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260115k1l2', 'PO260115e5f6', 'MAT-007', 300, 200.00, 60000.00, 'LOT-MAT-007-SZ', '2026-01-25 00:00:00', '2026-01-15 11:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260118m3n4', 'PO260118g7h8', 'MAT-003', 50, 3000.00, 150000.00, 'LOT-MAT-003-BJ', '2026-01-28 00:00:00', '2026-01-18 14:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at)
VALUES ('POI260118o5p6', 'PO260118g7h8', 'MAT-010', 100, 2000.00, 200000.00, 'LOT-MAT-010-BJ', '2026-01-28 00:00:00', '2026-01-18 14:00:00');

-- ========== 生产工单 ==========
INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('MO260115a1b2', 'MO202601150001', 'PROD-001', NULL, 'c1234567-89ab-cdef-0123-456789abcde1', 'PRJ260101a1b2', 'BAT260115g7h8', 'completed', 50, 50, '2026-01-15 00:00:00', '2026-01-25 00:00:00', '上海项目主批次生产', 'USR0001', '2026-01-15 08:00:00');

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('MO260116c3d4', 'MO202601160001', 'PROD-001', NULL, 'c1234567-89ab-cdef-0123-456789abcde2', 'PRJ260101a1b2', 'BAT260115i9j0', 'in_progress', 20, 15, '2026-01-16 00:00:00', '2026-01-26 00:00:00', '上海项目A区批次生产', 'USR0001', '2026-01-16 08:00:00');

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('MO260117e5f6', 'MO202601170001', 'PROD-001', NULL, 'c1234567-89ab-cdef-0123-456789abcde3', 'PRJ260101a1b2', 'BAT260115k1l2', 'planned', 30, 0, '2026-01-17 00:00:00', '2026-01-27 00:00:00', '上海项目B区批次生产', 'USR0001', '2026-01-17 08:00:00');

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('MO260120g7h8', 'MO202601200001', 'PROD-002', NULL, 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', 'in_progress', 100, 60, '2026-01-20 00:00:00', '2026-01-30 00:00:00', '深圳项目PCB板生产', 'USR0001', '2026-01-20 08:00:00');

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('MO260110i9j0', 'MO202601100001', 'PROD-010', NULL, 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 'completed', 1, 1, '2026-01-10 00:00:00', '2026-01-20 00:00:00', '北京项目产线控制系统生产', 'USR0001', '2026-01-10 08:00:00');

-- ========== 报工记录 ==========
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('WR260120a1b2', 'MO260115a1b2', 1, 50, '第一道工序完成', 'USR0001', '2026-01-20 17:00:00');

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('WR260121c3d4', 'MO260116c3d4', 1, 15, '第一道工序完成15件', 'USR0001', '2026-01-21 17:00:00');

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('WR260125e5f6', 'MO260120g7h8', 1, 60, '第一道工序完成60件', 'USR0001', '2026-01-25 17:00:00');

INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at)
VALUES ('WR260115g7h8', 'MO260110i9j0', 1, 1, '产线控制系统组装完成', 'USR0001', '2026-01-15 17:00:00');

-- ========== 销售订单 ==========
INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO260120a1b2', 'SO202601200001', 'CUST-001', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'confirmed', 180000.00, 'CNY', '上海项目A区智能控制器销售', 'USR0001', '2026-01-20 10:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO260122c3d4', 'SO202601220001', 'CUST-002', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'confirmed', 320000.00, 'CNY', '深圳项目PCB板销售', 'USR0001', '2026-01-22 11:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, project_id, batch_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO260115e5f6', 'SO202601150001', 'CUST-003', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'confirmed', 580000.00, 'CNY', '北京项目产线控制系统销售', 'USR0001', '2026-01-15 14:00:00');

-- ========== 销售订单明细 ==========
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('SOI260120a1b2', 'SO260120a1b2', 'PROD-001', 10, 18000.00, 180000.00);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('SOI260122c3d4', 'SO260122c3d4', 'PROD-002', 80, 4000.00, 320000.00);

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('SOI260115e5f6', 'SO260115e5f6', 'PROD-010', 1, 580000.00, 580000.00);

-- ========== 合同 ==========
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260110a1b2', 'PC202601100001', '上海项目主批次原材料采购合同', 'purchase', 'procurement', 'purchase_order', 'PO260110a1b2', 'supplier', 'SUP-001', NULL, 'c1234567-89ab-cdef-0123-456789abcde1', 'PRJ260101a1b2', 'BAT260115g7h8', 125000.00, 'CNY', 'signed', '2026-01-10 00:00:00', '2026-01-10 00:00:00', '2026-12-31 00:00:00', '采购合同已签署', 'USR0001', '2026-01-10 09:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260120c3d4', 'SC202601200001', '上海项目A区智能控制器销售合同', 'sales', 'shipping', 'sales_order', 'SO260120a1b2', 'customer', 'CUST-001', NULL, 'c1234567-89ab-cdef-0123-456789abcde2', 'PRJ260101a1b2', 'BAT260115i9j0', 180000.00, 'CNY', 'signed', '2026-01-20 00:00:00', '2026-01-20 00:00:00', '2026-12-31 00:00:00', '销售合同已签署', 'USR0001', '2026-01-20 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260115e5f6', 'PC202601150001', '深圳项目PCB板采购合同', 'purchase', 'procurement', 'purchase_order', 'PO260115e5f6', 'supplier', 'SUP-003', NULL, 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', 210000.00, 'CNY', 'signed', '2026-01-15 00:00:00', '2026-01-15 00:00:00', '2026-12-31 00:00:00', '采购合同已签署', 'USR0001', '2026-01-15 11:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260122g7h8', 'SC202601220001', '深圳项目PCB板销售合同', 'sales', 'shipping', 'sales_order', 'SO260122c3d4', 'customer', 'CUST-002', NULL, 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', 320000.00, 'CNY', 'signed', '2026-01-22 00:00:00', '2026-01-22 00:00:00', '2026-12-31 00:00:00', '销售合同已签署', 'USR0001', '2026-01-22 11:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260118i9j0', 'PC202601180001', '北京项目产线控制系统配件采购合同', 'purchase', 'procurement', 'purchase_order', 'PO260118g7h8', 'supplier', 'SUP-004', NULL, 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 350000.00, 'CNY', 'signed', '2026-01-18 00:00:00', '2026-01-18 00:00:00', '2026-12-31 00:00:00', '采购合同已签署', 'USR0001', '2026-01-18 14:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, material_id, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at)
VALUES ('CT260115k1l2', 'SC202601150001', '北京项目产线控制系统销售合同', 'sales', 'shipping', 'sales_order', 'SO260115e5f6', 'customer', 'CUST-003', NULL, 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 580000.00, 'CNY', 'signed', '2026-01-15 00:00:00', '2026-01-15 00:00:00', '2026-12-31 00:00:00', '销售合同已签署', 'USR0001', '2026-01-15 14:00:00');

-- ========== 发货单 ==========
INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, remark, created_by, created_at)
VALUES ('SHP260122a1b2', 'SHP202601220001', 'SO260120a1b2', 'c1234567-89ab-cdef-0123-456789abcde2', 'PRJ260101a1b2', 'BAT260115i9j0', '顺丰速运', 'SF1234567890', 'delivered', '2026-01-22 10:00:00', '2026-01-24 18:00:00', '2026-01-24 14:30:00', '上海项目A区智能控制器发货', 'USR0001', '2026-01-22 09:00:00');

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, remark, created_by, created_at)
VALUES ('SHP260124c3d4', 'SHP202601240001', 'SO260122c3d4', 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', '德邦物流', 'DB0987654321', 'in_transit', '2026-01-24 11:00:00', '2026-01-26 18:00:00', NULL, '深圳项目PCB板发货', 'USR0001', '2026-01-24 10:00:00');

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, remark, created_by, created_at)
VALUES ('SHP260118e5f6', 'SHP202601180001', 'SO260115e5f6', 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', '京东物流', 'JD1122334455', 'delivered', '2026-01-18 15:00:00', '2026-01-20 18:00:00', '2026-01-20 13:00:00', '北京项目产线控制系统发货', 'USR0001', '2026-01-18 14:00:00');

-- ========== 发货轨迹 ==========
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260122a1b2', 'SHP260122a1b2', 'created', '上海仓库', '发货单已创建', '2026-01-22 09:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260122c3d4', 'SHP260122a1b2', 'shipped', '上海仓库', '已发货', '2026-01-22 10:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260123e5f6', 'SHP260122a1b2', 'in_transit', '南京中转站', '运输中', '2026-01-23 08:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260124g7h8', 'SHP260122a1b2', 'delivered', '上海客户现场', '已签收', '2026-01-24 14:30:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260124i9j0', 'SHP260124c3d4', 'created', '深圳仓库', '发货单已创建', '2026-01-24 10:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260124k1l2', 'SHP260124c3d4', 'shipped', '深圳仓库', '已发货', '2026-01-24 11:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260125m3n4', 'SHP260124c3d4', 'in_transit', '广州中转站', '运输中', '2026-01-25 09:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260118o5p6', 'SHP260118e5f6', 'created', '北京仓库', '发货单已创建', '2026-01-18 14:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260118q7r8', 'SHP260118e5f6', 'shipped', '北京仓库', '已发货', '2026-01-18 15:00:00');

INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at)
VALUES ('ST260120s9t0', 'SHP260118e5f6', 'delivered', '北京客户现场', '已签收', '2026-01-20 13:00:00');

-- ========== 签收回单 ==========
INSERT INTO delivery_receipts (id, receipt_no, shipment_id, sales_order_id, customer_id, correlation_id, project_id, batch_id, status, sign_method, signer_name, signer_phone, signer_role, signed_at, received_quantity, exception_quantity, package_count, cargo_condition, sign_location, remark, created_by, created_at)
VALUES ('DR260124a1b2', 'DR202601240001', 'SHP260122a1b2', 'SO260120a1b2', 'CUST-001', 'c1234567-89ab-cdef-0123-456789abcde2', 'PRJ260101a1b2', 'BAT260115i9j0', 'confirmed', 'manual', '王经理', '13900139001', '采购经理', '2026-01-24 14:30:00', 10, 0, 2, 'intact', '上海A区产线', '货物完好，已签收', 'USR0001', '2026-01-24 14:30:00');

INSERT INTO delivery_receipts (id, receipt_no, shipment_id, sales_order_id, customer_id, correlation_id, project_id, batch_id, status, sign_method, signer_name, signer_phone, signer_role, signed_at, received_quantity, exception_quantity, package_count, cargo_condition, sign_location, remark, created_by, created_at)
VALUES ('DR260120c3d4', 'DR202601200001', 'SHP260118e5f6', 'SO260115e5f6', 'CUST-003', 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 'confirmed', 'manual', '赵主任', '13900139003', '设备主管', '2026-01-20 13:00:00', 1, 0, 1, 'intact', '北京厂区B栋', '产线控制系统已签收', 'USR0001', '2026-01-20 13:00:00');

-- ========== 发票 ==========
INSERT INTO invoices (id, invoice_no, invoice_type, invoice_kind, invoice_direction, amount_excl_tax, buyer_name, buyer_tax_no, seller_name, seller_tax_no, total_amount, tax_rate, tax_amount, currency, status, issue_date, due_date, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, created_by, created_at)
VALUES ('INV260125a1b2', 'INV202601250001', 'sales', 'digital_normal', 'sales', 159292.04, 'Customer A', '91110000MA001A001X', '智造科技有限公司', '91310000MA001B002Y', 180000.00, 0.13, 20707.96, 'CNY', 'sent', '2026-01-25 00:00:00', '2026-02-25 00:00:00', 'sales_order', 'SO260120a1b2', 'c1234567-89ab-cdef-0123-456789abcde2', 'PRJ260101a1b2', 'BAT260115i9j0', 'CUST-001', 'USR0001', '2026-01-25 10:00:00');

INSERT INTO invoices (id, invoice_no, invoice_type, invoice_kind, invoice_direction, amount_excl_tax, buyer_name, buyer_tax_no, seller_name, seller_tax_no, total_amount, tax_rate, tax_amount, currency, status, issue_date, due_date, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, created_by, created_at)
VALUES ('INV260126c3d4', 'INV202601260001', 'sales', 'digital_normal', 'sales', 283185.84, 'Customer B', '91440000MA002A001X', '智造科技有限公司', '91310000MA001B002Y', 320000.00, 0.13, 36814.16, 'CNY', 'sent', '2026-01-26 00:00:00', '2026-02-26 00:00:00', 'sales_order', 'SO260122c3d4', 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', 'CUST-002', 'USR0001', '2026-01-26 11:00:00');

INSERT INTO invoices (id, invoice_no, invoice_type, invoice_kind, invoice_direction, amount_excl_tax, buyer_name, buyer_tax_no, seller_name, seller_tax_no, total_amount, tax_rate, tax_amount, currency, status, issue_date, due_date, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, created_by, created_at)
VALUES ('INV260120e5f6', 'INV202601200001', 'sales', 'digital_normal', 'sales', 513274.34, 'Customer C', '91320000MA003A001X', '智造科技有限公司', '91310000MA001B002Y', 580000.00, 0.13, 66725.66, 'CNY', 'paid', '2026-01-20 00:00:00', '2026-02-20 00:00:00', 'sales_order', 'SO260115e5f6', 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 'CUST-003', 'USR0001', '2026-01-20 15:00:00');

-- ========== 发票明细 ==========
INSERT INTO invoice_items (id, invoice_id, line_no, goods_name, spec_model, unit, quantity, unit_price, amount, tax_rate, tax_amount, created_at)
VALUES ('II260125a1b2', 'INV260125a1b2', 1, '智能控制器 V3', 'V3.0', 'PCS', 10, 18000.00, 180000.00, 0.13, 20707.96, '2026-01-25 10:00:00');

INSERT INTO invoice_items (id, invoice_id, line_no, goods_name, spec_model, unit, quantity, unit_price, amount, tax_rate, tax_amount, created_at)
VALUES ('II260126c3d4', 'INV260126c3d4', 1, '电子控制板', 'v2.1', 'PCS', 80, 4000.00, 320000.00, 0.13, 36814.16, '2026-01-26 11:00:00');

INSERT INTO invoice_items (id, invoice_id, line_no, goods_name, spec_model, unit, quantity, unit_price, amount, tax_rate, tax_amount, created_at)
VALUES ('II260120e5f6', 'INV260120e5f6', 1, '智能传感器模块', '集成式', 'PCS', 1, 580000.00, 580000.00, 0.13, 66725.66, '2026-01-20 15:00:00');

-- ========== 付款单 ==========
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('PAY260130a1b2', 'PAY202601300001', 'INV260120e5f6', 580000.00, 'bank_transfer', '2026-01-30 10:00:00', '北京项目产线控制系统已付款', 'USR0001', '2026-01-30 10:00:00');

-- ========== 出库单 ==========
INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('OO260122a1b2', 'OB202601220001', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', 'MAT-001', 'WH-003', 10, 'LOT-MAT-001', 'completed', '上海项目A区智能控制器出库', 'USR0001', '2026-01-22 08:00:00');

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('OO260124c3d4', 'OB202601240001', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', 'MAT-008', 'WH-003', 80, 'LOT-MAT-008-SZ', 'completed', '深圳项目PCB板出库', 'USR0001', '2026-01-24 09:00:00');

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('OO260118e5f6', 'OB202601180001', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', 'MAT-010', 'WH-003', 1, 'LOT-MAT-010-BJ', 'completed', '北京项目产线控制系统出库', 'USR0001', '2026-01-18 13:00:00');

-- ========== 质量检验 ==========
INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, is_report_generated, remark, created_at)
VALUES ('QI260120a1b2', 'QI202601200001', 'QT-003', 'IQC', 'purchase_order', 'PO260110a1b2', 'c1234567-89ab-cdef-0123-456789abcde1', 'PRJ260101a1b2', 'BAT260115g7h8', 'pass', 0, 'USR0001', '2026-01-20 16:00:00', 1, '上海项目主批次来料检验合格', '2026-01-20 16:00:00');

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, is_report_generated, remark, created_at)
VALUES ('QI260125c3d4', 'QI202601250001', 'QT-002', 'FQC', 'production_order', 'MO260115a1b2', 'c1234567-89ab-cdef-0123-456789abcde1', 'PRJ260101a1b2', 'BAT260115g7h8', 'pass', 0, 'USR0001', '2026-01-25 17:00:00', 1, '上海项目主批次成品检验合格', '2026-01-25 17:00:00');

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, is_report_generated, remark, created_at)
VALUES ('QI260122e5f6', 'QI202601220001', 'QT-003', 'IQC', 'purchase_order', 'PO260115e5f6', 'c1234567-89ab-cdef-0123-456789abcde4', 'PRJ260105c3d4', 'BAT260120m3n4', 'pass', 2, 'USR0001', '2026-01-22 16:00:00', 1, '深圳项目PCB板来料检验，2件轻微划痕', '2026-01-22 16:00:00');

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id, inspection_date, is_report_generated, remark, created_at)
VALUES ('QI260115g7h8', 'QI202601150001', 'QT-002', 'FQC', 'production_order', 'MO260110i9j0', 'c1234567-89ab-cdef-0123-456789abcde5', 'PRJ260108e5f6', 'BAT260110o5p6', 'pass', 0, 'USR0001', '2026-01-15 17:00:00', 1, '北京项目产线控制系统成品检验合格', '2026-01-15 17:00:00');

-- ========== 库存流水 ==========
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260120a1b2', 'IT202601200001', 'MAT-001', 'WH-002', 'LOT-MAT-001', 'receipt', 100, 0, 100, 'purchase_order', 'PO260110a1b2', 'PO202601100001', 'PRJ260101a1b2', 'c1234567-89ab-cdef-0123-456789abcde1', 'BAT260115g7h8', 'USR0001', '2026-01-20 15:00:00');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260122c3d4', 'IT202601220001', 'MAT-001', 'WH-003', 'LOT-MAT-001', 'issue', 10, 100, 90, 'outbound_order', 'OO260122a1b2', 'OB202601220001', 'PRJ260101a1b2', 'c1234567-89ab-cdef-0123-456789abcde2', 'BAT260115i9j0', 'USR0001', '2026-01-22 08:00:00');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260122e5f6', 'IT202601220002', 'MAT-008', 'WH-002', 'LOT-MAT-008-SZ', 'receipt', 500, 0, 500, 'purchase_order', 'PO260115e5f6', 'PO202601150001', 'PRJ260105c3d4', 'c1234567-89ab-cdef-0123-456789abcde4', 'BAT260120m3n4', 'USR0001', '2026-01-22 15:00:00');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260124g7h8', 'IT202601240001', 'MAT-008', 'WH-003', 'LOT-MAT-008-SZ', 'issue', 80, 500, 420, 'outbound_order', 'OO260124c3d4', 'OB202601240001', 'PRJ260105c3d4', 'c1234567-89ab-cdef-0123-456789abcde4', 'BAT260120m3n4', 'USR0001', '2026-01-24 09:00:00');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260118i9j0', 'IT202601180001', 'MAT-010', 'WH-002', 'LOT-MAT-010-BJ', 'receipt', 100, 0, 100, 'purchase_order', 'PO260118g7h8', 'PO202601180001', 'PRJ260108e5f6', 'c1234567-89ab-cdef-0123-456789abcde5', 'BAT260110o5p6', 'USR0001', '2026-01-18 15:00:00');

INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, project_id, correlation_id, batch_id, created_by, created_at)
VALUES ('IT260118k1l2', 'IT202601180002', 'MAT-010', 'WH-003', 'LOT-MAT-010-BJ', 'issue', 1, 100, 99, 'outbound_order', 'OO260118e5f6', 'OB202601180001', 'PRJ260108e5f6', 'c1234567-89ab-cdef-0123-456789abcde5', 'BAT260110o5p6', 'USR0001', '2026-01-18 13:00:00');

-- ========== BOM主表 ==========
INSERT INTO boms (id, product_id, bom_no, bom_type, industry_type, project_id, batch_id, correlation_id, version, is_active, status, material_cost, labor_cost, overhead_cost, total_cost, currency, created_at)
VALUES ('BOM260115a1b2', 'PROD-001', 'BOM-20260115-001', 'mbom', 'manufacturing', 'PRJ260101a1b2', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcde1', '1.0', true, 'approved', 50000.00, 15000.00, 5000.00, 70000.00, 'CNY', '2026-01-15 08:00:00');

INSERT INTO boms (id, product_id, bom_no, bom_type, industry_type, project_id, batch_id, correlation_id, version, is_active, status, material_cost, labor_cost, overhead_cost, total_cost, currency, created_at)
VALUES ('BOM260116c3d4', 'PROD-001', 'BOM-20260116-001', 'mbom', 'manufacturing', 'PRJ260101a1b2', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcde2', '1.0', true, 'approved', 20000.00, 6000.00, 2000.00, 28000.00, 'CNY', '2026-01-16 08:00:00');

INSERT INTO boms (id, product_id, bom_no, bom_type, industry_type, project_id, batch_id, correlation_id, version, is_active, status, material_cost, labor_cost, overhead_cost, total_cost, currency, created_at)
VALUES ('BOM260117e5f6', 'PROD-001', 'BOM-20260117-001', 'mbom', 'manufacturing', 'PRJ260101a1b2', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcde3', '1.0', true, 'approved', 30000.00, 9000.00, 3000.00, 42000.00, 'CNY', '2026-01-17 08:00:00');

INSERT INTO boms (id, product_id, bom_no, bom_type, industry_type, project_id, batch_id, correlation_id, version, is_active, status, material_cost, labor_cost, overhead_cost, total_cost, currency, created_at)
VALUES ('BOM260120g7h8', 'PROD-002', 'BOM-20260120-001', 'mbom', 'manufacturing', 'PRJ260105c3d4', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcde4', '1.0', true, 'approved', 120000.00, 36000.00, 12000.00, 168000.00, 'CNY', '2026-01-20 08:00:00');

INSERT INTO boms (id, product_id, bom_no, bom_type, industry_type, project_id, batch_id, correlation_id, version, is_active, status, material_cost, labor_cost, overhead_cost, total_cost, currency, created_at)
VALUES ('BOM260110i9j0', 'PROD-010', 'BOM-20260110-001', 'mbom', 'manufacturing', 'PRJ260108e5f6', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcde5', '1.0', true, 'approved', 350000.00, 105000.00, 35000.00, 490000.00, 'CNY', '2026-01-10 08:00:00');

-- ========== BOM子系统 ==========
INSERT INTO bom_subsystems (id, bom_id, subsystem_code, subsystem_name, description, sort_order, created_at)
VALUES ('SUB260115a1b2', 'BOM260115a1b2', 'SUB-001', '主控模块', '智能控制器主控模块', 1, '2026-01-15 08:00:00');

INSERT INTO bom_subsystems (id, bom_id, subsystem_code, subsystem_name, description, sort_order, created_at)
VALUES ('SUB260115c3d4', 'BOM260115a1b2', 'SUB-002', '电源模块', '电源管理模块', 2, '2026-01-15 08:00:00');

INSERT INTO bom_subsystems (id, bom_id, subsystem_code, subsystem_name, description, sort_order, created_at)
VALUES ('SUB260120e5f6', 'BOM260120g7h8', 'SUB-003', 'PCB核心板', 'PCB板核心处理模块', 1, '2026-01-20 08:00:00');

-- ========== BOM明细 ==========
INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260115a1b2', 'BOM260115a1b2', 'SUB260115a1b2', 'MAT-009', 'part', 'ITEM-001', 2, 'PCS', 350.00, 700.00, 0.02, 'assembly', 1, '2026-01-15 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260115c3d4', 'BOM260115a1b2', 'SUB260115a1b2', 'MAT-008', 'part', 'ITEM-002', 1, 'PCS', 250.00, 250.00, 0.01, 'assembly', 2, '2026-01-15 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260115e5f6', 'BOM260115a1b2', 'SUB260115c3d4', 'MAT-007', 'part', 'ITEM-003', 5, 'PCS', 200.00, 1000.00, 0.03, 'wiring', 3, '2026-01-15 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260115g7h8', 'BOM260115a1b2', NULL, 'MAT-001', 'part', 'ITEM-004', 10, 'PCS', 500.00, 5000.00, 0.05, 'fabrication', 4, '2026-01-15 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260120a1b2', 'BOM260120g7h8', 'SUB260120e5f6', 'MAT-008', 'part', 'ITEM-005', 80, 'PCS', 300.00, 24000.00, 0.02, 'smt', 1, '2026-01-20 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260120c3d4', 'BOM260120g7h8', 'SUB260120e5f6', 'MAT-009', 'part', 'ITEM-006', 80, 'PCS', 350.00, 28000.00, 0.02, 'smt', 2, '2026-01-20 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260120e5f6', 'BOM260120g7h8', NULL, 'MAT-007', 'part', 'ITEM-007', 160, 'PCS', 200.00, 32000.00, 0.03, 'wiring', 3, '2026-01-20 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260110a1b2', 'BOM260110i9j0', NULL, 'MAT-003', 'part', 'ITEM-008', 5, 'PCS', 3000.00, 15000.00, 0.01, 'machining', 1, '2026-01-10 08:00:00');

INSERT INTO bom_items (id, bom_id, subsystem_id, material_id, item_type, item_no, quantity, unit, unit_price, total_price, scrap_rate, process_stage, sort_order, created_at)
VALUES ('BI260110c3d4', 'BOM260110i9j0', NULL, 'MAT-010', 'part', 'ITEM-009', 20, 'PCS', 2000.00, 40000.00, 0.02, 'assembly', 2, '2026-01-10 08:00:00');

-- ========== BOM工艺路线 ==========
INSERT INTO bom_routes (id, bom_id, route_code, route_name, description, total_minutes, created_at)
VALUES ('RT260115a1b2', 'BOM260115a1b2', 'RT-001', '标准组装路线', '智能控制器标准组装工艺', 240, '2026-01-15 08:00:00');

INSERT INTO bom_routes (id, bom_id, route_code, route_name, description, total_minutes, created_at)
VALUES ('RT260120a1b2', 'BOM260120g7h8', 'RT-002', 'PCB贴片路线', 'PCB板SMT贴片工艺', 180, '2026-01-20 08:00:00');

INSERT INTO bom_routes (id, bom_id, route_code, route_name, description, total_minutes, created_at)
VALUES ('RT260110a1b2', 'BOM260110i9j0', 'RT-003', '精密加工路线', '产线控制系统精密加工工艺', 480, '2026-01-10 08:00:00');

-- ========== 补全付款单 ==========
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('PAY260126c3d4', 'PAY202601260001', 'INV260125a1b2', 180000.00, 'bank_transfer', '2026-01-26 10:00:00', '上海项目A区智能控制器已付款', 'USR0001', '2026-01-26 10:00:00');

INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at)
VALUES ('PAY260127e5f6', 'PAY202601270001', 'INV260126c3d4', 320000.00, 'bank_transfer', '2026-01-27 11:00:00', '深圳项目PCB板已付款', 'USR0001', '2026-01-27 11:00:00');

-- ========== 更新统计查询 ==========
SELECT '测试数据导入完成' AS message;
SELECT COUNT(*) AS project_count FROM projects WHERE code LIKE 'PROJ-%';
SELECT COUNT(*) AS batch_count FROM goods_batches WHERE lot_no LIKE 'LOT-%';
SELECT COUNT(*) AS field_doc_count FROM field_documents WHERE doc_no LIKE 'DR-%' OR doc_no LIKE 'INS-%' OR doc_no LIKE 'ACC-%' OR doc_no LIKE 'AST-%';
SELECT COUNT(*) AS purchase_order_count FROM purchase_orders WHERE order_no LIKE 'PO%';
SELECT COUNT(*) AS production_order_count FROM production_orders WHERE order_no LIKE 'MO%';
SELECT COUNT(*) AS sales_order_count FROM sales_orders WHERE order_no LIKE 'SO%';
SELECT COUNT(*) AS contract_count FROM contracts WHERE contract_no LIKE 'PC%' OR contract_no LIKE 'SC%';
SELECT COUNT(*) AS shipment_count FROM shipments WHERE shipment_no LIKE 'SHP%';
SELECT COUNT(*) AS invoice_count FROM invoices WHERE invoice_no LIKE 'INV%';
SELECT COUNT(*) AS payment_count FROM payments WHERE payment_no LIKE 'PAY%';
SELECT COUNT(*) AS outbound_order_count FROM outbound_orders WHERE outbound_order_no LIKE 'OB%';
SELECT COUNT(*) AS quality_inspection_count FROM quality_inspections WHERE inspection_no LIKE 'QI%';
SELECT COUNT(*) AS inventory_transaction_count FROM inventory_transactions WHERE transaction_no LIKE 'IT%';