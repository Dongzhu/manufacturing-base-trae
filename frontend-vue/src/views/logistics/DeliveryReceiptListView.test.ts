// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { h } from 'vue'
import {
  NButton, NDataTable, NInput, NSpace, NTag,
} from 'naive-ui'
import DeliveryReceiptListView from './DeliveryReceiptListView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listDeliveryReceiptsFn, scopeState, loadFn, handleSearchFn, handlePageChangeFn, handlePageSizeChangeFn, handleCheckFn } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listDeliveryReceiptsFn: vi.fn(async () => ({ items: [], total: 0 })),
  scopeState: { scopeParams: {}, isScoped: false, label: '' },
  loadFn: vi.fn(async () => {}),
  handleSearchFn: vi.fn(),
  handlePageChangeFn: vi.fn(),
  handlePageSizeChangeFn: vi.fn(),
  handleCheckFn: vi.fn(),
}))

vi.mock('@/api/logistics', () => ({
  listDeliveryReceipts: (...args: any[]) => listDeliveryReceiptsFn(...args),
  DELIVERY_RECEIPT_STATUS: { pending: '待签收', signed: '已签收', exception: '异常签收', voided: '已作废' },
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
      searchKeyword: ref(''),
      statusFilter: ref(''),
      load: loadFn,
      handlePageChange: handlePageChangeFn,
      handlePageSizeChange: handlePageSizeChangeFn,
      handleSearch: handleSearchFn,
      handleReset: vi.fn(),
      handleCheck: handleCheckFn,
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => {}),
    }),
  }
})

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
vi.mock('@/components/PagePaginator.vue', () => ({
  default: {
    name: 'PagePaginator',
    props: ['page', 'pageSize', 'itemCount'],
    emits: ['update:page', 'update:pageSize'],
    template: '<div class="page-paginator-stub" />',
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
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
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
  [NInput.name]: { props: ['value'], template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" @keyup.enter="$emit(\'keyup-enter\')" />', emits: ['update:value', 'keyup-enter'] },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag" :data-type="type"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(DeliveryReceiptListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('DeliveryReceiptListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listDeliveryReceiptsFn.mockClear()
    loadFn.mockClear()
    handleSearchFn.mockClear()
    handlePageChangeFn.mockClear()
    handlePageSizeChangeFn.mockClear()
    handleCheckFn.mockClear()
    listState.loadingValue = false
    listState.dataValue = []
    listState.totalValue = 0
    listState.hasSelectionValue = false
    listState.selectedCountValue = 0
    scopeState.scopeParams = {}
    scopeState.isScoped = false
    scopeState.label = ''
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('签收回单')
  })

  it('非 scoped 模式显示默认副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('管理客户签收、异常签收和交付凭证闭环')
  })

  it('scoped 模式显示工作上下文副标题', () => {
    scopeState.isScoped = true
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前工作上下文内的客户签收回空')
  })

  it('渲染搜索框与查询按钮', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-input').exists()).toBe(true)
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('查询'))
    expect(searchBtn).toBeTruthy()
  })

  it('空数据时显示 EmptyHint', () => {
    listState.loadingValue = false
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无签收回单')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 'r1', receipt_no: 'DR001', status: 'signed' },
      { id: 'r2', receipt_no: 'DR002', status: 'pending' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
    expect(wrapper.text()).toContain('DR001')
  })

  it('渲染分页组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-paginator-stub').exists()).toBe(true)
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

  it('渲染 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // 行操作（详情）
  // ─────────────────────────────────────────────────────────────
  it('点击详情按钮跳转到回单详情页', async () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed' }]
    const wrapper = mountView()
    const detailBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('详情'))
    expect(detailBtn).toBeTruthy()
    await detailBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'delivery-receipt-detail', params: { id: 'r1' } })
  })

  it('渲染数据行时显示详情操作按钮', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed' }]
    const wrapper = mountView()
    const actionBtns = wrapper.findAll('.ta-btn')
    const labels = actionBtns.map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情']))
  })

  // ─────────────────────────────────────────────────────────────
  // 列渲染函数
  // ─────────────────────────────────────────────────────────────
  it('状态列渲染对应 NTag type（signed→success）', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.exists()).toBe(true)
    expect(tag.attributes('data-type')).toBe('success')
    expect(tag.text()).toContain('已签收')
  })

  it('状态列渲染对应 NTag type（exception→warning）', () => {
    listState.dataValue = [{ id: 'r2', receipt_no: 'DR002', status: 'exception' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('warning')
    expect(tag.text()).toContain('异常签收')
  })

  it('状态列渲染对应 NTag type（voided→error）', () => {
    listState.dataValue = [{ id: 'r3', receipt_no: 'DR003', status: 'voided' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('error')
    expect(tag.text()).toContain('已作废')
  })

  it('状态列渲染默认 NTag type（pending→info）', () => {
    listState.dataValue = [{ id: 'r4', receipt_no: 'DR004', status: 'pending' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('info')
    expect(tag.text()).toContain('待签收')
  })

  it('发货单号列通过 shipment.shipment_no 渲染', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed', shipment: { shipment_no: 'SH001' } }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('SH001')
  })

  it('客户列通过 customer.name 渲染', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed', customer: { name: '客户A' } }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('客户A')
  })

  it('签收时间列截取前19字符', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed', signed_at: '2026-01-01T10:00:00.000Z' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('2026-01-01T10:00:00')
  })

  it('签收时间为空时显示短横线', () => {
    listState.dataValue = [{ id: 'r1', receipt_no: 'DR001', status: 'signed', signed_at: null }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('-')
  })

  // ─────────────────────────────────────────────────────────────
  // 搜索 / 分页
  // ─────────────────────────────────────────────────────────────
  it('点击查询按钮调用 doSearch（handleSearch + load）', async () => {
    const wrapper = mountView()
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('查询'))
    expect(searchBtn).toBeTruthy()
    await searchBtn!.trigger('click')
    await flushPromises()
    expect(handleSearchFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

  it('搜索框回车调用 doSearch', async () => {
    const wrapper = mountView()
    const input = wrapper.find('.n-input')
    await input.trigger('keyup', { key: 'Enter' })
    await flushPromises()
    expect(handleSearchFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

  it('PagePaginator update:page 事件调用 onPageChange（同页不触发 load）', async () => {
    const wrapper = mountView()
    // page 默认为 1，传相同页码应提前返回
    wrapper.findComponent({ name: 'PagePaginator' }).vm.$emit('update:page', 1)
    await flushPromises()
    expect(handlePageChangeFn).not.toHaveBeenCalled()
    expect(loadFn).not.toHaveBeenCalled()
  })

  it('PagePaginator update:page 事件调用 onPageChange（不同页触发 load）', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'PagePaginator' }).vm.$emit('update:page', 2)
    await flushPromises()
    expect(handlePageChangeFn).toHaveBeenCalledWith(2)
    expect(loadFn).toHaveBeenCalled()
  })

  it('PagePaginator update:pageSize 事件调用 onPageSizeChange', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'PagePaginator' }).vm.$emit('update:pageSize', 20)
    await flushPromises()
    expect(handlePageSizeChangeFn).toHaveBeenCalledWith(20)
    expect(loadFn).toHaveBeenCalled()
  })

  it('搜索框输入触发 update:value', async () => {
    const wrapper = mountView()
    const input = wrapper.find('.n-input')
    await input.setValue('回单001')
    await flushPromises()
    expect((input.element as HTMLInputElement).value).toBe('回单001')
  })
})
