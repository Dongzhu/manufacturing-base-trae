-- 三级BOM系统 v3.1 升级：Keyset 分页索引回滚
DROP INDEX IF EXISTS idx_bom_items_bom_created_id ON bom_items;
