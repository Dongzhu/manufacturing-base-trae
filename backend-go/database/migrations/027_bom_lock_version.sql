-- 027_bom_lock_version.sql
-- 目的：为 BOM 三级关联表引入乐观锁版本号，支持并发编辑冲突检测
-- 依赖：026_bom_audit_and_optimization.sql
-- 数据：所有 lock_version 默认 0，幂等可重入；存量数据无需回填
-- 注意：SQLite 模式下 GORM AutoMigrate 通过 struct 字段自动加列；本文件供 MySQL 手动迁移

ALTER TABLE boms                ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_items           ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_subsystems      ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_item_substitutes ADD COLUMN lock_version INT NOT NULL DEFAULT 0;

-- 加速按 bom_id + lock_version 范围查询（冲突 diff 计算使用）
CREATE INDEX idx_bom_items_bom_lock ON bom_items(bom_id, lock_version);
CREATE INDEX idx_bom_subsystems_bom_lock ON bom_subsystems(bom_id, lock_version);
CREATE INDEX idx_bom_item_substitutes_bom_lock ON bom_item_substitutes(bom_item_id, lock_version);
