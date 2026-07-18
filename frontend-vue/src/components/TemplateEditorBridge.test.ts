import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NButton, NSpace, NModal, NTag, NDrawer, NDrawerContent, NTabs, NTabPane, NCode, NTooltip, NSelect } from 'naive-ui'
import TemplateEditorBridge from './TemplateEditorBridge.vue'
import { mountWithPlugins } from '@/test-utils'

// ============ mock @/utils/visualEditor/core/store ============
// store 是单例对象，含 doc getter / createNode / select / createDocument / loadDocument / getContext
const mockDoc = {
  id: 'doc_test',
  type: 'document',
  rootId: 'root_1',
  nodes: {
    root_1: { id: 'root_1', type: 'doc', parentId: null, index: 'n0', props: {}, children: [] },
  },
  meta: { title: '测试文档' },
}
const mockCreateNode = vi.fn((type: string, parentId: string) => ({
  id: `n_${type}_${Math.random().toString(36).slice(2, 6)}`,
  type,
  parentId,
  index: 'n1',
  props: {},
  children: [],
}))
const mockSelect = vi.fn()
const mockCreateDocument = vi.fn(() => mockDoc)
const mockLoadDocument = vi.fn()
const mockGetContext = vi.fn(() => ({
  document: mockDoc,
  selection: { kind: 'none' },
  getNode: vi.fn(),
  getParent: vi.fn(),
  exec: vi.fn(),
}))

vi.mock('@/utils/visualEditor/core/store', () => ({
  store: {
    get doc() {
      return mockDoc
    },
    createNode: (...args: unknown[]) => mockCreateNode(...(args as [string, string])),
    select: (...args: unknown[]) => mockSelect(...(args as [string | string[]])),
    createDocument: (...args: unknown[]) => mockCreateDocument(...(args as [string, string?])),
    loadDocument: (...args: unknown[]) => mockLoadDocument(...(args as [any])),
    getContext: () => mockGetContext(),
  },
}))

// ============ mock schemas / plugins / keymap ============
const mockRegisterAllSchemas = vi.fn()
vi.mock('@/utils/visualEditor/core/schemas', () => ({
  registerAllSchemas: () => mockRegisterAllSchemas(),
  EDITOR_TYPES: [{ type: 'document', label: '文档' }],
}))

const mockRegisterCorePlugin = vi.fn()
vi.mock('@/utils/visualEditor/core/plugins', () => ({
  registerCorePlugin: () => mockRegisterCorePlugin(),
}))

const mockHandleKeydown = vi.fn()
vi.mock('@/utils/visualEditor/core/keymap', () => ({
  handleKeydown: (...args: unknown[]) => mockHandleKeydown(...(args as [KeyboardEvent, any])),
}))

// ============ mock serialize ============
const mockToTemplateHTML = vi.fn(() => '<div>mock-template-html</div>')
const mockFromTemplateHTML = vi.fn(() => mockDoc)
const mockToJSON = vi.fn(() => '{"version":"1.0"}')
const mockToStandaloneHTML = vi.fn(() => '<html><body>standalone</body></html>')

vi.mock('@/utils/visualEditor/core/serialize', () => ({
  toTemplateHTML: (...args: unknown[]) => mockToTemplateHTML(...(args as [any])),
  fromTemplateHTML: (...args: unknown[]) => mockFromTemplateHTML(...(args as [string, string?])),
  toJSON: (...args: unknown[]) => mockToJSON(...(args as [any])),
  toStandaloneHTML: (...args: unknown[]) => mockToStandaloneHTML(...(args as [any])),
}))

// ============ mock EditorShell.vue（避免渲染整个外壳）==============
vi.mock('@/utils/visualEditor/shell/EditorShell.vue', () => ({
  default: {
    name: 'EditorShellStub',
    emits: ['back', 'export', 'import'],
    template: '<div class="editor-shell-stub"><slot /></div>',
  },
}))

// ============ mock window.open / clipboard ============
const mockWindowOpen = vi.fn(() => ({
  document: { write: vi.fn(), close: vi.fn() },
}))
const mockClipboardWriteText = vi.fn(() => Promise.resolve())

beforeEach(() => {
  document.body.innerHTML = ''
  mockCreateNode.mockClear()
  mockSelect.mockClear()
  mockCreateDocument.mockClear()
  mockLoadDocument.mockClear()
  mockGetContext.mockClear()
  mockRegisterAllSchemas.mockClear()
  mockRegisterCorePlugin.mockClear()
  mockHandleKeydown.mockClear()
  mockToTemplateHTML.mockClear()
  mockFromTemplateHTML.mockClear()
  mockToJSON.mockClear()
  mockToStandaloneHTML.mockClear()
  mockWindowOpen.mockClear()
  mockClipboardWriteText.mockClear()
  // 重置 mock 返回值
  mockFromTemplateHTML.mockReturnValue(mockDoc)
  mockToTemplateHTML.mockReturnValue('<div>mock-template-html</div>')
  mockToJSON.mockReturnValue('{"version":"1.0"}')
  mockToStandaloneHTML.mockReturnValue('<html><body>standalone</body></html>')
  mockWindowOpen.mockReturnValue({
    document: { write: vi.fn(), close: vi.fn() },
  })

  vi.stubGlobal('window', Object.assign(window, { open: mockWindowOpen }))
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: mockClipboardWriteText },
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountBridge(props: Record<string, unknown> = {}) {
  return mountWithPlugins(TemplateEditorBridge, {
    props: {
      html: '',
      entityType: 'general',
      show: true,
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
        [NModal.name]: {
          props: ['show'],
          emits: ['update:show'],
          template: '<div v-if="show" class="n-modal-stub"><slot /></div>',
        },
        [NTag.name]: {
          props: ['size', 'type'],
          template: '<span class="n-tag"><slot /></span>',
        },
        [NDrawer.name]: {
          props: ['show', 'width', 'placement'],
          emits: ['update:show'],
          template: '<div v-if="show" class="n-drawer-stub"><slot /></div>',
        },
        [NDrawerContent.name]: {
          props: ['title', 'closable'],
          template: '<div class="n-drawer-content"><slot /></div>',
        },
        [NTabs.name]: {
          props: ['value', 'type'],
          emits: ['update:value'],
          template: '<div class="n-tabs"><slot /></div>',
        },
        [NTabPane.name]: {
          props: ['name', 'tab'],
          template: '<div class="n-tab-pane"><slot /></div>',
        },
        [NCode.name]: {
          props: ['code', 'language', 'wordWrap'],
          template: '<pre class="n-code">{{ code }}</pre>',
        },
        [NTooltip.name]: {
          props: ['content', 'trigger'],
          template: '<div class="n-tooltip"><slot /></div>',
        },
        [NSelect.name]: {
          props: ['value', 'options', 'placeholder', 'clearable'],
          emits: ['update:value'],
          template: '<select class="n-select" :value="value"><option v-for="o in (options||[])" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
        },
      },
    },
  })
}

async function waitForInit(ms = 50) {
  await new Promise((r) => setTimeout(r, ms))
}

describe('TemplateEditorBridge', () => {
  it('渲染根容器 ve-bridge 与字段栏', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    expect(wrapper.find('.ve-bridge').exists()).toBe(true)
    expect(wrapper.find('.field-bar').exists()).toBe(true)
  })

  it('渲染 EditorShell 组件', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    expect(wrapper.find('.editor-shell-stub').exists()).toBe(true)
  })

  it('渲染底部操作按钮（取消 / 应用到模板）', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const footer = wrapper.find('.bridge-footer')
    expect(footer.exists()).toBe(true)
    const texts = footer.findAll('.n-button').map((b) => b.text())
    expect(texts).toEqual(expect.arrayContaining(['取消', '应用到模板']))
  })

  it('渲染代码生成器入口按钮（Go / HTML / JSON）', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const texts = wrapper.find('.field-bar-right').findAll('.n-button').map((b) => b.text())
    expect(texts).toEqual(expect.arrayContaining(['生成 Go 代码', '导出 HTML', '导出 JSON']))
  })

  it('挂载时调用 registerAllSchemas 与 registerCorePlugin', async () => {
    mountBridge()
    await waitForInit()
    expect(mockRegisterAllSchemas).toHaveBeenCalled()
    expect(mockRegisterCorePlugin).toHaveBeenCalled()
  })

  it('html 为空时 initDocument 调用 createDocument 创建默认文档', async () => {
    mountBridge({ html: '' })
    await waitForInit()
    expect(mockCreateDocument).toHaveBeenCalled()
    // 创建文档后会创建 heading / templateVar / divider / paragraph 4 个默认节点
    expect(mockCreateNode).toHaveBeenCalledWith(
      'heading',
      mockDoc.rootId,
      expect.objectContaining({ props: expect.objectContaining({ text: '报告标题' }) }),
    )
  })

  it('html 非空时 initDocument 调用 fromTemplateHTML 与 loadDocument', async () => {
    mountBridge({ html: '<div>existing</div>' })
    await waitForInit()
    expect(mockFromTemplateHTML).toHaveBeenCalledWith('<div>existing</div>', '编辑模板')
    expect(mockLoadDocument).toHaveBeenCalledWith(mockDoc)
    // 不应再调用 createDocument
    expect(mockCreateDocument).not.toHaveBeenCalled()
  })

  it('cancel 触发 update:show 事件（值为 false）', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.cancel()
    const emitted = wrapper.findComponent(TemplateEditorBridge).emitted('update:show')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1]).toEqual([false])
  })

  it('applyToTemplate emit update:html 与 applied 事件', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const comp = wrapper.findComponent(TemplateEditorBridge)
    const vm = comp.vm as any
    vm.applyToTemplate()
    expect(mockToTemplateHTML).toHaveBeenCalledWith(mockDoc)
    const htmlEmitted = comp.emitted('update:html')
    const appliedEmitted = comp.emitted('applied')
    expect(htmlEmitted).toBeTruthy()
    expect(appliedEmitted).toBeTruthy()
    expect(htmlEmitted![htmlEmitted!.length - 1]).toEqual(['<div>mock-template-html</div>'])
    expect(appliedEmitted![appliedEmitted!.length - 1]).toEqual(['<div>mock-template-html</div>'])
  })

  it('previewTemplate 调用 window.open 并写入 HTML', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.previewTemplate()
    expect(mockToTemplateHTML).toHaveBeenCalledWith(mockDoc)
    expect(mockWindowOpen).toHaveBeenCalledWith('', '_blank')
  })

  it('openCodeGenerator("go") 生成 Go 代码并打开抽屉', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.openCodeGenerator('go')
    expect(vm.codeLanguage).toBe('go')
    expect(vm.showCodeGenerator).toBe(true)
    expect(vm.generatedCode).toContain('struct')
    expect(vm.generatedCode).toContain('ReportData')
  })

  it('openCodeGenerator("html") 调用 toStandaloneHTML', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.openCodeGenerator('html')
    expect(mockToStandaloneHTML).toHaveBeenCalledWith(mockDoc)
    expect(vm.codeLanguage).toBe('html')
    expect(vm.generatedCode).toBe('<html><body>standalone</body></html>')
  })

  it('openCodeGenerator("json") 调用 toJSON', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.openCodeGenerator('json')
    expect(mockToJSON).toHaveBeenCalledWith(mockDoc)
    expect(vm.codeLanguage).toBe('json')
    expect(vm.generatedCode).toBe('{"version":"1.0"}')
  })

  it('insertTemplateVar 调用 store.createNode 与 store.select', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    mockCreateNode.mockClear()
    mockSelect.mockClear()
    vm.insertTemplateVar('InspectionNo', 'raw')
    expect(mockCreateNode).toHaveBeenCalledTimes(1)
    expect(mockCreateNode).toHaveBeenCalledWith(
      'templateVar',
      mockDoc.rootId,
      expect.objectContaining({
        props: expect.objectContaining({ field: 'InspectionNo', format: 'raw' }),
      }),
    )
    expect(mockSelect).toHaveBeenCalled()
  })

  it('insertSelectedVar 在 selectedField 为空时调用 message.warning', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    // initDocument 在挂载时已创建默认节点，这里清空以校验本次未触发 createNode
    mockCreateNode.mockClear()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.selectedField = ''
    const warningSpy = vi.spyOn(wrapper.__naive!.message, 'warning')
    vm.insertSelectedVar()
    expect(warningSpy).toHaveBeenCalledWith('请先选择字段')
    expect(mockCreateNode).not.toHaveBeenCalled()
  })

  it('insertSelectedVar 有选中字段时调用 insertTemplateVar 并清空 selectedField', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const comp = wrapper.findComponent(TemplateEditorBridge)
    const vm = comp.vm as any
    vm.selectedField = 'MaterialCode'
    vm.insertFormat = 'date'
    mockCreateNode.mockClear()
    vm.insertSelectedVar()
    expect(mockCreateNode).toHaveBeenCalledTimes(1)
    expect(mockCreateNode).toHaveBeenCalledWith(
      'templateVar',
      mockDoc.rootId,
      expect.objectContaining({
        props: expect.objectContaining({ field: 'MaterialCode', format: 'date' }),
      }),
    )
    expect(vm.selectedField).toBe('')
  })

  it('insertAllVars 为每个当前字段创建 templateVar 节点', async () => {
    const wrapper = mountBridge({ entityType: 'shipment' })
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    mockCreateNode.mockClear()
    vm.insertAllVars()
    // currentFields = COMMON_SYSTEM_FIELDS(3) + shipment 实体字段(8) = 11
    expect(mockCreateNode).toHaveBeenCalledTimes(vm.currentFields.length)
    expect(vm.currentFields.length).toBeGreaterThan(0)
  })

  it('copyCode 调用 clipboard.writeText', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.generatedCode = 'sample-code'
    await vm.copyCode()
    expect(mockClipboardWriteText).toHaveBeenCalledWith('sample-code')
  })

  it('downloadCode 创建 Blob 与触发下载', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    vm.codeLanguage = 'go'
    vm.generatedCode = 'package main'
    const createElementSpy = vi.spyOn(document, 'createElement')
    const clickSpy = vi.fn()
    createElementSpy.mockReturnValueOnce({ href: '', download: '', click: clickSpy } as any)
    vm.downloadCode()
    expect(createElementSpy).toHaveBeenCalledWith('a')
    expect(clickSpy).toHaveBeenCalled()
  })

  it('currentFields computed 返回 getEntityFields 结果', async () => {
    const wrapper = mountBridge({ entityType: 'shipment' })
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    expect(Array.isArray(vm.currentFields)).toBe(true)
    // shipment 实体包含 ShipmentNo 字段
    const keys = vm.currentFields.map((f: any) => f.key)
    expect(keys).toContain('ShipmentNo')
    expect(keys).toContain('ID') // COMMON_SYSTEM_FIELDS
  })

  it('groupedFields computed 按 group 分组', async () => {
    const wrapper = mountBridge({ entityType: 'general' })
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    expect(typeof vm.groupedFields).toBe('object')
    // general 实体字段都有 group: '基础'
    expect(Object.keys(vm.groupedFields)).toContain('基础')
  })

  it('fieldOptions computed 返回 { label, value } 数组', async () => {
    const wrapper = mountBridge({ entityType: 'general' })
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    expect(Array.isArray(vm.fieldOptions)).toBe(true)
    if (vm.fieldOptions.length > 0) {
      const opt = vm.fieldOptions[0]
      expect(opt).toHaveProperty('label')
      expect(opt).toHaveProperty('value')
    }
  })

  it('keydown 事件在 INPUT 中且非 Ctrl+Z/Y 时不调用 handleKeydown', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    const fakeInputTarget = { tagName: 'INPUT', isContentEditable: false } as any
    const evt = new KeyboardEvent('keydown', { key: 'a' })
    Object.defineProperty(evt, 'target', { value: fakeInputTarget, configurable: true })
    vm.onKeydown(evt)
    expect(mockHandleKeydown).not.toHaveBeenCalled()
  })

  it('keydown 事件在 INPUT 中按 Ctrl+Z 时调用 handleKeydown', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    const fakeInputTarget = { tagName: 'INPUT', isContentEditable: false } as any
    const evt = new KeyboardEvent('keydown', { key: 'z', ctrlKey: true })
    Object.defineProperty(evt, 'target', { value: fakeInputTarget, configurable: true })
    vm.onKeydown(evt)
    expect(mockHandleKeydown).toHaveBeenCalled()
  })

  it('generateGoTemplate 包含 struct 定义与字段映射', async () => {
    // 源码中 structName 仅处理下划线，使用 shipment 这种简单实体类型避免点号问题
    const wrapper = mountBridge({ entityType: 'shipment' })
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    const code = vm.generateGoTemplate()
    expect(code).toContain('type ShipmentReportData struct')
    expect(code).toContain('json:')
    expect(code).toContain('tplHTML')
    // shipment 实体有 ShipmentNo 字段（string 类型）
    expect(code).toContain('ShipmentNo  string')
  })

  it('formatOptions 包含 8 种格式', async () => {
    const wrapper = mountBridge()
    await waitForInit()
    const vm = wrapper.findComponent(TemplateEditorBridge).vm as any
    expect(vm.formatOptions).toHaveLength(8)
    const values = vm.formatOptions.map((o: any) => o.value)
    expect(values).toEqual(
      expect.arrayContaining(['raw', 'currency', 'date', 'datetime', 'number', 'percent', 'yesno', 'passfail']),
    )
  })
})
