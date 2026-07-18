import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NSpace, NSelect, NTag, NPopconfirm } from 'naive-ui'
import { computed, ref } from 'vue'
import InvoiceListView from './InvoiceListView.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { listFn, deleteFn, loadFn, listTableState, loadMock } = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  loadFn: vi.fn(async () => {}),
  loadMock: vi.fn(async () => {}),
  listTableState: {
    data: [] as any[],
    hasSelection: false,
    selectedCount: 0,
    loading: false,
  },
}))

vi.mock('@/api/finance', () => ({
  listInvoices: (...args: any[]) => listFn(...args),
  deleteInvoice: (...args: any[]) => deleteFn(...args),
  INVOICE_STATUS: {
    draft: { label: '草稿', type: 'default' },
    sent: { label: '已发送', type: 'info' },
    paid: { label: '已付款', type: 'success' },
    overdue: { label: '逾期', type: 'warning' },
  },
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: (cb: any, opts?: any) => {
      if (opts?.immediate) cb()
    },
  }
})

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(listTableState.loading),
      data: ref(listTableState.data),
      total: ref(0),
      page: ref(1),
      pageSize: ref(10),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => listTableState.hasSelection),
      selectedCount: computed(() => listTableState.selectedCount),
      statusFilter: ref<string | null>(null),
      load: loadMock,
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => true),
    }),
  }
})

vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: { name: 'EmptyHint', props: ['title', 'description'],
    template: '<div class="empty-hint-stub">{{ title }}</div>' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', props: ['row', 'actions'],
    template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading', 'pagination', 'checkedRowKeys', 'rowKey', 'scrollX'],
    template: '<div class="n-data-table" />',
  },
  [NButton.name]: { props: ['type', 'ghost'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSelect.name]: {
    props: ['value', 'options'],
    emits: ['update:value'],
    template: '<select class="n-select" />',
  },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(InvoiceListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('InvoiceListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listFn.mockClear()
    deleteFn.mockClear()
    loadMock.mockClear()
    listTableState.data = []
    listTableState.hasSelection = false
    listTableState.selectedCount = 0
    listTableState.loading = false
  })

  it('渲染页面标题"发票管理"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('发票管理')
  })

  it('渲染 page-header', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header--top').exists()).toBe(true)
  })

  it('渲染 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('渲染状态筛选 NSelect', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })

  it('空数据时渲染 EmptyHint（暂无发票）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无发票')
  })

  it('挂载后渲染 EmptyHint（验证 useScopeReload immediate 触发后正常渲染）', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('渲染 page 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('渲染 table-wrap 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.table-wrap').exists()).toBe(true)
  })

  it('isScoped=false 时副标题为"销售发票管理与收款跟踪"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('销售发票管理与收款跟踪')
  })
})

describe('InvoiceListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listFn.mockClear()
    deleteFn.mockClear()
    loadMock.mockClear()
    listTableState.data = []
    listTableState.hasSelection = false
    listTableState.selectedCount = 0
    listTableState.loading = false
  })

  const draftRow = { id: 'd1', invoice_no: 'INV001', total_amount: 100, status: 'draft', issue_date: '2024-01-15T00:00:00Z' }
  const paidRow = { id: 'p1', invoice_no: 'INV002', total_amount: 200, status: 'paid', issue_date: '2024-02-15T00:00:00Z' }

  it('有数据时渲染 NDataTable（而非 EmptyHint）', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作工具栏', () => {
    listTableState.hasSelection = true
    listTableState.selectedCount = 3
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 3 项')
  })

  it('hasSelection=false 时不渲染批量操作工具栏', () => {
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('批量删除 Popconfirm positive-click 触发 handleBatchDelete → load', async () => {
    listTableState.hasSelection = true
    listTableState.selectedCount = 2
    const wrapper = mountView()
    const popconfirm = wrapper.findComponent(NPopconfirm)
    await popconfirm.vm.$emit('positive-click')
    await flushPromises()
    expect(loadMock).toHaveBeenCalled()
  })

  it('NSelect 触发 update:value 事件时调用 handleStatusChange → load', async () => {
    const wrapper = mountView()
    const select = wrapper.findComponent(NSelect)
    await select.vm.$emit('update:value', 'draft')
    await flushPromises()
    expect(loadMock).toHaveBeenCalled()
  })

  it('列 actions render 返回 TableActions VNode 且包含 detail/delete 操作', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    expect(actionsCol).toBeTruthy()
    const vnode = actionsCol.render(draftRow)
    expect(vnode.props.actions).toBeDefined()
    const actionKeys = vnode.props.actions.map((a: any) => a.key)
    expect(actionKeys).toContain('detail')
    expect(actionKeys).toContain('delete')
  })

  it('点击"详情"操作调用 router.push', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(draftRow)
    const detailAction = vnode.props.actions.find((a: any) => a.key === 'detail')
    detailAction.handler(draftRow)
    expect(mockPush).toHaveBeenCalledWith({ name: 'finance-invoice-detail', params: { id: 'd1' } })
  })

  it('点击"删除"操作调用 deleteInvoice 并刷新列表', async () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(draftRow)
    const deleteAction = vnode.props.actions.find((a: any) => a.key === 'delete')
    await deleteAction.handler(draftRow)
    expect(deleteFn).toHaveBeenCalledWith('d1')
    expect(loadMock).toHaveBeenCalled()
  })

  it('删除失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(draftRow)
    const deleteAction = vnode.props.actions.find((a: any) => a.key === 'delete')
    await deleteAction.handler(draftRow)
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('删除抛出非 Error 对象时也能处理', async () => {
    deleteFn.mockRejectedValueOnce('字符串错误')
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(draftRow)
    const deleteAction = vnode.props.actions.find((a: any) => a.key === 'delete')
    await deleteAction.handler(draftRow)
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('delete 操作的 showWhen 对 draft 返回 true', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(draftRow)
    const deleteAction = vnode.props.actions.find((a: any) => a.key === 'delete')
    expect(deleteAction.showWhen(draftRow)).toBe(true)
  })

  it('delete 操作的 showWhen 对非 draft 返回 false', () => {
    listTableState.data = [paidRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(paidRow)
    const deleteAction = vnode.props.actions.find((a: any) => a.key === 'delete')
    expect(deleteAction.showWhen(paidRow)).toBe(false)
  })

  it('total_amount 列 render 格式化金额', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const amtCol = columns.find((c) => c.key === 'total_amount')
    expect(amtCol.render({ total_amount: 100 })).toBe('¥100.00')
    expect(amtCol.render({ total_amount: null })).toBe('¥0.00')
    expect(amtCol.render({ total_amount: undefined })).toBe('¥0.00')
  })

  it('status 列 render 返回 NTag VNode', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const statusCol = columns.find((c) => c.key === 'status')
    const vnode = statusCol.render({ status: 'draft' })
    expect(vnode).toBeTruthy()
    expect(vnode.type).toBeTruthy()
  })

  it('issue_date 列 render 格式化日期', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const columns = (wrapper.findComponent(NDataTable).props('columns') as any[])
    const dateCol = columns.find((c) => c.key === 'issue_date')
    expect(dateCol.render({ issue_date: '2024-01-15T00:00:00Z' })).toBe('2024-01-15')
    expect(dateCol.render({ issue_date: null })).toBe('-')
    expect(dateCol.render({ issue_date: undefined })).toBe('-')
  })

  it('NDataTable pagination 的 onUpdatePage 回调触发 handlePageChange + load', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePage(3)
    expect(loadMock).toHaveBeenCalled()
  })

  it('NDataTable pagination 的 onUpdatePageSize 回调触发 handlePageSizeChange + load', () => {
    listTableState.data = [draftRow]
    const wrapper = mountView()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePageSize(50)
    expect(loadMock).toHaveBeenCalled()
  })
})
