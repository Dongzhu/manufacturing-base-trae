-- 回填 bom_no：BOM-{product_code}-{version}
UPDATE boms b
  INNER JOIN products p ON b.product_id = p.id
  SET b.bom_no = CONCAT('BOM-', p.code, '-', b.version)
  WHERE b.bom_no IS NULL;

-- 回填 bom_items.process_stage：根据子系统自动分配
UPDATE bom_items SET process_stage = 'installation', sub_process = 'VS-4' WHERE subsystem_id IS NOT NULL AND level = 4;
UPDATE bom_items SET process_stage = 'production' WHERE subsystem_id IS NOT NULL AND level = 3;
UPDATE bom_items SET process_stage = 'procurement' WHERE process_stage IS NULL;
