import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NInput, NTag, NSpace, NModal, NForm, NFormItem, NInputNumber, NSelect, NPopconfirm,
} from 'naive-ui'
import SupplierListView from './SupplierListView.vue'

const { state, listFn, createFn, updateFn, deleteFn, pushFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    total: 0,
    hasSelection: false,
    selectedCount: 0,
    isScoped: false,
    loadFn: vi.fn(async () => {}),
    handleSearchFn: vi.fn(),
    batchDeleteFn: vi.fn(async () => true),
  },
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
  useRoute: () => ({ params: {}, query: {} }),
}))

vi.mock('@/api/purchase', () => ({
  listSuppliers: (...args: any[]) => listFn(...args),
  createSupplier: (...args: any[]) => createFn(...args),
  updateSupplier: (...args: any[]) => updateFn(...args),
  deleteSupplier: (...args: any[]) => deleteFn(...args),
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
      searchKeyword: ref(''),
      load: state.loadFn,
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleSearch: state.handleSearchFn,
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      clearSelection: vi.fn(),
      batchDelete: state.batchDeleteFn,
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
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInputNumber.name]: { props: ['value', 'min', 'max', 'step'], template: '<input class="n-input-number" type="number" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(SupplierListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('SupplierListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    state.loadFn.mockClear()
    state.handleSearchFn.mockClear()
    state.batchDeleteFn.mockClear()
    state.batchDeleteFn.mockResolvedValue(true)
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('供应商管理')
    expect(wrapper.text()).toContain('维护供应商主数据，供采购单引用')
  })

  it('渲染新建供应商按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建供应商'))
    expect(btn).toBeTruthy()
  })

  it('点击新建供应商按钮打开新建弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建供应商'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无供应商')
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 's1', code: 'S001', name: '供应商A', status: 'active', rating: 4.5 }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.data = [{ id: 's1', code: 'S001', name: '供应商A', status: 'active', rating: 4.5 }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('渲染搜索框与搜索按钮', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-input').exists()).toBe(true)
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('搜索'))
    expect(searchBtn).toBeTruthy()
  })

  it('点击新建采购单按钮跳转创建页', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建采购单'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-orders-create' })
  })

  it('挂载时通过 useScopeReload 注册 immediate 回调', async () => {
    const { useScopeReload } = await import('@/composables/useWorkScope')
    expect(useScopeReload).toHaveBeenCalled()
    mountView()
    await flushPromises()
    expect((useScopeReload as any).mock.calls.some((c: any[]) => c[1]?.immediate === true)).toBe(true)
  })
})

describe('SupplierListView - CRUD 与交互', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    state.loadFn.mockClear()
    state.handleSearchFn.mockClear()
    state.batchDeleteFn.mockClear()
    state.batchDeleteFn.mockResolvedValue(true)
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
  })

  it('openCreate 重置表单并打开模态框', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    // 先通过 openEdit 设置值
    vm.openEdit({ id: 's1', code: 'S001', name: '供应商A', contact_name: '张三', contact_phone: '13800000000', contact_email: 'a@b.com', address: '地址', rating: 4.5, status: 'active' })
    expect(vm.showForm).toBe(true)
    expect(vm.editingId).toBe('s1')
    // 再调用 openCreate 重置
    vm.openCreate()
    expect(vm.editingId).toBe(null)
    expect(vm.form.code).toBe('')
    expect(vm.form.name).toBe('')
    expect(vm.form.contact_name).toBe('')
    expect(vm.form.contact_phone).toBe('')
    expect(vm.form.contact_email).toBe('')
    expect(vm.form.address).toBe('')
    expect(vm.form.rating).toBe(4.0)
    expect(vm.form.status).toBe('active')
    expect(vm.showForm).toBe(true)
  })

  it('openEdit 加载行数据填入表单', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 's2', code: 'S002', name: '供应商B', contact_name: '李四', contact_phone: '13900000000', contact_email: 'b@c.com', address: '地址B', rating: 3.5, status: 'inactive' })
    expect(vm.editingId).toBe('s2')
    expect(vm.form.code).toBe('S002')
    expect(vm.form.name).toBe('供应商B')
    expect(vm.form.contact_name).toBe('李四')
    expect(vm.form.contact_phone).toBe('13900000000')
    expect(vm.form.contact_email).toBe('b@c.com')
    expect(vm.form.address).toBe('地址B')
    expect(vm.form.rating).toBe(3.5)
    expect(vm.form.status).toBe('inactive')
    expect(vm.showForm).toBe(true)
  })

  it('openEdit 处理 null 字段使用默认值', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 's3', code: 'S003', name: '供应商C', contact_name: null, contact_phone: null, contact_email: null, address: null, rating: null, status: 'active' })
    expect(vm.form.contact_name).toBe('')
    expect(vm.form.contact_phone).toBe('')
    expect(vm.form.contact_email).toBe('')
    expect(vm.form.address).toBe('')
    expect(vm.form.rating).toBe(4)
  })

  it('submitForm 新建模式调用 createSupplier', async () => {
    createFn.mockResolvedValue({ data: { id: 'new-s' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'NEW_S'
    vm.form.name = '新供应商'
    await vm.submitForm()
    await flushPromises()
    expect(createFn).toHaveBeenCalledWith(expect.objectContaining({ code: 'NEW_S', name: '新供应商' }))
    expect(updateFn).not.toHaveBeenCalled()
    expect(vm.showForm).toBe(false)
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('submitForm 编辑模式调用 updateSupplier', async () => {
    updateFn.mockResolvedValue({ data: {} })
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 's-edit', code: 'E001', name: '原供应商', contact_name: '', contact_phone: '', contact_email: '', address: '', rating: 4, status: 'active' })
    vm.form.name = '更新后供应商'
    await vm.submitForm()
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('s-edit', expect.objectContaining({ name: '更新后供应商' }))
    expect(createFn).not.toHaveBeenCalled()
    expect(vm.showForm).toBe(false)
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('submitForm 编码或名称为空时显示警告不保存', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = ''
    vm.form.name = ''
    await vm.submitForm()
    expect(createFn).not.toHaveBeenCalled()
    expect(updateFn).not.toHaveBeenCalled()
    expect(vm.showForm).toBe(true)
    expect(wrapper.__naive!.message.warning).toHaveBeenCalledWith('编码和名称必填')
  })

  it('submitForm 创建失败时显示错误消息', async () => {
    createFn.mockRejectedValue(new Error('创建失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'ERR_S'
    vm.form.name = '错误供应商'
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('创建失败')
    expect(vm.showForm).toBe(true)
  })

  it('submitForm 编辑失败时显示错误消息', async () => {
    updateFn.mockRejectedValue(new Error('更新失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 's-fail', code: 'F001', name: '供应商', contact_name: '', contact_phone: '', contact_email: '', address: '', rating: 4, status: 'active' })
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('更新失败')
  })

  it('submitForm 非 Error 异常显示默认消息', async () => {
    createFn.mockRejectedValue('字符串错误')
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'X'
    vm.form.name = 'Y'
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('操作失败')
  })

  it('handleDelete 成功时调用 deleteSupplier 并重新加载', async () => {
    deleteFn.mockResolvedValue({ data: {} })
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-1', code: 'D1', name: '删除供应商', status: 'active' })
    await flushPromises()
    expect(deleteFn).toHaveBeenCalledWith('del-1')
    expect(wrapper.__naive!.message.success).toHaveBeenCalledWith('已删除')
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('handleDelete 失败时显示错误消息', async () => {
    deleteFn.mockRejectedValue(new Error('删除失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-2', code: 'D2', name: '供应商', status: 'active' })
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('handleDelete 非 Error 异常显示默认消息', async () => {
    deleteFn.mockRejectedValue(null)
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-3', code: 'D3', name: '供应商', status: 'active' })
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('handleBatchDelete 调用 batchDelete 并重新加载', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    await vm.handleBatchDelete()
    await flushPromises()
    expect(state.batchDeleteFn).toHaveBeenCalled()
    const [callback] = state.batchDeleteFn.mock.calls[0]
    expect(typeof callback).toBe('function')
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('onSearch 调用 handleSearch 和 load', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.onSearch()
    expect(state.handleSearchFn).toHaveBeenCalled()
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('点击取消按钮关闭模态框', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    await wrapper.vm.$nextTick()
    expect(vm.showForm).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().trim() === '取消')
    await cancelBtn!.trigger('click')
    expect(vm.showForm).toBe(false)
  })

  it('点击保存按钮触发 submitForm', async () => {
    createFn.mockResolvedValue({ data: { id: 'new' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'BTN_S'
    vm.form.name = '按钮供应商'
    await wrapper.vm.$nextTick()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
  })

  it('点击搜索按钮触发 onSearch', async () => {
    const wrapper = mountView()
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('搜索'))
    await searchBtn!.trigger('click')
    await flushPromises()
    expect(state.handleSearchFn).toHaveBeenCalled()
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('EmptyHint 的 action 事件触发 openCreate', async () => {
    const wrapper = mountView()
    const emptyHint = wrapper.findComponent({ name: 'EmptyHint' })
    expect(emptyHint.exists()).toBe(true)
    await emptyHint.vm.$emit('action')
    await flushPromises()
    const comp = wrapper.findComponent(SupplierListView)
    expect((comp.vm as any).showForm).toBe(true)
  })
})

describe('SupplierListView - 列定义 render 函数', () => {
  it('rating 列 render 返回评分字符串', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const columns = (comp.vm as any).columns as any[]
    const ratingCol = columns.find((c) => c.key === 'rating')
    expect(ratingCol).toBeDefined()
    expect(ratingCol.render({ rating: 4.5 })).toBe('4.5')
    expect(ratingCol.render({ rating: 3.0 })).toBe('3.0')
  })

  it('rating 列 render 无评分时返回"-"', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const columns = (comp.vm as any).columns as any[]
    const ratingCol = columns.find((c) => c.key === 'rating')
    expect(ratingCol.render({ rating: null })).toBe('-')
    expect(ratingCol.render({ rating: undefined })).toBe('-')
  })

  it('status 列 render 返回 NTag VNode', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const columns = (comp.vm as any).columns as any[]
    const statusCol = columns.find((c) => c.key === 'status')
    expect(statusCol).toBeDefined()
    const vnode = statusCol.render({ status: 'active' })
    expect(vnode).toBeTruthy()
    expect(typeof vnode).toBe('object')
  })

  it('status 列 render inactive 状态也返回 VNode', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const columns = (comp.vm as any).columns as any[]
    const statusCol = columns.find((c) => c.key === 'status')
    const vnode = statusCol.render({ status: 'inactive' })
    expect(vnode).toBeTruthy()
  })

  it('actions 列 render 返回 TableActions VNode 含 detail/edit/delete', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const columns = (comp.vm as any).columns as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    expect(actionsCol).toBeDefined()
    const row = { id: 'act-1', code: 'A1', name: '供应商', status: 'active' }
    const vnode = actionsCol.render(row)
    expect(vnode).toBeTruthy()
    const actions = vnode.props.actions
    expect(actions).toHaveLength(3)
    const keys = actions.map((a: any) => a.key)
    expect(keys).toContain('detail')
    expect(keys).toContain('edit')
    expect(keys).toContain('delete')
    // 验证 detail handler 调用 router.push
    const detailAction = actions.find((a: any) => a.key === 'detail')
    detailAction.handler(row)
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-supplier-detail', params: { id: 'act-1' } })
  })

  it('statusOptions 包含启用和停用选项', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(SupplierListView)
    const vm = comp.vm as any
    expect(vm.statusOptions).toHaveLength(2)
    const values = vm.statusOptions.map((o: any) => o.value)
    expect(values).toContain('active')
    expect(values).toContain('inactive')
  })
})
