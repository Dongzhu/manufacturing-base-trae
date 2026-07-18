import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NModal, NForm, NFormItem, NInput, NInputNumber,
  NSelect, NDynamicInput, NTimeline, NTimelineItem, NDataTable, NPopconfirm,
} from 'naive-ui'
import BatchDetailView from './BatchDetailView.vue'

const { state, getFn, dashFn, listProjectsFn, listBatchesFn, splitFn, mergeFn, advanceFn, updateFn, deleteFn, pushFn, backFn } = vi.hoisted(() => ({
  state: {
    batch: null as any,
    kpi: { flow_progress: 30, purchase_orders: 1 } as any,
    projects: [{ id: 'p1', code: 'PRJ-001', name: '项目A' }],
    mergeCandidates: [] as any[],
  },
  getFn: vi.fn(async () => ({ data: state.batch })),
  dashFn: vi.fn(async () => ({ data: state.kpi })),
  listProjectsFn: vi.fn(async () => ({ data: { items: state.projects, total: state.projects.length } })),
  listBatchesFn: vi.fn(async () => ({ data: { items: state.mergeCandidates, total: state.mergeCandidates.length } })),
  splitFn: vi.fn(async () => ({ data: {} })),
  mergeFn: vi.fn(async () => ({ data: {} })),
  advanceFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'b1' }, query: {} }),
}))

vi.mock('@/api/project', () => ({
  getBatch: (...args: any[]) => getFn(...args),
  listBatches: (...args: any[]) => listBatchesFn(...args),
  listProjects: (...args: any[]) => listProjectsFn(...args),
  splitBatch: (...args: any[]) => splitFn(...args),
  mergeBatches: (...args: any[]) => mergeFn(...args),
  advanceBatchStage: (...args: any[]) => advanceFn(...args),
  updateBatch: (...args: any[]) => updateFn(...args),
  deleteBatch: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/api/dashboard', () => ({
  getDashboardSummary: (...args: any[]) => dashFn(...args),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINE_MAP: { standard: { name: '标准主线' } },
  STAGE_MAP: { procurement: { label: '采购' }, production: { label: '生产' } },
  STAGES_CHRONOLOGICAL: [{ key: 'procurement', label: '采购' }, { key: 'production', label: '生产' }],
  getFlowProgress: () => 50,
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({
    enterBatch: vi.fn(),
  }),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', template: '<div class="trace-timeline-panel-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description', 'compact'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NDynamicInput.name]: { props: ['value'], template: '<div class="n-dynamic-input"><slot :value="{ quantity: 1, lot_no: \'\' }" /></div>' },
  [NTimeline.name]: { template: '<div class="n-timeline"><slot /></div>' },
  [NTimelineItem.name]: { props: ['type'], template: '<div class="n-timeline-item"><slot /><slot name="footer" /></div>' },
  [NDataTable.name]: { props: ['data', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(BatchDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeBatch(overrides: Partial<any> = {}) {
  return {
    id: 'b1',
    lot_no: 'LOT-001',
    material_name: '物料A',
    quantity: 100,
    unit: 'pcs',
    flow_line_id: 'standard',
    current_stage: 'procurement',
    lifecycle: 'active',
    correlation_id: 'corr-batch-1',
    project_id: 'p1',
    project: { id: 'p1', name: '项目A' },
    children: [],
    lineage: [],
    ...overrides,
  }
}

describe('BatchDetailView', () => {
  beforeEach(() => {
    state.batch = makeBatch()
    state.kpi = { flow_progress: 30, purchase_orders: 1 }
    state.projects = [{ id: 'p1', code: 'PRJ-001', name: '项目A' }]
    state.mergeCandidates = []
    getFn.mockClear()
    dashFn.mockClear()
    listProjectsFn.mockClear()
    listBatchesFn.mockClear()
    splitFn.mockClear()
    mergeFn.mockClear()
    advanceFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getBatch、getDashboardSummary、listProjects、listBatches', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('b1')
    expect(dashFn).toHaveBeenCalled()
    expect(listProjectsFn).toHaveBeenCalled()
    expect(listBatchesFn).toHaveBeenCalled()
  })

  it('渲染批次号与物料名称', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('LOT-001')
    expect(text).toContain('物料A')
    expect(text).toContain('项目A')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('返回')
  })

  it('渲染批次详情描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('批次详情')
    expect(text).toContain('生命周期')
    expect(text).toContain('数量')
    expect(text).toContain('当前工序')
    expect(text).toContain('链路标识')
  })

  it('lifecycle=active 时渲染拆分、合并、推进、编辑、删除按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('拆分批次')
    expect(text).toContain('合并批次')
    expect(text).toContain('推进工序')
    expect(text).toContain('编辑')
    expect(text).toContain('删除')
  })

  it('lifecycle!=active 时不渲染拆分/合并/推进/编辑/删除按钮', async () => {
    state.batch = makeBatch({ lifecycle: 'closed' })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).not.toContain('拆分批次')
    expect(text).not.toContain('合并批次')
    expect(text).not.toContain('推进工序')
  })

  it('点击拆分批次按钮打开拆分弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('拆分批次'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击合并批次按钮打开合并弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('合并批次'))!
    await btn.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击推进工序按钮打开推进弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('推进工序'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击编辑按钮打开编辑弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击链路追溯按钮跳转 trace-graph', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('链路追溯'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-batch-1' } })
  })

  it('无子批次时显示 EmptyHint', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无子批次')
  })

  it('有子批次时渲染子批次表格', async () => {
    state.batch = makeBatch({ children: [{ id: 'b2', lot_no: 'LOT-002', quantity: 50, current_stage: 'procurement' }] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('getBatch 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })
})
