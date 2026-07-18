-- PWR-101 Playwright 闭环测试补充（生产单 + 发货单）
-- 前置：power-grid-reload.sql
SET @admin = '00000000-0000-0000-0000-000000000001';
SET @product = '20000000-0000-0000-0000-000000000001';
SET @p1 = 'a1000001-0000-0000-0000-000000000101';
SET @b1 = 'b1000001-0000-0000-0000-000000000101';
SET @corr = 'c1000001-0000-0000-0000-000000000101';
SET @so = 'b2020101-0000-4000-8000-000000000101';

INSERT IGNORE INTO production_orders (id, production_order_no, product_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, remark, created_by, created_at)
VALUES ('b2060101-0000-4000-8000-000000000101', 'PRD-PWR-101', @product, @corr, @p1, @b1, 'in_progress', 50, 10, '500kV变电站智能监控终端生产', @admin, NOW(3));

INSERT IGNORE INTO shipments (id, shipment_no, sales_order_id, project_id, batch_id, correlation_id, carrier, tracking_no, status, shipping_date, created_by, created_at)
VALUES ('b2100101-0000-4000-8000-000000000101', 'SH-PWR-101', @so, @p1, @b1, @corr, '国网物流', 'GWPWR-1012026', 'draft', NOW(3), @admin, NOW(3));
