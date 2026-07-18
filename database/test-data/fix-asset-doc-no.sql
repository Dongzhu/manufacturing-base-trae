-- 补全所有缺少单号的资产记录
-- 执行此脚本确保所有资产记录都有完整的单号

SET FOREIGN_KEY_CHECKS = 0;

-- 1. 检查并更新空单号的资产记录
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-', DATE_FORMAT(NOW(), '%Y%m%d'), '-', LPAD(@row_num := @row_num + 1, 4, '0'))
WHERE module_type = 'asset' AND (field_doc_no IS NULL OR field_doc_no = '' OR field_doc_no LIKE 'AST2026%')
ORDER BY created_at;

-- 2. 为每个项目的资产生成规范单号
-- 项目1: PWR-2026-101
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-101-', LPAD(@r1 := @r1 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000101' 
AND field_doc_no NOT LIKE 'AST-PWR-101-%'
ORDER BY created_at;

-- 项目2: PWR-2026-102
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-102-', LPAD(@r2 := @r2 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000102'
AND field_doc_no NOT LIKE 'AST-PWR-102-%'
ORDER BY created_at;

-- 项目3: PWR-2026-103
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-103-', LPAD(@r3 := @r3 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000103'
AND field_doc_no NOT LIKE 'AST-PWR-103-%'
ORDER BY created_at;

-- 项目4: PWR-2026-104
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-104-', LPAD(@r4 := @r4 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000104'
AND field_doc_no NOT LIKE 'AST-PWR-104-%'
ORDER BY created_at;

-- 项目5: PWR-2026-105
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-105-', LPAD(@r5 := @r5 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000105'
AND field_doc_no NOT LIKE 'AST-PWR-105-%'
ORDER BY created_at;

-- 项目6: PWR-2026-106
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-106-', LPAD(@r6 := @r6 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000106'
AND field_doc_no NOT LIKE 'AST-PWR-106-%'
ORDER BY created_at;

-- 项目7: PWR-2026-107
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-107-', LPAD(@r7 := @r7 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000107'
AND field_doc_no NOT LIKE 'AST-PWR-107-%'
ORDER BY created_at;

-- 项目8: PWR-2026-108
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-108-', LPAD(@r8 := @r8 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000108'
AND field_doc_no NOT LIKE 'AST-PWR-108-%'
ORDER BY created_at;

-- 项目9: PWR-2026-109
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-109-', LPAD(@r9 := @r9 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000109'
AND field_doc_no NOT LIKE 'AST-PWR-109-%'
ORDER BY created_at;

-- 项目10: PWR-2026-110
UPDATE field_documents 
SET field_doc_no = CONCAT('AST-PWR-110-', LPAD(@r10 := @r10 + 1, 3, '0'))
WHERE module_type = 'asset' AND project_id = 'a1000001-0000-0000-0000-000000000110'
AND field_doc_no NOT LIKE 'AST-PWR-110-%'
ORDER BY created_at;

SET FOREIGN_KEY_CHECKS = 1;

-- 验证结果
SELECT fd.field_doc_no, fd.status, fd.module_type, p.code as project_code 
FROM field_documents fd 
LEFT JOIN projects p ON fd.project_id = p.id 
WHERE fd.module_type = 'asset' 
ORDER BY p.code, fd.created_at;