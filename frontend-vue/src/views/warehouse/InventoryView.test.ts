import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInputNumber, NInput,
  NTabs, NTabPane,
} from 'naive-ui'
import InventoryView from './InventoryView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { invListState, txListState, listInventoryFn, listTransactionsFn, listWarehousesFn, listMaterialsFn, receiptFn, issueFn, scopeState, workCtxState } = vi.hoisted(() => ({
  invListState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  txListState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listInventoryFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listTransactionsFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listWarehousesFn: vi.fn(async () => ({ data: [{ id: 'w1', name: '仓库A' }] })),
  listMaterialsFn: vi.fn(async () => ({ data: { items: [{ id: 'm1', name: '物料A' }] } })),
  receiptFn: vi.fn(async () => ({})),
  issueFn: vi.fn(async () => ({})),
  scopeState: { scopeParams: {} },
  workCtxState: { correlation_id: '', mode: 'global', label: '' },
}))

vi.mock('@/api/warehouse', () => ({
  listInventory: (...args: any[]) => listInventoryFn(...args),
  listTransactions: (...args: any[]) => listTransactionsFn(...args),
  listWarehouses: (...args: any[]) => listWarehousesFn(...args),
  receipt: (...args: any[]) => receiptFn(...args),
  issue: (...args: any[]) => issueFn(...args),
}))

vi.mock('@/api/purchase', () => ({
  listMaterials: (...args: any[]) => listMaterialsFn(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatTransactionType: (t: string) => t,
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: workCtxState,
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => workCtxState,
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: computed(() => invListState.loadingValue || txListState.loadingValue),
      data: computed(() => invListState.dataValue),
      total: computed(() => invListState.totalValue),
      page: ref(1),
      pageSize: ref(50),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => invListState.hasSelectionValue),
      selectedCount: computed(() => invListState.selectedCountValue),
      statusFilter: ref(''),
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
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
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
  default: {
    name: 'TableActions',
    props: ['row', 'actions'],
    template: '<div class="table-actions-stub"><button v-for="a in actions" :key="a.key" class="ta-btn" @click="a.handler(row)">{{ a.label }}</button></div>',
  },
}))

const stubs = {
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading'],
    template: '<div class="n-data-table"><div v-for="(row, i) in data" :key="i" class="data-row">{{ row.id }}</div></div>',
  },
  [NButton.name]: { props: ['type', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select"><slot /></select>' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />', emits: ['update:value'] },
  [NTabs.name]: { props: ['value'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(InventoryView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('InventoryView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listInventoryFn.mockClear()
    listTransactionsFn.mockClear()
    listWarehousesFn.mockClear()
    listMaterialsFn.mockClear()
    receiptFn.mockClear()
    issueFn.mockClear()
    invListState.loadingValue = false
    invListState.dataValue = []
    invListState.totalValue = 0
    invListState.hasSelectionValue = false
    invListState.selectedCountValue = 0
    txListState.loadingValue = false
    txListState.dataValue = []
    txListState.totalValue = 0
    txListState.hasSelectionValue = false
    txListState.selectedCountValue = 0
    scopeState.scopeParams = {}
    workCtxState.correlation_id = ''
    workCtxState.mode = 'global'
    workCtxState.label = ''
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('仓储管理')
  })

  it('渲染库存与流水 Tab', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-tabs').exists()).toBe(true)
    expect(wrapper.findAll('.n-tab-pane').length).toBeGreaterThanOrEqual(2)
  })

  it('渲染入库与出库按钮', () => {
    const wrapper = mountView()
    const receiptBtn = wrapper.findAll('.n-button').find((b) => b.text() === '入库')
    const issueBtn = wrapper.findAll('.n-button').find((b) => b.text() === '出库')
    expect(receiptBtn).toBeTruthy()
    expect(issueBtn).toBeTruthy()
  })

  it('点击入库按钮打开 Modal', async () => {
    const wrapper = mountView()
    const receiptBtn = wrapper.findAll('.n-button').find((b) => b.text() === '入库')
    await receiptBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('点击出库按钮打开 Modal', async () => {
    const wrapper = mountView()
    const issueBtn = wrapper.findAll('.n-button').find((b) => b.text() === '出库')
    await issueBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空库存数据时显示 EmptyHint', () => {
    invListState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
  })

  it('workCtx.correlation_id 存在时显示追溯时间轴按钮', () => {
    workCtxState.correlation_id = 'corr-1'
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('追溯时间轴'))
    expect(btn).toBeTruthy()
  })

  it('workCtx.correlation_id 为空时不显示追溯时间轴按钮', () => {
    workCtxState.correlation_id = ''
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('追溯时间轴'))
    expect(btn).toBeFalsy()
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('点击追溯时间轴按钮调用 router.push', async () => {
    workCtxState.correlation_id = 'corr-1'
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('追溯时间轴'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })
})
