# BOM 三级联动 + G6 动态画布 + 安全写回管线 — 续作计划（v2，重新校准）

> **承接**：`bom-linkage-g6-safety-completion-plan.md`（v1，已批准）。本计划基于本次 Phase 1 实际代码探索重新校准，修正 v1 中"handler 未创建"等不准确信息，给出精确的行号与插入点，覆盖剩余全部工作。
>
> **硬约束**（沿用 v1）：禁止 iframe（bom-studio-v4.html 已确认不存在，iframe 为死代码）；响应式 CSS Grid + Flexbox + Media Queries；小数四舍五入保留两位；BOM Studio 仅占右侧主内容区；原始文档保留不删除；货币用 `toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })`。

---

## 一、实际验证的当前状态（Phase 1 探索结果）

### 后端
| 项 | 状态 | 证据 |
|----|------|------|
| `bom_backup_service.go` BackupInput.Table 字段 | ✅ 已修复 | L31 `Table string` / L55 `in.Table` / L81 `Table: tableName` |
| `bom_sandbox_service.go` L288 | ✅ 已修复 | `OpType: "edit_item", Table: "bom_items", ...` |
| `bom_safety_handler.go` | ✅ **已创建且完整** | 14 方法 + `writeSandboxErr`，388 行；使用 `prodsvc.BOMSandboxService/Backup/Approval/ScopePassword` + `middleware.GetUserID/GetScopePassword` + `parsePagination` |
| `bom_sandbox_service.go` 服务方法 | ✅ 完备 | CreateSession/GetSandboxData/UpdateSandboxItem/DeleteSandboxItem/CommitSession/DiscardSession + 4 个 ErrSandbox* 错误 |
| `bom_guard_handler.go` | ✅ 无 TableName 问题 | 28 个方法，已注册路由 L639-667 |
| `router.go` 安全路由注册 | ❌ **未注册** | Grep `bomSafetyHandler` 无匹配；需实例化 + 15 条路由 |
| 4 个安全服务初始化 | ✅ 已就绪 | service.go 提供 GetSandbox/GetBackup/GetApprovalQueue/GetScopePassword |
| `RequireOperationPassword` + `GetScopePassword` 中间件 | ✅ 已存在 | operation_password.go |
| `bom_scope.go` CreateBatchBOM/CreateProductBOM 自动建继承 | ✅ | 无需后端改动 |

**router.go 关键锚点（已验证）**：
- L97：`prodSvc := prodsvc.NewService(...)` — handler 实例化必须在其后
- L122：`bomGuardHandler := handler.NewBOMGuardHandler(...)` — 同区可放 bomSafetyHandler
- L151：`production := handler.NewProductionHandler(prodSvc)` — 在其后插入 bomSafetyHandler 实例化
- L488：`bomScope := authed.Group("/bom-scope")`
- L562：`sensitive := bomScope.Group("")` + L563 `sensitive.Use(middleware.RequireOperationPassword(...))`
- L564：`{` sensitive 块开始 / L630：`}` sensitive 块结束
- L631：`}` bomScope 块结束
- **插入点**：安全路由放在 L630 后、L631 前（sensitive 块结束后、bomScope 块结束前）

### 前端
| 项 | 状态 | 证据 |
|----|------|------|
| `bom-studio-v4.html` | ❌ 不存在 | Glob 无结果，iframe 为死代码 |
| @antv/g6 依赖 | ❌ 未安装 | package.json 无匹配 |
| `bom-safety.ts` API 客户端 | ❌ 未创建 | Glob 无结果 |
| `bomV2.ts` L141-142 listProductBOMs | ❌ 断层 | `request.get('/bom-scope/batch/0').then(() => null)` 返回 null |
| `bom-scope.ts` L133-145 decomposeToBatch/Product | ❌ 死代码 | 调 `/bom-scope/inherit` 传错参数 |
| `bomStudio.ts` store | ⚠️ 基础状态 | 有 scope/projectBOMTree/viewMode/breadcrumb，缺 sandbox/approval 状态（L45-80） |
| `RelationGraphView.vue` | ⚠️ 静态 SVG | flatNodes 递归逻辑 + levelColors + SVG path/rect/text，非"动态" |
| `DecomposeView.vue` | ⚠️ 表单/列表 | NSteps + child-item 列表，非图形化拆解图 |
| `BomStudioShell.vue` | ⚠️ 含 iframe | props iframeSrc/iframeKey/frameRefSetter（L10-24）+ iframe 元素 L99-109 + onIframeRef L57 |
| `BomStudioView.vue` | ⚠️ 含 iframe | L6-7 iframe-src/key + L19 @iframe-load + L142-143 frameRef/iframeKey/iframeSrc/onIframeLoad/setupMessageListener + L406 frameRef.value + L411 setupMessageListener |
| `useBomStudio.ts` | ⚠️ 含 postMessage | frameRef/sendToFrame/setupMessageListener/onIframeLoad 等（L56/110/92 等） |

---

## 二、实施步骤

### 阶段 P1：后端路由注册（收尾）

#### 步骤 1：注册安全路由

**文件**：`backend-go/internal/api/router/router.go`

**改动①**：在 L151 `production := handler.NewProductionHandler(prodSvc)` 之后，新增 handler 实例化：
```go
bomSafetyHandler := handler.NewBOMSafetyHandler(
    prodSvc.GetSandbox(), prodSvc.GetBackup(),
    prodSvc.GetApprovalQueue(), prodSvc.GetScopePassword(),
)
```

**改动②**：在 L630（sensitive 块 `}`）之后、L631（bomScope 块 `}`）之前，追加 15 条安全路由：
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

> 注意：`sensitive` 变量在 L562 已声明，作用域覆盖到 bomScope 块结束（L631），可直接引用。

**验证**：`cd backend-go; go build ./...` 通过，无路由冲突。

---

### 阶段 P2：前端 API 断层修复 + Store 扩展

#### 步骤 2：安装 AntV G6

**命令**：`cd frontend-vue; pnpm add @antv/g6@^5`
**验证**：`package.json` dependencies 出现 `@antv/g6`。

#### 步骤 3：修复 API 数据断层

**文件①**：`frontend-vue/src/api/bomV2.ts` L141-142
```ts
// 修复前
export function listProductBOMs(productId: string) {
  return request.get<unknown, { data: BOMLevelBOM[] }>(`/bom-scope/batch/0`).then(() => null).catch(() => null)
}
// 修复后
export function listProductBOMs(productId: string) {
  return request.get<unknown, { data: BOMLevelBOM[] }>(`/bom-scope/product/${productId}`)
}
```

**文件②**：`frontend-vue/src/api/bom-scope.ts` L133-145
```ts
// 修复前：decomposeToBatch/decomposeToProduct 调 /bom-scope/inherit 传错参数
// 修复后：调正确创建端点（CreateBatchBOM/CreateProductBOM 后端已自动建继承关系）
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

> 删除原 decomposeToProduct 的 `product_bom_id` 多余字段（创建端点不需要）。

#### 步骤 4：新建安全 API 客户端

**文件（新建）**：`frontend-vue/src/api/bom-safety.ts`

```ts
import { request } from '@/api/request'

function withScopePwd(scopePassword?: string) {
  if (!scopePassword) return {}
  return { headers: { 'X-Scope-Password': scopePassword } }
}

export const bomSafetyApi = {
  // 沙箱会话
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

  // 作用域密码
  setScopePassword: (scope: string, refId: string, password: string, op?: string) =>
    request.post('/bom-scope/scope-passwords', {
      scope, scope_ref_id: refId, password,
    }, { headers: { 'X-Operation-Password': op || '' } }),
  verifyScopePassword: (scope: string, refId: string, password: string) =>
    request.post('/bom-scope/scope-passwords/verify', { scope, scope_ref_id: refId, password }),
  getScopePasswordStatus: (scope: string, refId: string) =>
    request.get('/bom-scope/scope-passwords/status', { params: { scope, scope_ref_id: refId } }),

  // 操作前备份
  listBackups: (bomId: string, page = 1, pageSize = 20) =>
    request.get(`/bom-scope/backups/${bomId}`, { params: { page, page_size: pageSize } }),
  rollback: (operationId: string, scopePassword: string) =>
    request.post(`/bom-scope/backups/rollback/${operationId}`, {}, withScopePwd(scopePassword)),

  // 高危审核
  listApprovals: (params?: { status?: string; scope?: string; page?: number; page_size?: number }) =>
    request.get('/bom-scope/approvals', { params }),
  submitApproval: (payload: Record<string, any>) =>
    request.post('/bom-scope/approvals/submit', payload),
  approveRequest: (id: string, comment: string, scopePassword: string) =>
    request.post(`/bom-scope/approvals/${id}/approve`, { comment }, withScopePwd(scopePassword)),
  rejectRequest: (id: string, comment: string) =>
    request.post(`/bom-scope/approvals/${id}/reject`, { comment }),
}
```

#### 步骤 5：扩展 Pinia Store

**文件**：`frontend-vue/src/stores/bomStudio.ts`

**State 新增字段**（在 L45-61 的 `BomStudioState` 接口 + L64-80 state 工厂中追加）：
```ts
sandboxSessionId: null as string | null,
sandboxStatus: 'idle' | 'editing' | 'committing' | 'discarded' | 'committed' as string,
pendingApprovalCount: 0,
scopePasswordModal: {
  visible: false, scope: '', refId: '',
  action: '' as '' | 'commit' | 'rollback' | 'approve' | 'set_password',
},
lastOperationId: null as string | null,
```

**Actions 新增**（在 actions 块 L91-213 内追加）：
```ts
async enterSandbox(bomId: string, scope: BomScope) {
  const r: any = await bomSafetyApi.createSandbox(bomId, scope)
  this.sandboxSessionId = r?.data?.id || r?.id
  this.sandboxStatus = 'editing'
},
async commitSandbox(scopePassword: string) {
  if (!this.sandboxSessionId) return
  this.sandboxStatus = 'committing'
  await bomSafetyApi.commitSandbox(this.sandboxSessionId, scopePassword)
  this.sandboxStatus = 'committed'
  this.sandboxSessionId = null
  await this.refreshProjectTree()
},
async discardSandbox() {
  if (!this.sandboxSessionId) return
  await bomSafetyApi.discardSandbox(this.sandboxSessionId)
  this.sandboxStatus = 'discarded'
  this.sandboxSessionId = null
},
requestScopePassword(action: 'commit' | 'rollback' | 'approve' | 'set_password') {
  this.scopePasswordModal = {
    visible: true, scope: this.scope,
    refId: this.currentBomId || this.currentProjectId || '',
    action,
  }
},
closeScopePasswordModal() {
  this.scopePasswordModal.visible = false
},
async rollbackOperation(operationId: string, scopePassword: string) {
  await bomSafetyApi.rollback(operationId, scopePassword)
  await this.refreshProjectTree()
},
async loadPendingApprovals() {
  const r: any = await bomSafetyApi.listApprovals({ status: 'pending', page: 1, page_size: 100 })
  this.pendingApprovalCount = r?.data?.total || 0
},
```

**import 顶部新增**：`import { bomSafetyApi } from '@/api/bom-safety'`

---

### 阶段 P3：G6 动态画布（关系图 + 拆解图升级）

#### 步骤 6：升级 RelationGraphView 为 G6 动态关系图

**文件**：`frontend-vue/src/views/bom/components/studio/views/RelationGraphView.vue`（重写）

保留组件名、store 交互、视图头/图例/空状态/加载态。将 SVG 渲染替换为 G6 v5：

- **数据源**：`store.projectBOMTree.roots`（已有 ProjectBOMNode 结构）
- **数据转换**：复用现有 `flatNodes` 递归逻辑，但输出 G6 nodes/edges 格式：
  ```ts
  interface G6Node { id: string; data: { bom_no, version, level, item_count } }
  interface G6Edge { source: string; target: string }
  ```
- **G6 v5 初始化**：
  ```ts
  import { Graph } from '@antv/g6'
  const graph = new Graph({
    container: containerEl.value,
    width, height,
    layout: { type: 'dagre', rankdir: 'TB', nodesep: 40, ranksep: 80 },
    node: { /* 矩形圆角，按 level 着色 */ },
    edge: { /* 箭头实线 */ },
  })
  graph.setData({ nodes, edges })
  graph.render()
  ```
- **节点样式**：按 level 区分颜色（project=#165dff / batch=#18a058 / product=#f0a020），矩形圆角，显示 bom_no + version + item_count
- **交互**：
  - `graph.on('node:click', e => store.selectBOM(e.target.id, level))`
  - hover 高亮（`node:mouseenter`/`node:mouseleave`）
  - 滚轮缩放 + 画布拖拽（G6 默认启用）
- **响应式**：`ResizeObserver` 监听容器，`graph.resize(width, height)`
- **生命周期**：`onMounted` 初始化，`onBeforeUnmount` 调 `graph.destroy()`
- **watch**：监听 `store.projectBOMTree` 变化时重新 `setData` + `render`
- **保留**：view-header / legend / NSpin / NEmpty / view-error 结构与样式

#### 步骤 7：升级 DecomposeView 为 G6 拆解图

**文件**：`frontend-vue/src/views/bom/components/studio/views/DecomposeView.vue`（重写）

保留组件名、`decompose` emit、视图头。将表单/列表替换为 G6 紧凑树图：

- **数据源**：当前 BOM 的物料项树。通过 `bomScopeAPI.getBOM(currentBomId)` 或沙箱数据加载 items（含 parent_item_id 层级）
- **G6 v5 配置**：
  ```ts
  layout: { type: 'compactBox', direction: 'LR', getId, getHeight, getWidth }
  ```
- **节点**：按 item_type 区分图标（product/component/part/semi-finished），大小按 total_price（unit_price * quantity）映射（min 32px / max 64px）
- **边**：父子包含关系（parent_item_id）
- **交互**：点击选中 → 属性面板加载；双击展开/折叠子树
- **成本 tooltip**：显示 `quantity * unit_price`，用 `toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })`
- **保留拆解按钮**：顶部工具栏保留"拆解为批次级/产品级"按钮（emit decompose）
- **空状态**：无 currentBomId 时显示 NEmpty

> 数据加载：新增 `loadBOMItems()` 内部方法调 `bomV2API.getBOM(currentBomId)` 获取 items；若 store.sandboxStatus==='editing' 则从沙箱读。

#### 步骤 8：画布视图切换集成

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`

- **保留**：viewMode 切换逻辑（L92 `v-if="store.viewMode === 'relation'"` / L94 `v-else-if="store.viewMode === 'decompose'"`)
- **改 iframe 分支**：L98-109 的 `v-else` iframe 分支替换为"占位提示"（步骤 10 一并删除，此步先保留结构避免破坏）
- 画布区域 grid 自适应已在样式 L133-140 + 媒体查询 L214-253 就绪，无需改动

---

### 阶段 P4：安全 UI + 死代码清理 + 验证

#### 步骤 9：新建安全 UI 组件

**文件①（新建）**：`frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue`
- NModal 弹窗，绑定 `store.scopePasswordModal.visible`
- 首次写操作前调 `getScopePasswordStatus`，返回 false → 引导设置
- 表单：scope（只读）、scope_ref_id（只读）、新密码、确认密码（NInput type=password）
- 提交：`bomSafetyApi.setScopePassword`，成功后 `store.closeScopePasswordModal()` 并继续原操作
- 校验：两次密码一致 + 至少 4 位

**文件②（新建）**：`frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue`
- 位置：BomStudioToolbar 右侧
- NTag 徽章：editing=橙 / committing=蓝 / discarded=灰 / committed=绿 / idle=默认
- 操作按钮：
  - 「进入编辑」→ `store.enterSandbox(currentBomId, scope)`（仅 idle 显示）
  - 「提交」→ `store.requestScopePassword('commit')`（仅 editing 显示）
  - 「丢弃」→ NPopconfirm → `store.discardSandbox()`
- 编辑期间属性面板走沙箱 API

**文件③（新建）**：`frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue`
- 位置：BomStudioLeftPanel 底部 NTab
- 列表：`bomSafetyApi.listApprovals({ status: 'pending' })`
- 操作：批准（评论 + 作用域密码）→ `store.confirmScopePassword('approve')` 分发；拒绝（原因必填）
- 权限：仅 `bom:approve` 权限用户可见按钮（用现有权限指令/composable）

**集成**：在 `BomStudioToolbar.vue` 引入 SandboxIndicator；在 `BomStudioLeftPanel.vue` 引入 ApprovalQueue tab；在 `BomStudioView.vue` 顶层挂 ScopePasswordModal。

#### 步骤 10：移除 iframe 死代码

**文件①**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`
- 删除 props：`iframeSrc` / `iframeKey` / `frameRefSetter`（L14-17）
- 删除 emit：`iframe-load`（L37）
- 删除 `onIframeRef` 函数（L57-59）
- 删除模板 L98-109 的 `v-else` iframe 元素，替换为：
  ```vue
  <div v-else class="canvas-placeholder">
    <NEmpty description="该视图模式暂未实现，请切换到关系图或拆解图" />
  </div>
  ```

**文件②**：`frontend-vue/src/views/production/BomStudioView.vue`
- 删除 `<BomStudioShell>` 上的 `:iframe-src` / `:iframe-key` / `@iframe-load`（L6-7, L19）
- 删除 import 中的 `frameRef` / `iframeKey` / `iframeSrc` / `onIframeLoad` / `setupMessageListener` / `cleanup`（L142-143）
- 删除 `setFrameRef` 函数（L406）和 `setupMessageListener()` 调用（L411）
- 删除跨项目 alert 中"iframe"措辞，改为"BOM 数据"（L33）
- 保留：项目选择、BOM 选择、拆解对话框、操作密码弹窗、布局计算

**文件③**：`frontend-vue/src/composables/useBomStudio.ts`
- 删除：`frameRef`（L56）/ `iframeKey`（L61）/ `iframeSrc`（L97-107）/ `studioPath`（L90-95）/ `sendToFrame`（L110-115）/ `selectBom`内的 sendToFrame / `setScope`内 sendToFrame / `switchScope`内 sendToFrame / `switchVersion`内 iframeKey++ / `setupMessageListener` / `handleMessage` / `onIframeLoad`
- 保留：项目树加载 / 拆解逻辑 / 物料列表 / 锁状态 / `loadContext`/`loadAllMeta`
- 改为：所有状态变更调 `store` actions（`store.switchProject` / `store.selectBOM` / `store.enterSandbox`）
- 过渡期：composable 作为薄封装，store 为单一数据源

#### 步骤 11：端到端验证

1. **后端编译**：`cd backend-go; go build ./...` 无错误
2. **前端构建**：`cd frontend-vue; pnpm build` 无错误
3. **G6 集成**：关系图/拆解图在画布渲染，节点可点击切换、拖拽、缩放
4. **数据联动**：
   - 选择项目 → 关系图显示项目→批次→产品层级
   - 点击 BOM 节点 → 拆解图加载物料项树
   - 拆解操作 → 弹窗输入操作密码 → 创建子 BOM + 继承关系 → 关系图刷新
   - 进入编辑 → 沙箱会话创建 → 修改物料项 → 提交（作用域密码）→ 主库更新
   - 回滚操作 → 数据恢复
5. **无 iframe 残留**：Grep `BomStudioView|useBomStudio|BomStudioShell` 无 `iframe`/`postMessage`/`sendToFrame`
6. **响应式**：桌面(≥1280) / 笔记本(1024-1279) / 平板(768-1023) / 手机(<768) 四档布局正常

---

## 三、文件变更清单

### 新建文件（4 个）
| 文件 | 阶段 |
|------|------|
| `frontend-vue/src/api/bom-safety.ts` | P2 步骤4 |
| `frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue` | P4 步骤9 |
| `frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue` | P4 步骤9 |
| `frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue` | P4 步骤9 |

### 修改文件（8 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `backend-go/internal/api/router/router.go` | P1 步骤1 | L151 后实例化 bomSafetyHandler + L630/631 间追加 15 条路由 |
| `frontend-vue/package.json` | P2 步骤2 | 添加 @antv/g6@^5 |
| `frontend-vue/src/api/bomV2.ts` | P2 步骤3 | L141-142 修复 listProductBOMs 端点 |
| `frontend-vue/src/api/bom-scope.ts` | P2 步骤3 | L133-145 修复 decompose API |
| `frontend-vue/src/stores/bomStudio.ts` | P2 步骤5 | 扩展 sandbox/approval 状态 + actions |
| `frontend-vue/src/views/bom/components/studio/views/RelationGraphView.vue` | P3 步骤6 | SVG→G6 升级 |
| `frontend-vue/src/views/bom/components/studio/views/DecomposeView.vue` | P3 步骤7 | 表单→G6 紧凑树升级 |
| `frontend-vue/src/views/bom/components/studio/BomStudioShell.vue` | P3 步骤8 + P4 步骤10 | 移除 iframe props + 替换 iframe 分支 |
| `frontend-vue/src/views/production/BomStudioView.vue` | P4 步骤10 | 移除 iframe 死代码 |
| `frontend-vue/src/composables/useBomStudio.ts` | P4 步骤10 | 移除 postMessage 通信 |

---

## 四、执行顺序与依赖

```
步骤1 (路由注册) ──→ 后端就绪 ──┐
                                │
步骤2 (G6安装) ────┐            │
步骤3 (API断层) ───┤            │
步骤4 (安全API) ───┼─→ 步骤5 (Store扩展) ──→ 前端数据层就绪
                   │                                │
                   └────────────────────────────────┼─→ 步骤6 (关系图G6)
                                                    ├─→ 步骤7 (拆解图G6)
                                                    └─→ 步骤8 (画布切换)
                                                              │
                                                              ├─→ 步骤9 (安全UI)
                                                              ├─→ 步骤10 (移除iframe)
                                                              └─→ 步骤11 (验证)
```

**关键依赖**：
- 步骤1 必须先完成（路由未注册则安全 API 不可用）
- 步骤5 依赖步骤4（store 调 bomSafetyApi）
- 步骤6/7 依赖步骤2（G6 安装）+ 步骤5（store 状态）
- 步骤9 依赖步骤4/5（安全 API + store）
- 步骤10 依赖步骤6/7/8（G6 画布就绪后才能安全移除 iframe）
- 步骤11 依赖全部完成

---

## 五、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | bom_safety_handler.go 已存在且完整，v1 计划"需新建"信息过时 | 本次 Phase 1 实测确认 388 行 14 方法齐备，仅需注册路由 |
| 2 | bomSafetyHandler 实例化放在 L151 production handler 之后 | 同区其他 handler 集中，且 prodSvc 已就绪可调 GetSandbox 等 |
| 3 | 安全路由插在 sensitive 块后、bomScope 块内 | 无密码组直接挂 bomScope；敏感组复用已声明的 sensitive 变量（作用域到 L631） |
| 4 | decompose 复用 CreateBatchBOM/CreateProductBOM 端点 | bom_scope.go 已自动建 BOMInheritance，避免重复 |
| 5 | 升级现有 RelationGraphView/DecomposeView 而非新建 | 已集成进 BomStudioShell，原地升级减少接线 |
| 6 | bom-studio-v4.html 不存在，iframe 直接清理 | 死代码，无归档价值 |
| 7 | useBomStudio.ts 过渡期调 store actions | 渐进式迁移，最终 composable 退役为薄封装 |
| 8 | G6 v5 dagre（关系图）+ compactBox（拆解图） | dagre 适合 DAG 层级，compactBox 适合物料树 |
| 9 | 货币用 toLocaleString('zh-CN', {minimumFractionDigits:2, maximumFractionDigits:2}) | 沿用用户硬约束 |
| 10 | bomGuardHandler 无需修改 | 实测无 TableName 问题，已注册路由 L639-667 |

---

## 六、风险与回滚

- **路由冲突**：步骤1 追加路由前用 `go build` 验证；若 gin 报路径冲突，检查是否与 bomGuard 组 `/bom-guard/operations/...` 重复（不同前缀，应无冲突）
- **G6 v5 API 差异**：v5 与 v4 API 不兼容；若 dagre/compactBox 布局名不同，查官方文档调整。回滚方案：保留 v1 SVG 版本为备份分支
- **iframe 移除后视图缺失**：步骤8 先用 NEmpty 占位，步骤10 才彻底删；canvas2d/view3d/process/diff 视图本次不实现（用户重点是关系图+拆解图）
- **数据库表缺失**：安全管线依赖 bom_sandbox_sessions / bom_scope_passwords / bom_operation_backups / bom_approval_requests 表；若启动报错，运行对应 migration（已在 model/bom_safety.go 定义）

---

## 七、完成标准

1. `go build ./...` 通过，`pnpm build` 通过
2. 后端 `/bom-scope/sandbox/*` / `/scope-passwords/*` / `/backups/*` / `/approvals/*` 15 条路由可访问
3. 前端关系图（G6 dagre）渲染项目→批次→产品三级 BOM，节点可点击切换
4. 前端拆解图（G6 compactBox）渲染 BOM 物料项树，节点显示成本
5. 拆解操作走 API 创建子 BOM + 继承关系，关系图自动刷新
6. 进入编辑创建沙箱会话，提交需作用域密码，写回主库
7. Grep BomStudioView/useBomStudio/BomStudioShell 无 `iframe`/`postMessage`/`sendToFrame` 残留
8. 四档响应式布局正常
