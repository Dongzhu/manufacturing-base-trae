-- PWR-2026-101~110 项目骨架（UUID 主键，供 E2E / Playwright 真实后端）
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

DELETE FROM batch_lineage_events WHERE batch_id IN (SELECT id FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%');
DELETE FROM goods_batches WHERE lot_no LIKE 'LOT-PWR-%';
DELETE FROM project_relations WHERE source_project_id IN (SELECT id FROM projects WHERE code LIKE 'PWR-2026-%');
DELETE FROM projects WHERE code LIKE 'PWR-2026-%';

INSERT INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_at, updated_at) VALUES
('a1000001-0000-0000-0000-000000000101', 'PWR-2026-101', '华东电网500kV变电站智能化改造一期', '华东电网有限公司', 'standard', 'executing', 'procurement', 'c1000001-0000-0000-0000-000000000101', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000102', 'PWR-2026-102', '华北电网220kV配电站数字化升级工程', '华北电力集团', 'standard', 'executing', 'production', 'c1000001-0000-0000-0000-000000000102', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000103', 'PWR-2026-103', '南方电网110kV智能调度系统建设项目', '南方电网股份有限公司', 'standard', 'executing', 'quality', 'c1000001-0000-0000-0000-000000000103', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000104', 'PWR-2026-104', '西北电网330kV输电线路在线监测改造', '西北电网公司', 'direct-ship', 'executing', 'outbound', 'c1000001-0000-0000-0000-000000000104', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000105', 'PWR-2026-105', '华中电网特高压直流控制保护系统升级', '华中电网有限公司', 'standard', 'delivering', 'shipping', 'c1000001-0000-0000-0000-000000000105', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000106', 'PWR-2026-106', '东北电网66kV变电站综合自动化改造', '东北电力股份有限公司', 'direct-ship', 'delivering', 'delivery-receipt', 'c1000001-0000-0000-0000-000000000106', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000107', 'PWR-2026-107', '西南电网配电网智能终端部署工程', '西南电网集团', 'service-only', 'delivering', 'installation', 'c1000001-0000-0000-0000-000000000107', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000108', 'PWR-2026-108', '华东电网储能电站智能运维系统建设', '华东电网有限公司', 'standard', 'delivering', 'acceptance', 'c1000001-0000-0000-0000-000000000108', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000109', 'PWR-2026-109', '华北电网新能源接入控制系统建设', '华北电力集团', 'standard', 'completed', 'assets', 'c1000001-0000-0000-0000-000000000109', NOW(3), NOW(3)),
('a1000001-0000-0000-0000-000000000110', 'PWR-2026-110', '南方电网数字孪生平台建设项目', '南方电网股份有限公司', 'service-only', 'delivering', 'acceptance', 'c1000001-0000-0000-0000-000000000110', NOW(3), NOW(3));
