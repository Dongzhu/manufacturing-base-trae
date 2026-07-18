import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NTag, NSpace, NInput } from 'naive-ui'
import BOMListView from './BOMListView.vue'

const { state, listProductsFn, listBOMsFn, deleteFn, pushFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    boms: [] as any[],
    hasSelection: false,
    selectedCount: 0,
    isScoped: false,
    scopeLabel: '',
    products: [{ id: 'p1', name: '产品A' }],
    bomsByProduct: {} as Record<string, any[]>,
  },
  listProductsFn: vi.fn(async () => ({ data: { items: state.products, total: state.products.length } })),
  listBOMsFn: vi.fn(async (id: string) => ({ data: state.bomsByProduct[id] ?? [] })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
}))

vi.mock('@/api/production', () => ({
  listProducts: (...args: any[]) => listProductsFn(...args),
  listBOMs: (...args: any[]) => listBOMsFn(...args),
  deleteBOM: (...args: any[]) => deleteFn(...args),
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
      label: computed(() => state.scopeLabel),
    }),
    useScopeReload: vi.fn((cb: any, opts?: any) => {
      if (opts?.immediate) cb()
    }),
  }
})

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(state.loading),
      data: ref(state.boms),
      total: ref(state.boms.length),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      searchKeyword: ref(''),
      load: vi.fn(async () => {}),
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
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
}

function mountView() {
  return mountWithPlugins(BOMListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('BOMListView', () => {
  beforeEach(() => {
    state.loading = false
    state.boms = []
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    state.scopeLabel = ''
    state.products = [{ id: 'p1', name: '产品A' }]
    state.bomsByProduct = {}
    listProductsFn.mockClear()
    listBOMsFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('BOM管理')
    expect(wrapper.text()).toContain('产品物料清单，定义产品组成结构')
  })

  it('isScoped=true 时渲染作用域副标题', () => {
    state.isScoped = true
    state.scopeLabel = '项目A'
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前视图：项目A')
  })

  it('渲染新建BOM按钮跳转产品列表', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建BOM'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'production-products' })
  })

  it('渲染搜索框与搜索按钮', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-input').exists()).toBe(true)
    expect(wrapper.findAll('.n-button').some((b) => b.text().includes('搜索'))).toBe(true)
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无BOM')
  })

  it('有数据时渲染 NDataTable', () => {
    state.boms = [{ id: 'b1', product_id: 'p1', version: '1.0', is_active: true, items: [] }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 3
    state.boms = [{ id: 'b1', product_id: 'p1', version: '1.0', is_active: true }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-bar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 3 项')
  })

  it('渲染 ImportExportToolbar 子组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
  })

  it('渲染筛选栏 filter-bar', () => {
    const wrapper = mountView()
    expect(wrapper.find('.filter-bar').exists()).toBe(true)
  })
})
