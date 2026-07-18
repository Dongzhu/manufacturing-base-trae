import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  NButton, NSpace, NInput, NInputNumber, NSelect, NSwitch, NEmpty, NDivider,
  NTooltip, NPopconfirm, NTag, NCollapse, NCollapseItem,
  NRadioGroup, NRadioButton, NBadge, NModal,
} from 'naive-ui'
import LayoutDesigner from './LayoutDesigner.vue'
import { mountWithPlugins } from '@/test-utils'
import type { LayoutComponent, LayoutConfig } from '@/api/quality'

// mock api/quality 的 renderReport
const mockRenderReport = vi.fn()
vi.mock('@/api/quality', async () => {
  const actual: any = await vi.importActual('@/api/quality')
  return {
    ...actual,
    renderReport: (...args: unknown[]) => mockRenderReport(...args),
  }
})

// mock layoutRenderer 工具
const mockRenderLayoutToDocument = vi.fn(() => '<html><body>mock</body></html>')
const mockCreateComponent = vi.fn((paletteItem: any) => ({
  id: 'comp-' + paletteItem.type + '-' + Math.random().toString(36).slice(2, 6),
  type: paletteItem.type,
  props: { ...paletteItem.defaultProps },
  children: [],
}))
const mockCloneComponentTree = vi.fn((comp: LayoutComponent) => JSON.parse(JSON.stringify(comp)))
const mockFindComponent = vi.fn((comps: LayoutComponent[], id: string) => {
  const walk = (list: LayoutComponent[]): LayoutComponent | null => {
    for (const c of list) {
      if (c.id === id) return c
      if (c.children) {
        const r = walk(c.children)
        if (r) return r
      }
    }
    return null
  }
  return walk(comps)
})
const mockRemoveComponent = vi.fn((comps: LayoutComponent[], id: string) =>
  comps.filter((c) => c.id !== id),
)
const mockMoveComponent = vi.fn((comps: LayoutComponent[]) => comps)
const mockInsertRelativeComponent = vi.fn((comps: LayoutComponent[], id: string, comp: LayoutComponent) => [...comps, comp])
const mockGetPropSchema = vi.fn(() => [{ key: 'title', label: '标题', type: 'text' }])
const mockGetLayoutSuggestions = vi.fn(() => [])
const mockIsBaseContainerType = vi.fn((t: string) => ['section', 'card', 'flex-row', 'flex-col', 'grid', 'tabs', 'columns', 'absolute'].includes(t))
const mockSanitizeCustomCss = vi.fn((css: string) => css)
const mockSanitizeClassName = vi.fn((cls: string) => cls)
const mockGetCommonStyle = vi.fn(() => ({}))

vi.mock('@/utils/layoutRenderer', () => ({
  COMPONENT_PALETTE: [
    { type: 'header', label: '页眉', icon: '📄', description: '页眉', category: 'container', defaultProps: { title: '' }, isContainer: false },
    { type: 'text', label: '文本', icon: '📝', description: '段落', category: 'content', defaultProps: { text: '' }, isContainer: false },
    { type: 'section', label: '分区', icon: '🗂', description: '容器', category: 'container', defaultProps: { title: '' }, isContainer: true },
  ],
  STYLE_PRESETS: [
    { id: 'p1', name: '预设1', description: 'd1', preview: '#fff', style: { background: '#fff' } },
    { id: 'p2', name: '预设2', description: 'd2', preview: '#000', style: { background: '#000' } },
  ],
  createComponent: (...args: unknown[]) => mockCreateComponent(...(args as [any])),
  cloneComponentTree: (...args: unknown[]) => mockCloneComponentTree(...(args as [LayoutComponent])),
  findComponent: (...args: unknown[]) => mockFindComponent(...(args as [LayoutComponent[], string])),
  removeComponent: (...args: unknown[]) => mockRemoveComponent(...(args as [LayoutComponent[], string])),
  moveComponent: (...args: unknown[]) => mockMoveComponent(...(args as [any])),
  insertRelativeComponent: (...args: unknown[]) => mockInsertRelativeComponent(...(args as [any])),
  renderLayoutToDocument: (...args: unknown[]) => mockRenderLayoutToDocument(...(args as [any])),
  getPropSchema: (...args: unknown[]) => mockGetPropSchema(...(args as [string])),
  getLayoutSuggestions: (...args: unknown[]) => mockGetLayoutSuggestions(...(args as [any])),
  isContainerType: (...args: unknown[]) => mockIsBaseContainerType(...(args as [string])),
  sanitizeCustomCss: (...args: unknown[]) => mockSanitizeCustomCss(...(args as [string])),
  sanitizeClassName: (...args: unknown[]) => mockSanitizeClassName(...(args as [string])),
  getCommonStyle: (...args: unknown[]) => mockGetCommonStyle(...(args as [any])),
}))

// mock 增强版布局系统
const mockApplyTemplate = vi.fn()
const mockRunAnalysis = vi.fn()
const mockExportJSON = vi.fn()
const mockExportHTML = vi.fn()
vi.mock('@/utils/visualEditor/layout', () => ({
  useLayoutEngine: () => ({
    config: { value: { direction: 'column', areas: [], responsive: [] } },
    applyTemplate: mockApplyTemplate,
    updateConfig: vi.fn(),
  }),
  useLayoutAnalysis: () => ({
    runAnalysis: mockRunAnalysis,
    analysis: { value: { totalNodes: 0, containerCount: 0, contentCount: 0 } },
  }),
  useLayoutTemplates: () => ({
    categories: { value: [{ name: 'basic', label: '基础', items: [] }] },
  }),
  useLayoutExport: () => ({
    exportJSON: mockExportJSON,
    exportHTML: mockExportHTML,
  }),
}))

beforeEach(() => {
  document.body.innerHTML = ''
  mockRenderReport.mockReset()
  mockRenderReport.mockResolvedValue('<html>ok</html>')
  mockCreateComponent.mockClear()
  mockCloneComponentTree.mockClear()
  mockFindComponent.mockClear()
  mockRemoveComponent.mockClear()
  mockMoveComponent.mockClear()
  mockInsertRelativeComponent.mockClear()
  mockRenderLayoutToDocument.mockClear()
  mockGetPropSchema.mockClear()
  mockGetLayoutSuggestions.mockClear()
  mockIsBaseContainerType.mockClear()
  mockSanitizeCustomCss.mockClear()
  mockSanitizeClassName.mockClear()
  mockGetCommonStyle.mockClear()
  mockApplyTemplate.mockClear()
  mockRunAnalysis.mockClear()
  mockExportJSON.mockClear()
  mockExportHTML.mockClear()
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function makeComponent(overrides: Partial<LayoutComponent> = {}): LayoutComponent {
  return {
    id: 'c-' + Math.random().toString(36).slice(2, 8),
    type: 'text',
    props: { title: '默认' },
    ...overrides,
  }
}

function mountDesigner(props: Record<string, unknown> = {}) {
  return mountWithPlugins(LayoutDesigner, {
    props: {
      modelValue: { components: [], style: '' },
      schemaFields: [],
      previewContext: {},
      ...props,
    },
    global: {
      stubs: {
        [NButton.name]: {
          props: ['size', 'type', 'ghost', 'disabled'],
          emits: ['click'],
          template: '<button class="n-button" :disabled="disabled" @click="$emit(\'click\')"><slot /></button>',
        },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NInput.name]: {
          props: ['value', 'type', 'placeholder', 'size', 'rows'],
          emits: ['update:value'],
          template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
        },
        [NInputNumber.name]: {
          props: ['value', 'min', 'max', 'step', 'size'],
          emits: ['update:value'],
          template: '<input class="n-input-number" type="number" :value="value" />',
        },
        [NSelect.name]: {
          props: ['value', 'options', 'size'],
          emits: ['update:value'],
          template: '<select class="n-select" :value="value"><option v-for="o in (options||[])" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
        },
        [NSwitch.name]: {
          props: ['value', 'size'],
          emits: ['update:value'],
          template: '<input class="n-switch" type="checkbox" :checked="value" />',
        },
        [NEmpty.name]: {
          props: ['description'],
          template: '<div class="n-empty">{{ description }}</div>',
        },
        [NDivider.name]: { template: '<div class="n-divider" />' },
        [NTooltip.name]: {
          template: '<div class="n-tooltip"><slot /><slot name="trigger" /></div>',
        },
        [NPopconfirm.name]: {
          emits: ['positive-click'],
          template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        },
        [NTag.name]: {
          props: ['size', 'type'],
          template: '<span class="n-tag"><slot /></span>',
        },
        [NCollapse.name]: { template: '<div class="n-collapse"><slot /></div>' },
        [NCollapseItem.name]: {
          props: ['title', 'name'],
          template: '<div class="n-collapse-item"><div class="ci-title">{{ title }}</div><slot /></div>',
        },
        [NRadioGroup.name]: {
          props: ['value', 'size'],
          emits: ['update:value'],
          template: '<div class="n-radio-group"><slot /></div>',
        },
        [NRadioButton.name]: {
          props: ['value'],
          template: '<button class="n-radio-btn">{{ value }}</button>',
        },
        [NBadge.name]: {
          props: ['value', 'max', 'type'],
          template: '<span class="n-badge">{{ value }}</span>',
        },
        [NModal.name]: {
          props: ['show'],
          emits: ['update:show'],
          template: '<div v-if="show" class="n-modal-stub"><slot /></div>',
        },
        TemplateSelector: { template: '<div class="template-selector-stub" />' },
        PropertyPanel: { template: '<div class="property-panel-stub" />' },
      },
    },
  })
}

describe('LayoutDesigner', () => {
  it('渲染根容器', () => {
    const wrapper = mountDesigner()
    expect(wrapper.find('.layout-designer').exists()).toBe(true)
  })

  it('渲染工具栏标题', () => {
    const wrapper = mountDesigner()
    expect(wrapper.find('.designer-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('布局设计')
  })

  it('渲染组件面板', () => {
    const wrapper = mountDesigner()
    expect(wrapper.find('.palette-pane').exists()).toBe(true)
  })

  it('渲染画布面板', () => {
    const wrapper = mountDesigner()
    expect(wrapper.find('.canvas-pane').exists()).toBe(true)
  })

  it('渲染右侧面板', () => {
    const wrapper = mountDesigner()
    expect(wrapper.find('.right-pane').exists()).toBe(true)
  })

  it('空配置时画布显示空状态', () => {
    const wrapper = mountDesigner({ modelValue: { components: [], style: '' } })
    expect(wrapper.find('.canvas-area .n-empty').exists()).toBe(true)
  })

  it('有组件时渲染 canvas-item', () => {
    const comp = makeComponent({ id: 'c1', type: 'text', props: { text: 'hi' } })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    expect(wrapper.find('.canvas-item').exists()).toBe(true)
  })

  it('componentCount computed 正确统计组件数', () => {
    const child = makeComponent({ id: 'c-child', type: 'text' })
    const parent = makeComponent({ id: 'c-parent', type: 'section', children: [child] })
    const wrapper = mountDesigner({ modelValue: { components: [parent], style: '' } })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.componentCount).toBe(2)
  })

  it('config computed 处理 null modelValue', () => {
    const wrapper = mountDesigner({ modelValue: null })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.config.components).toEqual([])
  })

  it('canUndo 默认为 false（无历史）', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.canUndo).toBe(false)
  })

  it('canRedo 默认为 false', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.canRedo).toBe(false)
  })

  it('selectComponent 设置 selectedId', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.selectComponent('comp-xyz')
    expect(vm.selectedId).toBe('comp-xyz')
    expect(vm.rightPanelTab).toBe('props')
  })

  it('selectedComponent computed 返回选中组件', () => {
    const comp = makeComponent({ id: 'c-sel', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.selectedId = 'c-sel'
    expect(vm.selectedComponent).toBeTruthy()
    expect(vm.selectedComponent.id).toBe('c-sel')
  })

  it('selectedComponent 无选中时返回 null', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.selectedId = null
    expect(vm.selectedComponent).toBeNull()
  })

  it('deleteComponent 调用 removeComponent 并 emit', () => {
    const comp = makeComponent({ id: 'c-del', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.deleteComponent('c-del')
    expect(mockRemoveComponent).toHaveBeenCalled()
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('deleteComponent 后清空 selectedId', () => {
    const comp = makeComponent({ id: 'c-del2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.selectedId = 'c-del2'
    vm.deleteComponent('c-del2')
    expect(vm.selectedId).toBeNull()
  })

  it('duplicateComponent 调用 cloneComponentTree 并 emit', () => {
    const comp = makeComponent({ id: 'c-dup', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.duplicateComponent('c-dup')
    expect(mockCloneComponentTree).toHaveBeenCalled()
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('duplicateComponent 不存在组件时不 emit', () => {
    const wrapper = mountDesigner({ modelValue: { components: [], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.duplicateComponent('nonexistent')
    expect(mockCloneComponentTree).not.toHaveBeenCalled()
  })

  it('clearAll 重置画布并 emit', () => {
    const comp = makeComponent({ id: 'c-clear', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.clearAll()
    const emitted = cv.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as LayoutConfig
    expect(last.components).toEqual([])
  })

  it('toggleHidden 切换 hiddenIds', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.hiddenIds.has('x')).toBe(false)
    vm.toggleHidden('x')
    expect(vm.hiddenIds.has('x')).toBe(true)
    vm.toggleHidden('x')
    expect(vm.hiddenIds.has('x')).toBe(false)
  })

  it('toggleLocked 切换 lockedIds', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.lockedIds.has('y')).toBe(false)
    vm.toggleLocked('y')
    expect(vm.lockedIds.has('y')).toBe(true)
  })

  it('updateProp 不存在选中组件时不 emit', () => {
    const wrapper = mountDesigner()
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = null
    vm.updateProp('title', 'new')
    expect(cv.emitted('update:modelValue')).toBeFalsy()
  })

  it('updateProp 有选中组件时 emit', () => {
    const comp = makeComponent({ id: 'c-up', type: 'text', props: { title: 'old' } })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = 'c-up'
    vm.updateProp('title', 'new title')
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('applyStylePresetId 找到预设时 emit', () => {
    const comp = makeComponent({ id: 'c-sp', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = 'c-sp'
    vm.applyStylePresetId('p1')
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('applyStylePresetId 未找到预设时不 emit', () => {
    const comp = makeComponent({ id: 'c-sp2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = 'c-sp2'
    vm.applyStylePresetId('nonexistent')
    expect(cv.emitted('update:modelValue')).toBeFalsy()
  })

  it('ensureConfig 当 modelValue 为 null 时创建新配置', () => {
    const wrapper = mountDesigner({ modelValue: null })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    const cfg = vm.ensureConfig()
    expect(cfg.components).toEqual([])
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('ensureConfig 当 modelValue 存在时返回原值', () => {
    const comp = makeComponent({ id: 'c-ec', type: 'text' })
    const cfg = { components: [comp], style: '' }
    const wrapper = mountDesigner({ modelValue: cfg })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const result = vm.ensureConfig()
    // Vue props 经响应式处理后引用会变化，使用 toStrictEqual 比较结构等价
    expect(result).toStrictEqual(cfg)
    expect(result.components).toHaveLength(1)
    expect(result.components[0].id).toBe('c-ec')
    expect(result.style).toBe('')
  })

  it('layerTree computed 扁平化组件树', () => {
    const child = makeComponent({ id: 'c-lc', type: 'text' })
    const parent = makeComponent({ id: 'c-lp', type: 'section', children: [child] })
    const wrapper = mountDesigner({ modelValue: { components: [parent], style: '' } })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.layerTree).toHaveLength(2)
    expect(vm.layerTree[0].level).toBe(0)
    expect(vm.layerTree[1].level).toBe(1)
  })

  it('paletteByCategory computed 按类别分组', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const cats = vm.paletteByCategory
    expect(cats.length).toBeGreaterThan(0)
    // 每个类别都有 items
    for (const cat of cats) {
      expect(cat.items.length).toBeGreaterThan(0)
    }
  })

  it('mergedPalette computed 合并基础与扩展', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const types = vm.mergedPalette.map((p: any) => p.type)
    // 包含 chart, qrcode 等扩展组件
    expect(types).toEqual(expect.arrayContaining(['chart', 'qrcode', 'richtext', 'condition', 'repeat']))
  })

  it('isContainerType 识别容器类型', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.isContainerType('section')).toBe(true)
    expect(vm.isContainerType('card')).toBe(true)
    expect(vm.isContainerType('condition')).toBe(true)
    expect(vm.isContainerType('repeat')).toBe(true)
    expect(vm.isContainerType('text')).toBe(false)
  })

  it('getComponentSummary 返回组件摘要', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getComponentSummary({ id: 'x', type: 'header', props: { title: 'T' } })).toBe('T')
    expect(vm.getComponentSummary({ id: 'x', type: 'heading', props: { text: 'abc' } })).toBe('abc')
    expect(vm.getComponentSummary({ id: 'x', type: 'unknown', props: {} })).toBe('')
  })

  it('getTypeColor 返回类型颜色', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getTypeColor('header')).toBe('#165DFF')
    expect(vm.getTypeColor('chart')).toBe('#165DFF')
    expect(vm.getTypeColor('unknown')).toBe('#86909c')
  })

  it('parseListValue 解析逗号分隔字符串', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.parseListValue('a, b, c')).toEqual(['a', 'b', 'c'])
    expect(vm.parseListValue('')).toEqual([])
    expect(vm.parseListValue('  x  , y ')).toEqual(['x', 'y'])
  })

  it('previewSizeStyle 返回不同尺寸样式', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.previewSize = 'a4'
    expect(vm.previewSizeStyle.width).toBe('794px')
    vm.previewSize = 'mobile'
    expect(vm.previewSizeStyle.width).toBe('375px')
    vm.previewSize = 'full'
    expect(vm.previewSizeStyle.width).toBe('100%')
  })

  it('updateGlobalCss 更新 globalCss 与 config.style', () => {
    const wrapper = mountDesigner()
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.updateGlobalCss('.x { color: red; }')
    expect(vm.globalCss).toBe('.x { color: red; }')
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('sanitizeAndApplyCss 调用 sanitizeCustomCss', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.globalCss = '.x { color: red; }'
    vm.sanitizeAndApplyCss()
    expect(mockSanitizeCustomCss).toHaveBeenCalledWith('.x { color: red; }')
  })

  it('sanitizeAndApplyCss 检测到净化时调用 message.warning', () => {
    mockSanitizeCustomCss.mockReturnValueOnce('sanitized')
    const wrapper = mountDesigner()
    const naive = (wrapper as any).__naive
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.globalCss = 'original'
    vm.sanitizeAndApplyCss()
    expect(naive.message.warning).toHaveBeenCalledWith(
      expect.stringContaining('安全'),
    )
  })

  it('undo 不可撤销时不修改状态', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.canUndo).toBe(false)
    vm.undo()
    // 没有任何 emit
    expect((wrapper.findComponent(LayoutDesigner) as any).emitted('update:modelValue')).toBeFalsy()
  })

  it('redo 不可重做时不修改状态', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.canRedo).toBe(false)
    vm.redo()
    expect((wrapper.findComponent(LayoutDesigner) as any).emitted('update:modelValue')).toBeFalsy()
  })

  it('previewContext computed 合并默认值与传入值', () => {
    const wrapper = mountDesigner({
      schemaFields: [{ key: 'thickness', type: 'number', min: 5 } as any],
      previewContext: { inspectionNo: 'CUSTOM-001' },
    })
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const ctx = vm.previewContext
    expect(ctx.inspectionNo).toBe('CUSTOM-001')
    expect(ctx.templateName).toBe('示例检验模板')
    expect(ctx.measurements.thickness).toBe(5)
  })

  it('onTemplateSelect 调用 applyTemplate', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    vm.onTemplateSelect({ type: 'dashboard', name: '测试模板' })
    expect(mockApplyTemplate).toHaveBeenCalledWith('dashboard')
    expect(vm.selectedTemplateType).toBe('dashboard')
  })

  it('moveUp 无效 id 不 emit', () => {
    const wrapper = mountDesigner({ modelValue: { components: [], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.moveUp('nonexistent')
    expect(cv.emitted('update:modelValue')).toBeFalsy()
  })

  it('moveUp 顶部组件不 emit', () => {
    const c1 = makeComponent({ id: 'c1', type: 'text' })
    const c2 = makeComponent({ id: 'c2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [c1, c2], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.moveUp('c1') // c1 已在顶部
    expect(cv.emitted('update:modelValue')).toBeFalsy()
  })

  it('moveUp 中间组件 emit 重排序', () => {
    const c1 = makeComponent({ id: 'c1', type: 'text' })
    const c2 = makeComponent({ id: 'c2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [c1, c2], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.moveUp('c2')
    const emitted = cv.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as LayoutConfig
    expect(last.components[0].id).toBe('c2')
    expect(last.components[1].id).toBe('c1')
  })

  it('moveDown 末尾组件不 emit', () => {
    const c1 = makeComponent({ id: 'c1', type: 'text' })
    const c2 = makeComponent({ id: 'c2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [c1, c2], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.moveDown('c2')
    expect(cv.emitted('update:modelValue')).toBeFalsy()
  })

  it('moveDown 中间组件 emit 重排序', () => {
    const c1 = makeComponent({ id: 'c1', type: 'text' })
    const c2 = makeComponent({ id: 'c2', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [c1, c2], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.moveDown('c1')
    const emitted = cv.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as LayoutConfig
    expect(last.components[0].id).toBe('c2')
  })

  it('applyStylePreset 直接调用 emit', () => {
    const comp = makeComponent({ id: 'c-asp', type: 'text' })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = 'c-asp'
    vm.applyStylePreset({ id: 'x', name: 'X', description: '', preview: '', style: { background: '#fff' } })
    expect(cv.emitted('update:modelValue')).toBeTruthy()
  })

  it('clearStyle 清空选中组件样式', () => {
    const comp = makeComponent({ id: 'c-cs', type: 'text', props: { _style: { background: '#fff' } } })
    const wrapper = mountDesigner({ modelValue: { components: [comp], style: '' } })
    const cv = wrapper.findComponent(LayoutDesigner)
    const vm = cv.vm as any
    vm.selectedId = 'c-cs'
    vm.clearStyle()
    const emitted = cv.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
  })

  it('getPaletteItem 返回匹配的调色板项', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const result = vm.getPaletteItem('header')
    expect(result).toBeTruthy()
    expect(result.label).toBe('页眉')
  })

  it('getPaletteItem 未匹配返回 undefined', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getPaletteItem('nonexistent')).toBeUndefined()
  })

  it('getComponentLabel 返回调色板标签', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getComponentLabel({ id: 'x', type: 'header', props: {} })).toBe('页眉')
  })

  it('getComponentLabel 无匹配时返回 type', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getComponentLabel({ id: 'x', type: 'unknown', props: {} })).toBe('unknown')
  })

  it('getExtendedPropSchema 返回 chart 类型字段', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const schema = vm.getExtendedPropSchema('chart')
    expect(schema.length).toBeGreaterThan(0)
    const keys = schema.map((s: any) => s.key)
    expect(keys).toEqual(expect.arrayContaining(['title', 'chartType', 'color', 'dataColumns', 'showAxis', 'width', 'height']))
  })

  it('getExtendedPropSchema 未知类型返回空数组', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.getExtendedPropSchema('unknown')).toEqual([])
  })

  it('getMergedPropSchema 优先扩展 schema', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const schema = vm.getMergedPropSchema('chart')
    expect(schema.length).toBeGreaterThan(0)
    // chart 走扩展逻辑
    expect(schema[0].key).toBe('title')
  })

  it('getMergedPropSchema 无扩展时回退基础 schema', () => {
    mockGetPropSchema.mockReturnValue([{ key: 'fallback', label: 'F', type: 'text' }])
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    const schema = vm.getMergedPropSchema('text')
    expect(schema[0].key).toBe('fallback')
  })

  it('rightPanelTabs 配置 5 个标签', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.rightPanelTabs).toHaveLength(5)
    expect(vm.rightPanelTabs.map((t: any) => t.key)).toEqual(
      expect.arrayContaining(['props', 'style', 'template', 'layers', 'suggestions']),
    )
  })

  it('suggestions computed 调用 getLayoutSuggestions', () => {
    mockGetLayoutSuggestions.mockReturnValue([{ id: 's1', type: 'add-component', title: 't', description: 'd', priority: 50 }])
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    expect(vm.suggestions).toHaveLength(1)
    expect(vm.suggestions[0].id).toBe('s1')
  })

  it('EXTRA_PALETTE_ITEMS 包含 6 个扩展项', () => {
    const wrapper = mountDesigner()
    const vm = wrapper.findComponent(LayoutDesigner).vm as any
    // 通过 mergedPalette 反向验证
    const types = vm.mergedPalette.map((p: any) => p.type)
    expect(types).toEqual(expect.arrayContaining(['chart', 'qrcode', 'signature', 'richtext', 'condition', 'repeat']))
  })
})
