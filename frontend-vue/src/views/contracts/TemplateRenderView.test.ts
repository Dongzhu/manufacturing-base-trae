import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NSpace, NSpin, NForm, NFormItem, NInput, NEmpty,
  NCard, NDivider,
} from 'naive-ui'
import TemplateRenderView from './TemplateRenderView.vue'

const mockPush = vi.fn()

const { state, listVarsFn, renderFn, createFromTplFn, listActiveFn } = vi.hoisted(() => ({
  state: {
    vars: [] as any[],
    activeTemplates: [] as any[],
    renderResult: null as any,
    throwError: false,
  },
  listVarsFn: vi.fn(async () => state.vars),
  renderFn: vi.fn(async () => state.renderResult ?? { html: '<p>rendered</p>', replaced: 0, unresolved: [] }),
  createFromTplFn: vi.fn(async () => ({ data: { id: 'new-c-1' } })),
  listActiveFn: vi.fn(async () => state.activeTemplates),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { id: 't-1' } }),
  useRouter: () => ({ push: mockPush }),
}))

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listTemplateVars: (...args: any[]) => listVarsFn(...args),
    renderTemplate: (...args: any[]) => renderFn(...args),
    createContractFromTemplate: (...args: any[]) => createFromTplFn(...args),
    listActiveTemplates: (...args: any[]) => listActiveFn(...args),
  }
})

const stubs = {
  [NButton.name]: { props: ['loading'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NCard.name]: { props: ['title'], template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>' },
  [NDivider.name]: { props: ['titlePlacement'], template: '<div class="n-divider"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(TemplateRenderView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('TemplateRenderView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listVarsFn.mockClear()
    renderFn.mockClear()
    createFromTplFn.mockClear()
    listActiveFn.mockClear()
    state.vars = []
    state.activeTemplates = []
    state.renderResult = null
    state.throwError = false
  })

  it('渲染页面标题与副标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合同模板渲染')
    expect(wrapper.text()).toContain('选择模板')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
  })

  it('templateId !== new 时渲染重新渲染与创建合同按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.findAll('.n-button').some((b) => b.text().includes('重新渲染'))).toBe(true)
    expect(wrapper.findAll('.n-button').some((b) => b.text().includes('创建合同'))).toBe(true)
  })

  it('点击返回跳转合同列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contracts' })
  })

  it('onMounted 调用 listTemplateVars', async () => {
    mountView()
    await flushPromises()
    expect(listVarsFn).toHaveBeenCalledWith('t-1')
  })

  it('空变量时渲染 NEmpty', async () => {
    state.vars = []
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
  })

  it('有变量时渲染变量表单', async () => {
    state.vars = [
      { id: 'v1', var_key: 'party_a', var_label: '甲方', var_group: 'parties', var_type: 'string', default_value: '默认甲方' },
    ]
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-form').exists()).toBe(true)
    expect(wrapper.text()).toContain('甲方')
  })

  it('点击创建合同调用 createContractFromTemplate', async () => {
    const wrapper = mountView()
    await flushPromises()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建合同'))
    await createBtn!.trigger('click')
    await flushPromises()
    expect(createFromTplFn).toHaveBeenCalled()
  })

  it('创建合同成功后跳转编辑页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建合同'))
    await createBtn!.trigger('click')
    await flushPromises()
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-editor', params: { id: 'new-c-1' } })
  })

  it('渲染渲染预览卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('渲染预览')
  })

  it('点击重新渲染调用 renderTemplate', async () => {
    const wrapper = mountView()
    await flushPromises()
    renderFn.mockClear()
    const renderBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('重新渲染'))
    await renderBtn!.trigger('click')
    await flushPromises()
    expect(renderFn).toHaveBeenCalled()
  })
})
