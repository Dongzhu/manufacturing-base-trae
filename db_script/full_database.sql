-- =============================================
-- 智造系统数据库完整脚本
-- 包含：表结构定义、测试数据、一键清除/添加测试数据脚本
-- =============================================

-- =============================================
-- 1. 表结构定义（主要业务表）
-- =============================================

-- BOM表
CREATE TABLE IF NOT EXISTS `boms` (
  `id` char(36) NOT NULL,
  `product_id` char(36) DEFAULT NULL,
  `bom_no` varchar(50) NOT NULL,
  `version` int DEFAULT '1',
  `status` varchar(20) NOT NULL DEFAULT 'draft',
  `effective_date` datetime(3) DEFAULT NULL,
  `remark` text,
  `created_by` char(36) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `is_test_data` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `bom_no` (`bom_no`),
  KEY `product_id` (`product_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- BOM子项表
CREATE TABLE IF NOT EXISTS `bom_items` (
  `id` char(36) NOT NULL,
  `bom_id` char(36) NOT NULL,
  `material_id` char(36) DEFAULT NULL,
  `product_id` char(36) DEFAULT NULL,
  `item_no` varchar(50) NOT NULL,
  `quantity` decimal(18,4) NOT NULL DEFAULT '0.0000',
  `unit` varchar(20) DEFAULT NULL,
  `remark` text,
  `sort_order` int DEFAULT '0',
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `is_test_data` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `bom_id` (`bom_id`),
  KEY `material_id` (`material_id`),
  KEY `product_id` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 外勤单据表（安装、验收、签收等）
CREATE TABLE IF NOT EXISTS `field_documents` (
  `id` char(36) NOT NULL,
  `module_type` varchar(30) NOT NULL,
  `doc_no` varchar(50) NOT NULL,
  `project_id` char(36) DEFAULT NULL,
  `batch_id` char(36) DEFAULT NULL,
  `correlation_id` char(36) NOT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'draft',
  `ext_data` json DEFAULT NULL,
  `remark` text,
  `created_by` char(36) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  `is_test_data` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `doc_no` (`doc_no`),
  KEY `module_type` (`module_type`),
  KEY `project_id` (`project_id`),
  KEY `correlation_id` (`correlation_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 自定义模板表
CREATE TABLE IF NOT EXISTS `custom_templates` (
  `id` char(36) NOT NULL,
  `template_code` varchar(50) NOT NULL,
  `template_name` varchar(100) NOT NULL,
  `entity_type` varchar(50) NOT NULL,
  `template_type` varchar(20) NOT NULL,
  `content` text NOT NULL,
  `data_mapping` json DEFAULT NULL,
  `version` int DEFAULT '1',
  `is_default` tinyint(1) DEFAULT '0',
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `is_test_data` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `template_code` (`template_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =============================================
-- 2. 测试数据插入脚本（电力行业专用）
-- =============================================

DELIMITER $$

CREATE PROCEDURE IF NOT EXISTS `insert_test_data`()
BEGIN
  -- 插入BOM测试数据（电力行业 - 视频监控/物联网/大数据/智能化/信息化）
  INSERT IGNORE INTO `boms` (`id`, `product_id`, `bom_no`, `version`, `status`, `remark`, `created_by`, `is_test_data`) VALUES
    ('TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440009', 'BOM-VS-001-V1.0', 1, 'active', '110kV变电站视频监控系统BOM', '00000000-0000-0000-0000-000000000001', 1),
    ('TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440010', 'BOM-IoT-001-V1.0', 1, 'active', '输电线路在线监测系统BOM', '00000000-0000-0000-0000-000000000001', 1),
    ('TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440062', 'BOM-BD-001-V1.0', 1, 'active', '电力大数据分析平台BOM', '00000000-0000-0000-0000-000000000001', 1),
    ('TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440064', 'BOM-IA-001-V1.0', 1, 'active', '智能巡检机器人系统BOM', '00000000-0000-0000-0000-000000000001', 1),
    ('TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440066', 'BOM-IT-001-V1.0', 1, 'draft', '电力信息化管理平台BOM', '00000000-0000-0000-0000-000000000001', 1);

  -- 插入BOM子项测试数据（视频监控领域）
  INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `item_no`, `quantity`, `unit`, `sort_order`, `is_test_data`) VALUES
    ('TEST-BOMI-001-1', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440004', 'VS-001-001', 5.0000, '台', 1, 1),
    ('TEST-BOMI-001-2', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440005', 'VS-001-002', 10.0000, '台', 2, 1),
    ('TEST-BOMI-001-3', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440053', 'VS-001-003', 3.0000, '台', 3, 1),
    ('TEST-BOMI-001-4', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440054', 'VS-001-004', 2.0000, '台', 4, 1),
    ('TEST-BOMI-001-5', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440055', 'VS-001-005', 1.0000, '套', 5, 1);

  -- 插入BOM子项测试数据（物联网领域）
  INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `item_no`, `quantity`, `unit`, `sort_order`, `is_test_data`) VALUES
    ('TEST-BOMI-002-1', 'TEST-BOM-002', '10000000-0000-0000-0000-000000000004', 'IoT-001-001', 20.0000, '只', 1, 1),
    ('TEST-BOMI-002-2', 'TEST-BOM-002', '10000000-0000-0000-0000-000000000007', 'IoT-001-002', 8.0000, '只', 2, 1),
    ('TEST-BOMI-002-3', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440053', 'IoT-001-003', 4.0000, '台', 3, 1),
    ('TEST-BOMI-002-4', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440040', 'IoT-001-004', 2.0000, '台', 4, 1);

  -- 插入BOM子项测试数据（大数据领域）
  INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `item_no`, `quantity`, `unit`, `sort_order`, `is_test_data`) VALUES
    ('TEST-BOMI-003-1', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440040', 'BD-001-001', 5.0000, '台', 1, 1),
    ('TEST-BOMI-003-2', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440041', 'BD-001-002', 8.0000, '台', 2, 1),
    ('TEST-BOMI-003-3', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440042', 'BD-001-003', 2.0000, '台', 3, 1),
    ('TEST-BOMI-003-4', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440050', 'BD-001-004', 2.0000, '台', 4, 1);

  -- 插入BOM子项测试数据（智能化领域）
  INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `item_no`, `quantity`, `unit`, `sort_order`, `is_test_data`) VALUES
    ('TEST-BOMI-004-1', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440045', 'IA-001-001', 3.0000, '台', 1, 1),
    ('TEST-BOMI-004-2', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440046', 'IA-001-002', 3.0000, '个', 2, 1),
    ('TEST-BOMI-004-3', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440050', 'IA-001-003', 1.0000, '台', 3, 1),
    ('TEST-BOMI-004-4', 'TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440047', 'IA-001-004', 1.0000, '套', 4, 1);

  -- 插入BOM子项测试数据（信息化领域）
  INSERT IGNORE INTO `bom_items` (`id`, `bom_id`, `material_id`, `item_no`, `quantity`, `unit`, `sort_order`, `is_test_data`) VALUES
    ('TEST-BOMI-005-1', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440050', 'IT-001-001', 4.0000, '台', 1, 1),
    ('TEST-BOMI-005-2', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440053', 'IT-001-002', 6.0000, '台', 2, 1),
    ('TEST-BOMI-005-3', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440056', 'IT-001-003', 2.0000, '台', 3, 1),
    ('TEST-BOMI-005-4', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440057', 'IT-001-004', 1.0000, '套', 4, 1);

  -- 插入外勤安装记录测试数据
  INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `correlation_id`, `status`, `remark`, `created_by`, `is_test_data`) VALUES
    ('f0000001-0000-0000-0000-000000000001', 'installations', 'INS-2026-SH01-001', 'a0000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000001', 'completed', '上海自动化工厂一期设备安装完成', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000002', 'installations', 'INS-2026-SZ02-001', 'a0000001-0000-0000-0000-000000000002', 'c0000001-0000-0000-0000-000000000002', 'completed', '深圳研发中心设备安装', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000003', 'installations', 'INS-2026-001-001', 'a1000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000003', 'in_progress', '华东电网项目安装进行中', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000005', 'installations', 'INS-2026-002-001', 'a1000001-0000-0000-0000-000000000002', 'c0000001-0000-0000-0000-000000000005', 'completed', '华北电网项目设备安装', '00000000-0000-0000-0000-000000000001', 1);

  -- 插入外勤验收记录测试数据
  INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `correlation_id`, `status`, `remark`, `created_by`, `is_test_data`) VALUES
    ('f0000001-0000-0000-0000-000000000006', 'acceptances', 'ACC-2026-SH01-001', 'a0000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000006', 'approved', '上海自动化工厂一期验收报告', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000007', 'acceptances', 'ACC-2026-SZ02-001', 'a0000001-0000-0000-0000-000000000002', 'c0000001-0000-0000-0000-000000000007', 'approved', '深圳研发中心验收报告', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000008', 'acceptances', 'ACC-2026-001-001', 'a1000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000008', 'pending', '华东电网项目验收待审核', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000009', 'acceptances', 'ACC-2026-002-001', 'a1000001-0000-0000-0000-000000000002', 'c0000001-0000-0000-0000-000000000009', 'approved', '华北电网项目验收完成', '00000000-0000-0000-0000-000000000001', 1);

  -- 插入送货签收记录测试数据
  INSERT IGNORE INTO `field_documents` (`id`, `module_type`, `doc_no`, `project_id`, `correlation_id`, `status`, `remark`, `created_by`, `is_test_data`) VALUES
    ('f0000001-0000-0000-0000-000000000010', 'delivery-receipts', 'DR202601', 'a0000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000010', 'confirmed', '上海自动化工厂一期发货签收', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000011', 'delivery-receipts', 'DR202602', 'a0000001-0000-0000-0000-000000000002', 'c0000001-0000-0000-0000-000000000011', 'confirmed', '深圳研发中心设备签收', '00000000-0000-0000-0000-000000000001', 1),
    ('f0000001-0000-0000-0000-000000000012', 'delivery-receipts', 'DR202603', 'a1000001-0000-0000-0000-000000000001', 'c0000001-0000-0000-0000-000000000012', 'draft', '华东电网项目待签收', '00000000-0000-0000-0000-000000000001', 1);

  -- 插入报表模板测试数据
  INSERT IGNORE INTO `custom_templates` (`id`, `template_code`, `template_name`, `entity_type`, `template_type`, `content`, `version`, `is_default`, `is_test_data`) VALUES
    ('t0000001-0000-0000-0000-000000000001', 'REPORT-ACC-001', '项目验收报告模板', 'project', 'report', '{"title":"项目验收报告","sections":["项目信息","验收内容","验收结果","签字确认"]}', 1, 1, 1),
    ('t0000001-0000-0000-0000-000000000002', 'FORM-INST-001', '安装记录模板', 'field', 'form', '{"title":"设备安装记录","fields":["设备编号","安装位置","安装日期","安装人员"]}', 1, 1, 1),
    ('t0000001-0000-0000-0000-000000000003', 'REPORT-QC-001', '质检报告模板', 'quality', 'report', '{"title":"质量检验报告","sections":["检验项目","检验标准","检验结果","处理意见"]}', 1, 1, 1);

END$$

DELIMITER ;

-- =============================================
-- 3. 清除测试数据脚本
-- =============================================

DELIMITER $$

CREATE PROCEDURE IF NOT EXISTS `clear_test_data`()
BEGIN
  DELETE FROM `bom_items` WHERE `is_test_data` = 1;
  DELETE FROM `boms` WHERE `is_test_data` = 1;
  DELETE FROM `field_documents` WHERE `is_test_data` = 1;
  DELETE FROM `custom_templates` WHERE `is_test_data` = 1;
END$$

DELIMITER ;

-- =============================================
-- 4. 使用说明
-- =============================================
-- 
-- 添加测试数据：CALL insert_test_data();
-- 清除测试数据：CALL clear_test_data();
-- 
-- 测试数据说明（电力行业专用）：
-- - 所有测试数据通过 is_test_data = 1 标记
-- - 实际生产数据 is_test_data = 0（默认值）
-- - 测试数据覆盖5个电力行业项目领域：
--   1. 视频监控领域：110kV变电站视频监控系统 (TEST-BOM-001)
--   2. 物联网领域：输电线路在线监测系统 (TEST-BOM-002)
--   3. 大数据领域：电力大数据分析平台 (TEST-BOM-003)
--   4. 智能化领域：智能巡检机器人系统 (TEST-BOM-004)
--   5. 信息化领域：电力信息化管理平台 (TEST-BOM-005)
-- 
-- BOM编码规则：BOM-{领域缩写}-{序号}-V{版本号}
-- 领域缩写：VS(视频监控)/IoT(物联网)/BD(大数据)/IA(智能化)/IT(信息化)
-- 
-- =============================================