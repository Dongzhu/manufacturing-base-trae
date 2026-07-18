# BOM 数据联动 + G6 动态画布 + 安全写回管线 — 完成计划

> **承接**：`bom-safety-linkage-g6-canvas-continuation-plan.md`（前一轮已批准）。本轮基于实际代码状态重新校准，覆盖剩余全部工作。
>
> **硬约束**：禁止 iframe（已确认 bom-studio-v4.html 不存在，iframe 为死代码）；响应式 CSS Grid + Flexbox + Media Queries；小数四舍五入保留两位；BOM Studio 仅占右侧主内容区；原始文档保留不删除。

---

## 一、当前实际状态（Phase 1 探索结果）

### 后端
| 项 | 状态 | 说明 |
|----|------|------|
| `bom_safety.go` BOMOperationBackup.Table 字段 | ✅ 已是 `Table` | gorm tag `column:table_name` |
| `bom_guard.go` BOMGuardPreSnapshot.Table 字段 | ✅ 已是 `Table` | gorm tag `column:table_name` |
| `bomguard/backup_service.go` L79 | ✅ 已修复 | `Table: table` |
| `bomguard/rollback_service.go` | ✅ 已修复 | `snap.Table`（4处） |
| `bomguard/approval_service.go` | ✅ 已修复 | 无用 import 已删 |
| `bom_backup_service.go` L31 BackupInput 字段 | ❌ 仍为 `TableName` | 但 L55/L81 已引用 `in.Table`/`Table:` → **编译错误** |
| `bom_sandbox_service.go` L288 | ❌ 仍为 `TableName: "bom_items"` | 与 BackupInput 字段不一致 → **编译错误** |
| 4 个安全服务（sandbox/backup/approvalQueue/scopePassword） | ✅ 已初始化 | service.go L56-59 + GetSandbox/GetBackup/GetApprovalQueue/GetScopePassword |
| RequireOperationPassword 中间件 + GetScopePassword | ✅ 已存在 | operation_password.go |
| `bom_scope.go` CreateBatchBOM/CreateProductBOM | ✅ 已创建 BOMInheritance | L196/L277 自动写入 parent_bom_id |
| BOMSafetyHandler + 安全路由 | ❌ 未创建 | 需新建 handler + 注册路由 |

### 前端
| 项 | 状态 | 说明 |
|----|------|------|
| `bom-studio-v4.html` | ❌ 文件不存在 | iframe 已是死代码（useBomStudio L92 仍引用路径） |
| BomStudioEmbed.vue | ❌ 不存在 | 仅有 BomStudioView.vue 一个宿主 |
| BomStudioShell.vue | ✅ 已存在 | 组合 Toolbar/LeftPanel/RightPanel + RelationGraphView/DecomposeView，仍保留 iframe props（过渡期） |
| RelationGraphView.vue | ⚠️ 静态 SVG | 三级 BOM 关系图，功能基本但非"动态"，需升级 G6 |
| DecomposeView.vue | ⚠️ 表单/列表视图 | 非图形化"拆解图"，需升级为 G6 紧凑树 |
| `bomV2.ts` L141 listProductBOMs | ❌ 断层 | 调 `/bom-scope/batch/0`（错误，返回 null） |
| `bom-scope.ts` L132-145 decomposeToBatch/Product | ❌ 死代码 | 调 `/bom-scope/inherit` 传错参数 |
| `bomStudio.ts` store | ⚠️ 基础状态 | 有 scope/projectBOMTree/viewMode，缺 sandbox/approval 状态 |
| `bom-safety.ts` API 客户端 | ❌ 未创建 | |
| @antv/g6 依赖 | ❌ 未安装 | |
| BOM_DATA 硬编码 | ✅ 已清理 | bom-studio-v4.html 已不存在；仅 FieldDeliveryDashboardView.vue 有 mockData（无关） |

### 当前编译错误（go build 输出）
```
internal\service\production\bom_backup_service.go:55:20: in.Table undefined (type BackupInput has no field or method Table)
internal\service\production\bom_backup_service.go:81:3: unknown field Table in struct literal of type BackupInput
```

---

## 二、实施步骤

### 阶段 P1：后端编译修复 + 安全 Handler/路由

#### 步骤 1：修复 2 处编译错误

**文件①**：`backend-go/internal/service/production/bom_backup_service.go`
- L31：`TableName   string` → `Table       string`
- （L55 `in.Table` 和 L81 `Table:` 已正确，无需改动）
- L113/115/126/128/131/133 的 `b.Table` 引用 model 字段，也已正确

**文件②**：`backend-go/internal/service/production/bom_sandbox_service.go`
- L288：`TableName: "bom_items"` → `Table: "bom_items"`

**验证**：`cd backend-go; go build ./...` 通过

#### 步骤 2：创建 BOMSafetyHandler + 注册路由

**文件①（新建）**：`backend-go/internal/api/handler/bom_safety_handler.go`

定义独立 `BOMSafetyHandler` 结构体（与 ProductionHandler 模式一致），持有 4 个安全服务引用：

```go
type BOMSafetyHandler struct {
    sandbox       *prodsvc.BOMSandboxService
    backup        *prodsvc.BOMBackupService
    approvalQueue *prodsvc.BOMApprovalService
    scopePassword *prodsvc.BOMScopePasswordService
}

func NewBOMSafetyHandler(sandbox *prodsvc.BOMSandboxService, backup *prodsvc.BOMBackupService,
    approvalQueue *prodsvc.BOMApprovalService, scopePassword *prodsvc.BOMScopePasswordService) *BOMSafetyHandler
```

Handler 方法（14 个）：

| 方法 | 路由 | 密码 | 说明 |
|------|------|------|------|
| `CreateSandboxSession` | `POST /sandbox/session/:bomId` | 无 | 创建沙箱会话（body 传 scope） |
| `GetSandboxData` | `GET /sandbox/:sessionId` | 无 | 读沙箱数据 |
| `UpdateSandboxItem` | `PUT /sandbox/:sessionId/items/:itemId` | 无 | 更新沙箱物料项 |
| `DeleteSandboxItem` | `DELETE /sandbox/:sessionId/items/:itemId` | 无 | 标记沙箱物料项删除 |
| `CommitSandbox` | `POST /sandbox/:sessionId/commit` | 用户级+作用域 | 提交沙箱到主库（X-Scope-Password 头） |
| `DiscardSandbox` | `POST /sandbox/:sessionId/discard` | 无 | 丢弃沙箱 |
| `SetScopePassword` | `POST /scope-passwords` | 用户级 | 设置作用域密码 |
| `VerifyScopePassword` | `POST /scope-passwords/verify` | 无 | 验证作用域密码 |
| `GetScopePasswordStatus` | `GET /scope-passwords/status` | 无 | 查询是否已设置 |
| `ListBackups` | `GET /backups/:bomId` | 无 | 查询备份历史 |
| `RollbackOperation` | `POST /backups/rollback/:operationId` | 用户级+作用域 | 回滚操作（X-Scope-Password 头） |
| `ListApprovals` | `GET /approvals` | 无 | 审核队列 |
| `SubmitApproval` | `POST /approvals/submit` | 无 | 提交审核请求 |
| `ApproveRequest` | `POST /approvals/:id/approve` | 用户级+作用域 | 批准（触发 CommitSession） |
| `RejectRequest` | `POST /approvals/:id/reject` | 用户级 | 拒绝 |

Handler 实现要点：
- 使用 `middleware.GetUserID(c)` 获取当前用户
- 使用 `middleware.GetScopePassword(c)` 读取作用域密码（commit/rollback/approve 时）
- 错误处理：`ErrSandboxNotFound` → 404；`ErrSandboxNotActive`/`ErrSandboxLockConflict` → 409；`ErrApprovalNotPending` → 409；密码错误 → 403
- 响应统一用 `response.OK` / `response.Error`
- 参考 `bom_scope_handler.go` 的 `CreateProjectBOM` 模式

**文件②**：`backend-go/internal/api/router/router.go`

在 `prodSvc` 初始化后新增 handler 实例化（在 bomScope 组定义前）：
```go
bomSafetyHandler := handler.NewBOMSafetyHandler(
    prodSvc.GetSandbox(), prodSvc.GetBackup(),
    prodSvc.GetApprovalQueue(), prodSvc.GetScopePassword(),
)
```

在 `bomScope` 组的 sensitive 子组**之后**（L619 `}` 后、L620 `}` 前），追加安全路由：
```go
// ─── BOM 安全管线：沙箱/密码/备份/审核 ─────────────────────
// 无密码组（登录即可，编辑期间读写走沙箱镜像表）
bomScope.POST("/sandbox/session/:bomId", bomSafetyHandler.CreateSandboxSession)
bomScope.GET("/sandbox/:sessionId", bomSafetyHandler.GetSandboxData)
bomScope.PUT("/sandbox/:sessionId/items/:itemId", bomSafetyHandler.UpdateSandboxItem)
bomScope.DELETE("/sandbox/:sessionId/items/:itemId", bomSafetyHandler.DeleteSandboxItem)
bomScope.POST("/sandbox/:sessionId/discard", bomSafetyHandler.DiscardSandbox)
bomScope.POST("/scope-passwords/verify", bomSafetyHandler.VerifyScopePassword)
bomScope.GET("/scope-passwords/status", bomSafetyHandler.GetScopePasswordStatus)
bomScope.GET("/backups/:bomId", bomSafetyHandler.ListBackups)
bomScope.GET("/approvals", bomSafetyHandler.ListApprovals)
bomScope.POST("/approvals/submit", bomSafetyHandler.SubmitApproval)

// 敏感组（用户级操作密码）：commit/rollback/set-password/approve/reject
sensitive.POST("/sandbox/:sessionId/commit", bomSafetyHandler.CommitSandbox)
sensitive.POST("/backups/rollback/:operationId", bomSafetyHandler.RollbackOperation)
sensitive.POST("/scope-passwords", bomSafetyHandler.SetScopePassword)
sensitive.POST("/approvals/:id/approve", bomSafetyHandler.ApproveRequest)
sensitive.POST("/approvals/:id/reject", bomSafetyHandler.RejectRequest)
```

**验证**：`go build ./...` 通过；启动服务无路由注册冲突

---

### 阶段 P2：前端 API 断层修复 + Store 扩展

#### 步骤 3：安装 AntV G6

**命令**：`cd frontend-vue; pnpm add @antv/g6@^5`
**验证**：`package.json` 出现 `@antv/g6` 依赖

#### 步骤 4：修复 API 数据断层

**文件①**：`frontend-vue/src/api/bomV2.ts` L141-143
```ts
// 修复前：request.get(`/bom-scope/batch/0`).then(() => null).catch(() => null)
// 修复后：
export function listProductBOMs(productId: string) {
  return request.get<unknown, { data: BOMLevelBOM[] }>(`/bom-scope/product/${productId}`)
}
```

**文件②**：`frontend-vue/src/api/bom-scope.ts` L132-145
```ts
// 修复前：decomposeToBatch/decomposeToProduct 调 /bom-scope/inherit 传错参数
// 修复后：调用正确的创建端点（CreateBatchBOM/CreateProductBOM 已自动创建继承关系）
decomposeToBatch: (data: {
  project_bom_id: string; batch_id: string;
  bom_no: string; version: string; remark?: string
}, op?: string) => request.post(`/bom-scope/batch/${data.batch_id}`, {
  parent_bom_id: data.project_bom_id,
  bom_no: data.bom_no, version: data.version, remark: data.remark,
}, withOpPwd(op)),

decomposeToProduct: (data: {
  batch_bom_id: string; product_id: string;
  bom_no: string; version: string; remark?: string
}, op?: string) => request.post(`/bom-scope/product/${data.product_id}`, {
  parent_bom_id: data.batch_bom_id,
  bom_no: data.bom_no, version: data.version, remark: data.remark,
}, withOpPwd(op)),
```

**后端已验证**：`bom_scope.go` CreateBatchBOM (L154) 和 CreateProductBOM (L238) 已在 L196/L277 创建 BOMInheritance 记录，无需后端改动。

#### 步骤 5：新建安全 API 客户端

**文件（新建）**：`frontend-vue/src/api/bom-safety.ts`
```ts
import { request } from '@/api/request'

function withScopePwd(scopePassword?: string) {
  if (!scopePassword) return {}
  return { headers: { 'X-Scope-Password': scopePassword } }
}

export const bomSafetyApi = {
  createSandbox: (bomId: string, scope: string) =>
    request.post(`/bom-scope/sandbox/session/${bomId}`, { scope }),
  getSandbox: (sessionId: string) =>
    request.get(`/bom-scope/sandbox/${sessionId}`),
  updateSandboxItem: (sessionId: string, itemId: string, patch: Record<string, any>) =>
    request.put(`/bom-scope/sandbox/${sessionId}/items/${itemId}`, patch),
  deleteSandboxItem: (sessionId: string, itemId: string) =>
    request.delete(`/bom-scope/sandbox/${sessionId}/items/${itemId}`),
  commitSandbox: (sessionId: string, scopePassword: string) =>
    request.post(`/bom-scope/sandbox/${sessionId}/commit`, {}, withScopePwd(scopePassword)),
  discardSandbox: (sessionId: string) =>
    request.post(`/bom-scope/sandbox/${sessionId}/discard`),

  setScopePassword: (scope: string, refId: string, password: string, op?: string) =>
    request.post('/bom-scope/scope-passwords', {
      scope, scope_ref_id: refId, password,
    }, { headers: { 'X-Operation-Password': op || '' } }),
  verifyScopePassword: (scope: string, refId: string, password: string) =>
    request.post('/bom-scope/scope-passwords/verify', { scope, scope_ref_id: refId, password }),
  getScopePasswordStatus: (scope: string, refId: string) =>
    request.get('/bom-scope/scope-passwords/status', { params: { scope, scope_ref_id: refId } }),

  listBackups: (bomId: string, page = 1, pageSize = 20) =>
    request.get(`/bom-scope/backups/${bomId}`, { params: { page, page_size: pageSize } }),
  rollback: (operationId: string, scopePassword: string) =>
    request.post(`/bom-scope/backups/rollback/${operationId}`, {}, withScopePwd(scopePassword)),

  listApprovals: (params?: { status?: string; page?: number; page_size?: number }) =>
    request.get('/bom-scope/approvals', { params }),
  submitApproval: (payload: Record<string, any>) =>
    request.post('/bom-scope/approvals/submit', payload),
  approveRequest: (id: string, comment: string, scopePassword: string) =>
    request.post(`/bom-scope/approvals/${id}/approve`, { comment }, withScopePwd(scopePassword)),
  rejectRequest: (id: string, comment: string) =>
    request.post(`/bom-scope/approvals/${id}/reject`, { comment }),
}
```

#### 步骤 6：扩展 Pinia Store

**文件**：`frontend-vue/src/stores/bomStudio.ts`

State 新增字段：
```ts
sandboxSessionId: null as string | null,
sandboxStatus: 'idle' | 'editing' | 'committing' | 'discarded' | 'committed' as string,
pendingApprovalCount: 0,
scopePasswordModal: {
  visible: false, scope: '', refId: '',
  action: '' as '' | 'commit' | 'rollback' | 'approve',
},
lastOperationId: null as string | null,
```

Actions 新增：
- `enterSandbox(bomId, scope)` → 调 `bomSafetyApi.createSandbox`，设 sandboxSessionId/sandboxStatus='editing'
- `commitSandbox(password)` → 调 `bomSafetyApi.commitSandbox`，成功后 sandboxStatus='committed' + refreshProjectTree
- `discardSandbox()` → 调 `bomSafetyApi.discardSandbox`，sandboxStatus='discarded' + 清 sandboxSessionId
- `requestScopePassword(action)` → 打开 scopePasswordModal
- `confirmScopePassword(password)` → 关闭 modal + 按 action 分发到 commit/rollback/approve
- `rollbackOperation(operationId, password)` → 调 `bomSafetyApi.rollback` + refreshProjectTree
- `loadPendingApprovals()` → 调 `bomSafetyApi.listApprovals` 取 pending 数

---

### 阶段 P3：G6 动态画布（关系图 + 拆解图升级）

#### 步骤 7：升级 RelationGraphView 为 G6 动态关系图

**文件**：`frontend-vue/src/views/bom/components/studio/views/RelationGraphView.vue`（重写）

保留现有组件名和 store 交互逻辑，将 SVG 渲染替换为 G6 v5：

- **数据源**：`store.projectBOMTree`（已有 ProjectBOMTree 结构）
- **G6 v5 配置**：
  - `new Graph({ container, width, height, layouts: [{ type: 'dagre', rankdir: 'TB' }] })`
  - 节点：按 scope 区分颜色（project=蓝 #165dff / batch=绿 #18a058 / product=橙 #f0a020），矩形圆角，显示 bom_no + version + item_count
  - 边：父子继承关系（实线箭头）
  - 交互：`on('node:click', e => store.selectBOM(e.id, scope))`；hover 高亮；拖拽节点；滚轮缩放；画布平移
- **Props**：无（直接读 store）
- **响应式**：ResizeObserver 监听容器 resize，调用 `graph.resize(width, height)`
- **生命周期**：`onMounted` 初始化 graph，`onBeforeUnmount` 销毁 `graph.destroy()`
- **数据转换**：`projectBOMTree.roots` → G6 nodes/edges 递归遍历函数（复用现有 flatNodes 逻辑但输出 G6 格式）
- **空状态/加载**：保留现有 NSpin/NEmpty

#### 步骤 8：升级 DecomposeView 为 G6 拆解图

**文件**：`frontend-vue/src/views/bom/components/studio/views/DecomposeView.vue`（重写）

保留组件名和 decompose 事件，将表单/列表视图替换为 G6 紧凑树图：

- **数据源**：当前 BOM 的 items（通过 `bomScopeAPI.getProjectBOM` 等加载，或沙箱数据）
- **G6 v5 配置**：
  - 布局：`compactBox`（紧凑树，从左到右 `LR`）
  - 节点：按 `item_type` 区分图标（product/component/part/semi-finished），大小按 `total_price`（unit_price * quantity）映射（min 32px / max 64px）
  - 边：父子包含关系（`parent_item_id` 层级）
  - 交互：点击选中 → 属性面板加载；双击展开/折叠子树
- **Props**：无（读 store.currentBomId 加载数据）
- **成本计算**：节点 tooltip 显示 `quantity * unit_price`（四舍五入两位，用 `toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })`）
- **保留拆解按钮**：顶部工具栏保留"拆解为批次级/产品级"按钮（emit decompose 事件）
- **空状态**：无 currentBomId 时显示 NEmpty 提示选择 BOM

#### 步骤 9：画布视图切换集成

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`

当前 Shell 已组合 RelationGraphView/DecomposeView。需要：
- 确认 viewMode 切换逻辑：`store.viewMode` 为 `relation` 时渲染 RelationGraphView，`decompose` 时渲染 DecomposeView
- 移除 iframe 相关 props（iframeSrc/iframeKey/frameRefSetter）和 iframe-load 事件（步骤 11 一并处理）
- 画布区域使用 CSS Grid 自适应：`grid-template-columns: 240px 1fr 320px`，媒体查询收缩侧栏

---

### 阶段 P4：安全 UI + 死代码清理 + 验证

#### 步骤 10：新建安全 UI 组件

**文件①（新建）**：`frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue`
- 触发：首次对某作用域执行写操作时，调 `getScopePasswordStatus` 返回 false → 弹窗
- 表单：scope（只读）、scope_ref_id（只读）、新密码、确认密码（NInput type=password）
- 提交：`bomSafetyApi.setScopePassword`，成功后关闭并继续原操作

**文件②（新建）**：`frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue`
- 显示：工具栏右侧 NTag 徽章（editing=橙 / committing=蓝 / discarded=灰 / committed=绿）
- 操作按钮：
  - 「进入编辑」→ `store.enterSandbox(currentBomId, scope)`（仅 idle 时可见）
  - 「提交」→ `store.requestScopePassword('commit')`（仅 editing 时可见）
  - 「丢弃」→ NPopconfirm 确认 → `store.discardSandbox()`
- 编辑期间：属性面板所有编辑自动走沙箱 API（store.sandboxStatus==='editing' 时）

**文件③（新建）**：`frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue`
- 位置：BomStudioLeftPanel 底部 NTab
- 列表：调 `bomSafetyApi.listApprovals({ status: 'pending' })`
- 操作：批准（输入评论 + 作用域密码）→ `store.confirmScopePassword` 分发 approve；拒绝（输入原因）
- 权限：仅 `bom:approve` 权限用户可见批准/拒绝按钮

#### 步骤 11：移除 iframe 死代码

**文件①**：`frontend-vue/src/views/production/BomStudioView.vue`
- 删除 `<BomStudioShell>` 上的 `:iframe-src`/`:iframe-key`/`:frame-ref-setter`/`@iframe-load` props/events
- 删除 `frameRef`/`iframeKey`/`iframeSrc`/`setFrameRef`/`onIframeLoad` 等 iframe 相关代码
- 删除 `setupMessageListener`/`cleanup` 调用（来自 useBomStudio 的 postMessage 通信）
- 删除 `onWindowMessage` 跨项目检测（改为 store 层校验）
- 保留：项目选择、BOM 选择、拆解对话框、操作密码弹窗、布局计算

**文件②**：`frontend-vue/src/composables/useBomStudio.ts`
- 删除 `frameRef`/`iframeKey`/`iframeSrc`/`studioPath`/`sendToFrame`/`handleMessage`/`setupMessageListener`/`onIframeLoad` 等 postMessage 通信代码
- 保留：项目树加载 / 拆解逻辑 / 物料列表 / 锁状态
- 改为调用 store actions（`store.switchProject` / `store.selectBOM` / `store.enterSandbox`）
- 过渡期：composable 调用 store actions，store 内部调 API

**文件③**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`
- 删除 props：`iframeSrc`/`iframeKey`/`frameRefSetter`
- 删除 emit：`iframe-load`
- 删除 `onIframeRef` 函数和模板中的 iframe 元素（如有）

#### 步骤 12：端到端验证

1. **后端编译**：`cd backend-go; go build ./...` 无错误
2. **前端构建**：`cd frontend-vue; pnpm build` 无错误
3. **G6 集成**：关系图和拆解图在画布中渲染，节点可点击切换、拖拽、缩放
4. **数据联动**：
   - 选择项目 → 关系图显示项目→批次→产品层级
   - 点击 BOM 节点 → 拆解图显示物料项树
   - 拆解操作 → 弹窗输入操作密码 → 创建子 BOM + 继承关系 → 关系图刷新
   - 进入编辑 → 沙箱会话创建 → 修改物料项 → 提交（作用域密码）→ 主库更新
   - 回滚操作 → 数据恢复
5. **无 iframe**：Grep 搜索 BomStudioView/useBomStudio 无 `iframe`/`postMessage` 残留
6. **响应式**：桌面(≥1280) / 笔记本(1024-1279) / 平板(768-1023) / 手机(<768) 四档布局正常

---

## 三、文件变更清单

### 新建文件（4 个）
| 文件 | 阶段 |
|------|------|
| `backend-go/internal/api/handler/bom_safety_handler.go` | P1 步骤2 |
| `frontend-vue/src/api/bom-safety.ts` | P2 步骤5 |
| `frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue` | P4 步骤10 |
| `frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue` | P4 步骤10 |
| `frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue` | P4 步骤10 |

### 修改文件（8 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `backend-go/internal/service/production/bom_backup_service.go` | P1 步骤1 | L31 TableName→Table |
| `backend-go/internal/service/production/bom_sandbox_service.go` | P1 步骤1 | L288 TableName→Table |
| `backend-go/internal/api/router/router.go` | P1 步骤2 | 注册安全路由 + handler 实例化 |
| `frontend-vue/package.json` | P2 步骤3 | 添加 @antv/g6 |
| `frontend-vue/src/api/bomV2.ts` | P2 步骤4 | 修复 listProductBOMs 端点 |
| `frontend-vue/src/api/bom-scope.ts` | P2 步骤4 | 修复 decompose API |
| `frontend-vue/src/stores/bomStudio.ts` | P2 步骤6 | 扩展沙箱/安全状态 |
| `frontend-vue/src/views/bom/components/studio/views/RelationGraphView.vue` | P3 步骤7 | SVG→G6 升级 |
| `frontend-vue/src/views/bom/components/studio/views/DecomposeView.vue` | P3 步骤8 | 表单→G6 紧凑树升级 |
| `frontend-vue/src/views/bom/components/studio/BomStudioShell.vue` | P3 步骤9 + P4 步骤11 | 移除 iframe props |
| `frontend-vue/src/views/production/BomStudioView.vue` | P4 步骤11 | 移除 iframe 死代码 |
| `frontend-vue/src/composables/useBomStudio.ts` | P4 步骤11 | 移除 postMessage 通信 |

---

## 四、执行顺序与依赖

```
步骤1 (修复编译) ──→ 步骤2 (Handler+路由) ──→ 后端就绪
                                              │
步骤3 (G6安装) ────┐                          │
步骤4 (API断层) ───┤                          │
步骤5 (安全API) ───┼─→ 步骤6 (Store扩展) ──→ 前端数据层就绪
                   │                          │
                   └──────────────────────────┼─→ 步骤7 (关系图G6)
                                              ├─→ 步骤8 (拆解图G6)
                                              └─→ 步骤9 (画布切换)
                                                        │
                                                        ├─→ 步骤10 (安全UI)
                                                        ├─→ 步骤11 (移除iframe)
                                                        └─→ 步骤12 (验证)
```

**关键依赖**：
- 步骤1 必须先完成（阻塞编译）
- 步骤2 依赖步骤1（handler 需编译通过）
- 步骤7/8 依赖步骤3（G6 安装）+ 步骤6（store 状态）
- 步骤10 依赖步骤5/6（安全 API + store）
- 步骤11 依赖步骤7/8/9（G6 画布就绪后才能安全移除 iframe）
- 步骤12 依赖全部完成

---

## 五、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | BackupInput.TableName → Table（非 TargetTable） | 模型字段已是 Table，L55/L81 已引用 in.Table，仅需改 L31 字段定义对齐 |
| 2 | BOMSafetyHandler 独立结构体 | 与 ProductionHandler 模式一致，职责单一 |
| 3 | 沙箱编辑路由放无密码组，commit/rollback 放敏感组 | 编辑走沙箱镜像表不碰主库；commit/rollback 写主库需密码 |
| 4 | decompose 复用 CreateBatchBOM/CreateProductBOM 端点 | bom_scope.go L196/L277 已自动创建 BOMInheritance，避免重复 |
| 5 | 升级现有 RelationGraphView/DecomposeView 而非新建组件 | 已集成进 BomStudioShell，原地升级减少接线工作 |
| 6 | bom-studio-v4.html 已不存在，无需归档 | 文件已删除，iframe 为死代码直接清理 |
| 7 | useBomStudio.ts 过渡期调 store actions | 渐进式迁移，降低风险，最终 composable 退役 |
| 8 | G6 v5 | 支持 DAG/树图/关系图，API 现代 |
| 9 | 画布三视图（relation/decompose/canvas2d） | 关系图看层级、拆解图看结构、canvas2d 兼容传统操作 |
| 10 | 响应式四档断点 | ≥1280 全布局 / 1024-1279 收缩侧栏 / 768-1023 抽屉 / <768 全屏 |
