-- 回滚 bom_no 回填
UPDATE boms SET bom_no = NULL WHERE bom_no IS NOT NULL;
-- 回滚 process_stage 回填
UPDATE bom_items SET process_stage = NULL, sub_process = NULL WHERE process_stage IS NOT NULL;
