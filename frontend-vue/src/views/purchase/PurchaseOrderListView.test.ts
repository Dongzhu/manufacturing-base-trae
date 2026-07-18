import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm } from 'naive-ui'
import PurchaseOrderListView from './PurchaseOrderListView.vue'

const { state, listFn, deleteFn, pushFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    total: 0,
    hasSelection: false,
    selectedCount: 0,
    isScoped: false,
  },
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
  useRoute: () => ({ params: {}, query: {} }),
}))

vi.mock('@/api/purchase', async () => {
  const { ORDER_STATUS } = await vi.importActual<typeof import('@/api/purchase')>('@/api/purchase')
  return {
    ORDER_STATUS,
    listOrders: (...args: any[]) => listFn(...args),
    deleteOrder: (...args: any[]) => deleteFn(...args),
  }
})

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
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn((cb: any, opts?: any) => { if (opts?.immediate) cb() }),
  }
})

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(state.loading),
      data: ref(state.data),
      total: ref(state.total),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      statusFilter: ref(''),
      load: vi.fn(async () => {}),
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
  default: { name: 'TableActions', template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: { props: ['data', 'loading', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(PurchaseOrderListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('PurchaseOrderListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    listFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('采购订单')
    expect(wrapper.text()).toContain('原料采购与供应商订单全流程管理')
  })

  it('isScoped=true 时渲染工作上下文副标题', () => {
    state.isScoped = true
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前工作上下文内的采购记录')
  })

  it('渲染新建采购单按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建采购单'))
    expect(btn).toBeTruthy()
  })

  it('点击新建采购单按钮跳转创建页', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建采购单'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-orders-create' })
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无采购单')
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 'po-1', order_no: 'PO001', status: 'draft', total_amount: 100 }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.data = [{ id: 'po-1', order_no: 'PO001', status: 'draft', total_amount: 100 }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('渲染状态筛选下拉框', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })
})
