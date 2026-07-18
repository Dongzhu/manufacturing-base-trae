import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NTag, NDataTable, NProgress, NPopconfirm, NSpin,
} from 'naive-ui'
import ProjectDetailView from './ProjectDetailView.vue'

const { state, getFn, dashFn, deleteFn, pushFn, backFn, enterProjectFn } = vi.hoisted(() => ({
  state: {
    project: null as any,
    kpi: { flow_progress: 50, purchase_orders: 3, production_orders: 2 } as any,
  },
  getFn: vi.fn(async () => ({ data: state.project })),
  dashFn: vi.fn(async () => ({ data: state.kpi })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
  enterProjectFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'p1' }, query: {} }),
}))

vi.mock('@/api/project', () => ({
  getProject: (...args: any[]) => getFn(...args),
  deleteProject: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/api/dashboard', () => ({
  getDashboardSummary: (...args: any[]) => dashFn(...args),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINE_MAP: { standard: { name: '标准主线' } },
  STAGE_MAP: { procurement: { label: '采购' } },
}))

vi.mock('@/config/displayLabels', () => ({
  formatLinkCode: (id: string) => id ? id.slice(-8) : '',
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({
    enterProject: enterProjectFn,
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
    props: ['title', 'description', 'actionLabel', 'compact'],
    emits: ['action'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))

const stubs = {
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NDataTable.name]: { props: ['data', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NProgress.name]: { props: ['percentage'], template: '<div class="n-progress">{{ percentage }}%</div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(ProjectDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeProject(overrides: Partial<any> = {}) {
  return {
    id: 'p1',
    code: 'PRJ-001',
    name: '项目A',
    customer: '客户A',
    flow_line_id: 'standard',
    current_stage: 'procurement',
    status: 'executing',
    root_correlation_id: 'corr-root-1',
    batches: [
      { id: 'b1', lot_no: 'LOT-001', material_name: '物料A', quantity: 100, flow_line_id: 'standard', current_stage: 'procurement', lifecycle: 'active' },
    ],
    ...overrides,
  }
}

describe('ProjectDetailView', () => {
  beforeEach(() => {
    state.project = makeProject()
    state.kpi = { flow_progress: 50, purchase_orders: 3, production_orders: 2 }
    getFn.mockClear()
    dashFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
    enterProjectFn.mockClear()
  })

  it('挂载时调用 getProject 与 getDashboardSummary', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('p1')
    expect(dashFn).toHaveBeenCalled()
  })

  it('渲染项目名称与编号', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('项目A')
    expect(text).toContain('PRJ-001')
    expect(text).toContain('客户A')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('返回')
  })

  it('渲染项目概览描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('项目概览')
    expect(text).toContain('默认主线')
    expect(text).toContain('汇总工序')
    expect(text).toContain('活跃批次数')
  })

  it('渲染 KPI 数据', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('关联采购单')
    expect(text).toContain('关联生产工单')
  })

  it('渲染进入全链路工作台按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('进入全链路工作台'))
    expect(btn).toBeTruthy()
  })

  it('点击进入全链路工作台按钮调用 enterProject 并跳转', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('进入全链路工作台'))!
    await btn.trigger('click')
    expect(enterProjectFn).toHaveBeenCalledWith(state.project)
    expect(pushFn).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('点击全链路追溯按钮跳转 trace-graph', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路追溯'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-root-1' } })
  })

  it('点击编辑按钮跳转编辑页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'project-edit', params: { id: 'p1' } })
  })

  it('点击新建批次按钮跳转创建页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建批次'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'batch-create', query: { project_id: 'p1' } })
  })

  it('有批次时渲染批次表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('货物批次')
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('无批次时显示 EmptyHint', async () => {
    state.project = makeProject({ batches: [] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无批次')
  })

  it('getProject 返回空数据时显示加载失败提示', async () => {
    getFn.mockResolvedValueOnce({ data: null })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('项目不存在或加载失败')
  })
})
