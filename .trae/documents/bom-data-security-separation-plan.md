# BOM 数据安全分离机制 — 实施计划

## Context

近期出现工序和模块中表数据丢失问题。根因分析发现：项目已有完整的 `bomguard` v3.2 基础设施（8个服务、17个API端点、10+前端组件），但**实际 BOM 写操作直接写入主库**，完全绕过了沙箱隔离、预快照备份、多级审批和审计日志。此外存在表名不匹配、沙箱库未配置、严格模式默认值BUG等基础设施问题。

本计划通过**零侵入包装层**（新中间件+新端点）将现有 guard 基础设施强制接入所有 BOM 写操作，不修改任何现有 service 方法签名。

---

## 阶段 1：修复基础设施（P0 阻塞）

### 1.1 修复表名不匹配

**问题**：迁移 `032_bom_guard_schema.sql` 创建了 `bom_approval_requests`/`bom_approval_steps`/`bom_sandbox_sessions`，但 v3.2 模型 `bom_guard.go` 期望 `bom_guard_approval_requests`/`bom_guard_approval_steps`/`bom_guard_sandbox_sessions`。

**文件**：`backend-go/database/migrations/038_fix_bom_guard_table_names.sql`（新建）

```sql
RENAME TABLE IF EXISTS bom_approval_requests TO bom_guard_approval_requests;
RENAME TABLE IF EXISTS bom_approval_steps    TO bom_guard_approval_steps;
RENAME TABLE IF EXISTS bom_sandbox_sessions   TO bom_guard_sandbox_sessions;
```

### 1.2 配置沙箱库

**文件**：`backend-go/.env`（追加）

```env
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local
BOM_GUARD_STRICT=true
OPERATION_PASSWORD_ENABLED=true
```

**文件**：`backend-go/scripts/init_sandbox_db.ps1`（新建）— 一键创建 `manufacturing_sandbox` 库并执行迁移 032。

### 1.3 修复严格模式默认值 BUG

**文件**：`backend-go/internal/api/middleware/bom_guard.go:20-23`

当前代码在 `BOM_GUARD_STRICT` 未设置时返回 `true`（空串 ≠ "false"），但注释说"默认false"。修复为显式默认 `true`（符合用户需求：所有写操作必须经审批）：

```go
func bomGuardStrictMode() bool {
    v := strings.ToLower(strings.TrimSpace(os.Getenv("BOM_GUARD_STRICT")))
    return v != "false" && v != "0" && v != "off" // 默认 true
}
```

实际上代码逻辑已符合需求（默认开启），只需修正注释说明默认为 `true`。

---

## 阶段 2：后端 — BOM 写保护中间件（自动快照+自动审计）

### 2.1 新建写保护中间件

**文件**：`backend-go/internal/api/middleware/bom_write_protect.go`（新建）

**职责**：在所有 `bom-scope` 写操作前后自动执行：
- **写前**：调用 `BackupService.CreateBackup()` 对目标 BOM 的 6 张表生成全表 JSON 快照
- **写后**：调用 `AuditLogService.Record()` 写操作日志（含 actor/action/result/IP）

**关键设计**：
- 复用现有 `BackupService`（`bomguard/backup_service.go`）和 `AuditLogService`（`bomguard/audit_log_service.go`）
- 从路由参数提取 `bomId`/`scope`，从 HTTP 方法推断 `action`（POST→create, PUT→update, DELETE→delete）
- 内部 commit 流程通过 `BOMGuardInternalCommitKey` 标记绕过（已有机制）
- 快照失败不阻断写操作（记录 warning 日志），审计失败不阻断（best-effort）

**核心函数签名**：
```go
type BOMWriteProtect struct {
    backup *bomguardsvc.BackupService
    audit  *bomguardsvc.AuditLogService
}

func NewBOMWriteProtect(backup *bomguardsvc.BackupService, audit *bomguardsvc.AuditLogService) *BOMWriteProtect
func (p *BOMWriteProtect) Middleware() gin.HandlerFunc
```

### 2.2 挂载中间件

**文件**：`backend-go/internal/api/router/router.go`

在 `bomScope` 组的 `RequireBOMGuardApproval` 之后追加 `BOMWriteProtect.Middleware()`：

```go
bomScope := authed.Group("/bom-scope")
bomScope.Use(middleware.RequireModule(authSvc, "production"))
bomScope.Use(middleware.RequireBOMGuardApproval(deps.DB))
bomScope.Use(bomWriteProtect.Middleware())  // ← 新增
```

中间件链顺序：`RequireOperationPassword`（二级密码）→ `RequireBOMGuardApproval`（审批门控）→ `BOMWriteProtect`（自动快照+审计）

---

## 阶段 3：后端 — 直接审批端点（轻量级）

### 3.1 问题分析

现有 `RequireBOMGuardApproval` 中间件已实现审批门控：严格模式下，写操作必须携带 `X-BOM-Guard-Session-ID` + `X-BOM-Guard-Request-ID` 头，且对应审批请求状态为 `approved`。

但完整 8 步沙箱流程（session→edit→validate→backup→approval→staging→commit）对于简单写操作（如删除单个BOM）过重。需要一条轻量通路：创建审批请求 → 多级审批 → 携带审批ID调用原写端点。

### 3.2 DirectApprovalService

**文件**：`backend-go/internal/service/bomguard/direct_approval_service.go`（新建）

**核心逻辑**：
1. `RequestDirectApproval()` — 创建虚拟 session ID（`"direct-<uuid>"`），复用 `ApprovalService.CreateRequest()` 创建审批请求
2. 审批人通过现有端点 `POST /bom-guard/operations/approval/:reqId/step` 逐级审批
3. 审批通过后，前端携带 `X-BOM-Guard-Session-ID` + `X-BOM-Guard-Request-ID` 头调用原写端点
4. `RequireBOMGuardApproval` 验证审批通过 → `BOMWriteProtect` 自动快照+审计 → 原写操作执行

**关键函数签名**：
```go
type DirectApprovalService struct {
    db       *gorm.DB
    risk     *RiskService
    audit    *AuditLogService
    approval *ApprovalService
}

func (s *DirectApprovalService) RequestDirectApproval(ctx context.Context, in DirectApprovalInput) (*DirectApprovalResult, error)
func (s *DirectApprovalService) VerifyApproval(ctx context.Context, approvalID, bomID string) (*model.BOMGuardApprovalRequest, error)
```

### 3.3 Handler + 路由

**文件**：`backend-go/internal/api/handler/bom_guard_direct_handler.go`（新建）

**新端点**（注册到 `bg` 组）：
- `POST /bom-guard/direct-approval/request` — 发起直接审批
- `GET /bom-guard/direct-approval/:id/verify` — 验证审批状态

### 3.4 补充风险规则

**文件**：`backend-go/database/migrations/038_fix_bom_guard_table_names.sql`（追加）

```sql
INSERT IGNORE INTO bom_guard_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES
 (UUID(),'batch_create','*','mid',2,'批量创建物料项需二级复核'),
 (UUID(),'batch_update','*','mid',2,'批量更新物料项需二级复核'),
 (UUID(),'batch_delete','*','high',3,'批量删除物料项需三级终审'),
 (UUID(),'decompose','*','high',3,'BOM拆解需三级终审'),
 (UUID(),'inherit','*','mid',2,'BOM继承关系变更需二级复核'),
 (UUID(),'assemble','*','mid',2,'BOM组装关系变更需二级复核');
```

---

## 阶段 4：前端 — 写操作拦截 + 审批对话框

### 4.1 useBomWriteGuard composable

**文件**：`frontend-vue/src/composables/useBomWriteGuard.ts`（新建）

**核心流程**：
1. `wrapWrite(ctx, writeFn)` — 拦截 BOM 写操作
2. 查询风险规则（从 `bomGuardStore.riskRules` 缓存）
3. 若需审批 → 显示对话框 → 调用 `POST /bom-guard/direct-approval/request`
4. 审批通过后 → 携带 `X-BOM-Guard-Session-ID` + `X-BOM-Guard-Request-ID` 头执行 `writeFn`

### 4.2 扩展 API 客户端

**文件**：`frontend-vue/src/api/bom-guard.ts`（追加）

```typescript
requestDirectApproval: (payload: { bom_id, bom_scope, action, level_passwords, request_reason }) =>
  request.post('/bom-guard/direct-approval/request', payload),

verifyDirectApproval: (id: string, params: { bom_id }) =>
  request.get(`/bom-guard/direct-approval/${id}/verify`, { params }),
```

### 4.3 审批对话框组件

**文件**：`frontend-vue/src/views/bom/components/BomDirectApprovalDialog.vue`（新建）

使用 **Naive UI** 组件（`NModal`/`NForm`/`NInput`/`NDescriptions`/`NButton`），与现有 BOM 组件风格一致。

**对话框内容**：
- 显示 BOM ID、作用域、操作类型、风险等级、需审批层级
- 变更原因输入框
- 每级密码输入框（根据 `required_levels` 动态渲染）
- 提交后显示审批 ID，等待审批通过
- 审批通过后"执行写操作"按钮

### 4.4 集成到 BOM 视图

**文件**：`frontend-vue/src/views/bom/project-bom.vue`、`batch-bom.vue`、`product-bom.vue`（修改）

在每个 BOM 写操作（删除、批量操作等）外层包裹 `wrapWrite()`：

```typescript
async function handleDelete(bomId: string) {
  await wrapWrite(
    { bomId, scope: 'project', action: 'delete', payload: { bom_id: bomId } },
    (headers) => bomScopeAPI.deleteProjectBOM(projectId, bomId, { headers }),
  )
}
```

---

## 阶段 5：前端 — 审计日志 + 快照历史自动展示

### 5.1 审计追踪面板

**文件**：`frontend-vue/src/views/bom/components/BomAuditTrail.vue`（新建）

使用 `NTabs` + `NDataTable`，两个 Tab：
- **操作日志**：调用 `bomGuardAPI.listLogs({ bom_id })`，显示时间/操作人/操作类型/结果/详情
- **快照历史**：调用 `bomGuardAPI.listSnapshots({ bom_id })`，显示快照时间/表名/行数/哈希/回滚按钮

### 5.2 集成到 BOM 详情

在 `project-bom.vue`/`batch-bom.vue`/`product-bom.vue` 底部或侧栏追加 `<BomAuditTrail :bom-id="currentBomId" />`。

---

## 阶段 6：验证

### 6.1 后端测试

- `bomguard/direct_approval_service_test.go` — 直接审批创建/验证/消费
- `middleware/bom_write_protect_test.go` — 自动快照/审计/绕过

### 6.2 E2E 验证

| 场景 | 风险 | 审批层级 | 预期 |
|---|---|---|---|
| 更新项目BOM（低风险） | low | 1 | 1级审批通过→自动快照→写入→审计 |
| 删除项目BOM（高风险） | high | 3 | 3级审批通过→自动快照→删除→审计 |
| 严格模式无审批写 | - | - | 403 阻断 |
| 审批未通过写 | - | - | 403 阻断 |
| 二级密码缺失 | - | - | 403（RequireOperationPassword 拦截） |
| 快照回滚 | - | - | 从快照恢复数据→审计记录 |

### 6.3 验证命令

```powershell
# 后端编译
cd backend-go; go build ./...

# 运行 bomguard 测试
go test ./internal/service/bomguard/... -v

# 运行中间件测试
go test ./internal/api/middleware/... -v

# 启动后端
go run ./cmd/server

# 前端编译
cd frontend-vue; npm run build
```

---

## 文件清单

### 新建（10个）

| 文件 | 职责 |
|---|---|
| `backend-go/database/migrations/038_fix_bom_guard_table_names.sql` | 修复表名+补充风险规则 |
| `backend-go/scripts/init_sandbox_db.ps1` | 沙箱库初始化脚本 |
| `backend-go/internal/api/middleware/bom_write_protect.go` | 自动快照+审计中间件 |
| `backend-go/internal/service/bomguard/direct_approval_service.go` | 轻量级直接审批服务 |
| `backend-go/internal/api/handler/bom_guard_direct_handler.go` | 直接审批端点 |
| `frontend-vue/src/composables/useBomWriteGuard.ts` | 前端写操作拦截 |
| `frontend-vue/src/views/bom/components/BomDirectApprovalDialog.vue` | 审批对话框（Naive UI） |
| `frontend-vue/src/views/bom/components/BomAuditTrail.vue` | 审计日志+快照历史 |
| `backend-go/internal/service/bomguard/direct_approval_service_test.go` | 单测 |
| `backend-go/internal/api/middleware/bom_write_protect_test.go` | 单测 |

### 修改（5个）

| 文件 | 修改内容 |
|---|---|
| `backend-go/.env` | 追加 `BOM_SANDBOX_DSN`/`BOM_GUARD_STRICT`/`OPERATION_PASSWORD_ENABLED` |
| `backend-go/internal/api/middleware/bom_guard.go` | 修正严格模式注释 |
| `backend-go/internal/api/router/router.go` | 注入写保护中间件+直接审批路由（约3处） |
| `frontend-vue/src/api/bom-guard.ts` | 追加2个直接审批 API |
| `frontend-vue/src/views/bom/project-bom.vue` | 集成 composable + 审批对话框 + 审计面板（batch-bom.vue/product-bom.vue 同理） |

---

## 数据流总览

```
用户点击"删除BOM"
    │
    ▼
useBomWriteGuard.wrapWrite({action:'delete', bomId, scope:'project'}, writeFn)
    │
    ├─ 查风险规则 → delete/project = high/3级
    ├─ 显示 BomDirectApprovalDialog
    ├─ POST /bom-guard/direct-approval/request (含 level_passwords)
    │     → 创建虚拟 session + BOMGuardApprovalRequest (3 steps)
    │
    ├─ 审批人逐级审批：
    │   POST /bom-guard/operations/approval/:reqId/step (×3)
    │   reviewer→approver→admin (每级输入密码)
    │
    ├─ 审批通过 → executeApprovedWrite()
    │   携带 X-BOM-Guard-Session-ID + X-BOM-Guard-Request-ID
    │
    ▼
DELETE /api/v1/bom-scope/project/:pid/:bid
    │
    ├─ RequireOperationPassword（二级密码验证）✅
    ├─ RequireBOMGuardApproval（验证审批通过）✅
    ├─ BOMWriteProtect.Middleware()：
    │     ├─ 写前：BackupService.CreateBackup()（6张表 JSON 快照）
    │     ├─ c.Next() → DeleteProjectBOM → svc.DeleteBOM() → 主库删除
    │     └─ 写后：AuditLogService.Record()（result=success）
    │
    ▼
响应 200 → 前端刷新 + BomAuditTrail 自动显示新日志/快照
```
