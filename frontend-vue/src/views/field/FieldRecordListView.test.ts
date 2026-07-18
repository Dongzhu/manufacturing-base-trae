import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NDataTable, NTag, NSpace, NPopconfirm,
} from 'naive-ui'
import FieldRecordListView from './FieldRecordListView.vue'

const mockPush = vi.fn()
const mockRoute = {
  query: {} as Record<string, any>,
  params: {} as Record<string, any>,
  meta: { fieldModuleKey: 'delivery-receipts' } as Record<string, any>,
}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listFieldRecordsFn, deleteFieldRecordFn, scopeState } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listFieldRecordsFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  deleteFieldRecordFn: vi.fn(async () => ({})),
  scopeState: { scopeParams: {} },
}))

vi.mock('@/api/field', () => ({
  listFieldRecords: (...args: any[]) => listFieldRecordsFn(...args),
  deleteFieldRecord: (...args: any[]) => deleteFieldRecordFn(...args),
  FIELD_STATUS: {
    draft: '草稿', planned: '计划中', pending: '待处理', in_progress: '进行中',
    confirmed: '已确认', received: '已签收', completed: '已完成', accepted: '已验收',
    active: '已激活', cancelled: '已取消',
  },
}))

vi.mock('@/config/fieldModules', () => ({
  getFieldModule: (key: string) => ({
    key,
    title: '签收入库',
    description: '现场到货清点、签收确认、项目仓入库',
    listRoute: 'delivery-receipts',
    createRoute: 'delivery-receipt-create',
    detailRoute: 'delivery-receipt-detail',
    editRoute: 'delivery-receipt-edit',
  }),
}))

vi.mock('@/config/entityCapabilities', () => ({
  getFieldModuleCapability: () => ({
    key: 'delivery_receipts',
    label: '签收入库',
    create: true, read: true, update: true, delete: true,
    correct: true, approve: true, import: true, export: true,
    data_io_key: 'field_delivery_receipts',
  }),
  capabilityTags: () => ['新建', '查询', '编辑', '删除'],
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: { correlation_id: '', project_id: '', batch_id: '' },
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: computed(() => listState.loadingValue),
      data: computed(() => listState.dataValue),
      total: computed(() => listState.totalValue),
      page: ref(1),
      pageSize: ref(10),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => listState.hasSelectionValue),
      selectedCount: computed(() => listState.selectedCountValue),
      load: vi.fn(async () => {}),
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => {}),
    }),
  }
})

vi.mock('@/components/ImportExportToolbar.vue', () => ({
  default: { name: 'ImportExportToolbar', template: '<div class="import-export-toolbar-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description', 'actionLabel'],
    emits: ['action'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))
vi.mock('@/components/LinkageSummaryChip.vue', () => ({
  default: { name: 'LinkageSummaryChip', props: ['correlationId'], template: '<span class="linkage-summary-chip-stub" />' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: {
    name: 'TableActions',
    props: ['row', 'actions'],
    template: '<div class="table-actions-stub"><button v-for="a in actions" :key="a.key" class="ta-btn" @click="a.handler(row)">{{ a.label }}</button></div>',
  },
}))

const stubs = {
  [NButton.name]: { props: ['type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading', 'pagination'],
    template: '<div class="n-data-table"><div v-for="(row, i) in data" :key="i" class="data-row">{{ row.doc_no }}</div></div>',
  },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(FieldRecordListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('FieldRecordListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listFieldRecordsFn.mockClear()
    deleteFieldRecordFn.mockClear()
    listState.loadingValue = false
    listState.dataValue = []
    listState.totalValue = 0
    listState.hasSelectionValue = false
    listState.selectedCountValue = 0
    scopeState.scopeParams = {}
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts' }
    listFieldRecordsFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染模块标题与描述', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('签收入库')
    expect(wrapper.text()).toContain('现场到货清点')
  })

  it('渲染新建按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建'))
    expect(btn).toBeTruthy()
  })

  it('点击新建按钮调用 router.push', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'delivery-receipt-create' })
  })

  it('空数据时显示 EmptyHint', () => {
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无记录')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 'r1', doc_no: 'DR001', status: 'draft' },
      { id: 'r2', doc_no: 'DR002', status: 'confirmed' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
    expect(wrapper.text()).toContain('DR001')
  })

  it('hasSelection 时显示批量工具栏', () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 3
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.find('.batch-toolbar').text()).toContain('已选 3 项')
  })

  it('无选择时不显示批量工具栏', () => {
    listState.hasSelectionValue = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('渲染 ImportExportToolbar', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
  })

  it('渲染能力标签', () => {
    const wrapper = mountView()
    expect(wrapper.find('.capability-tags').exists()).toBe(true)
  })

  it('点击 EmptyHint action 触发新建路由', async () => {
    const wrapper = mountView()
    await wrapper.findComponent({ name: 'EmptyHint' }).vm.$emit('action')
    expect(mockPush).toHaveBeenCalledWith({ name: 'delivery-receipt-create' })
  })
})
