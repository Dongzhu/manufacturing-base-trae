-- 三级BOM系统 v3.1 升级：bom_items 增 updated_at + 乐观锁支持
-- 版本：V3.1 BOM Three-Level Upgrade
-- 日期：2026-07-07

-- 1) bom_items 增 updated_at 列（用于乐观锁）
ALTER TABLE bom_items
    ADD COLUMN updated_at DATETIME(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) AFTER created_at;

-- 2) bom_versions 增 change_summary（JSON 变更摘要）
ALTER TABLE bom_versions
    ADD COLUMN change_summary JSON NULL COMMENT '变更摘要（增/删/改统计）' AFTER snapshot,
    ADD COLUMN diff_stats JSON NULL COMMENT '差异统计' AFTER change_summary,
    ADD COLUMN created_by_name VARCHAR(100) NULL COMMENT '创建人姓名（冗余便于显示）' AFTER changed_by;

-- 3) bom_change_notifications 增 bom_no + scope 冗余
ALTER TABLE bom_change_notifications
    ADD INDEX idx_notif_scope_status (bom_scope, status, created_at DESC),
    ADD INDEX idx_notif_bom_created (bom_id, created_at DESC);

-- 4) bom_items 增 substitute_count 统计列（可选，提升列表性能）
ALTER TABLE bom_items
    ADD COLUMN substitute_count INT NOT NULL DEFAULT 0 COMMENT '替代件数量（冗余）' AFTER level;
