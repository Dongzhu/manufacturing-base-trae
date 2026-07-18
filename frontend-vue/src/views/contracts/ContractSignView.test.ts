import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NSpin, NSpace, NEmpty, NCard, NSteps, NStep,
  NDescriptions, NDescriptionsItem,
} from 'naive-ui'
import ContractSignView from './ContractSignView.vue'

const mockPush = vi.fn()

const { state, getDetailFn, getStatusFn, listSigsFn, startFn, finishFn } = vi.hoisted(() => ({
  state: {
    contract: null as any,
    signStatus: null as any,
    signatures: [] as any[],
  },
  getDetailFn: vi.fn(async () => state.contract),
  getStatusFn: vi.fn(async () => state.signStatus),
  listSigsFn: vi.fn(async () => state.signatures),
  startFn: vi.fn(async () => ({})),
  finishFn: vi.fn(async () => ({})),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { id: 'c-1' } }),
  useRouter: () => ({ push: mockPush }),
}))

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    getContractDetail: (...args: any[]) => getDetailFn(...args),
    getContractSignStatus: (...args: any[]) => getStatusFn(...args),
    listContractSignatures: (...args: any[]) => listSigsFn(...args),
    startContractSign: (...args: any[]) => startFn(...args),
    finishContractSign: (...args: any[]) => finishFn(...args),
  }
})

const stubs = {
  [NButton.name]: { props: ['loading'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NCard.name]: { props: ['title'], template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>' },
  [NSteps.name]: { props: ['current'], template: '<div class="n-steps"><slot /></div>' },
  [NStep.name]: { props: ['title', 'description', 'status'], template: '<div class="n-step"><div class="step-title">{{ title }}</div><div class="step-desc">{{ description }}</div></div>' },
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span class="desc-label">{{ label }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ContractSignView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeContract(overrides: Partial<any> = {}) {
  return {
    id: 'c-1',
    contract_no: 'HT-001',
    title: '采购合同',
    status: 'pending',
    sign_method: 'electronic',
    sign_date: '2024-01-01',
    parties: [{ party_name: '供应商A', role: 'seller' }],
    ...overrides,
  }
}

describe('ContractSignView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    getDetailFn.mockClear()
    getStatusFn.mockClear()
    listSigsFn.mockClear()
    startFn.mockClear()
    finishFn.mockClear()
    state.contract = makeContract()
    state.signStatus = null
    state.signatures = []
  })

  it('渲染页面标题与副标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合同电子签署')
    expect(wrapper.text()).toContain('电子签名法')
  })

  it('渲染返回编辑与刷新状态按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('返回编辑'))).toBe(true)
    expect(btns.some((b) => b.text().includes('刷新状态'))).toBe(true)
  })

  it('contract.status=pending 时显示启动签署按钮', async () => {
    state.contract = makeContract({ status: 'pending' })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('启动签署'))
    expect(btn).toBeTruthy()
  })

  it('contract.status=signing 时显示完成签署按钮', async () => {
    state.contract = makeContract({ status: 'signing' })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('完成签署'))
    expect(btn).toBeTruthy()
  })

  it('渲染合同信息卡片（合同编号、标题）', async () => {
    state.contract = makeContract()
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('合同信息')
    expect(text).toContain('HT-001')
    expect(text).toContain('采购合同')
  })

  it('点击返回编辑跳转路由', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回编辑'))
    await backBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-editor', params: { id: 'c-1' } })
  })

  it('点击启动签署调用 startContractSign', async () => {
    state.contract = makeContract({ status: 'pending' })
    const wrapper = mountView()
    await flushPromises()
    const startBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('启动签署'))
    await startBtn!.trigger('click')
    await flushPromises()
    expect(startFn).toHaveBeenCalledWith('c-1')
  })

  it('点击完成签署调用 finishContractSign', async () => {
    state.contract = makeContract({ status: 'signing' })
    const wrapper = mountView()
    await flushPromises()
    const finishBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('完成签署'))
    await finishBtn!.trigger('click')
    await flushPromises()
    expect(finishFn).toHaveBeenCalledWith('c-1')
  })

  it('空签署记录时渲染 NEmpty', async () => {
    state.signatures = []
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.find('.n-empty').text()).toContain('暂无签署记录')
  })

  it('有签署记录时渲染签署项', async () => {
    state.signatures = [
      { id: 'sig-1', sign_role: 'buyer', sign_status: 'signed', verify_status: 'verified', sign_method: 'electronic', signed_at: '2024-01-01T10:00:00Z' },
    ]
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.findAll('.signature-item').length).toBeGreaterThan(0)
  })

  it('渲染合规说明卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('电子签名合规说明')
    expect(wrapper.text()).toContain('GM/T 0031-2014')
  })

  it('点击刷新状态调用 getContractSignStatus', async () => {
    const wrapper = mountView()
    await flushPromises()
    getStatusFn.mockClear()
    const refreshBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新状态'))
    await refreshBtn!.trigger('click')
    await flushPromises()
    expect(getStatusFn).toHaveBeenCalled()
  })

  it('getContractDetail 失败时不崩溃', async () => {
    getDetailFn.mockRejectedValueOnce(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })
})
