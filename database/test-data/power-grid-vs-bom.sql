-- ============================================================
-- 视频监控系统四级 BOM（L1 成品 → L2 子系统物料汇总，优化02 V6.0）
-- 前置：power-grid-vs-materials.sql
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-vs-bom.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

INSERT IGNORE INTO products (id, code, name, spec, unit, category, ext_attrs, created_at, updated_at) VALUES
('vs-prd-001', 'PRD-VS-001', '110kV变电站视频监控系统', '标准交付套装', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1',
  'subsystems', JSON_ARRAY('前端采集','传输网络','存储管理','供电防雷','监控中心'),
  'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3));

DELETE FROM bom_items WHERE bom_id IN (SELECT id FROM boms WHERE product_id = 'vs-prd-001');
DELETE FROM boms WHERE product_id = 'vs-prd-001';

INSERT INTO boms (id, product_id, version, is_active, remark, created_at, updated_at) VALUES
('vs-bom-001', 'vs-prd-001', '1.0', 1, 'PWR-2026-201 标准BOM：前端采集5球机+10枪机+8立杆；存储2×NVR+24硬盘；详见优化02第五节', NOW(3), NOW(3));

INSERT INTO bom_items (id, bom_id, material_id, quantity, unit, created_at) VALUES
('vs-bi-001', 'vs-bom-001', 'vs-mat-007', 5, 'pcs', NOW(3)),
('vs-bi-002', 'vs-bom-001', 'vs-mat-008', 10, 'pcs', NOW(3)),
('vs-bi-003', 'vs-bom-001', 'vs-mat-004', 8, 'pcs', NOW(3)),
('vs-bi-004', 'vs-bom-001', 'vs-mat-005', 3, 'pcs', NOW(3)),
('vs-bi-005', 'vs-bom-001', 'vs-mat-002', 2, 'pcs', NOW(3)),
('vs-bi-006', 'vs-bom-001', 'vs-mat-003', 1, 'pcs', NOW(3)),
('vs-bi-007', 'vs-bom-001', 'vs-mat-006', 24, 'pcs', NOW(3)),
('vs-bi-008', 'vs-bom-001', 'vs-mat-010', 15, 'pcs', NOW(3)),
('vs-bi-009', 'vs-bom-001', 'vs-mat-012', 1, 'set', NOW(3));

SELECT 'VS视频监控BOM导入完成' AS message,
  (SELECT COUNT(*) FROM boms WHERE product_id = 'vs-prd-001') AS bom_count,
  (SELECT COUNT(*) FROM bom_items WHERE bom_id = 'vs-bom-001') AS item_count;
