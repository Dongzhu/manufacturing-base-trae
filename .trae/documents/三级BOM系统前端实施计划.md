# 三级BOM系统前端实施计划

## 一、当前状态总结

### 1.1 已完成工作 ✅

**后端实现（100%完成）**
- ✅ 数据库迁移脚本（000051_bom_scope_level, 000052_bom_relations）
- ✅ 数据模型定义（BOM, BOMInheritance, BOMAssembly, BOMOverride）
- ✅ 业务服务层（bom_scope.go - 713行，bom_v2_service.go）
- ✅ API处理器（bom_scope_handler.go - 490行）
- ✅ 路由配置（39个API端点，/api/v1/bom-scope/*）
- ✅ 核心功能实现：
  - 三级BOM创建（项目级/批次级/产品级）
  - BOM继承关系管理（CreateBOMInheritance, DeleteBOMInheritance, ListChildBOMs, GetParentBOM）
  - BOM组装关系管理（CreateBOMAssembly, DeleteBOMAssembly, ListComponentBOMs）
  - BOM覆盖规则管理（CreateBOMOverride, UpdateBOMOverride, DeleteBOMOverride, ListBOMOverrides）
  - BOM展开算法（ExpandBOM - 合并继承+覆盖）
  - 批量操作（batchCreateItems, batchUpdateItems, batchDeleteItems）
  - 数据校验（validateBOM, crossLevelConsistency）
  - 同步引擎（createSyncRule, listSyncRules, executeSyncRule）
  - 变更通知机制（listNotifications, ackNotification）

**前端API封装（100%完成）**
- ✅ `frontend/src/api/bom-scope.ts` - 完整的API接口封装（50+个方法）

### 1.2 已完成前端工作 ✅

**前端页面实现（60%完成）**
- ✅ BOM管理主页面（三级Tab切换）- `index.vue`（201行，含新建BOM对话框）
- ✅ 项目级BOM管理页面 - `project-bom.vue`（152行，基础表格+CRUD）
- ✅ 批次级BOM管理页面 - `batch-bom.vue`（154行，含父BOM列）
- ✅ 产品级BOM管理页面 - `product-bom.vue`（154行，含父BOM列）
- ✅ BOM树形结构组件 - `components/BOMTree.vue`（已创建，含展开/折叠/图标区分）
- ✅ BOM编辑器组件 - `components/BOMEditor.vue`（已创建，含物料项CRUD）

### 1.3 待完成工作 ⏳

**前端组件（40%）**
- ⏳ BOM关系可视化组件 - `components/BOMRelations.vue`（ECharts关系图）
- ⏳ BOM对比工具 - `components/BOMDiff.vue`（差异高亮）
- ⏳ BOM配置模板管理 - `components/BOMConfigTemplate.vue`

**现有页面功能补全**
- ⏳ `project-bom.vue` 编辑/查看功能（当前仅显示message.info占位）
- ⏳ `batch-bom.vue` 编辑/查看功能
- ⏳ `product-bom.vue` 编辑/查看功能
- ⏳ 页面集成BOMTree和BOMEditor组件

**集成测试**
- ⏳ 数据库迁移验证
- ⏳ API接口测试
- ⏳ 前后端联调
- ⏳ 性能测试

---

## 二、实施计划

### 阶段1：前端BOM管理主页面（预计1天）

#### 1.1 页面结构设计

**文件清单**
```
frontend/src/views/bom/
├── index.vue              # BOM管理主页面（三级Tab切换）
├── project-bom.vue        # 项目级BOM管理
├── batch-bom.vue          # 批次级BOM管理
├── product-bom.vue        # 产品级BOM管理
└── components/
    ├── BOMTree.vue        # BOM树形组件
    ├── BOMEditor.vue      # BOM编辑器
    ├── BOMRelations.vue   # BOM关系可视化
    ├── BOMDiff.vue        # BOM差异对比
    └── BOMConfigTemplate.vue # 配置模板管理
```

#### 1.2 index.vue 核心功能

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  BOM管理中心                          [新建BOM] [刷新] │
├─────────────────────────────────────────────────────┤
│  [项目级BOM] [批次级BOM] [产品级BOM]                    │
├─────────────────────────────────────────────────────┤
│                                                     │
│              当前Tab对应的子组件                        │
│         (project-bom / batch-bom / product-bom)      │
│                                                     │
└─────────────────────────────────────────────────────┘
```

**核心功能**
- 三级BOM Tab切换（项目/批次/产品）
- 新建BOM对话框（选择Scope、填写BOM编号、版本、关联实体）
- 刷新当前Tab数据
- 表单验证（BOM编号、版本必填）

**关键代码片段**
```vue
<template>
  <n-card title="BOM管理中心">
    <template #header-extra>
      <n-space>
        <n-button type="primary" @click="handleCreateBOM">新建BOM</n-button>
        <n-button @click="handleRefresh">刷新</n-button>
      </n-space>
    </template>
    
    <n-tabs v-model:value="activeTab" type="line" animated>
      <n-tab-pane name="project" tab="项目级BOM">
        <project-bom ref="projectBomRef" />
      </n-tab-pane>
      <n-tab-pane name="batch" tab="批次级BOM">
        <batch-bom ref="batchBomRef" />
      </n-tab-pane>
      <n-tab-pane name="product" tab="产品级BOM">
        <product-bom ref="productBomRef" />
      </n-tab-pane>
    </n-tabs>
  </n-card>
  
  <!-- 新建BOM对话框 -->
  <n-modal v-model:show="showCreateDialog" preset="dialog" title="新建BOM">
    <n-form ref="formRef" :model="formData" :rules="formRules">
      <n-form-item label="BOM类型" path="scope">
        <n-select v-model:value="formData.scope" :options="scopeOptions" />
      </n-form-item>
      <n-form-item label="BOM编号" path="bomNo">
        <n-input v-model:value="formData.bomNo" />
      </n-form-item>
      <n-form-item label="版本" path="version">
        <n-input v-model:value="formData.version" />
      </n-form-item>
      <!-- 根据scope动态显示关联实体选择器 -->
      <n-form-item v-if="formData.scope === 'project'" label="项目" path="projectId">
        <n-select v-model:value="formData.projectId" :options="projectOptions" />
      </n-form-item>
      <n-form-item v-if="formData.scope === 'batch'" label="批次" path="batchId">
        <n-select v-model:value="formData.batchId" :options="batchOptions" />
      </n-form-item>
      <n-form-item v-if="formData.scope === 'product'" label="产品" path="productId">
        <n-select v-model:value="formData.productId" :options="productOptions" />
      </n-form-item>
    </n-form>
  </n-modal>
</template>
```

#### 1.3 project-bom.vue 核心功能

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  项目级BOM列表                                        │
├─────────────────────────────────────────────────────┤
│  BOM编号 │ 版本 │ 项目 │ 状态 │ 物料数 │ 创建时间 │ 操作 │
│  BOM-001 │ 1.0  │ 项目A│ 草稿 │ 15    │ 2026-07  │ 编辑 查看 删除 │
│  BOM-002 │ 2.0  │ 项目B│ 启用 │ 23    │ 2026-07  │ 编辑 查看 删除 │
└─────────────────────────────────────────────────────┘
```

**核心功能**
- 加载项目级BOM列表（调用 `bomScopeAPI.listProjectBOMs('all')`）
- 表格展示（BOM编号、版本、项目名称、状态、物料数量、创建时间、操作）
- 操作按钮（编辑、查看、删除）
- 状态标签（草稿/启用/停用）

**关键代码片段**
```vue
<script setup lang="ts">
const columns = [
  { title: 'BOM编号', key: 'bom_no', width: 150 },
  { title: '版本', key: 'version', width: 100 },
  { title: '项目', key: 'project_name', width: 200 },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render(row) {
      const statusMap = {
        draft: { label: '草稿', type: 'default' },
        active: { label: '启用', type: 'success' },
        inactive: { label: '停用', type: 'warning' }
      }
      const status = statusMap[row.status] || statusMap.draft
      return h(NTag, { type: status.type, size: 'small' }, { default: () => status.label })
    }
  },
  { title: '物料数量', key: 'item_count', width: 100 },
  { title: '创建时间', key: 'created_at', width: 180 },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render(row) {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { size: 'small', onClick: () => handleEdit(row) }, { default: () => '编辑' }),
          h(NButton, { size: 'small', type: 'info', onClick: () => handleView(row) }, { default: () => '查看' }),
          h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => '删除' }),
            default: () => '确定要删除吗？'
          })
        ]
      })
    }
  }
]

const loadData = async () => {
  loading.value = true
  try {
    const response = await bomScopeAPI.listProjectBOMs('all')
    if (response.code === 0) {
      bomList.value = response.data || []
    }
  } catch (error) {
    message.error('加载数据失败')
  } finally {
    loading.value = false
  }
}
</script>
```

#### 1.4 batch-bom.vue 和 product-bom.vue

与 `project-bom.vue` 类似，主要区别：
- `batch-bom.vue`：调用 `bomScopeAPI.listBatchBOMs('all')`，显示"父BOM"列
- `product-bom.vue`：调用 `bomScopeAPI.listProductBOMs('all')`，显示"父BOM"列

---

### 阶段2：BOM树形与编辑器组件（预计1.5天）

#### 2.1 BOMTree.vue 组件

**功能**
- 递归展示BOM层级结构
- 支持展开/折叠全部
- 节点图标区分（项目/批次/产品）
- 节点状态标签（草稿/启用/停用）
- 异步加载子节点
- 节点选择事件

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  BOM结构树                      [展开全部] [折叠全部]  │
├─────────────────────────────────────────────────────┤
│  📦 BOM-001 - 1.0 [草稿]                             │
│    ├─ 🔧 物料A (10 件)                               │
│    │   ├─ 🔧 子物料A1 (5 件)                         │
│    │   └─ 🔧 子物料A2 (5 件)                         │
│    ├─ 🔧 物料B (20 件)                               │
│    └─ 🔧 物料C (15 件)                               │
└─────────────────────────────────────────────────────┘
```

**关键代码片段**
```vue
<script setup lang="ts">
const props = defineProps<{
  bomId?: string
  scope?: 'project' | 'batch' | 'product'
}>()

const emit = defineEmits<{
  (e: 'select', bom: any): void
}>()

// 加载BOM树数据
const loadBOMTree = async () => {
  if (!props.bomId) return
  
  loading.value = true
  try {
    const response = await bomScopeAPI.expandBOM(props.bomId)
    if (response.code === 0) {
      treeData.value = buildTreeData(response.data)
    }
  } catch (error) {
    message.error('加载BOM树失败')
  } finally {
    loading.value = false
  }
}

// 构建树形数据结构
const buildTreeData = (bomData: any): any[] => {
  const rootNode = {
    key: bomData.bom.id,
    label: `${bomData.bom.bom_no} - ${bomData.bom.version}`,
    isLeaf: false,
    children: buildItemsTree(bomData.items || []),
    bomData: bomData.bom
  }
  return [rootNode]
}

// 渲染节点前缀图标
const renderPrefix = ({ option }: { option: any }) => {
  if (option.bomData) {
    const scopeIcon = {
      project: Layers,
      batch: CubeOutline,
      product: Cube
    }[option.bomData.bom_scope] || Cube
    return h(NIcon, { component: scopeIcon, color: '#18a058' })
  }
  return h(NIcon, { component: CubeOutline, color: '#2080f0' })
}
</script>
```

#### 2.2 BOMEditor.vue 组件

**功能**
- 物料项表格展示（NDataTable）
- 新增物料项（弹窗表单）
- 编辑物料项（行内编辑或弹窗）
- 删除物料项（确认弹窗）
- 批量操作（批量删除）
- 物料选择器（下拉搜索）

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  BOM编辑器 - BOM-001            [添加物料] [批量添加] [保存] │
├─────────────────────────────────────────────────────┤
│  物料编码 │ 物料名称 │ 规格 │ 数量 │ 层级 │ 备注 │ 操作 │
│  MAT-001 │ 物料A   │ 10x20│ 10件 │ 0   │      │ 编辑 删除 │
│  MAT-002 │ 物料B   │ 15x30│ 20件 │ 0   │      │ 编辑 删除 │
└─────────────────────────────────────────────────────┘
```

**关键代码片段**
```vue
<script setup lang="ts">
const props = defineProps<{
  bomId?: string
  bomData?: any
}>()

const emit = defineEmits<{
  (e: 'update'): void
}>()

const columns = [
  { title: '物料编码', key: 'materialCode', width: 120, render: (row) => row.material?.code || '-' },
  { title: '物料名称', key: 'materialName', width: 200, render: (row) => row.material?.name || '-' },
  { title: '规格', key: 'spec', width: 150, render: (row) => row.material?.spec || '-' },
  { title: '数量', key: 'quantity', width: 100, render: (row) => `${row.quantity} ${row.unit || '件'}` },
  { title: '层级', key: 'level', width: 80 },
  { title: '备注', key: 'remark', width: 200 },
  {
    title: '操作',
    key: 'actions',
    width: 120,
    fixed: 'right',
    render: (row) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { size: 'small', quaternary: true, onClick: () => handleEditItem(row) }, { default: () => '编辑' }),
          h(NPopconfirm, { onPositiveClick: () => handleDeleteItem(row) }, {
            trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
            default: () => '确定要删除该物料吗？'
          })
        ]
      })
    }
  }
]

// 加载BOM物料列表
const loadItems = async () => {
  if (!props.bomId) return
  
  loading.value = true
  try {
    const response = await bomScopeAPI.expandBOM(props.bomId)
    if (response.code === 0) {
      items.value = response.data.items || []
    }
  } catch (error) {
    message.error('加载物料列表失败')
  } finally {
    loading.value = false
  }
}

// 提交添加表单
const submitAddForm = async () => {
  try {
    await formRef.value?.validate()
    
    const response = await bomScopeAPI.batchCreateItems({
      bomId: props.bomId,
      items: [{
        materialId: formData.value.materialId,
        quantity: formData.value.quantity,
        unit: formData.value.unit,
        level: formData.value.level,
        parentItemId: formData.value.parentItemId,
        remark: formData.value.remark
      }]
    })
    
    if (response.code === 0) {
      message.success('添加成功')
      showAddDialog.value = false
      loadItems()
      emit('update')
    }
  } catch (error) {
    message.error('添加物料失败')
  }
}
</script>
```

---

### 阶段3：BOM关系可视化组件（预计1天）

#### 3.1 BOMRelations.vue 组件

**功能**
- 使用ECharts展示BOM关系图
- 节点表示BOM，边表示关系
- 边类型区分（继承/组装/覆盖）
- 点击节点查看详情
- 拖拽调整布局

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  BOM关联关系图                                        │
├─────────────────────────────────────────────────────┤
│                                                     │
│      [项目BOM-001]                                   │
│         │                                           │
│         ├─────[批次BOM-001]                          │
│         │        │                                  │
│         │        └─────[产品BOM-001]                 │
│         │                                           │
│         └─────[批次BOM-002]                          │
│                                                     │
│  图例：── 继承关系  ┄┄ 组装关系  ── 覆盖关系           │
└─────────────────────────────────────────────────────┘
```

**关键代码片段**
```vue
<script setup lang="ts">
import * as echarts from 'echarts'

const props = defineProps<{
  bomId?: string
}>()

const chartRef = ref<HTMLDivElement>()
let chartInstance: echarts.ECharts | null = null

// 初始化图表
const initChart = () => {
  if (!chartRef.value) return
  
  chartInstance = echarts.init(chartRef.value)
  
  const option = {
    tooltip: {},
    animationDurationUpdate: 1500,
    animationEasingUpdate: 'quinticInOut',
    series: [
      {
        type: 'graph',
        layout: 'none',
        symbolSize: 50,
        roam: true,
        label: {
          show: true
        },
        edgeSymbol: ['circle', 'arrow'],
        edgeSymbolSize: [4, 10],
        edgeLabel: {
          fontSize: 20
        },
        data: [
          { name: '项目BOM-001', x: 300, y: 100, symbolSize: 60, category: 0 },
          { name: '批次BOM-001', x: 200, y: 250, symbolSize: 50, category: 1 },
          { name: '批次BOM-002', x: 400, y: 250, symbolSize: 50, category: 1 },
          { name: '产品BOM-001', x: 200, y: 400, symbolSize: 40, category: 2 }
        ],
        links: [
          { source: '项目BOM-001', target: '批次BOM-001', lineStyle: { type: 'solid' } },
          { source: '项目BOM-001', target: '批次BOM-002', lineStyle: { type: 'solid' } },
          { source: '批次BOM-001', target: '产品BOM-001', lineStyle: { type: 'solid' } }
        ],
        lineStyle: {
          color: 'source',
          curveness: 0.3
        },
        categories: [
          { name: '项目级', color: '#18a058' },
          { name: '批次级', color: '#2080f0' },
          { name: '产品级', color: '#f0a020' }
        ]
      }
    ]
  }
  
  chartInstance.setOption(option)
}

// 加载BOM关系数据
const loadRelations = async () => {
  if (!props.bomId) return
  
  try {
    // 获取子BOM
    const childrenRes = await bomScopeAPI.listChildBOMs(props.bomId)
    // 获取组件BOM
    const componentsRes = await bomScopeAPI.listComponentBOMs(props.bomId)
    
    // 构建图表数据
    buildChartData(childrenRes.data, componentsRes.data)
    initChart()
  } catch (error) {
    message.error('加载BOM关系失败')
  }
}
</script>
```

#### 3.2 BOMDiff.vue 组件

**功能**
- 选择两个BOM进行对比
- 差异高亮显示（新增/删除/修改）
- 差异统计
- 差异导出报告

**UI布局**
```
┌─────────────────────────────────────────────────────┐
│  BOM对比工具                                          │
├─────────────────────────────────────────────────────┤
│  左侧BOM: [选择BOM ▼]    右侧BOM: [选择BOM ▼]  [对比]  │
├─────────────────────────────────────────────────────┤
│  物料编码 │ 左侧BOM      │ 右侧BOM      │ 差异       │
│  MAT-001 │ 物料A (10件) │ 物料A (15件) │ 数量+5     │
│  MAT-002 │ 物料B (20件) │ -            │ 删除       │
│  MAT-003 │ -            │ 物料C (30件) │ 新增       │
└─────────────────────────────────────────────────────┘
```

**关键代码片段**
```vue
<script setup lang="ts">
const leftBomId = ref<string>('')
const rightBomId = ref<string>('')
const diffResult = ref<any[]>([])

// 对比两个BOM
const compareBOMs = async () => {
  if (!leftBomId.value || !rightBomId.value) {
    message.warning('请选择两个BOM进行对比')
    return
  }
  
  loading.value = true
  try {
    const [leftRes, rightRes] = await Promise.all([
      bomScopeAPI.expandBOM(leftBomId.value),
      bomScopeAPI.expandBOM(rightBomId.value)
    ])
    
    if (leftRes.code === 0 && rightRes.code === 0) {
      diffResult.value = calculateDiff(leftRes.data.items, rightRes.data.items)
    }
  } catch (error) {
    message.error('对比失败')
  } finally {
    loading.value = false
  }
}

// 计算差异
const calculateDiff = (leftItems: any[], rightItems: any[]): any[] => {
  const leftMap = new Map(leftItems.map(item => [item.material_id, item]))
  const rightMap = new Map(rightItems.map(item => [item.material_id, item]))
  
  const diff: any[] = []
  
  // 左侧有，右侧没有 → 删除
  for (const [materialId, leftItem] of leftMap) {
    if (!rightMap.has(materialId)) {
      diff.push({
        materialCode: leftItem.material?.code,
        left: `${leftItem.material?.name} (${leftItem.quantity}${leftItem.unit})`,
        right: '-',
        diffType: 'deleted',
        diffText: '删除'
      })
    }
  }
  
  // 右侧有，左侧没有 → 新增
  for (const [materialId, rightItem] of rightMap) {
    if (!leftMap.has(materialId)) {
      diff.push({
        materialCode: rightItem.material?.code,
        left: '-',
        right: `${rightItem.material?.name} (${rightItem.quantity}${rightItem.unit})`,
        diffType: 'added',
        diffText: '新增'
      })
    }
  }
  
  // 两边都有，但数量/价格不同 → 修改
  for (const [materialId, leftItem] of leftMap) {
    const rightItem = rightMap.get(materialId)
    if (rightItem) {
      if (leftItem.quantity !== rightItem.quantity || leftItem.unit_price !== rightItem.unit_price) {
        diff.push({
          materialCode: leftItem.material?.code,
          left: `${leftItem.material?.name} (${leftItem.quantity}${leftItem.unit})`,
          right: `${rightItem.material?.name} (${rightItem.quantity}${rightItem.unit})`,
          diffType: 'modified',
          diffText: `数量${rightItem.quantity - leftItem.quantity > 0 ? '+' : ''}${rightItem.quantity - leftItem.quantity}`
        })
      }
    }
  }
  
  return diff
}
</script>
```

---

### 阶段4：集成测试与优化（预计1天）

#### 4.1 数据库迁移验证

**验证步骤**
1. 执行迁移脚本
   ```bash
   cd backend-go
   go run cmd/applybommigration/main.go
   ```

2. 验证表结构
   ```sql
   DESC boms;
   DESC bom_inheritances;
   DESC bom_assemblies;
   DESC bom_overrides;
   ```

3. 验证索引和外键
   ```sql
   SHOW INDEX FROM boms;
   SHOW INDEX FROM bom_inheritances;
   ```

#### 4.2 API接口测试

**测试用例**
1. 创建项目级BOM
   ```bash
   curl -X POST http://localhost:15055/api/v1/bom-scope/project/{projectId} \
     -H "Content-Type: application/json" \
     -d '{"bom_no":"BOM-001","version":"1.0","remark":"测试项目BOM"}'
   ```

2. 创建批次级BOM（继承项目BOM）
   ```bash
   curl -X POST http://localhost:15055/api/v1/bom-scope/batch/{batchId} \
     -H "Content-Type: application/json" \
     -d '{"parent_bom_id":"{parentBomId}","bom_no":"BOM-002","version":"1.0","remark":"测试批次BOM"}'
   ```

3. 创建BOM继承关系
   ```bash
   curl -X POST http://localhost:15055/api/v1/bom-scope/inherit \
     -H "Content-Type: application/json" \
     -d '{"parent_bom_id":"{parentBomId}","child_bom_id":"{childBomId}","inheritance_type":"full"}'
   ```

4. 展开BOM
   ```bash
   curl http://localhost:15055/api/v1/bom-scope/expand/{bomId}
   ```

#### 4.3 前后端联调

**联调清单**
- [ ] BOM列表加载（项目/批次/产品）
- [ ] BOM创建（三级）
- [ ] BOM编辑/删除
- [ ] BOM关系管理（继承/组装/覆盖）
- [ ] BOM展开查询
- [ ] BOM树形展示
- [ ] BOM编辑器物料管理
- [ ] BOM关系图可视化
- [ ] BOM对比工具

#### 4.4 性能优化

**优化点**
1. BOM树懒加载（避免一次性加载全部）
2. BOM展开分页（大量物料项）
3. 缓存策略（热点BOM数据）
4. 前端虚拟滚动（大列表）

**性能指标**
- BOM列表加载 < 1s
- BOM展开查询 < 2s
- 编辑响应 < 3s
- 支持50并发用户

---

## 三、技术栈

### 后端
- Go 1.21+
- Gin框架
- GORM
- MySQL 8.0

### 前端
- Vue 3.4+
- TypeScript 5.0+
- Naive UI组件库
- Pinia状态管理
- Vue Router 4
- ECharts（关系图可视化）

---

## 四、风险与应对

| 风险 | 影响 | 应对措施 |
|------|------|----------|
| 数据库迁移失败 | 高 | 备份数据，测试环境先验证 |
| BOM展开性能问题 | 中 | 分页加载，缓存优化 |
| 前端状态管理复杂 | 中 | 使用Pinia模块化 |
| 继承关系循环依赖 | 高 | 后端严格校验 |
| 并发编辑冲突 | 中 | 乐观锁+冲突提示 |

---

## 五、验收标准

- [ ] 数据库迁移成功执行
- [ ] 三级BOM管理页面功能完整
- [ ] BOM关系可视化正常展示
- [ ] BOM对比工具准确
- [ ] API接口测试100%通过
- [ ] 性能指标达标
- [ ] 代码审查通过
- [ ] 文档齐全（API文档/用户手册）

---

## 六、时间线

```
Day 1: 前端BOM管理主页面（index.vue + project-bom.vue + batch-bom.vue + product-bom.vue）
Day 2: BOM树形组件（BOMTree.vue）+ BOM编辑器组件（BOMEditor.vue）
Day 3: BOM关系可视化（BOMRelations.vue）+ BOM对比工具（BOMDiff.vue）
Day 4: 集成测试 + 前后端联调
Day 5: 性能优化 + 文档编写
```

**总计：5个工作日**

---

## 七、关键文件清单

### 后端（已完成）
- `database/migrations/000051_bom_scope_level.up.sql` - Scope字段迁移
- `database/migrations/000052_bom_relations.up.sql` - 关联表迁移
- `backend-go/internal/model/extended.go` - BOM模型更新
- `backend-go/internal/model/bom_relations.go` - 关联模型新增
- `backend-go/internal/service/production/bom_scope.go` - Scope Service（713行）
- `backend-go/internal/api/handler/bom_scope_handler.go` - Scope Handler（490行）
- `backend-go/internal/api/router/router.go` - 路由更新（39个端点）

### 前端（待实现）
- `frontend/src/api/bom-scope.ts` - API封装（已完成）
- `frontend/src/views/bom/index.vue` - BOM管理主页面
- `frontend/src/views/bom/project-bom.vue` - 项目级BOM
- `frontend/src/views/bom/batch-bom.vue` - 批次级BOM
- `frontend/src/views/bom/product-bom.vue` - 产品级BOM
- `frontend/src/views/bom/components/BOMTree.vue` - BOM树形组件
- `frontend/src/views/bom/components/BOMEditor.vue` - BOM编辑器
- `frontend/src/views/bom/components/BOMRelations.vue` - 关系可视化
- `frontend/src/views/bom/components/BOMDiff.vue` - BOM对比
- `frontend/src/views/bom/components/BOMConfigTemplate.vue` - 配置模板

---

## 八、后续优化方向

1. BOM版本管理（多版本并行）
2. BOM导入导出（Excel/CSV）
3. BOM审批流程（集成工作流）
4. BOM成本分析（自动计算）
5. 3D模型关联（爆炸图展示）
6. AI辅助优化（智能推荐）

---

**文档版本**：v1.0  
**创建日期**：2026-07-06  
**状态**：待执行 ✅
