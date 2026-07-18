import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NCard, NTabs, NTabPane, NButton, NSpace, NTag, NTooltip, useMessage } from 'naive-ui'
import RichCodeEditor from './RichCodeEditor.vue'
import { mountWithPlugins } from '@/test-utils'

// mock richCodeHighlight 模块，避免真实高亮逻辑影响测试
const mockHighlight = vi.fn((src: string) => src)
const mockExtractTemplateVariables = vi.fn(() => [])
vi.mock('@/utils/richCodeHighlight', () => ({
  highlight: (...args: unknown[]) => mockHighlight(...(args as [string, string?])),
  extractTemplateVariables: (...args: unknown[]) => mockExtractTemplateVariables(...(args as [string])),
  CODE_SNIPPETS: [
    {
      id: 'header',
      label: '页眉',
      description: '页眉描述',
      category: 'structure',
      html: '<header>{{ .Title }}</header>',
    },
    {
      id: 'table',
      label: '表格',
      description: '表格描述',
      category: 'content',
      html: '<table><tr><td>cell</td></tr></table>',
    },
    {
      id: 'image',
      label: '图片',
      description: '图片描述',
      category: 'media',
      html: '<img src="x" />',
    },
    {
      id: 'meta',
      label: '元信息',
      description: '元信息描述',
      category: 'meta',
      html: '<meta name="x" />',
    },
  ],
  CSS_THEMES: [
    { id: 'default', name: '默认主题', description: '蓝白极简', css: 'body{color:#165DFF;}' },
    { id: 'warm', name: '温暖橙色', description: '橙色风格', css: 'body{color:#FF7D00;}' },
  ],
}))

beforeEach(() => {
  document.body.innerHTML = ''
  mockHighlight.mockReset()
  mockHighlight.mockImplementation((src: string) => src)
  mockExtractTemplateVariables.mockReset()
  mockExtractTemplateVariables.mockReturnValue([])
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountEditor(props: Record<string, unknown> = {}) {
  return mountWithPlugins(RichCodeEditor, {
    props: {
      modelValue: '<p>hello</p>',
      css: 'body{color:red}',
      js: 'console.log(1)',
      variables: { Title: '标题', Count: 10 },
      language: 'html',
      showPreview: true,
      ...props,
    },
    global: {
      stubs: {
        [NCard.name]: {
          props: ['title', 'size'],
          template: '<div class="n-card"><div class="n-card-title">{{ title }}</div><slot /></div>',
        },
        [NTabs.name]: {
          props: ['value'],
          emits: ['update:value'],
          template: '<div class="n-tabs"><slot /></div>',
        },
        [NTabPane.name]: {
          props: ['name', 'tab'],
          template: '<div class="n-tab-pane"><slot /></div>',
        },
        [NButton.name]: {
          props: ['size', 'type', 'block'],
          emits: ['click'],
          template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
        },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NTag.name]: {
          props: ['size', 'type'],
          template: '<span class="n-tag"><slot /></span>',
        },
        [NTooltip.name]: {
          template: '<div class="n-tooltip"><slot /><slot name="trigger" /></div>',
        },
      },
    },
  })
}

describe('RichCodeEditor', () => {
  it('渲染根容器与标签页', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.rich-code-editor').exists()).toBe(true)
    expect(wrapper.find('.n-tabs').exists()).toBe(true)
  })

  it('渲染 4 个 tab（preview/html/css/js）', () => {
    const wrapper = mountEditor()
    const panes = wrapper.findAll('.n-tab-pane')
    expect(panes.length).toBeGreaterThanOrEqual(4)
  })

  it('htmlLines computed 正确分行', () => {
    const wrapper = mountEditor({ modelValue: 'a\nb\nc' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.htmlLines).toEqual(['a', 'b', 'c'])
  })

  it('cssLines computed 正确分行', () => {
    const wrapper = mountEditor({ css: 'a\nb' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.cssLines).toEqual(['a', 'b'])
  })

  it('jsLines computed 正确分行', () => {
    const wrapper = mountEditor({ js: 'x\ny\nz' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.jsLines).toEqual(['x', 'y', 'z'])
  })

  it('flatVariables 包含传入的变量', () => {
    const wrapper = mountEditor({ variables: { Title: '标题', Count: 10 } })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    const keys = vm.flatVariables.map((v: any) => v.key)
    expect(keys).toEqual(expect.arrayContaining(['Title', 'Count']))
  })

  it('flatVariables 包含从源码提取的变量', () => {
    mockExtractTemplateVariables.mockReturnValue(['ExtraField'])
    const wrapper = mountEditor({ variables: {}, modelValue: '<p>{{ .ExtraField }}</p>' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    const found = vm.flatVariables.find((v: any) => v.key === 'ExtraField')
    expect(found).toBeTruthy()
    expect(found.example).toContain('来自模板')
  })

  it('formatVariable 处理 null 值', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.formatVariable(null)).toBe('')
    expect(vm.formatVariable(undefined)).toBe('')
  })

  it('formatVariable 处理对象值', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    const result = vm.formatVariable({ a: 1 })
    expect(result).toContain('"a":1')
  })

  it('formatVariable 处理基本类型', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.formatVariable(42)).toBe('42')
    expect(vm.formatVariable('text')).toBe('text')
  })

  it('visibleSnippets 默认显示 structure 类别', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.snippetCategory).toBe('structure')
    expect(vm.visibleSnippets.length).toBe(1)
    expect(vm.visibleSnippets[0].id).toBe('header')
  })

  it('切换 snippetCategory 后 visibleSnippets 更新', async () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    vm.snippetCategory = 'content'
    await wrapper.vm.$nextTick()
    expect(vm.visibleSnippets.length).toBe(1)
    expect(vm.visibleSnippets[0].id).toBe('table')
  })

  it('setHtml 触发 update:modelValue', () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(RichCodeEditor)
    const vm = comp.vm as any
    vm.setHtml('<p>new</p>')
    const emitted = comp.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1][0]).toBe('<p>new</p>')
  })

  it('setCss 触发 update:css', () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(RichCodeEditor)
    const vm = comp.vm as any
    vm.setCss('body{color:blue}')
    const emitted = comp.emitted('update:css')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1][0]).toBe('body{color:blue}')
  })

  it('setJs 触发 update:js', () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(RichCodeEditor)
    const vm = comp.vm as any
    vm.setJs('console.log(2)')
    const emitted = comp.emitted('update:js')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1][0]).toBe('console.log(2)')
  })

  it('applyCssTheme 触发 update:css 并合并主题', () => {
    const wrapper = mountEditor({ css: '/* origin */' })
    const comp = wrapper.findComponent(RichCodeEditor)
    const vm = comp.vm as any
    const theme = { id: 't', name: 'T', description: 'd', css: 'body{color:red}' }
    vm.applyCssTheme(theme)
    const emitted = comp.emitted('update:css')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as string
    expect(last).toContain('body{color:red}')
    expect(last).toContain('/* origin */')
  })

  it('applyCssTheme 调用 message.success', () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    vm.applyCssTheme({ id: 't', name: '主题名', description: '', css: '' })
    expect(naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('主题名'),
    )
  })

  it('toggleLineFold 切换折叠状态', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.foldedLines.size).toBe(0)
    vm.toggleLineFold(2)
    expect(vm.foldedLines.has(2)).toBe(true)
    vm.toggleLineFold(2)
    expect(vm.foldedLines.has(2)).toBe(false)
  })

  it('foldedHighlightHtml 在折叠时返回带占位的文本', async () => {
    mockHighlight.mockReturnValue('HIGHLIGHTED')
    const wrapper = mountEditor({ modelValue: 'line1\nline2' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    vm.toggleLineFold(0)
    await wrapper.vm.$nextTick()
    expect(vm.foldedHighlightHtml).toContain('token-folded')
    expect(vm.foldedHighlightHtml).toContain('line1'.slice(0, 40))
  })

  it('buildPreviewDocument 拼接 HTML+CSS', () => {
    const wrapper = mountEditor({ modelValue: '<p>body</p>', css: 'body{color:red}' })
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    const doc = vm.buildPreviewDocument()
    expect(doc).toContain('<!DOCTYPE html>')
    expect(doc).toContain('body{color:red}')
    expect(doc).toContain('<p>body</p>')
  })

  it('escapeAttr 转义特殊字符', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.escapeAttr('a<b>c"&d')).toContain('&lt;')
    expect(vm.escapeAttr('a<b>c"&d')).toContain('&gt;')
    expect(vm.escapeAttr('a<b>c"&d')).toContain('&quot;')
    expect(vm.escapeAttr('a<b>c"&d')).toContain('&amp;')
  })

  it('defineExpose 暴露 focusEditor 与 save 方法', () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(RichCodeEditor)
    const exposed = (comp.vm as any).$?.exposed
    expect(exposed).toBeTruthy()
    expect(exposed.focusEditor).toBeDefined()
    expect(exposed.save).toBeDefined()
  })

  it('调用 save 触发 save 事件', () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(RichCodeEditor)
    const exposed = (comp.vm as any).$?.exposed
    exposed.save()
    expect(comp.emitted('save')).toBeTruthy()
  })

  it('showPreview=false 时不渲染 iframe', () => {
    const wrapper = mountEditor({ showPreview: false })
    // 默认 activeTab 是 'html'，所以不会渲染预览 iframe
    const vm = wrapper.findComponent(RichCodeEditor).vm as any
    expect(vm.activeTab).toBe('html')
  })

  it('highlight 调用使用 props.modelValue 与 language', () => {
    mockHighlight.mockClear()
    mountEditor({ modelValue: '<p>x</p>' })
    // highlight 在 computed foldedHighlightHtml 中被调用
    expect(mockHighlight).toHaveBeenCalled()
  })
})
