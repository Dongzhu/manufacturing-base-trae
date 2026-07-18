# BOM 数据联动 + 沙箱写回管线 + G6 画布 续作计划

> **承接**：`bom-data-linkage-sandbox-pipeline-plan.md`（已批准）。P1.1-P1.7 已完成，但 P1.7 收尾编译失败（TableName 字段/方法名冲突），P1.8 未开始。本计划覆盖 P1 收尾 → P2 → P3 → P4 全部剩余工作。
>
> **硬约束**：禁止 iframe；响应式 CSS Grid + Flexbox + Media Queries；小数四舍五入保留两位；BOM Studio 仅占右侧主内容区；原始文档保留不删除（归档处理）。

---

## 一、当前阻塞点

### 编译错误（必须首先修复）

```
internal\model\bom_safety.go:69:27: field and method with the same name TableName
internal\model\bom_guard.go:29:28: field and method with the same name TableName
```

**根因**：`BOMOperationBackup`（bom_safety.go L58 字段 + L69 方法）和 `BOMGuardPreSnapshot`（bom_guard.go L19 字段 + L29 方法）都有 `TableName` 同名字段与方法，Go 不允许。

**修复策略**：将两个结构体的 `TableName` 字段重命名为 `TargetTable`，gorm tag 加 `column:table_name` 保持数据库列名不变。

---

## 二、实施步骤

### 阶段 P1 收尾：修复编译 + 完成 P1.8

#### 步骤 1：修复 TableName 字段/方法冲突

**文件①**：`backend-go/internal/model/bom_safety.go` L58
- `TableName string` → `TargetTable string`，tag 改为 `gorm:"size:50;not null;column:table_name"`

**文件②**：`backend-go/internal/model/bom_guard.go` L19
- `TableName string` → `TargetTable string`，tag 改为 `gorm:"type:varchar(64);not null;column:table_name"`

**文件③**：`backend-go/internal/service/production/bom_backup_service.go`
- L31 `BackupInput.TableName` → `BackupInput.TargetTable`
- L55 `record.TableName = in.TableName` → `record.TargetTable = in.TargetTable`
- L81 `TableName: tableName`（BackupInput 初始化）→ `TargetTable: tableName`
- L113/115/126/128/131/133 `b.TableName` → `b.TargetTable`（6 处：3 处 `tx.Table(b.TableName)` + 3 处错误消息）

**文件④**：`backend-go/internal/service/production/bom_sandbox_service.go`
- L288 `TableName: "bom_items"`（BackupInput 初始化）→ `TargetTable: "bom_items"`

**文件⑤**：`backend-go/internal/service/bomguard/backup_service.go` L79
- `TableName: table`（BOMGuardPreSnapshot 初始化）→ `TargetTable: table`

**文件⑥**：`backend-go/internal/service/bomguard/rollback_service.go`
- L72 `snap.TableName` → `snap.TargetTable`（restoreTableTx 参数）
- L73 `snap.TableName` → `snap.TargetTable`（错误消息）
- L75 `result.Restored[snap.TableName]` → `snap.TargetTable`
- L140 `snap.TableName` → `snap.TargetTable`
- L143 `result.Restored[snap.TableName]` → `snap.TargetTable`

**验证**：`cd backend-go && go build ./...` 通过

#### 步骤 2：P1.8 创建安全 Handler + 注册路由

**文件①**：`backend-go/internal/api/handler/bom_safety_handler.go`（新建）

定义独立 `BOMSafetyHandler` 结构体（与 BOMGuardHandler 模式一致），持有 4 个安全服务引用：
```go
type BOMSafetyHandler struct {
    sandbox       *prodsvc.BOMSandboxService
    backup        *prodsvc.BOMBackupService
    approvalQueue *prodsvc.BOMApprovalService
    scopePassword *prodsvc.BOMScopePasswordService
}

func NewBOMSafetyHandler(sandbox *prodsvc.BOMSandboxService, backup *prodsvc.BOMBackupService, approvalQueue *prodsvc.BOMApprovalService, scopePassword *prodsvc.BOMScopePasswordService) *BOMSafetyHandler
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

**文件②**：`backend-go/internal/api/router/router.go`

在 `prodSvc` 初始化后（L95 附近）新增：
```go
bomSafetyHandler := handler.NewBOMSafetyHandler(
    prodSvc.GetSandbox(), prodSvc.GetBackup(),
    prodSvc.GetApprovalQueue(), prodSvc.GetScopePassword(),
)
```

在 `bomScope` 组的 sensitive 子组**之后**（L619 后），追加安全路由。分组规则：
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

### 阶段 P2：前端 iframe 移除 + Vue 组件迁移

#### 步骤 3：P2.1 安装 AntV G6

**命令**：`cd frontend-vue && pnpm add @antv/g6@^5`
**验证**：`package.json` 出现 `@antv/g6` 依赖

#### 步骤 4：P2.2 修复 API 数据断层

**文件①**：`frontend-vue/src/api/bomV2.ts` L141-143
- `listProductBOMs` 当前调 `/bom-scope/batch/0`（错误，返回 null）
- 修复：改为 `request.get(/bom-scope/product/${productId})`

**文件②**：`frontend-vue/src/api/bom-scope.ts` L132-145
- `decomposeToBatch`/`decomposeToProduct` 当前复用 `/bom-scope/inherit` 且把 `batch_id`/`product_id` 当 `child_bom_id`（死代码）
- 修复：改为调用正确的创建端点
  ```ts
  decomposeToBatch: (data) => request.post(`/bom-scope/batch/${data.batch_id}`, {
    parent_bom_id: data.project_bom_id,
    bom_no: data.bom_no, version: data.version, remark: data.remark,
  }, withOpPwd(data.op)),
  decomposeToProduct: (data) => request.post(`/bom-scope/product/${data.product_id}`, {
    parent_bom_id: data.batch_bom_id,
    bom_no: data.bom_no, version: data.version, remark: data.remark,
  }, withOpPwd(data.op)),
  ```
- **后端验证**：确认 `CreateBatchBOM`/`CreateProductBOM` service 已创建继承关系（parent_bom_id）。若未创建，在 `bom_scope_service.go` 补充 `BOMInheritance` 记录创建逻辑

#### 步骤 5：P2.3 新增安全 API 客户端

**文件**：`frontend-vue/src/api/bom-safety.ts`（新建）
```ts
export const bomSafetyApi = {
  createSandbox: (bomId, scope) => request.post(`/bom-scope/sandbox/session/${bomId}`, { scope }),
  getSandbox: (sessionId) => request.get(`/bom-scope/sandbox/${sessionId}`),
  updateSandboxItem: (sessionId, itemId, patch) => request.put(`/bom-scope/sandbox/${sessionId}/items/${itemId}`, patch),
  deleteSandboxItem: (sessionId, itemId) => request.delete(`/bom-scope/sandbox/${sessionId}/items/${itemId}`),
  commitSandbox: (sessionId, scopePassword) => request.post(`/bom-scope/sandbox/${sessionId}/commit`, {}, { headers: { 'X-Scope-Password': scopePassword } }),
  discardSandbox: (sessionId) => request.post(`/bom-scope/sandbox/${sessionId}/discard`),
  setScopePassword: (scope, refId, password, op) => request.post('/bom-scope/scope-passwords', { scope, scope_ref_id: refId, password }, withOpPwd(op)),
  verifyScopePassword: (scope, refId, password) => request.post('/bom-scope/scope-passwords/verify', { scope, scope_ref_id: refId, password }),
  getScopePasswordStatus: (scope, refId) => request.get('/bom-scope/scope-passwords/status', { params: { scope, scope_ref_id: refId } }),
  listBackups: (bomId, page?) => request.get(`/bom-scope/backups/${bomId}`, { params: { page: page?.page || 1, page_size: page?.pageSize || 20 } }),
  rollback: (operationId, scopePassword) => request.post(`/bom-scope/backups/rollback/${operationId}`, {}, { headers: { 'X-Scope-Password': scopePassword } }),
  listApprovals: (params?) => request.get('/bom-scope/approvals', { params }),
  submitApproval: (payload) => request.post('/bom-scope/approvals/submit', payload),
  approveRequest: (id, comment, scopePassword) => request.post(`/bom-scope/approvals/${id}/approve`, { comment }, { headers: { 'X-Scope-Password': scopePassword } }),
  rejectRequest: (id, comment) => request.post(`/bom-scope/approvals/${id}/reject`, { comment }),
}
```
（`withOpPwd` 从 bom-scope.ts 复用或提取到公共工具）

#### 步骤 6：P2.4 扩展 Pinia Store

**文件**：`frontend-vue/src/stores/bomStudio.ts`

State 新增：
```ts
sandboxSessionId: null as string | null,
sandboxStatus: 'idle' | 'editing' | 'committing' | 'discarded' | 'committed',
pendingApprovalCount: 0,
scopePasswordModal: { visible: false, scope: '', refId: '', action: '' as '' | 'commit' | 'rollback' | 'approve' },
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

#### 步骤 7：P2.5 Vue 组件迁移

**目录**：`frontend-vue/src/views/production/bom-studio/`（新建）

先读取 `bom-studio-v4/bom-studio-v4.html` 全文，按功能区域拆分为以下组件。所有组件通过 Pinia store 读写状态，不再用 postMessage。

**组件清单**：

| 文件 | 职责 | 关键实现 |
|------|------|---------|
| `index.vue` | 宿主布局 | CSS Grid 三列两行布局（见下），组合所有子组件 |
| `components/BomStudioToolbar.vue` | 顶部工具栏 | 项目选择器（NSelect）、BOM 层级切换、视图模式切换（relation/exploded/list）、保存/拆解/导出按钮、沙箱状态徽章 |
| `components/BomTreePopover.vue` | BOM 树浮层 | NPopover + NTree，三级 BOM 树选择（浮层不占布局，点击节点切换 currentBomId） |
| `components/BomSidebar.vue` | 左侧组件库 | 物料库列表、子系统列表、模板列表（NTabs 切换） |
| `components/BomPropertyPanel.vue` | 右侧属性面板 | 选中 BOMItem 的属性编辑表单（NForm），编辑走沙箱 API |
| `components/BomModals.vue` | 弹窗集合 | 拆解确认、跨项目提醒、操作密码输入、审核提交、作用域密码设置 |
| `components/ScopePasswordModal.vue` | 作用域密码设置 | 首次写操作时引导设置（P4.2） |
| `components/SandboxIndicator.vue` | 沙箱状态指示 | 工具栏右侧徽章 + 进入编辑/提交/丢弃按钮（P4.3） |
| `components/ApprovalQueue.vue` | 审核队列 | 侧边栏底部 tab，列出待审核（P4.4） |

**布局**（`index.vue`）：
```css
.bom-studio-grid {
  display: grid;
  grid-template-columns: 240px 1fr 320px;
  grid-template-rows: 56px 1fr;
  grid-template-areas: "toolbar toolbar toolbar" "sidebar canvas property";
  height: 100%;
  gap: 1px;
  background: var(--n-border-color);
}
@media (max-width: 1280px) { grid-template-columns: 200px 1fr 280px; }
@media (max-width: 1024px) {
  grid-template-columns: 1fr;
  grid-template-rows: 56px 1fr;
  grid-template-areas: "toolbar" "canvas";
  /* sidebar/property 改为抽屉（NDrawer） */
}
@media (max-width: 768px) {
  /* 工具栏折叠为汉堡菜单，画布全屏 */
}
```

**数据流**：
- 所有组件 `import { useBomStudioStore }` 读写状态
- 画布组件（BomCanvas）监听 `store.currentBomId` 变化加载 BOM 数据
- 属性面板编辑调用 `store.enterSandbox` → 沙箱 API
- 工具栏保存调用 `store.commitSandbox` → 弹作用域密码

#### 步骤 8：P2.6 移除 iframe

**文件①**：`frontend-vue/src/views/production/BomStudioView.vue`
- 读取当前文件，删除 `<iframe>` 标签及相关样式
- 替换为 `<BomStudio />` 组件引用（import from './bom-studio'）

**文件②**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`
- 删除 `<iframe>` 标签
- 替换为 `<BomStudio :embedded="true" />`

**文件③**：`frontend-vue/src/composables/useBomStudio.ts`
- 删除 `sendToFrame` / `handleMessage` / `iframeSrc` / `iframeKey` 等 postMessage 通信代码
- 保留项目树加载 / 拆解逻辑，改为调用 store actions（`store.switchProject` / `store.selectBOM` / `store.enterSandbox`）
- 过渡期：composable 调用 store actions，store 内部调 API（双写退役，composable 逐步变薄）

**文件④**：`bom-studio-v4/bom-studio-v4.html`
- 重命名为 `bom-studio-v4/bom-studio-v4.html.archived`（保留原始素材，符合"原始文档保留"约束）

---

### 阶段 P3：AntV G6 画布（关系图 + 拆解图）

#### 步骤 9：P3.1 关系图组件

**文件**：`frontend-vue/src/views/production/bom-studio/BomRelationGraph.vue`（新建）

- **数据源**：`store.projectBOMTree`（ProjectBOMTree 结构）
- **G6 v5 配置**：
  - `new Graph({ container, width, height, layouts: [{ type: 'dagre', rankdir: 'TB' }], node, edge })`
  - 节点：按 scope 区分颜色（project=蓝 #2563eb / batch=绿 #16a34a / product=橙 #ea580c），矩形圆角，显示 bom_no + version
  - 边：父子继承关系（实线箭头）
  - 交互：`on('node:click', e => store.selectBOM(e.id, scope))`；右键菜单（拆解/删除）
- **Props**：无（直接读 store）
- **响应式**：监听容器 resize，调用 `graph.resize(width, height)`
- **生命周期**：`onMounted` 初始化 graph，`onBeforeUnmount` 销毁 `graph.destroy()`
- **数据转换**：`projectBOMTree` → G6 nodes/edges 递归遍历函数

#### 步骤 10：P3.2 拆解图组件

**文件**：`frontend-vue/src/views/production/bom-studio/BomExplodedView.vue`（新建）

- **数据源**：当前 BOM 的 items（通过 `bomScopeAPI.getProjectBOM` 等加载，或沙箱数据）
- **G6 v5 配置**：
  - 布局：`compactBox`（紧凑树，从左到右 `LR`）
  - 节点：按 `item_type` 区分图标（product/component/part/semi-finished），大小按 `total_price`（unit_price * quantity）映射（min 24px / max 64px）
  - 边：父子包含关系（`parent_item_id` 层级）
  - 交互：点击选中 → 属性面板加载；双击展开/折叠子树；拖拽改变层级（更新 parent_item_id，走沙箱）
- **Props**：无（读 store.currentBomId 加载数据）
- **成本计算**：节点 tooltip 显示 `quantity * unit_price`（四舍五入两位）

#### 步骤 11：P3.3 画布视图切换

**文件**：`frontend-vue/src/views/production/bom-studio/BomCanvas.vue`（新建）

- **视图模式**（store.viewMode）：
  - `relation` → 渲染 `<BomRelationGraph />`
  - `exploded` → 渲染 `<BomExplodedView />`
  - `list` → 渲染 `<BomListView />`（复用现有 NDataTable 列表，从 bom-studio-v4.html 迁移）
- **切换控制**：BomStudioToolbar 的按钮组（NRadioGroup）
- **加载状态**：`store.loading` 时显示 NSpin
- **空状态**：无 currentBomId 时显示 NEmpty 提示选择 BOM

---

### 阶段 P4：Mock 清理 + 安全 UI + 验证

#### 步骤 12：P4.1 移除硬编码 Demo 数据

- **文件**：`bom-studio-v4/bom-studio-v4.html` L733 `BOM_DATA`
  - 已在 P2.6 归档为 `.archived`，BOM_DATA 随之移除
- **全局扫描**：Grep 搜索 `BOM_DATA` / `mockData` / `demoData` / `fakeData` / `testData`（排除 .test.ts / .spec.ts 测试文件），清理所有硬编码业务数据
- **数据库种子**：确认迁移 025 的模板种子数据（`bct-power-001` 等业务配置）保留，仅清理 demo 性质的 BOM 记录（如有）

#### 步骤 13：P4.2-P4.4 安全 UI 组件

**P4.2 ScopePasswordModal.vue**（P2.5 已建骨架，此处完善逻辑）：
- 触发：首次对某作用域执行写操作时，调 `getScopePasswordStatus` 返回 false → 弹窗
- 表单：scope（只读）、scope_ref_id（只读）、新密码、确认密码（NInput type=password）
- 提交：`bomSafetyApi.setScopePassword`，成功后关闭并继续原操作

**P4.3 SandboxIndicator.vue**（P2.5 已建骨架）：
- 显示：工具栏右侧 NTag 徽章（editing=橙 / committing=蓝 / discarded=灰 / committed=绿）
- 操作按钮：
  - 「进入编辑」→ `store.enterSandbox(currentBomId, scope)`（仅 idle 时可见）
  - 「提交」→ `store.requestScopePassword('commit')`（仅 editing 时可见）
  - 「丢弃」→ NPopconfirm 确认 → `store.discardSandbox()`
- 编辑期间：属性面板所有编辑自动走沙箱 API（store.sandboxStatus==='editing' 时）

**P4.4 ApprovalQueue.vue**（P2.5 已建骨架）：
- 位置：BomSidebar 底部 NTab
- 列表：`store.pendingApprovalCount` + 调 `listApprovals({ status: 'pending' })`
- 操作：批准（输入评论 + 作用域密码）→ `store.confirmScopePassword` 分发 approve；拒绝（输入原因）
- 权限：仅 `bom:approve` 权限用户可见批准/拒绝按钮（`v-permission` 指令）

#### 步骤 14：P4.5 端到端验证

1. **后端编译**：`cd backend-go && go build ./...` 无错误
2. **迁移执行**：`033_bom_safety_pipeline.sql` 在 MySQL 执行成功（7 张沙箱镜像表 + 4 张安全表）
3. **前端构建**：`cd frontend-vue && pnpm build` 无错误
4. **G6 集成**：关系图和拆解图在画布中渲染，节点可点击切换
5. **数据联动**：
   - 选择项目 → 关系图显示项目→批次→产品层级
   - 点击 BOM 节点 → 拆解图显示物料项树
   - 进入编辑 → 沙箱会话创建 → 修改物料项 → 提交（作用域密码）→ 主库更新
   - 删除 BOM → 审核提交 → 审核批准 → 主库删除 + 备份可回滚
   - 回滚操作 → 数据恢复
6. **Mock 清理**：全局 Grep 无残留 demo/mock 业务数据
7. **响应式**：桌面(≥1280) / 笔记本(1024-1279) / 平板(768-1023) / 手机(<768) 四档布局正常
8. **无 iframe**：Grep 搜索 BomStudioView/BomStudioEmbed 无 `<iframe`

---

## 三、文件变更清单

### 新建文件（16 个）
| 文件 | 阶段 |
|------|------|
| `backend-go/internal/api/handler/bom_safety_handler.go` | P1.8 |
| `frontend-vue/src/api/bom-safety.ts` | P2.3 |
| `frontend-vue/src/views/production/bom-studio/index.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/BomStudioToolbar.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/BomTreePopover.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/BomSidebar.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/BomPropertyPanel.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/BomModals.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/ScopePasswordModal.vue` | P2.5/P4.2 |
| `frontend-vue/src/views/production/bom-studio/components/SandboxIndicator.vue` | P2.5/P4.3 |
| `frontend-vue/src/views/production/bom-studio/components/ApprovalQueue.vue` | P2.5/P4.4 |
| `frontend-vue/src/views/production/bom-studio/BomCanvas.vue` | P3.3 |
| `frontend-vue/src/views/production/bom-studio/BomRelationGraph.vue` | P3.1 |
| `frontend-vue/src/views/production/bom-studio/BomExplodedView.vue` | P3.2 |
| `frontend-vue/src/views/production/bom-studio/BomListView.vue` | P3.3 |

### 修改文件（11 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `backend-go/internal/model/bom_safety.go` | P1收尾 | TableName→TargetTable |
| `backend-go/internal/model/bom_guard.go` | P1收尾 | TableName→TargetTable |
| `backend-go/internal/service/production/bom_backup_service.go` | P1收尾 | TableName→TargetTable (8处) |
| `backend-go/internal/service/production/bom_sandbox_service.go` | P1收尾 | BackupInput 字段名 |
| `backend-go/internal/service/bomguard/backup_service.go` | P1收尾 | snap.TableName→TargetTable |
| `backend-go/internal/service/bomguard/rollback_service.go` | P1收尾 | snap.TableName→TargetTable (5处) |
| `backend-go/internal/api/router/router.go` | P1.8 | 注册安全路由 |
| `frontend-vue/package.json` | P2.1 | 添加 @antv/g6 |
| `frontend-vue/src/api/bomV2.ts` | P2.2 | 修复 listProductBOMs 端点 |
| `frontend-vue/src/api/bom-scope.ts` | P2.2 | 修复 decompose API |
| `frontend-vue/src/stores/bomStudio.ts` | P2.4 | 扩展沙箱/安全状态 |
| `frontend-vue/src/views/production/BomStudioView.vue` | P2.6 | 移除 iframe |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | P2.6 | 移除 iframe |
| `frontend-vue/src/composables/useBomStudio.ts` | P2.6 | 移除 postMessage |

### 归档文件（1 个）
| 文件 | 操作 |
|------|------|
| `bom-studio-v4/bom-studio-v4.html` | 重命名为 `.archived` |

---

## 四、执行顺序与依赖

```
步骤1 (修复编译) ──┐
                   ├─→ 步骤2 (P1.8 Handler+路由) ──→ 后端就绪
                   │
步骤3 (G6安装) ────┤
步骤4 (API断层) ───┤
步骤5 (安全API) ───┼─→ 步骤6 (Store扩展) ──→ 步骤7 (Vue组件) ──→ 步骤8 (移除iframe)
                   │                                              │
                   │                                              ├─→ 步骤9 (关系图)
                   │                                              ├─→ 步骤10 (拆解图)
                   │                                              └─→ 步骤11 (画布切换)
                   │                                                        │
                   │                                                        ├─→ 步骤12 (Mock清理)
                   │                                                        ├─→ 步骤13 (安全UI)
                   │                                                        └─→ 步骤14 (验证)
```

**关键依赖**：
- 步骤1 必须先完成（阻塞编译）
- 步骤2 依赖步骤1（handler 需编译通过）
- 步骤7 依赖步骤3/4/5/6（组件需要 G6 + API + Store）
- 步骤8 依赖步骤7（移除 iframe 前组件必须就绪）
- 步骤9/10/11 依赖步骤8（画布组件在 iframe 移除后才能挂载）
- 步骤12/13/14 依赖步骤11

---

## 五、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | TableName 字段统一重命名为 TargetTable | 避免与 GORM TableName() 方法冲突，column:table_name 保持 DB 列名不变 |
| 2 | bom_guard.go 一并修复 | 虽是预存问题，但当前阻塞编译，必须修复 |
| 3 | BOMSafetyHandler 独立结构体 | 与 BOMGuardHandler 模式一致，职责单一 |
| 4 | 沙箱编辑路由放无密码组，commit/rollback 放敏感组 | 编辑走沙箱镜像表不碰主库；commit/rollback 写主库需密码 |
| 5 | decompose 复用 CreateBatchBOM/CreateProductBOM 端点 | 这两个 service 已处理 parent_bom_id 继承关系，避免重复 |
| 6 | bom-studio-v4.html 归档不删除 | 符合"原始文档保留"约束 |
| 7 | useBomStudio.ts 过渡期调 store actions | 渐进式迁移，降低风险，最终 composable 退役 |
| 8 | G6 v5 | 支持 DAG/树图/关系图，API 现代 |
| 9 | 画布三视图（relation/exploded/list） | 关系图看层级、拆解图看结构、列表视图兼容传统操作 |
| 10 | 响应式四档断点 | ≥1280 全布局 / 1024-1279 收缩侧栏 / 768-1023 抽屉 / <768 全屏 |
