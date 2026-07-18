import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NDescriptions, NDescriptionsItem, NInput, NModal, NPopconfirm, NSpin, NSpace, NTag,
} from 'naive-ui'
import DeliveryReceiptDetailView from './DeliveryReceiptDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: { id: 'dr-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { getDeliveryReceiptFn, voidDeliveryReceiptFn, receiptState } = vi.hoisted(() => ({
  getDeliveryReceiptFn: vi.fn(async () => null as any),
  voidDeliveryReceiptFn: vi.fn(async () => null as any),
  receiptState: { receiptValue: null as any },
}))

vi.mock('@/api/logistics', () => ({
  getDeliveryReceipt: (...args: any[]) => getDeliveryReceiptFn(...args),
  voidDeliveryReceipt: (...args: any[]) => voidDeliveryReceiptFn(...args),
  DELIVERY_RECEIPT_STATUS: { pending: '待签收', signed: '已签收', exception: '异常签收', voided: '已作废' },
  DELIVERY_SIGN_METHOD: { manual: '手工签收', seal: '盖章签收' },
  CARGO_CONDITION: { intact: '完好', damaged: '破损' },
}))

vi.mock('@/components/ScopeLink.vue', () => ({
  default: { name: 'ScopeLink', props: ['projectId', 'batchId'], template: '<span class="scope-link-stub" />' },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', props: ['correlationId', 'highlightEntityId', 'reloadToken', 'title'], template: '<div class="trace-timeline-panel-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'disabled', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(DeliveryReceiptDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeReceipt(overrides: Partial<any> = {}) {
  return {
    id: 'dr-1',
    receipt_no: 'DR001',
    shipment_id: 'sh-1',
    shipment: { shipment_no: 'SH001', sales_order: { customer: { name: '客户A' } } },
    customer: { name: '客户A' },
    status: 'signed',
    signer_name: '张三',
    signer_phone: '13800000000',
    signer_role: '收货人',
    sign_method: 'manual',
    signed_at: '2024-01-02T10:00:00Z',
    received_quantity: 10,
    exception_quantity: 0,
    package_count: 2,
    cargo_condition: 'intact',
    sign_location: '北京',
    proof_url: 'http://example.com/proof.pdf',
    attachment_url: '',
    exception_reason: '',
    remark: '测试备注',
    correlation_id: 'corr-1',
    project_id: 'p1',
    batch_id: 'b1',
    ...overrides,
  }
}

describe('DeliveryReceiptDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getDeliveryReceiptFn.mockClear()
    voidDeliveryReceiptFn.mockClear()
    receiptState.receiptValue = makeReceipt()
    getDeliveryReceiptFn.mockResolvedValue(receiptState.receiptValue)
    mockRoute.params = { id: 'dr-1' }
  })

  it('加载中显示 NSpin', async () => {
    getDeliveryReceiptFn.mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载完成后渲染回单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('DR001')
  })

  it('渲染签收信息字段', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('签收信息')
    expect(text).toContain('发货单号')
    expect(text).toContain('客户')
    expect(text).toContain('签收人')
    expect(text).toContain('联系电话')
    expect(text).toContain('签收身份')
    expect(text).toContain('签收方式')
    expect(text).toContain('签收时间')
  })

  it('渲染货物字段（实收数量、异常数量、包装件数、货物状态）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('实收数量')
    expect(text).toContain('异常数量')
    expect(text).toContain('包装件数')
    expect(text).toContain('货物状态')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击查看发货单按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('查看发货单'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-detail', params: { id: 'sh-1' } })
  })

  it('点击全链路追溯按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路追溯'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('status !== voided 时显示作废按钮', async () => {
    receiptState.receiptValue = makeReceipt({ status: 'signed' })
    getDeliveryReceiptFn.mockResolvedValue(receiptState.receiptValue)
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('作废回单'))
    expect(btn).toBeTruthy()
  })

  it('status=voided 时不显示作废按钮', async () => {
    receiptState.receiptValue = makeReceipt({ status: 'voided' })
    getDeliveryReceiptFn.mockResolvedValue(receiptState.receiptValue)
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('作废回单'))
    expect(btn).toBeFalsy()
  })

  it('receipt 为空时显示加载失败提示', async () => {
    getDeliveryReceiptFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('签收回单不存在或加载失败')
  })

  it('proof_url 存在时渲染凭证链接', async () => {
    receiptState.receiptValue = makeReceipt({ proof_url: 'http://example.com/proof.pdf' })
    getDeliveryReceiptFn.mockResolvedValue(receiptState.receiptValue)
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('a[href="http://example.com/proof.pdf"]').exists()).toBe(true)
  })
})
