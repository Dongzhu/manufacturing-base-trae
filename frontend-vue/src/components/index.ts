/**
 * 组件库统一导出索引
 * 提供便捷的组件导入方式
 */

// 核心按钮组件
export { default as CreateButton } from './CreateButton.vue'
export { default as EditButton } from './EditButton.vue'
export { default as DeleteButton } from './DeleteButton.vue'
export { default as ConfirmButton } from './ConfirmButton.vue'
export { default as DetailButton } from './DetailButton.vue'

// 功能组件
export { default as PagePaginator } from './PagePaginator.vue'
export { default as SearchFilterBar } from './SearchFilterBar.vue'
export { default as WorkflowActions } from './WorkflowActions.vue'
export { default as ReviseAction } from './ReviseAction.vue'
export { default as ReportTemplateSelector } from './ReportTemplateSelector.vue'
export { default as ReportActions } from './ReportActions.vue'
export { default as ReportPreviewModal } from './ReportPreviewModal.vue'
export { default as ImportExportToolbar } from './ImportExportToolbar.vue'
export { default as TableActions } from './TableActions.vue'

// 布局设计组件
export { default as LayoutDesigner } from './LayoutDesigner.vue'
export { default as LayoutRenderer } from './LayoutRenderer.vue'
export { default as TemplateSelector } from './TemplateSelector.vue'
export { default as PropertyPanel } from './PropertyPanel.vue'
export { default as DragCanvas } from './DragCanvas.vue'

// 悬浮信息卡组件
export { default as HoverInfoCard } from './HoverInfoCard.vue'

// 类型定义导出
export * from './types/componentTypes'