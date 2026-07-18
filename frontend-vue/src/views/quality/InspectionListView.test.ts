import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NTag, NSpace, NPopconfirm,
} from 'naive-ui'
import InspectionListView from './InspectionListView.vue'

const { state, listFn, listTemplatesFn, createFn, deleteFn, parseSchemaFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    total: 0,
    hasSelection: false,
    selectedCount: 0,
    isScoped: false,
    templates: [{ id: 't1', template_name: 'IQC模板', template_code: 'IQC001', template_type: 'IQC', schema_definition: { fields: [] } }],
  },
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listTemplatesFn: vi.fn(async () => ({ data: state.templates })),
  createFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  parseSchemaFn: vi.fn(() => ({ fields: [] })),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), back: vi.fn() }),
  useRoute: () => ({ params: {}, query: {} }),
}))

vi.mock('@/api/quality', async () => {
  const { INSPECTION_RESULT } = await vi.importActual<typeof import('@/api/quality')>('@/api/quality')
  return {
    INSPECTION_RESULT,
    listInspections: (...args: any[]) => listFn(...args),
    listTemplates: (...args: any[]) => listTemplatesFn(...args),
    createInspection: (...args: any[]) => createFn(...args),
    deleteInspection: (...args: any[]) => deleteFn(...args),
    parseSchema: (...args: any[]) => parseSchemaFn(...args),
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
vi.mock('@/components/DynamicSchemaForm.vue', () => ({
  default: { name: 'DynamicSchemaForm', props: ['schema', 'modelValue'], template: '<div class="dynamic-schema-form-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: { props: ['data', 'loading', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(InspectionListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('InspectionListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.isScoped = false
    state.templates = [{ id: 't1', template_name: 'IQC模板', template_code: 'IQC001', template_type: 'IQC', schema_definition: { fields: [] } }]
    listFn.mockClear()
    listTemplatesFn.mockClear()
    createFn.mockClear()
    deleteFn.mockClear()
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('质量检验')
    expect(wrapper.text()).toContain('IQC/IPQC 来料与过程检验管理')
  })

  it('isScoped=true 时渲染工作上下文副标题', () => {
    state.isScoped = true
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前工作上下文内的检验记录')
  })

  it('渲染新建检验按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建检验'))
    expect(btn).toBeTruthy()
  })

  it('渲染检验模板按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('检验模板'))
    expect(btn).toBeTruthy()
  })

  it('点击新建检验按钮打开新建弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建检验'))!
    await btn.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空数据时显示 EmptyHint', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无检验记录')
  })

  it('有数据时渲染 NDataTable', () => {
    state.data = [{ id: 'i1', inspection_no: 'INSP-001', inspection_type: 'IQC', result: 'pass', defect_count: 0 }]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.data = [{ id: 'i1', inspection_no: 'INSP-001', inspection_type: 'IQC', result: 'pending' }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('挂载时通过 useScopeReload 注册 immediate 回调', async () => {
    const { useScopeReload } = await import('@/composables/useWorkScope')
    expect(useScopeReload).toHaveBeenCalled()
    mountView()
    await flushPromises()
    expect((useScopeReload as any).mock.calls.some((c: any[]) => c[1]?.immediate === true)).toBe(true)
  })
})
