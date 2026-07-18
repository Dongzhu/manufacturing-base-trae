-- Migration 031: BOM Studio v4.3 — 工序/子工序独立表 bom_process_routes
-- 目的：让 process_stage / sub_process 字段从硬编码升级为可维护的工艺库
-- 日期：2026-07-09
-- 作者：AI 编程助手

CREATE TABLE IF NOT EXISTS bom_process_routes (
    id            VARCHAR(36) PRIMARY KEY,
    code          VARCHAR(30) NOT NULL,
    name          VARCHAR(100) NOT NULL,
    parent_code   VARCHAR(30) DEFAULT NULL,
    sort_order    INT NOT NULL DEFAULT 0,
    workstation   VARCHAR(50) DEFAULT NULL,
    setup_minutes DECIMAL(8,2) DEFAULT 0,
    run_minutes   DECIMAL(8,2) DEFAULT 0,
    description   TEXT,
    lock_version  INT NOT NULL DEFAULT 0,
    created_at    DATETIME DEFAULT NULL,
    updated_at    DATETIME DEFAULT NULL,
    UNIQUE KEY uk_process_routes_code (code),
    KEY idx_process_routes_parent (parent_code),
    KEY idx_process_routes_sort (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 种子数据：典型相机BOM工艺路线（9 道工序 + 子工序）
INSERT INTO bom_process_routes (id, code, name, parent_code, sort_order, workstation, setup_minutes, run_minutes, description, created_at, updated_at) VALUES
(UUID(), 'OP-010', 'SMT贴片',    NULL,     10, 'SMT线',     15, 35,   'SMT表面贴装',            NOW(), NOW()),
(UUID(), 'OP-020', 'PCBA测试',   'OP-010', 20, '测试工位',  2,  8,    'PCBA功能测试',           NOW(), NOW()),
(UUID(), 'OP-030', '镜头组装',   'OP-020', 30, '组装线1',   3,  10,   '镜头模组组装',           NOW(), NOW()),
(UUID(), 'OP-040', '灯板组装',   'OP-030', 40, '组装线1',   2,  6,    '红外补光灯板组装',       NOW(), NOW()),
(UUID(), 'OP-050', '整机组装',   'OP-040', 50, '组装线2',   5,  15,   '外壳+PCBA+镜头整机组装', NOW(), NOW()),
(UUID(), 'OP-060', '固件烧录',   'OP-050', 60, '调试工位',  2,  5,    '主控固件烧录与配置',     NOW(), NOW()),
(UUID(), 'OP-070', '老化测试',   'OP-060', 70, '老化房',    5,  1440, '高温老化（默认24小时）', NOW(), NOW()),
(UUID(), 'OP-080', '图像校准',   'OP-070', 80, '调试工位',  3,  12,   '白平衡/曝光校准',        NOW(), NOW()),
(UUID(), 'OP-090', '终检包装',   'OP-080', 90, '包装线',    2,  7,    '终检+包装+贴标',         NOW(), NOW());
