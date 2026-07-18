import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { NCard, NGrid, NGi, NButton, NResult } from 'naive-ui'
import VisualEditorView from './VisualEditorView.vue'

const mockPush = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const stubs = {
  [NCard.name]: { template: '<div class="n-card"><slot /></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
  [NButton.name]: {
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NResult.name]: {
    props: ['status', 'title', 'description'],
    template: '<div class="n-result"><h2>{{ title }}</h2><p>{{ description }}</p></div>',
  },
}

function mountView() {
  return mountWithPlugins(VisualEditorView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('VisualEditorView', () => {
  beforeEach(() => {
    mockPush.mockClear()
  })

  it('渲染信息标题与描述', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('可视化编辑器')
    expect(text).toContain('编辑器模块正在修复中')
  })

  it('渲染 6 种编辑器类型卡片', () => {
    const wrapper = mountView()
    const cards = wrapper.findAll('.editor-card')
    expect(cards).toHaveLength(6)
  })

  it('包含文档编辑器、画布编辑器、流程图等类型', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('文档编辑器')
    expect(text).toContain('画布编辑器')
    expect(text).toContain('流程图')
    expect(text).toContain('表单设计器')
    expect(text).toContain('思维导图')
    expect(text).toContain('架构图')
  })

  it('渲染返回首页按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回首页'))
    expect(btn).toBeTruthy()
  })

  it('点击返回首页按钮调用 router.push', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回首页'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('每个编辑器卡片显示图标、标题、描述', () => {
    const wrapper = mountView()
    const cards = wrapper.findAll('.editor-card')
    const first = cards[0]
    expect(first.find('.editor-icon').exists()).toBe(true)
    expect(first.find('.editor-title').exists()).toBe(true)
    expect(first.find('.editor-desc').exists()).toBe(true)
    expect(first.text()).toContain('📄')
    expect(first.text()).toContain('文档编辑器')
    expect(first.text()).toContain('Word-like 富文本文档编辑')
  })
})
