-- 028_bom_studio_v42_dynamic_fields.sql
-- 目的：BOM Studio v4.2 动态数据集成 - 扩展 bom_items/materials/bom_subsystems/bom_item_substitutes 表
-- 依赖：027_bom_lock_version.sql
-- 数据：所有新列默认为 NULL，幂等可重入；存量数据无需回填
-- 注意：SQLite 模式下 GORM AutoMigrate 通过 struct 字段自动加列；本文件供 MySQL 手动迁移

-- bom_items 扩展字段（v4.2 BOM Studio 深化）
ALTER TABLE bom_items ADD COLUMN material_type VARCHAR(30) DEFAULT NULL COMMENT '物料类型';
ALTER TABLE bom_items ADD COLUMN custom_fields JSON DEFAULT NULL COMMENT '扩展属性 JSON';
ALTER TABLE bom_items ADD COLUMN model_3d JSON DEFAULT NULL COMMENT '3D 模型 JSON';

-- materials 扩展字段（v4.1 BOM Studio 组件库显示属性 - 同步）
ALTER TABLE materials ADD COLUMN icon VARCHAR(50) DEFAULT NULL COMMENT '物料图标';
ALTER TABLE materials ADD COLUMN color VARCHAR(20) DEFAULT NULL COMMENT '物料主题色';
ALTER TABLE materials ADD COLUMN custom_fields JSON DEFAULT NULL COMMENT '扩展属性 JSON';
ALTER TABLE materials ADD COLUMN model_3d JSON DEFAULT NULL COMMENT '3D 模型 JSON';

-- 索引：常用字段查询优化
CREATE INDEX idx_materials_category ON materials(category);
CREATE INDEX idx_materials_make_or_buy ON materials(make_or_buy);

-- bom_items 反查索引
CREATE INDEX idx_bom_items_material_type ON bom_items(material_type);

-- 兼容修复：bom_subsystems / bom_item_substitutes 长度与时间戳列
ALTER TABLE bom_subsystems       MODIFY COLUMN bom_id      VARCHAR(36) NOT NULL;
ALTER TABLE bom_subsystems       MODIFY COLUMN id          VARCHAR(36) NOT NULL;
ALTER TABLE bom_subsystems       ADD COLUMN updated_at     DATETIME DEFAULT NULL;
ALTER TABLE bom_subsystems       ADD COLUMN model_3d       JSON DEFAULT NULL;
ALTER TABLE bom_subsystems       ADD COLUMN custom_fields  JSON DEFAULT NULL;

ALTER TABLE bom_item_substitutes MODIFY COLUMN bom_item_id  VARCHAR(36) NOT NULL;
ALTER TABLE bom_item_substitutes MODIFY COLUMN material_id  VARCHAR(36) NOT NULL DEFAULT '';
ALTER TABLE bom_item_substitutes MODIFY COLUMN id          VARCHAR(36) NOT NULL;
ALTER TABLE bom_item_substitutes ADD COLUMN updated_at     DATETIME DEFAULT NULL;

ALTER TABLE bom_change_notifications ADD COLUMN updated_at DATETIME DEFAULT NULL;
