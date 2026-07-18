// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { h } from 'vue'
import {
  NDataTable, NButton, NTag, NSpace,
} from 'naive-ui'
import SalesOrderListView from './SalesOrderListView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listSalesOrdersFn, scopeState, loadFn, handlePageChangeFn, handlePageSizeChangeFn, handleCheckFn } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listSalesOrdersFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  scopeState: { scopeParams: {} },
  loadFn: vi.fn(async () => {}),
  handlePageChangeFn: vi.fn(),
  handlePageSizeChangeFn: vi.fn(),
  handleCheckFn: vi.fn(),
}))

vi.mock('@/api/logistics', () => ({
  listSalesOrders: (...args: any[]) => listSalesOrdersFn(...args),
  SALES_ORDER_STATUS: { draft: '草稿', confirmed: '已确认', shipped: '已发货', closed: '已关闭', cancelled: '已取消' },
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
      statusFilter: ref(''),
      load: loadFn,
      handlePageChange: handlePageChangeFn,
      handlePageSizeChange: handlePageSizeChangeFn,
      handleCheck: handleCheckFn,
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
vi.mock('@/components/LinkageSummaryChip.vue', () => ({
  default: { name: 'LinkageSummaryChip', props: ['correlationId'], template: '<span class="linkage-summary-chip-stub" />' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: {
    name: 'TableActions',
    props: ['row', 'actions'],
    computed: {
      visibleActions() {
        return (this as any).actions.filter((a: any) => !a.showWhen || a.showWhen((this as any).row))
      },
    },
    template: '<div class="table-actions-stub"><button v-for="a in visibleActions" :key="a.key" class="ta-btn" @click="a.handler(row)">{{ a.label }}</button></div>',
  },
}))

const stubs = {
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading'],
    setup(props: any) {
      return () => h('div', { class: 'n-data-table' },
        (props.data || []).map((row: any, i: number) =>
          h('div', { class: 'data-row', key: i },
            (props.columns || []).map((col: any) => {
              if (col.type === 'selection') return null
              if (typeof col.render === 'function') return col.render(row)
              return h('span', { class: `col-${col.key}` }, row[col.key] ?? '')
            }).filter(Boolean),
          ),
        ),
      )
    },
  },
  [NButton.name]: { props: ['type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag" :data-type="type"><slot /></span>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(SalesOrderListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('SalesOrderListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listSalesOrdersFn.mockClear()
    loadFn.mockClear()
    handlePageChangeFn.mockClear()
    handlePageSizeChangeFn.mockClear()
    handleCheckFn.mockClear()
    listState.loadingValue = false
    listState.dataValue = []
    listState.totalValue = 0
    listState.hasSelectionValue = false
    listState.selectedCountValue = 0
    scopeState.scopeParams = {}
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('销售订单')
  })

  it('渲染副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('客户下单后生成销售订单，衔接物流发货与财务开票')
  })

  it('渲染新建销售订单按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建销售订单'))
    expect(btn).toBeTruthy()
  })

  it('点击新建销售订单按钮调用 router.push', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建销售订单'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders-create' })
  })

  it('空数据时显示 EmptyHint', () => {
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无销售订单')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 'so1', order_no: 'SO001', customer: { name: '客户A' }, status: 'draft', total_amount: 100 },
      { id: 'so2', order_no: 'SO002', customer: { name: '客户B' }, status: 'confirmed', total_amount: 200 },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
    expect(wrapper.text()).toContain('SO001')
  })

  it('hasSelection 时显示批量工具栏', () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.find('.batch-toolbar').text()).toContain('已选 2 项')
  })

  it('无选择时不显示批量工具栏', () => {
    listState.hasSelectionValue = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('渲染副标题中包含物流与财务衔接信息', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('物流发货')
    expect(wrapper.text()).toContain('财务开票')
  })

  // ─────────────────────────────────────────────────────────────
  // 行操作（详情 / 创建发货 / 追溯）
  // ─────────────────────────────────────────────────────────────
  it('点击详情按钮跳转到销售订单详情页', async () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'corr1' }]
    const wrapper = mountView()
    const detailBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('详情'))
    expect(detailBtn).toBeTruthy()
    await detailBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-order-detail', params: { id: 'so1' } })
  })

  it('点击创建发货按钮跳转创建发货页（带 sales_order_id）', async () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'confirmed', total_amount: 100, correlation_id: 'corr1' }]
    const wrapper = mountView()
    const createShipmentBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('创建发货'))
    expect(createShipmentBtn).toBeTruthy()
    await createShipmentBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-create', query: { sales_order_id: 'so1' } })
  })

  it('点击追溯按钮跳转追溯图谱页（带 correlation_id）', async () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'trace-corr-1' }]
    const wrapper = mountView()
    const traceBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('追溯'))
    expect(traceBtn).toBeTruthy()
    await traceBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'trace-corr-1' } })
  })

  it('draft 状态显示详情和追溯按钮（不显示创建发货）', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'corr1' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '追溯']))
    expect(labels).not.toContain('创建发货')
  })

  it('confirmed 状态显示详情、创建发货和追溯按钮', () => {
    listState.dataValue = [{ id: 'so2', order_no: 'SO002', status: 'confirmed', total_amount: 200, correlation_id: 'corr2' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '创建发货', '追溯']))
  })

  it('shipped 状态显示详情、创建发货和追溯按钮', () => {
    listState.dataValue = [{ id: 'so3', order_no: 'SO003', status: 'shipped', total_amount: 300, correlation_id: 'corr3' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '创建发货', '追溯']))
  })

  it('closed 状态不显示创建发货按钮', () => {
    listState.dataValue = [{ id: 'so4', order_no: 'SO004', status: 'closed', total_amount: 400, correlation_id: 'corr4' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '追溯']))
    expect(labels).not.toContain('创建发货')
  })

  it('cancelled 状态不显示创建发货按钮', () => {
    listState.dataValue = [{ id: 'so5', order_no: 'SO005', status: 'cancelled', total_amount: 500, correlation_id: 'corr5' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '追溯']))
    expect(labels).not.toContain('创建发货')
  })

  // ─────────────────────────────────────────────────────────────
  // 列渲染函数
  // ─────────────────────────────────────────────────────────────
  it('客户列通过 customer.name 渲染', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'c1', customer: { name: '客户A' } }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('客户A')
  })

  it('客户列无 customer 时显示长破折号', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'c1' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('—')
  })

  it('金额列渲染带 ¥ 前缀和两位小数', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 1234.5, correlation_id: 'c1' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('¥1234.50')
  })

  it('状态列渲染对应标签（draft→草稿）', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'c1' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.exists()).toBe(true)
    expect(tag.text()).toContain('草稿')
  })

  it('状态列渲染对应标签（confirmed→已确认）', () => {
    listState.dataValue = [{ id: 'so2', order_no: 'SO002', status: 'confirmed', total_amount: 200, correlation_id: 'c2' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.text()).toContain('已确认')
  })

  it('状态列渲染对应标签（shipped→已发货）', () => {
    listState.dataValue = [{ id: 'so3', order_no: 'SO003', status: 'shipped', total_amount: 300, correlation_id: 'c3' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.text()).toContain('已发货')
  })

  it('状态列渲染对应标签（closed→已关闭）', () => {
    listState.dataValue = [{ id: 'so4', order_no: 'SO004', status: 'closed', total_amount: 400, correlation_id: 'c4' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.text()).toContain('已关闭')
  })

  it('状态列渲染对应标签（cancelled→已取消）', () => {
    listState.dataValue = [{ id: 'so5', order_no: 'SO005', status: 'cancelled', total_amount: 500, correlation_id: 'c5' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.text()).toContain('已取消')
  })

  it('未知状态渲染原始状态文本', () => {
    listState.dataValue = [{ id: 'so6', order_no: 'SO006', status: 'unknown', total_amount: 600, correlation_id: 'c6' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.text()).toContain('unknown')
  })

  it('链路列渲染 LinkageSummaryChip', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'draft', total_amount: 100, correlation_id: 'linkage-corr-1' }]
    const wrapper = mountView()
    expect(wrapper.find('.linkage-summary-chip-stub').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // EmptyHint action
  // ─────────────────────────────────────────────────────────────
  it('点击 EmptyHint action 跳转创建销售订单页', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'EmptyHint' }).vm.$emit('action')
    await flushPromises()
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders-create' })
  })

  // ─────────────────────────────────────────────────────────────
  // 渲染数据行
  // ─────────────────────────────────────────────────────────────
  it('渲染数据行时显示全部操作按钮', () => {
    listState.dataValue = [{ id: 'so1', order_no: 'SO001', status: 'confirmed', total_amount: 100, correlation_id: 'corr1' }]
    const wrapper = mountView()
    const actionBtns = wrapper.findAll('.ta-btn')
    const labels = actionBtns.map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '创建发货', '追溯']))
  })
})
