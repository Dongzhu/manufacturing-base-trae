-- 修复 PWR 测试数据：合法 UUID + 补全 101 拆分批次
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;
SET @p1_id = 'a1000001-0000-0000-0000-000000000101';
SET @p3_id = 'a1000001-0000-0000-0000-000000000103';
SET @p5_id = 'a1000001-0000-0000-0000-000000000105';
SET @p9_id = 'a1000001-0000-0000-0000-000000000109';
SET @p10_id = 'a1000001-0000-0000-0000-000000000110';
SET @b1_id = 'b1000001-0000-0000-0000-000000000101';

-- 修正项目关系 UUID（r 前缀非法）
DELETE FROM project_relations WHERE id IN ('r1000001-0000-0000-0000-000000000001', 'r1000001-0000-0000-0000-000000000002');
INSERT IGNORE INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at)
VALUES
('f1000001-0000-0000-0000-000000000001', @p3_id, @p10_id, 'dependency', '智能调度系统为数字孪生平台提供数据支撑', NOW(3)),
('f1000001-0000-0000-0000-000000000002', @p5_id, @p9_id, 'related', '特高压系统与新能源接入系统协同运行', NOW(3));

-- 补全项目 101 拆分批次
SET @b1_split_a = 'b1000001-0000-0000-0000-0000000001a1';
SET @b1_split_b = 'b1000001-0000-0000-0000-0000000001b1';

INSERT IGNORE INTO goods_batches (id, lot_no, project_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, created_at, updated_at)
VALUES
(@b1_split_a, 'LOT-PWR-2026-101-001-A', @p1_id, '500kV变电站智能监控终端-A区', 30, 'pcs', 'standard', 'active', 'production', 'c1000001-0000-0000-0000-0000000001a1', @b1_id, NOW(3), NOW(3)),
(@b1_split_b, 'LOT-PWR-2026-101-001-B', @p1_id, '500kV变电站智能监控终端-B区', 20, 'pcs', 'standard', 'active', 'quality', 'c1000001-0000-0000-0000-0000000001b1', @b1_id, NOW(3), NOW(3));

UPDATE goods_batches SET lifecycle = 'split' WHERE id = 'b1000001-0000-0000-0000-000000000101';

INSERT IGNORE INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_at)
VALUES ('e1000001-0000-0000-0000-000000000001', 'split', JSON_ARRAY(@b1_id), @b1_split_a, @p1_id, 50, '变电站终端拆分为A区30台+B区20台', NOW(3));
