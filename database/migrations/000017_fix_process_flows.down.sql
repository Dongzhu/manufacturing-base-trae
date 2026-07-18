-- 回滚 000017（保留数据，仅删除新增菜单与流程）
DELETE FROM navigation_menus WHERE code = 'production-products';
DELETE FROM process_flows WHERE flow_key = 'service-only';
