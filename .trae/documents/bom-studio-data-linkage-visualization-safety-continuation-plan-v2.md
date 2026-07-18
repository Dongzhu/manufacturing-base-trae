# BOM Studio 数据打通 + 可视化 + 安全链路 — 增量续作计划 v2

> **本文件取代/合并** `.trae/documents/bom-studio-data-linkage-visualization-safety-execution-plan.md` 中尚未落地的部分。
> 在 2026-07-09 v1 计划基础上，**聚焦**当前真实断层，**不再重复**已完成工作。
> 实施顺序严格按用户优先级：**数据打通 → 可视化 → 移除硬编码 → 安全链路 → 集成测试**。

---

## 〇、当前真实状态盘点（2026-07-09 23:50）

### 已落地 ✅（无需再做）

| 模块 | 文件 / 状态 |
|---|---|
| **后端可视化服务** | `bom_visual/canvas_graph.go`（BuildProjectGraph/BuildBOMGraph）+ `bom_visual/exploded_parts.go`（BuildExplodedParts）+ `bom_visual/seed_data.go`（SeedDemoData） |
| **后端 8 层防护链 v3.2** | `bomguard/` 包：9 个服务 + 7 张模型 + `bom_guard_handler.go`（17 端点）+ `router.go` L624-657 全部注册 |
| **后端二层操作密码** | `migrations/032_user_operation_password.sql` + `auth.go` v4.4 端点 + `bom-scope/*` 敏感子组 `RequireOperationPassword` |
| **后端 v2 兼容服务** | `production/bom_sandbox_service.go` + `bom_scope_password_service.go` + `bom_backup_service.go` + `bom_approval_service.go` + `bom_audit_service.go`（含 undo_stack） |
| **后端迁移** | `migrations/033_bom_safety_pipeline.sql`（沙箱镜像表 + scope_passwords + operation_backups + approval_requests） |
| **后端 BOM CRUD** | `production.go` 全部端点已在 `router.go` L483-547 注册 |
| **前端 BomStudioView** | `views/production/BomStudioView.vue`（v4.4：含跨项目检测、拆解弹窗、二层密码弹窗集成） |
| **前端 useBomStudio** | `composables/useBomStudio.ts`（项目级 BOM 树管理、乐观锁、撤销/重做、postMessage 协议） |
| **前端 store** | `stores/bomStudio.ts`（viewMode/scope/breadcrumb/projectBOMTree） |
| **前端 API** | `api/bom-scope.ts`（三级 BOM CRUD + withOpPwd 头注入） |
| **前端组件** | `OperationPasswordDialog.vue` + `BomStudioShell.vue` + `BomStudioLeftPanel.vue` + `BomStudioRightPanel.vue` + `BomStudioToolbar.vue` + `studio/views/RelationGraphView.vue` + `studio/views/DecomposeView.vue` |
| **前端审计/一致性** | `BomAuditLogPanel.vue` + `ConflictResolutionModal.vue` + `ConsistencyPanel.vue` |
| **iframe 现有** | `bom-studio-v4/bom-studio-v4.html`（v4.4 最新，187KB，仍是 iframe 嵌入的薄壳） |

### 未落地 ❌（本计划重点，所有阶段都要落地才能算"打通"）

| 缺口 | 文件 | 影响 |
|---|---|---|
| **后端路由注入** | `router.go` L149 `NewProductionHandler(prodSvc)` 未注入 `bomvisual.Service` | `SetBOMVisualService` 调用不存在 |
| **后端可视化路由** | `router.go` L483-557 区间 | 4 个端点（`projects/:id/relationship-graph`、`canvas-graph/:id`、`exploded-parts/:id`、`seed-demo-data`）零注册 |
| **后端 seed handler** | `api/handler/bom_seed_handler.go` | 缺失 |
| **后端可视化 handler 已存在但未挂载** | `api/handler/bom_visual_handler.go` | 3 个端点函数体就绪但路由未挂 |
| **前端可视化 API** | `api/bom-visual.ts` | 缺失，前端组件无数据源 |
| **前端关系图组件** | `components/bom/BomRelationshipGraph.vue` | 缺失（`RelationGraphView.vue` 是 iframe 内视图） |
| **前端 3D 拆解图组件** | `components/bom/BomExplodedView3D.vue` | 缺失（`DecomposeView.vue` 是 iframe 内视图） |
| **前端空状态** | `components/bom/EmptyStateWithSeed.vue` | 缺失 |
| **前端 BomStudioView 集成** | `views/production/BomStudioView.vue` | 缺 toolbar 关系图/3D 按钮 + viewMode 切换 + 空状态渲染 |
| **前端安全 API** | `api/bom-safety.ts` | 缺失（指向 `/bom-guard/*` 而非旧 `/bom-safety`） |
| **前端草稿 store** | `stores/bomDraft.ts` | 缺失 |
| **前端安全 store** | `stores/bomSafety.ts` | 缺失 |
| **前端审批弹窗** | `components/bom/ApprovalChainDialog.vue` | 缺失 |
| **前端沙箱预览弹窗** | `components/bom/SandboxPreviewDialog.vue` | 缺失 |
| **前端 useBomStudio 接入安全链路** | `composables/useBomStudio.ts` | saveBOM 仍只走 iframe postMessage，未走 `/bom-guard/operations/session/*` |
| **iframe 硬编码** | `bom-studio-v4/bom-studio-v4.html` | `BOM_DATA`/`createCameraModel`/`createParkModel` 仍在 |

---

## 一、阶段 P1 — 后端路由打通（前置：必须先完成，前端才有数据）

### P1.1 修改 `backend-go/internal/api/handler/production.go`

**路径**：`backend-go/internal/api/handler/production.go`

**变更**：确认 `ProductionHandler.vis *bomvisual.Service` 字段、`NewProductionHandler` 工厂已支持注入、`SetBOMVisualService` 方法就绪（如 v1 计划所述）。

**验证**：
```bash
grep -n "bomvisual" backend-go/internal/api/handler/production.go
grep -n "SetBOMVisualService" backend-go/internal/api/handler/production.go
```

### P1.2 修改 `backend-go/internal/api/handler/bom_visual_handler.go`

**路径**：`backend-go/internal/api/handler/bom_visual_handler.go`

**变更**：补全 3 个端点（已存在则跳过）：
- `GetProjectRelationshipGraph(c *gin.Context)` — 调 `h.vis.BuildProjectGraph(ctx, projectID)`
- `GetCanvasGraph(c *gin.Context)` — 调 `h.vis.BuildBOMGraph(ctx, bomID)`
- `GetExplodedParts(c *gin.Context)` — 调 `h.vis.BuildExplodedParts(ctx, bomID)`
- `SetBOMVisualService(svc *bomvisual.Service)` 注入器

**注意**：若需 `SeedDemoData` 端点（`POST /bom-scope/seed-demo-data`），新建 `bom_seed_handler.go`：
```go
func (h *ProductionHandler) SeedDemoData(c *gin.Context) {
    userID := middleware.GetUserID(c)
    role := middleware.GetUserRole(c)
    if role != "admin" {
        response.Error(c, 403, 403, "需要 admin 角色")
        return
    }
    res, err := h.vis.SeedDemoData(c.Request.Context(), model.ID(userID))
    if errors.Is(err, bomvisual.ErrMainDBNotEmpty) {
        response.Error(c, 409, 409, "主库已有 BOM 数据")
        return
    }
    if err != nil { response.Error(c, 500, 500, err.Error()); return }
    response.OK(c, res)
}
```

### P1.3 修改 `backend-go/internal/api/router/router.go`

**路径**：`backend-go/internal/api/router/router.go`

**变更 A**（L149 之后附近）：
```go
// 注入可视化服务到 ProductionHandler
visSvc := bomvisual.NewService(deps.DB)
production.SetBOMVisualService(visSvc)
```

**变更 B**（L547 之后、进入 `sensitive` 之前）：
```go
// 可视化与种子数据（只读 + 一键导入）
bomScope.GET("/projects/:projectId/relationship-graph", production.GetProjectRelationshipGraph)
bomScope.GET("/canvas-graph/:bomId", production.GetCanvasGraph)
bomScope.GET("/exploded-parts/:bomId", production.GetExplodedParts)
bomScope.POST("/seed-demo-data", middleware.RequireRole("admin"), production.SeedDemoData)
```

**import 补全**：在文件头部添加 `"github.com/manufacturing-base/backend-go/internal/service/bom_visual"`。

### P1.4 验证

```bash
cd backend-go
go build ./...
go test ./internal/api/handler/ -run TestBOMVisual
# 启动后 curl 测试：
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/bom-scope/projects/<id>/relationship-graph
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/bom-scope/canvas-graph/<id>
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/bom-scope/exploded-parts/<id>
```

---

## 二、阶段 P2 — 前端可视化 API + 组件（核心可见交付）

### P2.1 新建 `frontend-vue/src/api/bom-visual.ts`

```ts
import { request } from '@/api/request'

export interface GraphNode {
  id: string; code: string; name: string; level: string
  bom_id: string; item_count: number
  x: number; y: number; w: number; h: number; color: string
  meta?: Record<string, unknown>
}
export interface GraphEdge { from: string; to: string; kind: string }
export interface GraphResult {
  mode: 'project' | 'bom'
  nodes: GraphNode[]; edges: GraphEdge[]
  width: number; height: number
}
export interface ExplodedPart {
  bom_item_id: string; item_no: string; name: string
  material_code: string; item_type: string
  position: [number, number, number]
  direction: [number, number, number]
  geometry: { shape: string; size: [number, number, number]; color: string } | null
  is_key: boolean; quantity: number; unit: string
}
export interface ExplodedResult {
  bom_id: string; bom_no: string; parts: ExplodedPart[]
  center: [number, number, number]
  bounds: [[[number, number, number], [number, number, number]]]
  mode: string
}
export interface SeedResult {
  projects: number; batches: number; products: number
  boms: number; items: number
}

export const bomVisualAPI = {
  getProjectRelationshipGraph: (projectId: string) =>
    request.get<GraphResult>(`/bom-scope/projects/${projectId}/relationship-graph`),
  getCanvasGraph: (bomId: string) =>
    request.get<GraphResult>(`/bom-scope/canvas-graph/${bomId}`),
  getExplodedParts: (bomId: string) =>
    request.get<ExplodedResult>(`/bom-scope/exploded-parts/${bomId}`),
  seedDemoData: () =>
    request.post<SeedResult>('/bom-scope/seed-demo-data', {}),
}
```

### P2.2 新建 `frontend-vue/src/components/bom/BomRelationshipGraph.vue`

**Props**：`{ projectId?: string; bomId?: string }`  
**Emit**：`'select' -> { id: string; level: string; bom_id: string }`

**核心实现**：
- watch 触发 `bomVisualAPI.getProjectRelationshipGraph(projectId)` 或 `getCanvasGraph(bomId)`
- **纯 SVG 自绘**（不引入 D3）：
  - `<svg viewBox="0 0 W H">` 宽高跟随数据自适应
  - `<g class="edges">` 贝塞尔三次曲线 `<path d="M x1 y1 C ... x2 y2" />`
  - `<g class="nodes">` 矩形 + 文字 + 角标 `{{item_count}}项`
  - 节点 `@click` → `emit('select', n)`
  - 选中节点：加 `filter: drop-shadow(...)` + 描边 3px
- 空数据 → 显示「暂无数据」空态
- 错误捕获 → 显示「加载失败，点重试」按钮
- 响应式：`min-width: 600px` + viewBox 自适应
- CSS 配色使用后端返回的 `node.color` 字段

### P2.3 新建 `frontend-vue/src/components/bom/BomExplodedView3D.vue`

**Props**：`{ bomId: string }`  
**Emit**：`'select' -> { bom_item_id: string }`

**核心实现**：
- 复用 `package.json` 中已安装的 `three` 与 `three/examples/jsm/controls/OrbitControls`
- `onMounted`：
  - `const scene = new THREE.Scene(); shallowRef + markRaw` 防响应式污染
  - `PerspectiveCamera(75, w/h, 0.1, 1000)` + `WebGLRenderer({ antialias: true, alpha: true })`
  - `OrbitControls` 启用阻尼
  - 光源：`AmbientLight(0xffffff, 0.6)` + `DirectionalLight(0xffffff, 0.8)`
  - 调 `bomVisualAPI.getExplodedParts(bomId)` → 遍历 `parts` 建 `Mesh`：
    - `shape === 'box'` → `BoxGeometry(s[0], s[1], s[2])`
    - `shape === 'cylinder'` → `CylinderGeometry(s[0], s[1], s[2], 32)`
    - `shape === 'sphere'` → `SphereGeometry(s[0], 32, 32)`
- 滑块控制拆解幅度：`<input type="range" min=0 max=1 step=0.01 v-model="explodeFactor" />`
  - 每个 part `mesh.position = basePos.clone().add(dir.clone().multiplyScalar(explodeFactor * 2))`
- 鼠标点击 part → 高亮 emissive + emit
- `onBeforeUnmount`：
  - `cancelAnimationFrame`
  - `renderer.dispose(); renderer.forceContextLoss()`
  - 遍历 meshes 释放 `geometry.dispose()` + `material.dispose()`
  - 释放 `controls.dispose()`
- 布局：CSS Grid `grid-template-columns: 1fr 320px`；`< 1024px` 堆叠单列
- 错误/空数据 → 降级 SVG 平面投影

### P2.4 新建 `frontend-vue/src/components/bom/EmptyStateWithSeed.vue`

**Emit**：`'seeded' -> SeedResult`

**核心实现**：
- 大图标 + 文案「📦 数据库暂无 BOM 数据」
- 副标题「请选择：创建第一个 BOM 或导入示例数据快速体验」
- 两个按钮：
  - 「🚀 一键导入示例数据」(主) → `bomVisualAPI.seedDemoData()` → 成功 toast + emit
  - 「➕ 新建项目」 → 跳 `/projects`（router.push）
- 守卫处理：
  - 409 主库已存在 → 隐藏导入按钮，显示绿色「数据库已就绪」徽章
  - 5xx → 红色错误条 + 重试
- 加载态：按钮显示 loading 圈 + 禁用

### P2.5 修改 `frontend-vue/src/views/production/BomStudioView.vue`

**路径**：`frontend-vue/src/views/production/BomStudioView.vue`

**变更 A**（template 主区）：
```vue
<main class="bom-studio-main">
  <!-- 空库空状态 -->
  <EmptyStateWithSeed
    v-if="showEmptyState"
    @seeded="onSeeded"
  />
  <!-- 关系图视图 -->
  <BomRelationshipGraph
    v-else-if="bomStore.viewMode === 'relation-graph'"
    :project-id="bomStore.currentProjectId"
    :bom-id="bomStore.currentBomId"
    @select="onGraphNodeSelect"
  />
  <!-- 3D 拆解图视图 -->
  <BomExplodedView3D
    v-else-if="bomStore.viewMode === 'explode-3d' && bomStore.currentBomId"
    :bom-id="bomStore.currentBomId"
    @select="onExplodedPartSelect"
  />
  <!-- 现有 iframe -->
  <BomStudioShell
    v-else
    ...
  />
</main>
```

**变更 B**（toolbar 集成）：在 `BomStudioToolbar` 内部加 2 个按钮（修改 `BomStudioToolbar.vue`）：
- 「🎨 关系图」 → emit `view-mode:relation-graph`
- 「💥 拆解图」 → emit `view-mode:explode-3d`

**变更 C**（script）：
```ts
const showEmptyState = computed(() => {
  return bomStore.projectBOMTree?.total_boms === 0 ||
    !bomStore.projectBOMTree
})

async function onSeeded() {
  await refreshProjectTree()
  message.success('已导入示例数据')
}

function onGraphNodeSelect(n: GraphNode) {
  if (n.bom_id) {
    bomStore.selectBOM(n.bom_id, n.level as BomScope)
    bomStore.viewMode = 'tree'  // 切回树视图并加载选中的 BOM
  }
}
```

**变更 D**（import 补全）：添加 `BomRelationshipGraph` / `BomExplodedView3D` / `EmptyStateWithSeed` 三个组件的 import。

### P2.6 修改 `frontend-vue/src/stores/bomStudio.ts`

**变更**：扩展 `viewMode` 类型：
```ts
export type BomViewMode = 'tree' | 'canvas2d' | 'view3d' | 'relation-graph' | 'explode-3d'
```

### P2.7 验证

```bash
cd frontend-vue
npm run test BomRelationshipGraph  # 新增单测
npm run test BomExplodedView3D
npm run test EmptyStateWithSeed
# 启动后浏览器手测：
# 1. 空库 → 进入 BOM Studio → 看到导入按钮 → 导入 → 18 个 BOM 出现
# 2. 切到关系图 → 看到 project→batch→product 三层
# 3. 选中一个产品 BOM → 切到 3D 拆解图 → 看到部件布局
```

---

## 三、阶段 P3 — iframe 硬编码清理（断绝 Demo 数据源头）

### P3.1 修改 `bom-studio-v4/bom-studio-v4.html`

**路径**：`bom-studio-v4/bom-studio-v4.html`

**删除项**（grep 验证 0 匹配）：
1. `const BOM_DATA = {...}`（约 L733）
2. `function createCameraModel()` 整段（60 行）
3. `function createParkModel()` 整段
4. `init3D()` 中 `scene.add(createCameraModel())` 等调用
5. `render2DCanvas()` 内部 `drawEdge/drawNode` 几何绘制逻辑 → 改为 postMessage 请求父窗口

**替换为 postMessage 协议**：
```js
// iframe 启动后
parent.postMessage({ type: 'bom-studio:ready-for-data' }, '*')

// 父窗口会回：
// { type: 'bom-studio:bom-data', bomId, data }
// { type: 'bom-studio:2d-graph', bomId, graph }
// { type: 'bom-studio:3d-parts', bomId, parts }

// iframe 内部：
window.addEventListener('message', (e) => {
  const m = e.data
  if (m.type === 'bom-studio:bom-data') populateBOMTree(m.data)
  if (m.type === 'bom-studio:2d-graph') render2DFromGraph(m.graph)
  if (m.type === 'bom-studio:3d-parts') build3DFromParts(m.parts)
})
```

**保留**：
- BOM 树渲染（`renderTree/createNodeElement`/拖拽/弹窗）
- iframe ↔ 父窗口 postMessage 双向通信
- `v4CurrentBOMId` / `currentBOM` 状态机

### P3.2 验证

```bash
grep -nE "BOM_DATA|createCameraModel|createParkModel|new THREE.BoxGeometry" bom-studio-v4/bom-studio-v4.html
# 预期：0 匹配（Three.js 应改为从 parts 数据构建）
# 父窗口现在承担所有数据推送
```

---

## 四、阶段 P4 — 安全链路前端 UI（后端服务已就绪）

### P4.1 新建 `frontend-vue/src/api/bom-safety.ts`

```ts
import { request } from '@/api/request'

function withOpPwd(op?: string) {
  return op ? { headers: { 'X-Operation-Password': op } } : {}
}

export const bomSafetyAPI = {
  // 会话生命周期
  openSession: (bomId: string, draft: any) =>
    request.post<{ session_id: string }>('/bom-guard/operations/session/open', { bom_id: bomId, draft }),
  applyEdit: (sessionId: string, edit: any) =>
    request.post(`/bom-guard/operations/session/${sessionId}/edit`, edit, withOpPwd(opPwd)),
  validate: (sessionId: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/validate`),
  // 备份
  createBackup: (sessionId: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/backup`),
  // 审批
  approvalRequest: (sessionId: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/approval-request`),
  approvalStep: (reqId: string, action: 'approve' | 'reject', comment?: string) =>
    request.post(`/bom-guard/operations/approval/${reqId}/step`, { action, comment }),
  approvalStatus: (reqId: string) =>
    request.get(`/bom-guard/operations/approval/${reqId}`),
  // 测试库 + 提交
  pushStaging: (sessionId: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/staging`),
  stagingReport: (sessionId: string) =>
    request.get(`/bom-guard/operations/session/${sessionId}/staging-report`),
  commit: (sessionId: string, opPwd: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/commit`, {}, withOpPwd(opPwd)),
  // 回滚
  rollback: (sessionId: string, reason: string) =>
    request.post(`/bom-guard/operations/session/${sessionId}/rollback`, { reason }),
  // 列表
  listSnapshots: (bomId: string) => request.get(`/bom-guard/operations/snapshots?bom_id=${bomId}`),
  listLogs: (bomId: string) => request.get(`/bom-guard/operations/logs?bom_id=${bomId}`),
  listRiskRules: () => request.get('/bom-guard/risk-rules'),
}
```

### P4.2 新建 `frontend-vue/src/stores/bomDraft.ts`

```ts
import { defineStore } from 'pinia'

export interface BomDraft {
  bomId: string
  scope: 'project' | 'batch' | 'product'
  baseVersion: number
  operations: Array<{ kind: string; payload: any; createdAt: string }>
  sessionId?: string
  changeRequestId?: string
  createdAt: string
  updatedAt: string
}

export const useBomDraftStore = defineStore('bomDraft', {
  state: () => ({
    drafts: {} as Record<string, BomDraft>,
  }),
  actions: {
    addOp(bomId: string, scope: BomDraft['scope'], op: { kind: string; payload: any }) {
      const now = new Date().toISOString()
      if (!this.drafts[bomId]) {
        this.drafts[bomId] = { bomId, scope, baseVersion: 0, operations: [], createdAt: now, updatedAt: now }
      }
      this.drafts[bomId].operations.push({ ...op, createdAt: now })
      this.drafts[bomId].updatedAt = now
      this.persist()
    },
    setSessionId(bomId: string, sessionId: string) {
      if (this.drafts[bomId]) { this.drafts[bomId].sessionId = sessionId; this.persist() }
    },
    setChangeRequestId(bomId: string, crId: string) {
      if (this.drafts[bomId]) { this.drafts[bomId].changeRequestId = crId; this.persist() }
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

### P4.3 新建 `frontend-vue/src/stores/bomSafety.ts`

```ts
import { defineStore } from 'pinia'

export interface ApprovalStep {
  step: string
  approver: string
  approved_at: string
  comment: string
  status: 'pending' | 'approved' | 'rejected'
}

export const useBomSafetyStore = defineStore('bomSafety', {
  state: () => ({
    currentChangeRequest: null as any,
    approvalSteps: [] as ApprovalStep[],
    stagingReport: null as any,
    pendingApprovalCount: 0,
  }),
  actions: {
    setChangeRequest(req: any) { this.currentChangeRequest = req },
    setApprovalSteps(steps: ApprovalStep[]) { this.approvalSteps = steps },
    setStagingReport(report: any) { this.stagingReport = report },
    reset() { this.currentChangeRequest = null; this.approvalSteps = []; this.stagingReport = null },
  },
})
```

### P4.4 新建 `frontend-vue/src/components/bom/ApprovalChainDialog.vue`

**核心**：
- 3 级审批进度条：① 部门负责人 ② 安全审计员 ③ 已完成
- 每级：审批人头像 + 时间 + 评论
- 当前级操作按钮：「批准」「拒绝」(reject 时弹 reason 输入)
- 关闭/取消/全部通过后 emit

### P4.5 新建 `frontend-vue/src/components/bom/SandboxPreviewDialog.vue`

**核心**：
- 显示受影响表 + 行数
- staging 报告：测试库校验结果（绿✓/红✗ + 错误明细）
- 「确认提交审核」按钮 → 触发 `bomSafetyAPI.approvalRequest(sessionId)`
- 「放弃本次编辑」按钮 → `bomSafetyAPI.rollback`

### P4.6 修改 `frontend-vue/src/composables/useBomStudio.ts`

**改造点**（在 `saveBOM` action 中接入）：
```ts
async function saveBOM(): Promise<{ success: boolean; reason?: string }> {
  const draft = buildDraftFromTree()  // 从 bomStudioStore 收集变更
  if (draft.operations.length === 0) { message.info('没有变更'); return { success: true } }

  // 1. 二层密码
  const opPwd = await requireOperationPassword('保存 BOM 修改')
  if (!opPwd) return { success: false, reason: 'cancelled' }

  // 2. 创建 guard 会话
  const session = await bomSafetyAPI.openSession(currentBomId, draft)
  bomDraft.setSessionId(currentBomId, session.session_id)

  // 3. 应用编辑
  for (const op of draft.operations) {
    await bomSafetyAPI.applyEdit(session.session_id, op)
  }

  // 4. 校验
  const validation = await bomSafetyAPI.validate(session.session_id)
  if (!validation.valid) {
    message.error('校验失败：' + validation.errors.join('; '))
    return { success: false, reason: 'validation_failed' }
  }

  // 5. 备份
  await bomSafetyAPI.createBackup(session.session_id)

  // 6. 推送测试库
  await bomSafetyAPI.pushStaging(session.session_id)
  const report = await bomSafetyAPI.stagingReport(session.session_id)
  bomSafety.setStagingReport(report)

  // 7. 沙箱预览（用户确认）
  const confirmed = await showSandboxPreviewDialog(report)
  if (!confirmed) {
    await bomSafetyAPI.rollback(session.session_id, '用户放弃')
    bomDraft.clearDraft(currentBomId)
    return { success: false, reason: 'user_cancelled' }
  }

  // 8. 提交审核
  const req = await bomSafetyAPI.approvalRequest(session.session_id)
  bomDraft.setChangeRequestId(currentBomId, req.change_request_id)

  // 9. 显示审批链
  await showApprovalChainDialog(req.change_request_id, opPwd)

  // 10. 审批通过后 commit
  await bomSafetyAPI.commit(session.session_id, opPwd)
  bomDraft.clearDraft(currentBomId)
  return { success: true }
}
```

### P4.7 验证

- 浏览器手测：尝试修改一个 BOM → 弹密码 → 弹沙箱预览 → 提交审核 → 模拟审批 → 提交
- 模拟拒绝：rollback 链路回滚主库无残留

---

## 五、阶段 P5 — 端到端集成测试

### P5.1 启动顺序

```bash
# 1. 数据库迁移
cd backend-go
go run cmd/migrate/main.go  # 应用 000060/000061/000062

# 2. 启动后端
go run cmd/server/main.go

# 3. 启动前端
cd ../frontend-vue
npm run dev

# 4. 打开浏览器 http://localhost:5173/bom-studio
```

### P5.2 测试用例（人工 + 自动化）

| # | 场景 | 预期 |
|---|---|---|
| 1 | 空库进入 BOM Studio | 看到「一键导入示例数据」按钮 |
| 2 | 点击导入 | 18 个 BOM 出现，3 项目 / 6 批次 / 18 产品 |
| 3 | 切到关系图 | 三层（项目蓝 / 批次绿 / 产品紫）正确渲染 |
| 4 | 点击产品节点 | 切回树视图并加载该 BOM |
| 5 | 切到 3D 拆解图 | Three.js 场景渲染，拖动 orbit 正常 |
| 6 | 修改物料 → 保存 | 弹密码 → 沙箱预览 → 提交审核 → commit |
| 7 | 中途拒绝 | 弹拒绝原因 → 主库无变化 |
| 8 | 提交成功 | 主库更新 + 审计日志记录 |
| 9 | 回滚测试 | 用旧 snapshot 回滚 → 主库恢复到指定版本 |
| 10 | iframe 内硬编码检查 | grep 0 匹配 |

### P5.3 文档同步

- 更新 `.trae/documents/bom-studio-data-linkage-visualization-safety-execution-plan.md` → 标记 v2 已落地
- 新增 `.trae/documents/bom-studio-data-linkage-visualization-safety-delivery-v2.md` → 交付报告
- 同步 `project_memory.md` 追加本计划执行结果

---

## 六、执行顺序（每日可推进的顺序）

| Day | 任务 | 关键产出 |
|---|---|---|
| Day 1 | P1.1-P1.4 | 4 个端点 curl 测试通过 |
| Day 2 | P2.1-P2.4 | 3 个组件 + API 客户端 |
| Day 3 | P2.5-P2.7 | BomStudioView 集成完成 + 单测 |
| Day 4 | P3.1-P3.2 | iframe 硬编码 0 匹配 |
| Day 5 | P4.1-P4.5 | 5 个前端文件 |
| Day 6 | P4.6-P4.7 | useBomStudio 安全链路 + 单测 |
| Day 7 | P5.1-P5.3 | E2E 测试 + 文档 |

---

## 七、关键决策（已确认，无歧义）

1. **可视化画布放 Vue 端**（不用 iframe 内 three.js）
2. **二层密码每次操作都输**（不存 token）
3. **测试库 = 同一 MySQL 独立 schema**（如 `manufacturing_test`）
4. **多级审批 = 3 级**（部门 → 审计 → 完成）
5. **空库引导 = 空状态 + 一键导入按钮**

## 八、风险与回退

| 风险 | 应对 |
|---|---|
| bomguard 服务依赖未启动 | router.go 已 try-init，启动失败仅 warn |
| seed 失败（materials 表空） | 引导提示先导入物料基础数据 |
| 3D 拆解图浏览器不兼容 | 降级到 SVG 平面投影 |
| iframe 薄壳化导致父-子通信链路过深 | 保留 iframe 作为过渡期方案，postMessage 协议化 |
