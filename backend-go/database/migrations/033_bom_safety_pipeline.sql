-- =====================================================
-- BOM 数据安全管线迁移 (Migration 033)
-- 目标：沙箱隔离 + 作用域密码 + 操作前备份 + 审核队列 + 回滚
-- 创建时间：2026-07-09
-- 依赖：025_three_level_bom_upgrade.sql, 031_bom_product_id_nullable.sql, 032_user_operation_password.sql
-- 说明：
--   1. 新建 7 类沙箱镜像表（CREATE TABLE LIKE 主表 + session 列）
--   2. 新建 bom_scope_passwords / bom_operation_backups / bom_approval_requests / bom_sandbox_sessions
--   3. ALTER 现有表 varchar(20) → CHAR(36)（修 UUID 36 字符 1406 错误）
-- 注意：boms/bom_inheritances/bom_assemblies/bom_overrides/bom_subsystems 已由 031 处理
-- =====================================================

-- ---------- 0. 防御性外键清理辅助（幂等） ----------
-- 用于安全 DROP 可能存在的外键约束（MySQL 无 IF EXISTS 语法，用 information_schema 判断）
DROP PROCEDURE IF EXISTS pr_drop_fk_if_exists;
DELIMITER //
CREATE PROCEDURE pr_drop_fk_if_exists(IN p_table VARCHAR(64), IN p_fk VARCHAR(64))
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.TABLE_CONSTRAINTS
             WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = p_table AND CONSTRAINT_NAME = p_fk AND CONSTRAINT_TYPE = 'FOREIGN KEY') THEN
    SET @s = CONCAT('ALTER TABLE `', p_table, '` DROP FOREIGN KEY `', p_fk, '`');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END //
DELIMITER ;

-- ---------- 1. 现有表 ID 列 varchar(20) → CHAR(36) ----------

-- 1.1 bom_items（id / bom_id / material_id / parent_item_id / supplier_id）
CALL pr_drop_fk_if_exists('bom_overrides', 'fk_ovr_parent_item');
ALTER TABLE bom_items MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN material_id CHAR(36) NOT NULL;
ALTER TABLE bom_items MODIFY COLUMN parent_item_id CHAR(36) DEFAULT NULL;
ALTER TABLE bom_items MODIFY COLUMN supplier_id CHAR(36) DEFAULT NULL;
ALTER TABLE bom_items MODIFY COLUMN subsystem_id CHAR(36) DEFAULT NULL;
ALTER TABLE bom_overrides MODIFY COLUMN parent_item_id CHAR(36) NOT NULL;
ALTER TABLE bom_overrides ADD CONSTRAINT fk_ovr_parent_item FOREIGN KEY (parent_item_id) REFERENCES bom_items(id) ON DELETE CASCADE ON UPDATE CASCADE;

-- 1.2 bom_audit_logs（id / entity_id / project_id / batch_id）
ALTER TABLE bom_audit_logs MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_audit_logs MODIFY COLUMN entity_id CHAR(36) NOT NULL;
ALTER TABLE bom_audit_logs MODIFY COLUMN project_id CHAR(36) DEFAULT NULL;
ALTER TABLE bom_audit_logs MODIFY COLUMN batch_id CHAR(36) DEFAULT NULL;

-- 1.3 bom_sync_rules
ALTER TABLE bom_sync_rules MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_sync_rules MODIFY COLUMN source_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_sync_rules MODIFY COLUMN target_bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_sync_rules MODIFY COLUMN created_by CHAR(36) DEFAULT NULL;

-- 1.4 bom_change_notifications
ALTER TABLE bom_change_notifications MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_change_notifications MODIFY COLUMN bom_id CHAR(36) NOT NULL;
ALTER TABLE bom_change_notifications MODIFY COLUMN acknowledged_by CHAR(36) DEFAULT NULL;
ALTER TABLE bom_change_notifications MODIFY COLUMN changed_by CHAR(36) DEFAULT NULL;

-- 1.5 bom_config_templates（migration 025 建为 varchar(20)，模型已是 varchar(36)）
ALTER TABLE bom_config_templates MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_config_templates MODIFY COLUMN created_by CHAR(36) DEFAULT NULL;

-- 1.6 bom_config_rules
ALTER TABLE bom_config_rules MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_config_rules MODIFY COLUMN template_id CHAR(36) NOT NULL;

-- 1.7 bom_batch_operations
ALTER TABLE bom_batch_operations MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_batch_operations MODIFY COLUMN created_by CHAR(36) DEFAULT NULL;

-- 1.8 bom_item_substitutes（id / bom_item_id / material_id，模型已是 varchar(36)，防御性对齐）
ALTER TABLE bom_item_substitutes MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE bom_item_substitutes MODIFY COLUMN bom_item_id CHAR(36) NOT NULL;
ALTER TABLE bom_item_substitutes MODIFY COLUMN material_id CHAR(36) NOT NULL;

-- 清理辅助过程
DROP PROCEDURE IF EXISTS pr_drop_fk_if_exists;


-- =====================================================
-- 2. 沙箱会话表
-- =====================================================
CREATE TABLE IF NOT EXISTS bom_sandbox_sessions (
  id                   CHAR(36) PRIMARY KEY,
  bom_id               CHAR(36) NOT NULL,
  scope                VARCHAR(20) NOT NULL COMMENT 'project/batch/product',
  user_id              CHAR(36) NOT NULL,
  status               VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT 'active/committed/discarded/expired',
  source_bom_version   VARCHAR(20) COMMENT '克隆时主库 BOM 版本',
  source_lock_version  INT DEFAULT 0 COMMENT '克隆时主库 lock_version（commit 时乐观锁校验）',
  created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at           DATETIME NOT NULL COMMENT 'created_at + 2 小时',
  committed_at         DATETIME,
  committed_by         CHAR(36),
  commit_operation_id  CHAR(36) COMMENT '关联 bom_operation_backups.operation_id',
  approval_request_id  CHAR(36) COMMENT '关联 bom_approval_requests.id（高危时）',
  discarded_at         DATETIME,
  remark               TEXT,
  INDEX idx_user (user_id),
  INDEX idx_bom (bom_id),
  INDEX idx_status (status),
  INDEX idx_expires (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 沙箱编辑会话';


-- =====================================================
-- 3. 沙箱镜像表（CREATE TABLE LIKE 主表 + session 列）
--    保证与主表 schema 完全一致；promote 时字段一一映射
-- =====================================================

-- 3.1 沙箱 BOM 头
CREATE TABLE IF NOT EXISTS bom_sandbox_boms LIKE boms;
ALTER TABLE bom_sandbox_boms ADD COLUMN session_id CHAR(36) NOT NULL COMMENT '沙箱会话ID' AFTER id;
ALTER TABLE bom_sandbox_boms ADD COLUMN source_row_id CHAR(36) COMMENT '主库原行ID（新增行为NULL）';
ALTER TABLE bom_sandbox_boms ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert' COMMENT 'upsert/delete';
ALTER TABLE bom_sandbox_boms DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_boms ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_boms ADD INDEX idx_session (session_id);

-- 3.2 沙箱 BOM 物料项
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_items LIKE bom_items;
ALTER TABLE bom_sandbox_bom_items ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_items ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_items ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_items DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_items ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_items ADD INDEX idx_session (session_id);
ALTER TABLE bom_sandbox_bom_items ADD INDEX idx_session_bom (session_id, bom_id);

-- 3.3 沙箱 BOM 子系统
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_subsystems LIKE bom_subsystems;
ALTER TABLE bom_sandbox_bom_subsystems ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_subsystems ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_subsystems ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_subsystems DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_subsystems ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_subsystems ADD INDEX idx_session (session_id);

-- 3.4 沙箱 BOM 继承关系
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_inheritances LIKE bom_inheritances;
ALTER TABLE bom_sandbox_bom_inheritances ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_inheritances ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_inheritances ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_inheritances DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_inheritances ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_inheritances ADD INDEX idx_session (session_id);

-- 3.5 沙箱 BOM 组装关系
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_assemblies LIKE bom_assemblies;
ALTER TABLE bom_sandbox_bom_assemblies ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_assemblies ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_assemblies ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_assemblies DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_assemblies ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_assemblies ADD INDEX idx_session (session_id);

-- 3.6 沙箱 BOM 覆盖
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_overrides LIKE bom_overrides;
ALTER TABLE bom_sandbox_bom_overrides ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_overrides ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_overrides ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_overrides DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_overrides ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_overrides ADD INDEX idx_session (session_id);

-- 3.7 沙箱 BOM 替代件
CREATE TABLE IF NOT EXISTS bom_sandbox_bom_item_substitutes LIKE bom_item_substitutes;
ALTER TABLE bom_sandbox_bom_item_substitutes ADD COLUMN session_id CHAR(36) NOT NULL AFTER id;
ALTER TABLE bom_sandbox_bom_item_substitutes ADD COLUMN source_row_id CHAR(36);
ALTER TABLE bom_sandbox_bom_item_substitutes ADD COLUMN operation VARCHAR(20) NOT NULL DEFAULT 'upsert';
ALTER TABLE bom_sandbox_bom_item_substitutes DROP PRIMARY KEY;
ALTER TABLE bom_sandbox_bom_item_substitutes ADD PRIMARY KEY (id, session_id);
ALTER TABLE bom_sandbox_bom_item_substitutes ADD INDEX idx_session (session_id);


-- =====================================================
-- 4. 作用域操作密码表（按 BOM 作用域设置二次防篡改密码）
-- =====================================================
CREATE TABLE IF NOT EXISTS bom_scope_passwords (
  id                CHAR(36) PRIMARY KEY,
  scope             VARCHAR(20) NOT NULL COMMENT 'project/batch/product',
  scope_ref_id      CHAR(36) NOT NULL DEFAULT 'global' COMMENT '具体实体ID 或 global',
  password_hash     VARCHAR(255) NOT NULL COMMENT 'bcrypt 哈希',
  set_by            CHAR(36) NOT NULL,
  set_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_by        CHAR(36),
  updated_at        DATETIME,
  last_verified_at  DATETIME,
  last_verified_by  CHAR(36),
  is_active         TINYINT(1) DEFAULT 1,
  UNIQUE KEY uk_scope_ref (scope, scope_ref_id),
  INDEX idx_scope (scope)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 作用域操作密码（二次防篡改）';


-- =====================================================
-- 5. 操作前备份表（每次写主库前自动快照受影响行，支持回滚）
-- =====================================================
CREATE TABLE IF NOT EXISTS bom_operation_backups (
  id              CHAR(36) PRIMARY KEY,
  operation_id    CHAR(36) NOT NULL COMMENT '一次逻辑操作分组多行备份',
  bom_id          CHAR(36) NOT NULL,
  scope           VARCHAR(20) NOT NULL,
  op_type         VARCHAR(30) NOT NULL COMMENT 'edit_item/delete_bom/delete_item/inheritance/rollback/restore/...',
  table_name      VARCHAR(50) NOT NULL COMMENT 'boms/bom_items/bom_subsystems/...',
  row_id          CHAR(36) NOT NULL COMMENT '受影响行主键',
  action          VARCHAR(20) NOT NULL COMMENT 'insert/update/delete',
  snapshot_json   JSON COMMENT '操作前完整行快照（insert 时为NULL）',
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  created_by      CHAR(36) NOT NULL,
  status          VARCHAR(20) DEFAULT 'active' COMMENT 'active/consumed/rolled_back',
  rolled_back_at  DATETIME,
  rolled_back_by  CHAR(36),
  INDEX idx_operation (operation_id),
  INDEX idx_bom (bom_id),
  INDEX idx_status (status),
  INDEX idx_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 操作前备份（自动快照+回滚兜底）';


-- =====================================================
-- 6. 审核请求表（高危操作提交审核，批准后才写主库）
-- =====================================================
CREATE TABLE IF NOT EXISTS bom_approval_requests (
  id                   CHAR(36) PRIMARY KEY,
  op_type              VARCHAR(30) NOT NULL COMMENT 'delete_bom/delete_items/version_rollback/audit_restore/decompose/apply_template',
  scope                VARCHAR(20) NOT NULL,
  target_bom_id        CHAR(36) NOT NULL,
  sandbox_session_id   CHAR(36) COMMENT '关联沙箱会话',
  payload              JSON NOT NULL COMMENT '完整操作参数',
  before_snapshot_ref  CHAR(36) COMMENT '关联 bom_operation_backups.operation_id',
  requester_id         CHAR(36) NOT NULL,
  requester_name       VARCHAR(100),
  status               VARCHAR(20) DEFAULT 'pending' COMMENT 'pending/approved/rejected/cancelled',
  approver_id          CHAR(36),
  approver_name        VARCHAR(100),
  approver_comment     TEXT,
  created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  approved_at          DATETIME,
  resolved_at          DATETIME,
  INDEX idx_status (status),
  INDEX idx_requester (requester_id),
  INDEX idx_target (target_bom_id),
  INDEX idx_scope (scope),
  INDEX idx_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 高危操作审核队列';
