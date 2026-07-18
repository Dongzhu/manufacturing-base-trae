// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { h, nextTick } from 'vue'
import {
  NDataTable, NButton, NInput, NSpace, NModal, NForm, NFormItem, NPopconfirm,
} from 'naive-ui'
import CustomerListView from './CustomerListView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listCustomersFn, createCustomerFn, updateCustomerFn, deleteCustomerFn, scopeState, loadFn, handleSearchFn, handleResetFn, handlePageChangeFn, handlePageSizeChangeFn, handleCheckFn, batchDeleteFn } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listCustomersFn: vi.fn(async () => ({ data: [] })),
  createCustomerFn: vi.fn(async () => ({})),
  updateCustomerFn: vi.fn(async () => ({})),
  deleteCustomerFn: vi.fn(async () => ({})),
  scopeState: { scopeParams: {} },
  loadFn: vi.fn(async () => {}),
  handleSearchFn: vi.fn(),
  handleResetFn: vi.fn(),
  handlePageChangeFn: vi.fn(),
  handlePageSizeChangeFn: vi.fn(),
  handleCheckFn: vi.fn(),
  batchDeleteFn: vi.fn(async () => {}),
}))

vi.mock('@/api/logistics', () => ({
  listCustomers: (...args: any[]) => listCustomersFn(...args),
  createCustomer: (...args: any[]) => createCustomerFn(...args),
  updateCustomer: (...args: any[]) => updateCustomerFn(...args),
  deleteCustomer: (...args: any[]) => deleteCustomerFn(...args),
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
      pageSize: ref(20),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => listState.hasSelectionValue),
      selectedCount: computed(() => listState.selectedCountValue),
      searchKeyword: ref(''),
      statusFilter: ref(''),
      load: loadFn,
      handlePageChange: handlePageChangeFn,
      handlePageSizeChange: handlePageSizeChangeFn,
      handleSearch: handleSearchFn,
      handleReset: handleResetFn,
      handleCheck: handleCheckFn,
      getRowKey: (row: any) => row.id,
      batchDelete: batchDeleteFn,
    }),
  }
})

vi.mock('@/components/SearchFilterBar.vue', () => ({
  default: {
    name: 'SearchFilterBar',
    props: ['fields', 'search'],
    emits: ['update:search', 'search', 'reset'],
    template: '<div class="search-filter-bar-stub" />',
  },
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
  [NInput.name]: { props: ['value'], template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />', emits: ['update:value'] },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NModal.name]: { props: ['show', 'title'], template: '<div v-if="show" class="n-modal"><div class="n-modal-title">{{ title }}</div><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /><button class="n-popconfirm-positive" @click="$emit(\'positive-click\')">确认</button></div>', emits: ['positive-click'] },
}

function mountView() {
  return mountWithPlugins(CustomerListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('CustomerListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listCustomersFn.mockClear()
    createCustomerFn.mockClear()
    updateCustomerFn.mockClear()
    deleteCustomerFn.mockClear()
    loadFn.mockClear()
    handleSearchFn.mockClear()
    handleResetFn.mockClear()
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
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('客户管理')
  })

  it('渲染副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('维护客户主数据，供销售订单引用')
  })

  it('渲染新建客户按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    expect(btn).toBeTruthy()
  })

  it('点击新建客户按钮打开 Modal', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('新建客户')
  })

  it('点击新建销售订单按钮跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建销售订单'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders-create' })
  })

  it('空数据时显示 EmptyHint', () => {
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无客户')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 'c1', name: '客户A', code: 'C001' },
      { id: 'c2', name: '客户B', code: 'C002' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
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

  it('渲染 SearchFilterBar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.search-filter-bar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // 行操作（详情 / 编辑 / 删除）
  // ─────────────────────────────────────────────────────────────
  it('点击详情按钮跳转到客户详情页', async () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    const detailBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('详情'))
    expect(detailBtn).toBeTruthy()
    await detailBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'logistics-customer-detail', params: { id: 'c1' } })
  })

  it('点击编辑按钮打开 Modal 并预填表单', async () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001', contact_name: '张三', contact_phone: '13800000000', address: '地址A' }]
    const wrapper = mountView()
    const editBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeTruthy()
    await editBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('编辑客户')
    // 预填的表单值会通过 NInput 的 value prop 透出
    const inputs = wrapper.findAll('.n-input')
    expect((inputs[0].element as HTMLInputElement).value).toBe('C001')
    expect((inputs[1].element as HTMLInputElement).value).toBe('客户A')
  })

  it('点击删除按钮调用 deleteCustomer 并显示成功消息', async () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    expect(deleteBtn).toBeTruthy()
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect(deleteCustomerFn).toHaveBeenCalledWith('c1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已删除')
    expect(loadFn).toHaveBeenCalled()
  })

  it('删除失败时显示错误消息', async () => {
    deleteCustomerFn.mockRejectedValueOnce(new Error('网络错误'))
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('网络错误')
  })

  it('删除失败时非 Error 对象显示默认错误消息', async () => {
    deleteCustomerFn.mockRejectedValueOnce('some string')
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('删除失败')
  })

  // ─────────────────────────────────────────────────────────────
  // 表单提交（新建 / 编辑 / 校验 / 错误）
  // ─────────────────────────────────────────────────────────────
  it('提交表单时名称为空显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    await flushPromises()
    // 名称留空
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('名称必填')
    expect(createCustomerFn).not.toHaveBeenCalled()
  })

  it('提交新建表单调用 createCustomer 并显示成功消息', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    await flushPromises()
    // 填写名称（第二个 NInput，第一个是编码）
    const inputs = wrapper.findAll('.n-input')
    await inputs[1].setValue('新客户')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(createCustomerFn).toHaveBeenCalledWith(expect.objectContaining({ name: '新客户' }))
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已创建')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    expect(loadFn).toHaveBeenCalled()
  })

  it('提交编辑表单调用 updateCustomer 并显示成功消息', async () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001', contact_name: '张三' }]
    const wrapper = mountView()
    const editBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('编辑'))
    await editBtn!.trigger('click')
    await flushPromises()
    // 修改名称
    const inputs = wrapper.findAll('.n-input')
    await inputs[1].setValue('修改后名称')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(updateCustomerFn).toHaveBeenCalledWith('c1', expect.objectContaining({ name: '修改后名称' }))
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已更新')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    expect(loadFn).toHaveBeenCalled()
  })

  it('提交表单失败时显示错误消息', async () => {
    createCustomerFn.mockRejectedValue(new Error('服务器错误'))
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    await flushPromises()
    const inputs = wrapper.findAll('.n-input')
    await inputs[1].setValue('新客户')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    await nextTick()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('服务器错误')
    expect((wrapper as any).__naive.message.success).not.toHaveBeenCalled()
    // 恢复默认实现，避免影响后续测试
    createCustomerFn.mockReset()
    createCustomerFn.mockImplementation(async () => ({}))
  })

  it('提交表单失败时非 Error 显示默认错误消息', async () => {
    createCustomerFn.mockRejectedValueOnce('boom')
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    await flushPromises()
    const inputs = wrapper.findAll('.n-input')
    await inputs[1].setValue('新客户')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('操作失败')
  })

  it('点击取消按钮关闭 Modal', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建客户'))
    await btn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text() === '取消')
    await cancelBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('点击 EmptyHint action 打开新建 Modal', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'EmptyHint' }).vm.$emit('action')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // 搜索 / 重置 / 批量删除
  // ─────────────────────────────────────────────────────────────
  it('触发 SearchFilterBar search 事件调用 handleSearch 与 load', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'SearchFilterBar' }).vm.$emit('search')
    await flushPromises()
    expect(handleSearchFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

  it('触发 SearchFilterBar reset 事件调用 handleReset 与 load', async () => {
    const wrapper = mountView()
    wrapper.findComponent({ name: 'SearchFilterBar' }).vm.$emit('reset')
    await flushPromises()
    expect(handleResetFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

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

  it('渲染数据行时显示操作按钮', () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    const actionBtns = wrapper.findAll('.ta-btn')
    const labels = actionBtns.map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '编辑', '删除']))
  })

  // ─────────────────────────────────────────────────────────────
  // 列渲染函数
  // ─────────────────────────────────────────────────────────────
  it('联系人列渲染 contact_name', () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001', contact_name: '张三' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('张三')
  })

  it('联系人为空时显示短横线', () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('-')
  })

  it('电话列渲染 contact_phone', () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001', contact_phone: '13800000000' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('13800000000')
  })

  it('地址列渲染 address', () => {
    listState.dataValue = [{ id: 'c1', name: '客户A', code: 'C001', address: '北京市朝阳区' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('北京市朝阳区')
  })

  // ─────────────────────────────────────────────────────────────
  // 批量删除回调执行
  // ─────────────────────────────────────────────────────────────
  it('批量删除执行回调调用 deleteCustomer', async () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    batchDeleteFn.mockImplementation(async (cb: (id: string) => Promise<void>) => {
      await cb('c1')
      await cb('c2')
    })
    const wrapper = mountView()
    const positiveBtn = wrapper.find('.n-popconfirm-positive')
    await positiveBtn.trigger('click')
    await flushPromises()
    expect(deleteCustomerFn).toHaveBeenCalledWith('c1')
    expect(deleteCustomerFn).toHaveBeenCalledWith('c2')
    expect(loadFn).toHaveBeenCalled()
  })
})
