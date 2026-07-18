# BOM Studio 数据打通 + 可视化 + 安全链路 — 增量执行计划

> 目标：在已实施的 `.trae/documents/bom-studio-linkage-visualization-implementation-plan.md` 基础上，**聚焦**补全仍存在的断层。
> 实施顺序按用户优先级：**可视化 → 移除硬编码 → 安全链路**。
>
> **本计划范围**：仅针对 `.trae/documents/bom-studio-linkage-visualization-implementation-plan.md` 中**尚未落地**的代码（不重复已完成部分）。

---

## 〇、当前状态盘点（基于代码阅读，2026-07-09）

### 已落地 ✅

| 模块 | 文件 | 行数 | 状态 |
|---|---|---|---|
| 关系图布局 | `backend-go/internal/service/bom_visual/canvas_graph.go` | 220+ | ✅ BuildProjectGraph / BuildBOMGraph / 颜色常量 / 节点布局 |
| 拆解图几何 | `backend-go/internal/service/bom_visual/exploded_parts.go` | 160+ | ✅ BuildExplodedParts / deriveGeometry / defaultGeometryByType |
| 沙箱服务 | `backend-go/internal/service/production/bom_sandbox_service.go` | 100+ | ✅ CreateSession / cloneToSandbox / ErrSandboxLockConflict |
| 审核服务 | `backend-go/internal/service/production/bom_approval_service.go` | 80+ | ✅ SubmitApproval / Approve / IsHighRiskOp |
| 备份服务 | `backend-go/internal/service/production/bom_backup_service.go` | 已有 | ✅ 完整实现 |
| 作用域密码 | `backend-go/internal/service/production/bom_scope_password_service.go` | 已有 | ✅ 完整实现 |
| 审计日志 | `backend-go/internal/service/production/bom_audit_service.go` | 187 | ✅ RecordAudit / ListAuditLogs / DiffFields |
| 数据库迁移 | `backend-go/database/migrations/033_bom_safety_pipeline.sql` | 245 | ✅ 7 张沙箱镜像表 + scope_passwords + operation_backups + approval_requests |
| 数据库迁移 | `backend-go/database/migrations/032_user_operation_password.sql` | 10 | ✅ users.operation_password_hash |
| 前端视图 | `frontend-vue/src/views/production/BomStudioView.vue` | 600+ | ✅ 项目/作用域切换 / BOM 树弹窗 / 面包屑 / 拆解 |
| 前端 Store | `frontend-vue/src/stores/bomStudio.ts` | 100+ | ✅ viewMode / scope / breadcrumb / projectBOMTree |
| 前端 API | `frontend-vue/src/api/bom-scope.ts` | 60+ | ✅ 三级 BOM CRUD + withOpPwd |
| 前端组件 | `frontend-vue/src/components/OperationPasswordDialog.vue` | 已有 | ✅ 二级密码弹窗（可复用） |

### 未落地 ❌（本计划重点）

| 模块 | 缺失内容 | 影响 |
|---|---|---|
| 后端 Handler | `bom_visual_handler.go` / `bom_seed_handler.go` | 关系图/拆解图/种子数据 API 不可用 |
| 后端路由 | `router.go` 未注册 `/bom-scope/projects/:id/relationship-graph` 等端点 | 前端无法调用 |
| 后端种子 | `bom_visual/seed_data.go` | 主库空时无法一键导入示例数据 |
| 前端 API | `api/bom-visual.ts` / `api/bom-safety.ts` | 前端组件无数据源 |
| 前端画布 | `BomRelationshipGraph.vue` / `BomExplodedView3D.vue` | 用户看不到可视化的关系图/拆解图 |
| 前端空状态 | `EmptyStateWithSeed.vue` | 主库空时无引导入口 |
| 前端 Pinia | `stores/bomDraft.ts` / `stores/bomSafety.ts` | 草稿/审批/备份状态无法持久化 |
| 前端弹窗 | `ApprovalChainDialog.vue` / `SandboxPreviewDialog.vue` | 安全链路无前端 UI |
| 前端 Composable | `useBomStudio.ts` 改造 | 写操作未接入安全链路 |
| 前端视图 | `BomStudioView.vue` 集成 | 视图模式切换/安全状态显示未接入 |
| iframe | `bom-studio-v4.html` 薄壳化 | `BOM_DATA` / `createCameraModel` / `createParkModel` 仍存在 |

---

## 一、阶段 A — 后端可视化 API（前置：必须先完成，前端才有数据）

### A.1 新建 `backend-go/internal/api/handler/bom_visual_handler.go`

**路径**：`backend-go/internal/api/handler/bom_visual_handler.go`

**实现 3 个端点**：
1. `GET /bom-scope/projects/:projectId/relationship-graph` → `s.vis.BuildProjectGraph(ctx, projectID)`
2. `GET /bom-scope/canvas-graph/:bomId` → `s.vis.BuildBOMGraph(ctx, bomID)`
3. `GET /bom-scope/exploded-parts/:bomId` → `s.vis.BuildExplodedParts(ctx, bomID)`

**要点**：
- 在 `ProductionHandler` 结构体加 `vis *bomvisual.Service` 字段
- 通过 `handler.NewProductionHandler` 工厂注入
- 使用现有的 `middleware.GetUserID(c)` 鉴权
- 错误用 `response.Error(c, 400, ...)` / `response.OK(c, data)` 返回

### A.2 新建 `backend-go/internal/api/handler/bom_seed_handler.go`

**路径**：`backend-go/internal/api/handler/bom_seed_handler.go`

**实现 1 个端点**：
- `POST /bom-scope/seed-demo-data` → 守卫 `s.db.Model(&model.BOM{}).Count(&count)` 必须为 0；admin 角色；返回 `{"inserted": N}`

### A.3 新建 `backend-go/internal/service/bom_visual/seed_data.go`

**路径**：`backend-go/internal/service/bom_visual/seed_data.go`

**实现**：
```go
type SeedResult struct {
    Projects   int `json:"projects"`
    Batches    int `json:"batches"`
    Products   int `json:"products"`
    BOMs       int `json:"boms"`
    Items      int `json:"items"`
}

func (s *Service) SeedDemoData(ctx context.Context, userID model.ID) (*SeedResult, error) {
    // 1. 守卫：boms 表 count = 0
    // 2. 创 3 个项目 → 2 批次/项目 → 3 产品/批次
    // 3. 每个产品 BOM 加 8 个物料（从 materials 随机抽）
    // 4. 写 bom_audit_logs 标记 seed=true
    // 5. 写 bom_sandbox_sessions 1 条 active 记录（演示用）
}
```

### A.4 修改 `backend-go/internal/api/handler/handler.go` 或 `router.go`

**路径**：`backend-go/internal/api/handler/handler.go` (或 `router.go`)

**要点**：
- 把 `bomvisual.NewService(db)` 实例注入到 `ProductionHandler`
- 注册路由：
  - `r.GET("/bom-scope/projects/:projectId/relationship-graph", h.GetProjectRelationshipGraph)`
  - `r.GET("/bom-scope/canvas-graph/:bomId", h.GetCanvasGraph)`
  - `r.GET("/bom-scope/exploded-parts/:bomId", h.GetExplodedParts)`
  - `r.POST("/bom-scope/seed-demo-data", middleware.RequireRole("admin"), h.SeedDemoData)`

### A.5 验证

- `go build ./...` 通过
- `go test ./internal/api/handler/ -run TestBOMVisual` 新增 3 个单测：
  - `TestGetProjectRelationshipGraph_3Levels`
  - `TestGetCanvasGraph_SubsystemAndItems`
  - `TestGetExplodedParts_FallsBackToItemType`
  - `TestSeedDemo_RejectsWhenMainNotEmpty`
  - `TestSeedDemo_Inserts3Projects2Batches3Products`

---

## 二、阶段 B — iframe 薄壳化（断绝硬编码数据源头）

### B.1 重写 `bom-studio-v4/bom-studio-v4.html` 中硬编码区段

**路径**：`bom-studio-v4/bom-studio-v4.html`

**目标**：把 iframe 退化为**只做 BOM 树编辑**的薄壳代理，**移除所有画布/3D/数据常量**。

**删除项**（grep 验证 0 匹配）：
1. `const BOM_DATA = ...`（L733 附近）
2. `loadBOM(key)` 函数体中 `if (BOM_DATA[key])` 分支 → 改为 `sendToParent({ type: 'bom-studio:request-bom', bomId })`
3. `createCameraModel()` / `createParkModel()` 整段函数（约 60 行）
4. `init3D()` 内的 `scene.add(createCameraModel())` 等几何构建 → 改为 `sendToParent({ type: 'bom-studio:request-3d-parts', bomId })`
5. `render2DCanvas()` 内部 `drawEdge()` / `drawNode()` 几何绘制 → 改为 `sendToParent({ type: 'bom-studio:request-2d-graph', bomId })`
6. `v4SaveBOMFromTree()` 内 `PUT` 调用 → 改为 `sendToParent({ type: 'bom-studio:submit-draft', bomId, draft })`

**新增消息 case**：
- `bom-studio:3d-parts` → 调用新的 `build3DFromParts(data.parts)`
- `bom-studio:2d-graph` → 调用新的 `render2DFromGraph(data)`
- `bom-studio:bom-data` → 调用新的 `populateBOMTree(data)`
- `bom-studio:ready-for-data` → 启动时发送

**保留**：
- BOM 树渲染（`renderTree()` / `createNodeElement()` / 拖拽 / 弹窗）
- `v4CurrentBOMId` / `currentBOM` 状态机
- iframe 父窗口通信协议

### B.2 验证

```bash
grep -nE "BOM_DATA|createCameraModel|createParkModel" bom-studio-v4/bom-studio-v4.html
# 预期：0 匹配
```

---

## 三、阶段 C — 前端可视化组件（核心可见交付）

### C.1 新建 `frontend-vue/src/api/bom-visual.ts`

```ts
import { request } from '@/api/request'

export interface GraphNode {
  id: string; code: string; name: string; level: string
  bom_id: string; item_count: number; x: number; y: number
  w: number; h: number; color: string
}
export interface GraphEdge { from: string; to: string; kind: string }
export interface GraphResult { mode: 'project' | 'bom'; nodes: GraphNode[]; edges: GraphEdge[]; width: number; height: number }
export interface ExplodedPart {
  bom_item_id: string; item_no: string; name: string; material_code: string
  item_type: string; position: [number, number, number]; direction: [number, number, number]
  geometry: { shape: string; size: [number, number, number]; color: string } | null
  is_key: boolean; quantity: number; unit: string
}
export interface ExplodedResult { bom_id: string; bom_no: string; parts: ExplodedPart[]; mode: string }

export const bomVisualAPI = {
  getProjectRelationshipGraph: (projectId: string) => request.get<GraphResult>(`/bom-scope/projects/${projectId}/relationship-graph`),
  getCanvasGraph: (bomId: string) => request.get<GraphResult>(`/bom-scope/canvas-graph/${bomId}`),
  getExplodedParts: (bomId: string) => request.get<ExplodedResult>(`/bom-scope/exploded-parts/${bomId}`),
  seedDemoData: () => request.post<{ projects: number; boms: number; items: number }>('/bom-scope/seed-demo-data', {}),
}
```

### C.2 新建 `frontend-vue/src/components/bom/BomRelationshipGraph.vue`

**Props**：`{ projectId?: string; bomId?: string }`
**Emit**：`'select' -> { id, level }`

**核心**：
- 模式 A（projectId）：调 `getProjectRelationshipGraph`，按 level 三行布局（project 顶 / batch 中 / product 底）
- 模式 B（bomId）：调 `getCanvasGraph`，网格布局
- **SVG 自绘**（不引 D3）：
  - `<g class="edges">` 贝塞尔路径
  - `<g class="nodes">` 矩形 + 文字 + 角标 `{{n.item_count}} 项`
  - 当前选中节点高亮（描边 + glow filter）
- 节点 `@click` → `emit('select', n)`
- 响应式：`viewBox` 自适应 + `min-width: 600px`
- 数据为 0 时显示「暂无数据」提示

### C.3 新建 `frontend-vue/src/components/bom/BomExplodedView3D.vue`

**Props**：`{ bomId: string }`
**Emit**：`'select' -> { bomItemId }`

**核心**：
- 安装确认：`package.json` 已有 `three` (复用 `bom-studio-v4.html` 引用的版本)
- `onMounted`：建 `THREE.Scene` + `PerspectiveCamera` + `WebGLRenderer` + `OrbitControls`
- `shallowRef` + `markRaw` 防止 Vue 响应式包裹 THREE 对象
- 调 `getExplodedParts` → 遍历创建 `Mesh`（按 `geometry.shape` 选 `BoxGeometry/CylinderGeometry/SphereGeometry`）
- 拆解滑块 `[0, 1]`：`position = basePos + dir * slider * 2`
- 点击 part → emissive 高亮 + emit('select')
- `onBeforeUnmount`：释放 renderer / geometry / material / controls / cancelAnimationFrame
- CSS Grid：`grid-template-columns: 1fr 320px`；`< 1024px` 堆叠单列

### C.4 新建 `frontend-vue/src/components/bom/EmptyStateWithSeed.vue`

**Emit**：`'seeded'`

**核心**：
- 显示「📦 数据库暂无 BOM」图标 + 文字
- 「🚀 一键导入示例数据」按钮
- 点击 → `bomVisualAPI.seedDemoData()` → 成功 → `emit('seeded')` + 显示 toast
- 失败 → 红色错误提示（5xx/守卫失败）
- 加载态：按钮显示 loading 圈

### C.5 修改 `frontend-vue/src/views/production/BomStudioView.vue`

**修改点**：
1. toolbar 加 2 个按钮：「🎨 关系图」「💥 拆解图」，与现有 canvas2d / view3d 并列
2. 主区根据 `bomStudioStore.viewMode` 条件渲染：
   - `'relation-graph'` → `<BomRelationshipGraph :projectId="selectedProjectId" @select="onGraphNodeSelect" />`
   - `'explode-3d'` → `<BomExplodedView3D :bomId="currentBomId" />`
   - 其他 → 保留 iframe
3. 空状态：若 `projectBOMTree?.total_boms === 0`，主区显示 `<EmptyStateWithSeed @seeded="refreshProjectTree" />`
4. 新增 `onGraphNodeSelect(n)` action → `bomStore.selectBOM(n.bom_id, n.level)` + 切回 `viewMode='tree'`

### C.6 修改 `frontend-vue/src/stores/bomStudio.ts`

**新增 viewMode**：`'relation-graph' | 'explode-3d'`

### C.7 验证

- `npm run test BomRelationshipGraph.test.ts` 新增单测：mock API → 断言 SVG 节点/边数
- `npm run test BomExplodedView3D.test.ts` 新增单测：mock API → 断言 mesh 数
- `npm run test EmptyStateWithSeed.test.ts` 新增单测：mock API → 点击 → emit seeded
- 浏览器：启动后端 + 前端 → 空库 → 看到导入按钮 → 导入 → 18 个 BOM 出现 → 切关系图 → 看到三层

---

## 四、阶段 D — 安全链路前端（后端服务已就绪，补前端 UI）

### D.1 新建 `frontend-vue/src/api/bom-safety.ts`

```ts
import { request } from '@/api/request'

function withOpPwd(op?: string) { return op ? { headers: { 'X-Operation-Password': op } } : {} }

export interface BomDraftOp {
  kind: 'add_item' | 'update_item' | 'delete_item' | 'add_sub' | 'update_sub' | 'delete_sub' | 'set_inherit' | 'remove_inherit'
  payload: any
}

export const bomSafetyAPI = {
  createSession: (bomId: string) => request.post<{ session_id: string }>('/bom-safety/sessions', { bom_id: bomId }),
  applyDraft: (sessionId: string, draft: BomDraftOp[]) => request.post(`/bom-safety/sessions/${sessionId}/apply-draft`, { draft }),
  createChangeRequest: (data: any) => request.post('/bom-safety/change-requests', data),
  approve: (id: string, step: 'dept' | 'audit', comment?: string) => request.post(`/bom-safety/change-requests/${id}/approve`, { step, comment }),
  reject: (id: string, step: string, reason: string) => request.post(`/bom-safety/change-requests/${id}/reject`, { step, reason }),
  apply: (id: string, operationPassword: string) => request.post(`/bom-safety/change-requests/${id}/apply`, {}, withOpPwd(operationPassword)),
  rollback: (id: string, reason: string) => request.post(`/bom-safety/change-requests/${id}/rollback`, { reason }),
  get: (id: string) => request.get(`/bom-safety/change-requests/${id}`),
}
```

### D.2 新建 `frontend-vue/src/stores/bomDraft.ts`

```ts
import { defineStore } from 'pinia'

export interface BomDraft {
  bomId: string
  scope: 'project' | 'batch' | 'product'
  baseVersion: number
  operations: BomDraftOp[]
  sessionId?: string
  changeRequestId?: string
  createdAt: string
}

export const useBomDraftStore = defineStore('bomDraft', {
  state: () => ({ drafts: {} as Record<string, BomDraft> }),
  actions: {
    addOp(bomId: string, op: BomDraftOp) { /* 初始化 + push + persist */ },
    clearDraft(bomId: string) { delete this.drafts[bomId]; this.persist() },
    persist() { try { localStorage.setItem('bom_drafts', JSON.stringify(this.drafts)) } catch {} },
    restore() { try { const raw = localStorage.getItem('bom_drafts'); if (raw) this.drafts = JSON.parse(raw) } catch {} },
  },
  getters: {
    pendingCount: (s) => (bomId: string) => s.drafts[bomId]?.operations.length || 0,
    activeDraft: (s) => (bomId: string) => s.drafts[bomId] || null,
  },
})
```

### D.3 新建 `frontend-vue/src/stores/bomSafety.ts`

```ts
export const useBomSafetyStore = defineStore('bomSafety', {
  state: () => ({
    currentChangeRequest: null as any,
    approvalSteps: [] as Array<{ step: string; approver: string; approved_at: string; comment: string }>,
  }),
  actions: {
    setChangeRequest(req: any) { this.currentChangeRequest = req },
    setApprovalSteps(steps: any[]) { this.approvalSteps = steps },
  },
})
```

### D.4 新建 `frontend-vue/src/components/bom/ApprovalChainDialog.vue`

- `n-modal` 显示 3 级进度条（部门负责人 / 安全审计员 / 已完成）
- 每级显示：审批人 + 时间 + 评论
- 操作按钮：「批准」「拒绝」（reject 时弹 reason 输入）

### D.5 新建 `frontend-vue/src/components/bom/SandboxPreviewDialog.vue`

- 显示受影响表 + 行数 + 校验结果
- 绿色 ✓ / 红色 ✗ + 错误明细
- 「确认提交」按钮 → 触发 `bomSafetyAPI.createChangeRequest`

### D.6 改造 `frontend-vue/src/composables/useBomStudio.ts`

**改造点**：在 `saveBOM` action 中接入完整安全链路：

```ts
async function saveBOM() {
  const draft = buildDraftFromTree()  // 从 bomStudioStore 收集变更
  // 1. 创建沙箱会话
  const session = await bomSafetyAPI.createSession(currentBomId)
  // 2. Apply draft 到沙箱
  await bomSafetyAPI.applyDraft(session.session_id, draft.operations)
  // 3. 弹沙箱预览
  const confirmed = await $dialog.confirm({ ... })
  if (!confirmed) return
  // 4. 提交变更请求
  const req = await bomSafetyAPI.createChangeRequest({ ... })
  // 5. 弹审批链
  await $dialog.show({ component: ApprovalChainDialog, props: { changeRequestId: req.id } })
  // 6. 审批通过后弹二级密码
  const opPwd = await $dialog.show({ component: OperationPasswordDialog })
  // 7. Apply 写回主库
  await bomSafetyAPI.apply(req.id, opPwd)
  // 8. 清理草稿 + 刷新项目树
  bomDraftStore.clearDraft(currentBomId)
  bomStudioStore.refresh()
}
```

**新增消息处理**：监听 `bom-studio:submit-draft` (来自 v4.html 薄壳) → 触发同样链路

### D.7 验证

- `npm run test ApprovalChainDialog.test.ts`：mock 3 级审批 → 渲染进度
- `npm run test SandboxPreviewDialog.test.ts`：mock 校验结果 → 显示 ✓/✗
- `npm run test bomDraft.test.ts`：localStorage 持久化 + restore
- E2E：新增物料 → 草稿 store 显示 1 项 → 保存 → 走完链路 → 主库 item_count 增加

---

## 五、阶段 E — 端到端验证

### E.1 数据库准备
```bash
docker exec -i mfg-mysql mysql -uroot -p < backend-go/database/migrations/025_three_level_bom_upgrade.sql
docker exec -i mfg-mysql mysql -uroot -p < backend-go/database/migrations/032_user_operation_password.sql
docker exec -i mfg-mysql mysql -uroot -p < backend-go/database/migrations/033_bom_safety_pipeline.sql
```

### E.2 启动
```bash
cd backend-go && go run cmd/server/main.go
cd frontend-vue && npm run dev
```

### E.3 浏览器验证（按顺序）
1. **空状态**：`http://localhost:5173/production/bom-studio` → 看到「🚀 一键导入示例数据」
2. **点击导入** → 18 个 BOM 出现在树中
3. **关系图**：选项目 → 切「🎨 关系图」→ SVG 显示「项目→批次→产品」三层 → 点击 batch 节点 → 自动选中
4. **拆解图**：选 BOM → 切「💥 拆解图」→ THREE 部件渲染 → 拖滑块 → 部件分开
5. **安全链路**：新增物料 → 草稿指示「1 项待提交」→ 保存 → 沙箱预览 → 二级密码 → 提交 → 审批链 → 主库更新
6. **回滚**：审计员拒绝 → 状态=rejected → 草稿可继续编辑，主库未变更
7. **硬编码不存在**：`grep -nE "BOM_DATA|createCameraModel|createParkModel" bom-studio-v4/bom-studio-v4.html` → 0 匹配
8. **响应式**：1920 / 1366 / 768 / 375 四档断点全部正常

---

## 六、文件清单（按本计划新增/修改）

### 新建（10 个）
| 路径 | 行数预估 |
|---|---|
| `backend-go/internal/api/handler/bom_visual_handler.go` | ~120 |
| `backend-go/internal/api/handler/bom_seed_handler.go` | ~60 |
| `backend-go/internal/service/bom_visual/seed_data.go` | ~150 |
| `frontend-vue/src/api/bom-visual.ts` | ~40 |
| `frontend-vue/src/components/bom/BomRelationshipGraph.vue` | ~250 |
| `frontend-vue/src/components/bom/BomExplodedView3D.vue` | ~300 |
| `frontend-vue/src/components/bom/EmptyStateWithSeed.vue` | ~80 |
| `frontend-vue/src/api/bom-safety.ts` | ~40 |
| `frontend-vue/src/stores/bomDraft.ts` | ~60 |
| `frontend-vue/src/stores/bomSafety.ts` | ~30 |
| `frontend-vue/src/components/bom/ApprovalChainDialog.vue` | ~180 |
| `frontend-vue/src/components/bom/SandboxPreviewDialog.vue` | ~150 |

### 修改（5 个）
| 路径 | 修改点 |
|---|---|
| `backend-go/internal/api/handler/handler.go` | 注入 `bomvisual.Service`，注册 4 个新路由 |
| `bom-studio-v4/bom-studio-v4.html` | 删除 `BOM_DATA` / `createCameraModel` / `createParkModel` / `render2DCanvas` 几何 / `init3D` 几何；新增 draft 提交消息 |
| `frontend-vue/src/views/production/BomStudioView.vue` | 加 关系图/拆解图 按钮 + 视图切换 + 空状态 |
| `frontend-vue/src/stores/bomStudio.ts` | `viewMode` 加 `relation-graph` / `explode-3d` |
| `frontend-vue/src/composables/useBomStudio.ts` | `saveBOM` 接入完整安全链路；监听 `bom-studio:submit-draft` |

---

## 七、关键 Go 代码片段

### 7.1 关系图 Handler（`bom_visual_handler.go` 核心）
```go
func (h *ProductionHandler) GetProjectRelationshipGraph(c *gin.Context) {
    projectID := paramModelIDNamed(c, "projectId")
    graph, err := h.vis.BuildProjectGraph(c.Request.Context(), projectID)
    if err != nil { response.Error(c, 500, 500, err.Error()); return }
    response.OK(c, graph)
}
func (h *ProductionHandler) GetExplodedParts(c *gin.Context) {
    bomID := paramModelIDNamed(c, "bomId")
    result, err := h.vis.BuildExplodedParts(c.Request.Context(), bomID)
    if err != nil { response.Error(c, 500, 500, err.Error()); return }
    response.OK(c, result)
}
```

### 7.2 种子数据守卫（`seed_data.go` 核心）
```go
func (s *Service) SeedDemoData(ctx context.Context, userID model.ID) (*SeedResult, error) {
    var count int64
    if err := s.db.WithContext(ctx).Model(&model.BOM{}).Count(&count).Error; err != nil {
        return nil, err
    }
    if count > 0 {
        return nil, fmt.Errorf("主库已有 %d 个 BOM，禁止导入", count)
    }
    // 创 3 项目 × 2 批次 × 3 产品 = 18 BOM
    // 每个 BOM 加 8 物料
    // 写 bom_audit_logs 标记 seed=true
    return &SeedResult{...}, nil
}
```

### 7.3 安全链路 saveBOM（`useBomStudio.ts` 核心）
```ts
async function saveBOM() {
  const draft = buildDraftFromTree()
  if (draft.operations.length === 0) return
  const session = await bomSafetyAPI.createSession(currentBomId.value)
  await bomSafetyAPI.applyDraft(session.session_id, draft.operations)
  const confirmed = await previewDialog.show({ /* sandbox 数据 */ })
  if (!confirmed) return
  const req = await bomSafetyAPI.createChangeRequest({...})
  await approvalDialog.show({ changeRequestId: req.id })
  const opPwd = await passwordDialog.show()
  await bomSafetyAPI.apply(req.id, opPwd)
  bomDraftStore.clearDraft(currentBomId.value)
  await refreshProjectTree()
}
```

---

## 八、阶段划分与依赖

| 阶段 | 内容 | 估时 | 依赖 | 优先级 |
|---|---|---|---|---|
| **A** | 后端可视化 API（handler + seed + 路由） | 1d | 已有 bom_visual service | **本次** |
| **B** | iframe 薄壳化（移除硬编码） | 0.5d | 无 | **本次** |
| **C** | 前端可视化组件（4 个新组件 + 视图集成） | 1.5d | 阶段 A | **本次** |
| **D** | 安全链路前端（API + Store + 弹窗 + Composable） | 1.5d | 阶段 A | **本次** |
| **E** | E2E 验证 | 0.5d | 阶段 A+B+C+D | **本次** |
| **总计** | | **~5 个工作日** | | |

---

## 九、风险与缓解

| 风险 | 缓解 |
|---|---|
| 路由命名冲突 | 用 `/bom-scope/projects/:id/relationship-graph` 命名空间隔离 |
| three.js 体积大 | 复用 `bom-studio-v4.html` 已引用的 `three`，前端不重新安装 |
| 沙箱表与主表 drift | 启动时 `bom_sandbox_service` 已有 `cloneToSandbox` 走 `LIKE` + `INSERT ... SELECT` |
| 种子数据被误触发 | 守卫 `boms.count=0` 严格生效；admin 角色；audit 标记 |
| 二级密码暴力破解 | `OperationPasswordDialog` 已有 5 次错误锁定 15 分钟（沿用） |
| 写回主库与 iframe 状态不一致 | 写回成功后 `bomStudioStore.refresh()` 重新拉项目树 |
| 草稿持久化导致脏数据 | `bomDraftStore.persist()` 失败时静默忽略；reload 时清空过期 draft |

---

## 十、立即可执行的下一步

按本计划从**阶段 A** 开始，按 A → B → C → D → E 顺序执行。每个阶段完成后跑 `go test` / `npm run test` 验证再进下一阶段。
