import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin, NModal, NInputNumber,
} from 'naive-ui'
import { computed } from 'vue'
import InvoiceDetailView from './InvoiceDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { params: { id: 'inv-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const {
  getFn, sendFn, payFn, updateFn, deleteFn,
} = vi.hoisted(() => ({
  getFn: vi.fn(async () => ({ data: null })),
  sendFn: vi.fn(async () => ({ data: {} })),
  payFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/finance', () => ({
  getInvoice: (...args: any[]) => getFn(...args),
  sendInvoice: (...args: any[]) => sendFn(...args),
  recordPayment: (...args: any[]) => payFn(...args),
  updateInvoice: (...args: any[]) => updateFn(...args),
  deleteInvoice: (...args: any[]) => deleteFn(...args),
  INVOICE_STATUS: {
    draft: { label: '草稿', type: 'default' },
    sent: { label: '已发送', type: 'info' },
    paid: { label: '已付款', type: 'success' },
    overdue: { label: '逾期', type: 'warning' },
  },
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', props: ['correlationId'],
    template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/ContractRelatedPanel.vue', () => ({
  default: { name: 'ContractRelatedPanel', props: ['referenceType', 'referenceId', 'correlationId', 'stage'],
    template: '<div class="contract-related-panel-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', props: ['correlationId', 'highlightEntityId', 'reloadToken'],
    template: '<div class="trace-timeline-panel-stub" />' },
}))

const stubs = {
  [NDescriptions.name]: { props: ['column', 'bordered'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item">{{ label }}: <slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: {
    props: ['type', 'loading', 'quaternary'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NModal.name]: {
    props: ['show', 'title'],
    template: '<div v-if="show" class="n-modal"><div class="n-modal-title">{{ title }}</div><slot /></div>',
  },
  [NInputNumber.name]: {
    props: ['value', 'min'],
    emits: ['update:value'],
    template: '<input class="n-input-number" />',
  },
}

function mountView() {
  return mountWithPlugins(InvoiceDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeInvoice(overrides: Partial<any> = {}) {
  return {
    id: 'inv-1',
    invoice_no: 'INV001',
    invoice_type: 'vat',
    reference_type: 'project',
    reference_id: 'p-1',
    customer: { name: '客户A' },
    total_amount: 1000,
    tax_amount: 100,
    status: 'draft',
    issue_date: '2024-01-01',
    due_date: '2024-02-01',
    created_at: '2024-01-01T10:00:00Z',
    ...overrides,
  }
}

describe('InvoiceDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getFn.mockClear()
    sendFn.mockClear()
    payFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    getFn.mockResolvedValue({ data: makeInvoice() })
    // sendInvoice / updateInvoice 的返回值会被赋给 invoice.value，
    // 必须返回完整 invoice 对象，否则模板中 invoice.total_amount.toFixed(2) 会抛错
    sendFn.mockResolvedValue({ data: makeInvoice({ status: 'sent' }) })
    updateFn.mockResolvedValue({ data: makeInvoice() })
  })

  it('挂载时调用 getInvoice(route.params.id)', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('inv-1')
  })

  it('有数据时渲染发票号 INV001', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('INV001')
  })

  it('渲染"发票信息"区块', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('发票信息')
  })

  it('渲染发票字段（客户/金额/税额/开票日期/到期日）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('客户')
    expect(text).toContain('金额')
    expect(text).toContain('税额')
    expect(text).toContain('开票日期')
    expect(text).toContain('到期日')
  })

  it('status=draft 时显示"草稿"标签', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('草稿')
  })

  it('status=draft 时渲染"发送"按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('发送'))
    expect(btn).toBeTruthy()
  })

  it('status=draft 时渲染"编辑"按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    expect(btn).toBeTruthy()
  })

  it('status=draft 时渲染"删除"按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(btn).toBeTruthy()
  })

  it('status=sent 时渲染"登记收款"按钮（不显示发送/编辑）', async () => {
    getFn.mockResolvedValue({ data: makeInvoice({ status: 'sent' }) })
    const wrapper = mountView()
    await flushPromises()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('登记收款'))).toBe(true)
    expect(btns.some((b) => b.text().includes('发送'))).toBe(false)
    expect(btns.some((b) => b.text().includes('编辑'))).toBe(false)
  })

  it('点击"发送"按钮调用 sendInvoice', async () => {
    const wrapper = mountView()
    await flushPromises()
    const sendBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('发送'))!
    await sendBtn.trigger('click')
    await flushPromises()
    expect(sendFn).toHaveBeenCalledWith('inv-1')
  })

  it('点击"删除"按钮调用 deleteInvoice 并跳转', async () => {
    const wrapper = mountView()
    await flushPromises()
    const deleteBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))!
    await deleteBtn.trigger('click')
    await flushPromises()
    expect(deleteFn).toHaveBeenCalledWith('inv-1')
    expect(mockPush).toHaveBeenCalled()
  })

  it('点击"编辑"按钮打开编辑弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))!
    await editBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('有 correlation_id 时渲染全链路追溯按钮', async () => {
    getFn.mockResolvedValue({ data: makeInvoice({ correlation_id: 'corr-1' }) })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路追溯'))
    expect(btn).toBeTruthy()
  })

  it('getInvoice 抛错时不崩溃', async () => {
    getFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('点击"返回"按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })
})
