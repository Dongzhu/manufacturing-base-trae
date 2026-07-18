/**
 * layout/index.ts
 *
 * 增强版布局系统统一导出
 */

// 类型
export * from './types'

// 模板
export {
  LAYOUT_TEMPLATES,
  getTemplateByType,
  getTemplatesByCategory,
  getAllTemplateCategories,
  applyTemplate,
  DEFAULT_BREAKPOINTS,
  LAYOUT_STYLE_PRESETS,
} from './templates'

// 引擎
export {
  LayoutEngine,
  createLayoutEngine,
  generateLayoutCSS,
  genId,
} from './engine'

// 拖放
export {
  DragDropManager,
  createDragDropManager,
  createDragHandle,
  createResizeHandles,
  highlightDropZone,
} from './dragDrop'

// 渲染器
export {
  LayoutRenderer,
  renderLayoutToHTML,
  renderLayoutToDocument,
} from './renderer'

// 组合式函数
export {
  useLayoutEngine,
  useDragDrop,
  useLayoutTemplates,
  useLayoutAnalysis,
  useLayoutStylePresets,
  useLayoutExport,
  useResponsivePreview,
} from './composables'
