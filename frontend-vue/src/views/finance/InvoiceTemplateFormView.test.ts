import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NForm, NFormItem, NInput, NSelect, NButton, NSpace, NSpin } from 'naive-ui'
import { computed } from 'vue'
import InvoiceTemplateFormView from './InvoiceTemplateFormView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
// 默认 create 模式：无 edit meta、无 id
const mockRoute = { params: {} as Record<string, any>, meta: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { requestGetFn, requestPostFn, requestPutFn } = vi.hoisted(() => ({
  requestGetFn: vi.fn(async () => ({ data: null })),
  requestPostFn: vi.fn(async () => ({ data: {} })),
  requestPutFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/request', () => ({
  default: {
    get: (...args: any[]) => requestGetFn(...args),
    post: (...args: any[]) => requestPostFn(...args),
    put: (...args: any[]) => requestPutFn(...args),
    delete: vi.fn(async () => ({ data: {} })),
  },
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

const stubs = {
  [NForm.name]: { props: ['labelPlacement', 'labelWidth'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label class="n-form-item-label">{{ label }}</label><slot /></div>' },
  [NInput.name]: {
    props: ['value', 'type', 'rows', 'placeholder'],
    emits: ['update:value'],
    template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
  },
  [NSelect.name]: {
    props: ['value', 'options'],
    emits: ['update:value'],
    template: '<select class="n-select" :value="value" @change="$emit(\'update:value\', $event.target.value)" />',
  },
  [NButton.name]: {
    props: ['type', 'loading', 'quaternary'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(InvoiceTemplateFormView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeTemplate(overrides: Partial<any> = {}) {
  return {
    name: '标准模板',
    template_type: 'standard',
    content: '发票内容',
    header_text: '页眉文字',
    footer_text: '页脚文字',
    ...overrides,
  }
}

function setCreateMode() {
  mockRoute.params = {}
  mockRoute.meta = {}
}

function setEditMode(id = 'tpl-1') {
  mockRoute.params = { id }
  mockRoute.meta = { edit: true }
}

describe('InvoiceTemplateFormView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    requestGetFn.mockClear()
    requestPostFn.mockClear()
    requestPutFn.mockClear()
    requestGetFn.mockResolvedValue({ data: null })
    setCreateMode()
  })

  it('create 模式：标题显示"新建发票模板"', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('新建发票模板')
    expect(wrapper.text()).not.toContain('编辑发票模板')
  })

  it('create 模式：不调用 request.get', async () => {
    mountView()
    await flushPromises()
    expect(requestGetFn).not.toHaveBeenCalled()
  })

  it('edit 模式：标题显示"编辑发票模板"', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockResolvedValue({ data: makeTemplate() })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑发票模板')
  })

  it('edit 模式：挂载时调用 request.get(/finance/invoice-templates/tpl-1)', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockResolvedValue({ data: makeTemplate() })
    mountView()
    await flushPromises()
    expect(requestGetFn).toHaveBeenCalledWith('/finance/invoice-templates/tpl-1')
  })

  it('edit 模式：加载完成后表单填充数据', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockResolvedValue({ data: makeTemplate({ name: '我的模板', header_text: '自定义页眉' }) })
    const wrapper = mountView()
    await flushPromises()
    const inputs = wrapper.findAll('.n-input')
    const values = inputs.map((i) => (i.element as HTMLInputElement).value)
    expect(values).toContain('我的模板')
    expect(values).toContain('自定义页眉')
  })

  it('渲染所有表单字段标签（模板名称/模板类型/页眉/页脚/模板内容）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('模板名称')
    expect(text).toContain('模板类型')
    expect(text).toContain('页眉')
    expect(text).toContain('页脚')
    expect(text).toContain('模板内容')
  })

  it('渲染"保存"和"取消"按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('保存'))).toBe(true)
    expect(btns.some((b) => b.text().includes('取消'))).toBe(true)
  })

  it('create 模式：点击"保存"调用 request.post 并 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(requestPostFn).toHaveBeenCalledWith('/finance/invoice-templates', expect.any(Object))
    expect(requestPutFn).not.toHaveBeenCalled()
    expect(mockBack).toHaveBeenCalled()
  })

  it('edit 模式：点击"保存"调用 request.put 并 router.back', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockResolvedValue({ data: makeTemplate() })
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(requestPutFn).toHaveBeenCalledWith('/finance/invoice-templates/tpl-1', expect.any(Object))
    expect(requestPostFn).not.toHaveBeenCalled()
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击"取消"按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('取消'))!
    await cancelBtn.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击"返回"按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('edit 模式：request.get 抛错时不崩溃', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('edit 模式：保存抛错时不崩溃且不跳转', async () => {
    setEditMode('tpl-1')
    requestGetFn.mockResolvedValue({ data: makeTemplate() })
    requestPutFn.mockRejectedValue(new Error('save failed'))
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(mockBack).not.toHaveBeenCalled()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })
})
