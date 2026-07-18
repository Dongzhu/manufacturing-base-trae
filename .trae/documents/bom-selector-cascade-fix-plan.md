# BOM Studio 重构计划：移除 iframe + 响应式布局 + 选择器级联修复

> 依据最新约束：页面布局严禁使用 iframe，必须采用响应式设计（Flexbox / CSS Grid / Media Queries），并优化视觉与交互体验。

## 1. 摘要

当前 BOM Studio 通过 `iframe` 嵌入 `bom-studio-v4.html`（约 191KB 原生 JS + three.js），导致：
- 布局隔离，难以实现响应式与统一视觉。
- 主应用与 V4 编辑器通过 `postMessage` 通信，项目/产品/BOM 选择器无法自然级联。
- 项目 BOM 树内联占用主内容区。

本计划分三个阶段：
1. **预备阶段（本次可落地）**：修复宿主侧项目选择器级联、跨项目提醒、BOM 树悬浮布局；同步为 iframe 内部补齐项目过滤参数，作为过渡。
2. **组件化迁移阶段**：将 `bom-studio-v4.html` 拆分为 Vue 组件，彻底移除 iframe。
3. **响应式深化阶段**：全面应用 Flexbox / Grid / Media Queries，优化色彩、字体、动画、触控交互。

## 2. 当前架构分析

### 2.1 宿主：`frontend-vue/src/views/production/BomStudioView.vue`
- 使用 `iframe` 加载 `/bom-studio-v4/bom-studio-v4.html`。
- 项目选择器切换后调用 `switchProject()` 加载项目 BOM 树。
- 项目 BOM 树以内联 `project-tree-panel` 渲染，`max-height: 280px`，挤压 iframe。
- 与 iframe 通过 `postMessage` 交换 `bom-studio:select`、`bom-studio:project-tree` 等消息。

### 2.2 iframe 内：`bom-studio-v4/bom-studio-v4.html`
- 原生 JS 实现，功能模块包括：
  - 选择器：`scopeSelect` → `productSelect` → `bomSelect`
  - BOM 树渲染：`renderTree`、`renderTreeNodes`
  - 2D 画布：`render2DCanvas`、`setupCanvasEvents`
  - 3D 渲染：`init3D`、`add3DPart`、`updateExplode`（three.js）
  - 物料库：`v4RenderMaterialLibrary`
  - 工艺路线：`v4RenderProcessLibrary`
  - 差异对比：`renderDiffView`
  - 导入/导出：`exportBOM`、`ImportBOMFromFile`
  - 撤销/重做、子系统、属性面板、校验等
- 与宿主通过 `postMessage` 通信。

### 2.3 后端 API
- `GET /api/v1/production/products` 不支持 `project_id` 过滤。
- `GET /api/v1/production/products/:id/boms` 已支持 `project_id` 过滤，但前端未传参。
- `GET /api/v1/bom-scope/project/:projectId/tree` 已按项目返回完整 BOM 树。
- `GET /api/v1/bom-scope/projects/options` 已存在。

## 3. 阶段一：预备修复（不依赖 iframe 移除）

目标：在 iframe 仍存在时，先解决数据隔离、级联、悬浮布局问题，为后续组件化做准备。

### 3.1 后端：产品列表支持按项目过滤
- **文件**：`backend-go/internal/service/production/service.go`
  - 修改 `listProductsDB(ctx, q)`：当 `q.ProjectID` 非空且非 `"all"` 时，增加 `Where("project_id = ?", q.ProjectID)`。
- **文件**：`backend-go/internal/pkg/query/query.go`
  - 确认/扩展 `query.Page` 增加 `ProjectID string` 字段。
- **文件**：`backend-go/internal/api/handler/production.go`
  - 修改 `ListProducts`：读取 `c.Query("project_id")` 并传入分页参数。

### 3.2 宿主侧：项目 BOM 树改为悬浮弹出
- **文件**：`frontend-vue/src/views/production/BomStudioView.vue`
  1. 移除内联 `project-tree-panel`。
  2. 在 `version-switcher` 中增加“项目 BOM 树 📋”触发按钮。
  3. 使用 `naive-ui NPopover`（参考 `ProjectScopeTreeSelect.vue`）包裹按钮，弹出树面板。
  4. 面板参数：
     - `placement="bottom-start"`
     - `:z-index="1000"`
     - `max-height: 60vh`
     - `width: 520px`
  5. 复用原有树节点、面包屑、拆解按钮、刷新逻辑。

### 3.3 宿主侧：拆解选项按当前项目过滤
- **文件**：`frontend-vue/src/views/production/BomStudioView.vue`
  - `loadBatchOrProductOptions` 增加 `project_id` 参数：
    - 批次：`/api/v1/projects/batches?project_id=${currentProjectId}`
    - 产品：`/api/v1/production/products?project_id=${currentProjectId}&page=1&page_size=200`

### 3.4 iframe 内部过渡：补齐项目过滤
- **文件**：`bom-studio-v4/bom-studio-v4.html`
  1. 新增全局变量 `v4CurrentProjectId`。
  2. 修改 `v4LoadProducts(projectId = '')`：带 `project_id` 参数请求。
  3. 修改 `v4LoadBOMsFor(productId, projectId = '')`：带 `project_id` 参数请求。
  4. 新增 `onProjectChange(projectId)`：设置项目、清空产品/BOM 下拉、重载产品列表。
  5. 修改 `onScopeChange(scope)`：根据 scope 禁用/启用产品/BOM 下拉，并清空非法数据。
  6. 修改消息监听：处理宿主发送的 `bom-studio:project-context`，调用 `onProjectChange`。
  7. 无项目上下文时，不再自动加载 `BOM_DATA`，显示“请选择项目”。

### 3.5 宿主侧：跨项目提醒
- **文件**：`frontend-vue/src/views/production/BomStudioView.vue`
  - 监听 iframe 返回的 `bom-studio:bom-loaded`。
  - 若返回的 BOM 所属项目与 `currentProjectId` 不一致，弹出确认对话框，让用户选择“修正到当前项目”或“保留并切换项目”。

## 4. 阶段二：V4 组件化迁移（移除 iframe）

### 4.1 目标架构

```
BomStudioView.vue
├── BomStudioToolbar.vue          # 顶部工具栏（项目/scope/产品/BOM 选择器）
├── BomStudioTreePopover.vue      # 项目 BOM 树悬浮面板
├── BomStudioCanvas.vue           # 2D/3D 画布容器
├── BomStudioSidebar.vue          # 左侧物料库/子系统/工艺库
├── BomStudioPropertyPanel.vue    # 右侧属性面板
├── BomStudioModals.vue           # 拆解/子系统/物料/工艺弹窗
└── useBomStudioEngine.ts         # 状态与业务逻辑（替代 postMessage）
```

### 4.2 组件拆分策略

按“数据驱动”原则，将 `bom-studio-v4.html` 中的功能映射为 Vue 组件：

| 原 HTML 函数/模块 | 目标 Vue 组件/Composable |
|---|---|
| `v4LoadProducts`, `v4LoadBOMsFor`, 选择器 | `BomStudioToolbar.vue` + `useBomStudioData.ts` |
| `renderTree`, `renderTreeNodes` | `BomTree.vue`（递归组件） |
| `render2DCanvas`, `setupCanvasEvents` | `Canvas2DView.vue` + `useCanvas2D.ts` |
| `init3D`, `add3DPart`, `updateExplode` | `Canvas3DView.vue` + `useThreeJS.ts` |
| `v4RenderMaterialLibrary` | `MaterialLibrary.vue` |
| `v4RenderProcessLibrary` | `ProcessLibrary.vue` |
| `renderDiffView` | `BomDiffView.vue` |
| `exportBOM`, `ImportBOMFromFile` | `BomImportExport.vue` + API 调用 |
| `openAddSubsystemModal` | `SubsystemModal.vue` |
| `openMaterialModal` | `MaterialModal.vue` |
| `openProcessLibraryPanel` | `ProcessPanel.vue` |
| 撤销/重做/保存 | `useBomStudioHistory.ts` |
| 属性面板 `renderProps` | `PropertyPanel.vue` |

### 4.3 状态管理方案

使用 Pinia Store 或 Vue Composable 集中管理：

```typescript
// stores/bomStudio.ts 或 composables/useBomStudioEngine.ts
interface BomStudioState {
  currentProjectId: string | null
  currentScope: 'project' | 'batch' | 'product'
  currentProductId: string | null
  currentBOMId: string | null
  currentBOM: BOMNode | null
  tree: BOMNode[]
  selectedNodeId: string | null
  dirty: boolean
  lockVersion: number
  undoStack: Operation[]
  redoStack: Operation[]
}
```

- 所有组件通过 Pinia Store 共享状态，彻底替代 `postMessage`。
- API 调用统一封装到 `useBomStudioAPI.ts`。

### 4.4 3D/Canvas 集成

- 保留 three.js，但封装为 Vue 组合式函数：
  - `useThreeJS(containerRef)`：初始化渲染器、场景、相机、控制器。
  - `useCanvas2D(svgRef)`：初始化 SVG 画布、拖拽、缩放。
- 组件卸载时正确释放 WebGL 上下文与事件监听。

### 4.5 通信替代

- 移除所有 `postMessage` 逻辑。
- 宿主与编辑器组件通过 Pinia Store / props / emits 直接通信。
- 保留 `useBomStudio.ts` 作为对外统一接口，但内部改为调用 Store 而非 `frameRef.contentWindow.postMessage`。

### 4.6 迁移步骤

1. **搭建组件骨架**：创建 `BomStudioCanvas.vue`、`BomStudioToolbar.vue`、`BomStudioSidebar.vue`、`BomStudioPropertyPanel.vue`。
2. **迁移状态**：将 `v4CurrentScope`、`v4CurrentProductId`、`v4CurrentBOMId`、`currentBOM` 等迁移到 Pinia Store。
3. **迁移 API 层**：将 `v4LoadProducts`、`v4LoadBOMsFor`、`v4LoadBOMTree` 等封装为 TS API 函数。
4. **迁移 BOM 树渲染**：将 `renderTree` 改为递归 `BomTree.vue` 组件。
5. **迁移 2D 画布**：将 SVG 画布逻辑封装为 `useCanvas2D`。
6. **迁移 3D 渲染**：将 three.js 逻辑封装为 `useThreeJS`。
7. **迁移物料库/工艺库/属性面板/弹窗**。
8. **替换 iframe**：`BomStudioView.vue` 直接使用组件组合，删除 `iframe` 与 `iframeKey`。
9. **清理 `bom-studio-v4.html`**：保留为参考或归档，生产环境不再使用。

## 5. 阶段三：响应式与体验优化

### 5.1 响应式布局

- **文件**：`frontend-vue/src/views/production/BomStudioView.vue` 及子组件
- 技术栈：
  - CSS Grid 定义主布局区域：`toolbar` / `sidebar` / `canvas` / `property-panel`。
  - Flexbox 处理内部组件排列。
  - CSS 变量管理尺寸：`--studio-toolbar-height`、`--studio-sidebar-width` 等。
  - Media Queries 断点：
    - `>=1280px`：桌面完整三栏
    - `1024px-1279px`：平板，收缩侧边栏
    - `<1024px`：移动端，侧边栏变为底部抽屉或标签页

### 5.2 视觉优化

- 统一使用现有设计系统变量（`--bg-*`, `--text-*`, `--accent`, `--border`）。
- 优化层次：工具栏 > 悬浮面板 > 侧边栏 > 画布。
- 字体：统一使用系统无衬线字体，代码区域使用等宽字体。
- 动画：
  - 悬浮面板使用 `transform` + `opacity` 过渡。
  - 树节点展开使用 `height` 动画或 Vue `<TransitionGroup>`。
  - 按钮/节点悬停使用 150ms 背景色过渡。

### 5.3 体验优化

- 加载速度：
  - three.js 改为异步按需加载（`import('three')`）。
  - 物料库分页/虚拟滚动。
- 交互反馈：
  - 所有可点击元素有 hover/active 状态。
  - 保存/加载/校验操作显示 Toast。
- 导航便捷性：
  - 面包屑始终可见。
  - 悬浮 BOM 树快速跳转。
- 内容可读性：
  - 树节点字号不小于 12px，触控设备不小于 14px。
  - 高对比度模式支持。
- 操作流畅性：
  - Canvas 缩放使用 `requestAnimationFrame`。
  - 大数据量 BOM 树使用虚拟滚动。

## 6. 关键决策

- **iframe 移除方式**：组件化迁移而非简单内嵌 HTML，确保状态共享与响应式。
- **状态管理**：使用 Pinia Store 替代 postMessage，简化通信。
- **阶段划分**：先修复宿主侧逻辑（阶段一），再组件化（阶段二），最后响应式打磨（阶段三），降低风险。
- **3D 保留**：继续沿用 three.js，但封装为 Vue Composable，避免全局污染。
- **旧文件处理**：`bom-studio-v4.html` 归档到 `public/legacy/` 或保留根目录但标记废弃，不直接删除。

## 7. 验证步骤

### 阶段一
1. 后端 `ListProducts` 按 `project_id` 过滤生效。
2. 切换项目后，iframe 内产品/BOM 下拉仅显示当前项目数据。
3. 切换 BOM 级别后，次级选择器清空或重载为合法数据。
4. 项目 BOM 树以悬浮面板弹出，不占用 iframe 高度。
5. 跨项目加载时宿主弹出提醒。

### 阶段二
1. `BomStudioView.vue` 不再包含 `iframe`。
2. 所有原 V4 功能在 Vue 组件中可用。
3. `postMessage` 全部移除。
4. 测试覆盖核心组件。

### 阶段三
1. 在 1920x1080、1366x768、768x1024、375x812 等分辨率下布局正常。
2. 触控设备上按钮/节点可点击区域不小于 44x44px。
3. 性能：BOM 1000+ 节点时渲染流畅。

## 8. 涉及文件

### 阶段一
- `backend-go/internal/service/production/service.go`
- `backend-go/internal/pkg/query/query.go`
- `backend-go/internal/api/handler/production.go`
- `frontend-vue/src/views/production/BomStudioView.vue`
- `frontend-vue/src/composables/useBomStudio.ts`
- `bom-studio-v4/bom-studio-v4.html`
- 相关测试文件

### 阶段二（新增/重构）
- `frontend-vue/src/views/production/BomStudioView.vue`（移除 iframe）
- `frontend-vue/src/components/bom-studio/BomStudioToolbar.vue`
- `frontend-vue/src/components/bom-studio/BomStudioTreePopover.vue`
- `frontend-vue/src/components/bom-studio/BomStudioCanvas.vue`
- `frontend-vue/src/components/bom-studio/BomStudioSidebar.vue`
- `frontend-vue/src/components/bom-studio/BomStudioPropertyPanel.vue`
- `frontend-vue/src/components/bom-studio/BomStudioModals.vue`
- `frontend-vue/src/components/bom-studio/BomTree.vue`
- `frontend-vue/src/components/bom-studio/Canvas2DView.vue`
- `frontend-vue/src/components/bom-studio/Canvas3DView.vue`
- `frontend-vue/src/composables/useBomStudioEngine.ts`
- `frontend-vue/src/composables/useThreeJS.ts`
- `frontend-vue/src/composables/useCanvas2D.ts`
- `frontend-vue/src/stores/bomStudio.ts`
- `frontend-vue/src/api/bom-studio.ts`（统一 V4 API）

### 阶段三
- 上述组件的响应式样式调整
- 新增/调整 CSS 变量文件

## 9. 风险与回退

- **风险**：`bom-studio-v4.html` 功能复杂，组件化过程中可能引入回归。
- **缓解**：
  - 阶段一保持 iframe 可用，确保业务不中断。
  - 阶段二采用功能对照表，逐项验证。
  - 保留 git 分支，随时可回退到 iframe 版本。
- **风险**：three.js 在 Vue 组件中性能下降。
- **缓解**：使用 `markRaw` 避免 three.js 对象被 Vue 代理；按需加载；卸载时释放资源。

## 10. 建议的下一步

由于用户选择“先制定迁移方案”，本计划即为方案文档。建议接下来：
1. 确认本方案后，先实施 **阶段一**（低风险、见效快）。
2. 阶段一验证通过后，启动 **阶段二** 组件化迁移，按模块分批交付。
3. 阶段二完成后，进行 **阶段三** 响应式与体验优化。
