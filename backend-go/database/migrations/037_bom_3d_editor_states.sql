-- Migration 037: BOM Studio v4.7 — 3D 编辑器场景状态表 bom_3d_editor_states
-- 目的：持久化每个 BOM 的 3D 场景状态（相机、拆解系数、节点变换、颜色等）
-- 日期：2026-07-14
-- 作者：AI 编程助手

CREATE TABLE IF NOT EXISTS bom_3d_editor_states (
    id           VARCHAR(36) PRIMARY KEY,
    bom_id       VARCHAR(36) NOT NULL,
    scene_state  JSON NOT NULL,
    lock_version INT NOT NULL DEFAULT 0,
    created_at   DATETIME DEFAULT NULL,
    updated_at   DATETIME DEFAULT NULL,
    UNIQUE KEY uk_bom_3d_editor_states_bom (bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
