-- PWR 项目骨架续导（批次/关系/子项目）— 需已存在 PWR-2026-101~110 主项目
SET @p1_id = 'a1000001-0000-0000-0000-000000000101';
SET @p2_id = 'a1000001-0000-0000-0000-000000000102';
SET @p3_id = 'a1000001-0000-0000-0000-000000000103';
SET @p4_id = 'a1000001-0000-0000-0000-000000000104';
SET @p5_id = 'a1000001-0000-0000-0000-000000000105';
SET @p6_id = 'a1000001-0000-0000-0000-000000000106';
SET @p7_id = 'a1000001-0000-0000-0000-000000000107';
SET @p8_id = 'a1000001-0000-0000-0000-000000000108';
SET @p9_id = 'a1000001-0000-0000-0000-000000000109';
SET @p10_id = 'a1000001-0000-0000-0000-000000000110';

INSERT IGNORE INTO projects (id, code, name, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, created_at, updated_at)
VALUES ('a1000001-0000-0000-0000-000000000111', 'PWR-2026-111', '华东电网储能电站二期扩建', '华东电网有限公司', 'standard', 'planning', 'procurement', 'c1000001-0000-0000-0000-000000000111', 'a1000001-0000-0000-0000-000000000101', NOW(3), NOW(3));

INSERT IGNORE INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at)
VALUES ('f1000001-0000-0000-0000-000000000001', @p3_id, @p10_id, 'dependency', '智能调度系统为数字孪生平台提供数据支撑', NOW(3));

INSERT IGNORE INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at)
VALUES ('f1000001-0000-0000-0000-000000000002', @p5_id, @p9_id, 'related', '特高压系统与新能源接入系统协同运行', NOW(3));

SET @b1_id = 'b1000001-0000-0000-0000-000000000101';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b1_id, 'LOT-PWR-2026-101-001', @p1_id, '500kV变电站智能监控终端', 50, 'pcs', 'standard', 'active', 'procurement', 'c1000001-0000-0000-0000-000000000101', NOW(3), NOW(3));

SET @b2_id = 'b1000001-0000-0000-0000-000000000102';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b2_id, 'LOT-PWR-2026-102-001', @p2_id, '220kV配电站数字化控制柜', 20, 'set', 'standard', 'active', 'production', 'c1000001-0000-0000-0000-000000000102', NOW(3), NOW(3));

SET @b3_id = 'b1000001-0000-0000-0000-000000000103';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b3_id, 'LOT-PWR-2026-103-001', @p3_id, '110kV智能调度服务器', 10, 'set', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-000000000103', NOW(3), NOW(3));

SET @b4_id = 'b1000001-0000-0000-0000-000000000104';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b4_id, 'LOT-PWR-2026-104-001', @p4_id, '330kV输电线路在线监测装置', 100, 'pcs', 'direct-ship', 'active', 'outbound', 'c1000001-0000-0000-0000-000000000104', NOW(3), NOW(3));

SET @b5_id = 'b1000001-0000-0000-0000-000000000105';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b5_id, 'LOT-PWR-2026-105-001', @p5_id, '特高压直流控制保护装置', 5, 'set', 'standard', 'active', 'shipping', 'c1000001-0000-0000-0000-000000000105', NOW(3), NOW(3));

SET @b6_id = 'b1000001-0000-0000-0000-000000000106';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b6_id, 'LOT-PWR-2026-106-001', @p6_id, '66kV变电站自动化控制单元', 30, 'pcs', 'direct-ship', 'active', 'delivery-receipt', 'c1000001-0000-0000-0000-000000000106', NOW(3), NOW(3));

SET @b7_id = 'b1000001-0000-0000-0000-000000000107';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b7_id, 'LOT-PWR-2026-107-001', @p7_id, '配电网智能采集终端', 200, 'pcs', 'service-only', 'active', 'installation', 'c1000001-0000-0000-0000-000000000107', NOW(3), NOW(3));

SET @b8_id = 'b1000001-0000-0000-0000-000000000108';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b8_id, 'LOT-PWR-2026-108-001', @p8_id, '储能电站智能运维监控柜', 15, 'set', 'standard', 'active', 'acceptance', 'c1000001-0000-0000-0000-000000000108', NOW(3), NOW(3));

SET @b9_id = 'b1000001-0000-0000-0000-000000000109';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b9_id, 'LOT-PWR-2026-109-001', @p9_id, '新能源接入控制保护系统', 8, 'set', 'standard', 'active', 'assets', 'c1000001-0000-0000-0000-000000000109', NOW(3), NOW(3));

SET @b10_id = 'b1000001-0000-0000-0000-000000000110';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at, updated_at)
VALUES (@b10_id, 'LOT-PWR-2026-110-001', @p10_id, '数字孪生平台服务器集群', 1, 'set', 'service-only', 'active', 'acceptance', 'c1000001-0000-0000-0000-000000000110', NOW(3), NOW(3));

SET @b1_split_a = 'b1000001-0000-0000-0000-0000000001a1';
SET @b1_split_b = 'b1000001-0000-0000-0000-0000000001b1';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, created_at, updated_at)
VALUES (@b1_split_a, 'LOT-PWR-2026-101-001-A', @p1_id, '500kV变电站智能监控终端-A区', 30, 'pcs', 'standard', 'active', 'production', 'c1000001-0000-0000-0000-0000000001a1', @b1_id, NOW(3), NOW(3));

INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, created_at, updated_at)
VALUES (@b1_split_b, 'LOT-PWR-2026-101-001-B', @p1_id, '500kV变电站智能监控终端-B区', 20, 'pcs', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-0000000001b1', @b1_id, NOW(3), NOW(3));

UPDATE goods_batches SET lifecycle = 'split' WHERE id = @b1_id;

INSERT IGNORE INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_at)
VALUES ('e1000001-0000-0000-0000-000000000001', 'split', JSON_ARRAY(@b1_id), @b1_split_a, @p1_id, 50, '变电站终端拆分为A区30台+B区20台', NOW(3));

SET @b_merge_id = 'b1000001-0000-0000-0000-000000000MERGE';
INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, merged_from, remark, created_at, updated_at)
VALUES (@b_merge_id, 'LOT-PWR-MERGE-001', @p3_id, '智能调度与数字孪生共享服务器', 12, 'set', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-000000000MERGE', JSON_ARRAY(@b3_id, @b10_id), '调度系统与数字孪生平台服务器资源合并', NOW(3), NOW(3));

UPDATE goods_batches SET lifecycle = 'merged' WHERE id IN (@b3_id, @b10_id);

INSERT IGNORE INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_at)
VALUES ('e1000001-0000-0000-0000-000000000002', 'merge', JSON_ARRAY(@b3_id, @b10_id), @b_merge_id, @p3_id, 12, '调度系统与数字孪生平台服务器合并共享', NOW(3));

UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = @p1_id;
UPDATE projects SET status = 'executing', current_stage = 'production' WHERE id = @p2_id;
UPDATE projects SET status = 'executing', current_stage = 'quality' WHERE id = @p3_id;
UPDATE projects SET status = 'executing', current_stage = 'outbound' WHERE id = @p4_id;
UPDATE projects SET status = 'delivering', current_stage = 'shipping' WHERE id = @p5_id;
UPDATE projects SET status = 'delivering', current_stage = 'delivery-receipt' WHERE id = @p6_id;
UPDATE projects SET status = 'delivering', current_stage = 'installation' WHERE id = @p7_id;
UPDATE projects SET status = 'delivering', current_stage = 'acceptance' WHERE id = @p8_id;
UPDATE projects SET status = 'completed', current_stage = 'assets' WHERE id = @p9_id;
