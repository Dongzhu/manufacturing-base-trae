import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NButton, NSpace, NAlert, NTooltip, NDivider, useMessage } from 'naive-ui'
import HtmlCodeEditor from './HtmlCodeEditor.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountEditor(props: Record<string, unknown> = {}) {
  return mountWithPlugins(HtmlCodeEditor, {
    props: {
      modelValue: '<p>hello</p>',
      ...props,
    },
    global: {
      stubs: {
        [NButton.name]: {
          props: ['size', 'type', 'ghost'],
          emits: ['click'],
          template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
        },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NAlert.name]: {
          props: ['type'],
          template: '<div class="n-alert"><slot /></div>',
        },
        [NTooltip.name]: {
          template: '<div class="n-tooltip"><slot /><slot name="trigger" /></div>',
        },
        [NDivider.name]: { template: '<div class="n-divider" />' },
      },
    },
  })
}

async function waitForDebounce(ms = 350) {
  await new Promise((r) => setTimeout(r, ms))
}

describe('HtmlCodeEditor', () => {
  it('渲染根容器与安全提示', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.html-code-editor').exists()).toBe(true)
    expect(wrapper.find('.n-alert').exists()).toBe(true)
    expect(wrapper.text()).toContain('安全提示')
  })

  it('渲染工具栏与代码片段按钮', () => {
    const wrapper = mountEditor()
    const buttons = wrapper.findAll('.n-button')
    const texts = buttons.map((b) => b.text())
    expect(texts).toEqual(expect.arrayContaining(['插入表格', '插入分区', '插入字段标签']))
  })

  it('渲染 textarea 编辑器', () => {
    const wrapper = mountEditor()
    const ta = wrapper.find('.code-textarea')
    expect(ta.exists()).toBe(true)
    expect(ta.element.tagName).toBe('TEXTAREA')
  })

  it('渲染状态栏显示行数和字符数', () => {
    const wrapper = mountEditor({ modelValue: 'line1\nline2' })
    const sb = wrapper.find('.editor-statusbar')
    expect(sb.exists()).toBe(true)
    expect(sb.text()).toContain('行数：2')
    expect(sb.text()).toContain('字符：11')
  })

  it('lineNumbers computed 正确生成行号', () => {
    const wrapper = mountEditor({ modelValue: 'a\nb\nc' })
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.lineNumbers).toBe('1\n2\n3')
  })

  it('stats computed 返回行数与字符数', () => {
    const wrapper = mountEditor({ modelValue: 'ab\ncd' })
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.stats.lines).toBe(2)
    expect(vm.stats.chars).toBe(5)
  })

  it('空字符串 stats 返回 1 行 0 字符', () => {
    const wrapper = mountEditor({ modelValue: '' })
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.stats.lines).toBe(1)
    expect(vm.stats.chars).toBe(0)
  })

  it('输入 textarea 触发 update:modelValue', async () => {
    const wrapper = mountEditor({ modelValue: '' })
    const comp = wrapper.findComponent(HtmlCodeEditor)
    const ta = wrapper.find('.code-textarea')
    await ta.setValue('new content')
    const emitted = comp.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1][0]).toBe('new content')
  })

  it('点击代码片段按钮插入内容并触发 update:modelValue', async () => {
    const wrapper = mountEditor({ modelValue: '<p>base</p>' })
    const comp = wrapper.findComponent(HtmlCodeEditor)
    const buttons = wrapper.findAll('.n-button')
    const tableBtn = buttons.find((b) => b.text().includes('插入表格'))!
    await tableBtn.trigger('click')
    const emitted = comp.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as string
    expect(last).toContain('<table')
    expect(last).toContain('<p>base</p>')
  })

  it('点击代码片段后调用 message.success', async () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    const tableBtn = buttons.find((b) => b.text().includes('插入表格'))!
    await tableBtn.trigger('click')
    expect(naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('已插入'),
    )
  })

  it('点击"清空"按钮触发 update:modelValue 空字符串', async () => {
    const wrapper = mountEditor({ modelValue: '<p>data</p>' })
    const comp = wrapper.findComponent(HtmlCodeEditor)
    const buttons = wrapper.findAll('.n-button')
    const clearBtn = buttons.find((b) => b.text().includes('清空'))!
    await clearBtn.trigger('click')
    const emitted = comp.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted![emitted!.length - 1][0]).toBe('')
  })

  it('点击"刷新预览"调用 message.success', async () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    const refreshBtn = buttons.find((b) => b.text().includes('刷新预览'))!
    await refreshBtn.trigger('click')
    expect(naive.message.success).toHaveBeenCalledWith('预览已刷新')
  })

  it('点击"显示/隐藏行号"切换 showLineNumbers', async () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.showLineNumbers).toBe(true)
    const buttons = wrapper.findAll('.n-button')
    const lineBtn = buttons.find((b) => b.text().includes('隐藏行号'))!
    await lineBtn.trigger('click')
    expect(vm.showLineNumbers).toBe(false)
  })

  it('点击"显示/隐藏预览"切换 showPreview', async () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.showPreview).toBe(true)
    const buttons = wrapper.findAll('.n-button')
    const previewBtn = buttons.find((b) => b.text().includes('隐藏预览'))!
    await previewBtn.trigger('click')
    expect(vm.showPreview).toBe(false)
  })

  it('showPreview=true 时渲染 iframe 预览', async () => {
    const wrapper = mountEditor()
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    expect(iframe.exists()).toBe(true)
    expect(iframe.attributes('sandbox')).toBe('allow-same-origin')
  })

  it('showPreview=false 时不渲染 iframe', async () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    vm.showPreview = false
    await wrapper.vm.$nextTick()
    const iframe = wrapper.find('iframe')
    expect(iframe.exists()).toBe(false)
  })

  it('防抖后 previewHtml 净化 script 标签', async () => {
    const wrapper = mountEditor({ modelValue: '<p>ok</p><script>alert(1)</script>' })
    await waitForDebounce()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.previewHtml).not.toContain('<script')
    expect(vm.previewHtml).toContain('<p>ok</p>')
  })

  it('sanitizeHtml 移除 on* 事件属性', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    const result = vm.sanitizeHtml('<div onclick="alert(1)">click</div>')
    expect(result).not.toContain('onclick')
    expect(result).toContain('<div>click</div>')
  })

  it('sanitizeHtml 移除 javascript: 协议', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    const result = vm.sanitizeHtml('<a href="javascript:alert(1)">link</a>')
    expect(result).not.toContain('javascript:')
  })

  it('sanitizeHtml 移除 iframe 标签', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    const result = vm.sanitizeHtml('<iframe src="evil.com"></iframe><p>ok</p>')
    expect(result).not.toContain('<iframe')
    expect(result).toContain('<p>ok</p>')
  })

  it('sanitizeHtml 移除 expression() 与 @import', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    const result = vm.sanitizeHtml('<style>x { background: expression(alert(1)); @import url(evil.css); }</style>')
    expect(result).not.toContain('expression(')
    expect(result).not.toContain('@import')
  })

  it('refreshPreview 立即更新 previewHtml', async () => {
    const wrapper = mountEditor({ modelValue: '<p>data</p>' })
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    vm.previewHtml = ''
    vm.refreshPreview()
    expect(vm.previewHtml).toBe('<p>data</p>')
  })

  it('行号默认显示', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.line-gutter').exists()).toBe(true)
  })

  it('snippets 列表包含 10 个片段', () => {
    const wrapper = mountEditor()
    const vm = wrapper.findComponent(HtmlCodeEditor).vm as any
    expect(vm.snippets).toHaveLength(10)
    expect(vm.snippets.map((s: any) => s.key)).toEqual(
      expect.arrayContaining(['table', 'section', 'label-input', 'number', 'select', 'date', 'checkbox', 'hr', 'style', 'header']),
    )
  })
})
