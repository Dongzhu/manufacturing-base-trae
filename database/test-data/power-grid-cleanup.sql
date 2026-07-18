-- ============================================================
-- 电力电网智能化项目 PWR 业务数据清理脚本
-- 功能：按照外键约束的正确顺序删除所有PWR相关业务数据
-- 注意：保留项目骨架数据（projects、goods_batches等）
-- 用法：直接执行本脚本即可清理PWR业务数据
-- ============================================================

-- 临时禁用外键检查，允许按任意顺序删除
SET FOREIGN_KEY_CHECKS = 0;

-- 按正确顺序删除业务数据（从子表到父表，避免外键约束冲突）

-- 1. 删除付款记录（引用发票）
DELETE FROM payments WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_no LIKE 'INV-PWR-%');

-- 2. 删除货运追踪（引用货运单）
DELETE FROM shipment_tracks WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');

-- 3. 删除交付确认（引用货运单）
DELETE FROM delivery_confirmations WHERE shipment_id IN (SELECT id FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%');

-- 4. 删除工作汇报（引用生产工单）
DELETE FROM work_reports WHERE order_id IN (SELECT id FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%');

-- 5. 删除库存事务（引用采购/销售订单等）
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'IT-PWR-%' OR id LIKE 'b2%';

-- 6. 删除质量检验记录
DELETE FROM quality_inspections WHERE inspection_no LIKE 'QI-PWR-%';

-- 7. 删除出库单
DELETE FROM outbound_orders WHERE outbound_order_no LIKE 'OUT-PWR-%';

-- 8. 删除现场文档（送货单、安装记录、验收报告、资产登记）
DELETE FROM field_documents WHERE field_doc_no LIKE 'DR-PWR-%' OR field_doc_no LIKE 'INS-PWR-%' OR field_doc_no LIKE 'ACC-PWR-%' OR field_doc_no LIKE 'AST-PWR-%';

-- 9. 删除销售订单明细（引用销售订单）- 需要在删除销售订单前清理
DELETE FROM sales_order_items WHERE order_id IN (SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%');

-- 10. 删除货运单（引用销售订单）- 需要在删除销售订单前清理
DELETE FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%';

-- 11. 删除生产工单
DELETE FROM production_orders WHERE production_order_no LIKE 'PRD-PWR-%';

-- 12. 删除采购订单明细（引用采购订单）
DELETE FROM purchase_order_items WHERE order_id IN (SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%');

-- 13. 删除采购订单（引用项目）
DELETE FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%';

-- 14. 删除销售订单（引用项目）
DELETE FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%';

-- 15. 删除合同（引用项目）
DELETE FROM contracts WHERE contract_no LIKE 'CON-PWR-%';

-- 16. 删除发票（引用项目）
DELETE FROM invoices WHERE invoice_no LIKE 'INV-PWR-%';

-- 17. 删除审批记录（引用销售订单和采购订单）
DELETE FROM approval_records WHERE entity_id IN (
  SELECT id FROM sales_orders WHERE sales_order_no LIKE 'SO-PWR-%'
  UNION SELECT id FROM purchase_orders WHERE purchase_order_no LIKE 'PO-PWR-%'
);

-- 18. 删除追溯事件（引用项目）
DELETE FROM traceability_events WHERE correlation_id IN (
  SELECT root_correlation_id FROM projects WHERE code LIKE 'PWR-2026-%'
) AND event_type IN ('project_created','stage_advanced','contract_signed');

-- 重新启用外键检查
SET FOREIGN_KEY_CHECKS = 1;
