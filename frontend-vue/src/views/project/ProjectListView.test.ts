import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NSpace, NTag, NPopconfirm, NDrawer, NDrawerContent, NTooltip,
} from 'naive-ui'
import { nextTick } from 'vue'
import ProjectListView from './ProjectListView.vue'

const { state, listFn, deleteFn, pushFn, enterProjectFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    total: 0,
    hasSelection: false,
    selectedCount: 0,
    isScoped: false,
    scopeLabel: '',
    currentProjectId: '',
    currentBatchId: '',
  },
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  enterProjectFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
  useRoute: () => ({ params: {}, query: {} }),
}))

vi.mock('@/api/project', () => ({
  listProjects: (...args: any[]) => listFn(...args),
  deleteProject: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINE_MAP: { standard: { name: '标准主线' } },
  STAGE_MAP: { procurement: { label: '采购' } },
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => state.isScoped),
      label: computed(() => state.scopeLabel),
    }),
  }
})

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({
    project_id: state.currentProjectId,
    batch_id: state.currentBatchId,
    enterProject: enterProjectFn,
    enterBatch: vi.fn(),
  }),
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(state.loading),
      data: ref(state.data),
      total: ref(state.total),
      page: ref(1),
      pageSize: ref(50),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      load: vi.fn(async () => { await listFn() }),
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      clearSelection: vi.fn(),
      batchDelete: vi.fn(async () => true),
    }),
  }
})

vi.mock('@/components/ImportExportToolbar.vue', () => ({
  default: { name: 'ImportExportToolbar', template: '<div class="import-export-toolbar-stub" />' },
}))
vi.mock('@/components/ProjectScopeTreeSelect.vue', () => ({
  default: { name: 'ProjectScopeTreeSelect', template: '<div class="project-scope-tree-select-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description', 'actionLabel'],
    emits: ['action'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: { props: ['data', 'loading', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NDrawer.name]: {
    props: ['show'],
    template: '<div v-if="show" class="n-drawer"><slot /></div>',
  },
  [NDrawerContent.name]: {
    props: ['title', 'closable'],
    template: '<div class="n-drawer-content"><slot name="header" /><slot /></div>',
  },
  [NTooltip.name]: {
    props: ['placement'],
    template: '<div class="n-tooltip"><slot name="trigger" /><slot /></div>',
  },
}

function mountView() {
  return mountWithPlugins(ProjectListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProjectListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    state.scopeLabel = ''
    state.currentProjectId = ''
    state.currentBatchId = ''
    listFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    enterProjectFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('项目管理')
    expect(wrapper.text()).toContain('项目为业务容器')
  })

  it('isScoped=true 时渲染工作上下文副标题', () => {
    state.isScoped = true
    state.scopeLabel = '项目A'
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前隔离视图：项目A')
    expect(wrapper.text()).toContain('进入全链路')
  })

  it('渲染新建项目按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建项目'))
    expect(btn).toBeTruthy()
  })

  it('点击新建项目按钮跳转创建页', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建项目'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'project-create' })
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无项目')
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 'p1', code: 'PRJ-001', name: '项目A', customer: '客户A', flow_line_id: 'standard', current_stage: 'procurement', status: 'planning' }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.data = [{ id: 'p1', code: 'PRJ-001', name: '项目A', customer: '客户A', status: 'planning' }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })

  it('渲染项目导航触发按钮（缩略模式）', () => {
    const wrapper = mountView()
    const trigger = wrapper.find('[data-testid="project-nav-trigger"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.text()).toContain('项目导航')
  })

  it('默认不直接渲染项目导航树内容（缩略模式）', () => {
    const wrapper = mountView()
    // ProjectScopeTreeSelect 仅在 drawer 内部按需显示
    expect(wrapper.find('.project-scope-tree-select-stub').exists()).toBe(false)
  })

  it('点击项目导航按钮打开抽屉', async () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-drawer').exists()).toBe(false)
    const trigger = wrapper.find('[data-testid="project-nav-trigger"]')
    await trigger.trigger('click')
    await nextTick()
    expect(wrapper.find('.n-drawer').exists()).toBe(true)
    expect(wrapper.find('.project-scope-tree-select-stub').exists()).toBe(true)
    // 抽屉标题含"项目导航"
    expect(wrapper.find('.project-nav-drawer__title').exists()).toBe(true)
  })

  it('渲染 ImportExportToolbar', () => {
    const wrapper = mountView()
    expect(wrapper.findAll('.import-export-toolbar-stub').length).toBeGreaterThanOrEqual(1)
  })

  it('挂载时调用 listProjects 加载数据', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('默认不显示 hover 浮窗', () => {
    state.data = [
      { id: 'p1', code: 'PRJ-001', name: '项目A', customer: '客户A', flow_line_id: 'standard', current_stage: 'procurement', status: 'planning' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.project-hover-card').exists()).toBe(false)
  })

  it('行 hover 显示完整项目信息浮窗', async () => {
    state.data = [
      {
        id: 'p1', code: 'PRJ-001', name: '北京电力调度中心SCADA升级',
        customer: '国家电网', customer_name: '国家电网',
        flow_line_id: 'standard', current_stage: 'procurement', status: 'executing',
        updated_at: '2026-07-09T10:30:00Z', remark: '项目关键',
      },
    ]
    const wrapper = mountView()
    const vm = wrapper.findComponent(ProjectListView).vm as any
    const row = state.data[0]
    // 模拟 onMouseenter 触发
    vm.setHoveredRow(row, { clientX: 200, clientY: 240 } as MouseEvent)
    await nextTick()
    const card = wrapper.find('.project-hover-card')
    expect(card.exists()).toBe(true)
    expect(card.text()).toContain('PRJ-001')
    expect(card.text()).toContain('北京电力调度中心SCADA升级')
    expect(card.text()).toContain('国家电网')
    expect(card.text()).toContain('执行中')
    expect(card.text()).toContain('项目关键')
  })

  it('rowProps 返回正确的 mouseenter/mouseleave 处理函数', () => {
    const wrapper = mountView()
    const vm = wrapper.findComponent(ProjectListView).vm as any
    const row = { id: 'p1', code: 'PRJ-001', name: '项目A' } as any
    const props = vm.rowProps(row)
    expect(typeof props.onMouseenter).toBe('function')
    expect(typeof props.onMouseleave).toBe('function')
  })

  it('clearHoveredRow 在延时后清空 hoveredRow', async () => {
    state.data = [{ id: 'p1', code: 'PRJ-001', name: '项目A' }]
    const wrapper = mountView()
    const vm = wrapper.findComponent(ProjectListView).vm as any
    vm.setHoveredRow(state.data[0], { clientX: 100, clientY: 100 } as MouseEvent)
    await nextTick()
    expect(wrapper.find('.project-hover-card').exists()).toBe(true)
    vm.clearHoveredRow()
    await new Promise((r) => setTimeout(r, 160))
    await nextTick()
    expect(wrapper.find('.project-hover-card').exists()).toBe(false)
  })

  it('openNavDrawer 触发 navDrawerVisible = true', async () => {
    const wrapper = mountView()
    const vm = wrapper.findComponent(ProjectListView).vm as any
    expect(vm.navDrawerVisible).toBe(false)
    vm.openNavDrawer()
    await nextTick()
    expect(vm.navDrawerVisible).toBe(true)
  })
})
