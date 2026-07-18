import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NSpace, NInput, NModal, NForm, NFormItem } from 'naive-ui'
import ProductListView from './ProductListView.vue'

const { state, listFn, createFn, updateFn, deleteFn, pushFn, canEdit } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    total: 0,
    hasSelection: false,
    selectedCount: 0,
  },
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  canEdit: true,
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
}))

vi.mock('@/api/production', () => ({
  listProducts: (...args: any[]) => listFn(...args),
  createProduct: (...args: any[]) => createFn(...args),
  updateProduct: (...args: any[]) => updateFn(...args),
  deleteProduct: (...args: any[]) => deleteFn(...args),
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
    useWorkScope: () => ({ scopeParams: computed(() => ({})), isScoped: computed(() => false), label: computed(() => '') }),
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
      load: vi.fn(async () => {}),
      handlePageChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      clearSelection: vi.fn(),
      batchDelete: vi.fn(async () => true),
    }),
  }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canEditCapability: () => canEdit,
    canEdit: () => canEdit,
    canWorkflowAction: () => true,
    canApprove: () => false,
    roles: [],
    permissions: [],
    editRoute: () => null,
  }),
}))

vi.mock('@/config/displayLabels', () => ({
  formatUnit: (u: string) => u,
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
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NModal.name]: { props: ['show', 'title'], template: '<div v-if="show" class="n-modal"><slot /><slot name="action" /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ProductListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProductListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('产品主数据')
    expect(wrapper.text()).toContain('查看产品档案、BOM 组成及反向业务引用')
  })

  it('canEdit=true 时渲染新建产品按钮', () => {
    canEdit as any
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建产品'))
    expect(btn).toBeTruthy()
  })

  it('点击新建产品按钮打开表单弹窗', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建产品'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('渲染搜索框与搜索按钮', () => {
    const wrapper = mountView()
    expect(wrapper.find('.filter-bar .n-input').exists()).toBe(true)
    expect(wrapper.findAll('.n-button').some((b) => b.text().includes('搜索'))).toBe(true)
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 'p1', code: 'CP-001', name: '产品A', unit: '件' }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 1
    state.data = [{ id: 'p1', code: 'CP-001', name: '产品A', unit: '件' }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-bar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 1 项')
  })

  it('渲染 EntityCapabilityTags 子组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('挂载时通过 useScopeReload 注册 immediate 回调', async () => {
    const { useScopeReload } = await import('@/composables/useWorkScope')
    expect(useScopeReload).toHaveBeenCalled()
    mountView()
    await flushPromises()
    // useScopeReload 被调用时 immediate=true，触发一次 load（load 内部会调 listProducts）
    expect((useScopeReload as any).mock.calls.some((c: any[]) => c[1]?.immediate === true)).toBe(true)
  })

  it('提交表单时未填编码与名称提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductListView)
    ;(comp.vm as any).form = { code: '', name: '', spec: '', unit: '件', category: '' }
    await (comp.vm as any).submitForm()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('编码和名称必填')
    expect(createFn).not.toHaveBeenCalled()
  })

  it('提交表单成功时调用 createProduct 并显示成功消息', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductListView)
    ;(comp.vm as any).editingId = null
    ;(comp.vm as any).form = { code: 'CP-001', name: '产品A', spec: '', unit: '件', category: '' }
    await (comp.vm as any).submitForm()
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已创建')
  })
})
