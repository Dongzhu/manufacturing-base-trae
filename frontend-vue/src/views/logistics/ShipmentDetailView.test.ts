import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NSpace, NInput, NSpin, NTag, NModal, NPopconfirm,
  NDescriptions, NDescriptionsItem, NTimeline, NTimelineItem,
} from 'naive-ui'
import ShipmentDetailView from './ShipmentDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: { id: 'sh-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { getShipmentFn, shipmentActionFn, confirmDeliveryFn, updateShipmentFn, reviseShipmentFn, deleteShipmentFn, previewShipmentReportFn, generateShipmentReportFn, shipmentState, permState } = vi.hoisted(() => ({
  getShipmentFn: vi.fn(async () => ({ data: null as any })),
  shipmentActionFn: vi.fn(async () => ({ data: null as any })),
  confirmDeliveryFn: vi.fn(async () => ({})),
  updateShipmentFn: vi.fn(async () => ({ data: null as any })),
  reviseShipmentFn: vi.fn(async () => ({ data: null as any })),
  deleteShipmentFn: vi.fn(async () => ({})),
  previewShipmentReportFn: vi.fn(async () => '<html>preview</html>'),
  generateShipmentReportFn: vi.fn(async () => ({ data: { report_url: '/r', file_id: 'f1' } })),
  shipmentState: { shipmentValue: null as any },
  permState: { canWorkflow: true },
}))

vi.mock('@/api/logistics', () => ({
  getShipment: (...args: any[]) => getShipmentFn(...args),
  shipmentAction: (...args: any[]) => shipmentActionFn(...args),
  confirmDelivery: (...args: any[]) => confirmDeliveryFn(...args),
  updateShipment: (...args: any[]) => updateShipmentFn(...args),
  reviseShipment: (...args: any[]) => reviseShipmentFn(...args),
  deleteShipment: (...args: any[]) => deleteShipmentFn(...args),
  previewShipmentReport: (...args: any[]) => previewShipmentReportFn(...args),
  generateShipmentReport: (...args: any[]) => generateShipmentReportFn(...args),
  SHIPMENT_STATUS: { created: '已创建', shipped: '已发货', in_transit: '运输中', delivered: '已送达', closed: '已关闭' },
  SHIPMENT_TRACK_DESC: { created: '已创建', shipped: '已发货' },
  SHIPMENT_STATUS_TYPE: { created: 'default', shipped: 'info', in_transit: 'info', delivered: 'success' },
  SHIPMENT_ACTION_LABELS: { shipped: '标记为已发货', in_transit: '标记为运输中' },
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canWorkflowAction: (...args: any[]) => permState.canWorkflow,
    canEdit: vi.fn(() => true),
    canEditCapability: vi.fn(() => true),
    canApprove: vi.fn(() => true),
    editRoute: vi.fn(),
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
      onPreview: vi.fn(async () => {}),
      onGenerate: vi.fn(async () => {}),
      loadFromRecord: vi.fn(),
    }),
  }
})

vi.mock('@/components/ReportActions.vue', () => ({
  default: { name: 'ReportActions', template: '<div class="report-actions-stub" />' },
}))
vi.mock('@/components/ReportPreviewModal.vue', () => ({
  default: { name: 'ReportPreviewModal', props: ['show', 'html', 'title', 'filename'], template: '<div v-if="show" class="report-preview-modal-stub" />' },
}))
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
    template: '<button class="revise-action-stub" @click="$emit(\'revise\', \'测试原因\')">退回修正</button>',
  },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', props: ['correlationId', 'highlightEntityId', 'reloadToken', 'title'], template: '<div class="trace-timeline-panel-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'disabled', 'quaternary'], template: '<button class="n-button" :disabled="disabled" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NTimeline.name]: { template: '<div class="n-timeline"><slot /></div>' },
  [NTimelineItem.name]: { props: ['title', 'time'], template: '<div class="n-timeline-item"><h4>{{ title }}</h4><span>{{ time }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ShipmentDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeShipment(overrides: Partial<any> = {}) {
  return {
    id: 'sh-1',
    shipment_no: 'SH001',
    status: 'created',
    sales_order: { order_no: 'SO001', customer: { name: '客户A' } },
    carrier: '顺丰',
    tracking_no: 'SF123',
    shipping_date: '2024-01-01T10:00:00Z',
    estimated_arrival: '2024-01-03T10:00:00Z',
    actual_arrival: null,
    created_at: '2024-01-01T09:00:00Z',
    correlation_id: 'corr-1',
    tracks: [
      { status: 'created', location: '仓库', description: '已创建', tracked_at: '2024-01-01T10:00:00Z' },
    ],
    ...overrides,
  }
}

describe('ShipmentDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getShipmentFn.mockClear()
    shipmentActionFn.mockClear()
    confirmDeliveryFn.mockClear()
    updateShipmentFn.mockClear()
    reviseShipmentFn.mockClear()
    deleteShipmentFn.mockClear()
    permState.canWorkflow = true
    shipmentState.shipmentValue = makeShipment()
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    mockRoute.params = { id: 'sh-1' }
  })

  it('加载中显示 NSpin', async () => {
    getShipmentFn.mockImplementationOnce(() => new Promise(() => {})) // 永不 resolve
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载完成后渲染发货单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('SH001')
  })

  it('渲染基本信息描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('发货单号')
    expect(text).toContain('状态')
    expect(text).toContain('关联销售订单')
    expect(text).toContain('客户')
    expect(text).toContain('承运商')
    expect(text).toContain('运单号')
  })

  it('渲染物流轨迹时间轴', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('物流轨迹')
    expect(wrapper.findAll('.n-timeline-item').length).toBeGreaterThan(0)
  })

  it('无轨迹时显示空提示', async () => {
    shipmentState.shipmentValue = makeShipment({ tracks: [] })
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('暂无轨迹记录')
  })

  it('status=created 时显示编辑与删除按钮', async () => {
    shipmentState.shipmentValue = makeShipment({ status: 'created' })
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('编辑')
    expect(text).toContain('删除')
  })

  it('status=in_transit 时显示客户签收区域', async () => {
    shipmentState.shipmentValue = makeShipment({ status: 'in_transit' })
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('客户签收')
    expect(wrapper.text()).toContain('确认签收')
  })

  it('status=shipped 时显示退回修正按钮', async () => {
    shipmentState.shipmentValue = makeShipment({ status: 'shipped' })
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(true)
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击全链路追溯按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const traceBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路追溯'))
    await traceBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('点击编辑打开编辑 Modal', async () => {
    shipmentState.shipmentValue = makeShipment({ status: 'created' })
    getShipmentFn.mockResolvedValue({ data: shipmentState.shipmentValue })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    await editBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('shipment 为空时显示加载失败提示', async () => {
    getShipmentFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('发货单不存在或加载失败')
  })
})
