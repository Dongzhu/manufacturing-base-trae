-- ============================================================
-- 视频监控专项联调项目骨架（PWR-2026-201~210，优化02 V6.0）
-- 前置：power-grid-vs-materials.sql
-- 用法：go run ./cmd/loadtestdata ../database/test-data/power-grid-vs-projects.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DELETE FROM batch_lineage_events WHERE batch_id IN (SELECT id FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%');
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%';
DELETE FROM project_relations WHERE source_project_id IN (SELECT id FROM projects WHERE code LIKE 'PWR-2026-20%');
DELETE FROM projects WHERE code LIKE 'PWR-2026-20%';

SET @p201_id = 'PRJ26061900c9';
SET @p201_corr = 'c1000001-0000-0000-0000-000000000201';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p201_id, 'PWR-2026-201', '110kV某变电站视频监控系统建设项目', '华东电网有限公司', 'standard', 'planning', 'procurement', @p201_corr, 'project_type=video_surveillance;vs_progress=10', NOW(3), NOW(3));

SET @p202_id = 'PRJ26061900ca';
SET @p202_corr = 'c1000001-0000-0000-0000-000000000202';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p202_id, 'PWR-2026-202', '某220kV变电站智能辅助监控系统改造项目', '华北电力集团', 'standard', 'executing', 'production', @p202_corr, 'project_type=video_surveillance;vs_progress=30', NOW(3), NOW(3));

SET @p203_id = 'PRJ26061900cb';
SET @p203_corr = 'c1000001-0000-0000-0000-000000000203';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p203_id, 'PWR-2026-203', '某30万千瓦光伏电站视频监控系统采购及安装项目', '南方电网股份有限公司', 'direct-ship', 'executing', 'quality_final', @p203_corr, 'project_type=video_surveillance;vs_progress=40', NOW(3), NOW(3));

SET @p204_id = 'PRJ26061900cc';
SET @p204_corr = 'c1000001-0000-0000-0000-000000000204';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p204_id, 'PWR-2026-204', '某输电线路视频在线监测装置部署项目', '西北电网公司', 'direct-ship', 'delivering', 'shipping', @p204_corr, 'project_type=video_surveillance;vs_progress=60', NOW(3), NOW(3));

SET @p205_id = 'PRJ26061900cd';
SET @p205_corr = 'c1000001-0000-0000-0000-000000000205';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p205_id, 'PWR-2026-205', '某配电房视频监控全覆盖建设项目', '西南电网集团', 'service-only', 'delivering', 'installation', @p205_corr, 'project_type=video_surveillance;vs_progress=70', NOW(3), NOW(3));

SET @p206_id = 'PRJ26061900ce';
SET @p206_corr = 'c1000001-0000-0000-0000-000000000206';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p206_id, 'PWR-2026-206', '某110kV变电站综合自动化系统改造', '华中电网有限公司', 'standard', 'delivering', 'acceptance', @p206_corr, 'project_type=substation_auto', NOW(3), NOW(3));

SET @p207_id = 'PRJ26061900cf';
SET @p207_corr = 'c1000001-0000-0000-0000-000000000207';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p207_id, 'PWR-2026-207', '某配电网自动化终端建设项目', '东北电力股份有限公司', 'standard', 'delivering', 'delivery-receipt', @p207_corr, 'project_type=distribution_auto', NOW(3), NOW(3));

SET @p208_id = 'PRJ26061900d0';
SET @p208_corr = 'c1000001-0000-0000-0000-000000000208';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p208_id, 'PWR-2026-208', '某智能电表集抄系统建设项目', '华东电网有限公司', 'direct-ship', 'completed', 'assets', @p208_corr, 'project_type=meter_collection', NOW(3), NOW(3));

SET @p209_id = 'PRJ26061900d1';
SET @p209_corr = 'c1000001-0000-0000-0000-000000000209';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p209_id, 'PWR-2026-209', '某新能源储能并网监控系统项目', '华北电力集团', 'standard', 'executing', 'quality_incoming', @p209_corr, 'project_type=energy_storage', NOW(3), NOW(3));

SET @p210_id = 'PRJ26061900d2';
SET @p210_corr = 'c1000001-0000-0000-0000-000000000210';
INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, remark, created_at, updated_at)
VALUES (@p210_id, 'PWR-2026-210', '某电力调度数据网建设项目', '南方电网股份有限公司', 'direct-ship', 'executing', 'outbound', @p210_corr, 'project_type=dispatch_network', NOW(3), NOW(3));

SET @b201_id = 'BAT26061900c9';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b201_id, 'LOT-PWR-2026-201-001', @p201_id, '110kV变电站视频监控系统', 1, 'set', 'standard', 'active', 'procurement', @p201_corr, NOW(3), NOW(3));

SET @b202_id = 'BAT26061900ca';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b202_id, 'LOT-PWR-2026-202-001', @p202_id, '220kV变电站智能辅助监控系统', 1, 'set', 'standard', 'active', 'production', @p202_corr, NOW(3), NOW(3));

SET @b203_id = 'BAT26061900cb';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b203_id, 'LOT-PWR-2026-203-001', @p203_id, '光伏电站视频监控系统', 1, 'set', 'direct-ship', 'active', 'quality_final', @p203_corr, NOW(3), NOW(3));

SET @b204_id = 'BAT26061900cc';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b204_id, 'LOT-PWR-2026-204-001', @p204_id, '输电线路视频在线监测装置', 10, 'set', 'direct-ship', 'active', 'shipping', @p204_corr, NOW(3), NOW(3));

SET @b205_id = 'BAT26061900cd';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b205_id, 'LOT-PWR-2026-205-001', @p205_id, '配电房视频监控系统', 1, 'set', 'service-only', 'active', 'installation', @p205_corr, NOW(3), NOW(3));

SET @b206_id = 'BAT26061900ce';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b206_id, 'LOT-PWR-2026-206-001', @p206_id, '110kV变电站综合自动化系统', 1, 'set', 'standard', 'active', 'acceptance', @p206_corr, NOW(3), NOW(3));

SET @b207_id = 'BAT26061900cf';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b207_id, 'LOT-PWR-2026-207-001', @p207_id, '配电网自动化终端', 50, 'set', 'standard', 'active', 'delivery-receipt', @p207_corr, NOW(3), NOW(3));

SET @b208_id = 'BAT26061900d0';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b208_id, 'LOT-PWR-2026-208-001', @p208_id, '智能电表集抄系统', 1, 'set', 'direct-ship', 'active', 'assets', @p208_corr, NOW(3), NOW(3));

SET @b209_id = 'BAT26061900d1';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b209_id, 'LOT-PWR-2026-209-001', @p209_id, '新能源储能并网监控系统', 1, 'set', 'standard', 'active', 'quality_incoming', @p209_corr, NOW(3), NOW(3));

SET @b210_id = 'BAT26061900d2';
INSERT INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b210_id, 'LOT-PWR-2026-210-001', @p210_id, '电力调度数据网设备', 1, 'set', 'direct-ship', 'active', 'outbound', @p210_corr, NOW(3), NOW(3));

SELECT 'VS项目骨架导入完成' AS message, COUNT(*) AS project_count FROM projects WHERE code LIKE 'PWR-2026-20%';
SELECT 'VS批次数量' AS message, COUNT(*) AS batch_count FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-2026-20%';
