-- 导航菜单初始数据 (从前端硬编码迁移)
-- 使用 UUID() 生成唯一ID

-- 清空表（如果需要重新初始化）
-- TRUNCATE TABLE navigation_menus;

-- ========== 一级菜单（分组） ==========
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), NULL, 'dashboard', '仪表盘', '/', 'LayoutDashboard', 1, 0, 1),
(UUID(), NULL, 'procurement-group', '采购管理', NULL, 'ShoppingCart', 2, 1, 1),
(UUID(), NULL, 'quality-group', '质量管理', NULL, 'ScanSearch', 3, 1, 1),
(UUID(), NULL, 'production-group', '生产管理', NULL, 'Cog', 4, 1, 1),
(UUID(), NULL, 'warehouse-group', '仓储管理', NULL, 'Warehouse', 5, 1, 1),
(UUID(), NULL, 'shipping-group', '物流配送', NULL, 'Truck', 6, 1, 1),
(UUID(), NULL, 'field-group', '现场交付', NULL, 'Wrench', 7, 1, 1),
(UUID(), NULL, 'finance-group', '财务管理', NULL, 'CircleDollarSign', 8, 1, 1),
(UUID(), NULL, 'project-group', '项目管理', NULL, 'FolderOpen', 9, 0, 1),
(UUID(), NULL, 'contract-group', '合同管理', NULL, 'FileText', 10, 1, 1),
(UUID(), NULL, 'trace-group', '全链路追溯', NULL, 'GitBranch', 11, 0, 1),
(UUID(), NULL, 'template-group', '报表模板', NULL, 'FileText', 12, 0, 1),
(UUID(), NULL, 'system-group', '系统', NULL, 'Settings', 13, 1, 1);

-- ========== 采购子菜单 ==========
SET @procurement_id = (SELECT id FROM navigation_menus WHERE code = 'procurement-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @procurement_id, 'purchase-suppliers', '供应商', '/purchase/suppliers', 'Building2', 1, 0, 1),
(UUID(), @procurement_id, 'purchase-materials', '物料主数据', '/purchase/materials', 'Package', 2, 0, 1),
(UUID(), @procurement_id, 'purchase-orders', '采购订单', '/purchase/orders', 'ClipboardList', 3, 0, 1);

-- ========== 质量子菜单 ==========
SET @quality_id = (SELECT id FROM navigation_menus WHERE code = 'quality-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @quality_id, 'quality-inspections', '检验记录', '/quality/inspections', 'ScanSearch', 1, 0, 1),
(UUID(), @quality_id, 'quality-templates', '检验模板', '/quality/templates', 'Ruler', 2, 0, 1);

-- ========== 生产子菜单 ==========
SET @production_id = (SELECT id FROM navigation_menus WHERE code = 'production-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @production_id, 'production-orders', '生产工单', '/production/orders', 'ClipboardList', 1, 0, 1),
(UUID(), @production_id, 'production-products', '产品主数据', '/production/products', 'Package', 2, 0, 1),
(UUID(), @production_id, 'production-boms', '物料清单', '/production/boms', 'Puzzle', 3, 0, 1);

-- ========== 仓储子菜单 ==========
SET @warehouse_id = (SELECT id FROM navigation_menus WHERE code = 'warehouse-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @warehouse_id, 'warehouse-outbound', '出库备运', '/warehouse/outbound', 'Upload', 1, 0, 1),
(UUID(), @warehouse_id, 'warehouse-inventory', '仓储库存', '/warehouse/inventory', 'Warehouse', 2, 0, 1);

-- ========== 物流子菜单 ==========
SET @shipping_id = (SELECT id FROM navigation_menus WHERE code = 'shipping-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @shipping_id, 'shipments', '物流发货', '/logistics/shipments', 'Truck', 1, 0, 1),
(UUID(), @shipping_id, 'logistics-customers', '客户档案', '/logistics/customers', 'User', 2, 0, 1),
(UUID(), @shipping_id, 'sales-orders', '销售订单', '/logistics/sales-orders', 'FileText', 3, 0, 1);

-- ========== 现场交付子菜单 ==========
SET @field_id = (SELECT id FROM navigation_menus WHERE code = 'field-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active, meta_json) VALUES
(UUID(), @field_id, 'installations', '安装调试', '/field/installations', 'Wrench', 1, 0, 1, '{"fieldModuleKey": "installations"}'),
(UUID(), @field_id, 'acceptances', '验收上线', '/field/acceptances', 'CircleCheckBig', 2, 0, 1, '{"fieldModuleKey": "acceptances"}'),
(UUID(), @field_id, 'delivery-receipts', '签收入库', '/logistics/receipts', 'Inbox', 3, 0, 1, '{"fieldModuleKey": "delivery_receipts"}'),
(UUID(), @field_id, 'assets', '资产管理', '/assets', 'Landmark', 4, 0, 1, '{"fieldModuleKey": "assets"}');

-- ========== 财务子菜单 ==========
-- 支持收/付双向及项目/货品两种结算模型并存
SET @finance_id = (SELECT id FROM navigation_menus WHERE code = 'finance-group');

-- 1) 新增「开发收款管理」分组（收/付双向 + 开票/到账集成）
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @finance_id, 'finance-receipts', '开发收款管理', '/finance/receipts', 'HandCoins', 1, 0, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), is_active = 1;

SET @receipts_id = (SELECT id FROM navigation_menus WHERE code = 'finance-receipts');

-- 2) 「财务结算」与「收款记录」从 finance-group 改挂到 finance-receipts 下，保留原节点
UPDATE navigation_menus
   SET parent_id = @receipts_id, sort_order = 1
 WHERE code = 'finance-invoices' AND parent_id = @finance_id;

UPDATE navigation_menus
   SET parent_id = @receipts_id, sort_order = 2
 WHERE code = 'finance-payments' AND parent_id = @finance_id;

-- 3) 新增「项目结算管理」与「货物结算管理」并列节点
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @finance_id, 'finance-project-settlement', '项目结算管理', '/finance/project-settlement', 'FolderOpen', 2, 0, 1),
(UUID(), @finance_id, 'finance-goods-settlement',  '货物结算管理',  '/finance/goods-settlement',  'Package',     3, 0, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), is_active = 1;

-- ========== 项目子菜单（一级导航下仅1个子导航项且名称相同，直接合并为一级） ==========
SET @project_id = (SELECT id FROM navigation_menus WHERE code = 'project-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @project_id, 'projects', '项目管理', '/projects', 'FolderOpen', 1, 0, 1);

-- ========== 合同子菜单 ==========
SET @contract_id = (SELECT id FROM navigation_menus WHERE code = 'contract-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @contract_id, 'contracts', '合同管理', '/contracts', 'FileText', 1, 0, 1),
(UUID(), @contract_id, 'contract-templates', '合同模板', '/contracts/templates', 'FileSignature', 2, 0, 1),
(UUID(), @contract_id, 'contract-archives', '合同归档', '/contracts/archives', 'Archive', 3, 0, 1);

-- ========== 追溯子菜单（一级导航下仅1个子导航项且名称相同，直接合并为一级） ==========
SET @trace_id = (SELECT id FROM navigation_menus WHERE code = 'trace-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @trace_id, 'trace-graph', '全链路追溯', '/traceability', 'GitBranch', 1, 0, 1);

-- ========== 模板子菜单（一级导航下仅1个子导航项且名称相同，直接合并为一级） ==========
SET @template_id = (SELECT id FROM navigation_menus WHERE code = 'template-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @template_id, 'custom-templates', '报表模板', '/templates/reports', 'FileText', 1, 0, 1);

-- ========== 系统子菜单 ==========
SET @system_id = (SELECT id FROM navigation_menus WHERE code = 'system-group');
INSERT INTO navigation_menus (id, parent_id, code, name, path, icon, sort_order, is_group, is_active) VALUES
(UUID(), @system_id, 'visual-editor', '可视化编辑器', '/visual-editor', 'Paintbrush', 1, 0, 1),
(UUID(), @system_id, 'api-help', 'API帮助中心', '/help/api-docs', 'HelpCircle', 2, 0, 1),
(UUID(), @system_id, 'settings', '系统设置', '/settings', 'Settings', 3, 0, 1);

-- ========== 字段模块初始数据 ==========
INSERT INTO field_modules (id, module_key, module_name, module_type, icon, sort_order, is_active, schema_definition) VALUES
(UUID(), 'delivery-receipts', '送货回单', 'field', 'Inbox', 1, 1, '{"fields": [{"name": "doc_no", "label": "单据编号", "type": "text", "required": true}, {"name": "project_id", "label": "关联项目", "type": "select", "required": true}, {"name": "signer_name", "label": "签收人", "type": "text"}, {"name": "signed_at", "label": "签收时间", "type": "datetime"}, {"name": "remark", "label": "备注", "type": "textarea"}]}'),
(UUID(), 'installations', '安装记录', 'field', 'Wrench', 2, 1, '{"fields": [{"name": "doc_no", "label": "单据编号", "type": "text", "required": true}, {"name": "project_id", "label": "关联项目", "type": "select", "required": true}, {"name": "install_date", "label": "安装日期", "type": "date"}, {"name": "installer", "label": "安装人员", "type": "text"}, {"name": "status", "label": "状态", "type": "select", "options": ["pending", "in_progress", "completed"]}, {"name": "remark", "label": "备注", "type": "textarea"}]}'),
(UUID(), 'acceptances', '验收记录', 'field', 'CircleCheckBig', 3, 1, '{"fields": [{"name": "doc_no", "label": "单据编号", "type": "text", "required": true}, {"name": "project_id", "label": "关联项目", "type": "select", "required": true}, {"name": "acceptance_date", "label": "验收日期", "type": "date"}, {"name": "acceptor", "label": "验收人员", "type": "text"}, {"name": "result", "label": "验收结果", "type": "select", "options": ["pending", "passed", "failed"]}, {"name": "remark", "label": "备注", "type": "textarea"}]}'),
(UUID(), 'assets', '资产管理', 'field', 'Landmark', 4, 1, '{"fields": [{"name": "asset_no", "label": "资产编号", "type": "text", "required": true}, {"name": "asset_name", "label": "资产名称", "type": "text", "required": true}, {"name": "project_id", "label": "关联项目", "type": "select"}, {"name": "location", "label": "存放位置", "type": "text"}, {"name": "status", "label": "状态", "type": "select", "options": ["active", "maintenance", "retired"]}, {"name": "remark", "label": "备注", "type": "textarea"}]}');

-- ========== 实体能力初始数据 ==========
INSERT INTO entity_capabilities (id, entity_type, capability_key, capability_name, capability_type, icon, sort_order, is_active, config_json) VALUES
(UUID(), 'purchase_order', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/purchase/orders/{id}/trace"}'),
(UUID(), 'purchase_order', 'revise', '修订', 'action', 'Edit', 2, 1, '{"api": "/api/v1/purchase/orders/{id}/revise"}'),
(UUID(), 'purchase_order', 'approve', '审批', 'action', 'CheckCircle', 3, 1, '{"api": "/api/v1/purchase/orders/{id}/approve"}'),
(UUID(), 'purchase_order', 'export', '导出', 'action', 'Download', 4, 1, '{"api": "/api/v1/purchase/orders/{id}/export"}'),
(UUID(), 'production_order', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/production/orders/{id}/trace"}'),
(UUID(), 'production_order', 'revise', '修订', 'action', 'Edit', 2, 1, '{"api": "/api/v1/production/orders/{id}/revise"}'),
(UUID(), 'production_order', 'approve', '审批', 'action', 'CheckCircle', 3, 1, '{"api": "/api/v1/production/orders/{id}/approve"}'),
(UUID(), 'project', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/projects/{id}/trace"}'),
(UUID(), 'project', 'linkage', '关联', 'link', 'Link', 2, 1, '{"api": "/api/v1/projects/{id}/linkage"}'),
(UUID(), 'contract', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/contracts/{id}/trace"}'),
(UUID(), 'contract', 'related', '关联单据', 'link', 'Link', 2, 1, '{"api": "/api/v1/contracts/{id}/related"}');

-- ========== 实体链接初始数据 ==========
INSERT INTO entity_links (id, source_entity_type, target_entity_type, link_type, link_name, display_order, is_active, config_json) VALUES
(UUID(), 'project', 'purchase_order', 'child', '采购订单', 1, 1, '{"displayField": "order_no", "api": "/api/v1/purchase/orders?project_id={source_id}"}'),
(UUID(), 'project', 'production_order', 'child', '生产订单', 2, 1, '{"displayField": "order_no", "api": "/api/v1/production/orders?project_id={source_id}"}'),
(UUID(), 'project', 'sales_order', 'child', '销售订单', 3, 1, '{"displayField": "order_no", "api": "/api/v1/logistics/sales-orders?project_id={source_id}"}'),
(UUID(), 'project', 'shipment', 'child', '发货单', 4, 1, '{"displayField": "shipment_no", "api": "/api/v1/logistics/shipments?project_id={source_id}"}'),
(UUID(), 'project', 'quality_inspection', 'child', '质检记录', 5, 1, '{"displayField": "inspection_no", "api": "/api/v1/quality/inspections?project_id={source_id}"}'),
(UUID(), 'project', 'contract', 'reference', '关联合同', 6, 1, '{"displayField": "contract_no", "api": "/api/v1/contracts?project_id={source_id}"}'),
(UUID(), 'purchase_order', 'project', 'parent', '所属项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}'),
(UUID(), 'purchase_order', 'supplier', 'reference', '供应商', 2, 1, '{"displayField": "name", "api": "/api/v1/purchase/suppliers/{target_id}"}'),
(UUID(), 'production_order', 'project', 'parent', '所属项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}'),
(UUID(), 'sales_order', 'customer', 'reference', '客户', 1, 1, '{"displayField": "name", "api": "/api/v1/logistics/customers/{target_id}"}'),
(UUID(), 'contract', 'project', 'reference', '关联项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}');

-- ========== 流程配置初始数据（与前端九步工序 processFlow.ts 对齐） ==========
INSERT INTO process_flows (id, flow_key, flow_name, flow_type, stages, transitions, is_default, is_active) VALUES
(UUID(), 'standard', '标准制造交付线', 'production', '["procurement", "production", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"]', '{"rules": [{"from": "procurement", "to": "production"}, {"from": "production", "to": "quality"}, {"from": "quality", "to": "outbound"}, {"from": "outbound", "to": "shipping"}, {"from": "shipping", "to": "delivery-receipt"}, {"from": "delivery-receipt", "to": "installation"}, {"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}', 1, 1),
(UUID(), 'direct-ship', '直发调拨线', 'production', '["procurement", "quality", "outbound", "shipping", "delivery-receipt", "installation", "acceptance", "assets"]', '{"rules": [{"from": "procurement", "to": "quality"}, {"from": "quality", "to": "outbound"}, {"from": "outbound", "to": "shipping"}, {"from": "shipping", "to": "delivery-receipt"}, {"from": "delivery-receipt", "to": "installation"}, {"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}', 0, 1),
(UUID(), 'service-only', '纯服务上线线', 'service', '["installation", "acceptance", "assets"]', '{"rules": [{"from": "installation", "to": "acceptance"}, {"from": "acceptance", "to": "assets"}]}', 0, 1);

-- ========== 状态机配置初始数据 ==========
INSERT INTO state_machine_configs (id, entity_type, states, transitions, initial_state, is_active) VALUES
(UUID(), 'purchase_order', '["draft", "pending", "approved", "rejected", "executing", "completed", "cancelled"]', '{"draft": ["pending", "cancelled"], "pending": ["approved", "rejected", "cancelled"], "approved": ["executing", "cancelled"], "rejected": ["draft", "cancelled"], "executing": ["completed", "cancelled"]}', 'draft', 1),
(UUID(), 'production_order', '["planned", "in_progress", "paused", "completed", "cancelled"]', '{"planned": ["in_progress", "cancelled"], "in_progress": ["paused", "completed", "cancelled"], "paused": ["in_progress", "cancelled"]}', 'planned', 1),
(UUID(), 'sales_order', '["draft", "pending", "confirmed", "shipped", "delivered", "completed", "cancelled"]', '{"draft": ["pending", "cancelled"], "pending": ["confirmed", "cancelled"], "confirmed": ["shipped", "cancelled"], "shipped": ["delivered", "cancelled"], "delivered": ["completed"]}', 'draft', 1),
(UUID(), 'shipment', '["created", "in_transit", "arrived", "delivered", "cancelled"]', '{"created": ["in_transit", "cancelled"], "in_transit": ["arrived", "cancelled"], "arrived": ["delivered"]}', 'created', 1),
(UUID(), 'contract', '["draft", "pending", "signed", "executing", "completed", "terminated"]', '{"draft": ["pending", "terminated"], "pending": ["signed", "terminated"], "signed": ["executing", "terminated"], "executing": ["completed", "terminated"]}', 'draft', 1);

-- ========== 仪表盘组件初始数据 ==========
INSERT INTO dashboard_widgets (id, widget_key, widget_name, widget_type, data_source, config_json, refresh_interval, sort_order, is_active) VALUES
(UUID(), 'project_summary', '项目概览', 'stat', '/api/v1/dashboard/summary', '{"metrics": ["total_projects", "active_projects", "completed_projects"]}', 60, 1, 1),
(UUID(), 'order_status', '订单状态分布', 'chart', '/api/v1/dashboard/order-status', '{"chartType": "pie", "colors": {"draft": "#gray", "pending": "#orange", "approved": "#green"}}', 60, 2, 1),
(UUID(), 'production_progress', '生产进度', 'chart', '/api/v1/dashboard/production-progress', '{"chartType": "bar"}', 60, 3, 1),
(UUID(), 'quality_rate', '质检合格率', 'stat', '/api/v1/dashboard/quality-rate', '{"format": "percentage"}', 60, 4, 1),
(UUID(), 'recent_activities', '最近活动', 'timeline', '/api/v1/dashboard/activities', '{"limit": 10}', 30, 5, 1);

-- ========== 导入导出模板初始数据 ==========
INSERT INTO import_export_templates (id, template_key, template_name, entity_type, template_type, column_config, validation_rules, default_values, is_default, is_active) VALUES
(UUID(), 'supplier_import', '供应商导入模板', 'supplier', 'import', '[{"field": "code", "label": "供应商编码", "required": true}, {"field": "name", "label": "供应商名称", "required": true}, {"field": "contact_name", "label": "联系人"}, {"field": "contact_phone", "label": "联系电话"}, {"field": "address", "label": "地址"}]', '{"code": {"pattern": "^[A-Z0-9]+$"}, "name": {"minLength": 2}}', '{"status": "active"}', 1, 1),
(UUID(), 'material_import', '物料导入模板', 'material', 'import', '[{"field": "code", "label": "物料编码", "required": true}, {"field": "name", "label": "物料名称", "required": true}, {"field": "spec", "label": "规格型号"}, {"field": "unit", "label": "单位", "default": "pcs"}, {"field": "category", "label": "分类"}]', '{"code": {"pattern": "^[A-Z0-9]+$"}}', '{"unit": "pcs"}', 1, 1),
(UUID(), 'bom_import', 'BOM导入模板', 'bom', 'import', '[{"field": "product_code", "label": "产品编码", "required": true}, {"field": "material_code", "label": "物料编码", "required": true}, {"field": "quantity", "label": "数量", "required": true, "type": "number"}, {"field": "unit", "label": "单位", "default": "pcs"}]', '{"quantity": {"min": 0}}', '{"unit": "pcs", "version": "1.0"}', 1, 1),
(UUID(), 'quality_import', '质检导入模板', 'quality_inspection', 'import', '[{"field": "inspection_no", "label": "质检编号", "required": true}, {"field": "source_type", "label": "来源类型", "required": true}, {"field": "source_id", "label": "来源ID", "required": true}, {"field": "result", "label": "结果", "default": "pending"}]', '{"result": {"enum": ["pending", "passed", "failed"]}}', '{"result": "pending"}', 1, 1);

-- ========== 显示标签初始数据 ==========
INSERT INTO display_labels (id, entity_type, field_name, label_text, label_type, display_order, is_active) VALUES
(UUID(), 'purchase_order', 'order_no', '采购订单号', 'field', 1, 1),
(UUID(), 'purchase_order', 'supplier_name', '供应商', 'field', 2, 1),
(UUID(), 'purchase_order', 'status', '状态', 'field', 3, 1),
(UUID(), 'purchase_order', 'total_amount', '总金额', 'field', 4, 1),
(UUID(), 'purchase_order', 'draft', '草稿', 'status', 5, 1),
(UUID(), 'purchase_order', 'pending', '待审批', 'status', 6, 1),
(UUID(), 'purchase_order', 'approved', '已审批', 'status', 7, 1),
(UUID(), 'production_order', 'order_no', '生产订单号', 'field', 1, 1),
(UUID(), 'production_order', 'product_name', '产品', 'field', 2, 1),
(UUID(), 'production_order', 'status', '状态', 'field', 3, 1),
(UUID(), 'production_order', 'planned_qty', '计划数量', 'field', 4, 1),
(UUID(), 'project', 'name', '项目名称', 'field', 1, 1),
(UUID(), 'project', 'code', '项目编码', 'field', 2, 1),
(UUID(), 'project', 'status', '状态', 'field', 3, 1),
(UUID(), 'project', 'current_stage', '当前阶段', 'field', 4, 1),
(UUID(), 'contract', 'contract_no', '合同编号', 'field', 1, 1),
(UUID(), 'contract', 'title', '合同标题', 'field', 2, 1),
(UUID(), 'contract', 'contract_type', '合同类型', 'field', 3, 1),
(UUID(), 'contract', 'total_amount', '合同金额', 'field', 4, 1);