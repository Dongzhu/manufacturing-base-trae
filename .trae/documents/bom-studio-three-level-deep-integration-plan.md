# BOM Studio 与三级BOM系统深度集成优化方案（增强版）

## 1. 概述

**目标**：深化三级BOM层次结构设计，全面集成BOM Studio编辑器历史版本功能，实现数据打通与联动。在保留用户熟悉的核心操作流程的前提下，提升层级展示清晰度、操作便捷性、数据一致性和联动响应速度。

**核心原则**：
- 最小入侵：尽量复用现有架构，不破坏已有功能
- 功能独立：新增组件保持模块化，通过事件通信与现有系统解耦
- 体验延续：保留用户已熟悉的标签页布局、层级树导航、数据表操作等核心交互

---

## 2. BOM Studio 历史版本功能全面评估

### 2.1 BOM Studio V4 (`bom-studio-v3.html`) 功能清单

| 功能模块 | 功能点 | 复用价值 | 复用方式 |
|---------|--------|---------|---------|
| **组件库** | 分类标签页、组件列表、拖拽添加 | 高 | iframe内嵌，无需修改 |
| **2D画布** | 平移/缩放、网格对齐、层级布局、拖拽放置 | 高 | iframe内嵌，无需修改 |
| **3D场景** | Three.js渲染、爆炸/组装动画、线框模式、标注 | 高 | iframe内嵌，无需修改 |
| **BOM树视图** | 右侧面板层级树展示 | 高 | iframe内嵌，无需修改 |
| **属性面板** | 节点属性编辑、自定义字段 | 高 | iframe内嵌，无需修改 |
| **工具栏** | 产品/BOM选择器、视图切换(2D/3D/树)、保存、导出、添加子系统、自动布局 | 中 | 嵌入模式下工具栏需简化，产品/BOM选择器由父页面控制 |
| **状态栏** | 视图指示、计划数量、API状态 | 低 | 嵌入模式下可隐藏，信息在父页面显示 |
| **保存机制** | API在线保存、localStorage降级保存 | 高 | 复用现有逻辑，增加scope参数传递 |
| **导出功能** | JSON下载 | 中 | 保留，iframe内可用 |
| **postMessage** | 7种消息类型（ready/load/select/theme/token/refresh/scope） | 高 | 提取为composable，统一管理 |
| **自定义字段** | 模态框添加自定义字段 | 中 | iframe内嵌，无需修改 |
| **连接状态** | 在线/离线/Demo状态指示 | 中 | 嵌入模式下由父页面控制 |

### 2.2 BOM Studio V3 经典版 (`index.html`)

V3经典版为分条分项编辑器，功能相对简单。当前计划以V4组件化版为主，V3版作为向后兼容保留。

### 2.3 可复用设计模式与技术架构

1. **iframe + postMessage 通信模式**：已验证的生产级跨窗口通信方案，包含origin白名单校验、token安全传递、theme同步
2. **API状态降级策略**：online → demo → offline 三级降级，确保编辑器在任何网络条件下可用
3. **Dirty状态追踪**：通过 `isDirty` 标记追踪用户修改，支持beforeunload拦截
4. **BOM数据转换**：`convertBackendTreeToInternal` / `flattenBOMToItems` 双向转换函数，实现后端扁平数据与前端树形数据互转

---

## 3. 当前状态分析

### 3.1 已实现的功能

| 文件 | 功能 | 状态 |
|------|------|------|
| `bom/index.vue` | 三级BOM管理主页，含9个标签页 | 已完成 |
| `project-bom.vue` | 项目级BOM数据表 | 已完成，但编辑/查看为空桩 |
| `batch-bom.vue` | 批次级BOM数据表 | 已完成，但编辑/查看为空桩 |
| `product-bom.vue` | 产品级BOM数据表 | 已完成，但编辑/查看为空桩 |
| `BomHierarchyTree.vue` | 层级导航树 | 仅展示项目→批次两层，缺产品级 |
| `BomLineageView.vue` | 数据溯源视图 | 已完成 |
| `BOMRelations.vue` | ECharts关系可视化 | 已完成 |
| `BOMTree.vue` | BOM结构树 | 已完成 |
| `BOMDiff.vue` | BOM对比 | 已完成 |
| `BomAuditLogPanel.vue` | 审计日志 | 已完成 |
| `BOMConfigTemplates.vue` | 配置模板 | 已完成 |
| `BomStudioView.vue` | 独立全屏BOM Studio | 已完成 |
| `bom-scope.ts` | API层，含crossLevelConsistency | 已完成 |
| 后端路由 | `/consistency/:bomId` | 已注册路由，Handler待实现 |

### 3.2 存在差距

1. **编辑入口缺失**：三个数据表的 `handleEdit`/`handleView` 为空桩（仅 `message.info`）
2. **层级展示不完整**：层级树仅展示项目→批次两层，缺少产品级子节点
3. **数据联动断开**：选中BOM后无法直接进入编辑，需手动切换页面
4. **一致性校验后端未实现**：路由已注册但 `CrossLevelConsistencyCheck` Handler/Service 方法未实现
5. **BOM Studio scope参数未传递**：`postMessage` 中缺少 scope 信息，BOM Studio无法感知当前编辑的是哪级BOM
6. **查看模式无区分**：编辑和查看用相同逻辑，查看模式应只读

---

## 4. 架构决策

### 4.1 混合集成方案（沿用已有方案）

```
三级BOM管理页 (/production/bom-v2)
├── 左侧: 层级树 (项目→批次→产品)
├── 右侧: 标签页
│   ├── 项目级BOM (数据表)
│   ├── 批次级BOM (数据表)
│   ├── 产品级BOM (数据表)
│   ├── 关系可视化
│   ├── BOM结构树
│   ├── 数据溯源
│   ├── BOM对比
│   ├── 审计日志
│   ├── 配置模板
│   ├── BOM Studio ← 新增：嵌入编辑器
│   └── 一致性校验 ← 新增：跨层级校验
│
独立页面 (/production/bom-studio)
└── BomStudioView.vue (全屏编辑，重构为使用 useBomStudio)
```

### 4.2 新增架构决策

1. **查看模式 vs 编辑模式**：嵌入标签页中，通过 URL query 参数 `mode=view` 传递只读模式，BOM Studio 在只读模式下禁用拖拽、编辑、保存功能
2. **Scope透传机制**：在 `postMessage` 中新增 `bom-studio:scope` 消息类型，让BOM Studio感知当前编辑的是项目级/批次级/产品级BOM
3. **层级树增强**：在批次节点下动态加载产品级子节点，形成完整的三级树结构
4. **数据联动缓存**：前端使用 `shallowRef` 缓存BOM展开树，后端使用内存缓存（TTL 5分钟）

---

## 5. 实施步骤

### Step 1: 创建 `useBomStudio` 共享 Composable

**新建文件**: `frontend-vue/src/composables/useBomStudio.ts`

从 `BomStudioView.vue` 提取所有 postMessage 通信逻辑：

```typescript
// 完整接口定义
export interface BomStudioOptions {
  studioBasePath?: string
  version?: 'v3' | 'v4'
  scope?: 'project' | 'batch' | 'product'
  mode?: 'edit' | 'view'  // 新增：编辑/查看模式
  onReady?: () => void
  onDirty?: (dirty: boolean) => void
  onSaved?: (bomId?: string) => void
  onError?: (msg: string) => void
  onNavigate?: (route: string) => void
}

export function useBomStudio(options: BomStudioOptions = {}) {
  // 状态
  const frameRef = ref<HTMLIFrameElement | null>(null)
  const loading = ref(true)
  const dirty = ref(false)
  const currentScope = ref(options.scope || 'product')
  const currentVersion = ref(options.version || 'v4')
  const iframeKey = ref(0)

  // 计算属性
  const studioPath = computed(() => { /* ... */ })
  const iframeSrc = computed(() => { /* 增加 mode 和 scope 参数 */ })

  // 方法
  function sendToFrame(msg: Record<string, unknown>) { /* ... */ }
  function selectBom(bomId: string, productId?: string) { /* 发送 bom-studio:select */ }
  function setScope(scope: 'project' | 'batch' | 'product') { /* 发送 bom-studio:scope */ }
  function setTheme(theme: 'dark' | 'light') { /* 发送 bom-studio:theme */ }
  function setToken(token: string) { /* 发送 bom-studio:token */ }
  function requestSave() { /* 发送 bom-studio:save */ }
  function refresh() { /* 发送 bom-studio:refresh */ }
  function switchVersion(v: 'v3' | 'v4') { /* 切换版本，重新创建iframe */ }
  function switchScope(s: 'project' | 'batch' | 'product') { /* 切换作用域 */ }

  // 生命周期
  function setupMessageListener() { /* 监听 iframe 的 postMessage */ }
  function cleanup() { /* 移除事件监听 */ }

  return {
    // 状态
    frameRef, loading, dirty, currentScope, currentVersion, iframeKey,
    // 计算属性
    studioPath, iframeSrc,
    // 方法
    sendToFrame, selectBom, setScope, setTheme, setToken, requestSave,
    refresh, switchVersion, switchScope,
    // 生命周期
    setupMessageListener, cleanup,
  }
}
```

**关键变更点**：
- 新增 `mode` 参数（edit/view），通过URL query传递给BOM Studio
- 新增 `setScope` 方法，向BOM Studio发送当前作用域
- 新增 `requestSave` 方法，主动触发保存
- 返回 `setupMessageListener` 和 `cleanup` 供调用方管理生命周期

### Step 2: 重构 `BomStudioView.vue` 使用 Composable

**修改文件**: `frontend-vue/src/views/production/BomStudioView.vue`

- 用 `useBomStudio` 替换内联的 postMessage 逻辑
- 保留版本切换栏、作用域切换栏、布局逻辑（这些都是 BomStudioView 独有的UI）
- 用 composable 返回的状态和方法替代内联实现

**保持不变**：
- 版本切换器、作用域切换器的UI样式
- `position: fixed` 布局计算逻辑
- 路由参数监听

### Step 3: 创建 `BomStudioEmbed` 嵌入组件

**新建文件**: `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

专为标签页嵌入设计的紧凑版BOM Studio组件：

```vue
<template>
  <div class="bom-studio-embed">
    <!-- 紧凑工具栏 -->
    <div class="studio-embed-toolbar">
      <n-space align="center">
        <n-tag :type="scopeTagType" size="small">{{ scopeLabel }}</n-tag>
        <n-tag v-if="mode === 'view'" type="info" size="small">只读</n-tag>
        <span v-if="dirty" class="dirty-indicator">● 未保存</span>
        <n-divider vertical />
        <n-button size="tiny" @click="handleSave" :disabled="mode === 'view' || !dirty">
          <template #icon><n-icon><save-outline /></n-icon></template>
          保存
        </n-button>
        <n-button size="tiny" @click="handleOpenFullscreen">
          <template #icon><n-icon><expand-outline /></n-icon></template>
          全屏编辑
        </n-button>
      </n-space>
    </div>
    <!-- iframe -->
    <iframe ref="frameRef" :src="iframeSrc" class="studio-embed-frame" />
    <!-- 加载遮罩 -->
    <div v-if="loading" class="studio-embed-loader">
      <n-spin size="medium" />
      <p>BOM Studio 正在加载...</p>
    </div>
  </div>
</template>
```

**Props**:
- `bomId: string` — 当前编辑的BOM ID
- `scope: 'project' | 'batch' | 'product'` — 当前BOM层级
- `productId?: string` — 关联的产品ID
- `mode?: 'edit' | 'view'` — 编辑/查看模式，默认 'edit'

**Emits**:
- `dirty: [boolean]` — 未保存状态变化
- `saved: [bomId?: string]` — 保存完成
- `error: [message: string]` — 错误事件

**关键功能**：
- "全屏编辑"按钮：携带当前 bomId/scope/productId 跳转到 `/production/bom-studio`
- 紧凑工具栏：只显示作用域标签、模式标签、dirty状态、保存按钮、全屏按钮
- 自动向BOM Studio发送 scope 信息

### Step 4: 增强 `bom/index.vue` 主页面

**修改文件**: `frontend-vue/src/views/bom/index.vue`

#### 4.1 新增状态变量

```typescript
const currentBomScope = ref<'project' | 'batch' | 'product'>('project')
const studioMode = ref<'edit' | 'view'>('edit')
```

#### 4.2 修改 `handleTreeSelect` 和 `handleBreadcrumbNavigate`

同时更新 `currentBomScope`：

```typescript
const handleTreeSelect = (bomId: string, level: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = (level as any) || 'project'
  const tabMap: Record<string, string> = { project: 'project', batch: 'batch', product: 'product' }
  activeTab.value = tabMap[level] || 'lineage'
}

const handleBreadcrumbNavigate = (bomId: string, level: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = (level as any) || 'project'
  const tabMap: Record<string, string> = { project: 'project', batch: 'batch', product: 'product' }
  activeTab.value = tabMap[level] || 'lineage'
}
```

#### 4.3 新增标签页

在 `n-tabs` 中添加两个新标签页：

```html
<!-- 在第9个标签页（配置模板）之后添加 -->
<n-tab-pane name="studio" tab="BOM Studio">
  <BomStudioEmbed
    v-if="selectedBomId"
    :bom-id="selectedBomId"
    :scope="currentBomScope"
    :mode="studioMode"
    @dirty="onStudioDirty"
    @saved="onStudioSaved"
  />
  <n-empty v-else description="请从左侧层级树或数据表中选择一个BOM进行编辑" />
</n-tab-pane>

<n-tab-pane name="consistency" tab="一致性校验">
  <ConsistencyPanel
    v-if="selectedBomId"
    :bom-id="selectedBomId"
  />
  <n-empty v-else description="请选择一个BOM进行一致性校验" />
</n-tab-pane>
```

#### 4.4 新增编辑/查看事件处理

```typescript
const handleEditBOM = (bomId: string, scope: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = scope as any
  studioMode.value = 'edit'
  activeTab.value = 'studio'
}

const handleViewBOM = (bomId: string, scope: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = scope as any
  studioMode.value = 'view'
  activeTab.value = 'studio'
}

const onStudioDirty = (val: boolean) => {
  // 可在标签页标题上显示未保存标记
}

const onStudioSaved = (bomId?: string) => {
  message.success('BOM已保存')
  // 刷新数据表
  handleRefresh()
}
```

#### 4.5 监听子组件事件

在模板中为三个数据表组件添加事件监听：

```html
<project-bom ref="projectBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
<batch-bom ref="batchBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
<product-bom ref="productBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
```

#### 4.6 导入新组件

```typescript
import BomStudioEmbed from './components/BomStudioEmbed.vue'
import ConsistencyPanel from './components/ConsistencyPanel.vue'
```

### Step 5: 增强数据表编辑/查看按钮

**修改文件**: `frontend-vue/src/views/bom/project-bom.vue`

```typescript
// 添加 emit 定义（在 <script setup> 顶部）
const emit = defineEmits<{
  edit: [bomId: string, scope: string]
  view: [bomId: string, scope: string]
}>()

// 修改 handleEdit/handleView
const handleEdit = (row: any) => {
  emit('edit', row.id, 'project')
}

const handleView = (row: any) => {
  emit('view', row.id, 'project')
}
```

**修改文件**: `frontend-vue/src/views/bom/batch-bom.vue` — 同上，scope 为 `'batch'`

**修改文件**: `frontend-vue/src/views/bom/product-bom.vue` — 同上，scope 为 `'product'`

### Step 6: 增强层级树 — 完整三级结构

**修改文件**: `frontend-vue/src/views/bom/components/BomHierarchyTree.vue`

在 `buildTree` 方法中，为每个批次节点加载其下的产品级BOM：

```typescript
// 在 batchMap 构建循环中，为每个批次节点加载产品级子节点
for (const batch of batches) {
  const pid = batch.project_id || ''
  if (!batchMap[pid]) batchMap[pid] = []

  const batchNode: TreeNode = {
    key: `batch-${batch.id}`,
    label: `批次: ${batch.bom_no || batch.id}`,
    level: 'batch',
    bomId: batch.id,
    children: [],
  }

  // 加载该批次下的产品级BOM
  try {
    const prodRes = await bomScopeAPI.listProductBOMs('all')
    const prodData = (prodRes as any)?.data || prodRes || []
    const products = Array.isArray(prodData) ? prodData : (prodData?.list || [])
    for (const prod of products) {
      if (prod.batch_id === batch.id) {
        batchNode.children!.push({
          key: `product-${prod.id}`,
          label: `产品: ${prod.bom_no || prod.id}`,
          level: 'product',
          bomId: prod.id,
          children: [],
        })
      }
    }
  } catch {
    // 产品级加载失败不影响树展示
  }

  batchMap[pid].push(batchNode)
}
```

**优化点**：将 `listProductBOMs('all')` 调用提升到循环外部，避免对每个批次重复请求。改为：

```typescript
// 一次性加载所有产品级BOM
let products: any[] = []
try {
  const prodRes = await bomScopeAPI.listProductBOMs('all')
  const prodData = (prodRes as any)?.data || prodRes || []
  products = Array.isArray(prodData) ? prodData : (prodData?.list || [])
} catch { /* skip */ }

// 构建 batchId -> products[] 映射
const productMap: Record<string, any[]> = {}
for (const prod of products) {
  const bid = prod.batch_id || ''
  if (!productMap[bid]) productMap[bid] = []
  productMap[bid].push(prod)
}

// 在批次循环中使用映射
for (const batch of batches) {
  // ...
  const prods = productMap[batch.id] || []
  for (const prod of prods) {
    batchNode.children!.push({
      key: `product-${prod.id}`,
      label: `产品: ${prod.bom_no || prod.id}`,
      level: 'product',
      bomId: prod.id,
      children: [],
    })
  }
  // ...
}
```

### Step 7: 实现后端 `CrossLevelConsistencyCheck`

#### 7.1 服务层

**修改文件**: `backend-go/internal/service/production/bom_scope.go`

在文件末尾追加：

```go
// CrossLevelConsistencyResult 跨层级一致性校验结果
type CrossLevelConsistencyResult struct {
    BOMID       model.ID               `json:"bom_id"`
    ParentBOMID *model.ID              `json:"parent_bom_id,omitempty"`
    Items       []ConsistencyItemCheck `json:"items"`
    Summary     ConsistencySummary     `json:"summary"`
}

type ConsistencyItemCheck struct {
    MaterialName   string   `json:"material_name"`
    MaterialCode   string   `json:"material_code"`
    MaterialID     model.ID `json:"material_id"`
    ParentQty      float64  `json:"parent_qty"`
    ChildQty       float64  `json:"child_qty"`
    ParentUnitPrice float64 `json:"parent_unit_price"`
    ChildUnitPrice  float64 `json:"child_unit_price"`
    PositionCode   string   `json:"position_code"`
    Status         string   `json:"status"` // ok / warning / error
    Message        string   `json:"message"`
}

type ConsistencySummary struct {
    Total   int `json:"total"`
    Ok      int `json:"ok"`
    Warning int `json:"warning"`
    Error   int `json:"error"`
}

// CrossLevelConsistencyCheck 执行跨层级一致性校验
// 对比当前BOM与其父BOM的物料项差异
func (s *Service) CrossLevelConsistencyCheck(ctx context.Context, bomID model.ID) (*CrossLevelConsistencyResult, error) {
    // 1. 加载当前BOM及其物料项
    bom, err := s.repo.GetBOM(ctx, bomID)
    if err != nil {
        return nil, fmt.Errorf("加载BOM失败: %w", err)
    }
    items, err := s.repo.ListBOMItems(ctx, bomID)
    if err != nil {
        return nil, fmt.Errorf("加载物料项失败: %w", err)
    }

    // 2. 通过 lineage 追溯父BOM
    lineage, err := s.repo.GetLineage(ctx, bomID)
    if err != nil || lineage.ParentBOMID == nil {
        // 无父BOM，返回空结果
        return &CrossLevelConsistencyResult{
            BOMID:   bomID,
            Items:   []ConsistencyItemCheck{},
            Summary: ConsistencySummary{Total: 0},
        }, nil
    }

    // 3. 加载父BOM的物料项
    parentItems, err := s.repo.ListBOMItems(ctx, *lineage.ParentBOMID)
    if err != nil {
        return nil, fmt.Errorf("加载父BOM物料项失败: %w", err)
    }

    // 4. 构建物料编号 → 物料项映射
    childMap := make(map[string]*model.BOMItem)
    for i := range items {
        childMap[items[i].MaterialCode] = &items[i]
    }
    parentMap := make(map[string]*model.BOMItem)
    for i := range parentItems {
        parentMap[parentItems[i].MaterialCode] = &parentItems[i]
    }

    // 5. 对比物料项
    allCodes := make(map[string]bool)
    for code := range childMap { allCodes[code] = true }
    for code := range parentMap { allCodes[code] = true }

    var checks []ConsistencyItemCheck
    summary := ConsistencySummary{}

    for code := range allCodes {
        child := childMap[code]
        parent := parentMap[code]

        check := ConsistencyItemCheck{
            MaterialCode: code,
            Status:       "ok",
        }

        if child != nil {
            check.MaterialID = child.MaterialID
            check.MaterialName = child.MaterialName
            check.ChildQty = child.Quantity
            check.ChildUnitPrice = child.UnitPrice
            check.PositionCode = child.PositionCode
        }
        if parent != nil {
            check.ParentQty = parent.Quantity
            check.ParentUnitPrice = parent.UnitPrice
            check.MaterialID = parent.MaterialID
            check.MaterialName = parent.MaterialName
        }

        // 判断差异
        if child == nil {
            check.Status = "warning"
            check.Message = "父BOM中存在但子BOM中缺失"
        } else if parent == nil {
            check.Status = "warning"
            check.Message = "子BOM中存在但父BOM中缺失"
        } else if child.Quantity != parent.Quantity {
            check.Status = "error"
            check.Message = fmt.Sprintf("数量不一致: 父级%.2f, 子级%.2f", parent.Quantity, child.Quantity)
        } else if child.UnitPrice != parent.UnitPrice {
            check.Status = "warning"
            check.Message = fmt.Sprintf("单价不一致: 父级%.2f, 子级%.2f", parent.UnitPrice, child.UnitPrice)
        }

        switch check.Status {
        case "ok": summary.Ok++
        case "warning": summary.Warning++
        case "error": summary.Error++
        }
        summary.Total++
        checks = append(checks, check)
    }

    return &CrossLevelConsistencyResult{
        BOMID:       bomID,
        ParentBOMID: lineage.ParentBOMID,
        Items:       checks,
        Summary:     summary,
    }, nil
}
```

#### 7.2 Handler层

**修改文件**: `backend-go/internal/api/handler/bom_scope_handler.go`

在文件末尾追加：

```go
// CrossLevelConsistencyCheck 跨层级一致性校验
func (h *ProductionHandler) CrossLevelConsistencyCheck(c *gin.Context) {
    bomID := model.ID(c.Param("bomId"))
    if bomID == "" {
        c.JSON(400, gin.H{"code": 400, "message": "缺少bomId参数"})
        return
    }

    result, err := h.Svc.CrossLevelConsistencyCheck(c.Request.Context(), bomID)
    if err != nil {
        c.JSON(500, gin.H{"code": 500, "message": err.Error()})
        return
    }

    c.JSON(200, gin.H{"code": 0, "data": result})
}
```

#### 7.3 路由确认

验证 `backend-go/internal/api/router/router.go` 中已注册路由：

```go
bomScope.GET("/consistency/:bomId", production.CrossLevelConsistencyCheck)
```

### Step 8: 创建 `ConsistencyPanel` 一致性校验面板

**新建文件**: `frontend-vue/src/views/bom/components/ConsistencyPanel.vue`

```vue
<template>
  <div class="consistency-panel">
    <n-spin :show="loading">
      <!-- 汇总卡片 -->
      <n-space v-if="result" style="margin-bottom: 16px">
        <n-card size="small" :bordered="false" class="summary-card">
          <n-statistic label="总计" :value="result.summary?.total || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--ok">
          <n-statistic label="正常" :value="result.summary?.ok || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--warning">
          <n-statistic label="警告" :value="result.summary?.warning || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--error">
          <n-statistic label="错误" :value="result.summary?.error || 0" />
        </n-card>
      </n-space>

      <!-- 差异列表 -->
      <n-data-table
        v-if="result && result.items?.length > 0"
        :columns="checkColumns"
        :data="filteredItems"
        :bordered="false"
        :pagination="{ pageSize: 15 }"
      />

      <n-empty v-else-if="result" description="未发现差异，数据一致" />
      <n-empty v-else-if="!loading" description="请选择BOM进行校验" />
    </n-spin>
  </div>
</template>
```

**功能特性**：
- 顶部汇总卡片：总计/正常/警告/错误
- 差异列表表格：物料名称、物料编码、父级数量、子级数量、父级单价、子级单价、位号、状态、差异说明
- 状态筛选：全部/正常/警告/错误
- 自动加载：监听 `bomId` prop变化自动执行校验

### Step 9: BOM Studio 适配 scope 参数

**修改文件**: `bom-editor-v2/bom-studio-v3.html`

在 `setupPostMessage` 的 switch 中添加 `bom-studio:scope` 处理：

```javascript
case 'bom-studio:scope':
  currentScope = msg.scope || 'product';
  // 根据scope调整UI（如标题显示当前层级）
  const scopeLabels = { project: '项目级', batch: '批次级', product: '产品级' };
  const titleEl = document.querySelector('.toolbar-title');
  if (titleEl && scopeLabels[msg.scope]) {
    titleEl.textContent = `BOM Studio V4.0 · ${scopeLabels[msg.scope]}`;
  }
  break;
```

同时处理 URL query 参数中的 `mode` 和 `scope`：

```javascript
// 在 DOMContentLoaded 中读取 URL 参数
const urlParams = new URLSearchParams(location.search);
const mode = urlParams.get('mode') || 'edit';
const scope = urlParams.get('scope') || 'product';

if (mode === 'view') {
  // 禁用拖拽、编辑功能
  document.querySelectorAll('.comp-item').forEach(el => {
    el.draggable = false;
  });
  // 隐藏保存按钮
  const saveBtn = document.getElementById('save-btn');
  if (saveBtn) saveBtn.style.display = 'none';
}
```

### Step 10: 数据联动性能优化

#### 10.1 前端 — BOM展开树缓存

在 `useBomStudio.ts` 中添加：

```typescript
// 使用 shallowRef 缓存展开树，避免深度响应式开销
const expandedTreeCache = shallowRef<Map<string, any>>(new Map())

async function getExpandedTree(bomId: string): Promise<any> {
  if (expandedTreeCache.value.has(bomId)) {
    return expandedTreeCache.value.get(bomId)
  }
  const data = await bomScopeAPI.expandBOM(bomId)
  expandedTreeCache.value.set(bomId, data)
  return data
}

function invalidateCache(bomId?: string) {
  if (bomId) {
    expandedTreeCache.value.delete(bomId)
  } else {
    expandedTreeCache.value.clear()
  }
}
```

#### 10.2 前端 — 自动保存防抖

```typescript
import { watch, ref } from 'vue'

let saveTimer: ReturnType<typeof setTimeout> | null = null

watch(dirty, (val) => {
  if (val && options.mode !== 'view') {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      sendToFrame({ type: 'bom-studio:save' })
    }, 3000) // 3秒防抖
  }
})
```

#### 10.3 后端 — BOM展开树缓存

**修改文件**: `backend-go/internal/service/production/bom_v2_service.go`

```go
// ExpandBOMWithCache 带缓存的BOM展开
func (s *Service) ExpandBOMWithCache(ctx context.Context, bomID model.ID) (*ExpandedBOM, error) {
    cacheKey := fmt.Sprintf("bom:expanded:%s", bomID)
    
    // 1. 尝试从缓存读取
    if s.cache != nil {
        if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
            var result ExpandedBOM
            if json.Unmarshal([]byte(cached), &result) == nil {
                return &result, nil
            }
        }
    }
    
    // 2. 缓存未命中，执行实际展开
    result, err := s.ExpandBOM(ctx, bomID)
    if err != nil {
        return nil, err
    }
    
    // 3. 写入缓存（TTL 5分钟）
    if s.cache != nil {
        data, _ := json.Marshal(result)
        s.cache.Set(ctx, cacheKey, string(data), 5*time.Minute)
    }
    
    return result, nil
}
```

---

## 6. 文件变更清单

| 序号 | 文件 | 操作 | 说明 |
|------|------|------|------|
| 1 | `frontend-vue/src/composables/useBomStudio.ts` | **新建** | 共享BOM Studio postMessage通信逻辑，含mode/scope支持 |
| 2 | `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | **新建** | 嵌入版BOM Studio组件，含紧凑工具栏和全屏入口 |
| 3 | `frontend-vue/src/views/bom/components/ConsistencyPanel.vue` | **新建** | 跨层级一致性校验面板，含汇总卡片和差异列表 |
| 4 | `frontend-vue/src/views/production/BomStudioView.vue` | 修改 | 重构为使用useBomStudio composable，保留UI |
| 5 | `frontend-vue/src/views/bom/index.vue` | 修改 | 新增BOM Studio和一致性校验标签页；新增currentBomScope/studioMode状态；监听子组件编辑事件 |
| 6 | `frontend-vue/src/views/bom/project-bom.vue` | 修改 | handleEdit/handleView改为emit事件 |
| 7 | `frontend-vue/src/views/bom/batch-bom.vue` | 修改 | 同上 |
| 8 | `frontend-vue/src/views/bom/product-bom.vue` | 修改 | 同上 |
| 9 | `frontend-vue/src/views/bom/components/BomHierarchyTree.vue` | 修改 | 增加产品级子节点，优化为单次API调用 |
| 10 | `bom-editor-v2/bom-studio-v3.html` | 修改 | 新增scope消息处理；新增mode参数支持（只读模式） |
| 11 | `backend-go/internal/service/production/bom_scope.go` | 修改 | 新增CrossLevelConsistencyCheck服务方法 |
| 12 | `backend-go/internal/api/handler/bom_scope_handler.go` | 修改 | 新增CrossLevelConsistencyCheck Handler |
| 13 | `backend-go/internal/service/production/bom_v2_service.go` | 修改 | 新增ExpandBOMWithCache缓存方法 |
| 14 | `frontend-vue/src/api/bom-scope.ts` | 修改 | 确认crossLevelConsistency方法（已存在） |

---

## 7. 验证步骤

### 7.1 功能验证

1. **Composable 提取验证**：访问 `/production/bom-studio`
   - 版本切换（V3/V4）正常
   - 作用域切换（项目级/批次级/产品级）正常
   - dirty状态显示正常
   - 保存/导出功能正常
   - 主题同步正常

2. **嵌入编辑器验证**：访问 `/production/bom-v2`
   - 从层级树选择BOM → 切换到 "BOM Studio" 标签页 → 编辑器加载正确
   - 编辑器内显示当前作用域标签
   - 编辑物料项后显示"未保存"标记
   - 点击"全屏编辑"按钮正确跳转到独立页面

3. **数据表编辑按钮**：
   - 在项目级/批次级/产品级tab中点击"编辑" → 自动切换到BOM Studio标签页
   - 点击"查看" → 进入只读模式（无保存按钮、无拖拽功能）
   - 编辑后保存 → 数据表刷新显示最新数据

4. **层级树三级展示**：
   - 确认展示项目→批次→产品三级结构
   - 产品节点正确归属到对应批次
   - 点击产品节点切换到产品级BOM tab

5. **一致性校验**：
   - 选择BOM → 切换到"一致性校验"标签页 → 显示汇总卡片
   - 差异列表正确显示物料对比结果
   - 状态筛选（全部/正常/警告/错误）功能正常

6. **向后兼容**：
   - `/production/bom-studio` 独立页面所有功能正常
   - `/production/bom-v2` 原有9个标签页功能正常

### 7.2 性能验证

1. 层级树加载时间 < 2秒（含三级数据）
2. BOM Studio iframe首次加载 < 5秒
3. BOM展开树缓存命中后响应 < 200ms
4. 一致性校验（100项物料）< 3秒

---

## 8. 风险与降级

| 风险 | 影响 | 降级方案 |
|------|------|---------|
| BOM Studio iframe加载失败 | 标签页空白 | 显示错误提示 + 重试按钮 + "打开全屏版"链接 |
| 后端一致性校验失败 | 校验面板报错 | 显示友好错误提示，不影响其他功能 |
| 层级树产品数据加载失败 | 产品节点不显示 | 仅显示项目→批次两层，不阻塞整体功能 |
| composable提取引入bug | 独立BomStudioView异常 | 保留原BomStudioView.vue备份，可快速回滚 |
| BOM Studio scope/mode适配不兼容 | 编辑器异常 | scope/mode参数为可选，缺失时使用默认值 |