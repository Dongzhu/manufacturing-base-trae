-- Add missing materials
INSERT INTO materials (id, code, name, spec, unit, category) VALUES
('10000000-0000-0000-0000-000000000004', 'MAT-006', '多层电路板', 'V2.0', 'pcs', '电子件'),
('10000000-0000-0000-0000-000000000005', 'MAT-007', '精密铝合金外壳', '铝制', 'pcs', '结构件'),
('10000000-0000-0000-0000-000000000006', 'MAT-008', '大功率电源模块', '500W', 'pcs', '电源件'),
('10000000-0000-0000-0000-000000000007', 'MAT-009', '工业级传感芯片', '工业型', 'pcs', '传感件'),
('10000000-0000-0000-0000-000000000008', 'MAT-010', '标准线缆组件', '5m', 'pcs', '配件')
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  spec = VALUES(spec),
  category = VALUES(category);

SELECT id, code, name FROM materials ORDER BY code;
