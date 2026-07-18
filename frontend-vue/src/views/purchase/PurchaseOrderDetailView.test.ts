import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NDataTable, NSpin, NModal,
  NInput, NSelect, NInputNumber, NDynamicInput, NPopconfirm,
} from 'naive-ui'
import PurchaseOrderDetailView from './PurchaseOrderDetailView.vue'

const { state, getFn, actionFn, updateFn, reviseFn, deleteFn, listMaterialsFn, pushFn, backFn, previewFn, generateFn } = vi.hoisted(() => ({
  state: {
    order: null as any,
    canWorkflow: true,
  },
  getFn: vi.fn(async () => ({ data: state.order })),
  actionFn: vi.fn(async () => ({ data: state.order })),
  updateFn: vi.fn(async () => ({ data: state.order })),
  reviseFn: vi.fn(async () => ({ data: state.order })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  listMaterialsFn: vi.fn(async () => ({ data: { items: [{ id: 'm1', code: 'M001', name: '物料A' }] } })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
  previewFn: vi.fn(async () => ({})),
  generateFn: vi.fn(async () => ({})),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'po-1' }, query: {} }),
}))

vi.mock('@/api/purchase', async () => {
  const { ORDER_STATUS } = await vi.importActual<typeof import('@/api/purchase')>('@/api/purchase')
  return {
    ORDER_STATUS,
    getOrder: (...args: any[]) => getFn(...args),
    orderAction: (...args: any[]) => actionFn(...args),
    updateOrder: (...args: any[]) => updateFn(...args),
    revisePurchaseOrder: (...args: any[]) => reviseFn(...args),
    deleteOrder: (...args: any[]) => deleteFn(...args),
    listMaterials: (...args: any[]) => listMaterialsFn(...args),
    previewPurchaseReport: (...args: any[]) => previewFn(...args),
    generatePurchaseReport: (...args: any[]) => generateFn(...args),
  }
})

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canWorkflowAction: () => state.canWorkflow,
    canEditCapability: () => true,
    canEdit: () => true,
    canApprove: () => false,
    roles: [],
    permissions: [],
    editRoute: () => null,
  }),
}))

vi.mock('@/composables/useEntityReport', async () => {
  const { ref } = await vi.importActual('vue')
  return {
    useEntityReport: () => ({
      showPreview: ref(false),
      previewHtml: ref(''),
      previewTitle: ref(''),
      previewFilename: ref(''),
      reportUrl: ref(''),
      pdfReportUrl: ref(''),
      generating: ref(false),
      onPreview: vi.fn(),
      onGenerate: vi.fn(),
      loadFromRecord: vi.fn(),
    }),
  }
})

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/ReviseAction.vue', () => ({
  default: {
    name: 'ReviseAction',
    props: ['loading'],
    emits: ['revise'],
    template: '<button class="revise-action-stub" @click="$emit(\'revise\', \'原因\')" />',
  },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', template: '<div class="trace-timeline-panel-stub" />' },
}))
vi.mock('@/components/ContractRelatedPanel.vue', () => ({
  default: { name: 'ContractRelatedPanel', template: '<div class="contract-related-panel-stub" />' },
}))
vi.mock('@/components/ApprovalHistoryPanel.vue', () => ({
  default: { name: 'ApprovalHistoryPanel', template: '<div class="approval-history-panel-stub" />' },
}))
vi.mock('@/components/ReportActions.vue', () => ({
  default: { name: 'ReportActions', template: '<div class="report-actions-stub" />' },
}))
vi.mock('@/components/ReportPreviewModal.vue', () => ({
  default: { name: 'ReportPreviewModal', props: ['show'], template: '<div class="report-preview-modal-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))

const stubs = {
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NDataTable.name]: { props: ['data', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NDynamicInput.name]: { props: ['value'], template: '<div class="n-dynamic-input"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(PurchaseOrderDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeOrder(overrides: Partial<any> = {}) {
  return {
    id: 'po-1',
    order_no: 'PO001',
    supplier_id: 's1',
    supplier: { id: 's1', code: 'S001', name: '供应商A' },
    total_amount: 100.50,
    correlation_id: 'corr-1',
    status: 'draft',
    remark: '备注',
    items: [
      { material_id: 'm1', material: { id: 'm1', code: 'M001', name: '物料A' }, quantity: 5, unit_price: 20, amount: 100 },
    ],
    created_at: '2024-01-01T10:00:00Z',
    ...overrides,
  }
}

describe('PurchaseOrderDetailView', () => {
  beforeEach(() => {
    state.order = makeOrder()
    state.canWorkflow = true
    getFn.mockClear()
    actionFn.mockClear()
    updateFn.mockClear()
    reviseFn.mockClear()
    deleteFn.mockClear()
    listMaterialsFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getOrder 加载详情', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('po-1')
  })

  it('渲染采购单号与状态标签', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('PO001')
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })

  it('渲染基本信息描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('供应商')
    expect(text).toContain('金额')
    expect(text).toContain('链路标识')
    expect(text).toContain('corr-1')
  })

  it('status=draft 时渲染编辑按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeTruthy()
  })

  it('status=draft 时渲染删除按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const delBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(delBtn).toBeTruthy()
  })

  it('status=draft 时渲染提交审批动作按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const submitBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('提交审批'))
    expect(submitBtn).toBeTruthy()
  })

  it('点击提交审批按钮调用 orderAction', async () => {
    const wrapper = mountView()
    await flushPromises()
    const submitBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('提交审批'))!
    await submitBtn.trigger('click')
    await flushPromises()
    expect(actionFn).toHaveBeenCalledWith('po-1', 'submit')
  })

  it('status=submitted 时渲染审批通过与驳回按钮', async () => {
    state.order = makeOrder({ status: 'submitted' })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('审批通过')
    expect(text).toContain('驳回')
  })

  it('status=approved 时渲染确认发货按钮', async () => {
    state.order = makeOrder({ status: 'approved' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('确认发货')
  })

  it('status=shipped 时渲染确认收货按钮', async () => {
    state.order = makeOrder({ status: 'shipped' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('确认收货')
  })

  it('点击全链路图谱按钮跳转 trace-graph', async () => {
    const wrapper = mountView()
    await flushPromises()
    const traceBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路图谱'))!
    await traceBtn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('canRevise=true 时渲染 ReviseAction 组件', async () => {
    state.order = makeOrder({ status: 'submitted' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(true)
  })

  it('getOrder 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('渲染订单明细表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('订单明细')
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('items 为空时显示 EmptyHint', async () => {
    state.order = makeOrder({ items: [] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无明细')
  })
})
