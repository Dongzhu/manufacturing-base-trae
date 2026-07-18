-- 修正 process_flows 工序键与前端九步工序对齐
UPDATE process_flows SET
  flow_name = '标准制造交付线',
  stages = '["procurement", "production", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"]',
  transitions = '{"rules": [{"from": "procurement", "to": "production"}, {"from": "production", "to": "quality"}, {"from": "quality", "to": "outbound"}, {"from": "outbound", "to": "shipping"}, {"from": "shipping", "to": "delivery-receipt"}, {"from": "delivery-receipt", "to": "installation"}, {"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}'
WHERE flow_key = 'standard';

UPDATE process_flows SET
  flow_key = 'direct-ship',
  flow_name = '直发调拨线',
  stages = '["procurement", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"]',
  transitions = '{"rules": [{"from": "procurement", "to": "quality"}, {"from": "quality", "to": "outbound"}, {"from": "outbound", "to": "shipping"}, {"from": "shipping", "to": "delivery-receipt"}, {"from": "delivery-receipt", "to": "installation"}, {"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}'
WHERE flow_key = 'power_grid';

INSERT INTO process_flows (id, flow_key, flow_name, flow_type, stages, transitions, is_default, is_active)
SELECT UUID(), 'service-only', '纯服务上线线', 'service', '["installation", "acceptance", "assets"]', '{"rules": [{"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}', 0, 1
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM process_flows WHERE flow_key = 'service-only');

-- 生产子菜单：产品主数据
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), p.id, 'production-products', '产品主数据', '/production/products', 'Package', 2, 0, 1
FROM navigation_menus p
WHERE p.code = 'production-group'
  AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'production-products');

UPDATE navigation_menus SET sort_order = 3 WHERE code = 'production-boms';
