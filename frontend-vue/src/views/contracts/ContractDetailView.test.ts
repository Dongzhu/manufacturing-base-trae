import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NSpace, NSpin, NPopconfirm,
  NDescriptions, NDescriptionsItem,
} from 'naive-ui'
import ContractDetailView from './ContractDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()

const { state, getContractFn, contractActionFn, deleteContractFn } = vi.hoisted(() => ({
  state: {
    contract: null as any,
    throwError: false,
  },
  getContractFn: vi.fn(async () => ({ data: state.contract })),
  contractActionFn: vi.fn(async () => ({ data: { contract: state.contract } })),
  deleteContractFn: vi.fn(async () => ({})),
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
    contractAction: (...args: any[]) => contractActionFn(...args),
    deleteContract: (...args: any[]) => deleteContractFn(...args),
  }
})

vi.mock('@/config/displayLabels', () => ({
  formatEntityType: (t: string) => t || '-',
}))

vi.mock('@/components/ContractRelatedPanel.vue', () => ({
  default: { name: 'ContractRelatedPanel', template: '<div class="related-panel-stub" />' },
}))
vi.mock('@/components/FileAttachments.vue', () => ({
  default: { name: 'FileAttachments', template: '<div class="file-attachments-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['loading'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot name="trigger" /><slot /></div>' },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span class="desc-label">{{ label }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ContractDetailView, {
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
    status: 'draft',
    total_amount: 10000,
    sign_date: '2024-01-01',
    effective_date: '2024-02-01',
    expiry_date: '2025-01-01',
    party_name: '供应商A',
    party_type: 'supplier',
    reference_type: 'purchase_order',
    reference_id: 'po-1',
    correlation_id: 'corr-1',
    created_at: '2024-01-01T10:00:00',
    remark: '',
    ...overrides,
  }
}

describe('ContractDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getContractFn.mockClear()
    contractActionFn.mockClear()
    deleteContractFn.mockClear()
    state.contract = makeContract()
    state.throwError = false
  })

  it('渲染合同编号标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('HT-001')
  })

  it('渲染返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('渲染基本信息卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('采购合同')
    expect(text).toContain('HT-001')
  })

  it('渲染 ContractRelatedPanel 组件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.related-panel-stub').exists()).toBe(true)
  })

  it('渲染 FileAttachments 组件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.file-attachments-stub').exists()).toBe(true)
  })

  it('status=draft 时显示编辑与提交按钮', async () => {
    state.contract = makeContract({ status: 'draft' })
    const wrapper = mountView()
    await flushPromises()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('编辑'))).toBe(true)
    expect(btns.some((b) => b.text().includes('提交'))).toBe(true)
  })

  it('status=draft/pending 时显示删除按钮', async () => {
    state.contract = makeContract({ status: 'draft' })
    const wrapper = mountView()
    await flushPromises()
    const delBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(delBtn).toBeTruthy()
  })

  it('点击编辑跳转到编辑路由', async () => {
    state.contract = makeContract({ status: 'draft' })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    await editBtn!.trigger('click')
    await flushPromises()
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-detail', params: { id: 'c-1' }, query: { edit: '1' } })
  })

  it('点击提交按钮调用 contractAction', async () => {
    state.contract = makeContract({ status: 'draft' })
    const wrapper = mountView()
    await flushPromises()
    const submitBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('提交'))
    await submitBtn!.trigger('click')
    await flushPromises()
    expect(contractActionFn).toHaveBeenCalledWith('c-1', 'submit')
  })

  it('getContract 失败时不崩溃', async () => {
    state.throwError = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('渲染状态标签', async () => {
    state.contract = makeContract({ status: 'pending' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })
})
