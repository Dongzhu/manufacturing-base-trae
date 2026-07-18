# BOM Studio V3.0 · 优化与集成实施记录

> 版本号: v3.0-bom-studio-web40  
> 创建日期: 2026-06-26  
> 范围: 独立 HTML 优化 + 最小入侵 Vue 集成  
> 约束: 硬约束（项目记忆）— 100% 文档与代码同步、独立可调试

## 1. 背景

旧版 `bom-editor-v2/index.html`（2132 行）作为单页 BOM 编辑器，UI 风格停留在 Web 2.0：

- 字号 13–14px、布局小气，文字偏小，长时间使用易疲劳
- 配色以浅色为主，缺乏视觉层次
- 固定宽布局，无响应式适配
- 与 Vue 前端 (`frontend-vue`) 数据契约不一致
- 与后端 (`backend-go/internal/service/production/bom_tree.go`) Service 层字段不对齐
- 缺少 Web 3.0/4.0 标志：玻璃拟态、渐变光斑、微动效、Dark/Light 主题切换

本次重做目标：
1. **独立运行版**：作为 `/bom-editor-v2/index.html` 独立调试版（端口 15058），最大化功能独立 + 模块化
2. **继承集成版**：最小入侵方式挂入 Vue (`/bom/studio` 路由 + iframe 嵌入)

## 2. 设计原则

### 2.1 视觉设计（Web 3.0/4.0 风格）

| 维度 | 旧版 | V3.0 |
| --- | --- | --- |
| 字体 | 14px system-ui | 15px Inter + Sora + Noto Sans SC, 标题 28-42px |
| 配色 | 浅灰白 | 深色 `#07090f` + 蓝紫渐变 `#5b8dff` → `#a07cff` |
| 背景 | 单色 | 径向渐变光斑 + 24px 网格底纹 + bgShift 动画 |
| 拟态 | 阴影 | 玻璃拟态 `backdrop-filter: blur(18px) saturate(160%)` |
| 圆角 | 4–8px | 6–14px（统一设计令牌 `--radius`） |
| 主题 | 仅浅色 | 暗/亮双主题 + `data-theme` 切换 + localStorage 持久化 |
| 动效 | 极少 | toast/spring/easing 三套曲线，reduce-motion 兼容 |
| 字体 | 14px | 15px（基础字号放大 7%）|

### 2.2 数据契约（与 frontend-vue/src/api/production.ts 对齐）

```ts
interface BomTreeNode {
  id: string
  code: string
  name: string
  level: 1 | 2 | 3 | 4
  level_label: '成品' | '子系统' | '设备' | '物料'
  quantity: number
  unit: string
  spec: string
  position_no: string
  is_key_part: boolean
  process_stage: string
  sub_process: string
  subsystem: string
  children: BomTreeNode[]
}
```

### 2.3 集成策略

```
┌────────────────────────────────────────────────────────────┐
│  frontend-vue (15070)                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  BomStudioView.vue (iframe 容器, 全屏, 隐藏侧栏)    │  │
│  │  <iframe :src="studioPath?productId&bomId&theme">  │  │
│  └──────────────────┬───────────────────────────────────┘  │
│                     │ postMessage                           │
└─────────────────────┼──────────────────────────────────────┘
                      ▼
        ┌────────────────────────────────────┐
        │  15058 (python -m http.server)     │
        │  /  →  bom-editor-v2/index.html   │  ← V3.0
        │  ←———————— postMessage ————————→   │
        └─────────────┬──────────────────────┘
                      │ REST API
                      ▼
        ┌────────────────────────────────────┐
        │  backend-go (15055)                │
        │  GET /api/v1/production/boms/:id/tree │
        │  POST /api/v1/production/boms      │
        │  POST /api/v1/production/boms/:id/snapshot │
        └────────────────────────────────────┘
```

最小入侵点（仅 4 处改动）：

1. `frontend-vue/src/router/index.ts` — 新增 `bom-studio` 路由
2. `frontend-vue/src/layouts/AppShell.vue` — `/bom/studio` 全屏（隐藏 sidebar + topbar + workContext）
3. `frontend-vue/src/views/production/BOMListView.vue` — 新增 "Studio" 按钮 + `openStudio()` 方法
4. `frontend-vue/src/views/production/BomStudioView.vue` — **新增** iframe 容器组件

## 3. 实施步骤

### Step 1: 重做 bom-editor-v2/index.html（独立调试）

- 完整重写 2132 → 1100 行（含完整功能 + 玻璃拟态设计）
- 三栏布局：侧栏 (320/280/260) + 画布 (1fr) + 检视器 (380/340) + 状态栏
- 4 种响应式断点：1024 / 1280 / 768
- 内嵌 API 客户端：fetch + Demo 兜底
- 树/表/卡片 三视图
- 主题切换：localStorage 持久化

**验证**:
- `http://127.0.0.1:15058/` 返回 83841 字节 V3.0 内容
- 浏览器自检：DOM 16 个交互按钮 + 状态栏 "Demo 模式" 全部就位
- 树视图选中 demo-prod-001 → 节点 10 / 关键件 6 / 总用量 29
- 表格视图 8 列布局、卡片视图 4 卡片网格

### Step 2: Vue 路由 + 全屏容器

- 路由：`/bom/studio` 懒加载 BomStudioView.vue
- AppShell：`isFullscreenPage` computed 隐藏 Sider + Topbar + WorkContextBar
- 容器组件：iframe + loading fallback + postMessage 双向通信

**验证**:
- 浏览器访问 `http://127.0.0.1:15070/bom/studio?productId=demo-prod-001&bomId=demo-bom-101`
- 截图分析确认：BOM Studio V3.0 完整 UI 嵌入，5 个 Demo 产品、三栏布局、品牌、状态栏正确

### Step 3: BOMListView 入口按钮

- 按钮位置：BOM 行操作区最前 (`type="primary"` 视觉权重最高)
- 路由跳转：`router.push({ path: '/bom/studio', query: { productId, bomId, theme } })`

### Step 4: 后端契约验证（无需新增 API）

- `GET /api/v1/production/products` ✓
- `GET /api/v1/production/products/:id/boms` ✓
- `GET /api/v1/production/boms/:id/tree` ✓ (字段完全对齐 BomTreeNode)
- `POST /api/v1/production/boms` ✓
- `POST /api/v1/production/boms/:id/snapshot` ✓

### Step 5: Demo 兜底

- `state.backend.mode`: `idle | live | demo`
- 后端 fetch 失败 → `loadDemo()` → 复用现有 `power-grid-chain-seed` 风格的内嵌 demo 数据
- 状态栏 `DEMO: 开启/关闭` 实时反映
- 顶部 pill `Demo 数据` (warn 黄色) / `后端已连接` (success 绿色)

## 4. 验收结果

| 项 | 状态 | 证据 |
| --- | --- | --- |
| V3.0 独立版 UI | ✅ | 15058 端口返回 83841 字节，DOM 16 个交互元素 |
| 三栏 + 状态栏 | ✅ | 截图分析 320/1fr/380 grid，4 断点响应式 |
| 树/表/卡片 三视图 | ✅ | 切换正常，状态栏 "视图" 同步 |
| 暗/亮双主题 | ✅ | data-theme 切换 + localStorage |
| 玻璃拟态 + 渐变光斑 | ✅ | backdrop-filter + 4 路径向渐变 + 24px 网格 |
| Vue 集成路由 | ✅ | /bom/studio 加载 BomStudioView |
| 全屏布局 | ✅ | sidebar / topbar / workContext 全部隐藏 |
| 跨端口 iframe | ✅ | 15070 → 15058 跨域加载（@load 监听） |
| BOMListView 入口 | ✅ | Studio 按钮 (type=primary) 跳转到 /bom/studio |
| Demo 兜底 | ✅ | 后端 502/离线时自动降级 |
| TypeScript 类型检查 | ✅ | 新增 4 文件均无错误（既有项目问题除外） |
| Vitest 单测 | ✅ | 411 tests passing（含本次无影响测试） |
| 文档版本化 | ✅ | docs/11-versioned-specs/v3.0-bom-studio-web40/ |

## 5. 风险与回滚

| 风险 | 缓解 |
| --- | --- |
| 跨域 iframe 通信受限 | 已实现：iframe 内部独立可运行，跨域 postMessage 仅用于导航/主题同步，非强依赖 |
| Vite SPA fallback 截胡 /bom-editor-v2/ | 已通过 `import.meta.env.DEV` 切换为绝对 15058 URL；生产环境使用 public 同源 |
| BOMListView 改动影响现有 CRUD | openStudio 仅为新增按钮 + 一个 router.push 函数，零修改现有逻辑 |
| AppShell 全屏改动影响其他路由 | isFullscreen computed 严格按 `route.name === 'bom-studio'` 隔离 |

回滚方案：4 个文件回滚到 Git HEAD：
- `frontend-vue/src/router/index.ts` (1 行删除)
- `frontend-vue/src/layouts/AppShell.vue` (3 处 v-if + computed 移除)
- `frontend-vue/src/views/production/BOMListView.vue` (1 个按钮 + 1 个函数删除)
- `frontend-vue/src/views/production/BomStudioView.vue` (整个文件删除)

`bom-editor-v2/index.html` 保留为新版本（Git 历史已保留旧版）。

## 6. 后续可扩展点

- Studio 内编辑直写后端（当前为本地副本 + 提示）
- 版本差异对比（已有 `BomDiffResult` Go Service，未在 V3.0 暴露 UI）
- 工序可视化（Vue Flow 已安装，可与 BomTreeNode 集成）
- 离线 IndexedDB 缓存（已为后端探测留扩展点）
