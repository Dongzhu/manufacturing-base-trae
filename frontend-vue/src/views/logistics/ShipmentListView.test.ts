// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NDataTable, NSpace, NPopconfirm,
} from 'naive-ui'
import { h, nextTick } from 'vue'
import ShipmentListView from './ShipmentListView.vue'
import EmptyHint from '@/components/EmptyHint.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listShipmentsFn, deleteShipmentFn, scopeState, loadFn, handlePageChangeFn, handlePageSizeChangeFn, handleCheckFn, batchDeleteFn } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listShipmentsFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  deleteShipmentFn: vi.fn(async () => ({ data: {} })),
  scopeState: { scopeParams: {}, isScoped: false, label: '' },
  loadFn: vi.fn(async () => {}),
  handlePageChangeFn: vi.fn(),
  handlePageSizeChangeFn: vi.fn(),
  handleCheckFn: vi.fn(),
  batchDeleteFn: vi.fn(async () => {}),
}))

vi.mock('@/api/logistics', () => ({
  listShipments: (...args: any[]) => listShipmentsFn(...args),
  deleteShipment: (...args: any[]) => deleteShipmentFn(...args),
  SHIPMENT_STATUS: { created: '已创建', shipped: '已发货', in_transit: '运输中' },
  SHIPMENT_STATUS_TYPE: { created: 'default', shipped: 'info', in_transit: 'info' },
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: { correlation_id: '', project_id: '', batch_id: '' },
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => scopeState.isScoped),
      label: computed(() => scopeState.label),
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
      batchDelete: batchDeleteFn,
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
    computed: {
      visibleActions() {
        return (this as any).actions.filter((a: any) => !a.showWhen || a.showWhen((this as any).row))
      },
    },
    template: '<div class="table-actions-stub"><button v-for="a in visibleActions" :key="a.key" class="ta-btn" @click="a.handler(row)">{{ a.label }}</button></div>',
  },
}))

const stubs = {
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag" :data-type="type"><slot /></span>' },
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading', 'pagination'],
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
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /><button class="n-popconfirm-positive" @click="$emit(\'positive-click\')">确认</button></div>', emits: ['positive-click'] },
}

function mountView() {
  return mountWithPlugins(ShipmentListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ShipmentListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listShipmentsFn.mockClear()
    deleteShipmentFn.mockClear()
    loadFn.mockClear()
    handlePageChangeFn.mockClear()
    handlePageSizeChangeFn.mockClear()
    handleCheckFn.mockClear()
    batchDeleteFn.mockClear()
    listState.loadingValue = false
    listState.dataValue = []
    listState.totalValue = 0
    listState.hasSelectionValue = false
    listState.selectedCountValue = 0
    scopeState.scopeParams = {}
    scopeState.isScoped = false
    scopeState.label = ''
  })

  it('渲染页面标题与新建按钮', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('物流发货')
    expect(text).toContain('新建发货单')
  })

  it('非 scoped 模式显示默认副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('出库后物流发货与运单跟踪管理')
  })

  it('scoped 模式显示工作上下文副标题', () => {
    scopeState.isScoped = true
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前工作上下文内的发货记录')
  })

  it('空数据时显示 EmptyHint', () => {
    listState.loadingValue = false
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无发货单')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 's1', shipment_no: 'SH001', status: 'created' },
      { id: 's2', shipment_no: 'SH002', status: 'shipped' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
    expect(wrapper.text()).toContain('SH001')
    expect(wrapper.text()).toContain('SH002')
  })

  it('点击新建发货单按钮调用 router.push', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建发货单'))
    expect(btn).toBeTruthy()
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-create' })
  })

  it('点击 EmptyHint action 跳转创建页', async () => {
    const wrapper = mountView()
    wrapper.findComponent(EmptyHint).vm.$emit('action')
    await flushPromises()
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-create' })
  })

  it('hasSelection 时显示批量删除工具栏', () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    const wrapper = mountView()
    const batchBar = wrapper.find('.batch-toolbar')
    expect(batchBar.exists()).toBe(true)
    expect(batchBar.text()).toContain('已选 2 项')
  })

  it('无选择时不显示批量工具栏', () => {
    listState.hasSelectionValue = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('渲染 EntityCapabilityTags 与 ImportExportToolbar', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // 行操作（详情 / 删除）
  // ─────────────────────────────────────────────────────────────
  it('点击详情按钮跳转到发货单详情页', async () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const detailBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('详情'))
    expect(detailBtn).toBeTruthy()
    await detailBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'shipment-detail', params: { id: 's1' } })
  })

  it('点击删除按钮调用 deleteShipment 并显示成功消息', async () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    expect(deleteBtn).toBeTruthy()
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect(deleteShipmentFn).toHaveBeenCalledWith('s1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已删除')
    expect(loadFn).toHaveBeenCalled()
  })

  it('删除失败时显示错误消息', async () => {
    deleteShipmentFn.mockRejectedValueOnce(new Error('删除出错'))
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('删除出错')
  })

  it('删除失败时非 Error 显示默认错误消息', async () => {
    deleteShipmentFn.mockRejectedValueOnce('boom')
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('created 状态显示详情和删除按钮', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '删除']))
  })

  it('非 created 状态只显示详情按钮（不显示删除）', () => {
    listState.dataValue = [{ id: 's2', shipment_no: 'SH002', status: 'shipped' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(['详情'])
    expect(labels).not.toContain('删除')
  })

  // ─────────────────────────────────────────────────────────────
  // 批量删除
  // ─────────────────────────────────────────────────────────────
  it('批量删除点击确认后调用 batchDelete 与 load', async () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    const wrapper = mountView()
    const positiveBtn = wrapper.find('.n-popconfirm-positive')
    expect(positiveBtn.exists()).toBe(true)
    await positiveBtn.trigger('click')
    await flushPromises()
    expect(batchDeleteFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

  // ─────────────────────────────────────────────────────────────
  // 列渲染函数
  // ─────────────────────────────────────────────────────────────
  it('客户列通过 sales_order.customer.name 渲染', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', sales_order: { customer: { name: '客户A' } } }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('客户A')
  })

  it('客户列无数据时显示短横线', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('-')
  })

  it('销售订单列通过 sales_order.order_no 渲染', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', sales_order: { order_no: 'SO001' } }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('SO001')
  })

  it('承运商列渲染 carrier', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', carrier: '顺丰' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('顺丰')
  })

  it('承运商列为空时显示短横线', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', carrier: '' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('-')
  })

  it('运单号列渲染 tracking_no', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', tracking_no: 'YT123' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('YT123')
  })

  it('发货日期列截取前10字符', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', shipping_date: '2026-01-01T10:00:00' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('2026-01-01')
  })

  it('发货日期为空时显示短横线', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created', shipping_date: null }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('-')
  })

  it('状态列渲染对应 NTag type（created→default）', () => {
    listState.dataValue = [{ id: 's1', shipment_no: 'SH001', status: 'created' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.exists()).toBe(true)
    expect(tag.attributes('data-type')).toBe('default')
    expect(tag.text()).toContain('已创建')
  })

  it('状态列渲染对应 NTag type（shipped→info）', () => {
    listState.dataValue = [{ id: 's2', shipment_no: 'SH002', status: 'shipped' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('info')
    expect(tag.text()).toContain('已发货')
  })

  it('状态列渲染对应 NTag type（in_transit→info）', () => {
    listState.dataValue = [{ id: 's3', shipment_no: 'SH003', status: 'in_transit' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('info')
    expect(tag.text()).toContain('运输中')
  })

  it('未知状态渲染默认 type 和原始状态文本', () => {
    listState.dataValue = [{ id: 's4', shipment_no: 'SH004', status: 'unknown' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('default')
    expect(tag.text()).toContain('unknown')
  })
})
