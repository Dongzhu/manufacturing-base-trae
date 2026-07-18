-- 出库单历史状态 picked 统一为 confirmed（与 workflow 一致）
UPDATE outbound_orders SET status = 'confirmed' WHERE status = 'picked';
