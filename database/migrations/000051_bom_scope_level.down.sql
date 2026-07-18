-- 回滚：移除BOM的bom_scope字段
ALTER TABLE boms DROP INDEX idx_boms_scope;
ALTER TABLE boms DROP COLUMN bom_scope;
