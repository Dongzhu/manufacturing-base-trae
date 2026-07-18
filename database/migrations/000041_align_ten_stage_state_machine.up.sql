-- ============================================================
-- 迁移 000041: 状态机配置表对齐十步工序定义
-- ============================================================
-- 目的：确保 state_machine_configs 表配置与 domain/project/stage.go 的
--       十步工序定义完全一致（采购→来料检→生产→成品检→出库→发货→安装→验收→签收→资产）
-- 创建日期：2026-06-22

-- 先清空旧配置，重新插入十步工序状态机配置
DELETE FROM state_machine_configs WHERE entity_type IN (
  'purchase_order', 'production_order', 'quality_inspection', 'outbound_order',
  'shipment', 'field_document', 'goods_batch', 'sales_order'
);

-- ========== 1. 采购订单状态机（工序1：采购下单） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-purchase-order',
  'purchase_order',
  '["draft", "submitted", "approved", "shipped", "received", "closed", "rejected", "cancelled"]',
  '{"draft": ["submitted", "cancelled"], "submitted": ["approved", "rejected", "cancelled"], "approved": ["shipped", "cancelled"], "shipped": ["received"], "received": ["closed"], "rejected": ["draft", "cancelled"]}',
  'draft',
  1,
  NOW(),
  NOW()
);

-- ========== 2. 生产工单状态机（工序3：生产制造） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-production-order',
  'production_order',
  '["planned", "released", "in_progress", "paused", "quality_check", "completed", "closed", "cancelled"]',
  '{"planned": ["released", "cancelled"], "released": ["in_progress", "cancelled"], "in_progress": ["quality_check", "paused", "cancelled"], "paused": ["in_progress", "cancelled"], "quality_check": ["completed", "in_progress"], "completed": ["closed"]}',
  'planned',
  1,
  NOW(),
  NOW()
);

-- ========== 3. 质检单据状态机（工序2/4：来料检/成品检） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-quality-inspection',
  'quality_inspection',
  '["pending", "in_progress", "pass", "fail", "re_inspect", "cancelled"]',
  '{"pending": ["in_progress", "cancelled"], "in_progress": ["pass", "fail"], "fail": ["re_inspect", "cancelled"], "re_inspect": ["in_progress"]}',
  'pending',
  1,
  NOW(),
  NOW()
);

-- ========== 4. 出库单状态机（工序5：出库备运） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-outbound-order',
  'outbound_order',
  '["draft", "confirmed", "shipped", "cancelled"]',
  '{"draft": ["confirmed", "cancelled"], "confirmed": ["shipped"]}',
  'draft',
  1,
  NOW(),
  NOW()
);

-- ========== 5. 发货单状态机（工序6：物流发货） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-shipment',
  'shipment',
  '["created", "picking", "shipped", "in_transit", "delivered", "received", "closed", "exception", "cancelled"]',
  '{"created": ["picking", "shipped", "cancelled"], "picking": ["shipped"], "shipped": ["in_transit", "delivered"], "in_transit": ["delivered", "exception"], "delivered": ["received"], "received": ["closed"], "exception": ["in_transit", "cancelled"]}',
  'created',
  1,
  NOW(),
  NOW()
);

-- ========== 6. 现场单据状态机（工序7/8/9：安装/验收/签收） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-field-document',
  'field_document',
  '["planned", "pending", "in_progress", "completed", "confirmed", "active", "cancelled"]',
  '{"planned": ["in_progress", "cancelled"], "pending": ["in_progress", "cancelled"], "in_progress": ["completed"], "completed": ["confirmed"], "confirmed": ["active"]}',
  'planned',
  1,
  NOW(),
  NOW()
);

-- ========== 7. 销售订单状态机 ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-sales-order',
  'sales_order',
  '["draft", "confirmed", "shipped", "closed", "cancelled"]',
  '{"draft": ["confirmed", "cancelled"], "confirmed": ["shipped", "cancelled"], "shipped": ["closed"]}',
  'draft',
  1,
  NOW(),
  NOW()
);

-- ========== 8. 批次状态机（覆盖十步工序流转） ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active, created_at, updated_at)
VALUES (
  'sm-goods-batch',
  'goods_batch',
  '["procurement", "quality_incoming", "production", "quality_final", "outbound", "shipping", "installation", "acceptance", "delivery-receipt", "assets", "rejected"]',
  '{"procurement": ["quality_incoming"], "quality_incoming": ["production", "outbound", "rejected"], "production": ["quality_final"], "quality_final": ["outbound", "rejected"], "outbound": ["shipping"], "shipping": ["installation"], "installation": ["acceptance"], "acceptance": ["delivery-receipt"], "delivery-receipt": ["assets"]}',
  'procurement',
  1,
  NOW(),
  NOW()
);
