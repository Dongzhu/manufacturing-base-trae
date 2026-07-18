# BOM 数据安全编辑与数据保护机制 — 实施方案 v1.0

> 关联项目:`manufacturing-base-trae`  
> 关联目录:`backend-go/` (Go) + `frontend-vue/` (Vue3 + TS) + `database/migrations/` (SQL)  
> 创建日期:2026-07-09  
> 文档版本:v1.0 (配套设计与实施,详见 `.trae/documents/bom-data-safety-design-v1.md` 同源)

---

## 1. Context(为什么做这个变更)

**问题**:当前 BOM 写操作链路(`internal/service/production/bom_scope.go`、`bom_v2_service.go`、`bom_substitute_service.go`、`bom_version_service.go`、`bom_audit_service.go` 等约 12+ 写入口)在生产中暴露出以下风险:

1. **审计日志非事务一致性**:`_ = s.audit.RecordAudit(...)` 在大多数 `Delete*` / `AddItemSubstitute` / `BatchUpdate*` 路径上**不在数据事务内**,出现崩溃时 audit log 与主数据可能不一致。
2. **回滚能力不足**:`undo_stack.go` 内存态、30 分钟 TTL、上限 50,服务重启即丢失;`RestoreFromAudit` 只能基于 audit log 字段级重放,不保证完整性。
3. **无沙箱隔离**:编辑直接落主表,缺少试运行/写测试/差量验证。
4. **审批仅单步日志**:`approval.Service` 只有 `Record` + `ListByEntity`,无风险分级、无多级审核、无密码验证。
5. **删除/同步等高危操作无独立风控**:`DeleteBOM*`、`RollbackToVersion`、`SyncBOM`、`BatchDeleteBOMs` 任何用户可触发。
6. **缺少操作前数据快照**:`service.go:712 DeleteBOM` 删完才写 audit,无法回滚。
7. **多写入口散落**:handler 层面无统一拦截,每个 handler 各自负责鉴权/校验。

**目标**:为 BOM 数据管理系统增加一套完整的"读 → 沙箱 → 校验 → 备份 → 审核 → 测试库验证 → 写主库 → 审计 → 可回滚"端到端安全机制,覆盖 8 项要求,且对现有读取路径零侵入。

**用户已确认的方案**:
- 沙箱实现 = **独立 MySQL 沙箱库** `manufacturing_sandbox`
- 审批流程 = **多级逐层审批**(申请→复核→终审)
- 回滚粒度 = **全表 JSON 快照**

---

## 2. 总体架构 — 8 层防护链

```
┌──────────────────────────────────────────────────────────────────┐
│ ① 读取层 (READ)        │ 现有 Get* 路径,无任何变更 (零侵入)         │
├──────────────────────────────────────────────────────────────────┤
│ ② 编辑沙箱 (SANDBOX)   │ 写入 BOMGuardSession (memory)             │
│                        │ 全部变更先在沙箱内组装,无 DB 副作用        │
├──────────────────────────────────────────────────────────────────┤
│ ③ 校验 (VALIDATE)      │ 完整性/必填/数量/层级一致性/外键         │
├──────────────────────────────────────────────────────────────────┤
│ ④ 备份 (BACKUP)        │ 主库受影响表全表 JSON 快照 → bom_pre_snapshots│
├──────────────────────────────────────────────────────────────────┤
│ ⑤ 权限 (PERMISSION)    │ 角色+scope 校验 + 各级密码               │
├──────────────────────────────────────────────────────────────────┤
│ ⑥ 审核 (APPROVAL)      │ 多级审批:申请→复核→终审 (低/中/高风险) │
├──────────────────────────────────────────────────────────────────┤
│ ⑦ 测试库验证 (STAGING) │ 写入 manufacturing_sandbox,执行校验      │
│                        │ 失败/未通过审核 → 拒绝持久化              │
├──────────────────────────────────────────────────────────────────┤
│ ⑧ 持久化 (COMMIT)     │ 单一事务写主库 + 审计 + 通知 + 缓存失效   │
│                        │ 失败自动触发 ④ 备份的 rollback            │
└──────────────────────────────────────────────────────────────────┘
                       任意环节失败 → 一键回滚到 ④ 备份
```

---

## 3. 数据库与基础设施

### 3.1 新增配置 (.env + dsn)

**文件:**`d:\dev\manufacturing-base-trae\.env`(追加)

```ini
# BOM 安全沙箱(独立 MySQL 库)
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true

# 沙箱自动重建间隔(秒),0=禁用自动重建
BOM_SANDBOX_REFRESH_INTERVAL=3600

# 预快照保留期(天)
BOM_PRE_SNAPSHOT_TTL_DAYS=30
```

### 3.2 新建沙箱库与表结构

**新文件:**`d:\dev\manufacturing-base-trae\backend-go\database\migrations\032_bom_guard_schema.sql`

```sql
-- 1) 沙箱库自身元数据(在主库 + 沙箱库均创建)
CREATE TABLE IF NOT EXISTS bom_pre_snapshots (
  id           VARCHAR(36) PRIMARY KEY,
  session_id   VARCHAR(36) NOT NULL,
  bom_id       VARCHAR(36) NOT NULL,
  bom_scope    VARCHAR(20) NOT NULL,        -- project/batch/product
  table_name   VARCHAR(64) NOT NULL,        -- boms / bom_items / bom_subsystems ...
  row_count    INT NOT NULL,
  payload_json LONGTEXT NOT NULL,           -- 该表全表 JSON
  payload_hash CHAR(64) NOT NULL,
  created_by   VARCHAR(36) NOT NULL,
  created_at   DATETIME NOT NULL,
  expire_at    DATETIME NOT NULL,
  INDEX idx_session (session_id),
  INDEX idx_bom (bom_id),
  INDEX idx_expire (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2) 操作日志(覆盖读取/编辑/测试/审核/写回/回滚/备份)
CREATE TABLE IF NOT EXISTS bom_operation_logs (
  id          VARCHAR(36) PRIMARY KEY,
  session_id  VARCHAR(36),
  actor_id    VARCHAR(36) NOT NULL,
  action      VARCHAR(40) NOT NULL,          -- read/sandbox_edit/validate/backup/perm_check/approval_request/approval_review/approval_approve/staging/staging_verify/commit/rollback/restore
  entity_type VARCHAR(40) NOT NULL,
  entity_id   VARCHAR(36),
  bom_id      VARCHAR(36),
  bom_scope   VARCHAR(20),
  result      VARCHAR(20) NOT NULL,          -- success/fail/denied/pending
  error_msg   TEXT,
  payload     JSON,
  ip          VARCHAR(64),
  user_agent  VARCHAR(255),
  created_at  DATETIME NOT NULL,
  INDEX idx_actor_time (actor_id, created_at),
  INDEX idx_bom (bom_id),
  INDEX idx_session (session_id),
  INDEX idx_action_time (action, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3) 多级审批
CREATE TABLE IF NOT EXISTS bom_approval_requests (
  id            VARCHAR(36) PRIMARY KEY,
  session_id    VARCHAR(36) NOT NULL,
  bom_id        VARCHAR(36) NOT NULL,
  bom_scope     VARCHAR(20) NOT NULL,
  action        VARCHAR(30) NOT NULL,        -- create/update/delete/sync/rollback
  risk_level    VARCHAR(10) NOT NULL,        -- low/mid/high
  status        VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending/reviewing/approved/rejected/canceled
  requester_id  VARCHAR(36) NOT NULL,
  request_reason TEXT,
  level_password_hashes JSON,                -- 每级所需的密码 bcrypt hash
  current_level INT NOT NULL DEFAULT 1,      -- 当前等待的审核层级
  required_levels INT NOT NULL,              -- 需通过的层级数 1/2/3
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  completed_at  DATETIME,
  INDEX idx_status (status),
  INDEX idx_bom (bom_id),
  INDEX idx_requester (requester_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS bom_approval_steps (
  id           VARCHAR(36) PRIMARY KEY,
  request_id   VARCHAR(36) NOT NULL,
  level        INT NOT NULL,                 -- 1=复核 / 2=终审
  role_required VARCHAR(40) NOT NULL,        -- bom_reviewer / bom_approver / bom_admin
  password_required TINYINT(1) NOT NULL DEFAULT 0,
  status       VARCHAR(20) NOT NULL DEFAULT 'pending',
  reviewer_id  VARCHAR(36),
  review_comment TEXT,
  reviewed_at  DATETIME,
  INDEX idx_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 4) 沙箱会话
CREATE TABLE IF NOT EXISTS bom_sandbox_sessions (
  id           VARCHAR(36) PRIMARY KEY,
  user_id      VARCHAR(36) NOT NULL,
  bom_id       VARCHAR(36) NOT NULL,
  bom_scope    VARCHAR(20) NOT NULL,
  status       VARCHAR(20) NOT NULL DEFAULT 'editing',  -- editing/validating/backed_up/awaiting_approval/staging/staged/committing/committed/rolled_back/expired
  edits_json   LONGTEXT NOT NULL,            -- 暂存所有编辑操作
  base_snapshot_id VARCHAR(36),              -- 对应的预快照
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  expire_at    DATETIME NOT NULL,
  INDEX idx_user (user_id),
  INDEX idx_bom (bom_id),
  INDEX idx_status (status),
  INDEX idx_expire (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 5) 风险等级规则
CREATE TABLE IF NOT EXISTS bom_risk_rules (
  id          VARCHAR(36) PRIMARY KEY,
  action      VARCHAR(30) NOT NULL,
  bom_scope   VARCHAR(20) NOT NULL,
  risk_level  VARCHAR(10) NOT NULL,
  required_levels INT NOT NULL,
  description VARCHAR(255),
  UNIQUE KEY uniq_rule (action, bom_scope)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 初始化默认规则
INSERT IGNORE INTO bom_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES
 (UUID(),'create','project','low',1,'新建项目级BOM'),
 (UUID(),'update','project','low',1,'编辑项目级BOM'),
 (UUID(),'delete','project','high',3,'删除项目级BOM-需三级终审'),
 (UUID(),'create','batch','mid',2,'新建批次级BOM-需二级复核'),
 (UUID(),'update','batch','mid',2,'编辑批次级BOM-需二级复核'),
 (UUID(),'delete','batch','high',3,'删除批次级BOM-需三级终审'),
 (UUID(),'create','product','low',1,'新建产品级BOM'),
 (UUID(),'update','product','low',1,'编辑产品级BOM'),
 (UUID(),'delete','product','high',3,'删除产品级BOM-需三级终审'),
 (UUID(),'sync','*','high',3,'BOM 跨级同步-需三级终审'),
 (UUID(),'rollback','*','high',3,'BOM 版本回滚-需三级终审');
```

**同时**:`backend-go/scripts/create_sandbox_db.ps1` 新建(创建 manufacturing_sandbox 空库 + 套用 migrations 001~031 + 032)。

### 3.3 Go 侧多 DSN 支持

**修改文件:**`d:\dev\manufacturing-base-trae\backend-go\internal\pkg\dsn\dsn.go`  
**修改文件:**`d:\dev\manufacturing-base-trae\backend-go\internal\pkg\db\db.go`(无需大改,复用 `Connect`)

新增:`dsn.LoadSandbox()`、`dsn.Server()` 已有,直接用。  
新增:`internal/pkg/sandbox/client.go` — 沙箱连接池(复用 db.Connect)。

### 3.4 模型层

**新文件:**`d:\dev\manufacturing-base-trae\backend-go\internal\model\bom_guard.go` — 包含:
- `BOMPreSnapshot`
- `BOMOperationLog`
- `BOMApprovalRequest`
- `BOMApprovalStep`
- `BOMSandboxSession`
- `BOMRiskRule`

---

## 4. 后端实现

### 4.1 服务层(全部新增于 `internal/service/bomguard/`)

| 文件 | 职责 | 关键方法 |
|------|------|----------|
| `audit_log_service.go` | 操作日志 | `Record(ctx, in)` / `List(ctx, filter)` |
| `backup_service.go` | 预快照 | `CreateSnapshot(ctx, sessionID, bomID, scope, userID)` (tx 内全表 JSON 化) / `RestoreFromSnapshot(ctx, snapshotID)` / `CleanupExpired()` |
| `risk_service.go` | 风险评估 | `Evaluate(action, scope) → RiskLevel` / `GetRequiredLevels(...)` |
| `sandbox_session_service.go` | 沙箱会话 | `Open(ctx, userID, bomID, scope)` / `ApplyEdit(ctx, sessionID, edit)` / `Discard(ctx, sessionID)` / `Get(ctx, sessionID)` |
| `approval_service.go` | 多级审批 | `CreateRequest(ctx, sessionID, action, reason)` / `SubmitStep(ctx, requestID, level, password, comment, reviewerID)` / `Approve` / `Reject` / `GetStatus` |
| `staging_service.go` | 测试库验证 | `ApplyToSandbox(ctx, sessionID)` → 写入 manufacturing_sandbox + 自动跑一致性校验 / `VerifySandbox(ctx, sessionID)` 返回校验报告 |
| `commit_service.go` | 持久化编排 | `Commit(ctx, sessionID, approverID)` — 编排:加载快照 → 写主库事务 → audit → 通知 → 缓存失效 |
| `rollback_service.go` | 回滚 | `RollbackToSnapshot(ctx, snapshotID, reason, userID)` / `RollbackBySession(ctx, sessionID, reason, userID)` |
| `guard_middleware.go` | 写路径拦截(可选) | `GuardWrite(entityType, action)` — 包装 handler,自动串完整链路 |

### 4.2 写路径接入策略(最小侵入)

**策略 A — 包装层(推荐)**:  
保留所有现有 service 方法不变。在 `internal/api/router/router.go` 的 BOM 写路由上,通过新增的 `bom_guard_handler.go` 提供新端点 `POST /api/v1/bom-guard/operations`(接收一个 operation + payload,内部走沙箱→备份→审核→staging→commit 全流程)。前端将"保存"按钮改为调用 guard 端点,旧 endpoint 标记 deprecated 但保留兼容。

**策略 B — 中间件拦截**:  
新增 `middleware.BOMGuard(entityType, action)`,在写路由前自动执行 session+校验+备份。但因部分写是事务内多步,实现复杂度高,首版不采用,后续可加。

**首版采用策略 A。**

### 4.3 关键依赖图

```
HTTP request
  └─ handler.bom_guard.go
       └─ approvalSvc.CreateRequest(...)
       └─ backupSvc.CreateSnapshot(...)
       └─ sandboxSessionSvc.ApplyEdit(...)
       └─ stagingSvc.ApplyToSandbox(...)
       └─ [等待 approvalSvc.Approve(...)]   ←  用户在 UI 点击"提交审核"→ 复核人审批 → 终审人审批
       └─ commitSvc.Commit(...)             ←  审批通过后触发
              └─ 单一事务:
                   ├─ 写主库 (boms / bom_items / bom_subsystems / bom_item_substitutes / bom_versions / bom_change_notifications)
                   ├─ 写 bom_audit_logs (字段级)
                   ├─ 写 bom_operation_logs (commit success)
                   ├─ 写 bom_pre_snapshots (mark as consumed)
                   └─ 失效 Redis 缓存
       └─ auditSvc.Record(...)
```

### 4.4 新增 API 端点(全部 `/api/v1/bom-guard/*`)

| Method | Path | 说明 |
|--------|------|------|
| POST | `/operations/session/open` | 开启编辑沙箱 |
| GET | `/operations/session/:id` | 查询沙箱状态 |
| POST | `/operations/session/:id/edit` | 提交编辑(写沙箱内存) |
| POST | `/operations/session/:id/validate` | 校验沙箱 |
| POST | `/operations/session/:id/backup` | 创建预快照(操作前备份) |
| POST | `/operations/session/:id/permission-check` | 角色+密码校验 |
| POST | `/operations/session/:id/approval-request` | 创建审批请求 |
| POST | `/operations/approval/:reqId/step` | 提交某级审批(含密码) |
| GET | `/operations/approval/:reqId` | 查询审批进度 |
| POST | `/operations/session/:id/staging` | 推送到测试库 |
| GET | `/operations/session/:id/staging-report` | 查看测试库校验报告 |
| POST | `/operations/session/:id/commit` | 审核通过后持久化到主库 |
| POST | `/operations/session/:id/rollback` | 一键回滚 |
| POST | `/operations/rollback/snapshot/:id` | 手动回滚到指定快照 |
| GET | `/operations/logs` | 操作日志查询 |
| GET | `/operations/snapshots` | 预快照列表 |
| GET | `/risk-rules` | 风险规则查询 |

### 4.5 路由注册

**修改文件:**`d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go`(在 `bom-scope` group 之后新增 `bom-guard` group,全部经 JWT + 角色校验)。

---

## 5. 前端实现

### 5.1 新增 API 客户端

**新文件:**`d:\dev\manufacturing-base-trae\frontend-vue\src\api\bom-guard.ts`  
封装 4.4 节所有端点,提供 TS 类型,统一错误处理。

### 5.2 新增 Pinia Store

**新文件:**`d:\dev\manufacturing-base-trae\frontend-vue\src\stores\bomGuardStore.ts`

状态:
- `currentSession: BOMSandboxSession | null`
- `edits: BOMEditOp[]`
- `approvalStatus: 'idle' | 'pending' | 'approved' | 'rejected'`
- `stagingReport: StagingReport | null`
- `riskLevel: 'low' | 'mid' | 'high'`

Actions:`openSession / applyEdit / validate / createBackup / submitApproval / submitStep / pushToStaging / commit / rollback`。

### 5.3 新增 UI 组件

| 文件 | 用途 |
|------|------|
| `views/bom/components/BomGuardToolbar.vue` | 编辑器顶部工具栏:沙箱状态、风险等级徽章、当前审批状态、提交审核按钮 |
| `views/bom/components/BomGuardSessionDialog.vue` | 打开/恢复沙箱会话弹窗 |
| `views/bom/components/BomApprovalDialog.vue` | 提交审核弹窗(选择原因、查看风险等级) |
| `views/bom/components/BomApprovalStepDialog.vue` | 复核/终审弹窗(密码+备注) |
| `views/bom/components/BomStagingReportDialog.vue` | 测试库校验报告(对比/差异/通过项/失败项) |
| `views/bom/components/BomOperationLogPanel.vue` | 操作日志面板(嵌入 BomAuditLogPanel 风格) |
| `views/bom/components/BomSnapshotPanel.vue` | 预快照列表+一键回滚按钮 |
| `views/bom/components/BomRiskBadge.vue` | 风险等级徽章 |

### 5.4 编辑器入口改造

**修改文件:**`d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\index.vue` + `views/bom/project-bom.vue` + `views/bom/batch-bom.vue` + `views/bom/product-bom.vue`

- "保存"按钮 → 改为"提交到沙箱" → 调 `bomGuardStore.applyEdit` 累积
- "暂存"→ 调 `bomGuardStore.createBackup`
- "提交审核"→ 调 `bomGuardStore.submitApproval`
- "推送到测试库"→ 调 `bomGuardStore.pushToStaging`
- "审核通过 / 写入主库"→ 仅对有 `bom_admin` 角色可见 → 调 `bomGuardStore.commit`
- "回滚"→ 调 `bomGuardStore.rollback`

### 5.5 审批中心

**新文件:**`d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\approval-center.vue` + 路由 `/bom/approval-center`  
展示待我审核 / 我提交的 / 已完成 三栏,支持密码输入弹窗。

### 5.6 测试库配置 UI

**新文件:**`d:\dev\manufacturing-base-trae\frontend-vue\src\views\settings\bom-sandbox-settings.vue`  
显示沙箱库状态、最近一次重建时间、DSN(脱敏)、"手动重建沙箱"按钮(限 admin)。

### 5.7 样式

- 沙箱/备份/审核/测试/回滚按钮采用差异化配色:
  - 沙箱:紫色
  - 备份:蓝色
  - 审核:橙色
  - 测试库:青色
  - 提交主库:绿色(高亮)
  - 回滚:红色
- 沿用 `frontend-vue/src/styles/responsive.css`,**严格遵守项目硬约束:不引入 iframe 布局**。
- 响应式:CSS Grid + Flexbox + Media Queries,断点沿用 1280/1024/768/480。

---

## 6. 关键文件清单

### 新增(后端)
- `backend-go/database/migrations/032_bom_guard_schema.sql`
- `backend-go/scripts/create_sandbox_db.ps1`
- `backend-go/scripts/apply_migrations_sandbox.ps1`
- `backend-go/internal/model/bom_guard.go`
- `backend-go/internal/pkg/sandbox/client.go`
- `backend-go/internal/service/bomguard/audit_log_service.go`
- `backend-go/internal/service/bomguard/backup_service.go`
- `backend-go/internal/service/bomguard/risk_service.go`
- `backend-go/internal/service/bomguard/sandbox_session_service.go`
- `backend-go/internal/service/bomguard/approval_service.go`
- `backend-go/internal/service/bomguard/staging_service.go`
- `backend-go/internal/service/bomguard/commit_service.go`
- `backend-go/internal/service/bomguard/rollback_service.go`
- `backend-go/internal/api/handler/bom_guard_handler.go`
- `backend-go/internal/service/bomguard/*_test.go`(单测)

### 修改(后端)
- `d:\dev\manufacturing-base-trae\.env`(追加 BOM_SANDBOX_DSN 等)
- `backend-go/internal/pkg/dsn/dsn.go`(新增 LoadSandbox)
- `backend-go/internal/api/router/router.go`(注册 bom-guard 路由)
- `backend-go/cmd/.../main.go`(注入沙箱 client)

### 新增(前端)
- `frontend-vue/src/api/bom-guard.ts`
- `frontend-vue/src/stores/bomGuardStore.ts`
- `frontend-vue/src/types/bom-guard.ts`
- `frontend-vue/src/views/bom/components/BomGuard*.vue`(8 个)
- `frontend-vue/src/views/bom/approval-center.vue`
- `frontend-vue/src/views/settings/bom-sandbox-settings.vue`
- `frontend-vue/src/router/index.ts`(注册新路由)

### 修改(前端)
- `frontend-vue/src/views/bom/index.vue` + `project-bom.vue` + `batch-bom.vue` + `product-bom.vue`(集成工具栏)
- `frontend-vue/src/layouts/AppShell.vue`(导航加 "BOM 审批中心" 入口,只对有权限用户显示)

### 文档
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-data-safety-design-v1.md`(同源设计文档,放架构图/数据流/接口规范)
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-data-safety-impl-v1.md`(本文件的实施跟踪)
- `d:\dev\manufacturing-base-trae\docs\01-architecture\07-bom-data-safety-architecture.md`(架构归档)
- `d:\dev\manufacturing-base-trae\docs\03-api\08-bom-guard-api.md`(API 参考)

---

## 7. 实施阶段(7 个 Sprint,每阶段可独立交付)

### Sprint 1 — 数据库与基础设施(Day 1-2)
1. 写 032 迁移 SQL 并在主库 + 沙箱库执行
2. 写 `create_sandbox_db.ps1` + `apply_migrations_sandbox.ps1`
3. 配置 .env,创建 manufacturing_sandbox 空库
4. 验证:Navicat 或 mysql cli 可见 6 张新表

### Sprint 2 — 沙箱连接与基础模型(Day 3-4)
1. `internal/pkg/sandbox/client.go`
2. `internal/model/bom_guard.go` 6 个模型
3. `internal/pkg/dsn/dsn.go` 新增 LoadSandbox
4. 单测:DSN 解析、沙箱连接

### Sprint 3 — 备份 + 风险 + 沙箱会话 + 审计日志(Day 5-8)
1. `audit_log_service.go`
2. `backup_service.go`(重点:tx 内全表 JSON + SHA256 hash)
3. `risk_service.go`(从 bom_risk_rules 加载)
4. `sandbox_session_service.go`(内存 + DB 持久化)
5. 单测:快照恢复正确性、风险评估

### Sprint 4 — 多级审批(Day 9-10)
1. `approval_service.go` — 申请/步骤/通过/驳回
2. 密码 bcrypt 加密 + 验证
3. 复用 `model/approval.go` ApprovalRecord 同时记录

### Sprint 5 — 测试库验证 + 持久化 + 回滚(Day 11-13)
1. `staging_service.go` — 写 manufacturing_sandbox + 校验
2. `commit_service.go` — 单一事务编排
3. `rollback_service.go` — 快照还原
4. 集成测试:staging→commit→rollback 完整链路

### Sprint 6 — API 路由 + 端到端联调(Day 14-15)
1. `bom_guard_handler.go` + 17 个端点
2. 路由注册
3. `e2e_bom_guard.ps1` 脚本(完整链路 + 异常分支)

### Sprint 7 — 前端 UI(Day 16-19)
1. `bom-guard.ts` + store
2. 8 个组件
3. 三个 BOM 视图集成
4. 审批中心 + 沙箱设置页
5. 响应式适配(1280/1024/768/480)

---

## 8. 验证与测试(端到端)

### 8.1 单元测试(覆盖率 ≥ 80%)
- `backup_service_test.go` — 快照 round-trip 一致性
- `approval_service_test.go` — 多级审批通过/拒绝/超时
- `risk_service_test.go` — 风险矩阵正确性
- `staging_service_test.go` — 测试库写入与主库差异比对
- `commit_service_test.go` — 事务原子性(任一子步骤失败整体回滚)
- `rollback_service_test.go` — 任意时刻可还原到任一历史快照

### 8.2 集成测试(`e2e_bom_guard.ps1`)
**场景 1(正常链路)**:打开沙箱 → 编辑 3 个物料 → 校验 → 备份 → 提交审核(申请)→ 复核人审批(密码)→ 终审人审批 → 推 staging → staging 校验通过 → commit → 主库变更 + 审计日志齐备。

**场景 2(回滚)**:打开沙箱 → 编辑 → 备份 → commit → 1 小时后用户发现错误 → 一键回滚 → 主库恢复到 commit 前状态 + 审计日志记录回滚事件。

**场景 3(高危操作三重审批)**:删除项目级 BOM → 系统判定 risk=high → 必须 3 级审批 → 中间任一级拒绝 → 自动 cancel + 沙箱销毁。

**场景 4(staging 失败)**:编辑触发外键冲突 → staging 校验不通过 → 拒绝 commit → 沙箱保留供用户修正。

**场景 5(密码错误)**:审批时输错密码 3 次 → 锁定 + 写操作日志 + 通知申请人。

### 8.3 前端 E2E(Playwright)
**新文件:**`d:\dev\manufacturing-base-trae\frontend-vue\e2e\bom-guard.spec.ts`  
覆盖:打开沙箱、提交审核、审批中心审批、查看 staging 报告、回滚。

### 8.4 浏览器人工验证
- BOM Studio 项目级/批次级/产品级三个页面,确认工具栏改造后所有原 CRUD 功能仍可用
- 响应式:1280 / 1024 / 768 / 480 四档断点无溢出
- 颜色对比度 WCAG AA

### 8.5 回归验证
- 现有 12+ BOM 写接口的读取、列表、详情功能不受影响
- `undo_stack.go` 仍可用(独立保留,不与新 guard 冲突)
- 缓存 (`bom_cache.go`) 失效路径正确

---

## 9. 风险与回退

| 风险 | 应对 |
|------|------|
| 沙箱库 schema 漂移 | 每次 session.open 自动跑 schema 对比(基于 migrations hash),不一致则提示重建 |
| 预快照表膨胀 | TTL 30 天 + 定时任务清理(可放入 commit 流程尾部) |
| 审批人长时间不处理 | expire_at 默认 24h,过期自动 cancel + 通知 |
| Commit 事务过大 | 限制单 session 影响行数 ≤ 1000,超过则强制分批 commit |
| 用户抗拒多级审批 | admin 角色可配置 `bom_risk_rules` 临时降级,所有变更写日志 |
| 沙箱库连接失败 | 写入沙箱阶段失败 → 直接拒绝并提示,不进入备份/审核阶段 |

---

## 10. 完成判定

- [ ] Sprint 1-7 全部完成
- [ ] `e2e_bom_guard.ps1` 5 个场景全过
- [ ] 单元测试覆盖率 ≥ 80%
- [ ] 前端 E2E 全过,响应式 4 档无问题
- [ ] 原 BOM 写接口读取/列表回归测试全过
- [ ] `.trae/documents/bom-data-safety-design-v1.md` 与 `docs/01-architecture/07-bom-data-safety-architecture.md` 完成
- [ ] `docs/CHANGELOG.md` 记录 v3.2 新增
- [ ] 无新增 TypeScript / Go 编译错误
- [ ] 沙箱库已成功用真实数据流转 1 次(commit 后主库确实有数据,且 staging 报告有 diff 展示)

---

**关键约定(取自 project_memory):**
- 文档先行,所有变更先更新本计划与 .trae/documents
- 保留原文档与代码不删不改
- 外部工具集成最小侵入、模块独立
- 数值四舍五入保留两位小数
- 响应式优先,严禁 iframe 布局
