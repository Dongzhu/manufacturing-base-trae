SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

ALTER TABLE `boms` DROP INDEX `idx_boms_lock_version`;
ALTER TABLE `bom_items` DROP INDEX `idx_bom_items_lock_version`;

ALTER TABLE `boms` DROP COLUMN `lock_version`;
ALTER TABLE `bom_items` DROP COLUMN `lock_version`;
