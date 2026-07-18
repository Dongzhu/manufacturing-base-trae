-- =============================================================================
-- Migration 032: BOM 数据安全编辑与数据保护机制 — 元数据表
-- =============================================================================
-- 创建时间:2026-07-09
-- 说明:为 BOM 写操作增加 6 张元数据表(snapshot / op-log / approval / sandbox
--      session / risk rule)。本文件需在主库和沙箱库(manufacturing_sandbox)同时
--      执行,因为 staging 流程会把快照数据镜像到沙箱库。
-- =============================================================================

-- 1) 预快照表(全表 JSON,用于回滚/恢复)
CREATE TABLE IF NOT EXISTS bom_guard_pre_snapshots (
  id           VARCHAR(36) PRIMARY KEY,
  session_id   VARCHAR(36) NOT NULL,
  bom_id       VARCHAR(36) NOT NULL,
  bom_scope    VARCHAR(20) NOT NULL             COMMENT 'project/batch/product',
  table_name   VARCHAR(64) NOT NULL             COMMENT 'boms/bom_items/...',
  row_count    INT NOT NULL,
  payload_json LONGTEXT NOT NULL                COMMENT '该表全表 JSON',
  payload_hash CHAR(64) NOT NULL                COMMENT 'SHA-256 of payload',
  created_by   VARCHAR(36) NOT NULL,
  created_at   DATETIME NOT NULL,
  expire_at    DATETIME NOT NULL,
  consumed_at  DATETIME NULL                    COMMENT '被 commit/rollback 消费后填',
  INDEX idx_session (session_id),
  INDEX idx_bom (bom_id),
  INDEX idx_expire (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 操作前全表 JSON 快照';

-- 2) 操作日志表(覆盖读取/编辑/测试/审核/写回/回滚/备份)
CREATE TABLE IF NOT EXISTS bom_guard_operation_logs (
  id          VARCHAR(36) PRIMARY KEY,
  session_id  VARCHAR(36) NULL,
  actor_id    VARCHAR(36) NOT NULL,
  action      VARCHAR(40) NOT NULL
              COMMENT 'read/sandbox_edit/validate/backup/perm_check/approval_request/approval_review/approval_approve/staging/staging_verify/commit/rollback/restore',
  entity_type VARCHAR(40) NOT NULL,
  entity_id   VARCHAR(36) NULL,
  bom_id      VARCHAR(36) NULL,
  bom_scope   VARCHAR(20) NULL,
  result      VARCHAR(20) NOT NULL              COMMENT 'success/fail/denied/pending',
  error_msg   TEXT NULL,
  payload     JSON NULL,
  ip          VARCHAR(64) NULL,
  user_agent  VARCHAR(255) NULL,
  created_at  DATETIME NOT NULL,
  INDEX idx_actor_time (actor_id, created_at),
  INDEX idx_bom (bom_id),
  INDEX idx_session (session_id),
  INDEX idx_action_time (action, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 安全编辑操作全链路日志';

-- 3) 多级审批请求表
CREATE TABLE IF NOT EXISTS bom_approval_requests (
  id            VARCHAR(36) PRIMARY KEY,
  session_id    VARCHAR(36) NOT NULL,
  bom_id        VARCHAR(36) NOT NULL,
  bom_scope     VARCHAR(20) NOT NULL,
  action        VARCHAR(30) NOT NULL             COMMENT 'create/update/delete/sync/rollback',
  risk_level    VARCHAR(10) NOT NULL             COMMENT 'low/mid/high',
  status        VARCHAR(20) NOT NULL DEFAULT 'pending'
                COMMENT 'pending/reviewing/approved/rejected/canceled',
  requester_id  VARCHAR(36) NOT NULL,
  request_reason TEXT NULL,
  level_password_hashes JSON NULL                COMMENT '每级所需密码 bcrypt hash',
  current_level INT NOT NULL DEFAULT 1           COMMENT '当前等待的审核层级',
  required_levels INT NOT NULL                   COMMENT '需通过的层级数 1/2/3',
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  completed_at  DATETIME NULL,
  INDEX idx_status (status),
  INDEX idx_bom (bom_id),
  INDEX idx_requester (requester_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 多级审批请求';

-- 4) 多级审批步骤
CREATE TABLE IF NOT EXISTS bom_approval_steps (
  id           VARCHAR(36) PRIMARY KEY,
  request_id   VARCHAR(36) NOT NULL,
  level        INT NOT NULL                      COMMENT '1=复核 / 2=终审 / 3=管理员',
  role_required VARCHAR(40) NOT NULL             COMMENT 'bom_reviewer/bom_approver/bom_admin',
  password_required TINYINT(1) NOT NULL DEFAULT 0,
  status       VARCHAR(20) NOT NULL DEFAULT 'pending'
                COMMENT 'pending/approved/rejected',
  reviewer_id  VARCHAR(36) NULL,
  review_comment TEXT NULL,
  reviewed_at  DATETIME NULL,
  INDEX idx_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 多级审批步骤';

-- 5) 沙箱编辑会话
CREATE TABLE IF NOT EXISTS bom_sandbox_sessions (
  id           VARCHAR(36) PRIMARY KEY,
  user_id      VARCHAR(36) NOT NULL,
  bom_id       VARCHAR(36) NOT NULL,
  bom_scope    VARCHAR(20) NOT NULL,
  status       VARCHAR(20) NOT NULL DEFAULT 'editing'
                COMMENT 'editing/validating/backed_up/awaiting_approval/staging/staged/committing/committed/rolled_back/expired',
  edits_json   LONGTEXT NOT NULL                 COMMENT '暂存所有编辑操作 JSON',
  base_snapshot_id VARCHAR(36) NULL              COMMENT '对应的预快照 ID',
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  expire_at    DATETIME NOT NULL,
  INDEX idx_user (user_id),
  INDEX idx_bom (bom_id),
  INDEX idx_status (status),
  INDEX idx_expire (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 沙箱编辑会话';

-- 6) 风险等级规则
CREATE TABLE IF NOT EXISTS bom_guard_risk_rules (
  id          VARCHAR(36) PRIMARY KEY,
  action      VARCHAR(30) NOT NULL,
  bom_scope   VARCHAR(20) NOT NULL              COMMENT 'project/batch/product/*',
  risk_level  VARCHAR(10) NOT NULL              COMMENT 'low/mid/high',
  required_levels INT NOT NULL                  COMMENT '1/2/3',
  description VARCHAR(255) NULL,
  UNIQUE KEY uniq_rule (action, bom_scope)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM 风险等级与审批层级规则';

-- 初始化默认规则
INSERT IGNORE INTO bom_guard_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES
 (UUID(),'create','project','low',1,'新建项目级 BOM'),
 (UUID(),'update','project','low',1,'编辑项目级 BOM'),
 (UUID(),'delete','project','high',3,'删除项目级 BOM 需三级终审'),
 (UUID(),'create','batch','mid',2,'新建批次级 BOM 需二级复核'),
 (UUID(),'update','batch','mid',2,'编辑批次级 BOM 需二级复核'),
 (UUID(),'delete','batch','high',3,'删除批次级 BOM 需三级终审'),
 (UUID(),'create','product','low',1,'新建产品级 BOM'),
 (UUID(),'update','product','low',1,'编辑产品级 BOM'),
 (UUID(),'delete','product','high',3,'删除产品级 BOM 需三级终审'),
 (UUID(),'sync','*','high',3,'BOM 跨级同步需三级终审'),
 (UUID(),'rollback','*','high',3,'BOM 版本回滚需三级终审');
