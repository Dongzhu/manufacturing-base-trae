-- 三级BOM系统 v3.1 升级：Keyset 分页索引
-- 版本：V3.1 BOM Three-Level Upgrade
-- 日期：2026-07-07
-- 目的：支持 ListBOMItemsKeyset 的 WHERE (created_at, id) < (?, ?) 分页

CREATE INDEX idx_bom_items_bom_created_id ON bom_items(bom_id, created_at DESC, id DESC);
