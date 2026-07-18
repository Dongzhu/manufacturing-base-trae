import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NSpace, NSpin, NForm, NFormItem, NInput, NInputNumber,
  NSelect, NDatePicker,
} from 'naive-ui'
import ContractEditorView from './ContractEditorView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()

const { state, getContractFn, updateContractFn } = vi.hoisted(() => ({
  state: {
    contract: null as any,
    throwError: false,
  },
  getContractFn: vi.fn(async () => ({ data: state.contract })),
  updateContractFn: vi.fn(async () => ({})),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { id: 'c-1' } }),
  useRouter: () => ({ push: mockPush, back: mockBack }),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({
      isMobile: computed(() => false),
      isDesktop: computed(() => true),
    }),
  }
})

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    getContract: (...args: any[]) => {
      if (state.throwError) return Promise.reject(new Error('加载失败'))
      return getContractFn(...args)
    },
    updateContract: (...args: any[]) => updateContractFn(...args),
  }
})

const stubs = {
  [NButton.name]: { props: ['loading'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NForm.name]: { props: ['labelPlacement', 'labelWidth'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NInputNumber.name]: { props: ['value'], template: '<input class="n-input-number" />', emits: ['update:value'] },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>' },
  [NDatePicker.name]: { props: ['value'], template: '<input class="n-date-picker" />', emits: ['update:value'] },
}

function mountView() {
  return mountWithPlugins(ContractEditorView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeContract(overrides: Partial<any> = {}) {
  return {
    id: 'c-1',
    contract_no: 'HT-001',
    title: '采购合同',
    contract_type: 'purchase',
    total_amount: 10000,
    party_name: '供应商A',
    status: 'draft',
    sign_date: '2024-01-01',
    effective_date: '2024-02-01',
    expiry_date: '2025-01-01',
    remark: '<p>合同内容</p>',
    ...overrides,
  }
}

describe('ContractEditorView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getContractFn.mockClear()
    updateContractFn.mockClear()
    state.contract = makeContract()
    state.throwError = false
  })

  it('渲染页面标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合同编辑')
  })

  it('渲染返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('渲染基本信息表单（合同名称、合同类型、合同金额等）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('合同名称')
    expect(text).toContain('合同类型')
    expect(text).toContain('合同金额')
    expect(text).toContain('甲方')
    expect(text).toContain('乙方')
  })

  it('渲染合同内容编辑区', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合同内容')
    expect(wrapper.find('.rich-editor').exists()).toBe(true)
  })

  it('渲染编辑器工具栏按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.editor-toolbar').exists()).toBe(true)
    const toolbarBtns = wrapper.findAll('.editor-toolbar .n-button')
    expect(toolbarBtns.length).toBeGreaterThan(3)
  })

  it('loading=true 时显示 NSpin', () => {
    state.throwError = false
    const wrapper = mountView()
    // 初始 loading=true，flushPromises 前
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载合同数据后渲染状态标签', async () => {
    state.contract = makeContract({ status: 'draft' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })

  it('点击保存按钮调用 updateContract', async () => {
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    expect(saveBtn).toBeTruthy()
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(updateContractFn).toHaveBeenCalled()
  })

  it('保存成功后调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(mockBack).toHaveBeenCalled()
  })

  it('getContract 失败时不崩溃', async () => {
    state.throwError = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('渲染取消按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('取消'))
    expect(cancelBtn).toBeTruthy()
    await cancelBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })
})
