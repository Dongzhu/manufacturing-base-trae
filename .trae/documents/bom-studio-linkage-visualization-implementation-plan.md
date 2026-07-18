# BOM Studio 数据打通 + 关系图 / 拆解图 + 安全链路 — 实施计划

> 本计划是 `.trae/documents/bom-studio-linkage-sandbox-pipeline-plan.md` 的精简执行版，按用户最新确认的优先级：**可视化优先 + 整文件重写为薄壳代理**。
>
> **核心目标**（按用户原话）：
> 1. 打通项目数据 ↔ 三级 BOM 数据的实时同步与双向交互；
> 2. 在 Vue 端**独立画布**生成动态关系图（项目→批次→产品）与 3D 拆解图；
> 3. 彻底移除 `bom-studio-v4.html` 中所有 demo / mock / 硬编码数据；
> 4. 编辑 / 删除 / 写回主库前走：草稿 → 备份 → 沙箱 → 二级密码 → 多级审批 → 写回 → 可回滚的完整安全链路；
> 5. 数据库完全无数据时提供「一键导入示例数据」入口。

---

## 一、设计决策确认

| 决策项 | 用户确认结果 |
|---|---|
| 实施顺序 | **可视化优先**：先打通数据 + 关系图 / 拆解图；安全链路作为后续增量 |
| bom-studio-v4.html 处理 | **整文件重写为薄壳代理**：废弃其内嵌画布与 3D 逻辑，全部由 Vue 端独立画布接管 |
| 二级密码 | **每次写主库前都必输**，不存 token，bcrypt 校验 |
| 沙箱隔离 | 同 MySQL 独立 schema `mfg_test_staging`，表名加 `_shadow` 后缀 |
| 审批流程 | **3 级审批**：提交人 → 部门负责人 → 安全审计员；任一拒绝即终止 |
| 备份存储 | DB JSON 快照表 + 文件系统 JSON 双写 |
| 关系图位置 | **Vue 端独立画布**（不放在 iframe） |
| 空状态 | 空状态 + 「🚀 一键导入示例数据」按钮（仅在显式点击时执行） |

---

## 二、关键文件清单（按本次会话实施范围）

### A. 数据打通（前置依赖，必须先完成）

| 路径 | 操作 | 说明 |
|---|---|---|
| `backend-go/internal/model/bom_relations.go` | 读取 + 微调 | 增加 `BOMRelationship` / `ExplodedPart` 关联结构（若缺则新增） |
| `backend-go/internal/api/handler/bom_visual_handler.go` | **新增** | 关系图 / 拆解图 / 一键导入端点 |
| `backend-go/internal/api/handler/bom_seed_handler.go` | **新增** | 种子数据导入端点（独立 handler） |
| `backend-go/internal/service/bom_visual/canvas_graph.go` | **新增** | 关系图布局算法（项目→批次→产品 / BOM 子系统） |
| `backend-go/internal/service/bom_visual/exploded_parts.go` | **新增** | 拆解图几何推导（优先 `bom_items.model_3d`，否则按 `item_type`） |
| `backend-go/internal/service/bom_visual/seed_data.go` | **新增** | 一键导入种子数据（仅在主库 BOM=0 时允许） |
| `backend-go/internal/api/router/router.go` | 修改 | 注册 `/bom-scope/projects/:id/relationship-graph` `/bom-scope/canvas-graph/:bomId` `/bom-scope/exploded-parts/:bomId` `/bom-scope/seed-demo-data` |

### B. Vue 端独立画布（核心可见交付）

| 路径 | 操作 | 说明 |
|---|---|---|
| `frontend-vue/src/api/bom-visual.ts` | **新增** | `getProjectRelationshipGraph` / `getCanvasGraph` / `getExplodedParts` / `seedDemoData` |
| `frontend-vue/src/components/bom/BomRelationshipGraph.vue` | **新增** | 项目级 + BOM 级两种模式；项目级（项目→批次→产品），BOM 级（子系统→物料）。SVG 自绘（不引 D3）。点击节点触发 `selectBOM` |
| `frontend-vue/src/components/bom/BomExplodedView3D.vue` | **新增** | three.js 渲染部件，OrbitControls 旋转，拆解滑块控制位置，优先读 `model_3d` JSON |
| `frontend-vue/src/components/bom/EmptyStateWithSeed.vue` | **新增** | 「📦 数据库暂无数据」+「🚀 一键导入示例数据」按钮 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | 修改 | 当 store.viewMode 切换到 graph / explode 时渲染独立 Vue 画布，不再走 iframe |
| `frontend-vue/src/views/production/BomStudioView.vue` | 修改 | 顶部 toolbar 加「🎨 关系图 / 💥 拆解图」切换；空状态接入 `<EmptyStateWithSeed>` |
| `frontend-vue/src/stores/bomStudio.ts` | 修改 | 新增 `viewMode` 状态已存在（`tree/canvas2d/relation/decompose/view3d`），增加 `relation-graph/explode-3d` 命名 |

### C. 安全链路（第二轮增量，可拆分会话）

| 路径 | 操作 | 说明 |
|---|---|---|
| `backend-go/database/migrations/000060_bom_change_request_approval.up.sql` | **新增** | 已有 `032_bom_safety_pipeline.sql` 已含沙箱/密码/备份/审核表；本迁移仅做幂等补强（如索引） |
| `backend-go/database/migrations/000061_mfg_test_staging_schema.up.sql` | **新增** | 创建 `mfg_test_staging` schema 与 `_shadow` 表 |
| `backend-go/internal/model/bom_safety.go` | **新增** | `BOMChangeRequest` / `BOMChangeApprovalStep` 增强结构体 |
| `backend-go/internal/service/bom_safety/sandbox.go` | **新增** | 沙箱会话管理 + 跨表一致性校验 |
| `backend-go/internal/service/bom_safety/backup.go` | **新增** | 操作前快照（DB JSON + 文件 JSON） |
| `backend-go/internal/service/bom_safety/approval.go` | **新增** | 3 级审批工作流 |
| `backend-go/internal/service/bom_safety/rollback.go` | **新增** | 快照恢复 |
| `backend-go/internal/api/handler/bom_safety_handler.go` | **新增** | 草稿 / 备份 / 沙箱 / 审批 / 回滚端点 |
| `backend-go/internal/api/middleware/operation_password.go` | 确认 | `RequireOperationPassword` 已存在，确认在敏感子组挂载 |
| `frontend-vue/src/api/bom-safety.ts` | **新增** | 安全链路 API 客户端 |
| `frontend-vue/src/stores/bomDraft.ts` | **新增** | Pinia 草稿（in-memory diff + localStorage 持久化） |
| `frontend-vue/src/stores/bomSafety.ts` | **新增** | Pinia：审批 / 备份 / 回滚状态 |
| `frontend-vue/src/components/bom/SecondaryPasswordDialog.vue` | **新增** | naive-ui NModal 密码弹窗 |
| `frontend-vue/src/components/bom/ApprovalChainDialog.vue` | **新增** | 3 级审批进度展示 |
| `frontend-vue/src/components/bom/SandboxPreviewDialog.vue` | **新增** | 沙箱预览 / 确认 / 提交 |
| `frontend-vue/src/composables/useBomStudio.ts` | 修改 | 接入草稿 + 安全链路（每个写操作走「草稿 → 提交 → 沙箱 → 审批 → 写回」） |

### D. iframe 薄壳代理

| 路径 | 操作 | 说明 |
|---|---|---|
| `bom-studio-v4/bom-studio-v4.html` | **整文件重写** | 退化为 `<iframe>` 内容：仅保留 BOM 树编辑能力（拖拽 / 新增 / 修改 / 删除物料），**不再内嵌 BOM_DATA / 3D 几何 / 2D 画布**；保存走 `bom-studio:submit-draft` 协议把 diff 推给 Vue，由 Vue 端走安全链路 |
| `bom-studio-v4/CHANGELOG.md` | 修改 | 记录 v4.5 破坏性变更：iframe 不再自含数据 |

---

## 三、实施阶段（按用户优先级）

### 阶段 1 — 数据打通 + 关系图 + 拆解图（核心可见交付）

**目标**：让项目数据 ↔ 三级 BOM 数据完全从 DB 读写；Vue 端独立画布生成动态关系图与 3D 拆解图。

**后端**（P1.1）：
1. 新建 `backend-go/internal/service/bom_visual/canvas_graph.go`：
   ```go
   type GraphNode struct {
       ID, Code, Name, Level string
       X, Y, W, H            float64
       Color                 string
       ItemCount             int
       BOMID                 string
   }
   type GraphEdge struct { From, To string }
   type ProjectGraph struct { Nodes []GraphNode; Edges []GraphEdge }
   ```
   - `BuildProjectGraph(projectID) ProjectGraph`：读 `boms` 表，按 scope 排三层（project→batch→product），用 `BomScopeAPI.GetProjectBOMsTree` 取数据；
   - `BuildBOMGraph(bomID) ProjectGraph`：读 `bom_subsystems` + `bom_items`，用 BFS 平铺布局 `cols=ceil(sqrt(N*1.3))`；
   - 节点颜色：project=`#4f8cff` 蓝、batch=`#48bb78` 绿、product=`#9f7aea` 紫、subsystem=`#f6ad55` 橙、item=`#cbd5e0` 灰。
2. 新建 `backend-go/internal/service/bom_visual/exploded_parts.go`：
   ```go
   type ExplodedPart struct {
       BOMItemID, Name, ItemType, MaterialCode string
       Position [3]float64                       // 拆解前基准位置
       Direction [3]float64                      // 拆解方向
       Geometry *ExplodedGeometry                // 来自 model_3d 或推导
       IsKey    bool
   }
   type ExplodedGeometry struct {
       Shape   string  `json:"shape"`   // box/cylinder/sphere
       Size    [3]float64 `json:"size"`
       Color   string  `json:"color"`
       MeshRef string  `json:"mesh_ref,omitempty"`
   }
   ```
   - 优先解析 `materials.model_3d` JSON；若空，按 `bom_items.item_type` 推导：part=小盒、component=中盒、semi=小薄盒、auxiliary=微小盒、package=大盒、cable=圆柱；
   - 布局：以 BOM 中心为原点，部件按 sort_order 环形或线性排开，direction 为径向向外。
3. 新建 `backend-go/internal/api/handler/bom_visual_handler.go`：
   - `GET /bom-scope/projects/:id/relationship-graph` → `BuildProjectGraph`
   - `GET /bom-scope/canvas-graph/:bomId` → `BuildBOMGraph`
   - `GET /bom-scope/exploded-parts/:bomId` → `BuildExplodedParts`
4. 修改 `router.go`：注册上述 3 个端点（仅 `RequireModule("production")` 保护）。
5. 新建 `backend-go/internal/api/handler/bom_seed_handler.go` + `service/bom_visual/seed_data.go`：
   - `POST /bom-scope/seed-demo-data`（admin / `bomsafety:seed` 角色）
   - **守卫**：主库 `SELECT COUNT(*) FROM boms` 必须为 0；
   - 写入：3 项目 × 2 批次 × 3 产品 = 18 BOM；从 `materials` 随机抽 50 个物料，平均每个 BOM 8 项；
   - 写 `bom_audit_logs` 标记 `seed=true`。
6. 写后端单测：
   - `TestCanvasGraph_EmptyProject`
   - `TestCanvasGraph_3Levels`
   - `TestExplodedParts_FallsBackToItemType`
   - `TestExplodedParts_HonorsModel3DField`
   - `TestSeedDemo_OnlyAllowedWhenMainEmpty`

**前端**（P1.2）：
1. 新建 `frontend-vue/src/api/bom-visual.ts`：
   ```ts
   export const bomVisualAPI = {
     getProjectRelationshipGraph: (projectId: string) => request.get(`/bom-scope/projects/${projectId}/relationship-graph`),
     getCanvasGraph: (bomId: string) => request.get(`/bom-scope/canvas-graph/${bomId}`),
     getExplodedParts: (bomId: string) => request.get(`/bom-scope/exploded-parts/${bomId}`),
     seedDemoData: () => request.post('/bom-scope/seed-demo-data', {}),
   }
   ```
2. 新建 `frontend-vue/src/components/bom/BomRelationshipGraph.vue`：
   - `props: { projectId?: string; bomId?: string }`（二选一）
   - 模式 A `projectId`：调 `getProjectRelationshipGraph`；节点按 `level` 排三行（project 顶、batch 中、product 底），按 batch 分组对齐；
   - 模式 B `bomId`：调 `getCanvasGraph`；网格布局；
   - SVG 渲染：`<g class="edges">` bezier 路径 + `<g class="nodes">` 矩形 + 文字 + 角标（`{{n.item_count}} 项`）；
   - 节点点击：`emit('select', { id, level })` → 父组件调 `bomStore.selectBOM(id, level)`；
   - 当前选中节点高亮（描边 + glow）。
3. 新建 `frontend-vue/src/components/bom/BomExplodedView3D.vue`：
   - 安装 `three @types/three`（package.json 检查后 `npm i`）；
   - `props: { bomId: string }`；
   - `onMounted`：建 `THREE.Scene` + `PerspectiveCamera` + `WebGLRenderer` + `OrbitControls`；用 `shallowRef` + `markRaw` 防止 Vue 响应式包裹；
   - 调 `getExplodedParts` 取 parts；为每个 part 创建 `Mesh`（按 `geometry.shape` 选 `BoxGeometry/CylinderGeometry/SphereGeometry`）；
   - 拆解滑块 `sliderValue ∈ [0,1]`：`position = basePos + dir * sliderValue * 2`；自动装配动画（GSAP / tween.js 任选）；
   - 点击 part → 高亮（emissive）+ emit('select') 给属性面板；
   - `onBeforeUnmount` 释放：renderer.dispose()、geometry.dispose()、material.dispose()、controls.dispose()、cancelAnimationFrame；
   - CSS Grid 自适应：`grid-template-columns: 1fr 320px`（画布 + 属性面板）；`< 1024px` 时堆叠为单列。
4. 新建 `frontend-vue/src/components/bom/EmptyStateWithSeed.vue`：
   - 显示「📦 数据库暂无 BOM」+「🚀 一键导入示例数据」按钮；
   - 点击调 `bomVisualAPI.seedDemoData()` → 成功 → `emit('seeded')` → 父组件 `refreshProjectTree`。
5. 修改 `frontend-vue/src/views/production/BomStudioView.vue`：
   - 顶部 toolbar 新增「🎨 关系图」「💥 拆解图」按钮，store 切换 `viewMode`；
   - 主区根据 `viewMode` 切换：
     - `relation` → `<BomRelationshipGraph :projectId="selectedProjectId" @select="onGraphNodeSelect" />`
     - `explode` → `<BomExplodedView3D :bomId="currentBomId" />`
     - 其他 → 保留 iframe
   - 空状态：若 `projectBOMTree?.total_boms === 0`，显示 `<EmptyStateWithSeed @seeded="refreshProjectTree" />`；
6. 修改 `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`：
   - 同样支持 `viewMode === 'relation' | 'explode'` 渲染独立画布。
7. 写前端单测（`*.test.ts`）：
   - `BomRelationshipGraph.test.ts`：mock API → 断言 SVG 节点数 = N+边数 = M；
   - `BomExplodedView3D.test.ts`：mock API → 断言 THREE.Mesh 数 = parts.length；
   - `EmptyStateWithSeed.test.ts`：mock API → 点击按钮 → 触发 `seeded` 事件。

**验证**（P1.3，浏览器 E2E）：
1. 启动 MySQL 容器 + 后端 + 前端；
2. DB 完全清空 → 打开 `/production/bom-studio` → 看到「🚀 一键导入示例数据」按钮；
3. 点击按钮 → 18 个 BOM 出现在项目树；
4. 选项目级 BOM → 切到「🎨 关系图」→ SVG 显示「项目→批次→产品」三层；
5. 选批次级 BOM → 切到「💥 拆解图」→ THREE 部件渲染，拖滑块可拆解；
6. 切换不同 BOM → 关系图 / 拆解图数据完全从 DB 重新拉取，无残留。

### 阶段 2 — iframe 薄壳代理 + 移除硬编码

**目标**：`bom-studio-v4.html` 不再内嵌任何业务数据或画布，只做 BOM 树编辑，保存走 draft 协议。

1. 重写 `bom-studio-v4.html`（覆盖现有 187KB 文件）：
   - 删除：`const BOM_DATA = ...`、`loadBOM(key)` 体内引用 `BOM_DATA` 的分支、`createCameraModel()` / `createParkModel()` 整段函数；
   - 保留：BOM 树渲染（`renderTree()` / `createNodeElement()`）、物料拖拽、新增 / 编辑 / 删除弹窗；
   - 改造 `init3D()` → `sendToParent({ type: 'bom-studio:request-3d-parts', bomId })`（不再调用 `createCameraModel/createParkModel`）；
   - 改造 `render2DCanvas()` → `sendToParent({ type: 'bom-studio:request-2d-graph', bomId })`（不画图，Vue 端 `<BomRelationshipGraph>` 接管）；
   - 改造 `v4SaveBOMFromTree()`：
     ```js
     async function v4SaveBOMFromTree() {
       const draft = buildDraftFromTree(currentBOM)  // diff 结构
       sendToParent({ type: 'bom-studio:submit-draft', bomId: currentBOM.id, draft })
     }
     ```
   - 启动时新增消息：`sendToParent({ type: 'bom-studio:ready-for-data' })`；
   - 新增 case：
     ```js
     case 'bom-studio:3d-parts': build3DFromParts(data.parts); break
     case 'bom-studio:2d-graph': render2DFromGraph(data); break
     ```
2. `grep -nE "BOM_DATA|createCameraModel|createParkModel" bom-studio-v4.html` 必须**零匹配**。
3. `CHANGELOG.md` 新增 v4.5 破坏性变更说明。

### 阶段 3 — 安全链路（沙箱 + 备份 + 审批 + 回滚 + 二级密码）

**目标**：所有 BOM 写操作走完整安全链路。

**后端**（P3.1）：
1. 新建 `database/migrations/000061_mfg_test_staging_schema.up.sql`：
   ```sql
   CREATE SCHEMA IF NOT EXISTS mfg_test_staging DEFAULT CHARACTER SET utf8mb4;
   CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_shadow LIKE boms;
   CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_items_shadow LIKE bom_items;
   -- (其余 6 张主表同结构)
   ```
2. 新建 `service/bom_safety/sandbox.go`：
   - `CreateSession(ctx, bomID, userID) SessionID`：在 `bom_sandbox_sessions` 写一条；
   - `ApplyDraft(ctx, sessionID, draft)`：开启 `mfg_test_staging` 事务，把主表对应行 `INSERT IGNORE` 到 `_shadow`，然后 apply 草稿所有 ops；
   - 跨表一致性校验链：`MaterialExistsValidator` / `SubsystemUniqueValidator` / `NumericRangeValidator` / `InheritanceNoCycleValidator` / `OverrideParentExistsValidator`。
3. 新建 `service/bom_safety/backup.go`：
   - `SnapshotBefore(ctx, changeRequestID, bomID)`：把受影响行 dump 到 `bom_operation_backups` + `storage/bom-backups/{id}.json`（DB 元数据 + 文件具体行双写）。
4. 新建 `service/bom_safety/approval.go`：
   - 3 级状态机：`draft → pending(部门审批) → approved(安全审计) → applied`，任一拒绝 `→ rejected`；
   - 角色检查：`bom:edit` / `bom:approve:dept` / `bom:approve:audit`；
   - 审批人 ≠ 提交人。
5. 新建 `service/bom_safety/rollback.go`：
   - 读 `bom_operation_backups.snapshot_json`，主库事务恢复；写 audit `rollback` 记录。
6. 新建 `api/handler/bom_safety_handler.go`：
   - `POST /bom-safety/sessions`（创建草稿会话）
   - `POST /bom-safety/sessions/:id/apply-draft`（apply 到沙箱 + 校验）
   - `POST /bom-safety/change-requests`（创建变更请求，触发备份）
   - `POST /bom-safety/change-requests/:id/approve`（任一级审批）
   - `POST /bom-safety/change-requests/:id/reject`（任一级拒绝）
   - `POST /bom-safety/change-requests/:id/apply`（写回主库）
   - `POST /bom-safety/change-requests/:id/rollback`（回滚）
   - `GET /bom-safety/change-requests/:id`（详情）
7. 修改 `auth/service.go`：新增 `VerifyOperationPassword(ctx, userID, password)` / `SetOperationPassword(ctx, userID, password)`（bcrypt）。
8. 修改 `router.go`：注册安全链路端点 + 在 `sensitive` 子组挂 `RequireOperationPassword`。
9. 后端单测：
   - `TestSandbox_RejectsInvalidMaterialID`
   - `TestSandbox_DetectsInheritanceCycle`
   - `TestBackup_RoundTrip`
   - `TestApproval_ThreeStepFlow`
   - `TestApproval_RejectionTerminates`
   - `TestRollback_RestoresPreChangeState`
   - `TestApply_LockVersionMismatchFails`

**前端**（P3.2）：
1. 新建 `api/bom-safety.ts`：
   ```ts
   export const bomSafetyAPI = {
     createSession: (bomId: string) => request.post('/bom-safety/sessions', { bom_id: bomId }),
     applyDraft: (sessionId: string, draft: any) => request.post(`/bom-safety/sessions/${sessionId}/apply-draft`, { draft }),
     createChangeRequest: (data: any) => request.post('/bom-safety/change-requests', data),
     approve: (id: string, step: string, comment?: string) => request.post(`/bom-safety/change-requests/${id}/approve`, { step, comment }),
     reject: (id: string, step: string, reason: string) => request.post(`/bom-safety/change-requests/${id}/reject`, { step, reason }),
     apply: (id: string, operationPassword: string) => request.post(`/bom-safety/change-requests/${id}/apply`, { operation_password: operationPassword }),
     rollback: (id: string, reason: string) => request.post(`/bom-safety/change-requests/${id}/rollback`, { reason }),
     get: (id: string) => request.get(`/bom-safety/change-requests/${id}`),
   }
   ```
   - `apply` 时 `operationPassword` 走 `X-Operation-Password` header。
2. 新建 `stores/bomDraft.ts`：
   ```ts
   interface BomDraft {
     bomId: string
     scope: 'project' | 'batch' | 'product'
     baseVersion: number
     operations: BomDraftOp[]  // add_item/update_item/delete_item/add_sub/...
     sessionId?: string        // 后端沙箱会话
     changeRequestId?: string  // 后端变更请求
     createdAt: string
   }
   ```
   - localStorage 持久化（key: `bom_drafts`），刷新恢复；
   - `addOp / clearDraft / persist / restore / pendingCount` getters。
3. 新建 `stores/bomSafety.ts`：审批链状态 + 当前 changeRequest 详情。
4. 新建 `components/bom/SecondaryPasswordDialog.vue`：naive-ui `NModal`，密码输入 + 错误计数（5 次锁定 15 分钟，从 `GET /auth/operation-password/status` 读状态）。
5. 新建 `components/bom/ApprovalChainDialog.vue`：3 级进度条（部门负责人 / 安全审计员 / 已完成），每级显示审批人 + 时间 + 评论。
6. 新建 `components/bom/SandboxPreviewDialog.vue`：显示受影响表 + 行数 + 校验结果（绿色 ✓ / 红色 ✗ + 错误明细）。
7. 修改 `composables/useBomStudio.ts`：
   - `saveBOM` action：先构造 draft → 调 `bomSafetyAPI.createSession` → `applyDraft` → 弹出 `SandboxPreviewDialog` → 用户确认 → `createChangeRequest` → 弹出 `ApprovalChainDialog`（等待部门 / 审计员审批，可选后台轮询）→ 审批通过 → 弹 `SecondaryPasswordDialog` → `apply` 写回；
   - 接收 `bom-studio:submit-draft` 消息（来自 v4.html 薄壳）→ 触发同样链路。
8. 前端单测：
   - `useBomStudio.test.ts` 的 saveBOM 链路 mock 端点，断言弹窗顺序；
   - `SecondaryPasswordDialog.test.ts` 错误 5 次锁定；
   - `ApprovalChainDialog.test.ts` 渲染 3 级 + 进度。
9. `bom-studio-v4.html` 薄壳端：保存按钮调 `sendToParent({ type: 'bom-studio:submit-draft', draft })`，不再直接 PUT。

### 阶段 4 — E2E 全链路验证

1. 启动 MySQL 容器，应用所有 migration（`mysql < 025... 026... 027... 028... 029... 030... 031... 031_nullable... 032_safety... 032_user_op... 060_... 061_...`）。
2. 启动后端（`go run cmd/server/main.go`）→ 启动前端（`npm run dev`）→ 打开 `http://localhost:5173/production/bom-studio`。
3. **空状态** → 导入示例数据 → 18 BOM 出现。
4. **关系图**：点「🎨 关系图」→ 项目→批次→产品三层，点击 batch 节点 → 自动选中该 BOM。
5. **拆解图**：选 BOM → 点「💥 拆解图」→ THREE 部件渲染，拖滑块。
6. **安全链路**：
   - 在 BOM 树中新增物料 → 草稿 store 显示 `1 项待提交`；
   - 点「💾 保存」→ 沙箱预览 → 弹二级密码 → 提交；
   - 切换登录部门负责人账号 → 看到待审批 → 批准；
   - 切换登录安全审计员账号 → 看到待审计 → 批准；
   - 写回主库成功 → BOM 树 item_count 更新，audit log 记录。
7. **回滚**：中途审计员拒绝 → status=rejected → 草稿仍可编辑，无数据破坏。
8. **硬编码不存在**：`grep -nE "BOM_DATA|createCameraModel|createParkModel" bom-studio-v4.html` → 0 匹配。
9. **响应式**：1920 / 1366 / 768 / 375 四个断点关系图 / 拆解图 / toolbar 全部自适应。

---

## 四、关键 SQL 摘要

`000061_mfg_test_staging_schema.up.sql`：
```sql
CREATE SCHEMA IF NOT EXISTS mfg_test_staging DEFAULT CHARACTER SET utf8mb4;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_shadow LIKE boms;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_items_shadow LIKE bom_items;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_subsystems_shadow LIKE bom_subsystems;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_inheritances_shadow LIKE bom_inheritances;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_overrides_shadow LIKE bom_overrides;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_assemblies_shadow LIKE bom_assemblies;
CREATE TABLE IF NOT EXISTS mfg_test_staging.bom_item_substitutes_shadow LIKE bom_item_substitutes;
CREATE TABLE IF NOT EXISTS mfg_test_staging.materials_shadow LIKE materials;
CREATE TABLE IF NOT EXISTS mfg_test_staging.products_shadow LIKE products;
```

`000060_bom_change_request_approval.up.sql`（若 032 已有则跳过）：
```sql
-- 检查 032 已有 bom_approval_requests 表，仅做索引补强
CREATE INDEX IF NOT EXISTS idx_approval_pending ON bom_approval_requests(status, created_at);
```

---

## 五、关键 Go 代码片段

### 5.1 关系图布局（`canvas_graph.go`）
```go
func BuildProjectGraph(projectID model.ID) (*ProjectGraph, error) {
    tree, err := bomScopeAPI.GetProjectBOMsTree(projectID)
    nodes := []GraphNode{}
    edges := []GraphEdge{}
    for i, root := range tree.Roots {
        // 顶层项目
        pn := GraphNode{ID: root.BOM.ID, Code: root.BOM.BOMNo, Name: root.BOM.Version, Level: "project", X: 0, Y: 0, W: 200, H: 80, Color: "#4f8cff", ItemCount: root.ItemCount, BOMID: root.BOM.ID}
        nodes = append(nodes, pn)
        for j, batch := range root.Children {
            bn := GraphNode{ID: batch.BOM.ID, ..., Level: "batch", X: float64(j*220-100), Y: 200, Color: "#48bb78", ItemCount: batch.ItemCount, BOMID: batch.BOM.ID}
            nodes = append(nodes, bn)
            edges = append(edges, GraphEdge{From: pn.ID, To: bn.ID})
            for k, prod := range batch.Children {
                pr := GraphNode{ID: prod.BOM.ID, ..., Level: "product", X: float64(k*180-90), Y: 400, Color: "#9f7aea", ItemCount: prod.ItemCount, BOMID: prod.BOM.ID}
                nodes = append(nodes, pr)
                edges = append(edges, GraphEdge{From: bn.ID, To: pr.ID})
            }
        }
    }
    return &ProjectGraph{Nodes: nodes, Edges: edges}, nil
}
```

### 5.2 拆解图几何推导（`exploded_parts.go`）
```go
func deriveGeometry(item *model.BOMItem) *ExplodedGeometry {
    if len(item.Model3D) > 0 && string(item.Model3D) != "null" {
        var g ExplodedGeometry
        if json.Unmarshal(item.Model3D, &g) == nil && g.Shape != "" { return &g }
    }
    switch item.ItemType {
    case "part":      return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.3, 0.5}, Color: "#5b8dff"}
    case "component": return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.0, 0.6, 1.0}, Color: "#48bb78"}
    case "semi":      return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.4, 0.2, 0.4}, Color: "#f6ad55"}
    case "auxiliary": return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.2, 0.2, 0.2}, Color: "#cbd5e0"}
    case "package":   return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.5, 1.5, 2.5}, Color: "#9f7aea"}
    case "cable":     return &ExplodedGeometry{Shape: "cylinder", Size: [3]float64{0.05, 0.05, 0.6}, Color: "#ed8936"}
    default:          return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.5, 0.5}, Color: "#a0aec0"}
    }
}
```

### 5.3 沙箱应用草稿（`sandbox.go`）
```go
func (s *SandboxService) ApplyAndValidate(ctx context.Context, sessionID string, draft *BomDraft) (*SandboxResult, error) {
    tx := s.testDB.Begin()
    defer tx.Rollback()
    if err := s.copyToShadow(ctx, tx, draft.BOMID); err != nil { return nil, err }
    for _, op := range draft.Operations {
        if err := s.applyOp(ctx, tx, op); err != nil { return nil, fmt.Errorf("沙箱写入失败 op=%s: %w", op.Kind, err) }
    }
    for _, v := range []Validator{
        &MaterialExistsValidator{tx: tx},
        &SubsystemUniqueValidator{tx: tx},
        &NumericRangeValidator{tx: tx},
        &InheritanceNoCycleValidator{tx: tx},
        &OverrideParentExistsValidator{tx: tx},
    } {
        if err := v.Validate(ctx, draft); err != nil { return &SandboxResult{Valid: false, Errors: []ValidationIssue{v.Issue()}}, err }
    }
    if err := tx.Commit().Error; err != nil { return nil, err }
    return &SandboxResult{Valid: true}, nil
}
```

---

## 六、关键前端 TypeScript 片段

### 6.1 关系图节点渲染
```vue
<template>
  <div class="graph-wrap">
    <svg :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="xMidYMid meet">
      <g class="edges">
        <path v-for="e in graph.edges" :key="e.from+e.to"
          :d="bezierPath(nodeMap[e.from], nodeMap[e.to])"
          :stroke="nodeMap[e.to]?.color || '#666'" stroke-width="1.5" fill="none" />
      </g>
      <g class="nodes">
        <g v-for="n in graph.nodes" :key="n.id" :transform="`translate(${n.x},${n.y})`"
          @click="onClick(n)" :class="['node', { selected: n.bom_id === currentBomId }]">
          <rect :width="n.w" :height="n.h" :fill="n.color" rx="6" :stroke="n.bom_id === currentBomId ? '#fff' : 'none'" stroke-width="3" />
          <text :x="n.w/2" :y="22" text-anchor="middle" fill="#fff" font-weight="700">{{ n.code }}</text>
          <text :x="n.w/2" :y="42" text-anchor="middle" fill="#fff" font-size="11">{{ n.name }}</text>
          <text :x="n.w/2" :y="n.h - 8" text-anchor="middle" fill="rgba(255,255,255,0.6)" font-size="10">
            {{ n.item_count }} 项 · {{ n.level }}
          </text>
        </g>
      </g>
    </svg>
  </div>
</template>
```

### 6.2 拆解图核心
```ts
async function buildScene(bomId: string) {
  const data = await bomVisualAPI.getExplodedParts(bomId)
  parts3D.forEach(p => { p.geometry.dispose(); p.material.dispose(); scene.remove(p) })
  parts3D = []
  for (const p of data.parts) {
    const geom = makeGeometry(p.geometry?.shape || p.item_type, p.geometry?.size)
    const mat = new THREE.MeshStandardMaterial({ color: parseColor(p.geometry?.color), metalness: 0.3, roughness: 0.6 })
    const mesh = markRaw(new THREE.Mesh(geom, mat))
    mesh.position.set(...p.position)
    mesh.userData = { name: p.name, bomItemId: p.bom_item_id, basePos: p.position, dir: p.direction, isKey: p.is_key }
    scene.add(mesh)
    parts3D.push(mesh)
  }
}
```

### 6.3 草稿 store + localStorage
```ts
export const useBomDraftStore = defineStore('bomDraft', {
  state: () => ({ drafts: {} as Record<string, BomDraft> }),
  actions: {
    addOp(bomId: string, op: BomDraftOp) {
      if (!this.drafts[bomId]) this.drafts[bomId] = { bomId, scope: 'product', baseVersion: 0, operations: [], createdAt: new Date().toISOString() }
      this.drafts[bomId].operations.push(op)
      this.persist()
    },
    clearDraft(bomId: string) { delete this.drafts[bomId]; this.persist() },
    persist() { try { localStorage.setItem('bom_drafts', JSON.stringify(this.drafts)) } catch {} },
    restore() {
      try { const raw = localStorage.getItem('bom_drafts'); if (raw) this.drafts = JSON.parse(raw) } catch {}
    },
  },
  getters: {
    pendingCount: (s) => (bomId: string) => s.drafts[bomId]?.operations.length || 0,
    activeDraft: (s) => (bomId: string) => s.drafts[bomId] || null,
  },
})
```

---

## 七、阶段划分与依赖

| 阶段 | 内容 | 估时 | 依赖 | 优先级 |
|---|---|---|---|---|
| **阶段 1** | 数据打通 + 关系图 + 拆解图 | 1.5d | 已有 migration 032 / store / API | **本次** |
| **阶段 2** | iframe 薄壳代理 + 移除硬编码 | 0.5d | 阶段 1 | **本次** |
| **阶段 3** | 安全链路（沙箱+备份+审批+回滚+二级密码） | 2.0d | 阶段 1+2 | **本次** |
| **阶段 4** | E2E 浏览器全链路验证 | 0.5d | 阶段 1+2+3 | **本次** |
| **总计** | | **~4.5 个工作日** | | |

---

## 八、风险与缓解

| 风险 | 缓解 |
|---|---|
| 后端 `production` handler 命名冲突 | 新建独立 `bom_visual_handler.go` / `bom_safety_handler.go` / `bom_seed_handler.go`，不混入现有 handler |
| 已有 `032_bom_safety_pipeline.sql` 与新增的 `000060/000061` 编号冲突 | **统一使用 `033_xxx` 起跳** 避免重复 |
| three.js 体积大 | 已有 `three.js` 依赖（bom-studio-v4.html 引用），复用现有包 |
| iframe 薄壳重写可能破坏 BOM 树编辑 | 保留所有树编辑逻辑（`renderTree` / `createNodeElement` / 拖拽 / 弹窗），只删除画布/3D/硬编码 |
| 安全链路中间件 `RequireOperationPassword` 现有实现可能要求 X-Operation-Password 但不兼容新端点 | 实施前先读 `middleware/operation_password.go` 确认实现细节，必要时扩展 |
| 种子数据被误触发污染生产 | 严格守卫：主库 `boms` 表 count=0 才允许；admin 角色；audit 标记 |
| 沙箱 schema 与主表 drift | 启动时自动 `CREATE TABLE IF NOT EXISTS ... LIKE main` 同步 |

---

## 九、立即可执行的下一步（出 Plan 后立即开始）

1. **阶段 1.1 后端**：新建 `service/bom_visual/canvas_graph.go` + `exploded_parts.go` + `seed_data.go` + `api/handler/bom_visual_handler.go` + `bom_seed_handler.go`，注册路由，写单测。
2. **阶段 1.2 前端**：新建 `api/bom-visual.ts` + `components/bom/BomRelationshipGraph.vue` + `BomExplodedView3D.vue` + `EmptyStateWithSeed.vue`，修改 `BomStudioView.vue` / `BomStudioEmbed.vue`。
3. **阶段 2**：重写 `bom-studio-v4.html` 为薄壳代理（删除 `BOM_DATA` / `loadBOM(key)` 数据分支 / `createCameraModel` / `createParkModel` / `render2DCanvas` 画图部分 / `init3D` 内嵌几何）。
4. **阶段 3**：新建 `service/bom_safety/{sandbox,backup,approval,rollback}.go` + `api/handler/bom_safety_handler.go`，扩展 `auth/service.go` 加 `VerifyOperationPassword`，修改 `router.go`；前端新建 `api/bom-safety.ts` + `stores/bomDraft.ts` + `stores/bomSafety.ts` + 3 个弹窗组件 + 修改 `useBomStudio.ts`。
5. **阶段 4**：浏览器走完 `阶段 4 - E2E` 全部 9 步。
