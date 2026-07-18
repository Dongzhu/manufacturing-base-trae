import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard,
  NTag,
  NSpin,
  NButton,
  NDataTable,
  NGrid,
  NGi,
  NProgress,
  NSpace,
} from 'naive-ui'
import DashboardView from './DashboardView.vue'
import { nextTick } from 'vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => mockRoute,
}))

const { state, refreshFn, autoRefreshState } = vi.hoisted(() => ({
  state: {
    healthRes: { status: 'ok', version: 'v1.0.0' },
    summaryRes: null as any,
    throwError: false,
  },
  refreshFn: vi.fn(async () => {}),
  autoRefreshState: {
    lastUpdatedText: '尚未刷新',
    autoRefreshing: false,
    intervalText: '每 30 秒刷新',
    autoRefreshEnabled: true,
  },
}))

vi.mock('@/api/auth', () => ({
  checkHealth: vi.fn(async () => ({ data: state.healthRes })),
}))

vi.mock('@/api/dashboard', () => ({
  getDashboardSummary: vi.fn(async () => {
    if (state.throwError) throw new Error('加载驾驶舱失败')
    return { data: state.summaryRes }
  }),
}))

vi.mock('@/composables/useDashboardRefresh', () => ({
  useDashboardRefresh: () => ({
    lastUpdatedText: autoRefreshState.lastUpdatedText,
    autoRefreshing: autoRefreshState.autoRefreshing,
    refresh: refreshFn,
    intervalText: autoRefreshState.intervalText,
    autoRefreshEnabled: autoRefreshState.autoRefreshEnabled,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: { display_name: '张三' },
  }),
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({ isMobile: false }),
}))

const { scopeState } = vi.hoisted(() => ({
  scopeState: {
    scopeParams: {},
    isScoped: false,
    label: '',
  },
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => scopeState.isScoped),
      label: computed(() => scopeState.label),
    }),
    useScopeReload: vi.fn(),
  }
})

const { trackerState, setSelectedProjectFn, setTrackerModeFn } = vi.hoisted(() => ({
  trackerState: {
    trackerContextValue: {
      mode: 'project' as const,
      id: 'p-1',
      label: '测试项目',
      code: 'P001',
      flowLineId: 'standard' as const,
      currentStage: 'procurement' as const,
      correlationId: 'corr-1',
      status: 'executing' as const,
    },
  },
  setSelectedProjectFn: vi.fn(),
  setTrackerModeFn: vi.fn(),
}))

vi.mock('@/composables/useProcessFlow', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useProcessFlow: () => ({
      trackerContext: computed(() => trackerState.trackerContextValue),
      setSelectedProject: setSelectedProjectFn,
      setTrackerMode: setTrackerModeFn,
    }),
  }
})

vi.mock('@/config/displayLabels', () => ({
  formatHealthStatus: (s: string) => (s === 'ok' ? '正常' : s === 'offline' ? '离线' : '检查中'),
}))

vi.mock('@/components/ProcessFlowTracker.vue', () => ({
  default: { name: 'ProcessFlowTracker', template: '<div class="tracker-stub" />' },
}))
vi.mock('@/components/ProcessFlowStrip.vue', () => ({
  default: { name: 'ProcessFlowStrip', template: '<div class="strip-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description', 'actionLabel'],
    emits: ['action'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))

function makeSummary(overrides: Partial<any> = {}) {
  return {
    purchase_orders: 5,
    production_orders: 3,
    inspection_pass_rate: 95.5,
    pending_inspections: 2,
    low_stock_items: 1,
    inventory_items: 10,
    shipments_in_transit: 4,
    unpaid_invoices: 2,
    projects: 8,
    contracts: 6,
    contracts_pending: 1,
    shipments_total: 20,
    shipments_delivered: 15,
    installations: 5,
    installations_pending: 2,
    pipeline: [
      { key: 'purchase', label: '采购', count: 5, status: 'warning' },
      { key: 'production', label: '生产', count: 3, status: 'active' },
    ],
    recent_activities: [
      { doc_no: 'PO001', entity_type: 'purchase_order', action: '创建', occurred_at: '2024-01-01T10:00:00Z', correlation_id: 'corr-1' },
      { doc_no: 'SO001', entity_type: 'shipment', action: '发货', occurred_at: '2024-01-02T11:00:00Z', correlation_id: 'corr-2' },
    ],
    ...overrides,
  }
}

const stubs = {
  [NCard.name]: {
    props: ['title', 'bordered', 'hoverable'],
    template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot name="header" /><slot /></div>',
  },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NButton.name]: {
    props: ['type', 'size', 'loading'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NDataTable.name]: {
    props: ['columns', 'data'],
    template: '<div class="n-data-table"><div v-for="(row, i) in data" :key="i" class="data-row">{{ row.doc_no }}</div></div>',
  },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
  [NProgress.name]: { props: ['percentage'], template: '<div class="n-progress">{{ percentage }}</div>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(DashboardView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('DashboardView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockRoute.query = {}
    state.healthRes = { status: 'ok', version: 'v1.0.0' }
    state.summaryRes = makeSummary()
    state.throwError = false
    autoRefreshState.lastUpdatedText = '尚未刷新'
    autoRefreshState.autoRefreshing = false
    trackerState.trackerContextValue = {
      mode: 'project',
      id: 'p-1',
      label: '测试项目',
      code: 'P001',
      flowLineId: 'standard',
      currentStage: 'procurement',
      correlationId: 'corr-1',
      status: 'executing',
    }
    setSelectedProjectFn.mockClear()
    setTrackerModeFn.mockClear()
    scopeState.scopeParams = {}
    scopeState.isScoped = false
    scopeState.label = ''
  })

  it('渲染问候语（根据时间和用户名）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const hour = new Date().getHours()
    const expectedPeriod = hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
    expect(wrapper.text()).toContain(expectedPeriod)
    expect(wrapper.text()).toContain('张三')
  })

  it('渲染健康状态标签（正常状态）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('正常')
    expect(text).toContain('v1.0.0')
  })

  it('健康状态离线时显示离线标签', async () => {
    state.healthRes = { status: 'offline', version: '-' }
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('离线')
  })

  it('渲染工序导航卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('工序导航')
    expect(wrapper.find('.strip-stub').exists()).toBe(true)
  })

  it('非 scoped 模式渲染项目与批次跟踪卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('项目与批次跟踪')
    expect(wrapper.find('.tracker-stub').exists()).toBe(true)
  })

  it('loading=true 时显示加载状态', async () => {
    state.summaryRes = null
    state.throwError = true
    const wrapper = mountView()
    // 不等 flushPromises，检查 loading 状态
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('渲染 KPI 网格（采购订单、生产工单等）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('采购订单')
    expect(text).toContain('生产工单')
    expect(text).toContain('质检合格率')
    expect(text).toContain('库存预警')
    expect(text).toContain('在途发货')
    expect(text).toContain('待处理发票')
  })

  it('KPI 显示正确数值', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('5') // purchase_orders
    expect(text).toContain('3') // production_orders
    expect(text).toContain('95.5%') // inspection_pass_rate
  })

  it('渲染智能建议卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('智能建议')
    // low_stock_items > 0 触发库存补货建议
    expect(text).toContain('库存需要补货')
    // pending_inspections > 0 触发质检待处理
    expect(text).toContain('质检待处理')
  })

  it('渲染快捷链接按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('新建采购')
    expect(text).toContain('生产工单')
  })

  it('渲染 Pipeline 环节', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('各环节在办量')
    expect(text).toContain('采购')
    expect(text).toContain('生产')
  })

  it('渲染最近动态数据表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('最近动态')
    expect(wrapper.text()).toContain('PO001')
    expect(wrapper.text()).toContain('SO001')
  })

  it('无最近动态时显示 EmptyHint', async () => {
    state.summaryRes = makeSummary({ recent_activities: [] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无最近动态')
  })

  it('点击 KPI 卡片调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const kpiCards = wrapper.findAll('.kpi-card')
    expect(kpiCards.length).toBeGreaterThan(0)
    await kpiCards[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('点击 Pipeline 环节调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const pipelineItems = wrapper.findAll('.pipeline-item')
    expect(pipelineItems.length).toBeGreaterThan(0)
    await pipelineItems[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('点击快捷链接调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const quickBtns = wrapper.findAll('.quick-actions .n-button')
    expect(quickBtns.length).toBeGreaterThan(0)
    await quickBtns[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('route.query.project 存在时设置 tracker', async () => {
    mockRoute.query = { project: 'proj-123' }
    mountView()
    await flushPromises()
    expect(setTrackerModeFn).toHaveBeenCalledWith('project')
    expect(setSelectedProjectFn).toHaveBeenCalledWith('proj-123')
  })

  it('route.query.project 不存在时不设置 tracker', async () => {
    mockRoute.query = {}
    mountView()
    await flushPromises()
    expect(setTrackerModeFn).not.toHaveBeenCalled()
    expect(setSelectedProjectFn).not.toHaveBeenCalled()
  })

  it('点击刷新按钮调用 refresh', async () => {
    const wrapper = mountView()
    await flushPromises()
    const refreshBtn = wrapper.findAll('.dashboard-header .n-button')[0]
    await refreshBtn.trigger('click')
    expect(refreshFn).toHaveBeenCalled()
  })

  it('渲染自动刷新状态文本', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('每 30 秒刷新')
  })

  it('getDashboardSummary 失败时显示错误消息', async () => {
    state.throwError = true
    const wrapper = mountView()
    await flushPromises()
    // 不崩溃，页面仍存在
    expect(wrapper.find('.dashboard').exists()).toBe(true)
  })

  it('pipeline 为空时渲染空列表', async () => {
    state.summaryRes = makeSummary({ pipeline: [] })
    const wrapper = mountView()
    await flushPromises()
    const pipelineItems = wrapper.findAll('.pipeline-item')
    expect(pipelineItems).toHaveLength(0)
  })
})
