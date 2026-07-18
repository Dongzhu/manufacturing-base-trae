import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NSpin,
  NModal, NForm, NFormItem, NInputNumber, NInput, NPopconfirm,
} from 'naive-ui'
import OutboundDetailView from './OutboundDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: { id: 'o-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { getOutboundOrderFn, updateOutboundOrderFn, deleteOutboundOrderFn, confirmOutboundOrderFn, reviseOutboundOrderFn, listWarehousesFn, listMaterialsFn, orderState } = vi.hoisted(() => ({
  getOutboundOrderFn: vi.fn(async () => ({ data: null as any })),
  updateOutboundOrderFn: vi.fn(async () => ({ data: null as any })),
  deleteOutboundOrderFn: vi.fn(async () => ({})),
  confirmOutboundOrderFn: vi.fn(async () => ({ data: null as any })),
  reviseOutboundOrderFn: vi.fn(async () => ({ data: null as any })),
  listWarehousesFn: vi.fn(async () => ({ data: [{ id: 'w1', name: '仓库A' }] })),
  listMaterialsFn: vi.fn(async () => ({ data: { items: [{ id: 'm1', name: '物料A' }] } })),
  orderState: { orderValue: null as any },
}))

vi.mock('@/api/warehouse', () => ({
  getOutboundOrder: (...args: any[]) => getOutboundOrderFn(...args),
  updateOutboundOrder: (...args: any[]) => updateOutboundOrderFn(...args),
  deleteOutboundOrder: (...args: any[]) => deleteOutboundOrderFn(...args),
  confirmOutboundOrder: (...args: any[]) => confirmOutboundOrderFn(...args),
  reviseOutboundOrder: (...args: any[]) => reviseOutboundOrderFn(...args),
  listWarehouses: (...args: any[]) => listWarehousesFn(...args),
  OUTBOUND_STATUS: { draft: '草稿', confirmed: '已确认', shipped: '已发货' },
}))

vi.mock('@/api/purchase', () => ({
  listMaterials: (...args: any[]) => listMaterialsFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/config/displayLabels', () => ({
  formatLinkCode: (id: string) => id ? id.slice(0, 8) : '-',
}))

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', props: ['correlationId', 'projectId', 'batchId'], template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', props: ['correlationId', 'highlightEntityId', 'reloadToken'], template: '<div class="trace-timeline-panel-stub" />' },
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

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'disabled', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(OutboundDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeOrder(overrides: Partial<any> = {}) {
  return {
    id: 'o-1',
    doc_no: 'OUT001',
    material_id: 'm1',
    material_name: '物料A',
    warehouse_id: 'w1',
    lot_no: 'LOT001',
    quantity: 10,
    status: 'draft',
    remark: '测试备注',
    correlation_id: 'corr-1',
    project_id: 'p1',
    batch_id: 'b1',
    created_at: '2024-01-01T10:00:00Z',
    shipment_id: 'sh-1',
    ...overrides,
  }
}

describe('OutboundDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getOutboundOrderFn.mockClear()
    updateOutboundOrderFn.mockClear()
    deleteOutboundOrderFn.mockClear()
    confirmOutboundOrderFn.mockClear()
    reviseOutboundOrderFn.mockClear()
    listWarehousesFn.mockClear()
    listMaterialsFn.mockClear()
    orderState.orderValue = makeOrder()
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    mockRoute.params = { id: 'o-1' }
  })

  it('加载中显示 NSpin', async () => {
    getOutboundOrderFn.mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载完成后渲染出库单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('OUT001')
  })

  it('渲染出库信息字段', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('出库信息')
    expect(text).toContain('出库单号')
    expect(text).toContain('状态')
    expect(text).toContain('物料')
    expect(text).toContain('仓库')
    expect(text).toContain('批次号')
    expect(text).toContain('数量')
  })

  it('status=draft 时显示编辑、确认出库、删除按钮', async () => {
    orderState.orderValue = makeOrder({ status: 'draft' })
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('编辑')
    expect(text).toContain('确认出库')
    expect(text).toContain('删除')
  })

  it('status=confirmed 时显示退回修正按钮', async () => {
    orderState.orderValue = makeOrder({ status: 'confirmed' })
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(true)
  })

  it('status=draft 时不显示退回修正按钮', async () => {
    orderState.orderValue = makeOrder({ status: 'draft' })
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(false)
  })

  it('点击返回按钮跳转列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'warehouse-outbound' })
  })

  it('点击全链路追溯按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路追溯'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('点击编辑打开编辑 Modal', async () => {
    orderState.orderValue = makeOrder({ status: 'draft' })
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    await editBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('shipment_id 存在时显示关联发货单按钮', async () => {
    orderState.orderValue = makeOrder({ shipment_id: 'sh-1' })
    getOutboundOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('关联发货单'))
    expect(btn).toBeTruthy()
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-detail', params: { id: 'sh-1' } })
  })

  it('order 为空时显示加载失败提示', async () => {
    getOutboundOrderFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('出库单不存在或加载失败')
  })
})
