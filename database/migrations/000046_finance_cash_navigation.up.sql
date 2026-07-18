-- 000046: 财务管理导航升级 - 三级菜单结构
--
-- 目标结构（财务术语规范化，符合企业会计准则资金管理模块）：
-- 财务管理
--   ├─ 收付款管理（cash-hub，原"开发收款管理"重命名，作为资金统一入口）
--   │   ├─ 收款管理
--   │   │   ├─ 备付金管理
--   │   │   ├─ 保证金管理
--   │   │   └─ 货款管理
--   │   └─ 付款管理
--   │       ├─ 备付金支付
--   │       ├─ 保证金支付
--   │       └─ 货款支付
--   ├─ 项目结算管理
--   └─ 货物结算管理

-- 1. 收付款管理（一级节点，替换原 finance-receipts）
UPDATE navigation_menus
   SET name = '收付款管理',
       code = 'finance-cash-hub',
       path = '/finance/cash-hub',
       icon = 'Wallet',
       sort_order = 1
 WHERE code = 'finance-receipts'
   AND parent_id = (SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-group') AS g);

-- 2. 收款管理（二级分组）
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), hub.id, 'finance-receivable', '收款管理', '/finance/receivable', 'TrendingUp', 1, 1, 1
FROM navigation_menus hub WHERE hub.code = 'finance-cash-hub'
 AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'finance-receivable');

-- 3. 付款管理（二级分组）
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active)
SELECT UUID(), hub.id, 'finance-payable', '付款管理', '/finance/payable', 'TrendingDown', 2, 1, 1
FROM navigation_menus hub WHERE hub.code = 'finance-cash-hub'
 AND NOT EXISTS (SELECT 1 FROM navigation_menus WHERE code = 'finance-payable');

-- 4. 收款管理下的三个三级子项
SET @receivable_id = (SELECT id FROM navigation_menus WHERE code = 'finance-receivable');

INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @receivable_id, 'finance-receivable-imprest',    '备付金管理', '/finance/receivable/imprest',    'Wallet',       1, 0, 1),
(UUID(), @receivable_id, 'finance-receivable-guarantee', '保证金管理', '/finance/receivable/guarantee', 'ShieldCheck',  2, 0, 1),
(UUID(), @receivable_id, 'finance-receivable-goods',     '货款管理',   '/finance/receivable/goods',      'Package',      3, 0, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), sort_order = VALUES(sort_order);

-- 5. 付款管理下的三个三级子项
SET @payable_id = (SELECT id FROM navigation_menus WHERE code = 'finance-payable');

INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @payable_id, 'finance-payable-imprest',    '备付金支付', '/finance/payable/imprest',    'Wallet',       1, 0, 1),
(UUID(), @payable_id, 'finance-payable-guarantee', '保证金支付', '/finance/payable/guarantee', 'ShieldCheck',  2, 0, 1),
(UUID(), @payable_id, 'finance-payable-goods',     '货款支付',   '/finance/payable/goods',      'Package',      3, 0, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), sort_order = VALUES(sort_order);

-- 6. 将原财务结算 / 收款记录挂回收款管理下（保留历史入口）
UPDATE navigation_menus
   SET parent_id = @receivable_id,
       sort_order = 4
 WHERE code = 'finance-invoices'
   AND parent_id = (SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-cash-hub') AS t);

UPDATE navigation_menus
   SET parent_id = @receivable_id,
       sort_order = 5
 WHERE code = 'finance-payments'
   AND parent_id = (SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-cash-hub') AS t);
