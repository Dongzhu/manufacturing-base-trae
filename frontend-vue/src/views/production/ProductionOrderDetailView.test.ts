import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NInputNumber, NInput, NModal, NSpin, NPopconfirm,
} from 'naive-ui'
import ProductionOrderDetailView from './ProductionOrderDetailView.vue'

const { state, getFn, actionFn, reportFn, updateFn, reviseFn, deleteFn, pushFn, backFn } = vi.hoisted(() => ({
  state: {
    order: null as any,
    throwError: false,
    canWorkflow: true,
  },
  getFn: vi.fn(async () => ({ data: state.order })),
  actionFn: vi.fn(async () => ({ data: state.order })),
  reportFn: vi.fn(async () => ({})),
  updateFn: vi.fn(async () => ({ data: state.order })),
  reviseFn: vi.fn(async () => ({ data: state.order })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'po-1' }, query: {} }),
}))

vi.mock('@/api/production', async () => {
  const { PRODUCTION_STATUS } = await vi.importActual<typeof import('@/api/production')>('@/api/production')
  return {
    PRODUCTION_STATUS,
    getProductionOrder: (...args: any[]) => getFn(...args),
    productionAction: (...args: any[]) => actionFn(...args),
    reportWork: (...args: any[]) => reportFn(...args),
    updateProductionOrder: (...args: any[]) => updateFn(...args),
    reviseProductionOrder: (...args: any[]) => reviseFn(...args),
    deleteProductionOrder: (...args: any[]) => deleteFn(...args),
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

const stubs = {
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="action" /><slot name="footer" /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(ProductionOrderDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeOrder(overrides: Partial<any> = {}) {
  return {
    id: 'po-1',
    order_no: 'PO001',
    product_id: 'p1',
    product: { id: 'p1', code: 'CP-001', name: '产品A' },
    bom_id: 'b1',
    correlation_id: 'corr-1',
    status: 'planned',
    planned_qty: 100,
    actual_qty: 0,
    remark: '备注内容',
    created_at: '2024-01-01T10:00:00Z',
    ...overrides,
  }
}

describe('ProductionOrderDetailView', () => {
  beforeEach(() => {
    state.order = makeOrder()
    state.throwError = false
    state.canWorkflow = true
    getFn.mockClear()
    actionFn.mockClear()
    reportFn.mockClear()
    updateFn.mockClear()
    reviseFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getProductionOrder 加载详情', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('po-1')
  })

  it('渲染工单号与状态标签', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('PO001')
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })

  it('渲染工单基本信息（产品、计划/实际、链路标识）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('工单信息')
    expect(text).toContain('产品')
    expect(text).toContain('计划/实际')
    expect(text).toContain('链路标识')
    expect(text).toContain('corr-1')
  })

  it('status=planned 时渲染编辑按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeTruthy()
  })

  it('status=planned 时渲染删除按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const delBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(delBtn).toBeTruthy()
  })

  it('status=planned 时渲染下达动作按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const releaseBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('下达'))
    expect(releaseBtn).toBeTruthy()
  })

  it('点击下达按钮调用 productionAction', async () => {
    const wrapper = mountView()
    await flushPromises()
    const releaseBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('下达'))!
    await releaseBtn.trigger('click')
    await flushPromises()
    expect(actionFn).toHaveBeenCalledWith('po-1', 'release')
  })

  it('status=in_progress 时渲染报工与暂停按钮', async () => {
    state.order = makeOrder({ status: 'in_progress' })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('报工')
    expect(text).toContain('送检')
    expect(text).toContain('暂停')
  })

  it('点击编辑按钮打开编辑弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑') && !b.classes().includes('n-button--loading'))!
    await editBtn.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击全链路图谱按钮跳转 trace-graph', async () => {
    const wrapper = mountView()
    await flushPromises()
    const traceBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路图谱'))!
    await traceBtn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('canRevise=true 时渲染 ReviseAction 组件', async () => {
    state.order = makeOrder({ status: 'released' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(true)
  })

  it('getProductionOrder 失败时显示错误消息但不崩溃', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })
})
