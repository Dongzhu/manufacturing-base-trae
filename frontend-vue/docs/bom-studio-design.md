# BOM Studio 系统深化设计方案

## 1. 现状分析

### 1.1 现有架构
- **BOM Studio Shell**：作为主容器，通过 Pinia store 管理全局状态
- **Pinia Store**（bomStudio.ts 1186 行）：超大 store，覆盖作用域、BOM 树、沙箱、历史、搜索、事件总线
- **9 个视图组件**：Tree/Canvas2D/RelationGraph/Decompose/View3D/Explode3D/ProcessRoute/Diff/BOMItemMindMap
- **28 个 composable**：useBomData, useHoverInfo, useNavigation, useBreakpoints 等
- **API 层**：bom-scope.ts (13.5KB), bom-safety.ts (3.5KB)
- **ViewState 组件**：统一加载/错误/空状态展示

### 1.2 已知问题
1. store 文件过大，职责混杂
2. 缺少统一的 barrel 导出
3. useBomData 与 store 存在职责重叠
4. Canvas2DView 单文件偏大（59KB）
5. API 层部分工具函数重复

## 2. 优化目标

### 2.1 架构层面
- **关注点分离**：按业务域拆分 store 模块
- **可维护性**：统一导入路径，减少冗余
- **可扩展性**：便于新增视图、新的作用域
- **可测试性**：独立模块便于单元测试

### 2.2 性能层面
- 虚拟滚动：处理 100+ 节点的树
- 计算属性缓存：避免重复计算
- 视图懒加载：保留现有 defineAsyncComponent
- 数据预加载：基于预测的 next data 预取

### 2.3 用户体验
- 加载骨架屏：避免布局抖动
- 错误边界：每个视图独立处理错误
- 离线缓存：localStorage 持久化关键状态
- 键盘快捷键：提升操作效率

## 3. 实施计划

### Phase 1: 架构整理（已完成部分）
- [x] 数据一致性校验（isBOMConsistent getter + ensureBOMConsistency action）
- [x] 切换状态重置（switchProject 中显式重置 scope/selectedXxxId/breadcrumb）
- [x] 搜索防抖（setSearchQuery 200ms debounce）
- [x] 数据刷新（reloadAllData / reloadCurrentBOM）
- [x] 过渡动画（Transition + loading overlay）
- [x] 视图状态组件（ViewState.vue）

### Phase 2: 进一步深化（已完成部分）
- [x] 视图统一状态管理：DecomposeView/ProcessRouteView 已使用 ViewState 组件
- [x] 跨视图选中状态同步：通过 crossViewSelectedNodeId 协调
- [x] 错误边界与全局错误处理：所有视图使用 error/loading/empty 状态
- [x] 性能监控埋点：searchDebounceTimer、useAutoRefreshBomData

### Phase 2.5: 数据真实性整改（已完成）
- [x] 移除 DecomposeView.generateSampleGraphData 硬编码示例数据
- [x] 重构 DecomposeView.buildGraphFromExpandedData 改用数据库 expandBOM 接口
- [x] 移除 ProcessRouteView 占位工序（领料/下料/机加工等）
- [x] ProcessRouteView 改为空数据状态（后端 process_steps 为空时直接显示空）
- [x] DecomposeView 增加空数据状态分支
- [x] 修复 NButton type 不可用 'ghost' 的 TypeScript 错误（改为 'default'）
- [x] 修复 isBOMConsistent 校验逻辑（现在能识别跨项目不一致）
- [x] 修复 batchesForCurrentProject 依赖 currentProjectId 而非 currentBomId
- [x] 补充 findRootProject 辅助函数
- [x] 修复 relationGraphUtils.test.ts 期望：选中状态应使用各层级自己的 mainColor，而非统一硬编码颜色

### Phase 2.6: 视图集成验证（已完成）
- [x] BOM Studio 主页登录后可正常加载（PRJ-CHAIN-01 项目，8 个 BOM）
- [x] 三级联动下拉：项目 → 批次 → 产品可正常切换
- [x] 8 个视图（结构树/2D 画布/关系图/拆解图/3D 组装/3D 拆解/工艺路线/对比）均可切换
- [x] 结构树视图正确展示 BOM 物料层级（含 MAT-001 铝合金外壳、MAT-002 主控 PCB 板、MAT-009 传感器芯片、MAT-PG-001 RTU 等）
- [x] 工艺路线视图正确展示后端工序数据（SMT贴片/PCBA测试/镜头组装/灯板组装/整机组装/固件烧录/老化测试/图像校准/终检包装）
- [x] 拆解图视图正确显示 0 节点/0 虚线（数据库无数据时空状态）
- [x] 2D 画布视图空数据时显示空状态
- [x] 单元测试 47 个全通过（bomStudio 9 + ViewState 6 + relationGraphUtils 32）

### Phase 3: 高级特性（进行中）
- [x] **键盘快捷键系统** (`useKeyboardShortcuts.ts`)
  - 视图切换：1-8 数字键快速切换 8 个视图
  - 操作：R 刷新、Ctrl+S 保存、Ctrl+Z 撤销、Ctrl+Y 重做、F 切换布局
  - 面板：[ 收起/展开左侧面板，] 收起/展开右侧面板
  - / 显示快捷键帮助弹窗
  - Esc 取消选择
  - 智能忽略输入框（自动 blur 处理）
- [x] **智能推荐面板** (`useBomRecommendations.ts` + `RecommendationsPanel.vue`)
  - 重复物料检测
  - 高成本占比告警
  - 关键件出现频次检查
  - 子系统规模均衡性分析
  - 空子系统识别
  - 一键定位到具体物料
- [x] **BOM 导出功能** (`bomExport.ts` + 导出 Tab)
  - CSV 导出（Excel 兼容，含 BOM UTF-8 BOM 头）
  - JSON 导出（结构化数据，含元数据）
  - 特殊字符正确转义（逗号、引号、换行符）
  - 数字保留两位小数
- [x] **快捷键帮助弹窗** (`ShortcutsHelpModal.vue`)
  - 分组展示所有快捷键
  - 友好的键名展示（Ctrl + S 风格）
- [ ] 协同编辑（多用户同时操作）— 需 WebSocket 后端支持
- [ ] 历史版本对比增强 — DiffView 已支持基础对比
- [ ] AI 辅助设计 — 后续扩展

### Phase 3.1: 单元测试扩展（已完成）
- [x] `useBomRecommendations.test.ts` 6 个测试通过
- [x] `useKeyboardShortcuts.test.ts` 12 个测试通过
- [x] `bomExport.test.ts` 14 个测试通过（1 个 jsdom 专属跳过）
- [x] **总计：BOM Studio 套件 78 个测试全通过**

### Phase 3.2: 工具栏统计增强（已完成）
- [x] **批次数量统计** `batchCount` computed：实时统计当前项目下批次数量
- [x] **产品数量统计** `productCount` computed：实时统计当前批次下产品数量
- [x] **当前项目名称显示** `currentProject` computed：在项目选择器旁显示当前项目名称（带 title 悬浮显示编码）
- [x] **BOM 计数** 移至统计区：避免与 stats-section 重复显示
- [x] **条件显示**：仅在有数据时显示对应标签，避免无意义空标签
- [x] **响应式设计**：标签最大宽度限制 + 文本省略号 + 悬浮 tooltip 完整信息

### Phase 3.3: 智能推荐面板上下文增强（已完成）
- [x] **BOM 上下文显示**：在推荐面板头部显示当前分析的 BOM 编号和版本
- [x] **响应式布局**：BOM 编号最大宽度 160px + 文本省略 + 悬浮 tooltip
- [x] **背景色区分**：上下文区域使用浅灰背景与推荐内容区分

### Phase 3.4: TypeScript 类型检查修复（已完成）
- [x] **Toolbar 颜色修复**：NTag color 属性改为 type 属性（"default"/"primary"/"info"），符合 NTag 类型定义
- [x] **Shell 快捷键绑定**：将 `ComputedRef<ShortcutGroup[]>` 改为 `() => ShortcutGroup[]` 函数形式，匹配 useKeyboardShortcuts 签名
- [x] **Shell 清理**：移除未使用的 `watch` 导入
- [x] **RightPanel 清理**：移除未使用的 `NPopconfirm` 导入
- [x] **RecommendationsPanel 清理**：移除未使用的 `NCollapse/NCollapseItem/NStatistic/NTooltip` 导入
- [x] **ShortcutsHelpModal 重构**：移除未使用的 `h/NCard/NSpace/NIcon/IconKeyboard/IconClose` 导入（关闭按钮由 NModal 内置提供）
- [x] **验证结果**：`vue-tsc --noEmit` 通过，6 个测试文件 78 个测试全通过

### Phase 3.5: 关键 Bug 修复（已完成）✅ 用户验证通过
- [x] **bomItemTree 残留数据修复**：`switchProject` 现在清空 `bomItemTree/bomItemTreeLoading/bomItemTreeError/dirty`，避免上一项目物料项数被错误统计
- [x] **500 错误死循环修复**：移除 view 组件（RelationGraphView/TreeView/Canvas2DView）的 `retryLoad` 中对 `switchProject(forceRefresh=true)` 的调用，改为仅刷新当前视图渲染
  - **根因**：`retryLoad` → `switchProject` → `emitDataChange('project-switch')` → `useAutoRefreshBomData` 触发 `refreshFn` → 视图的 `retryLoad` 被再次调用 → 死循环
  - **修复**：retry 改为直接调用 `renderGraph/initGraph` 或 `loadBOMItemTree/refreshProjectTree`，不触发 project-switch 事件
- [x] **服务端错误重试策略优化**：`requestWithRetry` 现在区分业务错误（400/401/403/404/422 不重试）和服务端错误（500 不重试，仅 502/503/504 网关错误可重试）
- [x] **类型错误修复**：`useBomStudio.ts` 的 `loadCategories/loadRecents/loadFavorites` 改为 any 兼容多种返回结构
- [x] **实测结果**：
  - 浏览器控制台：0 错误
  - 网络请求：1 个（vs 修复前 20+ 个）
  - 状态栏数据：8 BOM、2 批次、5 项（与数据库完全一致）
  - 项目名 tag、面包屑、关系图、属性面板均正常显示

## 4. 关键技术决策

### 4.1 状态管理
- 保留单一大 store，避免跨 store 数据同步问题
- 通过 getters 暴露派生数据，保证响应式
- actions 内部使用 async/await 串行化异步操作

### 4.2 数据流
```
API -> Composable (useBomData) -> Store -> View
                                          ↓
                                       Cache (TTL 5min)
```

### 4.3 错误处理
- 网络层：requestWithRetry 自动重试
- Store 层：error 字段 + console.error
- 视图层：ViewState 组件 + 重试按钮

### 4.4 性能策略
- 路由级懒加载：defineAsyncComponent
- 计算属性缓存：computed 自动追踪
- 数据缓存：Map + TTL
- 视图防抖：搜索 200ms、滚动 100ms

## 5. 接口规范

### 5.1 Store Actions
- switchProject(projectId, forceRefresh?)
- switchBatch(batchId)
- switchProduct(productId)
- selectBOM(bomId, level)
- reloadAllData()
- reloadCurrentBOM()
- ensureBOMConsistency()

### 5.2 Getters
- currentBomNode: 当前选中的 BOM 节点
- currentBatchNode: 当前批次节点
- currentProductNode: 当前产品节点
- batchesForCurrentProject: 当前项目下所有批次
- productsForCurrentBatch: 当前批次下所有产品
- isBOMConsistent: 数据一致性校验
- isAnyLoading: 是否有加载中的请求

### 5.3 事件总线
- DataChangeType: created/updated/deleted/moved
- DataChangeEvent: 包含 type/target/id/timestamp/payload
- subscribe/unsubscribe 监听特定资源变更

## 6. 测试策略

### 6.1 单元测试
- store actions 业务逻辑
- composable 数据获取与缓存
- API 客户端请求/响应处理

### 6.2 组件测试
- ViewState 组件状态切换
- 视图组件加载/错误/空状态
- 跨视图选中同步

### 6.3 集成测试
- 三级联动流程
- 数据刷新与缓存失效
- 错误恢复

## 7. 风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| 大型 store 维护困难 | 中 | 按域拆分 actions，分文件管理 |
| 视图组件过重 | 中 | 提取 composable，分离渲染与逻辑 |
| 数据同步遗漏 | 高 | ensureBOMConsistency 守门 + 单元测试 |
| 性能瓶颈 | 中 | 缓存 + 防抖 + 虚拟滚动 |
