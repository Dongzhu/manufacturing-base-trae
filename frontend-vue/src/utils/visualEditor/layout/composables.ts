/**
 * layout/composables.ts
 *
 * Vue 组合式函数
 * 提供布局引擎、拖放、模板、分析等功能的响应式封装
 */

import { ref, computed, type Ref } from 'vue'
import type {
  LayoutConfigV2,
  LayoutTemplate,
  LayoutTemplateType,
  LayoutAnalysis,
  LayoutArea,
  DragState,
  SnapConfig,
  LayoutStylePreset,
} from './types'
import {
  LayoutEngine,
  createLayoutEngine,
} from './engine'
import {
  DragDropManager,
  createDragDropManager,
} from './dragDrop'
import {
  getTemplateByType,
  getTemplatesByCategory,
  getAllTemplateCategories,
  LAYOUT_STYLE_PRESETS,
} from './templates'
import {
  renderLayoutToDocument,
} from './renderer'

// ============ useLayoutEngine ============

export function useLayoutEngine(initialConfig?: Partial<LayoutConfigV2>) {
  const engine = ref<LayoutEngine>(createLayoutEngine(initialConfig))
  const config = ref<LayoutConfigV2>(engine.value.getConfig())
  const isDirty = ref(false)

  const containerStyle = computed(() => engine.value.generateContainerStyle())
  const responsiveCSS = computed(() => engine.value.generateResponsiveCSS())
  const canUndo = computed(() => engine.value.canUndo())
  const canRedo = computed(() => engine.value.canRedo())

  function updateConfig(newConfig: Partial<LayoutConfigV2>) {
    const current = engine.value.getConfig()
    engine.value.setConfig({ ...current, ...newConfig })
    config.value = engine.value.getConfig()
    isDirty.value = true
  }

  function applyTemplate(templateType: LayoutTemplateType) {
    engine.value.applyTemplate(templateType)
    config.value = engine.value.getConfig()
    isDirty.value = true
  }

  function undo() {
    const success = engine.value.undo()
    if (success) {
      config.value = engine.value.getConfig()
    }
    return success
  }

  function redo() {
    const success = engine.value.redo()
    if (success) {
      config.value = engine.value.getConfig()
    }
    return success
  }

  function addArea(area: LayoutArea) {
    const current = engine.value.getConfig()
    const areas = [...current.areas, area]
    updateConfig({ areas })
  }

  function removeArea(areaId: string) {
    const current = engine.value.getConfig()
    const areas = current.areas.filter((a) => a.id !== areaId)
    updateConfig({ areas })
  }

  function updateArea(areaId: string, updates: Partial<LayoutArea>) {
    const current = engine.value.getConfig()
    const areas = current.areas.map((a) =>
      a.id === areaId ? { ...a, ...updates } : a,
    )
    updateConfig({ areas })
  }

  function moveArea(areaId: string, direction: 'up' | 'down') {
    const current = engine.value.getConfig()
    const areas = [...current.areas]
    const idx = areas.findIndex((a) => a.id === areaId)
    if (idx === -1) return
    const newIdx = direction === 'up' ? idx - 1 : idx + 1
    if (newIdx < 0 || newIdx >= areas.length) return

    const [moved] = areas.splice(idx, 1)
    areas.splice(newIdx, 0, moved)
    updateConfig({ areas })
  }

  function exportLayout() {
    return engine.value.exportLayout()
  }

  function importLayout(data: { version: string; config: LayoutConfigV2 }) {
    engine.value.importLayout(data)
    config.value = engine.value.getConfig()
    isDirty.value = true
  }

  function reset() {
    engine.value = createLayoutEngine()
    config.value = engine.value.getConfig()
    isDirty.value = false
  }

  return {
    engine,
    config,
    isDirty,
    containerStyle,
    responsiveCSS,
    canUndo,
    canRedo,
    updateConfig,
    applyTemplate,
    undo,
    redo,
    addArea,
    removeArea,
    updateArea,
    moveArea,
    exportLayout,
    importLayout,
    reset,
  }
}

// ============ useDragDrop ============

export function useDragDrop() {
  const manager = ref<DragDropManager>(createDragDropManager())
  const isDragging = ref(false)
  const dragType = ref<DragState['dragType'] | null>(null)
  const dragSource = ref<string | null>(null)
  const dragTarget = ref<string | null>(null)
  const dropPosition = ref<'before' | 'after' | 'inside' | null>(null)
  const ghostPosition = ref<{ x: number; y: number } | null>(null)

  let unsubscribeStart: (() => void) | null = null
let unsubscribeMove : (() => void) | null = null
let unsubscribeEnd : (() => void) | null = null

  function init() {
    unsubscribeStart = manager.value.on('start', (event) => {
      isDragging.value = true
      dragType.value = event.dragType
      dragSource.value = event.sourceId
    })

    unsubscribeMove = manager.value.on('move', (event) => {
      dragTarget.value = event.targetId || null
      dropPosition.value = event.dropPosition || null
      ghostPosition.value = event.position
    })

    unsubscribeEnd = manager.value.on('end', () => {
      isDragging.value = false
      dragType.value = null
      dragSource.value = null
      dragTarget.value = null
      dropPosition.value = null
      ghostPosition.value = null
    })
  }

  function destroy() {
    unsubscribeStart?.()
    unsubscribeMove?.()
    unsubscribeEnd?.()
  }

  function startPaletteDrag(sourceId: string, event: MouseEvent, ghostContent?: HTMLElement | string) {
    manager.value.startDrag('palette', sourceId, {
      offset: { x: event.offsetX, y: event.offsetY },
      ghostContent,
    })
  }

  function startReorderDrag(sourceId: string, event: MouseEvent) {
    manager.value.startDrag('reorder', sourceId, {
      offset: { x: event.offsetX, y: event.offsetY },
    })
  }

  function startResizeDrag(sourceId: string, direction: any, startRect: DOMRect, startPosition: { x: number; y: number }) {
    manager.value.startResize(sourceId, direction, startRect, startPosition)
  }

  function registerDropZone(id: string, element: HTMLElement, accepts: string[]) {
    const rect = element.getBoundingClientRect()
    manager.value.registerDropTarget({
      id,
      rect,
      element,
      accepts,
      canDrop: true,
      dropPosition: 'inside',
    })
  }

  function updateDropZoneRect(id: string) {
    const target = manager.value.getDropTarget(id)
    if (target) {
      const rect = target.element.getBoundingClientRect()
      manager.value.updateDropTargetRect(id, rect)
    }
  }

  function unregisterDropZone(id: string) {
    manager.value.unregisterDropTarget(id)
  }

  function setSnapConfig(config: Partial<SnapConfig>) {
    manager.value.setSnapConfig(config)
  }

  /** 触摸拖拽：长按启动 */
  function startTouchDrag(sourceId: string, event: TouchEvent, ghostContent?: HTMLElement | string) {
    manager.value.handleTouchStart(event, sourceId, { ghostContent })
  }

  /** 触摸拖拽：移动 */
  function onTouchMove(event: TouchEvent) {
    manager.value.handleTouchMove(event)
  }

  /** 触摸拖拽：结束 */
  function onTouchEnd(event: TouchEvent) {
    manager.value.handleTouchEnd(event)
  }

  function onTouchCancel() {
    manager.value.handleTouchCancel()
  }

  return {
    manager,
    isDragging,
    dragType,
    dragSource,
    dragTarget,
    dropPosition,
    ghostPosition,
    init,
    destroy,
    startPaletteDrag,
    startReorderDrag,
    startResizeDrag,
    registerDropZone,
    updateDropZoneRect,
    unregisterDropZone,
    setSnapConfig,
    startTouchDrag,
    onTouchMove,
    onTouchEnd,
    onTouchCancel,
  }
}

// ============ useLayoutTemplates ============

export function useLayoutTemplates() {
  const categories = computed(() => getAllTemplateCategories())

  function getTemplates(category?: LayoutTemplate['category']) {
    if (category) {
      return getTemplatesByCategory(category)
    }
    return getTemplatesByCategory('basic')
  }

  function getTemplate(type: LayoutTemplateType) {
    return getTemplateByType(type)
  }

  return {
    categories,
    getTemplates,
    getTemplate,
  }
}

// ============ useLayoutAnalysis ============

export function useLayoutAnalysis(engine: Ref<LayoutEngine>) {
  const analysis = ref<LayoutAnalysis>({
    totalNodes: 0,
    containerCount: 0,
    contentCount: 0,
    maxDepth: 0,
    hasResponsive: false,
    hasAbsolutePositioning: false,
    hasNestedContainers: false,
    issues: [],
    suggestions: [],
  })

  const hasIssues = computed(() => analysis.value.issues.some((i) => i.type === 'error'))
  const hasWarnings = computed(() => analysis.value.issues.some((i) => i.type === 'warning'))
  const suggestionCount = computed(() => analysis.value.suggestions.length)

  function runAnalysis() {
    analysis.value = engine.value.analyze()
  }

  function fixIssue(issueId: string) {
    // 根据问题类型自动修复
    const issue = analysis.value.issues.find((i) => i.message === issueId)
    if (!issue?.fixable) return false

    switch (issue.fixAction) {
      case 'add-component':
        // 添加默认组件
        return true
    case 'add-container':
      // 添加容器
        return true
  default: return false
    }
  }

  return {
    analysis,
    hasIssues,
    hasWarnings,
    suggestionCount,
    runAnalysis,
    fixIssue,
  }
}

// ============ useLayoutStylePresets ============

export function useLayoutStylePresets() {
  const presets = ref<LayoutStylePreset[]>(LAYOUT_STYLE_PRESETS)

  const containerPresets = computed(() =>
    presets.value.filter((p) => p.category === 'container'),
  )

  const contentPresets = computed(() =>
    presets.value.filter((p) => p.category === 'content'),
  )

  function getPresetById(id: string): LayoutStylePreset | undefined {
    return presets.value.find((p) => p.id === id)
  }

  function applyPresetToArea(area: LayoutArea, presetId: string): LayoutArea {
    const preset = getPresetById(presetId)
    if (!preset) return area

    return {
      ...area,
      background: preset.style.background || area.background,
      border: preset.style.border || area.border,
      borderRadius: preset.style.borderRadius || area.borderRadius,
      padding: preset.style.padding || area.padding,
      margin: preset.style.margin || area.margin,
    }
  }

  return {
    presets,
    containerPresets,
    contentPresets,
    getPresetById,
    applyPresetToArea,
  }
}

// ============ useResponsivePreview ============

export function useResponsivePreview() {
  const breakpoints = [
    { name: 'mobile', width: 375, label: '手机'},
    { name: 'tablet', width: 768, label: '平板'},
    { name: 'desktop', width: 1200, label: '桌面'},
    { name: 'wide', width: 1920, label: '宽屏'},
  ]

  const currentBreakpoint = ref(breakpoints[2])
  const isPreviewMode = ref(false)

  function setBreakpoint(name: string) {
    const bp = breakpoints.find((b) => b.name === name)
    if (bp) {
      currentBreakpoint.value = bp
    }
  }

  function togglePreview() {
    isPreviewMode.value = !isPreviewMode.value
  }

  return {
    breakpoints,
    currentBreakpoint,
    isPreviewMode,
    setBreakpoint,
    togglePreview,
  }
}

// ============ useLayoutExport ============

export function useLayoutExport() {
  function exportToJSON(config: LayoutConfigV2): string {
    return JSON.stringify(
      {
        version: '2.0',
        config,
        exportedAt: new Date().toISOString(),
      },
      null,
      2,
    )
  }

  function exportToHTML(config: LayoutConfigV2, context: Record<string, unknown> = {}): string {
    return renderLayoutToDocument(config, context)
  }

  function downloadFile(content: string, filename: string, type: string) {
    const blob = new Blob([content], { type })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  function exportJSON(config: LayoutConfigV2, filename?: string) {
    const content = exportToJSON(config)
    downloadFile(content, filename || `layout-${Date.now()}.json`, 'application/json')
  }

  function exportHTML(config: LayoutConfigV2, context?: Record<string, unknown>, filename?: string) {
    const content = exportToHTML(config, context)
    downloadFile(content, filename || `report-${Date.now()}.html`, 'text/html')
  }

  function importFromJSON(json: string): LayoutConfigV2 {
    const data = JSON.parse(json)
    if (data.version !== '2.0') {
      throw new Error(`不支持的版本: ${data.version}`)
    }
    return data.config
  }

  return {
    exportToJSON,
    exportToHTML,
    exportJSON,
    exportHTML,
    importFromJSON,
    downloadFile,
  }
}
