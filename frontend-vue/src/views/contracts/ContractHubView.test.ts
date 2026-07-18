import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NTag, NSpace, NSpin, NInput, NSelect,
  NTabs, NTabPane, NStatistic, NGrid, NGi,
} from 'naive-ui'
import ContractHubView from './ContractHubView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => mockRoute,
}))

const { state, listContractsFn, getSummaryFn, contractActionFn } = vi.hoisted(() => ({
  state: {
    items: [] as any[],
    total: 0,
    summary: null as any,
    throwError: false,
  },
  listContractsFn: vi.fn(async () => ({
    data: { items: state.items, total: state.total },
  })),
  getSummaryFn: vi.fn(async () => ({ data: state.summary })),
  contractActionFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listContracts: (...args: any[]) => {
      if (state.throwError) return Promise.reject(new Error('加载失败'))
      return listContractsFn(...args)
    },
    getContractSummary: (...args: any[]) => getSummaryFn(...args),
    contractAction: (...args: any[]) => contractActionFn(...args),
  }
})

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(false),
      data: ref(state.items),
      total: ref(state.total),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref<(string | number)[]>([]),
      hasSelection: computed(() => false),
      selectedCount: computed(() => 0),
      searchKeyword: ref(''),
      statusFilter: ref<string | null>(null),
      load: vi.fn(async () => {}),
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleSearch: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => {}),
    }),
  }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({
      isMobile: computed(() => false),
      isDesktop: computed(() => true),
    }),
  }
})

vi.mock('@/config/processFlow', () => ({
  STAGE_MAP: { procurement: { label: '采购' }, production: { label: '生产' } },
}))

vi.mock('@/components/ImportExportToolbar.vue', () => ({
  default: { name: 'ImportExportToolbar', template: '<div class="import-export-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="capability-tags-stub" />' },
}))
vi.mock('@/components/LinkageSummaryChip.vue', () => ({
  default: { name: 'LinkageSummaryChip', template: '<div class="linkage-chip-stub" />' },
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
  [NCard.name]: { props: ['title'], template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>' },
  [NDataTable.name]: { props: ['data'], template: '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.contract_no }}</div></div>' },
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NTabs.name]: { props: ['value'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane">{{ tab }}<slot /></div>' },
  [NStatistic.name]: { props: ['label', 'value'], template: '<div class="n-statistic"><span class="stat-label">{{ label }}</span><span class="stat-value">{{ value }}</span></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ContractHubView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeSummary(overrides: Partial<any> = {}) {
  return {
    total: 10,
    by_status: { draft: 2, pending: 1, signed: 3, executing: 2, completed: 2 },
    by_type: { purchase: 5, sales: 5 },
    dimensions: { project: [], goods: [], stage: [], finance: [] },
    ...overrides,
  }
}

describe('ContractHubView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockRoute.query = {}
    listContractsFn.mockClear()
    getSummaryFn.mockClear()
    contractActionFn.mockClear()
    state.items = []
    state.total = 0
    state.summary = makeSummary()
    state.throwError = false
  })

  it('渲染页面标题与描述', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合同管理')
    expect(wrapper.text()).toContain('多维度统一管理全链路合同')
  })

  it('渲染 EntityCapabilityTags 组件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.capability-tags-stub').exists()).toBe(true)
  })

  it('渲染视图 Tabs（全部、项目、货品、工序、财务）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('全部')
    expect(text).toContain('项目')
    expect(text).toContain('货品')
    expect(text).toContain('工序')
    expect(text).toContain('财务')
  })

  it('渲染汇总统计卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('合同总数')
    expect(text).toContain('待签/草稿')
    expect(text).toContain('执行中')
    expect(text).toContain('已完成')
  })

  it('渲染统计数值', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('10')
  })

  it('渲染搜索与筛选控件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-input').exists()).toBe(true)
    expect(wrapper.findAll('.n-select').length).toBeGreaterThan(0)
  })

  it('渲染新建合同与合同模板按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('新建合同'))).toBe(true)
    expect(btns.some((b) => b.text().includes('合同模板'))).toBe(true)
  })

  it('点击新建合同跳转路由', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建合同'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-create' })
  })

  it('点击合同模板跳转路由', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('合同模板'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-template-list' })
  })

  it('空数据时渲染 EmptyHint', async () => {
    state.items = []
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
  })

  it('有数据时渲染 NDataTable', async () => {
    state.items = [
      { id: 'c1', contract_no: 'HT-001', title: '采购合同', contract_type: 'purchase', status: 'draft', total_amount: 10000, party_name: '供应商A' },
    ]
    state.total = 1
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.data-row').text()).toContain('HT-001')
  })

  it('getContractSummary 失败时不崩溃', async () => {
    getSummaryFn.mockRejectedValueOnce(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.contracts-hub').exists()).toBe(true)
  })

  it('渲染 ImportExportToolbar 组件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.import-export-stub').exists()).toBe(true)
  })
})
