/**
 * 组件库通用类型定义
 * 定义所有按钮和功能组件的统一Props接口、事件规范和设计标准
 */
import type { ButtonProps } from 'naive-ui'

export type { ButtonProps }

/** 按钮尺寸类型 */
export type ButtonSize = 'tiny' | 'small' | 'medium' | 'large'

/** 按钮类型 */
export type ButtonType = 'default' | 'primary' | 'info' | 'success' | 'warning' | 'error'

/** 通用按钮基础属性接口 */
export interface BaseButtonProps {
  /** 按钮标签文本 */
  label?: string
  /** 按钮尺寸 */
  size?: ButtonSize
  /** 是否禁用 */
  disabled?: boolean
  /** 是否显示（默认true） */
  visible?: boolean
  /** 是否有加载状态 */
  loading?: boolean
  /** 自定义图标 */
  icon?: string
  /** 按钮类型样式 */
  type?: ButtonType
  /** 是否使用幽灵样式 */
  ghost?: boolean
  /** 是否使用次级样式（quaternary） */
  quaternary?: boolean
}

/** 权限控制属性接口 */
export interface PermissionProps {
  /** 实体类型标识（用于权限校验） */
  entityKey?: string
  /** 权限码 */
  permission?: string
  /** 角色要求 */
  roleRequired?: string | string[]
}

/** 状态联动属性接口 */
export interface StatusAwareProps {
  /** 当前状态 */
  status?: string
  /** 允许操作的状态列表 */
  allowedStatuses?: string[]
  /** 禁止操作的状态列表 */
  forbiddenStatuses?: string[]
}

/** 确认操作属性接口 */
export interface ConfirmableProps {
  /** 确认提示文本 */
  confirmText?: string
  /** 确认弹窗标题 */
  confirmTitle?: string
  /** 是否需要二次确认 */
  requireConfirm?: boolean
}

/** 新建按钮属性接口 */
export interface CreateButtonProps extends BaseButtonProps, PermissionProps {
  /** 跳转路由名称 */
  routeName?: string
  /** 替代 routeName：直接跳转路径 */
  routePath?: string
  /** 替代 emit('click')，直接内联处理函数 */
  onClick?: () => void
  /** 新建表单的初始数据 */
  initialValues?: Record<string, unknown>
}

/** 编辑按钮属性接口 */
export interface EditButtonProps extends BaseButtonProps, PermissionProps, StatusAwareProps {
  /** 跳转路由名称 */
  routeName?: string
  /** 替代 routeName：直接跳转路径 */
  routePath?: string
  /** 替代 emit('click')，直接内联处理函数 */
  onClick?: () => void
  /** 编辑记录ID */
  recordId?: string | number
}

/** 删除按钮属性接口 */
export interface DeleteButtonProps extends BaseButtonProps, PermissionProps, StatusAwareProps, ConfirmableProps {
  /** 删除记录ID */
  recordId?: string | number
  /** 是否批量删除模式 */
  batchMode?: boolean
  /** 批量删除的记录ID列表 */
  batchIds?: (string | number)[]
  /** 删除后的回调处理 */
  onDelete?: () => void | Promise<void>
}

/** 查询筛选字段配置 */
export interface FilterFieldConfig {
  /** 字段标识 */
  key: string
  /** 显示标签 */
  label: string
  /** 字段类型 */
  type: 'text' | 'select' | 'date' | 'dateRange' | 'number' | 'multiSelect' | 'cascade'
  /** 下拉选项（select类型必需） */
  options?: Array<{ label: string; value: string | number }>
  /** placeholder */
  placeholder?: string
  /** 是否可清除 */
  clearable?: boolean
  /** 默认值 */
  defaultValue?: unknown
  /** 是否必填 */
  required?: boolean
  /** 字段宽度 */
  width?: string | number
  /** 是否在移动端隐藏 */
  hideOnMobile?: boolean
  /** 是否为快捷筛选 */
  quickFilter?: boolean
}

/** 查询筛选栏属性接口 */
export interface SearchFilterBarProps {
  /** 筛选字段配置列表 */
  fields: FilterFieldConfig[]
  /** 搜索按钮文字 */
  searchText?: string
  /** 重置按钮文字 */
  resetText?: string
  /** 是否显示搜索和重置按钮 */
  showButtons?: boolean
  /** 是否显示高级搜索按钮 */
  showAdvanced?: boolean
  /** 是否自动触发搜索 */
  autoSearch?: boolean
  /** 搜索延迟（毫秒） */
  searchDelay?: number
  /** 是否折叠显示 */
  collapsible?: boolean
  /** 默认展开状态 */
  defaultExpanded?: boolean
}

/** 修正操作属性接口 */
export interface ReviseActionProps extends BaseButtonProps, PermissionProps, StatusAwareProps {
  /** 修正按钮标签 */
  reviseLabel?: string
  /** 是否必填修正原因 */
  requireReason?: boolean
  /** 修正原因placeholder */
  reasonPlaceholder?: string
  /** 修正后的目标状态 */
  targetStatus?: string
  /** 修正历史记录 */
  revisionHistory?: Array<{ time: string; reason: string; operator: string }>
}

/** 审批流程操作配置 */
export interface WorkflowActionConfig {
  /** 操作标识（如 submit, approve, reject, ship 等） */
  key: string
  /** 按钮显示文本 */
  label: string
  /** 按钮样式类型 */
  type?: ButtonType
  /** 是否需要确认 */
  confirmText?: string
  /** 是否危险操作 */
  danger?: boolean
  /** 是否显示加载状态 */
  loading?: boolean
  /** 操作图标 */
  icon?: string
  /** 操作说明 */
  description?: string
}

/** 状态到操作的映射 */
export interface WorkflowActionMap {
  [status: string]: WorkflowActionConfig[]
}

/** 审批流程属性接口 */
export interface WorkflowActionsProps extends PermissionProps {
  /** 当前状态 */
    status: string
  /** 状态 -> 可用操作 映射配置 */
  actionMap: WorkflowActionMap
  /** 实体类型（用于权限校验） */
  entityKey: string
  /** 是否有加载状态 */
  loading?: boolean
  /** 按钮尺寸 */
  size?: ButtonSize
  /** 是否显示审批历史 */
  showHistory?: boolean
  /** 审批历史记录 */
  approvalHistory?: Array<{
    action: string
  operator: string
  time: string
  comment?: string
  }>
}

/** 报告模板配置 */
export interface ReportTemplateConfig {
  /** 模板ID */
  id: string
  /** 模板名称 */
  name: string
  /** 模板类型 */
  type: string
  /** 模板描述 */
  description?: string
  /** 模板图标 */
  icon?: string
  /** 是否默认模板 */
  isDefault?: boolean
}

/** 报告模板选择器属性接口 */
export interface ReportTemplateSelectorProps {
  /** 模板选项列表 */
  templates: ReportTemplateConfig[]
  /** 当前选中的模板ID */
  modelValue?: string | null
  /** 生成按钮文字 */
  generateLabel?: string
  /** 预览按钮文字 */
  previewLabel?: string
  /** 是否禁用 */
  disabled?: boolean
  /** 是否有加载状态 */
  loading?: boolean
  /** 是否显示模板详情 */
  showTemplateInfo?: boolean
  /** 是否允许自定义模板 */
  allowCustom?: boolean
}

/** 报告操作属性接口 */
export interface ReportActionsProps extends BaseButtonProps {
  /** 报告URL */
  reportUrl?: string
  /** PDF报告URL */
  pdfReportUrl?: string
  /** 是否正在生成 */
  generating?: boolean
  /** 预览按钮文字 */
  previewLabel?: string
  /** 生成按钮文字 */
  generateLabel?: string
  /** 是否显示下载按钮 */
  showDownload?: boolean
}

/** 导入导出格式类型 */
export type DataFormat = 'csv' | 'xlsx' | 'json' | 'pdf'

/** 导入导出属性接口 */
export interface ImportExportProps extends PermissionProps {
  /** 实体类型 */
  entity: string
  /** 操作标签 */
  label?: string
  /** 是否支持导入 */
  importable?: boolean
  /** 是否支持导出 */
  exportable?: boolean
  /** 支持的导出格式 */
  exportFormats?: DataFormat[]
  /** 导入时允许的文件类型 */
  importAccept?: string
  /** 导出时附加的筛选参数 */
  exportParams?: Record<string, string>
  /** 是否显示进度 */
  showProgress?: boolean
  /** 是否显示导入结果详情 */
  showImportResult?: boolean
  /** 导入前验证函数 */
  beforeImport?: (file: File) => boolean | Promise<boolean>
  /** 导出前处理函数 */
  beforeExport?: (format: DataFormat) => boolean | Promise<boolean>
  /** 导出字段选择 */
  exportFields?: string[]
  /** 是否允许选择导出字段 */
  allowFieldSelect?: boolean
  /** 选中的行ID列表（用于批量导出选中记录） */
  selectedIds?: (string | number)[]
  /** 是否显示批量导出选中按钮 */
  showBatchExport?: boolean
  /** 是否显示批量导入按钮 */
  showBatchImport?: boolean
  /** 支持的批量操作 */
  batchActions?: string[]
}

/** 表格操作配置 */
export interface TableActionConfig<T = Record<string, unknown>> {
  /** 操作唯一标识 */
  key: string
  /** 按钮显示文本（支持静态文本或动态函数） */
  label: string | ((row: T) => string)
  /** 按钮样式类型 */
  type?: ButtonType
  /** 是否使用危险样式 */
  danger?: boolean
  /** 危险操作确认提示文本 */
  confirmText?: string
  /** 点击处理器 */
  handler: (row: T) => unknown
  /** 显示条件 */
  showWhen?: (row: T) => boolean
  /** 是否禁用 */
  disabled?: (row: T) => boolean
  /** 操作图标 */
  icon?: string
  /** 操作说明 */
  tooltip?: string
  /** NButton额外属性 */
  buttonProps?: Partial<ButtonProps>
}

/** 表格操作列属性接口 */
export interface TableActionsProps<T = Record<string, unknown>> {
  /** 行数据对象 */
  row: T
  /** 操作配置列表 */
  actions: TableActionConfig<T>[]
  /** 按钮间距 */
  gap?: number
  /** 按钮尺寸 */
  size?: ButtonSize
  /** 是否使用下拉菜单模式 */
  dropdownMode?: boolean
  /** 下拉菜单触发方式 */
  dropdownTrigger?: 'click' | 'hover'
}

/** 确认按钮属性接口 */
export interface ConfirmButtonProps extends BaseButtonProps, StatusAwareProps {
  /** 确认成功后的回调 */
  onConfirm?: () => void | Promise<void>
  /** 确认失败后的回调 */
  onCancel?: () => void
}

/** 详情按钮属性接口 */
export interface DetailButtonProps extends BaseButtonProps {
  /** 跳转路由名称 */
  routeName?: string
  /** 替代 routeName：直接跳转路径 */
  routePath?: string
  /** 记录ID */
  recordId?: string | number
  /** 替代 emit('click')，直接内联处理函数 */
  onClick?: () => void
}

/** 通用事件类型定义 */
export interface ButtonEvents {
  /** 点击事件 */
  click: []
}

export interface SearchEvents {
  /** 搜索事件 */
  search: [values: Record<string, unknown>]
  /** 重置事件 */
  reset: []
  /** 高级搜索事件 */
  advancedSearch: [values: Record<string, unknown>]
}

export interface DeleteEvents {
  /** 确认删除 */
  confirm: []
  /** 批量删除 */
  batchDelete: [ids: (string | number)[]]
}

export interface ReviseEvents {
  /** 提交修正 */
  revise: [reason: string]
}

export interface WorkflowEvents {
  /** 执行工作流操作 */
  action: [actionKey: string]
}

export interface ReportEvents {
  /** 预览报告 */
  preview: [templateId: string]
  /** 生成报告 */
  generate: [templateId: string]
}

export interface ImportExportEvents {
  /** 导入完成 */
  imported: []
  /** 导出完成 */
  exported: [format: DataFormat]
}

/** 响应式断点类型 */
export type Breakpoint = 'mobile' | 'tablet' | 'desktop' | 'wide'

/** 响应式配置接口 */
export interface ResponsiveConfig {
  /** 断点 */
  breakpoint: Breakpoint
  /** 是否隐藏 */
  hidden?: boolean
  /** 自适应尺寸 */
  adaptiveSize?: ButtonSize
  /** 自适应布局 */
  layout?: 'horizontal' | 'vertical' | 'dropdown'
}

/** 组件设计规范常量 */
export const COMPONENT_DESIGN_STANDARDS = {
  /** 默认按钮尺寸 */
  DEFAULT_BUTTON_SIZE: 'small' as ButtonSize,
  /** 默认确认文本 */
  DEFAULT_CONFIRM_TEXT: '确认执行该操作？',
  /** 删除确认文本 */
  DELETE_CONFIRM_TEXT: '确认删除该记录？',
  /** 批量删除确认文本 */
  BATCH_DELETE_CONFIRM_TEXT: '确认删除选中的记录？',
  /** 修正原因placeholder */
  REVISE_REASON_PLACEHOLDER: '请输入修正原因（可选）',
  /** 搜索延迟时间 */
  SEARCH_DELAY: 300,
  /** 导入文件类型 */
  IMPORT_ACCEPT: '.csv,.xlsx,.json',
  /** 导出格式 */
  EXPORT_FORMATS: ['xlsx', 'csv', 'json'] as DataFormat[],
  /** 触摸目标最小高度 */
  TOUCH_TARGET_MIN: 44,
  /** 按钮间距 */
  BUTTON_GAP: 4,
}

/** 组件样式类名常量 */
export const COMPONENT_CLASS_NAMES = {
  /** 筛选栏 */
  FILTER_BAR: 'filter-bar',
  /** 操作按钮组 */
  ACTION_GROUP: 'action-group',
  /** 表格操作列 */
  TABLE_ACTIONS: 'table-actions',
  /** 页面头部 */
  PAGE_HEADER: 'page-header',
  /** 空状态提示 */
  EMPTY_HINT: 'empty-hint',
  /** 加载状态 */
  LOADING: 'loading',
  /** 禁用状态 */
  DISABLED: 'disabled',
}