-- Rollback 000046

-- 1. 恢复财务结算/收款记录父级
UPDATE navigation_menus
   SET parent_id = (SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-cash-hub') AS g),
       sort_order = 1
 WHERE code = 'finance-invoices';

UPDATE navigation_menus
   SET parent_id = (SELECT id FROM (SELECT id FROM navigation_menus WHERE code = 'finance-cash-hub') AS g),
       sort_order = 2
 WHERE code = 'finance-payments';

-- 2. 删除三级子项
DELETE FROM navigation_menus WHERE code IN (
  'finance-receivable-imprest',
  'finance-receivable-guarantee',
  'finance-receivable-goods',
  'finance-payable-imprest',
  'finance-payable-guarantee',
  'finance-payable-goods'
);

-- 3. 删除二级分组
DELETE FROM navigation_menus WHERE code IN (
  'finance-receivable',
  'finance-payable'
);

-- 4. 还原一级节点名称
UPDATE navigation_menus
   SET name = '开发收款管理',
       code = 'finance-receipts',
       path = '/finance/receipts',
       icon = 'HandCoins',
       sort_order = 1
 WHERE code = 'finance-cash-hub';
