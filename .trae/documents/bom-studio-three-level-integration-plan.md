# BOM Studio 与三级BOM系统深度集成优化方案

## Context

当前系统存在两个独立入口：BOM Studio 编辑器（`/production/bom-studio`，iframe 嵌入）和三级BOM管理系统（`/production/bom-v2`），两者之间没有导航桥梁和数据联动。用户需要在这两个页面之间手动切换，操作流程割裂。

**现有问题：**
- 三级BOM管理页面的 `handleEdit`/`handleView` 是空桩（仅 `message.info` 提示）
- 层级树（BomHierarchyTree）仅展示项目→批次两层，缺少产品级子节点
- BOM Studio 与三级BOM管理之间缺少数据联动（选中BOM后无法直接进入编辑）
- 缺少跨层级数据一致性校验机制

**目标：** 借鉴 BOM Studio 已有功能（组件化编辑、2D/3D渲染、postMessage通信），深度集成到三级BOM管理中，实现编辑、查看、校验一体化。

## 架构决策

采用**混合集成方案**：在三级BOM管理页中新增 BOM Studio 嵌入标签页（上下文编辑），同时保留独立 BomStudioView 页面（全屏编辑）。

- 嵌入标签页用于快速编辑（从数据表或层级树一键进入）
- 独立页面保留给需要全屏编辑的用户
- 两者共享 `useBomStudio` composable，避免代码重复

## 实施步骤

### Step 1: 提取 BOM Studio 集成逻辑为共享 Composable

**新建文件**: `frontend-vue/src/composables/useBomStudio.ts`

从 `BomStudioView.vue` 提取 postMessage 通信逻辑到独立 composable：

```typescript
// 核心接口
export function useBomStudio(options: {
  studioBasePath?: string
  onReady?: () => void
  onDirty?: (dirty: boolean) => void
  onSaved?: () => void
  onError?: (msg: string) => void
}) {
  // 返回: frame ref, loading, dirty, currentScope, currentVersion
  // 方法: sendToFrame, selectBom, setScope, setTheme, iframeSrc
}
```

**修改文件**: `frontend-vue/src/views/production/BomStudioView.vue`
- 用 `useBomStudio` 替换内联 postMessage 逻辑
- 保留版本/作用域切换器和布局逻辑（thin wrapper）

### Step 2: 创建 BomStudioEmbed 组件

**新建文件**: `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

嵌入版 BOM Studio 组件，用于在 tab 内显示：

```vue
<template>
  <div class="bom-studio-embed">
    <!-- 紧凑版工具栏：仅显示作用域标签和状态 -->
    <div class="studio-embed-toolbar">
      <n-tag>{{ scopeLabel }}</n-tag>
      <span v-if="dirty" class="dirty-indicator">● 未保存</span>
    </div>
    <!-- iframe 嵌入 -->
    <iframe ref="frameRef" :src="studioSrc" class="studio-embed-frame" />
    <!-- 加载状态 -->
    <n-spin v-if="loading" class="studio-embed-loader" />
  </div>
</template>
```

Props: `bomId`, `scope`, `productId`  
Emits: `dirty`, `saved`, `error`  
使用 `useBomStudio` composable

### Step 3: 在 BOM 管理主页新增 BOM Studio 标签页

**修改文件**: `frontend-vue/src/views/bom/index.vue`

在第 58 行附近的 `n-tabs` 中添加第 10 个标签页：

```html
<n-tab-pane name="studio" tab="BOM Studio">
  <BomStudioEmbed
    v-if="selectedBomId"
    :bom-id="selectedBomId"
    :scope="currentBomScope"
    @dirty="onStudioDirty"
    @saved="onStudioSaved"
  />
  <n-empty v-else description="请从左侧层级树或数据表中选择一个BOM进行编辑" />
</n-tab-pane>
```

新增状态变量：
```typescript
const currentBomScope = ref<'project' | 'batch' | 'product'>('project')
```

修改 `handleTreeSelect` 和 `handleBreadcrumbNavigate` 同时更新 `currentBomScope`。

### Step 4: 增强数据表编辑/查看按钮

**修改文件**: `frontend-vue/src/views/bom/project-bom.vue`
**修改文件**: `frontend-vue/src/views/bom/batch-bom.vue`  
**修改文件**: `frontend-vue/src/views/bom/product-bom.vue`

将 `handleEdit`/`handleView` 从空桩改为 emit 事件通知父组件：

```typescript
// 定义 emit
const emit = defineEmits<{
  edit: [bomId: string, scope: string]
  view: [bomId: string, scope: string]
}>()

const handleEdit = (row: any) => {
  emit('edit', row.id, 'project' /* 或 batch/product */)
}

const handleView = (row: any) => {
  emit('view', row.id, 'project')
}
```

**修改文件**: `frontend-vue/src/views/bom/index.vue` — 监听子组件事件：

```html
<project-bom ref="projectBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
<batch-bom ref="batchBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
<product-bom ref="productBomRef" @edit="handleEditBOM" @view="handleViewBOM" />
```

```typescript
const handleEditBOM = (bomId: string, scope: string) => {
  selectedBomId.value = bomId
  currentBomScope.value = scope as any
  activeTab.value = 'studio'
}
```

### Step 5: 增强层级树 — 展示完整三级结构

**修改文件**: `frontend-vue/src/views/bom/components/BomHierarchyTree.vue`

在现有 `buildTree` 方法中增加产品级 BOM 子节点加载：

```typescript
// 在批次节点下加载产品级子节点
for (const batch of batches) {
  const pid = batch.project_id || ''
  const batchNode = {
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
  } catch { /* skip */ }
  batchMap[pid].push(batchNode)
}
```

目标树结构：
```
项目: BOM-PRJ-001
  └── 批次: BOM-BATCH-001
        └── 产品: BOM-PRD-001
        └── 产品: BOM-PRD-002
  └── 批次: BOM-BATCH-002
        └── 产品: BOM-PRD-003
```

### Step 6: 新增跨层级一致性校验功能

**后端 — 新建服务方法**: 在 `backend-go/internal/service/production/bom_scope.go` 末尾追加

```go
// CrossLevelConsistencyResult 跨层级一致性校验结果
type CrossLevelConsistencyResult struct {
    BOMID       model.ID               `json:"bom_id"`
    ParentBOMID *model.ID              `json:"parent_bom_id,omitempty"`
    Items       []ConsistencyItemCheck `json:"items"`
    Summary     ConsistencySummary     `json:"summary"`
}

type ConsistencyItemCheck struct {
    MaterialName string  `json:"material_name"`
    MaterialID   model.ID `json:"material_id"`
    ParentQty    float64  `json:"parent_qty"`
    ChildQty     float64  `json:"child_qty"`
    Status       string   `json:"status"` // ok / warning / error
    Message      string   `json:"message"`
}

type ConsistencySummary struct {
    Total    int `json:"total"`
    Ok       int `json:"ok"`
    Warning  int `json:"warning"`
    Error    int `json:"error"`
}

func (s *Service) CrossLevelConsistencyCheck(ctx context.Context, bomID model.ID) (*CrossLevelConsistencyResult, error) {
    // 1. 加载当前BOM及其物料项
    // 2. 通过 lineage 追溯父BOM
    // 3. 对比物料项：数量、单价、位号
    // 4. 返回结构化校验报告
}
```

**后端 — 新增 Handler**: 在 `backend-go/internal/api/handler/bom_scope_handler.go` 末尾追加

```go
func (h *ProductionHandler) CrossLevelConsistencyCheck(c *gin.Context) {
    bomID := model.ID(c.Param("bomId"))
    result, err := h.Svc.CrossLevelConsistencyCheck(c.Request.Context(), bomID)
    // ...
}
```

**后端 — 注册路由**: 在 `backend-go/internal/api/router/router.go` 第 501 行后追加

```go
bomScope.GET("/consistency/:bomId", production.CrossLevelConsistencyCheck)
```

**前端 — 新建组件**: `frontend-vue/src/views/bom/components/ConsistencyPanel.vue`

展示一致性校验结果：
- 顶部汇总卡片（总计/正常/警告/错误）
- 差异列表表格（物料名称、父级数量、子级数量、状态、操作）
- "一键同步"按钮（对 warning/error 项调用同步接口）

**前端 — 新增标签页**: 在 `bom/index.vue` 的 `n-tabs` 中添加

```html
<n-tab-pane name="consistency" tab="一致性校验">
  <ConsistencyPanel :bom-id="selectedBomId" />
</n-tab-pane>
```

### Step 7: BomV2View 增加"在BOM Studio中打开"入口

**修改文件**: `frontend-vue/src/views/production/BomV2View.vue`

在 BOM 列表区域添加按钮（如果存在该视图文件）：

```typescript
const openInBomStudio = (bomId: string, scope: string) => {
  router.push({
    name: 'production-bom-studio',
    query: { bomId, scope }
  })
}
```

### Step 8: 数据联动响应速度优化

**后端 — 缓存层**: 在 `backend-go/internal/service/production/bom_v2_service.go` 中

利用已有的 `s.cache` 字段，为 BOM 展开树添加缓存：

```go
// 在 ExpandBOM 方法中
func (s *Service) ExpandBOMWithCache(ctx context.Context, bomID model.ID) (*ExpandedBOM, error) {
    key := cachekeys.BOMExpanded(bomID.String())
    // 先查缓存，未命中则加载并缓存
}
```

**前端 — 自动保存**: 在 `useBomStudio.ts` 中

```typescript
// 3秒去抖自动保存
watch(dirty, (val) => {
  if (val) {
    debounceTimer = setTimeout(() => {
      sendToFrame({ type: 'bom-studio:save' })
    }, 3000)
  }
})
```

## 文件变更清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `frontend-vue/src/composables/useBomStudio.ts` | **新建** | 共享 BOM Studio postMessage 逻辑 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | **新建** | 嵌入版 BOM Studio 组件 |
| `frontend-vue/src/views/bom/components/ConsistencyPanel.vue` | **新建** | 跨层级一致性校验面板 |
| `frontend-vue/src/views/production/BomStudioView.vue` | 修改 | 重构为使用 useBomStudio composable |
| `frontend-vue/src/views/bom/index.vue` | 修改 | 新增 BOM Studio + 一致性校验标签页；监听子组件编辑事件 |
| `frontend-vue/src/views/bom/project-bom.vue` | 修改 | handleEdit/handleView 改为 emit |
| `frontend-vue/src/views/bom/batch-bom.vue` | 修改 | 同上 |
| `frontend-vue/src/views/bom/product-bom.vue` | 修改 | 同上 |
| `frontend-vue/src/views/bom/components/BomHierarchyTree.vue` | 修改 | 增加产品级子节点，按 batch_id 过滤 |
| `backend-go/internal/service/production/bom_scope.go` | 修改 | 新增 CrossLevelConsistencyCheck 方法 |
| `backend-go/internal/api/handler/bom_scope_handler.go` | 修改 | 新增 CrossLevelConsistencyCheck Handler |
| `backend-go/internal/api/router/router.go` | 修改 | 注册 /consistency/:bomId 路由 |
| `frontend-vue/src/api/bom-scope.ts` | 修改 | 新增 checkConsistency API 方法 |

## 验证步骤

1. **Composable 提取验证**：访问 `/production/bom-studio`，确认版本切换、作用域切换、dirty 状态、保存、主题同步均正常
2. **嵌入编辑器验证**：访问 `/production/bom-v2`，从层级树选择BOM → 切换到 "BOM Studio" 标签页，确认编辑器加载正确
3. **数据表编辑按钮**：在项目级/批次级/产品级 tab 中点击"编辑"按钮，确认自动切换到 BOM Studio 标签页并选中对应BOM
4. **层级树三级展示**：确认层级树展示项目→批次→产品三级结构，产品节点正确归属到对应批次
5. **一致性校验**：选择BOM → 切换到"一致性校验"标签页 → 确认显示字段对比结果
6. **向后兼容**：确认 `/production/bom-studio` 独立页面和 `/production/bom-v2` 管理页面所有原有功能正常