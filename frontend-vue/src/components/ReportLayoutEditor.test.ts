import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NButton, NSpace, NEmpty } from 'naive-ui'
import ReportLayoutEditor from './ReportLayoutEditor.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountEditor(props: Record<string, unknown> = {}) {
  return mountWithPlugins(ReportLayoutEditor, {
    props: {
      templateId: 'tpl-1',
      readonly: false,
      ...props,
    },
    global: {
      stubs: {
        [NButton.name]: {
          props: ['size', 'type', 'disabled'],
          emits: ['click'],
          template: '<button class="n-button" :disabled="disabled" @click="$emit(\'click\')"><slot /></button>',
        },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NEmpty.name]: {
          props: ['description'],
          template: '<div class="n-empty">{{ description }}</div>',
        },
      },
    },
  })
}

describe('ReportLayoutEditor', () => {
  it('渲染工具栏按钮', () => {
    const wrapper = mountEditor()
    const buttons = wrapper.findAll('.n-button')
    expect(buttons.length).toBeGreaterThanOrEqual(3)
    const texts = buttons.map((b) => b.text())
    expect(texts).toEqual(expect.arrayContaining(['添加区块', '预览', '保存布局']))
  })

  it('templateId 缺失时显示空状态', () => {
    const wrapper = mountEditor({ templateId: undefined })
    expect(wrapper.text()).toContain('请先选择报告模板')
  })

  it('有 templateId 时显示布局编辑器占位', () => {
    const wrapper = mountEditor({ templateId: 'tpl-1' })
    expect(wrapper.text()).toContain('布局编辑器')
    expect(wrapper.text()).toContain('拖拽区块到画布中编排报告页面结构')
  })

  it('readonly=true 时按钮 disabled', () => {
    const wrapper = mountEditor({ readonly: true })
    const buttons = wrapper.findAll('.n-button')
    for (const btn of buttons) {
      expect(btn.attributes('disabled')).toBeDefined()
    }
  })

  it('readonly=false 时按钮可点击', () => {
    const wrapper = mountEditor({ readonly: false })
    const buttons = wrapper.findAll('.n-button')
    for (const btn of buttons) {
      expect(btn.attributes('disabled')).toBeUndefined()
    }
  })

  it('点击"添加区块"按钮调用 message.info', async () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    const addBtn = buttons.find((b) => b.text().includes('添加区块'))!
    await addBtn.trigger('click')
    expect(naive.message.info).toHaveBeenCalledWith('添加区块功能开发中')
  })

  it('点击"预览"按钮调用 message.info', async () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    const previewBtn = buttons.find((b) => b.text().includes('预览'))!
    await previewBtn.trigger('click')
    expect(naive.message.info).toHaveBeenCalledWith('预览功能开发中')
  })

  it('点击"保存布局"按钮调用 message.info', async () => {
    const wrapper = mountEditor()
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    const saveBtn = buttons.find((b) => b.text().includes('保存布局'))!
    await saveBtn.trigger('click')
    expect(naive.message.info).toHaveBeenCalledWith('保存功能开发中')
  })

  it('readonly 状态下点击按钮不触发 message.info', async () => {
    const wrapper = mountEditor({ readonly: true })
    const naive = (wrapper as any).__naive
    const buttons = wrapper.findAll('.n-button')
    // disabled 按钮不应触发 click 事件
    const addBtn = buttons.find((b) => b.text().includes('添加区块'))!
    await addBtn.trigger('click')
    expect(naive.message.info).not.toHaveBeenCalled()
  })

  it('渲染根容器 class', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.report-layout-editor').exists()).toBe(true)
  })

  it('渲染工具栏区域', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.report-layout-editor__toolbar').exists()).toBe(true)
  })

  it('渲染画布区域', () => {
    const wrapper = mountEditor()
    expect(wrapper.find('.report-layout-editor__canvas').exists()).toBe(true)
  })

  it('templateId 为空字符串时显示空状态', () => {
    const wrapper = mountEditor({ templateId: '' })
    expect(wrapper.text()).toContain('请先选择报告模板')
  })
})
