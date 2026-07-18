-- Migration 036: BOM Studio v4.7 — per-BOM 工艺步骤表 bom_process_steps
-- 目的：让每个 BOM 拥有独立可编辑、可持久化的工艺路线（区别于全局工艺库 bom_process_routes）
-- 日期：2026-07-14
-- 作者：AI 编程助手

CREATE TABLE IF NOT EXISTS bom_process_steps (
    id           VARCHAR(36) PRIMARY KEY,
    bom_id       VARCHAR(36) NOT NULL,
    step_no      INT NOT NULL DEFAULT 0,
    code         VARCHAR(30) DEFAULT NULL,
    name         VARCHAR(100) NOT NULL,
    description  TEXT,
    workstation  VARCHAR(50) DEFAULT NULL,
    equipment    VARCHAR(50) DEFAULT NULL,
    operator     VARCHAR(50) DEFAULT NULL,
    setup_minutes DECIMAL(8,2) DEFAULT 0,
    run_minutes   DECIMAL(8,2) DEFAULT 0,
    duration_min  DECIMAL(8,2) DEFAULT 0,
    is_critical   TINYINT(1) NOT NULL DEFAULT 0,
    sort_order    INT NOT NULL DEFAULT 0,
    lock_version  INT NOT NULL DEFAULT 0,
    created_at    DATETIME DEFAULT NULL,
    updated_at    DATETIME DEFAULT NULL,
    KEY idx_bom_process_steps_bom (bom_id, sort_order),
    UNIQUE KEY uk_bom_process_steps_bom_stepno (bom_id, step_no),
    KEY idx_bom_process_steps_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
