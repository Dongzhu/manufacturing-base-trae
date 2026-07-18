-- 回滚至 000016 seed 原始状态机（与 domain 不一致，仅作 down 占位）

UPDATE state_machine_configs SET
  states = '["draft", "pending", "approved", "rejected", "executing", "completed", "cancelled"]',
  transitions = '{"draft": ["pending", "cancelled"], "pending": ["approved", "rejected", "cancelled"], "approved": ["executing", "cancelled"], "rejected": ["draft", "cancelled"], "executing": ["completed", "cancelled"]}',
  initial_state = 'draft'
WHERE entity_type = 'purchase_order';

UPDATE state_machine_configs SET
  states = '["planned", "in_progress", "paused", "completed", "cancelled"]',
  transitions = '{"planned": ["in_progress", "cancelled"], "in_progress": ["paused", "completed", "cancelled"], "paused": ["in_progress", "cancelled"]}',
  initial_state = 'planned'
WHERE entity_type = 'production_order';

UPDATE state_machine_configs SET
  states = '["draft", "pending", "confirmed", "shipped", "delivered", "completed", "cancelled"]',
  transitions = '{"draft": ["pending", "cancelled"], "pending": ["confirmed", "cancelled"], "confirmed": ["shipped", "cancelled"], "shipped": ["delivered", "cancelled"], "delivered": ["completed"]}',
  initial_state = 'draft'
WHERE entity_type = 'sales_order';

UPDATE state_machine_configs SET
  states = '["created", "in_transit", "arrived", "delivered", "cancelled"]',
  transitions = '{"created": ["in_transit", "cancelled"], "in_transit": ["arrived", "cancelled"], "arrived": ["delivered"]}',
  initial_state = 'created'
WHERE entity_type = 'shipment';
