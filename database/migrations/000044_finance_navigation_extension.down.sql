-- Rollback 000044：恢复 finance 子菜单原状

UPDATE navigation_menus child
   JOIN navigation_menus finance ON finance.code = 'finance-group'
   SET child.parent_id = finance.id, child.sort_order = 1
 WHERE child.code = 'finance-invoices';

UPDATE navigation_menus child
   JOIN navigation_menus finance ON finance.code = 'finance-group'
   SET child.parent_id = finance.id, child.sort_order = 2
 WHERE child.code = 'finance-payments';

DELETE FROM navigation_menus WHERE code IN (
  'finance-receipts',
  'finance-project-settlement',
  'finance-goods-settlement'
);
