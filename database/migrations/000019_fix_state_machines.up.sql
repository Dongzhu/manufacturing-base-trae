-- 对齐 state_machine_configs 与 domain/*/state.go 运行时状态键

UPDATE state_machine_configs SET
  states = '["draft", "submitted", "approved", "shipped", "received", "closed", "rejected", "cancelled"]',
  transitions = '{"draft": ["submitted", "cancelled"], "submitted": ["approved", "rejected", "cancelled"], "approved": ["shipped", "cancelled"], "shipped": ["received"], "received": ["closed"], "rejected": ["draft", "cancelled"]}',
  initial_state = 'draft'
WHERE entity_type = 'purchase_order';

UPDATE state_machine_configs SET
  states = '["planned", "released", "in_progress", "paused", "quality_check", "completed", "closed", "cancelled"]',
  transitions = '{"planned": ["released", "cancelled"], "released": ["in_progress", "cancelled"], "in_progress": ["quality_check", "paused", "cancelled"], "paused": ["in_progress", "cancelled"], "quality_check": ["completed", "in_progress"], "completed": ["closed"]}',
  initial_state = 'planned'
WHERE entity_type = 'production_order';

UPDATE state_machine_configs SET
  states = '["draft", "confirmed", "shipped", "closed", "cancelled"]',
  transitions = '{"draft": ["confirmed", "cancelled"], "confirmed": ["shipped", "cancelled"], "shipped": ["closed"]}',
  initial_state = 'draft'
WHERE entity_type = 'sales_order';

UPDATE state_machine_configs SET
  states = '["created", "picking", "shipped", "in_transit", "delivered", "received", "closed", "exception", "cancelled"]',
  transitions = '{"created": ["picking", "shipped", "cancelled"], "picking": ["shipped"], "shipped": ["in_transit", "delivered"], "in_transit": ["delivered", "exception"], "delivered": ["received"], "received": ["closed"], "exception": ["in_transit", "cancelled"]}',
  initial_state = 'created'
WHERE entity_type = 'shipment';
