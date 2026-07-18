-- =============================================
-- 测试数据清除脚本
-- 使用方式：直接执行此脚本
-- =============================================

-- 清除BOM子项测试数据
DELETE FROM `bom_items` WHERE `is_test_data` = 1;

-- 清除BOM测试数据
DELETE FROM `boms` WHERE `is_test_data` = 1;

-- 清除外勤单据测试数据（安装、验收、签收等）
DELETE FROM `field_documents` WHERE `is_test_data` = 1;

-- 清除报表模板测试数据
DELETE FROM `custom_templates` WHERE `is_test_data` = 1;

SELECT '测试数据清除完成' AS result;