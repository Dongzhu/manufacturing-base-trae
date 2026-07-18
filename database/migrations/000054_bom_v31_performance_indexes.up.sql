-- 三级BOM系统 v3.1 升级：性能索引
-- 版本：V3.1 BOM Three-Level Upgrade
-- 日期：2026-07-07

-- BOM 主表按 scope + active + 时间 复合索引（加速 ListByScope）
CREATE INDEX idx_boms_scope_active_created ON boms(bom_scope, is_active, created_at DESC);
CREATE INDEX idx_boms_product_scope ON boms(product_id, bom_scope, is_active);
CREATE INDEX idx_boms_project ON boms(project_id, bom_scope) WHERE project_id IS NOT NULL;
CREATE INDEX idx_boms_batch ON boms(batch_id, bom_scope) WHERE batch_id IS NOT NULL;

-- BOM 物料行 (bom_id, material_id) 复合索引（避免跨表 join N+1）
CREATE INDEX idx_bom_items_bom_material ON bom_items(bom_id, material_id);
CREATE INDEX idx_bom_items_material ON bom_items(material_id);
CREATE INDEX idx_bom_items_position ON bom_items(bom_id, position_no, sort_order);

-- 同步规则按源/目标对查询优化
CREATE INDEX idx_bom_sync_source ON bom_sync_rules(source_bom_id, is_active);
CREATE INDEX idx_bom_sync_target ON bom_sync_rules(target_bom_id, is_active);

-- 变更通知按状态/时间/范围（dashboard 通知中心）
CREATE INDEX idx_bom_notif_scope_status_created ON bom_change_notifications(bom_scope, status, created_at DESC);
CREATE INDEX idx_bom_notif_pending ON bom_change_notifications(status, severity, created_at DESC) WHERE status = 'pending';

-- 组态模板按 scope/active 索引
CREATE INDEX idx_bom_tpl_scope_active ON bom_config_templates(scope, is_active, created_at DESC);

-- 替代件 (bom_item_id, priority) 复合索引
CREATE INDEX idx_bom_subs_item_priority ON bom_item_substitutes(bom_item_id, priority);

-- 关系表
CREATE INDEX idx_inheritances_parent ON bom_inheritances(parent_bom_id);
CREATE INDEX idx_inheritances_child ON bom_inheritances(child_bom_id);
CREATE INDEX idx_assemblies_assembly ON bom_assemblies(assembly_bom_id, sort_order);
CREATE INDEX idx_assemblies_component ON bom_assemblies(component_bom_id);
CREATE INDEX idx_overrides_child ON bom_overrides(child_bom_id);
CREATE INDEX idx_overrides_parent_item ON bom_overrides(parent_item_id);
