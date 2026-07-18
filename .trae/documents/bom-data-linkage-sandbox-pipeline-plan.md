# BOM 数据联动 + 沙箱写回管线 + G6 画布 实施计划

> **目标**：打通项目数据与三级 BOM 数据联动；画布生成动态关系图与拆解图；移除所有 Demo/MOCK/硬编码数据；建立沙箱隔离 + 作用域密码 + 操作前备份 + 审核队列 + 回滚的分级写回管线。
>
> **硬约束**：禁止 iframe 布局；响应式 CSS Grid + Flexbox + Media Queries；除极高精度数据外所有小数四舍五入保留两位；BOM Studio 仅占右侧主内容区。

---

## 一、现状分析（10 个数据断层）

| # | 断层 | 位置 | 影响 |
|---|------|------|------|
| A | 迁移编号冲突 | `032_user_operation_password.sql` 与 `032_bom_safety_pipeline.sql` 同号 | 迁移执行顺序不确定 |
| B | 模型 tag 未修复 | `bom_v2.go` L32/33/43/46 (BOMChangeNotification)、L78/79 (BOMConfigRule)、L97/108 (BOMBatchOperation) 仍 varchar(20) | UUID 36 字符写入 1406 错误 |
| C | 安全模型缺失 | 无 `bom_safety.go` | 沙箱/密码/备份/审核无 Go 模型 |
| D | AutoMigrate 未注册 | `main.go` L64-78 无安全模型 | 开发环境表不自动创建 |
| E | 密码仅用户级 | `operation_password.go` 只校验 `User.OperationPasswordHash` | 未支持按 BOM 作用域设置密码 |
| F | API 调错端点 | `bomV2.ts` L141-143 `listProductBOMs` 调 `/bom-scope/batch/0` 返回 null | 产品级 BOM 列表永远空 |
| G | 拆解 API 死代码 | `bom-scope.ts` L126-138 `decomposeToBatch/Product` 把 batch_id 当 child_bom_id | 拆解操作参数错乱 |
| H | iframe 违规 | `BomStudioView.vue` L165、`BomStudioEmbed.vue` L75 加载 `bom-studio-v4.html` | 违反硬约束 |
| I | 硬编码 Demo 数据 | `bom-studio-v4.html` L733 `BOM_DATA`（摄像头 BOM） | 数据混淆 |
| J | G6 未安装 | `package.json` 无 `@antv/g6` | 无法生成关系图/拆解图 |

---

## 二、实施阶段

### P1：后端安全管线（沙箱 + 作用域密码 + 备份 + 审核）

#### P1.1 修复迁移编号冲突
- **文件**：`backend-go/database/migrations/032_bom_safety_pipeline.sql` → 重命名为 `033_bom_safety_pipeline.sql`
- **理由**：`032_user_operation_password.sql` 先存在（用户操作密码是基础层），沙箱管线依赖用户体系，应排在 033
- **操作**：删除 032_bom_safety_pipeline.sql，新建 033_bom_safety_pipeline.sql（内容不变，仅改文件名和头部注释编号）

#### P1.2 补全模型 tag（varchar(20) → varchar(36)）
- **文件**：`backend-go/internal/model/bom_v2.go`
- **修改**：
  - `BOMChangeNotification`：L32 `id`、L33 `bom_id`、L43 `acknowledged_by`、L46 `changed_by` → `varchar(36)`
  - `BOMConfigRule`：L78 `id`、L79 `template_id` → `varchar(36)`
  - `BOMBatchOperation`：L97 `id`、L108 `created_by` → `varchar(36)`

#### P1.3 创建安全模型 `bom_safety.go`
- **文件**：`backend-go/internal/model/bom_safety.go`（新建）
- **定义 6 个模型**（对应迁移 033 的表）：
  1. `BOMSandboxSession` → `bom_sandbox_sessions`（会话生命周期：active/committed/discarded/expired）
  2. `BOMSandboxBOM` → `bom_sandbox_boms`（嵌入 `BOM` 字段 + SessionID/SourceRowID/Operation）
  3. `BOMSandboxBOMItem` → `bom_sandbox_bom_items`（嵌入 `BOMItem` 字段 + SessionID/SourceRowID/Operation）
  4. `BOMScopePassword` → `bom_scope_passwords`（scope + scope_ref_id + password_hash）
  5. `BOMOperationBackup` → `bom_operation_backups`（operation_id 分组 + snapshot_json）
  6. `BOMApprovalRequest` → `bom_approval_requests`（高危操作审核队列）
- **沙箱镜像模型用 struct embedding**：
  ```go
  type BOMSandboxBOM struct {
      BOM              // 嵌入主表所有字段
      SessionID   string `gorm:"type:varchar(36);not null;index" json:"session_id"`
      SourceRowID *string `gorm:"type:varchar(36)" json:"source_row_id,omitempty"`
      Operation   string `gorm:"size:20;not null;default:upsert" json:"operation"`
  }
  func (BOMSandboxBOM) TableName() string { return "bom_sandbox_boms" }
  ```
- 同理定义 `BOMSandboxBOMItem`（嵌入 `BOMItem`）
- **注意**：GORM embedding 会展开字段但 TableName 覆盖表名，需测试 AutoMigrate 不与主表冲突

#### P1.4 注册 AutoMigrate
- **文件**：`backend-go/cmd/server/main.go` L78 后追加：
  ```go
  &model.BOMSandboxSession{},
  &model.BOMSandboxBOM{},
  &model.BOMSandboxBOMItem{},
  &model.BOMScopePassword{},
  &model.BOMOperationBackup{},
  &model.BOMApprovalRequest{},
  ```

#### P1.5 创建 4 个安全服务
- **目录**：`backend-go/internal/service/production/`

**① `bom_scope_password_service.go`**
- `SetScopePassword(scope, scopeRefID, password, userID)` — bcrypt 哈希存储
- `VerifyScopePassword(scope, scopeRefID, password)` — 校验
- `HasScopePassword(scope, scopeRefID)` — 是否已设置
- 缓存命中结果 5min（Redis，key: `bom_scope_pwd:{scope}:{refId}`）

**② `bom_sandbox_service.go`**
- `CreateSession(bomID, scope, userID)` — 克隆主库 BOM+Items+Subsystems+Relations 到沙箱镜像表，记录 source_lock_version
- `GetSandboxData(sessionID)` — 读沙箱数据（编辑期间所有读操作走沙箱）
- `UpdateSandboxItem(sessionID, itemID, patch)` — 写沙箱镜像表，标记 operation=upsert
- `DeleteSandboxItem(sessionID, itemID)` — 标记 operation=delete（软删）
- `CommitSession(sessionID, userID, scopePassword)` — ①校验作用域密码 ②乐观锁校验 lock_version ③操作前备份 ④promote 沙箱→主库 ⑤写审计日志 ⑥标记 session=committed
- `DiscardSession(sessionID)` — 标记 session=discarded，沙箱数据保留 24h 后清理
- `ExpireSessions()` — 定时任务清理过期 session（expires_at < now）

**③ `bom_backup_service.go`**
- `CreateBackup(operationID, bomID, scope, opType, tableName, rowID, action, snapshot)` — 操作前快照
- `Rollback(operationID, userID)` — 按 operation_id 反向恢复（insert→delete, update→还原, delete→还原）
- `ListBackups(bomID)` — 查询历史备份
- 备份状态机：active → consumed（正常提交后）/ rolled_back（回滚后）

**④ `bom_approval_service.go`**
- `SubmitApproval(opType, scope, targetBomID, sandboxSessionID, payload, requesterID)` — 提交审核
- `Approve(requestID, approverID, comment)` — 批准后触发 CommitSession
- `Reject(requestID, approverID, comment)` — 拒绝，session 保留待修改
- `ListPendingApprovals(scope)` — 审核队列
- 高危操作清单：delete_bom / delete_items / version_rollback / audit_restore / decompose / apply_template

#### P1.6 扩展 Service 结构体
- **文件**：`backend-go/internal/service/production/service.go` L45-55
- **新增字段**：
  ```go
  type Service struct {
      // ... 现有字段 ...
      sandbox       *BOMSandboxService
      backup        *BOMBackupService
      approvalQueue *BOMApprovalService
      scopePassword *BOMScopePasswordService
  }
  ```
- **修改 `NewService`**：注入 4 个新服务
- **新增委托方法**：`GetSandbox()` / `GetBackup()` / `GetApprovalQueue()` / `GetScopePassword()`

#### P1.7 升级密码中间件支持作用域密码
- **文件**：`backend-go/internal/api/middleware/operation_password.go`
- **当前**：仅校验 `User.OperationPasswordHash`（用户级）
- **升级为双层校验**：
  1. **第一层（用户级）**：`X-Operation-Password` 头 → 校验 `User.OperationPasswordHash`（确认操作者身份）
  2. **第二层（作用域级）**：`X-Scope-Password` 头 → 从路由参数推断 scope（project/batch/product）和 scope_ref_id → 校验 `bom_scope_passwords`
- **兼容**：若 `bom_scope_passwords` 表中该作用域未设置密码，跳过第二层（向后兼容）
- **新增辅助**：`inferScopeFromPath(c *gin.Context) (scope, refID string)` — 从 `/bom-scope/project/:projectId` 等路径推断

#### P1.8 创建安全 Handler + 注册路由
- **文件**：`backend-go/internal/api/handler/bom_safety_handler.go`（新建）
- **Handler 方法**：
  - `CreateSandboxSession` / `GetSandboxData` / `UpdateSandboxItem` / `DeleteSandboxItem`
  - `CommitSandbox` / `DiscardSandbox`
  - `SetScopePassword` / `VerifyScopePassword`
  - `ListBackups` / `RollbackOperation`
  - `SubmitApproval` / `ApproveRequest` / `RejectRequest` / `ListApprovals`
- **路由注册**：`backend-go/internal/api/router/router.go` 在 `bomScope` 组内新增：
  ```
  // 沙箱会话（编辑期间读写，不需作用域密码；commit 时需密码）
  GET    /sandbox/session/:bomId          → CreateSandboxSession
  GET    /sandbox/:sessionId              → GetSandboxData
  PUT    /sandbox/:sessionId/items/:itemId → UpdateSandboxItem
  DELETE /sandbox/:sessionId/items/:itemId → DeleteSandboxItem
  POST   /sandbox/:sessionId/commit       → CommitSandbox  [需作用域密码]
  POST   /sandbox/:sessionId/discard      → DiscardSandbox

  // 作用域密码管理
  POST   /scope-passwords                 → SetScopePassword  [需用户级操作密码]
  POST   /scope-passwords/verify          → VerifyScopePassword

  // 操作前备份 + 回滚
  GET    /backups/:bomId                  → ListBackups
  POST   /backups/rollback/:operationId   → RollbackOperation  [需作用域密码]

  // 审核队列
  GET    /approvals                        → ListApprovals
  POST   /approvals/submit                 → SubmitApproval
  POST   /approvals/:id/approve            → ApproveRequest  [需审核权限]
  POST   /approvals/:id/reject             → RejectRequest
  ```
- **注意**：`commit` / `rollback` / `submit` 路由加入 `sensitive` 子组（已有 RequireOperationPassword）

---

### P2：前端 iframe 移除 + Vue 组件迁移

#### P2.1 安装 AntV G6
- **文件**：`frontend-vue/package.json`
- **命令**：`pnpm add @antv/g6@^5`（G6 v5 支持 DAG/树图/关系图）
- **验证**：`import G6 from '@antv/g6'` 无报错

#### P2.2 修复 API 数据断层
- **文件①**：`frontend-vue/src/api/bomV2.ts` L141-143
  - **修复**：`listProductBOMs` 改调正确端点 `/bom-scope/product/${productId}`
  ```ts
  export function listProductBOMs(productId: string) {
    return request.get<unknown, { data: BOMLevelBOM[] }>(`/bom-scope/product/${productId}`)
  }
  ```
- **文件②**：`frontend-vue/src/api/bom-scope.ts` L126-138
  - **修复**：`decomposeToBatch` / `decomposeToProduct` 改用正确的拆解 API（而非复用 /inherit）
  - 新增端点：`POST /bom-scope/project/:projectId/decompose` 和 `POST /bom-scope/batch/:batchId/decompose`
  - 前端 API：
  ```ts
  decomposeToBatch: (data) => request.post(`/bom-scope/project/${data.project_bom_id}/decompose`, data),
  decomposeToProduct: (data) => request.post(`/bom-scope/batch/${data.batch_bom_id}/decompose`, data),
  ```
  - **后端配套**：在 `bom_scope_handler.go` 新增 `DecomposeProjectBOM` / `DecomposeBatchBOM` handler，调用现有 `createBatchBOM` / `createProductBOM` 流（`useBomStudio.ts` L395-434 已有正确逻辑参考）

#### P2.3 新增沙箱/安全 API 客户端
- **文件**：`frontend-vue/src/api/bom-safety.ts`（新建）
  ```ts
  export const bomSafetyApi = {
    createSandbox: (bomId) => request.post(`/bom-scope/sandbox/session/${bomId}`),
    getSandbox: (sessionId) => request.get(`/bom-scope/sandbox/${sessionId}`),
    updateSandboxItem: (sessionId, itemId, patch) => request.put(`/bom-scope/sandbox/${sessionId}/items/${itemId}`, patch),
    deleteSandboxItem: (sessionId, itemId) => request.delete(`/bom-scope/sandbox/${sessionId}/items/${itemId}`),
    commitSandbox: (sessionId, scopePassword) => request.post(`/bom-scope/sandbox/${sessionId}/commit`, {}, { headers: { 'X-Scope-Password': scopePassword } }),
    discardSandbox: (sessionId) => request.post(`/bom-scope/sandbox/${sessionId}/discard`),
    setScopePassword: (scope, refId, password) => request.post('/bom-scope/scope-passwords', { scope, scope_ref_id: refId, password }),
    listBackups: (bomId) => request.get(`/bom-scope/backups/${bomId}`),
    rollback: (operationId, scopePassword) => request.post(`/bom-scope/backups/rollback/${operationId}`, {}, { headers: { 'X-Scope-Password': scopePassword } }),
    listApprovals: () => request.get('/bom-scope/approvals'),
    submitApproval: (payload) => request.post('/bom-scope/approvals/submit', payload),
    approveRequest: (id, comment) => request.post(`/bom-scope/approvals/${id}/approve`, { comment }),
    rejectRequest: (id, comment) => request.post(`/bom-scope/approvals/${id}/reject`, { comment }),
  }
  ```

#### P2.4 扩展 Pinia Store
- **文件**：`frontend-vue/src/stores/bomStudio.ts`
- **新增 state**：
  ```ts
  sandboxSessionId: null as string | null,
  sandboxStatus: 'idle' | 'editing' | 'committing' | 'discarded',
  pendingApprovalCount: 0,
  scopePasswordModal: { visible: false, scope: '', refId: '', action: '' },
  ```
- **新增 actions**：`enterSandbox(bomId)` / `commitSandbox(password)` / `discardSandbox()` / `requestScopePassword(action)` / `clearScopePassword()`
- **过渡期策略**：与 `useBomStudio.ts` 双写（composable 状态 + store 状态同步），最终 composable 退役

#### P2.5 Vue 组件迁移（替代 bom-studio-v4.html）
- **目录**：`frontend-vue/src/views/production/bom-studio/`（新建）
- **组件清单**（按 bom-studio-v4.html 功能拆分）：
  | 组件 | 对应 HTML 区域 | 职责 |
  |------|---------------|------|
  | `BomStudioToolbar.vue` | 顶部工具栏 | 项目选择器、BOM 层级切换、保存/拆解/导出按钮 |
  | `BomTreePopover.vue` | BOM 树弹出层 | 三级 BOM 树选择（浮层，不占布局） |
  | `BomCanvas.vue` | 中央画布 | G6 关系图/拆解图容器（P3 实现） |
  | `BomSidebar.vue` | 左侧组件库 | 物料库、子系统、模板 |
  | `BomPropertyPanel.vue` | 右侧属性面板 | 选中项的属性编辑 |
  | `BomModals.vue` | 弹窗集合 | 拆解确认、跨项目提醒、操作密码输入、审核提交 |
  | `index.vue` | 宿主 | CSS Grid 布局组合上述组件 |
- **布局**（`index.vue`）：
  ```css
  .bom-studio-grid {
    display: grid;
    grid-template-columns: 240px 1fr 320px;
    grid-template-rows: 56px 1fr;
    grid-template-areas: "toolbar toolbar toolbar" "sidebar canvas property";
    height: 100%;
  }
  @media (max-width: 1280px) { grid-template-columns: 200px 1fr 280px; }
  @media (max-width: 1024px) { /* 抽屉/标签切换 */ }
  ```
- **数据流**：所有组件通过 Pinia store 读写状态，不再用 postMessage

#### P2.6 移除 iframe
- **文件①**：`frontend-vue/src/views/production/BomStudioView.vue`
  - 删除 L165-167 的 `<iframe>` 标签
  - 替换为 `<BomStudio />` 组件引用
- **文件②**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`
  - 删除 L75-77 的 `<iframe>` 标签
  - 替换为 `<BomStudio :embedded="true" />`
- **文件③**：`frontend-vue/src/composables/useBomStudio.ts`
  - 删除 `sendToFrame` / `handleMessage` / `iframeSrc` 等 postMessage 通信代码
  - 保留项目树加载 / 拆解逻辑（改为调用 store actions）
- **归档**：`bom-studio-v4/bom-studio-v4.html` 重命名为 `bom-studio-v4/bom-studio-v4.html.archived`（不删除，保留原始素材）

---

### P3：AntV G6 画布（关系图 + 拆解图）

#### P3.1 关系图组件（项目→批次→产品 层级关系）
- **文件**：`frontend-vue/src/views/production/bom-studio/BomRelationGraph.vue`（新建）
- **数据源**：`GET /bom-scope/project/:projectId/tree` 返回的 `ProjectBOMTree`
- **G6 配置**：
  - 布局：`dagre`（有向无环图，从上到下）
  - 节点类型：按 scope 区分（project=矩形蓝 / batch=矩形绿 / product=矩形橙）
  - 边类型：继承关系（实线）/ 组装关系（虚线）
  - 交互：点击节点 → 切换当前 BOM；右键 → 拆解/删除菜单
- **Props**：`tree: ProjectBOMTree`、`onSelectBOM: (bomId) => void`

#### P3.2 拆解图组件（BOM 树形结构）
- **文件**：`frontend-vue/src/views/production/bom-studio/BomExplodedView.vue`（新建）
- **数据源**：当前选中 BOM 的 `items` 树（含 `parent_item_id` 层级）
- **G6 配置**：
  - 布局：`compactBox`（紧凑树布局，从左到右）
  - 节点：按 `item_type` 区分图标（product/component/part/semi）
  - 节点大小：按 `total_price` 映射（成本高的节点更大）
  - 边：父子包含关系
  - 交互：拖拽编辑层级、点击编辑属性、双击展开/折叠
- **Props**：`bomId: string`、`items: BOMItem[]`

#### P3.3 画布视图切换
- **文件**：`frontend-vue/src/views/production/bom-studio/BomCanvas.vue`
- **视图模式**：`relation`（关系图）/ `exploded`（拆解图）/ `list`（列表视图）
- **工具栏切换**：在 `BomStudioToolbar.vue` 增加视图切换按钮组
- **状态**：`store.canvasView: 'relation' | 'exploded' | 'list'`

---

### P4：Mock 清理 + 安全 UI + 验证

#### P4.1 移除硬编码 Demo 数据
- **文件**：`bom-studio-v4/bom-studio-v4.html` L733 `BOM_DATA`
  - 整个文件已归档为 `.archived`（P2.6），BOM_DATA 随之移除
  - 确认无其他文件引用 BOM_DATA（Grep 全局搜索）
- **全局扫描**：搜索 `mock` / `demo` / `fakeData` / `testData` / `BOM_DATA` 关键词，清理所有硬编码测试数据
- **数据库规范**：确认数据库中无 demo 种子数据（迁移 025 的 `bct-power-001` 等模板种子数据保留，属于业务配置非 demo）

#### P4.2 作用域密码设置 UI
- **文件**：`frontend-vue/src/views/production/bom-studio/components/ScopePasswordModal.vue`（新建）
- **触发**：用户首次对某作用域执行写操作时，若 `HasScopePassword` 返回 false，弹窗引导设置
- **表单**：scope（只读）、scope_ref_id（只读）、新密码、确认密码
- **提交**：调用 `bomSafetyApi.setScopePassword`

#### P4.3 沙箱会话 UI
- **文件**：`frontend-vue/src/views/production/bom-studio/components/SandboxIndicator.vue`（新建）
- **显示**：顶部工具栏右侧显示沙箱状态徽章（编辑中/提交中/已丢弃）
- **操作**：
  - 「进入编辑」→ `enterSandbox(bomId)` 创建沙箱会话
  - 「提交」→ 弹出作用域密码输入框 → `commitSandbox(password)`
  - 「丢弃」→ 确认对话框 → `discardSandbox()`
- **编辑期间**：所有 BOM 项编辑操作走沙箱 API（不直接写主库）

#### P4.4 审核队列 UI
- **文件**：`frontend-vue/src/views/production/bom-studio/components/ApprovalQueue.vue`（新建）
- **显示**：侧边栏底部 tab，列出待审核操作
- **操作**：批准（输入评论）→ 触发 CommitSandbox；拒绝（输入原因）→ session 保留
- **权限**：仅审核权限用户可见批准/拒绝按钮

#### P4.5 端到端验证
- **后端编译**：`cd backend-go && go build ./...` 无错误
- **迁移执行**：`033_bom_safety_pipeline.sql` 在 MySQL 执行成功
- **前端构建**：`cd frontend-vue && pnpm build` 无错误
- **功能验证**：
  1. 选择项目 → 加载项目级 BOM 树（关系图显示）
  2. 点击 BOM 节点 → 切换到拆解图（显示物料项树）
  3. 进入编辑 → 沙箱会话创建 → 修改物料项 → 提交（输入作用域密码）→ 主库更新
  4. 删除 BOM → 弹出审核提交 → 审核批准 → 主库删除 + 备份可回滚
  5. 回滚操作 → 数据恢复到操作前状态
- **响应式验证**：桌面/笔记本/平板/手机四档断点下布局正常

---

## 三、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | 迁移编号：`032_user_operation_password` 保留，`032_bom_safety_pipeline` → `033` | 用户密码是基础层，沙箱管线依赖用户体系 |
| 2 | 密码双层校验：用户级（身份）+ 作用域级（授权） | 用户补充要求"逐层校验BOM各级密码和权限" |
| 3 | 沙箱用 `CREATE TABLE LIKE` 镜像表 + session_id 作用域 | 保证 schema 一致性，promote 时字段一一映射 |
| 4 | 沙箱镜像模型用 Go struct embedding | 复用主表字段定义，避免重复维护 |
| 5 | 编辑期间读操作走沙箱，写操作走沙箱镜像表 | 与主数据完全隔离 |
| 6 | commit 时乐观锁校验 lock_version | 防止并发编辑冲突 |
| 7 | 高危操作（删除/回滚/拆解）提交审核 | 用户明确要求"高危操作必须提交报审核通过后方可写入主数据" |
| 8 | 操作前自动备份（bom_operation_backups） | 用户明确要求"编辑、删除、修改、写回数据引发的其他数据变更前必须做完整的数据备份" |
| 9 | 回滚按 operation_id 分组恢复 | 一次逻辑操作可能影响多行，需原子回滚 |
| 10 | bom-studio-v4.html 归档不删除 | 保留原始素材，符合"原始文档和材料必须保留"约束 |
| 11 | 过渡期 useBomStudio.ts 与 Pinia store 双写 | 渐进式迁移，降低风险 |
| 12 | @antv/g6 v5 | 支持 DAG/树图/关系图，API 更现代 |

---

## 四、文件变更清单

### 新建文件（14 个）
| 文件 | 阶段 |
|------|------|
| `backend-go/database/migrations/033_bom_safety_pipeline.sql` | P1.1 |
| `backend-go/internal/model/bom_safety.go` | P1.3 |
| `backend-go/internal/service/production/bom_scope_password_service.go` | P1.5 |
| `backend-go/internal/service/production/bom_sandbox_service.go` | P1.5 |
| `backend-go/internal/service/production/bom_backup_service.go` | P1.5 |
| `backend-go/internal/service/production/bom_approval_service.go` | P1.5 |
| `backend-go/internal/api/handler/bom_safety_handler.go` | P1.8 |
| `frontend-vue/src/api/bom-safety.ts` | P2.3 |
| `frontend-vue/src/views/production/bom-studio/index.vue` | P2.5 |
| `frontend-vue/src/views/production/bom-studio/components/*.vue`（7 个组件） | P2.5 |
| `frontend-vue/src/views/production/bom-studio/BomRelationGraph.vue` | P3.1 |
| `frontend-vue/src/views/production/bom-studio/BomExplodedView.vue` | P3.2 |
| `frontend-vue/src/views/production/bom-studio/components/ScopePasswordModal.vue` | P4.2 |
| `frontend-vue/src/views/production/bom-studio/components/SandboxIndicator.vue` | P4.3 |
| `frontend-vue/src/views/production/bom-studio/components/ApprovalQueue.vue` | P4.4 |

### 修改文件（12 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `backend-go/internal/model/bom_v2.go` | P1.2 | 3 个模型 tag varchar(20)→varchar(36) |
| `backend-go/cmd/server/main.go` | P1.4 | AutoMigrate 注册 6 个安全模型 |
| `backend-go/internal/service/production/service.go` | P1.6 | Service 结构体扩展 4 个字段 |
| `backend-go/internal/api/middleware/operation_password.go` | P1.7 | 双层密码校验 |
| `backend-go/internal/api/router/router.go` | P1.8 | 注册安全路由 |
| `backend-go/internal/api/handler/bom_scope_handler.go` | P2.2 | 新增 Decompose handler |
| `frontend-vue/package.json` | P2.1 | 添加 @antv/g6 依赖 |
| `frontend-vue/src/api/bomV2.ts` | P2.2 | 修复 listProductBOMs 端点 |
| `frontend-vue/src/api/bom-scope.ts` | P2.2 | 修复 decompose API |
| `frontend-vue/src/stores/bomStudio.ts` | P2.4 | 扩展沙箱/安全状态 |
| `frontend-vue/src/views/production/BomStudioView.vue` | P2.6 | 移除 iframe，引用 Vue 组件 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | P2.6 | 移除 iframe，引用 Vue 组件 |
| `frontend-vue/src/composables/useBomStudio.ts` | P2.6 | 移除 postMessage，改用 store |

### 删除/归档文件（1 个）
| 文件 | 操作 |
|------|------|
| `backend-go/database/migrations/032_bom_safety_pipeline.sql` | 删除（重编号为 033） |
| `bom-studio-v4/bom-studio-v4.html` | 重命名为 `.archived` |

---

## 五、验证步骤

1. **后端编译**：`go build ./...` 通过
2. **迁移执行**：`033_bom_safety_pipeline.sql` 在 MySQL 无报错
3. **前端构建**：`pnpm build` 通过
4. **G6 集成**：关系图和拆解图在画布中正常渲染
5. **数据联动**：选择项目 → BOM 树加载 → 拆解图显示 → 编辑提交 → 主库更新
6. **安全管线**：无密码写入被拒、沙箱隔离生效、备份可回滚、审核流程闭环
7. **响应式**：四档断点布局正常，无 iframe
8. **Mock 清理**：全局搜索无残留 demo/mock 数据
