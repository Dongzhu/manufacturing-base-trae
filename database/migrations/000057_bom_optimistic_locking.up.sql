-- BOM Studio P2 收尾：乐观锁字段补齐
-- 用于 v2.1 BOM Studio P2 三大功能之一：乐观锁 + 冲突解决
-- 需求来源：bom-optimistic-locking-design-v1.md

SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 1. boms 表新增 lock_version 字段
ALTER TABLE `boms`
  ADD COLUMN `lock_version` INT NOT NULL DEFAULT 0
  COMMENT '乐观锁版本号，每次更新自增';

-- 2. bom_items 表新增 lock_version 字段
ALTER TABLE `bom_items`
  ADD COLUMN `lock_version` INT NOT NULL DEFAULT 0
  COMMENT '乐观锁版本号，每次更新自增';

-- 3. 索引（可选：用于按 lock_version 快速查询）
CREATE INDEX `idx_boms_lock_version` ON `boms`(`lock_version`);
CREATE INDEX `idx_bom_items_lock_version` ON `bom_items`(`lock_version`);
