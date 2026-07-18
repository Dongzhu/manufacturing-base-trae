-- 031_bom_product_id_nullable.sql
-- 目的：BOM Studio v4.3 项目级/批次级BOM - product_id 列允许 NULL
-- 依赖：025_three_level_bom_upgrade.sql
-- 数据：默认允许 NULL；存量数据无影响
-- 注意：SQLite 模式下 GORM AutoMigrate 通过 struct 字段自动加列；本文件供 MySQL 手动迁移

-- v4.3: boms.product_id 允许 NULL（项目级/批次级BOM无产品）
-- 由于 product_id 参与了唯一索引 uk_bom_product_version，需要先删除索引再修改列，最后重建索引
ALTER TABLE boms DROP INDEX uk_bom_product_version;
ALTER TABLE boms MODIFY COLUMN product_id CHAR(36) NULL COMMENT 'product id nullable for project/batch-level BOM v4.3';
ALTER TABLE boms ADD UNIQUE KEY uk_bom_product_version (product_id, version);

-- v4.3: 扩展项目/批次/父BOM/源BOM ID 字段长度以支持 UUID
ALTER TABLE boms MODIFY COLUMN project_id CHAR(36) DEFAULT NULL;
ALTER TABLE boms MODIFY COLUMN batch_id CHAR(36) DEFAULT NULL;
ALTER TABLE boms MODIFY COLUMN parent_bom_id CHAR(36) DEFAULT NULL;
ALTER TABLE boms MODIFY COLUMN source_bom_id CHAR(36) DEFAULT NULL;

-- v4.3: BOM 继承/组装/覆盖关系表 ID 和关联字段扩展为 CHAR(36)
ALTER TABLE bom_inheritances DROP FOREIGN KEY fk_inh_parent;
ALTER TABLE bom_inheritances DROP FOREIGN KEY fk_inh_child;
ALTER TABLE bom_inheritances DROP FOREIGN KEY fk_bom_inheritances_child_bom;
ALTER TABLE bom_inheritances MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_inheritances MODIFY COLUMN parent_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_inheritances MODIFY COLUMN child_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_inheritances ADD CONSTRAINT fk_inh_parent FOREIGN KEY (parent_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE bom_inheritances ADD CONSTRAINT fk_inh_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE bom_assemblies DROP FOREIGN KEY fk_asm_assembly;
ALTER TABLE bom_assemblies DROP FOREIGN KEY fk_asm_component;
ALTER TABLE bom_assemblies MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_assemblies MODIFY COLUMN assembly_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_assemblies MODIFY COLUMN component_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_assemblies ADD CONSTRAINT fk_asm_assembly FOREIGN KEY (assembly_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE bom_assemblies ADD CONSTRAINT fk_asm_component FOREIGN KEY (component_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE bom_overrides DROP FOREIGN KEY fk_ovr_child;
ALTER TABLE bom_overrides DROP FOREIGN KEY fk_ovr_parent_item;
ALTER TABLE bom_overrides MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_overrides MODIFY COLUMN child_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_overrides MODIFY COLUMN parent_item_id CHAR(36) NOT NULL;
ALTER TABLE bom_overrides MODIFY COLUMN new_material_id CHAR(36) DEFAULT NULL;
ALTER TABLE bom_overrides ADD CONSTRAINT fk_ovr_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE bom_overrides ADD CONSTRAINT fk_ovr_parent_item FOREIGN KEY (parent_item_id) REFERENCES bom_items(id) ON DELETE CASCADE ON UPDATE CASCADE;
