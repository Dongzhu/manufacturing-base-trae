-- 财务管理下级导航扩展：增加「开发收款管理」「项目结算管理」「货物结算管理」
-- 业务背景：使用系统的单位可能既存在付款也存在收款，
--           同时存在以项目结算和以货品结算两种模型并行的需求
-- 「财务结算」「收款记录」从 finance-group 迁到 finance-receipts 下嵌套保留

-- 1) 新增「开发收款管理」(父级)
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), parent.id, 'finance-receipts', '开发收款管理', '/finance/receipts', 'HandCoins', 1, 0, 1
FROM navigation_menus parent
WHERE parent.code = 'finance-group'
  AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'finance-receipts');

-- 2) 新增「项目结算管理」
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), parent.id, 'finance-project-settlement', '项目结算管理', '/finance/project-settlement', 'FolderOpen', 2, 0, 1
FROM navigation_menus parent
WHERE parent.code = 'finance-group'
  AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'finance-project-settlement');

-- 3) 新增「货物结算管理」
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), parent.id, 'finance-goods-settlement', '货物结算管理', '/finance/goods-settlement', 'Package', 3, 0, 1
FROM navigation_menus parent
WHERE parent.code = 'finance-group'
  AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'finance-goods-settlement');

-- 4) 把原「财务结算」「收款记录」嵌套到「开发收款管理」下（仅迁移当前直接挂在 finance-group 上的记录）
UPDATE navigation_menus child
   JOIN navigation_menus receipts ON receipts.code = 'finance-receipts'
   SET child.parent_id = receipts.id, child.sort_order = 1
 WHERE child.code = 'finance-invoices' AND child.parent_id = (
   SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-group') AS g
 );

UPDATE navigation_menus child
   JOIN navigation_menus receipts ON receipts.code = 'finance-receipts'
   SET child.parent_id = receipts.id, child.sort_order = 2
 WHERE child.code = 'finance-payments' AND child.parent_id = (
   SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-group') AS g
 );
