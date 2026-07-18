-- 回滚：删除十步工序状态机配置，恢复由 000019_fix_state_machines.up.sql 管理的配置
DELETE FROM state_machine_configs WHERE entity_type IN (
  'purchase_order', 'production_order', 'quality_inspection', 'outbound_order',
  'shipment', 'field_document', 'goods_batch', 'sales_order'
);
