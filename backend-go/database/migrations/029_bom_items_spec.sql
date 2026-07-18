-- 029_bom_items_spec.sql
-- 目的：BOM Studio v4.2 行级规格字段 - bom_items 增加 spec 列，支持 BOM 级别的规格覆盖
-- 依赖：028_bom_studio_v42_dynamic_fields.sql
-- 数据：默认 NULL；存量数据无影响
-- 注意：SQLite 模式下 GORM AutoMigrate 通过 struct 字段自动加列；本文件供 MySQL 手动迁移

ALTER TABLE bom_items ADD COLUMN spec VARCHAR(200) DEFAULT NULL COMMENT '行级规格覆盖（优先级高于 material.spec）';

-- 索引：按规格过滤常用
CREATE INDEX idx_bom_items_spec ON bom_items(spec);
