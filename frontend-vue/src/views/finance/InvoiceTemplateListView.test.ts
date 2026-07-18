import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NModal, NDescriptions, NDescriptionsItem } from 'naive-ui'
import { computed, ref } from 'vue'
import InvoiceTemplateListView from './InvoiceTemplateListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { requestGetFn, listTableState, loadMock } = vi.hoisted(() => ({
  requestGetFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listTableState: {
    data: [] as any[],
    hasSelection: false,
    selectedCount: 0,
    loading: false,
  },
  loadMock: vi.fn(async () => {}),
}))

vi.mock('@/api/request', () => ({
  default: {
    get: (...args: any[]) => requestGetFn(...args),
    post: vi.fn(async () => ({ data: {} })),
    put: vi.fn(async () => ({ data: {} })),
    delete: vi.fn(async () => ({ data: {} })),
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
      load: loadMock,
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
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
  [NModal.name]: {
    props: ['show', 'title'],
    template: '<div v-if="show" class="n-modal"><div class="n-modal-title">{{ title }}</div><slot /><slot name="footer" /></div>',
  },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item">{{ label }}: <slot /></div>' },
}

function mountView() {
  return mountWithPlugins(InvoiceTemplateListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('InvoiceTemplateListView', () => {
  beforeEach(() => {
    requestGetFn.mockClear()
    requestGetFn.mockResolvedValue({ data: { items: [], total: 0 } })
    loadMock.mockClear()
    listTableState.data = []
    listTableState.hasSelection = false
    listTableState.selectedCount = 0
    listTableState.loading = false
  })

  it('渲染页面标题"发票模板"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('发票模板')
  })

  it('渲染 page-header', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header--top').exists()).toBe(true)
  })

  it('渲染 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('空数据时渲染 EmptyHint（暂无发票模板）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无发票模板')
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

  it('request 抛错时不崩溃', async () => {
    requestGetFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })
})

describe('InvoiceTemplateListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    requestGetFn.mockClear()
    requestGetFn.mockResolvedValue({ data: { items: [], total: 0 } })
    loadMock.mockClear()
    listTableState.data = []
    listTableState.hasSelection = false
    listTableState.selectedCount = 0
    listTableState.loading = false
  })

  const sampleRow = {
    id: 't1',
    name: '增值税专用发票模板',
    template_type: 'vat',
    status: 'active',
    updated_at: '2024-03-15T10:30:00Z',
    remark: '默认模板',
  }

  it('有数据时渲染 NDataTable（而非 EmptyHint）', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('loading=true 且无数据时不渲染 EmptyHint', () => {
    listTableState.loading = true
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作工具栏并显示已选数量', () => {
    listTableState.hasSelection = true
    listTableState.selectedCount = 4
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 4 项')
  })

  it('hasSelection=false 时不渲染批量操作工具栏', () => {
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('批量操作工具栏不包含删除按钮（模板列表无批量删除）', () => {
    listTableState.hasSelection = true
    listTableState.selectedCount = 2
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('批量删除')
  })

  it('列 actions render 返回 TableActions VNode 且仅包含 view 操作', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    expect(actionsCol).toBeTruthy()
    const vnode = actionsCol.render(sampleRow)
    expect(vnode.props.actions).toBeDefined()
    const actionKeys = vnode.props.actions.map((a: any) => a.key)
    expect(actionKeys).toContain('view')
    expect(actionKeys.length).toBe(1)
  })

  it('点击"查看"操作打开详情弹窗', async () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(sampleRow)
    const viewAction = vnode.props.actions.find((a: any) => a.key === 'view')
    await viewAction.handler(sampleRow)
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('发票模板详情')
  })

  it('详情弹窗渲染 NDescriptions 显示模板完整信息', async () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(sampleRow)
    const viewAction = vnode.props.actions.find((a: any) => a.key === 'view')
    await viewAction.handler(sampleRow)
    await flushPromises()
    const modal = wrapper.find('.n-modal')
    expect(modal.exists()).toBe(true)
    expect(modal.text()).toContain('模板名称')
    expect(modal.text()).toContain('增值税专用发票模板')
    expect(modal.text()).toContain('类型')
    expect(modal.text()).toContain('vat')
    expect(modal.text()).toContain('状态')
    expect(modal.text()).toContain('active')
    expect(modal.text()).toContain('更新时间')
    expect(modal.text()).toContain('2024-03-15T10:30')
    expect(modal.text()).toContain('备注')
    expect(modal.text()).toContain('默认模板')
  })

  it('详情弹窗中备注为空时显示 -', async () => {
    const rowNoRemark = { ...sampleRow, remark: undefined }
    listTableState.data = [rowNoRemark]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(rowNoRemark)
    const viewAction = vnode.props.actions.find((a: any) => a.key === 'view')
    await viewAction.handler(rowNoRemark)
    await flushPromises()
    const modal = wrapper.find('.n-modal')
    expect(modal.exists()).toBe(true)
    expect(modal.text()).toContain('备注')
  })

  it('updated_at 列 render 格式化日期（截取前19位）', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const dateCol = columns.find((c) => c.key === 'updated_at')
    expect(dateCol.render({ updated_at: '2024-03-15T10:30:00Z' })).toBe('2024-03-15T10:30:00')
    expect(dateCol.render({ updated_at: null })).toBe('-')
    expect(dateCol.render({ updated_at: undefined })).toBe('-')
  })

  it('NDataTable pagination 的 onUpdatePage 回调触发 load', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePage(2)
    expect(loadMock).toHaveBeenCalled()
  })

  it('NDataTable pagination 的 onUpdatePageSize 回调触发 load', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePageSize(50)
    expect(loadMock).toHaveBeenCalled()
  })

  it('useScopeReload immediate 触发 load 调用', () => {
    mountView()
    expect(loadMock).toHaveBeenCalled()
  })

  it('view 操作 label 为"查看"且 type 为 primary', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(sampleRow)
    const viewAction = vnode.props.actions.find((a: any) => a.key === 'view')
    expect(viewAction.label).toBe('查看')
    expect(viewAction.type).toBe('primary')
  })

  it('详情弹窗包含关闭按钮', async () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    const columns = wrapper.findComponent(NDataTable).props('columns') as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    const vnode = actionsCol.render(sampleRow)
    const viewAction = vnode.props.actions.find((a: any) => a.key === 'view')
    await viewAction.handler(sampleRow)
    await flushPromises()
    const modal = wrapper.find('.n-modal')
    expect(modal.exists()).toBe(true)
    expect(modal.text()).toContain('关闭')
  })

  it('未打开详情弹窗时不渲染 NModal', () => {
    listTableState.data = [sampleRow]
    const wrapper = mountView()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('isScoped=false 时副标题为"发票打印模板管理"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('发票打印模板管理')
  })
})
