# BOM Studio 完整组件化迁移与数据联动修复计划

## Context（背景）

当前 BOM Studio 通过 `iframe` 嵌入 `bom-studio-v4/bom-studio-v4.html`（196KB 原生 JS + three.js），存在严重的数据联动断层：项目级 BOM 无法加载进画布、切换作用域会重载 iframe 丢上下文、拆解后无反馈、画布只有单 BOM 物料网格而无三级关系图/拆解图。同时用户要求：彻底移除 iframe、移除所有 Demo/Mock/硬编码数据、BOM 写回/删除前需二层防篡改密码验证、所有数据从数据库同步读写。

本计划分 5 个阶段增量交付，从基础设施+联动修复（见效快）到最终移除 iframe（彻底重构），每阶段可独立验证与回退。

## 已识别的 8 个数据联动断层（根因）

| # | 断层 | 位置 | 根因 |
|---|---|---|---|
| 1 | `switchScope` 递增 `iframeKey` 重载 iframe，`onIframeLoad` 不恢复 projectId/BOMId | useBomStudio.ts L156-162, L469-483 | iframe 架构 |
| 2 | `bom-studio:select` 处理器在 `scope==='project'` 时跳过 bomId | bom-studio-v4.html L2319 | 项目级 BOM 永远加载不进画布 |
| 3 | `setScope` 发 `bom-studio:scope`，iframe 无此 case | useBomStudio.ts L125, html L2260 | 作用域切换 iframe 侧不生效 |
| 4 | 拆解后只刷树，不选中新 BOM、不通知画布、不更新面包屑 | BomStudioView.vue L373-402 | 拆解无反馈 |
| 5 | `render2DCanvas` 只画单 BOM 子系统→物料网格 | bom-studio-v4.html L3207-3304 | 缺关系图、拆解图 |
| 6 | 项目级 BOM 可能无 items，画布空白 | bom-studio-v4.html L1587+ | 项目级画布空白 |
| 7 | `onSelectBOM` 调 `switchScope` 重载 iframe，scope 状态不同步 | BomStudioView.vue L256-275 | 选择器禁用/启用错乱 |
| 8 | BOM 保存后不刷新项目树 item_count | useBomStudio.ts L504-512 | 树项数过期 |

**根治方式**：用 Pinia store（全局单例）替代所有 postMessage（实例级双向同步），让数据流变为单向闭环：store → API → 后端校验+二层密码 → 数据库 → store → 所有视图自动响应。

## 关键架构事实（已调研确认）

- **两个 iframe 宿主**：[BomStudioView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomStudioView.vue)（全屏项目级管理）、[BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue)（嵌入式编辑器），都加载同一 html
- **composable**：[useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts)（759行，管理所有 postMessage）
- **后端 API 齐全**：[router.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go) L455-539，含 CRUD/继承/组装/覆盖/批量项/校验/版本/乐观锁/撤销重做，但仅经 `RequireModule` 中间件，**无二层密码**
- **树结构 API**：`GET /bom-scope/project/:projectId/tree` 返回 `ProjectBOMTree`（[bom_lineage_service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_lineage_service.go) L162-179），含 `ProjectBOMNode{BOM, Level, ItemCount, SubsystemCount, Children, HasChildren, ParentBOMID}`
- **User 模型**（[models.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/models.go) L25-36）：`ID, OrgID, Username, PasswordHash, DisplayName, Email, IsActive, LastLoginAt, Roles` — **无二层密码字段**
- **密码哈希**：[auth/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/auth/service.go) L65 `bcrypt.CompareHashAndPassword`，L352 `HashPassword`
- **硬编码 Demo 数据**：`BOM_DATA` 定义于 [bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html) L733，L2457 引用 `deepClone(BOM_DATA[key])`
- **localStorage 回退**：[useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) L210-225 `loadAllMeta` 失败回退到 localStorage
- **最新 migration 编号**：031，新增应为 032

## 目标组件树（最终形态）

```
BomStudioShell.vue                    壳组件，两个宿主共用，props: mode/showProjectSelector
├── BomStudioToolbar.vue              顶栏：项目/作用域选择器、视图切换、撤销重做、保存校验
├── BomStudioLeftPanel.vue
│   ├── BomStructureTree.vue          BOM 结构树
│   ├── BomSummaryCards.vue           统计卡片
│   └── MaterialLibraryPanel.vue      物料库（分类/搜索/收藏/最近）
├── BomStudioCenterPanel.vue          视图切换容器（store.viewMode）
│   ├── views/StructureTreeView.vue   结构树视图
│   ├── views/Canvas2DView.vue        2D 画布（子系统→物料网格，SVG 响应式）
│   ├── views/RelationGraphView.vue   ★新增 关系图：项目→批次→产品三级层次
│   ├── views/DecomposeView.vue       ★新增 拆解图：父子 BOM 拆解过程+物料对比
│   ├── views/ThreeDView.vue          3D 组装视图（three.js + markRaw）
│   ├── views/ProcessRouteView.vue    工艺路线
│   └── views/DiffView.vue            EBOM/MBOM 对比
├── BomStudioRightPanel.vue
│   ├── PropsPanel.vue                属性面板
│   ├── CostPanel.vue                 成本分析
│   └── RelationPanel.vue             关联信息
├── modals/*.vue                      拆解/子系统/物料/校验/反查弹窗
└── OperationPasswordDialog.vue       ★新增 二层密码验证弹窗
```

## 状态管理方案

新建 [stores/bomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomStudio.ts) Pinia store，替代所有 postMessage：

- **State**：scope, currentProjectId, currentBomId, projectBOMTree, currentBOM, currentBOMTree, currentSubsystems, selectedNodeId, dirty, viewMode, lockVersion, lockState, undoStack, redoStack, breadcrumb, materialCategories/recentMaterials/favoriteMaterials, validationIssues
- **Getters**：bomItemCount, canUndo, canRedo, currentScopeBOMs
- **Actions**：switchProject, selectBOM(bomId, scope), switchScope(不重载), switchView, selectNode, addNode/updateNode/deleteNode/moveNode, decompose, saveBOM(触发二层密码), undo/redo, refreshProjectTree, validateBOM

数据流闭环：`action → bomScopeAPI → 后端校验+二层密码 → DB → 返回 → 更新 state → 所有视图响应式更新`

## 实施阶段

### 阶段一：基础设施 + 数据联动修复（核心见效，不改变 iframe 架构）

**目标**：建立 Pinia store，修复 8 个断层，iframe 仍保留但通过 store 驱动。

**新增**：
- `frontend-vue/src/stores/bomStudio.ts` — Pinia store

**修改**：
- [useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) — 过渡期 store/postMessage 双写：每个 action 同时更新 store 和发 postMessage
  - 修复断层 #1：`switchScope` 不再递增 `iframeKey`，改为只更新 store + 发 `bom-studio:scope` 消息
  - 修复断层 #8：`bom-studio:saved` handler 中调用 `store.refreshProjectTree()`
- [BomStudioView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomStudioView.vue) —
  - 修复断层 #7：`onSelectBOM` 不再调 `switchScope`，改为调 `store.selectBOM(bom.id, level)`
  - 修复断层 #4：`confirmDecompose` 完成后调 `store.selectBOM(newBomId, targetLevel)` + 更新面包屑 + 切换到关系图视图
  - `onIframeLoad` 补发项目上下文与当前 BOM（修复断层 #1 的上下文丢失）
- [bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html) —
  - 修复断层 #2：L2319 移除 `v4CurrentScope !== 'project'` 条件，项目级 BOM 也走 `onBOMChange`
  - 修复断层 #3：L2260 新增 `case 'bom-studio:scope':` 调用 `onScopeChange(msg.scope)`

**验证**：
1. 选项目 → BOM 树加载 → 选项目级 BOM 节点 → 画布显示物料（断层 #2 修复）
2. 切作用域 project/batch/product → iframe 不重载 → 画布正确更新（断层 #1,#3,#7 修复）
3. 拆解 BOM → 新 BOM 自动选中 → 画布更新 → 面包屑更新 → 树刷新（断层 #4 修复）
4. 保存 BOM → 树 item_count 更新（断层 #8 修复）

### 阶段二：二层防篡改密码 + Mock 数据清理

**目标**：实现二层密码机制，清理所有 Demo/Mock/硬编码数据。

**新增**：
- `backend-go/database/migrations/032_user_operation_password.sql` — `ALTER TABLE users ADD COLUMN operation_password_hash VARCHAR(255) DEFAULT ''`
- `backend-go/internal/api/middleware/operation_password.go` — `RequireOperationPassword` 中间件，从 `X-Operation-Password` 头读密码，调 `authSvc.VerifyOperationPassword`
- `frontend-vue/src/components/OperationPasswordDialog.vue` — naive-ui NModal 密码输入弹窗

**修改后端**：
- [models.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/models.go) L25-36 — User 新增 `OperationPasswordHash string \`gorm:"size:255" json:"-"\``
- [auth/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/auth/service.go) L352 附近 — 新增 `VerifyOperationPassword(ctx, userID, password)`（复用 bcrypt.CompareHashAndPassword）、`SetOperationPassword(ctx, userID, password)`
- [router.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go) L455 — bomScope 内新建 sensitive 子组，挂 `RequireOperationPassword`，覆盖：所有 PUT/DELETE BOM、POST 拆解(createBatchBOM/createProductBOM)、POST/DELETE inherit、batch-delete items、versions/rollback、audit-logs/restore
- 新增 auth 路由：`PUT /auth/operation-password`（设置/修改，需先验登录密码）、`POST /auth/operation-password/verify`（验证）

**修改前端**：
- [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts) — 敏感操作 API 方法添加可选 `operationPassword?: string` 参数，通过 `X-Operation-Password` 头发送
- store 的 `saveBOM/decompose/deleteBOM` action 在调用敏感 API 前抛出需要密码的信号，由组件弹 `OperationPasswordDialog`
- 用户设置页新增操作密码设置入口

**Mock 清理**：
- [bom-studio-v4.html](file:///d:/dev/manufacturing-base-trae/bom-studio-v4/bom-studio-v4.html) L733 — 删除 `const BOM_DATA = {...}` 整段及所有引用（L2457 `deepClone(BOM_DATA[key])` 改为从 store/API 获取）
- [useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) L210-225 — 删除 localStorage 回退，API 失败时设 `metaError` 并显示错误提示
- `backend-go/database/test_data_*.sql` 移至 `backend-go/database/seed/` 子目录，文件头加 WARNING 注释，`cmd/initdb` 添加 `--seed` flag 显式控制

**验证**：
- 未设操作密码时敏感操作提示"请先设置"
- 设置密码后保存 BOM 需输入密码，错误则拒绝，正确则成功
- BOM_DATA 删除后 iframe 不再显示 demo 数据
- localStorage 回退移除后 API 失败显示错误而非假数据

### 阶段三：Vue 组件迁移 — 低风险模块 ✅ 已完成

**目标**：迁移右面板/左面板/工具栏/弹窗，建立组件化基础。

**已完成组件**（`frontend-vue/src/views/bom/components/studio/` 下）：
- ✅ `BomStudioShell.vue` — CSS Grid 三栏布局壳组件（280px/1fr/320px），响应式断点 1280px/1024px，可折叠左右面板，通过 `frameRefSetter` 函数 ref 桥接 composable 的 postMessage
- ✅ `BomStudioToolbar.vue` — 顶栏：项目选择器/作用域/视图模式/面包屑/撤销重做/校验/保存/返回
- ✅ `BomStudioLeftPanel.vue` — 三级 BOM 结构树侧边栏（项目→批次→产品），选中高亮，拆解按钮
- ✅ `BomStudioRightPanel.vue` — 属性/成本/关系三标签页，读取 `store.currentBomNode`

**已集成到** [BomStudioView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomStudioView.vue)：
- 旧工具栏（version-switcher div 100行）和直接 iframe 已替换为 `<BomStudioShell>`
- Shell 事件（switch-project/scope/view, select-bom, decompose, save, validate, undo/redo, back, iframe-load）已正确连接到 composable 函数和模态框逻辑
- 拆解对话框、跨项目提醒、二层密码对话框保留在 BomStudioView.vue
- 加载遮罩保留

**验证**：TypeScript 类型检查通过（studio/ 目录无错误），Vite 生产构建通过（BomStudioView 50.63KB JS + 13.53KB CSS）。

### 阶段四：画布 + 关系图 + 拆解图（部分完成 ✅）

**目标**：迁移 2D 画布，新增关系图和拆解图。

**已完成视图**（`studio/views/` 下）：
- ✅ `RelationGraphView.vue` — SVG 三级 BOM 层次图，数据读 `store.projectBOMTree.roots`，自绘节点+贝塞尔连线，点击节点调 `store.selectBOM()`，选中态高亮匹配 `currentBomId`，三级颜色区分（项目蓝/批次绿/产品橙）
- ✅ `DecomposeView.vue` — 拆解流程可视化：NSteps 进度步骤+当前 BOM 节点卡片+拆解操作按钮（emit decompose → 父组件走二层密码流程）+已拆解子节点列表

**待完成视图**：
- ⬜ `Canvas2DView.vue` — SVG 响应式渲染子系统→物料网格，拖拽/缩放/平移用 Vue 事件绑定替代全局监听
- ⬜ `ThreeDView.vue` — three.js 用 `markRaw` 包裹 Scene/Camera/Renderer，`shallowRef` 存引用，`onMounted` 初始化 `onBeforeUnmount` 调 dispose 释放 GPU
- ⬜ `ProcessRouteView.vue`、`DiffView.vue`

**视图切换**：`store.viewMode ∈ {tree, canvas2d, relation, decompose, view3d, process, diff}`，已实现 relation/decompose 纯 Vue 视图，其他视图暂用 iframe（过渡期）。

**验证**：
- 2D 画布子系统网格/物料节点/连接线/图例与 iframe 一致
- 关系图选项目后显示三级层次，点击卡片切换 BOM
- 拆解图选父子 BOM 后显示拆解过程与物料对比
- 3D 组装/爆炸图/旋转标注正常，卸载无 GPU 泄漏

### 阶段五：移除 iframe + 最终验证

**目标**：彻底移除 iframe。

**修改/删除**：
- [BomStudioView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomStudioView.vue)、[BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue) — 删除 `<iframe>` 标签
- [useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) — 删除所有 postMessage 逻辑（API 调用方法已迁入 store），文件可删除或保留为薄封装
- `bom-studio-v4/bom-studio-v4.html` — 归档至 `public/legacy/` 或删除

**验证**：
- 全屏：项目选择 → BOM 树 → 选 BOM → 画布/关系图/拆解图 → 编辑 → 保存（二层密码）→ 树刷新
- 嵌入：选 BOM → 编辑 → 保存 → 撤销重做 → 导出导入
- 三级级联选择器状态正确，拆解反馈链完整
- 无 iframe 残留，无 postMessage 调用，无 demo/mock 数据
- 响应式：1920×1080 / 1366×768 / 768×1024 / 375×812 布局正常

## 风险与回退

| 风险 | 缓解 |
|---|---|
| store/postMessage 双写期状态不一致 | 阶段一 store 作只读镜像，出问题回退纯 postMessage |
| 二层密码中断已有保存流程 | 中间件加 `OPERATION_PASSWORD_ENABLED` 环境变量开关 |
| three.js Vue 集成 GPU 泄漏 | markRaw + shallowRef + onBeforeUnmount dispose |
| 删 iframe 后遗漏功能 | 保留 html git 历史，3D 视图可暂留 iframe 版本 |
| 大量 mock 删除导致空界面 | 阶段一先确保真实数据链路通，再阶段二删 mock |

## 端到端验证清单

- [ ] 项目选择 → BOM 树加载（含 item_count/subsystem_count）
- [ ] 选项目级 BOM → 画布显示物料（断层 #2 修复）
- [ ] 切作用域不重载 iframe，画布正确更新
- [ ] 拆解 → 新 BOM 自动选中 + 画布更新 + 面包屑 + 树刷新
- [ ] 保存 → 二层密码验证 → 树 item_count 更新
- [ ] 关系图显示三级层次，点击卡片切换 BOM
- [ ] 拆解图显示父子 BOM 物料对比
- [ ] 无 BOM_DATA 硬编码，无 localStorage 回退
- [ ] 无 iframe 残留，无 postMessage 调用
- [ ] 两个宿主（全屏/嵌入）功能正常
- [ ] 响应式适配桌面/平板/手机
