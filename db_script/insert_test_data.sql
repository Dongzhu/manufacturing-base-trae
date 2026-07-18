-- =============================================
-- 测试数据插入脚本
-- 使用方式：直接执行此脚本
-- 电力行业专用测试数据：视频监控/物联网/大数据/智能化/信息化领域
-- =============================================

-- 插入BOM测试数据（电力行业）
INSERT IGNORE INTO `boms` (`id`, `product_id`, `bom_no`, `version`, `status`, `effective_date`, `remark`, `created_by`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440009', 'BOM-VS-001-V1.0', 1, 'active', '2026-06-21 00:00:00', '110kV变电站视频监控系统BOM', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440010', 'BOM-IoT-001-V1.0', 1, 'active', '2026-06-22 00:00:00', '输电线路在线监测系统BOM', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440062', 'BOM-BD-001-V1.0', 1, 'active', '2026-06-23 00:00:00', '电力大数据分析平台BOM', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440064', 'BOM-IA-001-V1.0', 1, 'active', '2026-06-24 00:00:00', '智能巡检机器人系统BOM', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440066', 'BOM-IT-001-V1.0', 1, 'draft', NULL, '电力信息化管理平台BOM', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1);

-- 插入BOM子项测试数据（视频监控领域）
INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `product_id`, `item_no`, `quantity`, `unit`, `remark`, `sort_order`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOMI-001-1', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440004', NULL, 'VS-001-001', 5.0000, '台', '高清网络球型摄像机', 1, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-001-2', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440005', NULL, 'VS-001-002', 10.0000, '台', '高清网络枪型摄像机', 2, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-001-3', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440053', NULL, 'VS-001-003', 3.0000, '台', '工业以太网交换机', 3, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-001-4', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440054', NULL, 'VS-001-004', 2.0000, '台', '网络硬盘录像机', 4, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-001-5', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440055', NULL, 'VS-001-005', 1.0000, '套', '监控管理平台软件', 5, NOW(), NOW(), NULL, 1);

-- 插入BOM子项测试数据（物联网领域）
INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `product_id`, `item_no`, `quantity`, `unit`, `remark`, `sort_order`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOMI-002-1', 'TEST-BOM-002', '10000000-0000-0000-0000-000000000004', NULL, 'IoT-001-001', 20.0000, '只', '智能温度传感器', 1, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-002-2', 'TEST-BOM-002', '10000000-0000-0000-0000-000000000007', NULL, 'IoT-001-002', 8.0000, '只', '在线监测传感器', 2, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-002-3', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440053', NULL, 'IoT-001-003', 4.0000, '台', '物联网网关', 3, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-002-4', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440040', NULL, 'IoT-001-004', 2.0000, '台', '大数据计算节点', 4, NOW(), NOW(), NULL, 1);

-- 插入BOM子项测试数据（大数据领域）
INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `product_id`, `item_no`, `quantity`, `unit`, `remark`, `sort_order`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOMI-003-1', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440040', NULL, 'BD-001-001', 5.0000, '台', '大数据计算节点', 1, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-003-2', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440041', NULL, 'BD-001-002', 8.0000, '台', '分布式存储节点', 2, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-003-3', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440042', NULL, 'BD-001-003', 2.0000, '台', 'GPU计算服务器', 3, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-003-4', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440050', NULL, 'BD-001-004', 2.0000, '台', '工业服务器', 4, NOW(), NOW(), NULL, 1);

-- 插入BOM子项测试数据（智能化领域）
INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `product_id`, `item_no`, `quantity`, `unit`, `remark`, `sort_order`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOMI-004-1', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440045', NULL, 'IA-001-001', 3.0000, '台', '智能巡检机器人', 1, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-004-2', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440046', NULL, 'IA-001-002', 3.0000, '个', '自动充电桩', 2, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-004-3', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440050', NULL, 'IA-001-003', 1.0000, '台', '工业服务器', 3, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-004-4', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440047', NULL, 'IA-001-004', 1.0000, '套', '巡检管理软件', 4, NOW(), NOW(), NULL, 1);

-- 插入BOM子项测试数据（信息化领域）
INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `product_id`, `item_no`, `quantity`, `unit`, `remark`, `sort_order`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('TEST-BOMI-005-1', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440050', NULL, 'IT-001-001', 4.0000, '台', '工业服务器', 1, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-005-2', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440053', NULL, 'IT-001-002', 6.0000, '台', '工业以太网交换机', 2, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-005-3', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440056', NULL, 'IT-001-003', 2.0000, '台', 'UPS不间断电源', 3, NOW(), NOW(), NULL, 1),
  ('TEST-BOMI-005-4', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440057', NULL, 'IT-001-004', 1.0000, '套', '电力ERP系统软件', 4, NOW(), NOW(), NULL, 1);

-- 插入外勤安装记录测试数据
INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `batch_id`, `correlation_id`, `status`, `ext_data`, `remark`, `created_by`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('f0000001-0000-0000-0000-000000000001', 'installations', 'INS-2026-SH01-001', 'a0000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000001', 'completed', '{"installer":"张工","equipment_count":10}', '上海自动化工厂一期设备安装完成', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000002', 'installations', 'INS-2026-SZ02-001', 'a0000001-0000-0000-0000-000000000002', NULL, 'c0000001-0000-0000-0000-000000000002', 'completed', '{"installer":"李工","equipment_count":5}', '深圳研发中心设备安装', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000003', 'installations', 'INS-2026-001-001', 'a1000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000003', 'in_progress', '{"installer":"王工","equipment_count":20}', '华东电网项目安装进行中', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000005', 'installations', 'INS-2026-002-001', 'a1000001-0000-0000-0000-000000000002', NULL, 'c0000001-0000-0000-0000-000000000005', 'completed', '{"installer":"赵工","equipment_count":15}', '华北电网项目设备安装', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1);

-- 插入外勤验收记录测试数据
INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `batch_id`, `correlation_id`, `status`, `ext_data`, `remark`, `created_by`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('f0000001-0000-0000-0000-000000000006', 'acceptances', 'ACC-2026-SH01-001', 'a0000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000006', 'approved', '{"acceptance_level":"A","issues":0}', '上海自动化工厂一期验收报告', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000007', 'acceptances', 'ACC-2026-SZ02-001', 'a0000001-0000-0000-0000-000000000002', NULL, 'c0000001-0000-0000-0000-000000000007', 'approved', '{"acceptance_level":"B","issues":1}', '深圳研发中心验收报告', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000008', 'acceptances', 'ACC-2026-001-001', 'a1000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000008', 'pending', '{"acceptance_level":null,"issues":null}', '华东电网项目验收待审核', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000009', 'acceptances', 'ACC-2026-002-001', 'a1000001-0000-0000-0000-000000000002', NULL, 'c0000001-0000-0000-0000-000000000009', 'approved', '{"acceptance_level":"A","issues":0}', '华北电网项目验收完成', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1);

-- 插入送货签收记录测试数据
INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `batch_id`, `correlation_id`, `status`, `ext_data`, `remark`, `created_by`, `created_at`, `updated_at`, `deleted_at`, `is_test_data`) VALUES
  ('f0000001-0000-0000-0000-000000000010', 'delivery-receipts', 'DR202601', 'a0000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000010', 'confirmed', '{"signer":"张经理","delivery_items":10}', '上海自动化工厂一期发货签收', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000011', 'delivery-receipts', 'DR202602', 'a0000001-0000-0000-0000-000000000002', NULL, 'c0000001-0000-0000-0000-000000000011', 'confirmed', '{"signer":"李经理","delivery_items":5}', '深圳研发中心设备签收', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1),
  ('f0000001-0000-0000-0000-000000000012', 'delivery-receipts', 'DR202603', 'a1000001-0000-0000-0000-000000000001', NULL, 'c0000001-0000-0000-0000-000000000012', 'draft', '{"signer":null,"delivery_items":20}', '华东电网项目待签收', '00000000-0000-0000-0000-000000000001', NOW(), NOW(), NULL, 1);

-- 插入报表模板测试数据
INSERT IGNORE INTO `custom_templates` (`id`, `template_code`, `template_name`, `entity_type`, `template_type`, `content`, `data_mapping`, `version`, `is_default`, `created_at`, `updated_at`, `is_test_data`) VALUES
  ('t0000001-0000-0000-0000-000000000001', 'REPORT-ACC-001', '项目验收报告模板', 'project', 'report', '{"title":"项目验收报告","sections":["项目信息","验收内容","验收结果","签字确认"]}', '{"project_name":"name","project_code":"code","customer":"customer_name"}', 1, 1, NOW(), NOW(), 1),
  ('t0000001-0000-0000-0000-000000000002', 'FORM-INST-001', '安装记录模板', 'field', 'form', '{"title":"设备安装记录","fields":["设备编号","安装位置","安装日期","安装人员"]}', '{"equipment_no":"ext_data.equipment_no","location":"ext_data.location","install_date":"ext_data.install_date","installer":"ext_data.installer"}', 1, 1, NOW(), NOW(), 1),
  ('t0000001-0000-0000-0000-000000000003', 'REPORT-QC-001', '质检报告模板', 'quality', 'report', '{"title":"质量检验报告","sections":["检验项目","检验标准","检验结果","处理意见"]}', '{"inspection_no":"inspection_no","result":"result","defect_count":"defect_count","inspector":"inspector_id"}', 1, 1, NOW(), NOW(), 1);

SELECT '测试数据插入完成' AS result;
