# 通用化按钮及功能组件库文档

## 组件库概述

本组件库提供了一套全面的通用化按钮及功能组件，适用于各类工序流程与页面设计场景。所有组件遵循统一的设计规范与交互模式，具备高度的可复用性、可扩展性及响应式设计能力。

## 设计规范

### 统一的Props接口

所有按钮组件遵循以下基础属性规范：

```typescript
interface BaseButtonProps {
  label?: string           // 按钮标签文本
  size?: ButtonSize        // 按钮尺寸 ('tiny' | 'small' | 'medium' | 'large')
  disabled?: boolean       // 是否禁用
  visible?: boolean        // 是否显示（默认true）
  loading?: boolean        // 是否有加载状态
  icon?: string            // 自定义图标
  type?: ButtonType        // 按钮类型样式
  ghost?: boolean          // 是否使用幽灵样式
  quaternary?: boolean     // 是否使用次级样式
}
```

### 权限控制

组件支持基于实体权限的访问控制：

```typescript
interface PermissionProps {
  entityKey?: string       // 实体类型标识（用于权限校验）
  permission?: string      // 权限码
  roleRequired?: string | string[]  // 角色要求
}
```

### 状态联动

组件支持基于状态的动态显示控制：

```typescript
interface StatusAwareProps {
  status?: string          // 当前状态
  allowedStatuses?: string[]   // 允许操作的状态列表
  forbiddenStatuses?: string[] // 禁止操作的状态列表
}
```

### 响应式设计

所有组件自动适配不同设备屏幕尺寸：
- 移动端：按钮尺寸自动调整为 `medium`，布局变为垂直排列
- 平板端：保持原有布局，适当调整间距
- 桌面端：默认尺寸 `small`，水平布局

---

## 核心组件

### 1. CreateButton - 新建按钮组件

**用途**：用于新建记录、创建新实体等场景。

**Props**：
```typescript
interface CreateButtonProps extends BaseButtonProps, PermissionProps {
  routeName?: string       // 跳转路由名称
  routePath?: string       // 直接跳转路径
  onClick?: () => void     // 内联处理函数
  initialValues?: Record<string, unknown>  // 新建表单初始数据
}
```

**Events**：
- `click` - 点击事件

**使用示例**：
```vue
<!-- 基础使用 -->
<CreateButton @click="handleCreate" />

<!-- 路由跳转 -->
<CreateButton route-name="ProjectCreate" entity-key="project" />

<!-- 内联处理 -->
<CreateButton :on-click="openCreateModal" label="新建项目" />

<!-- 权限控制 -->
<CreateButton entity-key="purchase_order" label="新建采购单" />
```

---

### 2. EditButton - 编辑按钮组件

**用途**：用于编辑记录、修改实体信息等场景。

**Props**：
```typescript
interface EditButtonProps extends BaseButtonProps, PermissionProps, StatusAwareProps {
  routeName?: string       // 跳转路由名称
  routePath?: string       // 直接跳转路径
  onClick?: () => void     // 内联处理函数
  recordId?: string | number  // 编辑记录ID
}
```

**Events**：
- `click` - 点击事件

**使用示例**：
```vue
<!-- 基础使用 -->
<EditButton :record-id="record.id" @click="handleEdit" />

<!-- 状态联动 -->
<EditButton
  :record-id="record.id"
  :status="record.status"
  :allowed-statuses="['draft', 'pending']"
/>

<!-- 路由跳转 -->
<EditButton
  route-name="ProjectEdit"
  :record-id="project.id"
  entity-key="project"
/>
```

---

### 3. DeleteButton - 删除按钮组件

**用途**：用于删除记录、批量删除等场景，内置二次确认机制。

**Props**：
```typescript
interface DeleteButtonProps extends BaseButtonProps, PermissionProps, StatusAwareProps, ConfirmableProps {
  recordId?: string | number  // 删除记录ID
  batchMode?: boolean         // 是否批量删除模式
  batchIds?: (string | number)[]  // 批量删除的记录ID列表
  onDelete?: () => void | Promise<void>  // 删除后的回调处理
}
```

**Events**：
- `confirm` - 确认删除
- `batchDelete` - 批量删除（参数：ids数组）

**使用示例**：
```vue
<!-- 单条删除 -->
<DeleteButton
  :record-id="record.id"
  @confirm="handleDelete"
/>

<!-- 批量删除 -->
<DeleteButton
  batch-mode
  :batch-ids="selectedIds"
  @batch-delete="handleBatchDelete"
/>

<!-- 自定义确认文本 -->
<DeleteButton
  :record-id="record.id"
  confirm-text="确认删除该项目？删除后无法恢复。"
/>

<!-- 状态联动 -->
<DeleteButton
  :record-id="record.id"
  :status="record.status"
  :forbidden-statuses="['approved', 'completed']"
/>
```

---

### 4. SearchFilterBar - 查询筛选组件

**用途**：用于列表页搜索筛选，支持多种筛选类型。

**Props**：
```typescript
interface SearchFilterBarProps {
  fields: FilterFieldConfig[]  // 筛选字段配置列表
  searchText?: string          // 搜索按钮文字
  resetText?: string           // 重置按钮文字
  showButtons?: boolean        // 是否显示搜索和重置按钮
  showAdvanced?: boolean       // 是否显示高级搜索按钮
  autoSearch?: boolean         // 是否自动触发搜索
  searchDelay?: number         // 搜索延迟（毫秒）
  collapsible?: boolean        // 是否折叠显示
  defaultExpanded?: boolean    // 默认展开状态
}

interface FilterFieldConfig {
  key: string              // 字段标识
  label: string            // 显示标签
  type: 'text' | 'select' | 'date' | 'dateRange' | 'number' | 'multiSelect' | 'cascade'
  options?: Array<{ label: string; value: string | number }>
  placeholder?: string
  clearable?: boolean
  defaultValue?: unknown
  required?: boolean
  width?: string | number
  hideOnMobile?: boolean
  quickFilter?: boolean    // 是否为快捷筛选
}
```

**Events**：
- `search` - 搜索事件（参数：筛选值对象）
- `reset` - 重置事件
- `advancedSearch` - 高级搜索事件

**使用示例**：
```vue
<SearchFilterBar
  :fields="[
    { key: 'keyword', type: 'text', placeholder: '搜索项目名称' },
    { key: 'status', type: 'select', label: '状态', options: statusOptions },
    { key: 'dateRange', type: 'dateRange', label: '创建时间' },
    { key: 'priority', type: 'multiSelect', label: '优先级', quickFilter: true, options: priorityOptions }
  ]"
  show-advanced
  auto-search
  @search="handleSearch"
  @reset="handleReset"
/>
```

---

### 5. ReviseAction - 修正操作组件

**用途**：用于退回修正、修正流程等场景。

**Props**：
```typescript
interface ReviseActionProps extends BaseButtonProps, PermissionProps, StatusAwareProps {
  reviseLabel?: string         // 修正按钮标签
  requireReason?: boolean      // 是否必填修正原因
  reasonPlaceholder?: string   // 修正原因placeholder
  targetStatus?: string        // 修正后的目标状态
  revisionHistory?: Array<{ time: string; reason: string; operator: string }>  // 修正历史记录
}
```

**Events**：
- `revise` - 提交修正（参数：修正原因）

**使用示例**：
```vue
<ReviseAction
  entity-key="purchase_order"
  :status="order.status"
  :allowed-statuses="['pending_approval']"
  require-reason
  :revision-history="order.revisionHistory"
  @revise="handleRevise"
/>
```

---

### 6. WorkflowActions - 审批流程组件

**用途**：用于审批流程操作，根据状态动态显示可用操作。

**Props**：
```typescript
interface WorkflowActionsProps extends PermissionProps {
  status: string               // 当前状态
  actionMap: WorkflowActionMap // 状态到操作的映射配置
  entityKey: string            // 实体类型
  loading?: boolean            // 是否有加载状态
  size?: ButtonSize            // 按钮尺寸
  showHistory?: boolean        // 是否显示审批历史
  approvalHistory?: Array<{ action: string; operator: string; time: string; comment?: string }>
}

interface WorkflowActionMap {
  [status: string]: WorkflowActionConfig[]
}

interface WorkflowActionConfig {
  key: string              // 操作标识
  label: string            // 按钮显示文本
  type?: ButtonType        // 按钮样式类型
  confirmText?: string     // 是否需要确认
  danger?: boolean         // 是否危险操作
  icon?: string            // 操作图标
  description?: string     // 操作说明
}
```

**Events**：
- `action` - 执行工作流操作（参数：操作key）

**使用示例**：
```vue
<WorkflowActions
  status="pending_approval"
  entity-key="purchase_order"
  :action-map="{
    pending_approval: [
      { key: 'approve', label: '审批通过', type: 'success', confirmText: '确认审批通过？' },
      { key: 'reject', label: '驳回', type: 'error', danger: true, confirmText: '确认驳回？' }
    ],
    approved: [
      { key: 'ship', label: '确认发货', type: 'primary' }
    ]
  }"
  show-history
  :approval-history="order.approvalHistory"
  @action="handleWorkflowAction"
/>
```

---

### 7. ReportTemplateSelector - 报告模板选择器

**用途**：用于选择报告模板并生成报告。

**Props**：
```typescript
interface ReportTemplateSelectorProps {
  templates: ReportTemplateConfig[]  // 模板选项列表
  modelValue?: string | null         // 当前选中的模板ID
  generateLabel?: string             // 生成按钮文字
  previewLabel?: string              // 预览按钮文字
  disabled?: boolean                 // 是否禁用
  loading?: boolean                  // 是否有加载状态
  showTemplateInfo?: boolean         // 是否显示模板详情
  allowCustom?: boolean              // 是否允许自定义模板
}

interface ReportTemplateConfig {
  id: string          // 模板ID
  name: string        // 模板名称
  type: string        // 模板类型
  description?: string // 模板描述
  icon?: string       // 模板图标
  isDefault?: boolean // 是否默认模板
}
```

**Events**：
- `update:modelValue` - 更新选中模板
- `preview` - 预览报告（参数：模板ID）
- `generate` - 生成报告（参数：模板ID）

**使用示例**：
```vue
<ReportTemplateSelector
  v-model="selectedTemplate"
  :templates="reportTemplates"
  show-template-info
  allow-custom
  @preview="handlePreview"
  @generate="handleGenerate"
/>
```

---

### 8. ImportExportToolbar - 数据导入导出组件

**用途**：用于数据导入导出操作。

**Props**：
```typescript
interface ImportExportProps extends PermissionProps {
  entity: string                    // 实体类型
  label?: string                    // 操作标签
  importable?: boolean              // 是否支持导入
  exportable?: boolean              // 是否支持导出
  exportFormats?: DataFormat[]      // 支持的导出格式
  importAccept?: string             // 导入时允许的文件类型
  exportParams?: Record<string, string>  // 导出时附加的筛选参数
  showProgress?: boolean            // 是否显示进度
  showImportResult?: boolean        // 是否显示导入结果详情
  beforeImport?: (file: File) => boolean | Promise<boolean>  // 导入前验证
  beforeExport?: (format: DataFormat) => boolean | Promise<boolean>  // 导出前处理
  exportFields?: string[]           // 导出字段选择
  allowFieldSelect?: boolean        // 是否允许选择导出字段
}
```

**Events**：
- `imported` - 导入完成
- `exported` - 导出完成（参数：导出格式）

**使用示例**：
```vue
<ImportExportToolbar
  entity="project"
  :importable="true"
  :exportable="true"
  :export-formats="['xlsx', 'csv', 'json']"
  show-progress
  show-import-result
  :before-import="validateImportFile"
  @imported="refreshList"
  @exported="handleExportComplete"
/>
```

---

### 9. TableActions - 表格操作列组件

**用途**：用于表格操作列，动态显示多种操作按钮。

**Props**：
```typescript
interface TableActionsProps<T = Record<string, unknown>> {
  row: T                    // 行数据对象
  actions: TableActionConfig<T>[]  // 操作配置列表
  gap?: number              // 按钮间距
  size?: ButtonSize         // 按钮尺寸
  dropdownMode?: boolean    // 是否使用下拉菜单模式
  dropdownTrigger?: 'click' | 'hover'  // 下拉菜单触发方式
}

interface TableActionConfig<T = Record<string, unknown>> {
  key: string              // 操作唯一标识
  label: string | ((row: T) => string)  // 按钮显示文本
  type?: ButtonType        // 按钮样式类型
  danger?: boolean         // 是否使用危险样式
  confirmText?: string     // 危险操作确认提示文本
  handler: (row: T) => void | Promise<void>  // 点击处理器
  showWhen?: (row: T) => boolean  // 显示条件
  disabled?: (row: T) => boolean  // 是否禁用
  icon?: string            // 操作图标
  tooltip?: string         // 操作说明
}
```

**使用示例**：
```vue
<TableActions
  :row="record"
  :actions="[
    { key: 'detail', label: '详情', type: 'primary', handler: showDetail },
    { key: 'edit', label: '编辑', type: 'primary', handler: editRecord, showWhen: (r) => r.status === 'draft' },
    { key: 'delete', label: '删除', type: 'error', danger: true, confirmText: '确认删除？', handler: deleteRecord }
  ]"
/>
```

---

### 10. ConfirmButton - 确认按钮组件

**用途**：用于出库确认、收货确认等场景。

**Props**：
```typescript
interface ConfirmButtonProps extends BaseButtonProps, StatusAwareProps {
  onConfirm?: () => void | Promise<void>  // 确认成功后的回调
  onCancel?: () => void  // 确认失败后的回调
}
```

**Events**：
- `click` - 点击事件

**使用示例**：
```vue
<ConfirmButton
  label="确认收货"
  :status="shipment.status"
  :allowed-statuses="['shipped']"
  :on-confirm="confirmReceipt"
/>
```

---

### 11. DetailButton - 详情按钮组件

**用途**：用于查看详情、跳转详情页等场景。

**Props**：
```typescript
interface DetailButtonProps extends BaseButtonProps {
  routeName?: string       // 跳转路由名称
  routePath?: string       // 直接跳转路径
  recordId?: string | number  // 记录ID
  onClick?: () => void     // 内联处理函数
}
```

**Events**：
- `click` - 点击事件

**使用示例**：
```vue
<DetailButton
  route-name="ProjectDetail"
  :record-id="project.id"
/>
```

---

## 组件集成指南

### 1. 导入组件

```typescript
// 单个组件导入
import CreateButton from '@/components/CreateButton.vue'
import EditButton from '@/components/EditButton.vue'
import DeleteButton from '@/components/DeleteButton.vue'

// 批量导入
import {
  CreateButton,
  EditButton,
  DeleteButton,
  SearchFilterBar,
  WorkflowActions,
  ImportExportToolbar,
  TableActions,
} from '@/components'
```

### 2. 类型导入

```typescript
import type {
  ButtonSize,
  ButtonType,
  CreateButtonProps,
  EditButtonProps,
  DeleteButtonProps,
  FilterFieldConfig,
  WorkflowActionConfig,
  TableActionConfig,
} from '@/components/types/componentTypes'
```

### 3. 设计规范常量

```typescript
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

// 使用示例
const defaultSize = COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
const confirmText = COMPONENT_DESIGN_STANDARDS.DELETE_CONFIRM_TEXT
```

---

## 最佳实践

### 1. 权限控制

始终为需要权限控制的操作按钮添加 `entityKey` 属性：

```vue
<CreateButton entity-key="project" />
<EditButton entity-key="project" :record-id="project.id" />
<DeleteButton entity-key="project" :record-id="project.id" />
```

### 2. 状态联动

为需要状态控制的按钮添加状态联动属性：

```vue
<EditButton
  :status="record.status"
  :allowed-statuses="['draft', 'pending']"
/>
```

### 3. 响应式设计

组件自动适配响应式设计，无需额外配置。如需自定义，可通过 `useBreakpoints` composable：

```typescript
import { useBreakpoints } from '@/composables/useBreakpoints'

const { isMobile, isTablet, isDesktop } = useBreakpoints()
```

### 4. 表格操作列

推荐使用 `TableActions` 组件统一管理表格操作列：

```vue
<template>
  <NDataTable :columns="columns" :data="data" />
</template>

<script setup>
const columns = [
  { title: '操作', key: 'actions', render: (row) => h(TableActions, { row, actions: actionConfigs }) }
]
</script>
```

---

## 测试用例

### 单元测试示例

```typescript
import { mount } from '@vue/test-utils'
import CreateButton from '@/components/CreateButton.vue'

describe('CreateButton', () => {
  it('renders correctly', () => {
    const wrapper = mount(CreateButton)
    expect(wrapper.find('.n-button').exists()).toBe(true)
  })

  it('emits click event', async () => {
    const wrapper = mount(CreateButton)
    await wrapper.find('.n-button').trigger('click')
    expect(wrapper.emitted('click')).toBeTruthy()
  })

  it('hides when permission denied', () => {
    const wrapper = mount(CreateButton, {
      props: { entityKey: 'restricted_entity' }
    })
    expect(wrapper.find('.n-button').exists()).toBe(false)
  })
})
```

---

## 版本更新

- **v1.0.0** - 初始版本，包含核心组件
- **v1.1.0** - 增强权限控制、状态联动、响应式设计
- **v1.2.0** - 增强导入导出功能，支持进度显示、字段选择

---

## 技术支持

如有问题或建议，请联系开发团队或提交Issue。