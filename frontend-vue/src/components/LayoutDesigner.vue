<script setup lang="ts">
/**
 * LayoutDesigner.vue
 *
 * 可视化布局设计器（参数Figma/Webflow/GrapesJS/阿里宜搭 等业界最佳实践）
 *
 * 核心能力的 * 1. 多布局模式：流程卡片/Flex/Grid/Tabs/Absolute 自由定位
 * 2. 图层管理面板：树形结构展示组件层级，支持拖拽排序、显隐、锁 * 3. 通用样式面板：可视化 CSS 编辑（间距边框/背景/阴影/字体等）
 * 4. 智能建议：根据当前布局推荐下一步操作、组件搭配、样式预览 * 5. 撤销/重做：操作历史栈，支付Ctrl+Z / Ctrl+Y
 * 6. 响应式预览：A4/平板/手机多尺寸预览 * 7. 深度代码定制：可直接编辑全局 CSS、组件自定义样式
 *
 * 安全部 * - 预览 iframe 使用 sandbox="allow-same-origin"（不存allow-scripts * - 所有动态文本通过 escapeHtml 转义
 * - 自定义CSS 通过 sanitizeCustomCss 净化（白名单属性）
 * - className 通过 sanitizeClassName 净化 */
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  NButton, NSpace, NInput, NInputNumber, NSelect, NSwitch, NEmpty, NDivider,
  NTooltip, NPopconfirm, NTag, NCollapse, NCollapseItem,
  NRadioGroup, NRadioButton, NBadge, useMessage,
} from 'naive-ui'
import type { LayoutComponent, LayoutConfig, SchemaField } from '@/api/quality'
import { renderReport } from '@/api/quality'
import {
  COMPONENT_PALETTE,
  STYLE_PRESETS,
  createComponent,
  cloneComponentTree,
  findComponent,
  removeComponent,
  moveComponent,
  renderLayoutToDocument,
  getPropSchema,
  getLayoutSuggestions,
  isContainerType as isBaseContainerType,
  sanitizeCustomCss,
  sanitizeClassName,
  insertRelativeComponent,
  getCommonStyle,
  type RenderContext,
  type PaletteItem,
  type CommonStyle,
  type LayoutSuggestion,
  type StylePreset,
} from '@/utils/layoutRenderer'

// ============ 增强版布局系统集成 ============
import { useLayoutEngine, useLayoutAnalysis, useLayoutTemplates, useLayoutExport } from '@/utils/visualEditor/layout'
import TemplateSelector from './TemplateSelector.vue'
import PropertyPanel from './PropertyPanel.vue'
import type { LayoutDirection, LayoutTemplateType } from '@/utils/visualEditor/layout/types'

const props = defineProps<{
  /** 布局配置（v-model*/
  modelValue: LayoutConfig | null
  /** Schema 字段列表（用于测量数据网格预览） */
  schemaFields: SchemaField[]
  /** 预览上下文数据（检验单信息化*/
  previewContext: Partial<RenderContext>
}>()

const emit = defineEmits<{
  'update:modelValue': [value: LayoutConfig]
}>()

const message = useMessage()

// ============ 布局模式 ============
type PreviewSize = 'a4' | 'tablet' | 'mobile' | 'full'
type RightPanelTab = 'props' | 'style' | 'layers' | 'suggestions' | 'template'

// ============ 状态============
const selectedId = ref<string | null>(null)
const draggingPaletteType = ref<string | null>(null)
const draggingComponentId = ref<string | null>(null)
const dropTargetId = ref<string | null>(null)
const dropPosition = ref<'before' | 'after' | 'inside'>('after')
const showPreview = ref(true)
const previewSize = ref<PreviewSize>('a4')

// ============ 增强版布局系统状态============
const {
  config: enhancedConfig,
  applyTemplate,
  updateConfig: updateLayoutConfig,
} = useLayoutEngine()

const { runAnalysis, analysis } = useLayoutAnalysis(enhancedConfig as any)
const { categories } = useLayoutTemplates()
const { exportJSON, exportHTML } = useLayoutExport()
const selectedArea = ref<any>(null)
const selectedTemplateType = ref<LayoutTemplateType | null>(null)
const rightPanelTab = ref<RightPanelTab>('props')
const showSuggestions = ref(true)

// 撤销/重做历史记录
const historyStack = ref<LayoutConfig[]>([])
const historyIndex = ref(-1)
const MAX_HISTORY = 50
let isApplyingHistory = false

// 图层管理：隐藏锁定的组件ID 集合
const hiddenIds = ref<Set<string>>(new Set())
const lockedIds = ref<Set<string>>(new Set())

// 全局 CSS 编辑
const globalCss = ref('')
const showCssEditor = ref(false)

// 拖放位置指示
const dragOverCanvas = ref(false)

// ============ 计算属性============
const config = computed<LayoutConfig>(() => {
  return props.modelValue || { components: [], style: ''}
})

const selectedComponent = computed<LayoutComponent | null>(() => {
  if (!selectedId.value) return null
  return findComponent(config.value.components, selectedId.value)
})

const selectedStyle = computed<CommonStyle>(() => {
  if (!selectedComponent.value) return {}
  return getCommonStyle(selectedComponent.value.props) || {}
})

const suggestions = computed<LayoutSuggestion[]>(() => {
  return getLayoutSuggestions(config.value)
})

const previewDoc = ref('')

const previewSizeStyle = computed(() => {
  switch (previewSize.value) {
    case 'a4': return { width: '794px', maxWidth: '100%', minHeight: '1123px' }
    case 'tablet': return { width: '768px', maxWidth: '100%', minHeight: '1024px' }
    case 'mobile': return { width: '375px', maxWidth: '100%', minHeight: '667px' }
    case 'full': return { width: '100%', minHeight: '600px' }
    default: return { width: '100%'}
  }
})

const canUndo = computed(() => historyIndex.value > 0)
const canRedo = computed(() => historyIndex.value < historyStack.value.length - 1)

const componentCount = computed(() => {
  let count = 0
  const countRecursive = (comps: LayoutComponent[]) => {
    for (const c of comps) {
      count++
      if (c.children) countRecursive(c.children)
    }
  }
  countRecursive(config.value.components)
  return count
})

// ============ 历史栈管理============
function pushHistory(cfg: LayoutConfig) {
  if (isApplyingHistory) return
  // 截断当前位置之后的历史
  historyStack.value = historyStack.value.slice(0, historyIndex.value + 1)
  historyStack.value.push(JSON.parse(JSON.stringify(cfg)))
  if (historyStack.value.length > MAX_HISTORY) {
    historyStack.value.shift()
  } else {
    historyIndex.value++
  }
}

function undo() {
  if (!canUndo.value) return
  isApplyingHistory = true
  historyIndex.value--
  const cfg = historyStack.value[historyIndex.value]
  emit('update:modelValue', JSON.parse(JSON.stringify(cfg)))
  isApplyingHistory = false
  message.info('已撤销')
}

function redo() {
  if (!canRedo.value) return
  isApplyingHistory = true
  historyIndex.value++
  const cfg = historyStack.value[historyIndex.value]
  emit('update:modelValue', JSON.parse(JSON.stringify(cfg)))
  isApplyingHistory = false
  message.info('已重置')
}

// 初始化历史栈
watch(
  config,
  (newCfg) => {
    if (historyStack.value.length === 0) {
      historyStack.value.push(JSON.parse(JSON.stringify(newCfg)))
      historyIndex.value = 0
    }
  },
  { immediate: true, deep: false },
)

// ============ 配置同步 ============
function updateConfig(newConfig: LayoutConfig, recordHistory = true) {
  if (recordHistory) pushHistory(newConfig)
  emit('update:modelValue', newConfig)
}

function ensureConfig(): LayoutConfig {
  if (!props.modelValue) {
    const newConfig: LayoutConfig = { components: [], style: ''}
    updateConfig(newConfig, false)
    pushHistory(newConfig)
    return newConfig
  }
  return props.modelValue
}

// ============ 拖放：从面板拖出 ============
function onPaletteDragStart(e: DragEvent, item: PaletteItem) {
  draggingPaletteType.value = item.type
  draggingComponentId.value = null
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'copy'
    e.dataTransfer.setData('text/plain', `palette:${item.type}`)
  }
}

function onPaletteDragEnd() {
  draggingPaletteType.value = null
  dropTargetId.value = null
  dragOverCanvas.value = false
}

// ============ 拖放：画布内排序 ============
function onComponentDragStart(e: DragEvent, comp: LayoutComponent) {
  if (lockedIds.value.has(comp.id)) {
    e.preventDefault()
    return
  }
  draggingComponentId.value = comp.id
  draggingPaletteType.value = null
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', `component:${comp.id}`)
  }
}

function onComponentDragEnd() {
  draggingComponentId.value = null
  dropTargetId.value = null
  dragOverCanvas.value = false
}

// ============ 拖放：放置目标处理============
function onCanvasDragOver(e: DragEvent) {
  e.preventDefault()
  dragOverCanvas.value = true
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = draggingPaletteType.value ? 'copy' : 'move'
  }
}

function onCanvasDragLeave() {
  dragOverCanvas.value = false
}

function onCanvasDrop(e: DragEvent) {
  e.preventDefault()
  e.stopPropagation()
  dragOverCanvas.value = false
  const data = e.dataTransfer?.getData('text/plain') || ''

  if (data.startsWith('palette:')) {
    const type = data.slice('palette:'.length)
    const paletteItem = getPaletteItem(type)
    if (!paletteItem) return
    const newComp = createComponent(paletteItem)
    const cfg = ensureConfig()
    // 如果有选中的容器组件，添加到其内部；否则添加到根级
    if (selectedId.value) {
      const target = findComponent(cfg.components, selectedId.value)
      if (target && isContainerType(target.type)) {
        updateConfig({ ...cfg, components: appendToTree(cfg.components, selectedId.value, newComp) })
        selectedId.value = newComp.id
        return
      }
    }
    updateConfig({ ...cfg, components: [...cfg.components, newComp] })
    selectedId.value = newComp.id
  } else if (data.startsWith('component:')) {
    const fromId = data.slice('component:'.length)
    const cfg = ensureConfig()
    if (dropTargetId.value) {
      updateConfig({ ...cfg, components: moveComponent(cfg.components, fromId, dropTargetId.value, dropPosition.value) })
    } else {
      // 移到根级末尾
      const source = findComponent(cfg.components, fromId)
      if (source) {
        let tree = removeComponent(cfg.components, fromId)
        tree = [...tree, source]
        updateConfig({ ...cfg, components: tree })
      }
    }
  }
  dropTargetId.value = null
}

function appendToTree(components: LayoutComponent[], parentId: string, child: LayoutComponent): LayoutComponent[] {
  return components.map((c) => {
    if (c.id === parentId) {
      return { ...c, children: [...(c.children || []), child] }
    }
    if (c.children) {
      return { ...c, children: appendToTree(c.children, parentId, child) }
    }
    return c
  })
}

function onItemDragOver(e: DragEvent, comp: LayoutComponent) {
  e.preventDefault()
  e.stopPropagation()
  dropTargetId.value = comp.id
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  const y = e.clientY - rect.top
  const h = rect.height
  if (isContainerType(comp.type)) {
    if (y < h * 0.25) dropPosition.value = 'before'
    else if (y > h * 0.75) dropPosition.value = 'after'
    else dropPosition.value = 'inside'
  } else {
    dropPosition.value = y < h / 2 ? 'before' : 'after'
  }
}

function onItemDrop(e: DragEvent, comp: LayoutComponent) {
  e.preventDefault()
  e.stopPropagation()
  const data = e.dataTransfer?.getData('text/plain') || ''
  const cfg = ensureConfig()

  if (data.startsWith('palette:')) {
    const type = data.slice('palette:'.length)
    const paletteItem = getPaletteItem(type)
    if (!paletteItem) return
    const newComp = createComponent(paletteItem)
    if (dropPosition.value === 'inside' && isContainerType(comp.type)) {
      updateConfig({ ...cfg, components: appendToTree(cfg.components, comp.id, newComp) })
    } else {
      updateConfig({ ...cfg, components: insertRelativeComponent(cfg.components, comp.id, newComp, dropPosition.value) })
    }
    selectedId.value = newComp.id
  } else if (data.startsWith('component:')) {
    const fromId = data.slice('component:'.length)
    if (fromId === comp.id) return
    if (dropPosition.value === 'inside' && isContainerType(comp.type)) {
      updateConfig({ ...cfg, components: moveComponent(cfg.components, fromId, comp.id, 'inside') })
    } else {
      updateConfig({ ...cfg, components: moveComponent(cfg.components, fromId, comp.id, dropPosition.value) })
    }
  }
  dropTargetId.value = null
}

// ============ 组件操作 ============
function selectComponent(id: string) {
  selectedId.value = id
  rightPanelTab.value = 'props'
}

function deleteComponent(id: string) {
  const cfg = ensureConfig()
  updateConfig({ ...cfg, components: removeComponent(cfg.components, id) })
  if (selectedId.value === id) selectedId.value = null
  hiddenIds.value.delete(id)
  lockedIds.value.delete(id)
  message.success('已删除组件')
}

function duplicateComponent(id: string) {
  const cfg = ensureConfig()
  const comp = findComponent(cfg.components, id)
  if (!comp) return
  const clone = cloneComponentTree(comp)
  updateConfig({ ...cfg, components: insertRelativeComponent(cfg.components, id, clone, 'after') })
  selectedId.value = clone.id
  message.success('已复制组件')
}

function moveUp(id: string) {
  const cfg = ensureConfig()
  const moved = moveSibling(cfg.components, id, -1)
  if (moved !== cfg.components) updateConfig({ ...cfg, components: moved })
}

function moveDown(id: string) {
  const cfg = ensureConfig()
  const moved = moveSibling(cfg.components, id, 1)
  if (moved !== cfg.components) updateConfig({ ...cfg, components: moved })
}

function moveSibling(components: LayoutComponent[], id: string, direction: -1 | 1): LayoutComponent[] {
  const idx = components.findIndex((c) => c.id === id)
  if (idx >= 0) {
    const nextIdx = idx + direction
    if (nextIdx < 0 || nextIdx >= components.length) return components
    const result = [...components]
    ;[result[idx], result[nextIdx]] = [result[nextIdx], result[idx]]
    return result
  }
  let changed = false
  const result = components.map((c) => {
    if (!c.children || !c.children.length) return c
    const nextChildren = moveSibling(c.children, id, direction)
    if (nextChildren !== c.children) {
      changed = true
      return { ...c, children: nextChildren }
    }
    return c
  })
  return changed ? result : components
}

function clearAll() {
  updateConfig({ components: [], style: ''})
  selectedId.value = null
  hiddenIds.value.clear()
  lockedIds.value.clear()
  message.success('已清空画布')
}

function toggleHidden(id: string) {
  if (hiddenIds.value.has(id)) hiddenIds.value.delete(id)
  else hiddenIds.value.add(id)
}

function toggleLocked(id: string) {
  if (lockedIds.value.has(id)) lockedIds.value.delete(id)
  else lockedIds.value.add(id)
}

// ============ 属性编辑============
function updateProp(key: string, value: unknown) {
  if (!selectedComponent.value) return
  const cfg = ensureConfig()
  const updated = updateComponentProps(cfg.components, selectedId.value!, key, value)
  updateConfig({ ...cfg, components: updated })
}

function updateComponentProps(components: LayoutComponent[], id: string, key: string, value: unknown): LayoutComponent[] {
  return components.map((c) => {
    if (c.id === id) {
      return { ...c, props: { ...c.props, [key]: value } }
    }
    if (c.children) {
      return { ...c, children: updateComponentProps(c.children, id, key, value) }
    }
    return c
  })
}

function parseListValue(value: string): string[] {
  return value.split(',').map((s) => s.trim()).filter(Boolean)
}

// ============ 通用样式编辑 ============
function updateStyleProp(key: keyof CommonStyle, value: string | number | boolean | undefined) {
  if (!selectedComponent.value) return
  const cfg = ensureConfig()
  const currentStyle = getCommonStyle(selectedComponent.value.props) || {}
  const newStyle = { ...currentStyle, [key]: value }
  // 如果值为空，删除该字段
  if (value === '' || value == null) {
    delete (newStyle as Record<string, unknown>)[key as string]
  }
  const updated = updateComponentProps(cfg.components, selectedId.value!, '_style', newStyle)
  updateConfig({ ...cfg, components: updated })
}

function applyStylePreset(preset: StylePreset) {
  if (!selectedComponent.value) return
  const cfg = ensureConfig()
  const updated = updateComponentProps(cfg.components, selectedId.value!, '_style', { ...preset.style })
  updateConfig({ ...cfg, components: updated })
  message.success(`已应用预设：${preset.name}`)
}

function clearStyle() {
  if (!selectedComponent.value) return
  const cfg = ensureConfig()
  const updated = updateComponentProps(cfg.components, selectedId.value!, '_style', {})
  updateConfig({ ...cfg, components: updated })
  message.success('已清除样式')
}

// ============ 增强版布局系统回调 ============
function onTemplateSelect(tpl: any) {
  selectedTemplateType.value = tpl.type
  applyTemplate(tpl.type)
  message.success(`已应用模板：${tpl.name}`)
}

function applyStylePresetId(presetId: string) {
  const presets = STYLE_PRESETS || []
  const preset = presets.find((p: any) => p.id === presetId)
  if (preset && selectedComponent.value) {
    const cfg = ensureConfig()
    const updated = updateComponentProps(cfg.components, selectedId.value!, '_style', { ...preset.style })
    updateConfig({ ...cfg, components: updated })
    message.success(`已应用预设：${preset.name}`)
  }
}

// ============ 全局 CSS 编辑 ============
function updateGlobalCss(css: string) {
  globalCss.value = css
  const cfg = ensureConfig()
  updateConfig({ ...cfg, style: css })
}

function sanitizeAndApplyCss() {
  const sanitized = sanitizeCustomCss(globalCss.value)
  if (sanitized !== globalCss.value) {
    globalCss.value = sanitized
    message.warning('已自动移除不安全部CSS 内容')
  }
  const cfg = ensureConfig()
  updateConfig({ ...cfg, style: sanitized })
  message.success('全局 CSS 已保存')
}

// ============ 智能建议 ============
function applySuggestion(suggestion: LayoutSuggestion) {
  if (suggestion.type === 'add-component' && suggestion.componentType) {
    const paletteItem = getPaletteItem(suggestion.componentType)
    if (!paletteItem) return
    const newComp = createComponent(paletteItem)
    const cfg = ensureConfig()
    // 如果选中了容器，添加到容器内；否则添加到根级末尾
    if (selectedId.value) {
      const target = findComponent(cfg.components, selectedId.value)
      if (target && isContainerType(target.type)) {
        updateConfig({ ...cfg, components: appendToTree(cfg.components, selectedId.value, newComp) })
        selectedId.value = newComp.id
        return
      }
    }
    updateConfig({ ...cfg, components: [...cfg.components, newComp] })
    selectedId.value = newComp.id
    message.success(`已添加：${suggestion.title}`)
  }
}

// ============ 预览 ============
const previewContext = computed<RenderContext>(() => ({
  inspectionNo: 'QR-DEMO-001',
  inspectionType: 'IQC',
  inspectionDate: new Date().toLocaleDateString('zh-CN'),
  result: 'pass',
  resultLabel: '合格',
  templateName: '示例检验模板',
  defectCount: 0,
  measurements: props.schemaFields.reduce((acc, f) => {
    acc[f.key] = f.type === 'number' ? (f.min != null ? f.min : 10) : '示例值'
    return acc
  }, {} as Record<string, unknown>) || {},
  schemaFields: props.schemaFields || [],
  remark: '示例备注信息',
  generatedAt: new Date().toLocaleString('zh-CN'),
  ...props.previewContext,
}))

let previewTimer: ReturnType<typeof setTimeout> | null = null

watch(
  [config, () => props.schemaFields, showPreview, previewSize],
  () => {
    if (!showPreview.value) return
    if (previewTimer) clearTimeout(previewTimer)
    previewTimer = setTimeout(() => {
      previewDoc.value = renderLayoutToDocument(config.value, previewContext.value)
    }, 200)
  },
  { deep: true, immediate: true },
)

// ============ 键盘快捷键============
function handleKeydown(e: KeyboardEvent) {
  // 仅在未聚焦输入框时处理
  const target = e.target as HTMLElement
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)) return
  if ((e.ctrlKey || e.metaKey) && e.key === 'z' && !e.shiftKey) {
    e.preventDefault()
    undo()
  } else if ((e.ctrlKey || e.metaKey) && (e.key === 'y' || (e.key === 'z' && e.shiftKey))) {
    e.preventDefault()
    redo()
  } else if (e.key === 'Delete' && selectedId.value) {
    e.preventDefault()
    deleteComponent(selectedId.value)
  } else if (e.key === 'Escape') {
    selectedId.value = null
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})
onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})

// ============ 组件类型标签颜色 ============
const typeColors: Record<string, string> = {
  header: '#165DFF',
  section: '#722ED1',
  card: '#722ED1',
  'flex-row': '#0FC6C2',
  'flex-col': '#0FC6C2',
  grid: '#0FC6C2',
  tabs: '#722ED1',
  absolute: '#722ED1',
  columns: '#0FC6C2',
  heading: '#FF7D00',
  text: '#86909c',
  table: '#00B42A',
  'measurement-grid': '#F53F3F',
  'meta-info': '#3491FA',
  image: '#7BE188',
  signature: '#D9A81E',
  barcode: '#5B5FE9',
  hr: '#c0c4cc',
  spacer: '#c0c4cc',
  footer: '#86909c',
}

function getTypeColor(type: string): string {
  return extendedTypeColors[type] || typeColors[type] || '#86909c'
}

function getComponentLabel(comp: LayoutComponent): string {
  const palette = getPaletteItem(comp.type)
  return palette?.label || comp.type
}

function getComponentIcon(comp: LayoutComponent): string {
  const palette = getPaletteItem(comp.type)
  return palette?.icon || ''
}

function getPaletteItem(type: string): PaletteItem | undefined {
  return mergedPalette.value.find((p) => p.type === type) || COMPONENT_PALETTE.find((p) => p.type === type)
}

function getComponentSummary(comp: LayoutComponent): string {
  const p = comp.props || {}
  switch (comp.type) {
    case 'header': return String(p.title || '')
    case 'section': return String(p.title || '')
    case 'card': return String(p.title || '')
    case 'heading': return String(p.text || '')
    case 'text': return String(p.text || '').slice(0, 40)
    case 'table': return `${Array.isArray(p.headers) ? p.headers.length : 0} 列`
    case 'measurement-grid': return `${props.schemaFields.length || 0} 个字段`
    case 'meta-info': return `${Array.isArray(p.fields) ? p.fields.length : 0} 项`
    case 'image': return String(p.alt || '图片')
    case 'signature': return `${Array.isArray(p.roles) ? p.roles.length : 0} 个签章`
    case 'footer': return String(p.company || '')
    case 'flex-row': return `横向 ${comp.children?.length || 0} 项`
    case 'flex-col': return `纵向 ${comp.children?.length || 0} 项`
    case 'grid': return `${p.columns || 3} ${comp.children?.length || 0} 项`
    case 'tabs': return `${Array.isArray(p.tabLabels) ? p.tabLabels.length : 0} 标签`
    case 'absolute': return `${comp.children?.length || 0} 个元素`
    // 新增组件摘要
    case 'chart':
      return `${p.chartType || '折线图'} · ${(p.dataColumns as unknown[] | undefined)?.length || 0} 列`
    case 'qrcode': return `二维码 · ${String(p.binding || 'inspection_no')}`
    case 'richtext': return `富文本 · ${String((p.text || '') as string).slice(0, 24)}`
    case 'condition': return `条件 · ${String(p.field || '')}`
    case 'repeat': return `重复 · ${String(p.field || '')}`
    default: return ''
  }
}

// 本地扩展的组件面板：chart / qrcode / signature / richtext / condition / repeat
// 注：signature 在 layoutRenderer 中已存在，此处新建"签章矩形"版保持兼容
const EXTRA_PALETTE_ITEMS: PaletteItem[] = [
  {
    type: 'chart',
    label: '图表',
    icon: '📊',
    description: 'SVG 折线/柱状/圆环境',
    category: 'media',
    defaultProps: {
      chartType: 'line',
      color: '#165DFF',
      dataColumns: [],
      showAxis: true,
      title: '',
      width: 480,
      height: 240,
    },
    isContainer: false,
  },
  {
    type: 'qrcode',
    label: '二维护',
    icon: '',
    description: '基于绑定字段生成二维码占位',
    category: 'media',
    defaultProps: {
      binding: 'inspection_no',
      size: 120,
      caption: '',
    },
    isContainer: false,
  },
  {
    type: 'signature',
    label: '签章矩形',
    icon: '',
    description: '待审核批准签章占位矩形',
    category: 'media',
    defaultProps: {
      roles: ['检验员', '审核心', '批准'],
      layout: 'horizontal',
    },
    isContainer: false,
  },
  {
    type: 'richtext',
    label: '富文本',
    icon: 'T',
    description: '可直接编辑的富文本段名',
    category: 'content',
    defaultProps: {
      text: '<p>在此输入说明文本合</p>',
      align: 'left',
    },
    isContainer: false,
  },
  {
    type: 'condition',
    label: '条件一',
    icon: '',
    description: '按字段条件开关其下内容',
    category: 'content',
    defaultProps: {
      field: '',
      operator: 'not-empty',
      value: '',
    },
    isContainer: true,
  },
  {
    type: 'repeat',
    label: '重复制',
    icon: '',
    description: '对数组字段逐项渲染子组件',
    category: 'content',
    defaultProps: {
      field: '',
      itemName: 'item',
    },
    isContainer: true,
  },
]

// 扩展颜色映射（本地补充）
const extendedTypeColors: Record<string, string> = {
  chart: '#165DFF',
  qrcode: '#5B5FE9',
  richtext: '#1D2129',
  condition: '#F53F3F',
  repeat: '#00B42A',
}

// 扩展属性schema：为每种新增组件提供可编辑的属性列表
type PropSchema = {
  key: string
  label: string
  type: 'text' | 'textarea' | 'number' | 'select' | 'boolean' | 'string-list'
  options?: string[]
  placeholder?: string
}
function getExtendedPropSchema(componentType: string): PropSchema[] {
  switch (componentType) {
    case 'chart':
      return [
        { key: 'title', label: '标题', type: 'text', placeholder: '图表标题'},
        { key: 'chartType', label: '图表类型', type: 'select', options: ['line', 'bar', 'donut'] },
        { key: 'color', label: '主色', type: 'text', placeholder: '#165DFF' },
        { key: 'dataColumns', label: '数据列（逗号分隔）', type: 'string-list', placeholder: '列A,列B,列C' },
        { key: 'showAxis', label: '显示坐标轴', type: 'boolean' },
        { key: 'width', label: '宽度', type: 'number' },
        { key: 'height', label: '高度', type: 'number' },
      ]
    case 'qrcode':
      return [
        { key: 'binding', label: '绑定字段', type: 'text', placeholder: 'inspection_no' },
        { key: 'caption', label: '下方文字', type: 'text' },
        { key: 'size', label: '尺寸(px)', type: 'number' },
      ]
    case 'signature':
      return [
        { key: 'roles', label: '签章角色（逗号分隔）', type: 'string-list', placeholder: '检验员,审核,批准'},
        { key: 'layout', label: '布局方向', type: 'select', options: ['horizontal', 'vertical'] },
      ]
    case 'richtext':
      return [
        { key: 'text', label: 'HTML 富文本', type: 'textarea' },
        { key: 'align', label: '对齐方式', type: 'select', options: ['left', 'center', 'right'] },
      ]
    case 'condition':
      return [
        { key: 'field', label: '条件字段', type: 'text' },
        { key: 'operator', label: '判断方式', type: 'select', options: ['not-empty', 'empty', 'eq', 'ne', 'gt', 'lt'] },
        { key: 'value', label: '比较', type: 'text' },
      ]
    case 'repeat':
      return [
        { key: 'field', label: '数组字段', type: 'text' },
        { key: 'itemName', label: '子项名（模板中使用）', type: 'text' },
      ]
    default:
      return []
  }
}

// 合并基础 + 扩展属性schema：优先使用扩展；否则回退基础
function getMergedPropSchema(componentType: string): PropSchema[] {
  const extended = getExtendedPropSchema(componentType)
  if (extended.length > 0) return extended
  return (getPropSchema(componentType) as PropSchema[]) || []
}

// 合并调色板：基础 + 扩展；使用set 避免重复
const mergedPalette = computed<PaletteItem[]>(() => {
  const extra = [...EXTRA_PALETTE_ITEMS]
  const existingTypes = new Set(COMPONENT_PALETTE.map((p) => p.type))
  const overridden = extra.filter((p) => existingTypes.has(p.type))
  const added = extra.filter((p) => !existingTypes.has(p.type))
  const base = COMPONENT_PALETTE.map((p) => {
    const over = overridden.find((o) => o.type === p.type)
    return over || p
  })
  return [...base, ...added]
})

function isContainerType(type: string): boolean {
  const local = EXTRA_PALETTE_ITEMS.find((p) => p.type === type)
  return isBaseContainerType(type) || (local?.isContainer === true)
}

// 高级渲染预览：打开 modal 调用后端接口
const showAdvancedPreview = ref(false)
const advancedPreviewHtml = ref('')
const advancedPreviewFormat = ref<'html' | 'pdf' | 'docx' | 'xlsx'>('html')
const advancedPreviewLoading = ref(false)

async function openAdvancedPreview(): Promise<void> {
  showAdvancedPreview.value = true
  advancedPreviewHtml.value = ''
  advancedPreviewLoading.value = true
  try {
    const id = props.previewContext.inspectionNo || 'preview'
    const htmlOrBlob = await renderReport(String(id), advancedPreviewFormat.value, {
      layout_override: props.modelValue || undefined,
    })
    if (typeof htmlOrBlob === 'string') {
      advancedPreviewHtml.value = htmlOrBlob
    } else {
      advancedPreviewHtml.value =
        '<div style="padding:24px;color:#86909c">已生成二进制报告，请点击"下载报告"另存为文件。</div>'
    }
  } catch (e) {
    advancedPreviewHtml.value =
      '<div style="padding:24px;color:#f53f3f">渲染失败：接口尚未部署或网络异常。</div>'
  } finally {
    advancedPreviewLoading.value = false
  }
}

function downloadAdvancedReport(): void {
  const id = props.previewContext.inspectionNo || 'report'
  renderReport(String(id), advancedPreviewFormat.value, {
    layout_override: props.modelValue || undefined,
  }).then((res: string | Blob) => {
    if (typeof res === 'string') {
      // html 或字符串：另存为 .html
      const blob = new Blob([res], { type: 'text/html;charset=utf-8' })
      triggerDownload(blob, `${id}.html`)
    } else {
      const ext = advancedPreviewFormat.value
      triggerDownload(res, `${id}.${ext}`)
    }
  })
}

function triggerDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}


// 按类别分组的组件面板
const paletteByCategory = computed(() => {
  const categories: { name: string; label: string; items: PaletteItem[] }[] = [
    { name: 'container', label: '布局容器', items: [] },
    { name: 'content', label: '内容组件', items: [] },
    { name: 'media', label: '媒体签章', items: [] },
    { name: 'utility', label: '工具组件', items: [] },
  ]
  for (const item of mergedPalette.value) {
    const cat = categories.find((c) => c.name === item.category)
    if (cat) cat.items.push(item)
  }
  return categories.filter((c) => c.items.length > 0)
})

// 右侧面板标签页配置
const rightPanelTabs: { key: RightPanelTab; label: string }[] = [
  { key: 'props', label: '属性'},
  { key: 'style', label: '样式'},
  { key: 'template', label: '模板'},
  { key: 'layers', label: '图层'},
  { key: 'suggestions', label: '建议'},
]

// 图层树：递归渲染
interface LayerNode {
  comp: LayoutComponent
  level: number
}
const layerTree = computed<LayerNode[]>(() => {
  const nodes: LayerNode[] = []
  const walk = (comps: LayoutComponent[], level: number) => {
    for (const c of comps) {
      nodes.push({ comp: c, level })
      if (c.children && c.children.length) {
        walk(c.children, level + 1)
      }
    }
  }
  walk(config.value.components, 0)
  return nodes
})
</script>

<template>
  <div class="layout-designer">
    <!-- 顶部工具有-->
    <div class="designer-toolbar">
      <NSpace align="center" :size="8">
        <span class="toolbar-title">布局设计算</span>
        <NTag size="small" type="info" :bordered="false">{{ componentCount }} 个组件</NTag>
        <NTag v-if="suggestions.length" size="small" type="warning" :bordered="false">{{ suggestions.length }} 条建议</NTag>
      </NSpace>
      <NSpace :size="6">
        <!-- 撤销/重做 -->
        <NTooltip trigger="hover">
          <template #trigger>
            <NButton size="small" ghost :disabled="!canUndo" @click="undo"></NButton>
          </template>
          撤销 (Ctrl+Z)
        </NTooltip>
        <NTooltip trigger="hover">
          <template #trigger>
            <NButton size="small" ghost :disabled="!canRedo" @click="redo">↪</NButton>
          </template>
          重做 (Ctrl+Y)
        </NTooltip>
        <NDivider vertical />
        <!-- 快速模板-->
        <NTooltip trigger="hover">
          <template #trigger>
            <NButton size="small" type="primary" ghost @click="rightPanelTab = 'template'">模板</NButton>
          </template>
          选择布局模板
        </NTooltip>
        <NDivider vertical />
        <!-- 响应式预览尺寸-->
        <NRadioGroup v-model:value="previewSize" size="small">
          <NRadioButton value="a4">A4</NRadioButton>
          <NRadioButton value="tablet">平板</NRadioButton>
          <NRadioButton value="mobile">手机</NRadioButton>
          <NRadioButton value="full">自适应</NRadioButton>
        </NRadioGroup>
        <NDivider vertical />
        <NButton size="small" :type="showPreview ? 'primary' : 'default'" ghost @click="showPreview = !showPreview">
          {{ showPreview ? '隐藏预览': '显示预览'}}
        </NButton>
        <NButton size="small" ghost @click="showCssEditor = !showCssEditor">
          {{ showCssEditor ? '隐藏CSS' : '全局CSS' }}
        </NButton>
        <NPopconfirm v-if="config.components.length" @positive-click="clearAll">
          <template #trigger>
            <NButton size="small" ghost type="error">清空</NButton>
          </template>
          确认清空所有组件？
        </NPopconfirm>
      </NSpace>
    </div>

    <!-- 智能建议解-->
    <div v-if="showSuggestions && suggestions.length" class="suggestions-bar">
      <div class="suggestions-header">
        <span class="suggestions-title">智能建议</span>
        <NButton size="tiny" ghost @click="showSuggestions = false">×</NButton>
      </div>
      <div class="suggestions-list">
        <div v-for="s in suggestions.slice(0, 5)" :key="s.id"
class="suggestion-item" :class="`suggestion-${s.type}`"
          @click="applySuggestion(s)"
        >
          <span class="suggestion-icon">
            <template v-if="s.type === 'add-component'">+</template>
            <template v-else-if="s.type === 'optimize-layout'"></template>
            <template v-else-if="s.type === 'security-tip'"></template>
            <template v-else>⋯</template>
          </span>
          <div class="suggestion-content">
            <div class="suggestion-name">{{ s.title }}</div>
            <div class="suggestion-desc">{{ s.description }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 全局 CSS 编辑器-->
    <div v-if="showCssEditor" class="css-editor-bar">
      <div class="css-editor-header">
        <span>全局自定义CSS（白名单净化）</span>
        <NSpace :size="6">
          <NButton size="tiny" type="primary" @click="sanitizeAndApplyCss">保存并净化</NButton>
        </NSpace>
      </div>
      <NInput type="textarea" :value="globalCss" placeholder="输入全局 CSS，如 .section { background: #f7f8fa; } 仅支持白名单属性"
        :rows="4"
        size="small" @update:value="updateGlobalCss"
      />
    </div>

    <div class="designer-body" :class="{ 'with-preview': showPreview }">
      <!-- 左侧：组件面板（按类别分组） -->
      <div class="palette-pane">
        <div class="pane-header">组件一</div>
        <div class="palette-list">
          <div v-for="cat in paletteByCategory" :key="cat.name" class="palette-category">
            <div class="category-title">{{ cat.label }}</div>
            <div v-for="item in cat.items" :key="item.type"
              class="palette-item"
              draggable="true"
              @dragstart="onPaletteDragStart($event, item)"
              @dragend="onPaletteDragEnd"
            >
              <span class="palette-icon">{{ item.icon }}</span>
              <div class="palette-info">
                <div class="palette-label">{{ item.label }}</div>
                <div class="palette-desc">{{ item.description }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 中间：画布-->
      <div class="canvas-pane">
        <div class="pane-header">
          <span>画布</span>
          <span class="pane-hint">从左侧拖拽组件到此处 · 支持嵌套容器</span>
        </div>
        <div
class="canvas-area" :class="{ 'drag-over': dragOverCanvas }"
          @dragover="onCanvasDragOver"
          @dragleave="onCanvasDragLeave"
          @drop="onCanvasDrop"
        >
          <NEmpty v-if="!config.components.length" description="拖拽左侧组件到此处开始设计" style="padding: 60px 0" />
          <template v-else>
            <div v-for="comp in config.components" :key="comp.id"
class="canvas-item" :class="{
                selected: selectedId === comp.id,
                hidden: hiddenIds.has(comp.id),
                'drop-target-before': dropTargetId === comp.id && dropPosition === 'before',
                'drop-target-after': dropTargetId === comp.id && dropPosition === 'after',
                'drop-target-inside': dropTargetId === comp.id && dropPosition === 'inside',
              }"
              draggable="true"
              @click.stop="selectComponent(comp.id)"
              @dragstart="onComponentDragStart($event, comp)"
              @dragend="onComponentDragEnd"
              @dragover="onItemDragOver($event, comp)"
              @drop="onItemDrop($event, comp)"
            >
              <div class="item-header">
                <span class="item-icon" :style="{ color: getTypeColor(comp.type) }">{{ getComponentIcon(comp) }}</span>
                <span class="item-type">{{ getComponentLabel(comp) }}</span>
                <span v-if="getComponentSummary(comp)" class="item-summary">{{ getComponentSummary(comp) }}</span>
                <span v-if="isContainerType(comp.type)" class="container-badge">容器</span>
                <span class="item-actions">
                  <NTooltip trigger="hover">
                    <template #trigger>
                      <NButton ghost size="tiny" @click.stop="moveUp(comp.id)"></NButton>
                    </template>
                    上移
                  </NTooltip>
                  <NTooltip trigger="hover">
                    <template #trigger>
                      <NButton ghost size="tiny" @click.stop="moveDown(comp.id)"></NButton>
                    </template>
                    下移
                  </NTooltip>
                  <NTooltip trigger="hover">
                    <template #trigger>
                      <NButton ghost size="tiny" @click.stop="toggleHidden(comp.id)">{{ hiddenIds.has(comp.id) ? '显示' : '隐藏' }}</NButton>
                    </template>
                    {{ hiddenIds.has(comp.id) ? '显示': '隐藏'}}
                  </NTooltip>
                  <NTooltip trigger="hover">
                    <template #trigger>
                      <NButton ghost size="tiny" @click.stop="duplicateComponent(comp.id)">⧉</NButton>
                    </template>
                    复制
                  </NTooltip>
                  <NPopconfirm @positive-click="deleteComponent(comp.id)">
                    <template #trigger>
                      <NButton ghost size="tiny" type="error" @click.stop>✕</NButton>
                    </template>
                    删除该组件？
                  </NPopconfirm>
                </span>
              </div>
              <!-- 容器组件：渲染子组件 -->
              <div v-if="comp.children && comp.children.length" class="item-children">
                <div v-for="child in comp.children" :key="child.id"
class="canvas-item child-item" :class="{
                    selected: selectedId === child.id,
                    hidden: hiddenIds.has(child.id),
                    'drop-target-before': dropTargetId === child.id && dropPosition === 'before',
                    'drop-target-after': dropTargetId === child.id && dropPosition === 'after',
                    'drop-target-inside': dropTargetId === child.id && dropPosition === 'inside',
                  }"
                  draggable="true"
                  @click.stop="selectComponent(child.id)"
                  @dragstart="onComponentDragStart($event, child)"
                  @dragend="onComponentDragEnd"
                  @dragover="onItemDragOver($event, child)"
                  @drop="onItemDrop($event, child)"
                >
                  <div class="item-header item-header--child">
                    <span class="item-icon" :style="{ color: getTypeColor(child.type) }">{{ getComponentIcon(child) }}</span>
                    <span class="item-type">{{ getComponentLabel(child) }}</span>
                    <span v-if="getComponentSummary(child)" class="item-summary">{{ getComponentSummary(child) }}</span>
                    <span v-if="isContainerType(child.type)" class="container-badge">容器</span>
                    <span class="item-actions">
                      <NTooltip trigger="hover">
                        <template #trigger>
                          <NButton ghost size="tiny" @click.stop="moveUp(child.id)">↑</NButton>
                        </template>
                        上移
                      </NTooltip>
                      <NTooltip trigger="hover">
                        <template #trigger>
                          <NButton ghost size="tiny" @click.stop="moveDown(child.id)">↓</NButton>
                        </template>
                        下移
                      </NTooltip>
                      <NTooltip trigger="hover">
                        <template #trigger>
                          <NButton ghost size="tiny" @click.stop="duplicateComponent(child.id)">⧉</NButton>
                        </template>
                        复制
                      </NTooltip>
                      <NPopconfirm @positive-click="deleteComponent(child.id)">
                        <template #trigger>
                          <NButton ghost size="tiny" type="error" @click.stop>✕</NButton>
                        </template>
                        删除该组件？
                      </NPopconfirm>
                    </span>
                  </div>
                </div>
              </div>
              <div v-else-if="isContainerType(comp.type)" class="item-empty-hint">
                拖拽组件到此处添加子组件
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- 右侧：属性样式/图层/建议 面板 -->
      <div class="right-pane">
        <div class="right-tabs">
          <button v-for="tab in rightPanelTabs" :key="tab.key"
class="right-tab" :class="{ active: rightPanelTab === tab.key }"
            @click="rightPanelTab = tab.key"
          >
            {{ tab.label }}
            <NBadge v-if="tab.key === 'suggestions' && suggestions.length" :value="suggestions.length" :max="9" type="warning" />
          </button>
        </div>

        <div class="right-content">
          <!-- 属性面板（增强版） -->
          <div v-if="rightPanelTab === 'props'" class="property-area">
            <PropertyPanel
              :selected-area="selectedArea"
              :selected-component="selectedComponent"
              :direction="enhancedConfig.direction || 'column'" @update:selected-area="(area) => { selectedArea = area; updateLayoutConfig({ areas: enhancedConfig.areas.map(a => a.id === area.id ? area : a) }) }"
              @update:component-prop="(key, value) => updateProp(key, value)"
              @apply-style-preset="(presetId) => applyStylePresetId(presetId)"
              @change-direction="(dir) => updateLayoutConfig({ direction: dir as LayoutDirection })"
            />
            <div v-if="selectedComponent" class="property-form">
              <NDivider style="margin: 8px 0" />
              <div class="property-component-info">
                <span class="item-icon" :style="{ color: getTypeColor(selectedComponent.type) }">{{ getComponentIcon(selectedComponent) }}</span>
                <span class="property-type-name">{{ getComponentLabel(selectedComponent) }}</span>
              </div>
              <template v-for="prop in getMergedPropSchema(selectedComponent.type)" :key="prop.key">
                <div class="property-row">
                  <label class="property-label">{{ prop.label }}</label>
                  <NInput v-if="prop.type === 'text'" :value="String(selectedComponent.props[prop.key] ?? '')"
                    :placeholder="prop.placeholder"
                    size="small" @update:value="(v: string) => updateProp(prop.key, v)"
                  />
                  <NInput
                    v-else-if="prop.type === 'textarea'"
                    type="textarea" :value="String(selectedComponent.props[prop.key] ?? '')"
                    :placeholder="prop.placeholder" size="small" :rows="3" @update:value="(v: string) => updateProp(prop.key, v)"
                  />
                  <NInputNumber v-else-if="prop.type === 'number'" :value="Number(selectedComponent.props[prop.key] ?? 0)"
                    size="small" @update:value="(v: number | null) => updateProp(prop.key, v ?? 0)"
                  />
                  <NSelect v-else-if="prop.type === 'select'" :value="String(selectedComponent.props[prop.key] ?? '')"
                    :options="(prop.options || []).map(o => ({ label: o, value: o }))"
                    size="small" @update:value="(v: string) => updateProp(prop.key, v)"
                  />
                  <NSwitch v-else-if="prop.type === 'boolean'" :value="Boolean(selectedComponent.props[prop.key])"
                    size="small" @update:value="(v: boolean) => updateProp(prop.key, v)"
                  />
                </div>
              </template>
              <template v-if="selectedComponent.type === 'table'">
                <div class="property-row">
                  <label class="property-label">表头列（逗号分隔）</label>
                  <NInput
                    :value="(Array.isArray(selectedComponent.props.headers) ? selectedComponent.props.headers : []).join(', ')"
                    placeholder="检验项目, 标准值, 实测值, 判定"
                    size="small" @update:value="(v: string) => updateProp('headers', parseListValue(v))"
                  />
                </div>
              </template>
              <template v-if="selectedComponent.type === 'signature'">
                <div class="property-row">
                  <label class="property-label">签章角色（逗号分隔）</label>
                  <NInput
                    :value="(Array.isArray(selectedComponent.props.roles) ? selectedComponent.props.roles : []).join(', ')"
                    placeholder="检验员, 审核, 批准"
                    size="small" @update:value="(v: string) => updateProp('roles', parseListValue(v))"
                  />
                </div>
              </template>
              <template v-if="selectedComponent.type === 'meta-info'">
                <div class="property-row">
                  <label class="property-label">字段（逗号分隔）</label>
                  <NInput
                    :value="(Array.isArray(selectedComponent.props.fields) ? selectedComponent.props.fields : []).join(', ')"
                    placeholder="inspection_no, inspection_type, inspection_date, result"
                    size="small" @update:value="(v: string) => updateProp('fields', parseListValue(v))"
                  />
                </div>
              </template>
              <template v-if="selectedComponent.type === 'tabs'">
                <div class="property-row">
                  <label class="property-label">标签名称（逗号分隔）</label>
                  <NInput
                    :value="(Array.isArray(selectedComponent.props.tabLabels) ? selectedComponent.props.tabLabels : []).join(', ')"
                    placeholder="基本信息, 检验数据, 签章"
                    size="small" @update:value="(v: string) => updateProp('tabLabels', parseListValue(v))"
                  />
                </div>
              </template>
            </div>
          </div>

          <!-- 样式面板 -->
          <div v-else-if="rightPanelTab === 'style'" class="property-area">
            <NEmpty v-if="!selectedComponent" description="选择一个组件以编辑样式" style="padding: 40px 0" />
            <template v-else>
              <div class="property-component-info">
                <span class="item-icon" :style="{ color: getTypeColor(selectedComponent.type) }">{{ getComponentIcon(selectedComponent) }}</span>
                <span class="property-type-name">{{ getComponentLabel(selectedComponent) }} · 样式</span>
              </div>
              <NDivider style="margin: 8px 0" />

              <!-- 样式预设 -->
              <div class="style-section">
                <div class="style-section-title">样式预设</div>
                <div class="preset-grid">
                  <div v-for="preset in STYLE_PRESETS" :key="preset.id"
                    class="preset-item"
                    @click="applyStylePreset(preset)"
                  >
                    <div class="preset-preview" :style="{ background: preset.preview }"></div>
                    <div class="preset-name">{{ preset.name }}</div>
                  </div>
                </div>
                <NButton size="tiny" ghost type="error" @click="clearStyle">清除样式</NButton>
              </div>

              <NDivider style="margin: 8px 0" />

              <!-- 尺寸 -->
              <NCollapse :default-expanded-names="['size', 'spacing']">
                <NCollapseItem title="尺寸" name="size">
                  <div class="style-row-2col">
                    <div class="style-cell">
                      <label>宽度</label>
                      <NInput :value="selectedStyle.width || ''" placeholder="auto" size="tiny" @update:value="(v: string) => updateStyleProp('width', v)" />
                    </div>
                    <div class="style-cell">
                      <label>高度</label>
                      <NInput :value="selectedStyle.height || ''" placeholder="auto" size="tiny" @update:value="(v: string) => updateStyleProp('height', v)" />
                    </div>
                    <div class="style-cell">
                      <label>最小宽度</label>
                      <NInput :value="selectedStyle.minWidth || ''" placeholder="-" size="tiny" @update:value="(v: string) => updateStyleProp('minWidth', v)" />
                    </div>
                    <div class="style-cell">
                      <label>最大宽度</label>
                      <NInput :value="selectedStyle.maxWidth || ''" placeholder="-" size="tiny" @update:value="(v: string) => updateStyleProp('maxWidth', v)" />
                    </div>
                  </div>
                </NCollapseItem>

                <NCollapseItem title="间距" name="spacing">
                  <div class="style-row-2col">
                    <div class="style-cell">
                      <label>外边距</label>
                      <NInput :value="selectedStyle.margin || ''" placeholder="0" size="tiny" @update:value="(v: string) => updateStyleProp('margin', v)" />
                    </div>
                    <div class="style-cell">
                      <label>内边距</label>
                      <NInput :value="selectedStyle.padding || ''" placeholder="0" size="tiny" @update:value="(v: string) => updateStyleProp('padding', v)" />
                    </div>
                  </div>
                </NCollapseItem>

                <NCollapseItem title="边框与背景" name="border">
                  <div class="style-form">
                    <div class="style-row">
                      <label>边框</label>
                      <NInput :value="selectedStyle.border || ''" placeholder="1px solid #e5e6eb" size="tiny" @update:value="(v: string) => updateStyleProp('border', v)" />
                    </div>
                    <div class="style-row-2col">
                      <div class="style-cell">
                        <label>圆角</label>
                        <NInput :value="selectedStyle.borderRadius || ''" placeholder="0" size="tiny" @update:value="(v: string) => updateStyleProp('borderRadius', v)" />
                      </div>
                      <div class="style-cell">
                        <label>阴影</label>
                        <NInput :value="selectedStyle.boxShadow || ''" placeholder="none" size="tiny" @update:value="(v: string) => updateStyleProp('boxShadow', v)" />
                      </div>
                    </div>
                    <div class="style-row">
                      <label>背景色</label>
                      <NInput :value="selectedStyle.background || ''" placeholder="transparent" size="tiny" @update:value="(v: string) => updateStyleProp('background', v)" />
                    </div>
                  </div>
                </NCollapseItem>

                <NCollapseItem title="字体" name="font">
                  <div class="style-form">
                    <div class="style-row-2col">
                      <div class="style-cell">
                        <label>字体颜色</label>
                        <NInput :value="selectedStyle.color || ''" placeholder="inherit" size="tiny" @update:value="(v: string) => updateStyleProp('color', v)" />
                      </div>
                      <div class="style-cell">
                        <label>字体大小</label>
                        <NInput :value="selectedStyle.fontSize || ''" placeholder="14px" size="tiny" @update:value="(v: string) => updateStyleProp('fontSize', v)" />
                      </div>
                    </div>
                    <div class="style-row-2col">
                      <div class="style-cell">
                        <label>字体粗细</label>
                        <NSelect
                          :value="selectedStyle.fontWeight || ''"
                          :options="[
                            { label: '默认', value: ''},
                            { label: '细体 300', value: '300' },
                            { label: '常规 400', value: '400' },
                            { label: '中等 500', value: '500' },
                            { label: '粗体 600', value: '600' },
                            { label: '特粗 700', value: '700' },
                          ]"
                          size="tiny" @update:value="(v: string) => updateStyleProp('fontWeight', v)"
                        />
                      </div>
                      <div class="style-cell">
                        <label>文本对齐</label>
                        <NSelect
                          :value="selectedStyle.textAlign || ''"
                          :options="[
                            { label: '默认', value: ''},
                            { label: '左对齐', value: 'left' },
                            { label: '居中', value: 'center' },
                            { label: '右对齐', value: 'right' },
                            { label: '两端', value: 'justify' },
                          ]"
                          size="tiny" @update:value="(v: string) => updateStyleProp('textAlign', v)"
                        />
                      </div>
                    </div>
                  </div>
                </NCollapseItem>

                <NCollapseItem title="高级" name="advanced">
                  <div class="style-form">
                    <div class="style-row-2col">
                      <div class="style-cell">
                        <label>透明细(0-1)</label>
                        <NInputNumber
                          :value="selectedStyle.opacity != null ? Number(selectedStyle.opacity) :null"
                          :min="0"
                          :max="1"
                          :step="0.1"
                          size="tiny"
                          placeholder="1" @update:value="(v: number | null) => updateStyleProp('opacity', v ?? '')"
                        />
                      </div>
                      <div class="style-cell">
                        <label>显示模式</label>
                        <NSelect
                          :value="selectedStyle.display || ''"
                          :options="[
                            { label: '默认', value: ''},
                            { label: 'block', value: 'block' },
                            { label: 'inline', value: 'inline' },
                            { label: 'flex', value: 'flex' },
                            { label: 'inline-block', value: 'inline-block' },
                            { label: 'none', value: 'none' },
                          ]"
                          size="tiny" @update:value="(v: string) => updateStyleProp('display', v)"
                        />
                      </div>
                    </div>
                    <div class="style-row">
                      <label>CSS 类名</label>
                      <NInput
                        :value="selectedStyle.className || ''"
                        placeholder="my-class"
                        size="tiny" @update:value="(v: string) => updateStyleProp('className', sanitizeClassName(v))"
                      />
                    </div>
                    <div class="style-row">
                      <label>自定义CSS（白名单净化）</label>
                      <NInput type="textarea" :value="selectedStyle.customStyle || ''"
                        placeholder="如：letter-spacing: 1px; text-transform: uppercase;"
                        :rows="3"
                        size="tiny" @update:value="(v: string) => updateStyleProp('customStyle', v)"
                      />
                      <div class="style-hint">仅支持白名单 CSS 属性，自动移除危险内容</div>
                    </div>
                  </div>
                </NCollapseItem>
              </NCollapse>
            </template>
          </div>

          <!-- 模板面板 -->
          <div v-else-if="rightPanelTab === 'template'" class="property-area template-panel">
            <div class="template-panel-header">
              <span>布局模板</span>
              <span class="template-count">{{ categories.length }} · 30+ 模板</span>
            </div>
            <TemplateSelector
              :active-template="selectedTemplateType"
              @select="onTemplateSelect"
            />
            <NDivider />
            <div class="template-actions">
              <span class="template-actions-title">当前布局信息</span>
              <div class="layout-info-grid">
                <div class="layout-info-item">
                  <label>方向</label>
                  <span>{{ enhancedConfig.direction || 'column' }}</span>
                </div>
                <div class="layout-info-item">
                  <label>区域</label>
                  <span>{{ enhancedConfig.areas.length || 0 }}</span>
                </div>
                <div class="layout-info-item">
                  <label>响应式</label>
                  <span>{{ enhancedConfig.responsive?.length || 0 }} 断点</span>
                </div>
                <div class="layout-info-item">
                  <label>布局分析</label>
                  <span v-if="analysis.totalNodes > 0">
                    {{ analysis.containerCount }}容器 {{ analysis.contentCount }}内容
                  </span>
                  <span v-else style="color:#64748b"></span>
                </div>
              </div>
            </div>
            <NDivider />
            <div class="template-quick-actions">
              <NSpace :size="6">
                <NButton size="tiny" secondary @click="runAnalysis">布局分析</NButton>
                <NButton size="tiny" secondary @click="exportJSON(enhancedConfig)">导出JSON</NButton>
                <NButton size="tiny" secondary @click="exportHTML(enhancedConfig)">导出HTML</NButton>
              </NSpace>
            </div>
          </div>

          <!-- 图层面板 -->
          <div v-else-if="rightPanelTab === 'layers'" class="property-area">
            <div class="layers-header">
              <span>图层结构</span>
              <span class="layers-count">{{ layerTree.length }} </span>
            </div>
            <NEmpty v-if="!layerTree.length" description="暂无组件" style="padding: 30px 0" />
            <div v-else class="layers-list">
              <div v-for="node in layerTree" :key="node.comp.id"
class="layer-node" :class="{
                  selected: selectedId === node.comp.id,
                  hidden: hiddenIds.has(node.comp.id),
                }"
                :style="{ paddingLeft: 12 + node.level * 16 + 'px' }"
                @click="selectComponent(node.comp.id)"
              >
                <span class="layer-icon" :style="{ color: getTypeColor(node.comp.type) }">{{ getComponentIcon(node.comp) }}</span>
                <span class="layer-name">{{ getComponentLabel(node.comp) }}</span>
                <span v-if="getComponentSummary(node.comp)" class="layer-summary">{{ getComponentSummary(node.comp) }}</span>
                <span class="layer-actions">
                  <button class="layer-btn" @click.stop="toggleHidden(node.comp.id)">
                    {{ hiddenIds.has(node.comp.id) ? '隐藏': '显示'}}
                  </button>
                  <button class="layer-btn" @click.stop="toggleLocked(node.comp.id)">
                    {{ lockedIds.has(node.comp.id) ? '🔒': '🔓'}}
                  </button>
                </span>
              </div>
            </div>
          </div>

          <!-- 建议面板 -->
          <div v-else-if="rightPanelTab === 'suggestions'" class="property-area">
            <div class="suggestions-panel">
              <NEmpty v-if="!suggestions.length" description="暂无建议，布局已很完善" style="padding: 30px 0" />
              <div v-else class="suggestion-list-full">
                <div v-for="s in suggestions" :key="s.id"
class="suggestion-card" :class="`suggestion-${s.type}`"
                  @click="applySuggestion(s)"
                >
                  <div class="suggestion-card-header">
                    <span class="suggestion-card-icon">
                      <template v-if="s.type === 'add-component'">+</template>
                      <template v-else-if="s.type === 'optimize-layout'"></template>
                      <template v-else-if="s.type === 'security-tip'"></template>
                      <template v-else></template>
                    </span>
                    <span class="suggestion-card-title">{{ s.title }}</span>
                    <NTag size="tiny" :bordered="false" :type="s.priority >= 70 ? 'error' : s.priority >= 50 ? 'warning' : 'info'">
                      优先级 {{ s.priority }}
                    </NTag>
                  </div>
                  <div class="suggestion-card-desc">{{ s.description }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 预览面板 -->
      <div v-if="showPreview" class="preview-pane">
        <div class="pane-header">
          <span>实时预览</span>
          <span class="pane-hint">{{ previewSize.toUpperCase() }} · sandbox 隔离</span>
          <span class="pane-actions">
            <NButton size="small" type="primary" ghost @click="openAdvancedPreview">高级渲染预览</NButton>
          </span>
        </div>
        <div class="preview-wrapper">
          <div class="preview-frame-container" :style="previewSizeStyle">
            <iframe
              class="preview-frame"
              title="布局预览" sandbox="allow-same-origin" :srcdoc="previewDoc"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- 高级渲染预览 Modal -->
    <n-modal v-model:show="showAdvancedPreview" :mask-closable="false" preset="dialog" :title="'高级渲染预览'" style="width: min(1024px, 95vw)">
      <div style="display:flex;gap:12px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
        <n-select v-model:value="advancedPreviewFormat" :options="[
          { label: 'HTML', value: 'html' },
          { label: 'PDF', value: 'pdf' },
          { label: 'Word', value: 'docx' },
          { label: 'Excel', value: 'xlsx' },
        ]" size="small" style="width: 160px" />
        <NButton size="small" type="primary" @click="openAdvancedPreview" :loading="advancedPreviewLoading">刷新预览</NButton>
        <NButton size="small" @click="downloadAdvancedReport">下载报告</NButton>
      </div>
      <div class="advanced-preview-body" v-html="advancedPreviewHtml" />
    </n-modal>
  </div>
</template>

<style scoped>
.layout-designer {
  display: flex;
  flex-direction: column;
  gap: 8px;
  border: 1px solid var(--glass-border, rgba(148, 163, 184, 0.2));
  border-radius: 12px;
  overflow: hidden;
  background: var(--bg-card, #0f172a);
  color: #e2e8f0;
}

/* 工具有*/
.designer-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #0b1220;
  border-bottom: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
  flex-wrap: wrap;
  gap: 8px;
}

.toolbar-title {
  font-weight: 600;
  font-size: 14px;
  color: #e2e8f0;
}

/* 智能建议解*/
.suggestions-bar {
  background: linear-gradient(90deg, rgba(255, 193, 7, 0.08), rgba(255, 193, 7, 0.02));
  border-bottom: 1px solid rgba(255, 193, 7, 0.2);
  padding: 6px 12px;
}

.suggestions-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 4px;
}

.suggestions-title {
  font-size: 12px;
  font-weight: 600;
  color: #ffc107;
}

.suggestions-list {
  display: flex;
  gap: 8px;
  overflow-x: auto;
  padding-bottom: 2px;
}

.suggestion-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  background: rgba(30, 41, 59, 0.6);
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
  max-width: 240px;
}

.suggestion-item:hover {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.1);
}

.suggestion-icon {
  font-size: 14px;
  font-weight: 600;
  color: #38bdf8;
  flex-shrink: 0;
}

.suggestion-content {
  min-width: 0;
}

.suggestion-name {
  font-size: 12px;
  font-weight: 500;
  color: #e2e8f0;
  white-space: nowrap;
}

.suggestion-desc {
  font-size: 10px;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 180px;
}

.suggestion-security-tip .suggestion-icon { color: #f59e0b; }
.suggestion-optimize-layout .suggestion-icon { color: #10b981; }

/* CSS 编辑器*/
.css-editor-bar {
  background: #0b1220;
  border-bottom: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
  padding: 8px 12px;
}

.css-editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 12px;
  color: #94a3b8;
}

/* 主体区域 */
.designer-body {
  display: flex;
  flex-wrap: wrap;
  gap: 1px;
  background: var(--glass-border, rgba(148, 163, 184, 0.15));
  min-height: 560px;
}

/* 面板通用 */
.palette-pane,
.canvas-pane,
.right-pane,
.preview-pane {
  background: #0f172a;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.palette-pane { width: 230px; flex-shrink: 0; }
.canvas-pane { flex: 1 1 420px; min-width: 360px; }
.right-pane { width: 300px; flex-shrink: 0; }
.preview-pane {
  width: 100%;
  min-height: 760px;
  flex-shrink: 0;
  border-top: 1px solid rgba(148, 163, 184, 0.15);
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #0b1220;
  border-bottom: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
  font-size: 13px;
  font-weight: 600;
  color: #e2e8f0;
}

.pane-hint {
  font-size: 11px;
  color: #64748b;
  font-weight: 400;
}

/* 组件面板 */
.palette-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.palette-category {
  margin-bottom: 12px;
}

.category-title {
  font-size: 11px;
  font-weight: 600;
  color: #64748b;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  padding: 4px 8px;
  margin-bottom: 4px;
}

.palette-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 8px;
  cursor: grab;
  transition: background 0.15s;
  margin-bottom: 4px;
}

.palette-item:hover {
  background: rgba(56, 189, 248, 0.08);
}

.palette-item:active {
  cursor: grabbing;
}

.palette-icon {
  font-size: 18px;
  line-height: 1;
  flex-shrink: 0;
  margin-top: 2px;
}

.palette-info { min-width: 0; }

.palette-label {
  font-size: 13px;
  font-weight: 500;
  color: #e2e8f0;
}

.palette-desc {
  font-size: 11px;
  color: #64748b;
  margin-top: 2px;
  line-height: 1.4;
}

/* 画布 */
.canvas-area {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
  transition: background 0.15s;
}

.canvas-area.drag-over {
  background: rgba(56, 189, 248, 0.04);
}

.canvas-item {
  background: rgba(30, 41, 59, 0.6);
  border: 1px solid rgba(148, 163, 184, 0.15);
  border-radius: 8px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.15s;
  position: relative;
}

.canvas-item:hover {
  border-color: rgba(56, 189, 248, 0.3);
}

.canvas-item.selected {
  border-color: #38bdf8;
  box-shadow: 0 0 0 1px #38bdf8;
}

.canvas-item.hidden {
  opacity: 0.4;
}

/* 拖放指示例*/
.canvas-item.drop-target-before::before {
  content: '';
  position: absolute;
  top: -2px;
  left: 0;
  right: 0;
  height: 3px;
  background: #38bdf8;
  border-radius: 2px;
  z-index: 1;
}

.canvas-item.drop-target-after::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  right: 0;
  height: 3px;
  background: #38bdf8;
  border-radius: 2px;
  z-index: 1;
}

.canvas-item.drop-target-inside {
  border: 2px dashed #38bdf8;
  background: rgba(56, 189, 248, 0.05);
}

.item-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
}

.item-icon {
  font-size: 16px;
  flex-shrink: 0;
}

.item-type {
  font-size: 13px;
  font-weight: 500;
  color: #e2e8f0;
  flex-shrink: 0;
}

.item-summary {
  font-size: 12px;
  color: #64748b;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}

.container-badge {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 8px;
  background: rgba(114, 46, 209, 0.2);
  color: #c084fc;
  flex-shrink: 0;
}

.item-actions {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
  opacity: 0;
  transition: opacity 0.15s;
}

.canvas-item:hover .item-actions {
  opacity: 1;
}

.item-children {
  padding: 0 10px 8px 28px;
}

.child-item {
  margin-bottom: 4px;
  padding: 0;
}

.item-header--child {
  padding: 6px 8px;
}

.item-empty-hint {
  padding: 8px 12px 12px 28px;
  font-size: 11px;
  color: #475569;
  font-style: italic;
}

/* 右侧面板 */
.right-tabs {
  display: flex;
  background: #0b1220;
  border-bottom: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
}

.right-tab {
  flex: 1;
  padding: 8px 4px;
  background: transparent;
  border: none;
  border-bottom: 2px solid transparent;
  color: #64748b;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
  position: relative;
}

.right-tab:hover {
  color: #94a3b8;
}

.right-tab.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
}

.right-content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.property-area {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}

.property-component-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}

.property-type-name {
  font-size: 14px;
  font-weight: 600;
  color: #e2e8f0;
}

.property-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.property-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.property-label {
  font-size: 12px;
  color: #94a3b8;
  font-weight: 500;
}

/* 样式面板 */
.style-section {
  margin-bottom: 8px;
}

.style-section-title {
  font-size: 12px;
  font-weight: 600;
  color: #94a3b8;
  margin-bottom: 6px;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
  margin-bottom: 8px;
}

.preset-item {
  cursor: pointer;
  padding: 4px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 6px;
  transition: all 0.15s;
  text-align: center;
}

.preset-item:hover {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.05);
}

.preset-preview {
  width: 100%;
  height: 24px;
  border-radius: 4px;
  margin-bottom: 4px;
  border: 1px solid rgba(148, 163, 184, 0.2);
}

.preset-name {
  font-size: 10px;
  color: #94a3b8;
}

.style-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.style-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.style-row label,
.style-cell label {
  font-size: 11px;
  color: #94a3b8;
}

.style-row-2col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.style-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.style-hint {
  font-size: 10px;
  color: #64748b;
  font-style: italic;
}

/* 图层面板 */
.layers-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #e2e8f0;
}

.layers-count {
  font-size: 11px;
  color: #64748b;
  font-weight: 400;
}

.layers-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.layer-node {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s;
  font-size: 12px;
}

.layer-node:hover {
  background: rgba(56, 189, 248, 0.05);
}

.layer-node.selected {
  background: rgba(56, 189, 248, 0.12);
  color: #38bdf8;
}

.layer-node.hidden {
  opacity: 0.4;
}

.layer-icon {
  font-size: 14px;
  flex-shrink: 0;
}

.layer-name {
  font-weight: 500;
  color: #e2e8f0;
  flex-shrink: 0;
}

.layer-node.selected .layer-name {
  color: #38bdf8;
}

.layer-summary {
  font-size: 11px;
  color: #64748b;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}

.layer-actions {
  display: flex;
  gap: 2px;
  flex-shrink: 0;
  opacity: 0;
  transition: opacity 0.15s;
}

.layer-node:hover .layer-actions {
  opacity: 1;
}

.layer-btn {
  background: transparent;
  border: none;
  color: #64748b;
  cursor: pointer;
  font-size: 12px;
  padding: 2px 4px;
  border-radius: 4px;
}

.layer-btn:hover {
  background: rgba(148, 163, 184, 0.1);
  color: #e2e8f0;
}

/* 建议面板 */
.suggestions-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.suggestion-list-full {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.suggestion-card {
  padding: 10px;
  background: rgba(30, 41, 59, 0.6);
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s;
}

.suggestion-card:hover {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.05);
}

.suggestion-card-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
}

.suggestion-card-icon {
  font-size: 14px;
  font-weight: 600;
  color: #38bdf8;
}

.suggestion-card-title {
  font-size: 13px;
  font-weight: 600;
  color: #e2e8f0;
  flex: 1;
}

.suggestion-card-desc {
  font-size: 11px;
  color: #94a3b8;
  line-height: 1.4;
}

.suggestion-card.suggestion-security-tip {
  border-color: rgba(245, 158, 11, 0.3);
}
.suggestion-card.suggestion-security-tip .suggestion-card-icon {
  color: #f59e0b;
}

.suggestion-card.suggestion-optimize-layout {
  border-color: rgba(16, 185, 129, 0.3);
}
.suggestion-card.suggestion-optimize-layout .suggestion-card-icon {
  color: #10b981;
}

/* 预览面板 */
.preview-wrapper {
  flex: 1;
  overflow: auto;
  padding: 16px;
  background: #1e293b;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  max-height: 76vh;
}

.preview-frame-container {
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  border-radius: 4px;
  overflow: hidden;
  margin: 0 auto;
  flex: 0 0 auto;
}

.preview-frame {
  width: 100%;
  height: 100%;
  min-height: 600px;
  border: none;
  background: #fff;
}

.pane-header {
  display: flex;
  align-items: center;
  gap: 12px;
}
.pane-actions {
  margin-left: auto;
}
.advanced-preview-body {
  max-height: 70vh;
  overflow: auto;
  padding: 12px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  background: #fff;
}

/* 响应商*/
@media (max-width: 1400px) {
  .designer-body {
    flex-wrap: wrap;
  }
  .palette-pane,
  .right-pane {
    width: 100%;
    max-height: 240px;
  }
  .preview-pane {
    width: 100%;
  }
}

/* 模板面板 */
.template-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
  overflow-y: auto;
  max-height: calc(100vh - 200px);
}

.template-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
  color: #e2e8f0;
}

.template-count {
  font-size: 10px;
  color: #64748b;
  font-weight: 400;
}

.template-actions-title {
  font-size: 12px;
  font-weight: 600;
  color: #94a3b8;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.layout-info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  margin-top: 8px;
}

.layout-info-item {
  background: rgba(30, 41, 59, 0.6);
  border: 1px solid rgba(148, 163, 184, 0.15);
  border-radius: 6px;
  padding: 8px 10px;
}

.layout-info-item label {
  display: block;
  font-size: 10px;
  color: #64748b;
  margin-bottom: 2px;
  text-transform: uppercase;
  letter-spacing: 0.3px;
}

.layout-info-item span {
  font-size: 13px;
  font-weight: 500;
  color: #e2e8f0;
}

.template-quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
