-- =====================================================
-- Migration 034: 创建独立测试库 schema (bom_staging)
-- 目标:为 BOM Guard 8 层防护链提供独立测试环境
--      与主库 manufacturing_base 共享 MySQL 实例
--      所有 staging/沙箱写操作写入此 schema,commit 后再迁回主库
-- 创建时间: 2026-07-09
-- 依赖: 033_bom_safety_pipeline.sql (主库 BOM 表结构)
-- =====================================================

-- 1. 创建独立 schema
CREATE DATABASE IF NOT EXISTS bom_staging
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

-- 切换到新 schema
USE bom_staging;

-- 2. 镜像主库 BOM 核心表结构 (仅 schema, 不复制数据)
--    注意:bom_staging 的表用于沙箱重放,每次 session 推 staging 时
--    清空这些 staging_* 表 → 重放 edits → 校验 → 通过则提交
--    业务表 (projects/batches/products) 不复制,主库权威

-- 2.1 boms (主表)
CREATE TABLE IF NOT EXISTS boms (
  id                CHAR(36) PRIMARY KEY,
  bom_no            VARCHAR(64) NOT NULL,
  version           VARCHAR(20) NOT NULL DEFAULT '1.0',
  bom_scope         VARCHAR(20) NOT NULL COMMENT 'project/batch/product',
  project_id        CHAR(36),
  batch_id          CHAR(36),
  product_id        CHAR(36),
  parent_bom_id     CHAR(36),
  status            VARCHAR(20) NOT NULL DEFAULT 'draft',
  is_active         TINYINT(1) DEFAULT 0,
  description       TEXT,
  lock_version      INT DEFAULT 0,
  effective_date    DATE,
  expiry_date       DATE,
  created_by        CHAR(36),
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at        DATETIME,
  INDEX idx_bom_no (bom_no),
  INDEX idx_scope (bom_scope),
  INDEX idx_project (project_id),
  INDEX idx_batch (batch_id),
  INDEX idx_product (product_id),
  INDEX idx_parent (parent_bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.2 bom_items (物料项)
CREATE TABLE IF NOT EXISTS bom_items (
  id                CHAR(36) PRIMARY KEY,
  bom_id            CHAR(36) NOT NULL,
  material_id       CHAR(36) NOT NULL,
  subsystem_id      CHAR(36),
  parent_item_id    CHAR(36),
  item_no           VARCHAR(50),
  item_type         VARCHAR(30) NOT NULL DEFAULT 'part' COMMENT 'part/component/semi/package/raw',
  quantity          DECIMAL(18,4) NOT NULL DEFAULT 1,
  unit              VARCHAR(20) NOT NULL DEFAULT '件',
  is_key_part       TINYINT(1) DEFAULT 0,
  is_virtual        TINYINT(1) DEFAULT 0,
  is_auxiliary      TINYINT(1) DEFAULT 0,
  position_no       VARCHAR(50),
  spec              VARCHAR(255),
  remark            TEXT,
  supplier_id       CHAR(36),
  sort_order        INT DEFAULT 0,
  level_index       INT DEFAULT 0,
  model_3d          VARCHAR(255),
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at        DATETIME,
  INDEX idx_bom (bom_id),
  INDEX idx_material (material_id),
  INDEX idx_subsystem (subsystem_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.3 bom_subsystems (子系统)
CREATE TABLE IF NOT EXISTS bom_subsystems (
  id                CHAR(36) PRIMARY KEY,
  bom_id            CHAR(36) NOT NULL,
  code              VARCHAR(50) NOT NULL,
  name              VARCHAR(100) NOT NULL,
  description       TEXT,
  parent_subsystem_id CHAR(36),
  sort_order        INT DEFAULT 0,
  remark            TEXT,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_bom (bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.4 bom_inheritances (继承)
CREATE TABLE IF NOT EXISTS bom_inheritances (
  id                CHAR(36) PRIMARY KEY,
  parent_bom_id     CHAR(36) NOT NULL,
  child_bom_id      CHAR(36) NOT NULL,
  inherit_strategy  VARCHAR(30) NOT NULL DEFAULT 'deep',
  is_active         TINYINT(1) DEFAULT 1,
  remark            TEXT,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_parent (parent_bom_id),
  INDEX idx_child (child_bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.5 bom_assemblies (组装)
CREATE TABLE IF NOT EXISTS bom_assemblies (
  id                CHAR(36) PRIMARY KEY,
  assembly_bom_id   CHAR(36) NOT NULL,
  component_bom_id  CHAR(36) NOT NULL,
  quantity          DECIMAL(18,4) NOT NULL DEFAULT 1,
  unit              VARCHAR(20) NOT NULL DEFAULT '件',
  sort_order        INT DEFAULT 0,
  remark            TEXT,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_assembly (assembly_bom_id),
  INDEX idx_component (component_bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.6 bom_overrides (覆盖)
CREATE TABLE IF NOT EXISTS bom_overrides (
  id                CHAR(36) PRIMARY KEY,
  bom_id            CHAR(36) NOT NULL,
  parent_item_id    CHAR(36) NOT NULL,
  override_field    VARCHAR(50) NOT NULL,
  override_value    TEXT,
  is_active         TINYINT(1) DEFAULT 1,
  remark            TEXT,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_bom (bom_id),
  INDEX idx_parent_item (parent_item_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2.7 bom_item_substitutes (替代件)
CREATE TABLE IF NOT EXISTS bom_item_substitutes (
  id                CHAR(36) PRIMARY KEY,
  bom_item_id       CHAR(36) NOT NULL,
  material_id       CHAR(36) NOT NULL,
  priority          INT DEFAULT 0,
  ratio             DECIMAL(10,4) DEFAULT 1,
  is_active         TINYINT(1) DEFAULT 1,
  remark            TEXT,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_bom_item (bom_item_id),
  INDEX idx_material (material_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3. BOM Guard 沙箱 session 与 staging 报告表

-- 3.1 staging 校验报告表
CREATE TABLE IF NOT EXISTS bom_staging_reports (
  id                 CHAR(36) PRIMARY KEY,
  session_id         CHAR(36) NOT NULL,
  status             VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/passed/failed',
  affected_tables    JSON COMMENT '[{table,row_count,op}]',
  validation_results JSON COMMENT '[{check,passed,message}]',
  errors             JSON COMMENT '[错误明细]',
  tested_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_session (session_id),
  INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3.2 staging 应用的 edits 记录 (用于审计)
CREATE TABLE IF NOT EXISTS bom_staging_edits (
  id           CHAR(36) PRIMARY KEY,
  session_id   CHAR(36) NOT NULL,
  edit_op      VARCHAR(30) NOT NULL,
  entity_type  VARCHAR(50) NOT NULL,
  entity_id    CHAR(36),
  old_value    JSON,
  new_value    JSON,
  applied_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 4. 操作前快照表 (本地 staging 副本,commit 时与主库对比)
CREATE TABLE IF NOT EXISTS bom_staging_pre_snapshots (
  id              CHAR(36) PRIMARY KEY,
  session_id      CHAR(36) NOT NULL,
  bom_id          CHAR(36) NOT NULL,
  bom_scope       VARCHAR(20) NOT NULL,
  snapshot_data   JSON NOT NULL COMMENT '主库 BOM 全量快照',
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_session (session_id),
  INDEX idx_bom (bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 5. 审计日志 staging 副本
CREATE TABLE IF NOT EXISTS bom_staging_audit_logs (
  id           CHAR(36) PRIMARY KEY,
  session_id   CHAR(36) NOT NULL,
  actor_id     CHAR(36) NOT NULL,
  action       VARCHAR(50) NOT NULL,
  entity_type  VARCHAR(50),
  bom_id       CHAR(36),
  result       VARCHAR(20),
  payload      JSON,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_session (session_id),
  INDEX idx_bom (bom_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =====================================================
-- 6. 授权 (可选,如果需要限定特定用户)
-- =====================================================
-- GRANT ALL PRIVILEGES ON bom_staging.* TO 'manufacturing'@'%';
-- FLUSH PRIVILEGES;

-- =====================================================
-- 完成 (2026-07-09): bom_staging 独立测试库就绪
-- =====================================================
