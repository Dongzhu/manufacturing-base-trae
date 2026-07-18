import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NForm, NFormItem, NInput, NSelect, NButton, NSpace, NSpin, NCard,
  NTabs, NTabPane, NAlert, NTag,
} from 'naive-ui'
import ContractTemplateFormView from './ContractTemplateFormView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { params: { id: '' }, meta: {} as Record<string, any> }

const { state, getFn, createFn, updateFn } = vi.hoisted(() => ({
  state: {
    template: null as any,
    throwError: false,
  },
  getFn: vi.fn(async () => state.template),
  createFn: vi.fn(async () => ({})),
  updateFn: vi.fn(async () => ({})),
}))

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => ({ push: mockPush, back: mockBack }),
}))

vi.mock('@/api/contractExtension', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    getContractTemplate: (...args: any[]) => {
      if (state.throwError) return Promise.reject(new Error('加载失败'))
      return getFn(...args)
    },
    createContractTemplate: (...args: any[]) => createFn(...args),
    updateContractTemplate: (...args: any[]) => updateFn(...args),
  }
})

const stubs = {
  [NForm.name]: { props: ['labelPlacement', 'labelWidth'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NButton.name]: { props: ['loading'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NCard.name]: { props: ['title', 'bordered'], template: '<div class="n-card"><slot /></div>' },
  [NTabs.name]: { props: ['value'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane">{{ tab }}<slot /></div>' },
  [NAlert.name]: { props: ['type'], template: '<div class="n-alert"><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(ContractTemplateFormView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeTemplate(overrides: Partial<any> = {}) {
  return {
    id: 't-1',
    template_code: 'CT-001',
    template_name: '采购合同标准版',
    contract_type: 'purchase',
    template_content: '甲方：{{party_a_name}}',
    remark: '备注',
    is_active: true,
    legal_review_status: 'approved',
    version: 1,
    ...overrides,
  }
}

describe('ContractTemplateFormView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    state.template = null
    state.throwError = false
    mockRoute.params = { id: '' }
    mockRoute.meta = {}
  })

  it('新建模式渲染"新建合同模板"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('新建合同模板')
  })

  it('编辑模式渲染"编辑合同模板"标题', async () => {
    mockRoute.params = { id: 't-1' }
    mockRoute.meta = { edit: true }
    state.template = makeTemplate()
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑合同模板')
  })

  it('查看模式渲染"查看合同模板"标题', async () => {
    mockRoute.params = { id: 't-1' }
    mockRoute.meta = { view: true }
    state.template = makeTemplate()
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('查看合同模板')
  })

  it('渲染返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('渲染基本信息表单字段', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('模板编码')
    expect(text).toContain('模板名称')
    expect(text).toContain('合同类型')
    expect(text).toContain('版本号')
    expect(text).toContain('备注')
  })

  it('渲染 Tabs（基本信息、模板内容、预览）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('模板内容')
    expect(text).toContain('预览')
  })

  it('渲染可视化编辑器按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('可视化编辑器'))
    expect(btn).toBeTruthy()
  })

  it('点击可视化编辑器跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('可视化编辑器'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'visual-editor-type', params: { type: 'document' } })
  })

  it('点击保存调用 createContractTemplate（新建模式）', async () => {
    const wrapper = mountView()
    await flushPromises()
    // 填入 template_name 以通过 save 校验
    const comp = wrapper.findComponent(ContractTemplateFormView)
    ;(comp.vm as any).form.template_name = '测试模板'
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
  })

  it('保存成功后跳转列表页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ContractTemplateFormView)
    ;(comp.vm as any).form.template_name = '测试模板'
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-template-list' })
  })

  it('编辑模式点击保存调用 updateContractTemplate', async () => {
    mockRoute.params = { id: 't-1' }
    mockRoute.meta = { edit: true }
    state.template = makeTemplate()
    const wrapper = mountView()
    await flushPromises()
    updateFn.mockClear()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('t-1', expect.any(Object))
  })

  it('渲染占位符提示信息', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-alert').exists()).toBe(true)
  })
})
