-- ============================================================
-- 电力电网智能化项目测试数据（短 ID，自动生成）
-- 用法：go run ./cmd/loadtestdata ../database/test-data/power-grid-projects.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DELETE FROM batch_lineage_events WHERE batch_id IN (SELECT id FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%');
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%';
DELETE FROM project_relations WHERE source_project_id IN (SELECT id FROM projects WHERE code LIKE 'PWR-2026-%');
DELETE FROM projects WHERE code LIKE 'PWR-2026-%';

SET @p101_id = 'PRJ2606190065';
SET @p101_corr = 'c1000001-0000-0000-0000-000000000101';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p101_id, 'PWR-2026-101', '华东电网500kV变电站智能化改造一期', '华东电网有限公司', 'standard', 'executing', 'procurement', @p101_corr, NOW(3), NOW(3));

SET @p102_id = 'PRJ2606190066';
SET @p102_corr = 'c1000001-0000-0000-0000-000000000102';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p102_id, 'PWR-2026-102', '华北电网220kV配电站数字化升级工程', '华北电力集团', 'standard', 'executing', 'production', @p102_corr, NOW(3), NOW(3));

SET @p103_id = 'PRJ2606190067';
SET @p103_corr = 'c1000001-0000-0000-0000-000000000103';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p103_id, 'PWR-2026-103', '南方电网110kV智能调度系统建设项目', '南方电网股份有限公司', 'standard', 'executing', 'quality', @p103_corr, NOW(3), NOW(3));

SET @p104_id = 'PRJ2606190068';
SET @p104_corr = 'c1000001-0000-0000-0000-000000000104';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p104_id, 'PWR-2026-104', '西北电网330kV输电线路在线监测改造', '西北电网公司', 'direct-ship', 'executing', 'outbound', @p104_corr, NOW(3), NOW(3));

SET @p105_id = 'PRJ2606190069';
SET @p105_corr = 'c1000001-0000-0000-0000-000000000105';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p105_id, 'PWR-2026-105', '华中电网特高压直流控制保护系统升级', '华中电网有限公司', 'standard', 'delivering', 'shipping', @p105_corr, NOW(3), NOW(3));

SET @p106_id = 'PRJ260619006a';
SET @p106_corr = 'c1000001-0000-0000-0000-000000000106';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p106_id, 'PWR-2026-106', '东北电网66kV变电站综合自动化改造', '东北电力股份有限公司', 'direct-ship', 'delivering', 'delivery-receipt', @p106_corr, NOW(3), NOW(3));

SET @p107_id = 'PRJ260619006b';
SET @p107_corr = 'c1000001-0000-0000-0000-000000000107';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p107_id, 'PWR-2026-107', '西南电网配电网智能终端部署工程', '西南电网集团', 'service-only', 'delivering', 'installation', @p107_corr, NOW(3), NOW(3));

SET @p108_id = 'PRJ260619006c';
SET @p108_corr = 'c1000001-0000-0000-0000-000000000108';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p108_id, 'PWR-2026-108', '华东电网储能电站智能运维系统建设', '华东电网有限公司', 'standard', 'delivering', 'acceptance', @p108_corr, NOW(3), NOW(3));

SET @p109_id = 'PRJ260619006d';
SET @p109_corr = 'c1000001-0000-0000-0000-000000000109';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p109_id, 'PWR-2026-109', '华北电网新能源接入控制系统建设', '华北电力集团', 'standard', 'completed', 'assets', @p109_corr, NOW(3), NOW(3));

SET @p110_id = 'PRJ260619006e';
SET @p110_corr = 'c1000001-0000-0000-0000-000000000110';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at)
VALUES (@p110_id, 'PWR-2026-110', '南方电网数字孪生平台建设项目', '南方电网股份有限公司', 'service-only', 'delivering', 'acceptance', @p110_corr, NOW(3), NOW(3));

INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, created_at, updated_at)
VALUES ('PRJ260619006f', 'PWR-2026-111', '华东电网储能电站二期扩建', '华东电网有限公司', 'standard', 'planning', 'procurement', 'c1000001-0000-0000-0000-000000000111', 'PRJ2606190065', NOW(3), NOW(3));

INSERT INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at) VALUES
('f1000001-0000-0000-0000-000000000001', 'PRJ2606190067', 'PRJ260619006e', 'dependency', '智能调度系统为数字孪生平台提供数据支撑', NOW(3)),
('f1000001-0000-0000-0000-000000000002', 'PRJ2606190069', 'PRJ260619006d', 'related', '特高压系统与新能源接入系统协同运行', NOW(3));

SET @b101_id = 'BAT2606190065';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b101_id, 'LOT-PWR-2026-101-001', @p101_id, '500kV变电站智能监控终端', 50, 'pcs', 'standard', 'active', 'procurement', @p101_corr, NOW(3), NOW(3));

SET @b102_id = 'BAT2606190066';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b102_id, 'LOT-PWR-2026-102-001', @p102_id, '220kV配电站数字化控制柜', 20, 'set', 'standard', 'active', 'production', @p102_corr, NOW(3), NOW(3));

SET @b104_id = 'BAT2606190068';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b104_id, 'LOT-PWR-2026-104-001', @p104_id, '330kV输电线路在线监测装置', 100, 'pcs', 'direct-ship', 'active', 'outbound', @p104_corr, NOW(3), NOW(3));

SET @b105_id = 'BAT2606190069';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b105_id, 'LOT-PWR-2026-105-001', @p105_id, '特高压直流控制保护装置', 5, 'set', 'standard', 'active', 'shipping', @p105_corr, NOW(3), NOW(3));

SET @b106_id = 'BAT260619006a';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b106_id, 'LOT-PWR-2026-106-001', @p106_id, '66kV变电站自动化控制单元', 30, 'pcs', 'direct-ship', 'active', 'delivery-receipt', @p106_corr, NOW(3), NOW(3));

SET @b107_id = 'BAT260619006b';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b107_id, 'LOT-PWR-2026-107-001', @p107_id, '配电网智能采集终端', 200, 'pcs', 'service-only', 'active', 'installation', @p107_corr, NOW(3), NOW(3));

SET @b108_id = 'BAT260619006c';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b108_id, 'LOT-PWR-2026-108-001', @p108_id, '储能电站智能运维监控柜', 15, 'set', 'standard', 'active', 'acceptance', @p108_corr, NOW(3), NOW(3));

SET @b109_id = 'BAT260619006d';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b109_id, 'LOT-PWR-2026-109-001', @p109_id, '新能源接入控制保护系统', 8, 'set', 'standard', 'active', 'assets', @p109_corr, NOW(3), NOW(3));

SET @b110_id = 'BAT260619006e';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b110_id, 'LOT-PWR-2026-110-001', @p110_id, '数字孪生平台服务器集群', 1, 'set', 'service-only', 'active', 'acceptance', @p110_corr, NOW(3), NOW(3));

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, created_at, updated_at) VALUES
('BAT2606191a01', 'LOT-PWR-2026-101-001-A', @p101_id, '500kV变电站智能监控终端-A区', 30, 'pcs', 'standard', 'active', 'production', 'c1000001-0000-0000-0000-000000000417', 'BAT2606190065', NOW(3), NOW(3)),
('BAT2606191b01', 'LOT-PWR-2026-101-001-B', @p101_id, '500kV变电站智能监控终端-B区', 20, 'pcs', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-000000000433', 'BAT2606190065', NOW(3), NOW(3));
UPDATE goods_batches SET lifecycle = 'split' WHERE id = 'BAT2606190065';
INSERT INTO batch_lineage_events (id, batch_id, event_type, source_ids, target_batch_id, stage, remark, created_at)
VALUES ('BLN2606190001', 'BAT2606190065', 'split', JSON_ARRAY('BAT2606190065'), 'BAT2606191a01', '', '变电站终端拆分为A区30台+B区20台', NOW(3));

INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, merged_from, remark, created_at, updated_at)
VALUES ('BAT260619e001', 'LOT-PWR-MERGE-001', @p103_id, '智能调度与数字孪生共享服务器', 12, 'set', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-000000003585', JSON_ARRAY('BAT2606190067', 'BAT260619006e'), '调度系统与数字孪生平台服务器资源合并', NOW(3), NOW(3));
UPDATE goods_batches SET lifecycle = 'merged' WHERE id IN ('BAT2606190067', 'BAT260619006e');
INSERT INTO batch_lineage_events (id, batch_id, event_type, source_ids, target_batch_id, stage, remark, created_at)
VALUES ('BLN2606190002', 'BAT260619e001', 'merge', JSON_ARRAY('BAT2606190067', 'BAT260619006e'), 'BAT260619e001', '', '调度系统与数字孪生平台服务器合并共享', NOW(3));

UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = 'PRJ2606190065';
UPDATE projects SET status = 'executing', current_stage = 'production' WHERE id = 'PRJ2606190066';
UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = 'PRJ2606190067';
UPDATE projects SET status = 'executing', current_stage = 'outbound' WHERE id = 'PRJ2606190068';
UPDATE projects SET status = 'delivering', current_stage = 'shipping' WHERE id = 'PRJ2606190069';
UPDATE projects SET status = 'delivering', current_stage = 'delivery-receipt' WHERE id = 'PRJ260619006a';
UPDATE projects SET status = 'delivering', current_stage = 'installation' WHERE id = 'PRJ260619006b';
UPDATE projects SET status = 'delivering', current_stage = 'acceptance' WHERE id = 'PRJ260619006c';
UPDATE projects SET status = 'completed', current_stage = 'assets' WHERE id = 'PRJ260619006d';

SELECT 'PWR项目骨架导入完成' AS message, COUNT(*) AS project_count FROM projects WHERE code LIKE 'PWR-2026-%';
SELECT 'PWR批次数量' AS message, COUNT(*) AS batch_count FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%';
