-- 清理重复记录：更新旧记录到最终状态，删除新重复记录，修复引用
SET FOREIGN_KEY_CHECKS=0;

-- ============================================================
-- PWR-2026-101: 旧记录 -> 最终状态, 删除新重复
-- ============================================================

-- 更新旧销售订单到最终状态
UPDATE sales_orders SET status='closed', total_amount=1850000.00, updated_at='2026-02-07 09:00:00' WHERE id='b2020101-0000-4000-8000-000000000101';
-- 更新销售订单行项目金额
UPDATE sales_order_items SET quantity=50, unit_price=37000.00, amount=1850000.00 WHERE order_id='b2020101-0000-4000-8000-000000000101';

-- 更新旧合同到最终状态
UPDATE contracts SET status='completed', total_amount=1850000.00, updated_at='2026-02-07 09:00:00' WHERE id='b2010101-0000-4000-8000-000000000101';

-- 更新旧发票到最终状态
UPDATE invoices SET status='paid', total_amount=1850000.00, tax_amount=213675.00, updated_at='2026-02-10 09:00:00' WHERE id='b2130101-0000-4000-8000-000000000101';

-- 更新收款记录指向旧发票
UPDATE payments SET invoice_id='b2130101-0000-4000-8000-000000000101' WHERE id='b2140101-0000-4000-8000-000000000110';

-- 更新追溯事件引用到旧ID
UPDATE traceability_events SET aggregate_id='b2130101-0000-4000-8000-000000000101' WHERE id='b2910101-0000-4000-8000-00000000010d';

-- 删除新重复记录
DELETE FROM sales_order_items WHERE order_id='b2020101-0000-4000-8000-000000000110';
DELETE FROM sales_orders WHERE id='b2020101-0000-4000-8000-000000000110';
DELETE FROM contracts WHERE id='b2010101-0000-4000-8000-000000000110';
DELETE FROM invoices WHERE id='b2130101-0000-4000-8000-000000000110';

-- ============================================================
-- PWR-2026-104: 旧记录 -> 最终状态, 删除新重复
-- ============================================================
UPDATE sales_orders SET status='closed', total_amount=980000.00, updated_at='2026-02-07 09:00:00' WHERE id='b2020104-0000-4000-8000-000000000104';
UPDATE sales_order_items SET quantity=20, unit_price=49000.00, amount=980000.00 WHERE order_id='b2020104-0000-4000-8000-000000000104';
UPDATE contracts SET status='completed', total_amount=980000.00, updated_at='2026-02-07 09:00:00' WHERE id='b2010104-0000-4000-8000-000000000104';
UPDATE invoices SET status='paid', total_amount=980000.00, tax_amount=113095.00, updated_at='2026-02-10 09:00:00' WHERE id='b2130104-0000-4000-8000-000000000104';
UPDATE payments SET invoice_id='b2130104-0000-4000-8000-000000000104' WHERE id='b2140104-0000-4000-8000-000000000110';
UPDATE traceability_events SET aggregate_id='b2130104-0000-4000-8000-000000000104' WHERE id='b2910104-0000-4000-8000-000000000108';
DELETE FROM sales_order_items WHERE order_id='b2020104-0000-4000-8000-000000000110';
DELETE FROM sales_orders WHERE id='b2020104-0000-4000-8000-000000000110';
DELETE FROM contracts WHERE id='b2010104-0000-4000-8000-000000000110';
DELETE FROM invoices WHERE id='b2130104-0000-4000-8000-000000000110';

-- ============================================================
-- PWR-2026-107: 旧记录 -> 最终状态, 删除新重复
-- ============================================================
UPDATE sales_orders SET status='closed', total_amount=560000.00, updated_at='2026-02-07 09:00:00' WHERE id='b2020107-0000-4000-8000-000000000107';
UPDATE sales_order_items SET quantity=10, unit_price=56000.00, amount=560000.00 WHERE order_id='b2020107-0000-4000-8000-000000000107';
UPDATE contracts SET status='completed', total_amount=560000.00, contract_type='service', updated_at='2026-02-07 09:00:00' WHERE id='b2010107-0000-4000-8000-000000000107';
UPDATE invoices SET status='paid', total_amount=560000.00, tax_amount=64615.00, updated_at='2026-02-10 09:00:00' WHERE id='b2130107-0000-4000-8000-000000000107';
UPDATE payments SET invoice_id='b2130107-0000-4000-8000-000000000107' WHERE id='b2140107-0000-4000-8000-000000000110';
UPDATE traceability_events SET aggregate_id='b2130107-0000-4000-8000-000000000107' WHERE id='b2910107-0000-4000-8000-000000000105';
DELETE FROM sales_order_items WHERE order_id='b2020107-0000-4000-8000-000000000110';
DELETE FROM sales_orders WHERE id='b2020107-0000-4000-8000-000000000110';
DELETE FROM contracts WHERE id='b2010107-0000-4000-8000-000000000110';
DELETE FROM invoices WHERE id='b2130107-0000-4000-8000-000000000110';

SET FOREIGN_KEY_CHECKS=1;
