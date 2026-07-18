# BOM 数据安全机制 Sprint 7 + 收尾 — 实施计划 v2.0

> 配套文档:`.trae/documents/bom-data-safety-impl-v1.md`(v1.0 总计划 7 个 Sprint)
> 本文件:聚焦**剩余工作**(Sprint 7 前端 + 修 bug + 测试 + 文档)
> 编写日期:2026-07-09
> 状态:待用户审批

---

## 0. 上下文回顾与现状盘点

### 0.1 已完成(后端 Sprint 1-6,v1.0 计划)

经核验,以下文件已存在并可读,逻辑真实(非占位符):

| Sprint | 产物 | 状态 |
|--------|------|------|
| 1 数据库 | `backend-go/database/migrations/032_bom_guard_schema.sql`(6 张新表 + 默认风险规则种子) | ✅ |
| 2 模型/沙箱 | `backend-go/internal/model/bom_guard.go`(6 个 BOMGuard\* 模型 + 操作/状态常量) + `internal/pkg/sandbox/client.go` | ✅ |
| 3 基础服务 | `service/bomguard/audit_log_service.go`、`backup_service.go`、`risk_service.go`、`session_service.go` | ✅ |
| 4 审批 | `service/bomguard/approval_service.go`(多级审批 + bcrypt 密码) | ✅ |
| 5 staging/commit/rollback | `service/bomguard/staging_service.go`、`commit_service.go`、`rollback_service.go` | ✅ |
| 6 路由+联调 | `api/handler/bom_guard_handler.go`(17 端点)+ `api/router/router.go` 已注册 `/api/v1/bom-guard/*` | ✅ |

### 0.2 已发现的真实问题(本计划需修复)

| 编号 | 文件 | 问题 | 修复方式 |
|------|------|------|----------|
| **BUG-1** | `backend-go/cmd/server/main.go:80-83` | `migrateModels()` 只注册了旧版 `BOMSandboxSession`/`BOMScopePassword`/`BOMOperationBackup`/`BOMApprovalRequest`,**未注册**新版 `BOMGuard*` 模型。AutoMigrate 时 `bom_guard_pre_snapshots` 等 6 张表不会被创建。 | 追加 4 个 `&model.BOMGuard*` 到 `migrateModels()` |
| **GAP-1** | `database/migrations/032_bom_guard_schema.sql:121` | `INSERT IGNORE INTO bom_risk_rules` 用了**不带前缀**的表名,与文件本身创建的 `bom_guard_risk_rules` 不一致 → 执行时找不到表。 | 改为 `bom_guard_risk_rules`,并把 default 数据的 bom_scope 规则覆盖到三档(初版已有 11 条) |
| **GAP-2** | 沙箱 DSN | `.env` 是否已写入 `BOM_SANDBOX_DSN` 未知,沙箱连接 init 仅 `println` warn | 验证 .env 追加,缺失则提示用户手动添加;不阻塞启动 |
| **GAP-3** | 旧版 `bom_safety.go` 模型 | 与新版 `bom_guard.go` 名字不同但概念重叠(`BOMSandboxSession` vs `BOMGuardSandboxSession`),需明确**两个版本并存**还是合并。**v1.0 计划明确并存**(新版 v3.2 用 `bom_guard_` 前缀) | 不删除旧文件,但在 `bom_safety.go` 顶部加注释说明并存关系,避免后续误删 |

### 0.3 本计划范围(用户已确认)

- ✅ **全量 Sprint 7**:API 客户端 + Pinia store + 8 个组件 + 3 个 BOM 视图集成 + 审批中心 + 沙箱设置页 + 响应式
- ✅ **修复 BUG-1 + GAP-1**(隐含必须修,否则主表 6 张表不存在,服务启动后所有 guard API 直接 500)
- ✅ **GAP-2/GAP-3**: 顺手处理
- ✅ **测试 + 文档**:后端 service 单测 + e2e 5 场景 + 架构/API 文档归档

---

## 1. 后端修复(BUG-1 + GAP-1/2/3)

### 1.1 修复 `migrateModels()` 模型注册遗漏

**文件:** `d:\dev\manufacturing-base-trae\backend-go\cmd\server\main.go`
**位置:** L80-83 之后插入新行

```go
// BOM 数据安全编辑与数据保护机制 v3.2 — 新版模型(bom_guard_ 前缀)
// 与上方 v2 版本(bom_safety.go)并存,前者用旧仓库结构,后者用新 schema/032
&model.BOMGuardPreSnapshot{},
&model.BOMGuardOperationLog{},
&model.BOMGuardApprovalRequest{},
&model.BOMGuardApprovalStep{},
&model.BOMGuardSandboxSession{},
&model.BOMGuardRiskRule{},
```

**验证命令:**
```powershell
cd d:\dev\manufacturing-base-trae\backend-go
go build ./...    # 必须无 error
```

### 1.2 修复 032 迁移文件的表名错配

**文件:** `d:\dev\manufacturing-base-trae\backend-go\database\migrations\032_bom_guard_schema.sql`
**位置:** L121

```sql
-- 修改前
INSERT IGNORE INTO bom_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES

-- 修改后
INSERT IGNORE INTO bom_guard_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES
```

**为什么必改:** 该文件 L110 创建的表是 `bom_guard_risk_rules`,而 L121 的 INSERT 目标表名是 `bom_risk_rules` → 报错 Table doesn't exist。

### 1.3 验证 .env

**文件:** `d:\dev\manufacturing-base-trae\.env`

检查是否包含:
```ini
BOM_SANDBOX_DSN=root:123456@tcp(localhost:3306)/manufacturing_sandbox?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true
```

缺失则在文件末尾追加(不修改既有键)。

### 1.4 给 `bom_safety.go` 加并存说明注释

**文件:** `d:\dev\manufacturing-base-trae\backend-go\internal\model\bom_safety.go`
**位置:** 文件顶部 package 注释前

```go
// 注意:本文件(bom_safety.go,v2)与 bom_guard.go(v3.2)并存:
//   - v2 用表 bom_sandbox_sessions / bom_approval_requests 等
//   - v3.2 用表 bom_sandbox_sessions (同一表!) + bom_guard_approval_requests
// 后续统一迁到 v3.2 后再删除 v2,目前保留兼容。
```

(注:实际上 v2 与 v3.2 共用 `bom_sandbox_sessions` 表,因为 v1.0 计划 L91 创建的表是 `bom_sandbox_sessions`,而 v3.2 `model.BOMGuardSandboxSession` 的 TableName() 返回 `bom_sandbox_sessions` — 即模型层两者其实指向同一张表,只是常量名不同。)

---

## 2. 前端 Sprint 7 全量实施

### 2.1 文件清单(全部新增)

```
frontend-vue/src/
├── types/
│   └── bom-guard.ts                                 # TS 类型定义
├── api/
│   └── bom-guard.ts                                 # 17 个端点封装
├── stores/
│   └── bomGuardStore.ts                             # Pinia store
├── composables/
│   └── useBomGuard.ts                               # 可选:UI hook
├── views/
│   ├── bom/
│   │   ├── approval-center.vue                      # 审批中心
│   │   └── components/
│   │       ├── BomGuardToolbar.vue                  # 替换/扩展原工具栏
│   │       ├── BomGuardSessionDialog.vue            # 打开/恢复沙箱
│   │       ├── BomApprovalDialog.vue                # 提交审核
│   │       ├── BomApprovalStepDialog.vue            # 复核/终审
│   │       ├── BomStagingReportDialog.vue           # 测试库报告
│   │       ├── BomOperationLogPanel.vue             # 操作日志
│   │       ├── BomSnapshotPanel.vue                 # 快照列表+回滚
│   │       └── BomRiskBadge.vue                     # 风险等级徽章
│   └── settings/
│       └── bom-sandbox-settings.vue                 # 沙箱库状态/重建
├── router/
│   └── index.ts                                     # 修改:新增 2 个路由
└── layouts/
    └── AppShell.vue                                 # 修改:导航加审批中心入口
```

### 2.2 类型定义 — `types/bom-guard.ts`

完全镜像后端模型,关键类型:

```ts
export type BomScope = 'project' | 'batch' | 'product'
export type RiskLevel = 'low' | 'mid' | 'high'
export type SessionStatus = 'editing'|'validating'|'backed_up'|'awaiting_approval'|'staging'|'staged'|'committing'|'committed'|'rolled_back'|'expired'
export type ApprovalStatus = 'pending'|'reviewing'|'approved'|'rejected'|'canceled'
export type StepStatus = 'pending'|'approved'|'rejected'

export interface BOMEditOp {
  op: 'create' | 'update' | 'delete'
  entity_type: string   // bom / bom_item / bom_subsystem ...
  entity_id?: string
  new_value?: Record<string, unknown>
  old_value?: Record<string, unknown>
}

export interface BOMGuardSession {
  id: string
  bom_id: string
  bom_scope: BomScope
  user_id: string
  status: SessionStatus
  edits_json?: string
  base_snapshot_id?: string
  created_at: string
  updated_at: string
  expire_at: string
}

export interface BOMGuardApprovalRequest {
  id: string
  session_id: string
  bom_id: string
  bom_scope: BomScope
  action: string
  risk_level: RiskLevel
  status: ApprovalStatus
  requester_id: string
  request_reason?: string
  current_level: number
  required_levels: number
  steps?: BOMGuardApprovalStep[]
  created_at: string
  completed_at?: string
}

export interface BOMGuardApprovalStep {
  id: string
  request_id: string
  level: number
  role_required: string
  password_required: boolean
  status: StepStatus
  reviewer_id?: string
  review_comment?: string
  reviewed_at?: string
}

export interface BOMGuardSnapshot {
  id: string
  session_id: string
  bom_id: string
  bom_scope: BomScope
  table_name: string
  row_count: number
  payload_hash: string
  created_by: string
  created_at: string
  expire_at: string
  consumed_at?: string
}

export interface BOMGuardOperationLog {
  id: string
  session_id?: string
  actor_id: string
  action: string
  entity_type: string
  entity_id?: string
  bom_id?: string
  bom_scope?: BomScope
  result: 'success'|'fail'|'denied'|'pending'
  error_msg?: string
  created_at: string
}

export interface StagingReport {
  session_id: string
  table_diffs: { table: string; inserted: number; updated: number; deleted: number; errors: string[] }[]
  fk_check: { passed: boolean; violations: string[] }
  integrity_check: { passed: boolean; issues: string[] }
  overall: 'pass' | 'fail'
}
```

### 2.3 API 客户端 — `api/bom-guard.ts`

完全镜像 v1.0 计划 §4.4 的 17 个端点,沿用 `@/api/request` 的 axios 包装(参考 `api/bom-scope.ts` 的写法):

```ts
import { request } from '@/api/request'
import type {
  BOMGuardSession, BOMEditOp, BOMGuardApprovalRequest,
  BOMGuardSnapshot, BOMGuardOperationLog, StagingReport, RiskLevel, BomScope
} from '@/types/bom-guard'

export const bomGuardAPI = {
  // 风险规则
  listRiskRules: () => request.get<{ data: { action: string; bom_scope: BomScope; risk_level: RiskLevel; required_levels: number; description: string }[] }>('/bom-guard/risk-rules'),

  // 会话
  openSession: (bom_id: string, bom_scope: BomScope) => request.post<BOMGuardSession>('/bom-guard/operations/session/open', { bom_id, bom_scope }),
  getSession: (id: string) => request.get<{ session: BOMGuardSession; edit_count: number }>(`/bom-guard/operations/session/${id}`),
  applyEdit: (id: string, edit: BOMEditOp) => request.post(`/bom-guard/operations/session/${id}/edit`, edit),
  validateSession: (id: string) => request.post(`/bom-guard/operations/session/${id}/validate`),
  createBackup: (id: string) => request.post<{ snapshot_ids: Record<string, string>; table_row_count: Record<string, number> }>(`/bom-guard/operations/session/${id}/backup`),
  permissionCheck: (id: string, opPassword: string) => request.post(`/bom-guard/operations/session/${id}/permission-check`, { op_password: opPassword }),

  // 审批
  approvalRequest: (id: string, payload: { action: string; request_reason: string; level_passwords: string[] }) => request.post<BOMGuardApprovalRequest>(`/bom-guard/operations/session/${id}/approval-request`, payload),
  approvalStep: (reqId: string, payload: { level: number; password: string; comment: string }) => request.post(`/bom-guard/operations/approval/${reqId}/step`, payload),
  approvalStatus: (reqId: string) => request.get<BOMGuardApprovalRequest>(`/bom-guard/operations/approval/${reqId}`),
  approvalListPending: () => request.get<BOMGuardApprovalRequest[]>('/bom-guard/operations/approval/pending'),
  approvalListMine: () => request.get<BOMGuardApprovalRequest[]>('/bom-guard/operations/approval/mine'),

  // staging + commit
  pushStaging: (id: string) => request.post(`/bom-guard/operations/session/${id}/staging`),
  stagingReport: (id: string) => request.get<StagingReport>(`/bom-guard/operations/session/${id}/staging-report`),
  commit: (id: string, payload: { request_id: string }) => request.post(`/bom-guard/operations/session/${id}/commit`, payload),

  // 回滚
  rollback: (id: string, reason: string) => request.post(`/bom-guard/operations/session/${id}/rollback`, { reason }),
  rollbackToSnapshot: (snapshotId: string, reason: string) => request.post(`/bom-guard/operations/rollback/snapshot/${snapshotId}`, { reason }),

  // 列表
  listSnapshots: (params: { bom_id?: string; session_id?: string }) => request.get<BOMGuardSnapshot[]>('/bom-guard/operations/snapshots', { params }),
  listLogs: (params: { bom_id?: string; actor_id?: string; action?: string; page?: number }) => request.get<{ items: BOMGuardOperationLog[]; total: number }>('/bom-guard/operations/logs', { params }),
}
```

### 2.4 Pinia Store — `stores/bomGuardStore.ts`

采用**组合式 API 风格**(参考 `stores/auth.ts` 的写法,而不是 `stores/bomStudio.ts` 的 options 风格 — 前者更新更现代):

```ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { bomGuardAPI } from '@/api/bom-guard'
import type { BOMGuardSession, BOMEditOp, BOMGuardApprovalRequest, RiskLevel, StagingReport, BOMGuardSnapshot } from '@/types/bom-guard'

export const useBomGuardStore = defineStore('bomGuard', () => {
  // state
  const currentSession = ref<BOMGuardSession | null>(null)
  const editCount = ref(0)
  const riskLevel = ref<RiskLevel>('low')
  const approvalRequest = ref<BOMGuardApprovalRequest | null>(null)
  const stagingReport = ref<StagingReport | null>(null)
  const snapshots = ref<BOMGuardSnapshot[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const workflowStep = ref<'idle' | 'editing' | 'backed_up' | 'awaiting_approval' | 'staging' | 'staged' | 'committing' | 'committed' | 'rolled_back'>('idle')

  // computed
  const hasActiveSession = computed(() => !!currentSession.value && workflowStep.value !== 'committed' && workflowStep.value !== 'rolled_back')
  const canCommit = computed(() => workflowStep.value === 'staged' && approvalRequest.value?.status === 'approved')

  // actions
  async function openSession(bom_id: string, bom_scope: 'project' | 'batch' | 'product') { /* ... */ }
  async function applyEdit(edit: BOMEditOp) { /* ... */ }
  async function createBackup() { /* ... */ }
  async function submitApproval(payload: { action: string; request_reason: string; level_passwords: string[] }) { /* ... */ }
  async function submitStep(payload: { level: number; password: string; comment: string }) { /* ... */ }
  async function pushStaging() { /* ... */ }
  async function loadStagingReport() { /* ... */ }
  async function commit() { /* ... */ }
  async function rollback(reason: string) { /* ... */ }
  async function loadSnapshots(bom_id: string) { /* ... */ }
  function reset() { /* 清空状态 */ }

  return { /* state + computed + actions */ }
})
```

### 2.5 8 个组件要点

每个组件以 Naive UI 为基础(`NButton`/`NDialog`/`NDataTable`/`NTag`/`NSteps`/`NInputPassword` 等,与项目一致),参考现有 `views/bom/components/BomStudioToolbar.vue` 的结构。

| 组件 | 关键交互 | 触发的 store action |
|------|----------|---------------------|
| **BomGuardToolbar.vue** | 在原 `BomStudioToolbar.vue` 右侧追加 5 个按钮:开启沙箱/保存到沙箱/备份/提交审核/推 staging/审核中心入口;显示当前 workflowStep 徽章 | openSession/applyEdit/createBackup/submitApproval/pushStaging |
| **BomGuardSessionDialog.vue** | 选择 BOM scope,调 openSession;展示已存在会话列表(可恢复) | openSession |
| **BomApprovalDialog.vue** | 填写 action(create/update/delete/sync/rollback)、request_reason、按 required_levels 弹出 N 个密码输入框 | submitApproval |
| **BomApprovalStepDialog.vue** | 复核/终审人弹出:输入 level 密码 + 备注 | submitStep |
| **BomStagingReportDialog.vue** | NDataTable 展示 table_diffs;FK/Integrity check 状态徽章(绿/红) | loadStagingReport |
| **BomOperationLogPanel.vue** | 时间线 + 过滤(actor/action/时间) | listLogs |
| **BomSnapshotPanel.vue** | 列表 + "回滚到此快照"按钮(弹密码输入) | loadSnapshots + rollbackToSnapshot |
| **BomRiskBadge.vue** | 三档颜色(low=绿/mid=黄/high=红)+ 必填审批层级 | (纯展示) |

### 2.6 视图集成 — 3 个 BOM 视图

**修改文件:**
- `frontend-vue/src/views\bom\project-bom.vue`
- `frontend-vue/src/views\bom\batch-bom.vue`
- `frontend-vue/src/views\bom\product-bom.vue`

**集成点:**
1. 在每个视图的工具栏区下方插入 `<BomGuardToolbar />`(或扩展现有 `BomStudioToolbar.vue` 而不是新增组件 — 二选一,推荐后者避免重复)
2. 在保存/删除/同步等按钮的 onClick 中:
   - 检测 `bomGuardStore.hasActiveSession`
   - 若无 → 弹 `BomGuardSessionDialog` 开启会话
   - 若有 → 调 `bomGuardStore.applyEdit` 累积编辑
3. 在 dialog 中显示 `<BomApprovalDialog>`(提交审核时) / `<BomStagingReportDialog>`(推 staging 后)

**保留兼容:** 旧 `bomScopeAPI.*` 写接口(直接走主库)仍保留可用,但默认行为改为"如果 bomGuardStore 激活则走 guard 链路",由顶部一个开关控制(默认开,用户可关闭走旧路径,旧路径打 deprecation 警告)。

### 2.7 审批中心 — `views/bom/approval-center.vue`

三栏布局(用 NGrid + NGi):
- 左:`approvalListPending()` — 待我审
- 中:`approvalListMine()` — 我提交的
- 右:选中项的审批步骤时间线 + 操作按钮(批准/驳回 → 弹 `BomApprovalStepDialog`)

**路由:** `router/index.ts` 加 `{ path: 'bom/approval-center', name: 'bom-approval-center', component: () => import('@/views/bom/approval-center.vue'), meta: { requiresAuth: true, module: 'production' } }`

### 2.8 沙箱设置 — `views/settings/bom-sandbox-settings.vue`

展示:
- 沙箱库 DSN(脱敏)
- 最近一次重建时间
- 表行数(各 BOM 表)
- "手动重建沙箱"按钮(限 admin,弹 `BomApprovalDialog` 走审核)

**路由:** `{ path: 'settings/bom-sandbox', name: 'settings-bom-sandbox', component: ..., meta: { requiresAuth: true } }`

### 2.9 导航入口 — 修改 `AppShell.vue`

按用户角色显示"🔒 BOM 审批中心"和"🛡️ 沙箱设置"两个入口,仅对有 `production:*` 权限的用户可见。

### 2.10 响应式适配

- 工具栏:≥1280px 全部按钮一行;1024-1279px 折叠到次行;768-1023px 抽屉;≤768px 改为 `<NDrawer>` 弹出
- 审批中心三栏:≥1280px 三栏;<1280px 折叠为"列表 + 详情"两栏;<768px 单列
- 严格遵守 `responsive.css` 既有断点(1280/1024/768/480)
- 严禁 iframe

### 2.11 样式差异化配色

| 功能 | 颜色 | 备注 |
|------|------|------|
| 沙箱 | 紫色 #8b5cf6 | |
| 备份 | 蓝色 #3b82f6 | |
| 审核 | 橙色 #f59e0b | |
| 测试库 | 青色 #06b6d4 | |
| 提交主库 | 绿色 #10b981 | 高亮 primary |
| 回滚 | 红色 #ef4444 | |

---

## 3. 测试与文档归档

### 3.1 后端单元测试(覆盖率目标 ≥ 80%)

新建文件:
- `backend-go/internal/service/bomguard/audit_log_service_test.go` — Record / List / RecordTx
- `backend-go/internal/service/bomguard/backup_service_test.go` — 全表 JSON 快照 round-trip 一致性、Hash 一致性
- `backend-go/internal/service/bomguard/risk_service_test.go` — 风险矩阵(low/mid/high + 各级 required_levels)
- `backend-go/internal/service/bomguard/session_service_test.go` — Open/ApplyEdit/Transition 状态机
- `backend-go/internal/service/bomguard/approval_service_test.go` — 多级审批 1/2/3 级通过/拒绝/超时
- `backend-go/internal/service/bomguard/staging_service_test.go` — 写入沙箱 + 校验报告
- `backend-go/internal/service/bomguard/commit_service_test.go` — 事务原子性(任一子步失败整体回滚)
- `backend-go/internal/service/bomguard/rollback_service_test.go` — 任意快照可还原

**测试技术:** 使用 `glebarez/sqlite` 内存库 + `httptest`,无需 MySQL。

### 3.2 E2E 集成脚本 — `backend-go/scripts/e2e_bom_guard.ps1`

5 个场景(对应 v1.0 计划 §8.2):

1. **正常链路**:打开沙箱 → 编辑 3 个物料 → 校验 → 备份 → 提交审核(申请)→ 复核人审批 → 终审人审批 → 推 staging → staging 校验通过 → commit → 主库变更 + 审计日志齐备
2. **回滚**:打开沙箱 → 编辑 → 备份 → commit → 1 小时后 → 一键回滚 → 主库恢复到 commit 前 + 审计记录回滚事件
3. **高危操作三重审批**:删除项目级 BOM → risk=high → 必须 3 级审批 → 任何一级拒绝 → cancel + 沙箱销毁
4. **staging 失败**:编辑触发外键冲突 → staging 校验不通过 → 拒绝 commit → 沙箱保留
5. **密码错误**:审批时输错密码 3 次 → 锁定 + 写操作日志 + 通知申请人

### 3.3 前端 E2E — `frontend-vue/e2e/bom-guard.spec.ts`

Playwright 覆盖:
- 打开沙箱对话框
- 提交编辑 + 校验
- 提交审核 + 多级审批
- 查看 staging 报告
- 触发回滚

### 3.4 文档归档

- **架构归档:** `d:\dev\manufacturing-base-trae\docs\01-architecture\07-bom-data-safety-architecture.md`(基于 v1.0 §2-3,加 0.2 节的 bug 修复记录)
- **API 参考:** `d:\dev\manufacturing-base-trae\docs\03-api\08-bom-guard-api.md`(17 端点完整 curl 示例 + 响应)
- **CHANGELOG:** `d:\dev\manufacturing-base-trae\docs\CHANGELOG.md` 追加 v3.2 条目
- **更新项目记忆:** `c:\Users\Pheobus\.trae-cn\memory\projects\-d-dev-manufacturing-base-trae\project_memory.md` 追加"已完成的 BOM 安全机制 7 sprint"摘要

---

## 4. 实施顺序(2 个工作日,8 个子任务)

按依赖排序:

| # | 任务 | 估时 | 依赖 |
|---|------|------|------|
| **T1** | 修复 BUG-1(注册 BOMGuard\* 模型)+ GAP-1(032 SQL 表名)+ GAP-3(bom_safety.go 注释)+ go build 验证 | 30 min | — |
| **T2** | 验证 .env + 沙箱库创建(create_sandbox_db.ps1 执行) | 20 min | T1 |
| **T3** | 写 `types/bom-guard.ts` + `api/bom-guard.ts` + `stores/bomGuardStore.ts` | 1.5h | — |
| **T4** | 实现 8 个 UI 组件(BomRiskBadge / BomGuardSessionDialog / BomApprovalDialog / BomApprovalStepDialog / BomStagingReportDialog / BomOperationLogPanel / BomSnapshotPanel / BomGuardToolbar) | 3h | T3 |
| **T5** | 修改 3 个 BOM 视图(project/batch/product-bom.vue)集成工具栏 | 1.5h | T4 |
| **T6** | 创建 approval-center.vue + sandbox-settings.vue + 路由 + AppShell 导航 | 1.5h | T4 |
| **T7** | 8 个后端 service 单测 + e2e_bom_guard.ps1 + 前端 e2e/bom-guard.spec.ts | 4h | T1-T6 |
| **T8** | 文档归档(架构/API/CHANGELOG/project_memory) | 1h | T7 |

**总计:** ~13 工作小时 / 1.5 人日

---

## 5. 完成判定(DoD)

- [ ] T1: `go build ./...` 无 error;AutoMigrate 后 `bom_guard_pre_snapshots` 等 6 张表在主库存在
- [ ] T2: 沙箱库 `manufacturing_sandbox` 已创建;`bom_guard_pre_snapshots` 等 6 张表在沙箱库存在
- [ ] T3: TS 编译无 error;`bomGuardStore.ts` 单测覆盖 80%+
- [ ] T4: 8 个组件 Storybook/dev 环境可正常打开,无控制台 error
- [ ] T5: 三个 BOM 视图在 1280/1024/768/480 四档断点下工具栏不溢出、不重叠
- [ ] T6: 审批中心可列出 pending 申请;沙箱设置页可显示 DSN/表行数
- [ ] T7: 后端 8 个 _test.go 全过;`e2e_bom_guard.ps1` 5 场景全过;前端 `bom-guard.spec.ts` 全过
- [ ] T8: 3 个文档落盘;CHANGELOG 增 v3.2 条目;project_memory 已更新
- [ ] 数值四舍五入保留两位小数(用户硬约束)
- [ ] 不引入 iframe 布局(用户硬约束)
- [ ] 原 BOM 写接口读取/列表回归测试全过(零侵入验证)

---

## 6. 风险与回退

| 风险 | 应对 |
|------|------|
| `e2e_bom_guard.ps1` 中需要 bcrypt 密码 → 改用 `test1234` 作为固定测试密码 | 脚本开头设置 `BOM_GUARD_BCRYPT_COST=4` 加速 + 写死 3 级密码 |
| 沙箱库 schema 与主库漂移 | `cmd/migrate up` 时同时跑主+沙箱(参考 `apply_migrations_sandbox.ps1`) |
| 后端 AutoMigrate 未启用 | 主库和沙箱库在 T1 之后手动跑 `cmd/migrate up`(v1.0 §9 已有此约定) |
| 前端 e2e 时间长 | 仅跑冒烟用例,完整 5 场景留 CI |
| `bom_safety.go` 旧模型误删 | T1 的注释明确并存,git 提交时单独 commit,易回退 |

---

## 7. 关键约定(取自 project_memory,实施时强制遵守)

- 文档先行,所有变更先更新本计划与 `.trae/documents/`
- 保留原文档与代码不删不改
- 外部工具集成最小侵入、模块独立
- 数值四舍五入保留两位小数
- 响应式优先,严禁 iframe 布局
- BOM Studio 不允许 iframe 宿主(本计划新增的 BomGuardToolbar/BomApprovalDialog 全部以 Vue 组件实现)
- 按钮必须有功能绑定和交互反馈(hover/click)

---

**批准后开始执行。**
