-- 回滚 BOM 层级化重构
ALTER TABLE bom_items
  DROP INDEX idx_bi_process,
  DROP INDEX idx_bi_parent,
  DROP INDEX idx_bi_subsystem,
  DROP COLUMN sort_order,
  DROP COLUMN is_key_part,
  DROP COLUMN scrap_rate,
  DROP COLUMN position_no,
  DROP COLUMN labor_minutes,
  DROP COLUMN sub_process,
  DROP COLUMN process_stage,
  DROP COLUMN level,
  DROP COLUMN parent_item_id,
  DROP COLUMN subsystem_id;

ALTER TABLE boms
  DROP INDEX idx_boms_status,
  DROP COLUMN parent_bom_id,
  DROP COLUMN change_reason,
  DROP COLUMN expiry_date,
  DROP COLUMN effective_date,
  DROP COLUMN status,
  DROP COLUMN bom_no;

DROP TABLE IF EXISTS bom_versions;
DROP TABLE IF EXISTS bom_item_processes;
DROP TABLE IF EXISTS bom_item_substitutes;
DROP TABLE IF EXISTS bom_subsystems;
