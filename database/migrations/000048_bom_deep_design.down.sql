-- BOM深化设计回滚脚本

-- 删除新建表（按依赖关系倒序）
DROP TABLE IF EXISTS bom_cost_breakdown;
DROP TABLE IF EXISTS bom_where_used;
DROP TABLE IF EXISTS bom_point_devices;
DROP TABLE IF EXISTS bom_installation_points;
DROP TABLE IF EXISTS bom_change_items;
DROP TABLE IF EXISTS bom_changes;
DROP TABLE IF EXISTS bom_operation_materials;
DROP TABLE IF EXISTS bom_route_operations;
DROP TABLE IF EXISTS bom_routes;

-- 删除bom_items扩展字段
ALTER TABLE bom_items
  DROP COLUMN tooling_code,
  DROP COLUMN run_minutes,
  DROP COLUMN setup_minutes,
  DROP COLUMN operation_seq,
  DROP COLUMN workstation,
  DROP COLUMN unit_price_quoted,
  DROP COLUMN construction_scrap_rate,
  DROP COLUMN cable_spec,
  DROP COLUMN cable_length,
  DROP COLUMN point_code,
  DROP COLUMN installation_point,
  DROP COLUMN lead_time_days,
  DROP COLUMN is_critical,
  DROP COLUMN is_auxiliary,
  DROP COLUMN is_virtual,
  DROP COLUMN make_or_buy,
  DROP COLUMN supplier_id,
  DROP COLUMN total_price,
  DROP COLUMN unit_price,
  DROP COLUMN material_version,
  DROP COLUMN drawing_no,
  DROP COLUMN item_no,
  DROP COLUMN item_type;

-- 删除boms扩展字段
ALTER TABLE boms
  DROP COLUMN is_reference,
  DROP COLUMN currency,
  DROP COLUMN total_cost,
  DROP COLUMN overhead_cost,
  DROP COLUMN labor_cost,
  DROP COLUMN material_cost,
  DROP COLUMN approved_at,
  DROP COLUMN approved_by,
  DROP COLUMN created_by,
  DROP COLUMN bom_level,
  DROP COLUMN source_bom_id,
  DROP COLUMN project_id,
  DROP COLUMN industry_type,
  DROP COLUMN bom_type;

-- 删除materials扩展字段
ALTER TABLE materials
  DROP COLUMN is_key_material,
  DROP COLUMN is_auxiliary,
  DROP COLUMN is_virtual,
  DROP COLUMN preferred_supplier_id,
  DROP COLUMN lead_time_days,
  DROP COLUMN unit_price,
  DROP COLUMN material_version,
  DROP COLUMN drawing_no,
  DROP COLUMN make_or_buy,
  DROP COLUMN material_type;
