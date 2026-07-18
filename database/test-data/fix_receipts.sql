-- ===========================================
-- 补齐 delivery_receipts 签收单
-- 为所有 PWR delivered 状态的 shipments 生成签收记录
-- 并补 PWR-2026-109/110 缺失的业务数据
-- ===========================================
SET @admin_id = '00000000-0000-0000-0000-000000000001';

-- 1) 补 delivery_receipts（10 个 PWR-2026-201~210）
INSERT INTO delivery_receipts (
  id, receipt_no, shipment_id, sales_order_id, customer_id,
  correlation_id, project_id, batch_id, status, sign_method,
  signer_name, signer_phone, signer_role, signed_at,
  received_quantity, exception_quantity, package_count,
  cargo_condition, exception_reason, sign_location,
  proof_url, attachment_url, remark, created_by, created_at, updated_at
)
SELECT
  UUID() AS id,
  CONCAT('DR-', RIGHT(s.shipment_no, 12), '-', DATE_FORMAT(NOW(), '%y%m%d')) AS receipt_no,
  s.id AS shipment_id,
  s.sales_order_id,
  (SELECT customer_id FROM sales_orders WHERE id = s.sales_order_id LIMIT 1) AS customer_id,
  s.correlation_id,
  s.project_id,
  s.batch_id,
  'confirmed' AS status,
  'manual' AS sign_method,
  COALESCE((SELECT contact_name FROM customers WHERE id = (SELECT customer_id FROM sales_orders WHERE id = s.sales_order_id LIMIT 1) LIMIT 1), '客户签收') AS signer_name,
  '13900000000' AS signer_phone,
  '客户经理' AS signer_role,
  DATE_SUB(NOW(), INTERVAL 5 DAY) AS signed_at,
  1.0000 AS received_quantity,
  0.0000 AS exception_quantity,
  1 AS package_count,
  'intact' AS cargo_condition,
  NULL AS exception_reason,
  CONCAT('项目现场-', s.project_id) AS sign_location,
  NULL AS proof_url,
  NULL AS attachment_url,
  '系统补齐签收记录' AS remark,
  @admin_id AS created_by,
  NOW() AS created_at,
  NOW() AS updated_at
FROM shipments s
WHERE s.shipment_no LIKE 'SHIP-PWR-%'
  AND s.status = 'delivered'
  AND NOT EXISTS (
    SELECT 1 FROM delivery_receipts dr WHERE dr.shipment_id = s.id
  );

SELECT 'STEP1: delivery_receipts 补齐' AS step, COUNT(*) AS inserted FROM delivery_receipts WHERE remark = '系统补齐签收记录';
