import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NInput, NSpace, NModal, NForm, NFormItem, NPopconfirm,
} from 'naive-ui'
import MaterialListView from './MaterialListView.vue'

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
  listMaterials: (...args: any[]) => listFn(...args),
  createMaterial: (...args: any[]) => createFn(...args),
  updateMaterial: (...args: any[]) => updateFn(...args),
  deleteMaterial: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatUnit: (u: string) => u ?? '',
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
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(MaterialListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('MaterialListView', () => {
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
    expect(wrapper.text()).toContain('物料主数据')
    expect(wrapper.text()).toContain('采购、生产、库存共用物料编码')
  })

  it('渲染新建物料按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建物料'))
    expect(btn).toBeTruthy()
  })

  it('点击新建物料按钮打开新建弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建物料'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无物料')
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 'm1', code: 'M001', name: '物料A', spec: '10x10', unit: '件', category: '原料' }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 3
    state.data = [{ id: 'm1', code: 'M001', name: '物料A', spec: '10x10', unit: '件', category: '原料' }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 3 项')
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

  it('挂载时通过 useScopeReload 注册 immediate 回调', async () => {
    const { useScopeReload } = await import('@/composables/useWorkScope')
    expect(useScopeReload).toHaveBeenCalled()
    mountView()
    await flushPromises()
    expect((useScopeReload as any).mock.calls.some((c: any[]) => c[1]?.immediate === true)).toBe(true)
  })
})

describe('MaterialListView - CRUD 与交互', () => {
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
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    // 先通过 openEdit 设置一些值
    vm.openEdit({ id: 'm1', code: 'M001', name: '物料A', spec: '10x10', unit: 'kg', category: '原料' })
    expect(vm.showForm).toBe(true)
    expect(vm.editingId).toBe('m1')
    // 再调用 openCreate 重置
    vm.openCreate()
    expect(vm.editingId).toBe(null)
    expect(vm.form.code).toBe('')
    expect(vm.form.name).toBe('')
    expect(vm.form.spec).toBe('')
    expect(vm.form.unit).toBe('件')
    expect(vm.form.category).toBe('')
    expect(vm.showForm).toBe(true)
  })

  it('openEdit 加载行数据填入表单', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 'm2', code: 'M002', name: '物料B', spec: '20x20', unit: '件', category: '成品' })
    expect(vm.editingId).toBe('m2')
    expect(vm.form.code).toBe('M002')
    expect(vm.form.name).toBe('物料B')
    expect(vm.form.spec).toBe('20x20')
    expect(vm.form.unit).toBe('件')
    expect(vm.form.category).toBe('成品')
    expect(vm.showForm).toBe(true)
  })

  it('openEdit 处理 spec 和 category 为 null 的情况', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 'm3', code: 'M003', name: '物料C', spec: null, unit: '套', category: null })
    expect(vm.form.spec).toBe('')
    expect(vm.form.category).toBe('')
  })

  it('submitForm 新建模式调用 createMaterial', async () => {
    createFn.mockResolvedValue({ data: { id: 'new-m' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'NEW001'
    vm.form.name = '新物料'
    await vm.submitForm()
    await flushPromises()
    expect(createFn).toHaveBeenCalledWith(expect.objectContaining({ code: 'NEW001', name: '新物料' }))
    expect(updateFn).not.toHaveBeenCalled()
    expect(vm.showForm).toBe(false)
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('submitForm 编辑模式调用 updateMaterial', async () => {
    updateFn.mockResolvedValue({ data: {} })
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 'm-edit', code: 'E001', name: '原物料', spec: '', unit: '件', category: '' })
    vm.form.name = '更新后物料'
    await vm.submitForm()
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('m-edit', expect.objectContaining({ name: '更新后物料' }))
    expect(createFn).not.toHaveBeenCalled()
    expect(vm.showForm).toBe(false)
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('submitForm 编码或名称为空时显示警告不保存', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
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
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'ERR001'
    vm.form.name = '错误物料'
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('创建失败')
    expect(vm.showForm).toBe(true)
  })

  it('submitForm 编辑失败时显示错误消息', async () => {
    updateFn.mockRejectedValue(new Error('更新失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openEdit({ id: 'm-fail', code: 'F001', name: '物料', spec: '', unit: '件', category: '' })
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('更新失败')
  })

  it('submitForm 非 Error 异常显示默认消息', async () => {
    createFn.mockRejectedValue('字符串错误')
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'X'
    vm.form.name = 'Y'
    await vm.submitForm()
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('保存失败')
  })

  it('handleDelete 成功时调用 deleteMaterial 并重新加载', async () => {
    deleteFn.mockResolvedValue({ data: {} })
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-1', code: 'D1', name: '删除物料', unit: '件' })
    await flushPromises()
    expect(deleteFn).toHaveBeenCalledWith('del-1')
    expect(wrapper.__naive!.message.success).toHaveBeenCalledWith('已删除')
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('handleDelete 失败时显示错误消息', async () => {
    deleteFn.mockRejectedValue(new Error('删除失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-2', code: 'D2', name: '物料', unit: '件' })
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('handleDelete 非 Error 异常显示默认消息', async () => {
    deleteFn.mockRejectedValue(null)
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    await vm.handleDelete({ id: 'del-3', code: 'D3', name: '物料', unit: '件' })
    await flushPromises()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('handleBatchDelete 调用 batchDelete 并重新加载', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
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
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.onSearch()
    expect(state.handleSearchFn).toHaveBeenCalled()
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('点击取消按钮关闭模态框', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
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
    const comp = wrapper.findComponent(MaterialListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.code = 'BTN001'
    vm.form.name = '按钮物料'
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
    const comp = wrapper.findComponent(MaterialListView)
    expect((comp.vm as any).showForm).toBe(true)
  })
})

describe('MaterialListView - 列定义 render 函数', () => {
  it('unit 列 render 调用 formatUnit', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const columns = (comp.vm as any).columns as any[]
    const unitCol = columns.find((c) => c.key === 'unit')
    expect(unitCol).toBeDefined()
    expect(unitCol.render({ unit: '件' })).toBe('件')
    expect(unitCol.render({ unit: 'kg' })).toBe('kg')
  })

  it('actions 列 render 返回 TableActions VNode 含 detail/edit/delete 处理器', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const columns = (comp.vm as any).columns as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    expect(actionsCol).toBeDefined()
    const row = { id: 'act-1', code: 'A1', name: '物料', unit: '件' }
    const vnode = actionsCol.render(row)
    expect(vnode).toBeTruthy()
    // 验证 actions 属性存在且包含三个操作
    const actions = vnode.props.actions
    expect(actions).toHaveLength(3)
    const keys = actions.map((a: any) => a.key)
    expect(keys).toContain('detail')
    expect(keys).toContain('edit')
    expect(keys).toContain('delete')
    // 验证 detail handler 调用 router.push
    const detailAction = actions.find((a: any) => a.key === 'detail')
    detailAction.handler(row)
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-material-detail', params: { id: 'act-1' } })
  })

  it('actions 列 detail handler 可被调用', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(MaterialListView)
    const columns = (comp.vm as any).columns as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const row = { id: 'detail-test', code: 'D1', name: 'N', unit: '件' }
    const vnode = actionsCol.render(row)
    const detailAction = vnode.props.actions.find((a: any) => a.key === 'detail')
    detailAction.handler(row)
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-material-detail', params: { id: 'detail-test' } })
  })
})
