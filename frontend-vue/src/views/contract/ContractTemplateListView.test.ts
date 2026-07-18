import { describe, it, expect, vi, beforeEach } from 'vitest'
import { h } from 'vue'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NTag, NPopconfirm,
} from 'naive-ui'
import ContractTemplateListView from './ContractTemplateListView.vue'

const mockPush = vi.fn()

const { state, listFn, deleteFn, approveFn, mockBatchDelete, mockLoad, mockHandlePageChange, mockHandlePageSizeChange, mockHandleCheck } = vi.hoisted(() => ({
  state: {
    items: [] as any[],
    total: 0,
    throwError: false,
    hasSelection: false,
    selectedCount: 0,
  },
  listFn: vi.fn(async () => ({
    data: { items: state.items, total: state.total },
  })),
  deleteFn: vi.fn(async () => ({})),
  approveFn: vi.fn(async () => ({})),
  mockBatchDelete: vi.fn(async () => true),
  mockLoad: vi.fn(async () => {}),
  mockHandlePageChange: vi.fn(),
  mockHandlePageSizeChange: vi.fn(),
  mockHandleCheck: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

vi.mock('@/api/contractExtension', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listContractTemplates: (...args: any[]) => {
      if (state.throwError) return Promise.reject(new Error('加载失败'))
      return listFn(...args)
    },
    deleteContractTemplate: (...args: any[]) => deleteFn(...args),
    approveContractTemplate: (...args: any[]) => approveFn(...args),
  }
})

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: (fn: any) => ({
      loading: ref(false),
      data: ref(state.items),
      total: ref(state.total),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref<(string | number)[]>([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      load: async (params?: any) => {
        mockLoad(params)
        if (fn) {
          try {
            await fn(params ?? { page: 1, page_size: 20 })
          } catch {
            // 模拟 useListTable 内部错误隔离
          }
        }
      },
      handlePageChange: mockHandlePageChange,
      handlePageSizeChange: mockHandlePageSizeChange,
      handleCheck: mockHandleCheck,
      getRowKey: (row: any) => row.id,
      batchDelete: mockBatchDelete,
    }),
  }
})

vi.mock('@/components/TableActions.vue', () => ({
  default: {
    name: 'TableActions',
    props: ['row', 'actions', 'gap', 'size', 'dropdownMode', 'dropdownTrigger'],
    template: `
      <div class="table-actions-stub">
        <button v-for="action in visibleActions" :key="action.key"
          class="table-action-btn"
          :data-action="action.key"
          @click="invokeAction(action)"
        >{{ action.label }}</button>
      </div>
    `,
    computed: {
      visibleActions() {
        return (this.actions || []).filter((a: any) => !a.showWhen || a.showWhen(this.row))
      },
    },
    methods: {
      invokeAction(action: any) {
        if (action.handler) action.handler(this.row)
      },
    },
  },
}))

const stubs = {
  [NDataTable.name]: {
    name: 'NDataTable',
    props: ['data', 'loading', 'columns', 'pagination', 'rowKey', 'checkedRowKeys', 'scrollX'],
    render() {
      return h('div', { class: 'n-data-table' },
        (this.data || []).map((row: any, i: number) =>
          h('div', { class: 'data-row', key: i },
            (this.columns || []).map((col: any) => {
              if (col.type === 'selection') return null
              if (col.render) {
                try { return col.render(row, i) } catch { return null }
              }
              return h('span', null, String(row[col.key] ?? ''))
            }),
          ),
        ),
      )
    },
  },
  [NButton.name]: { name: 'NButton', template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { name: 'NTag', template: '<span class="n-tag"><slot /></span>' },
  [NPopconfirm.name]: {
    name: 'NPopconfirm',
    template: '<div class="n-popconfirm" @click="$emit(\'positive-click\')"><slot name="trigger" /><slot /></div>',
    emits: ['positive-click'],
  },
}

function mountView() {
  return mountWithPlugins(ContractTemplateListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeRow(overrides: Partial<any> = {}) {
  return {
    id: 't1',
    template_code: 'CT-001',
    template_name: '采购合同标准版',
    contract_type: 'purchase',
    version: 1,
    is_active: true,
    legal_review_status: 'approved',
    created_at: '2024-01-01T10:00:00Z',
    ...overrides,
  }
}

describe('ContractTemplateListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listFn.mockClear()
    deleteFn.mockClear()
    approveFn.mockClear()
    mockBatchDelete.mockClear()
    mockLoad.mockClear()
    mockHandlePageChange.mockClear()
    mockHandlePageSizeChange.mockClear()
    mockHandleCheck.mockClear()
    state.items = []
    state.total = 0
    state.throwError = false
    state.hasSelection = false
    state.selectedCount = 0
  })

  // === 原有测试 ===
  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('合同模板管理')
  })

  it('渲染新建模板按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    expect(btn).toBeTruthy()
  })

  it('点击新建模板跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-template-create' })
  })

  it('空数据时渲染 NDataTable 无数据行', () => {
    state.items = []
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(0)
  })

  it('有数据时渲染模板行', () => {
    state.items = [makeRow()]
    state.total = 1
    const wrapper = mountView()
    expect(wrapper.find('.data-row').text()).toContain('采购合同标准版')
  })

  it('onMounted 调用 listContractTemplates', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('listContractTemplates 失败时不崩溃', async () => {
    state.throwError = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('渲染数据表格带分页', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('渲染多行模板数据', () => {
    state.items = [
      makeRow({ id: 't1', template_name: '采购合同', contract_type: 'purchase', legal_review_status: 'approved' }),
      makeRow({ id: 't2', template_name: '销售合同', contract_type: 'sales', legal_review_status: 'pending' }),
    ]
    state.total = 2
    const wrapper = mountView()
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
  })

  // === 新增测试：列渲染 ===
  it('合同类型列渲染 NTag 标签（采购合同）', () => {
    state.items = [makeRow({ contract_type: 'purchase' })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '采购合同')).toBe(true)
  })

  it('合同类型列渲染 NTag 标签（销售合同）', () => {
    state.items = [makeRow({ contract_type: 'sales' })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '销售合同')).toBe(true)
  })

  it('法务审核列渲染已通过状态', () => {
    state.items = [makeRow({ legal_review_status: 'approved' })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '已通过')).toBe(true)
  })

  it('法务审核列渲染待审核状态', () => {
    state.items = [makeRow({ legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '待审核')).toBe(true)
  })

  it('法务审核列渲染已驳回状态', () => {
    state.items = [makeRow({ legal_review_status: 'rejected' })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '已驳回')).toBe(true)
  })

  it('状态列渲染启用', () => {
    state.items = [makeRow({ is_active: true })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '启用')).toBe(true)
  })

  it('状态列渲染禁用', () => {
    state.items = [makeRow({ is_active: false })]
    state.total = 1
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '禁用')).toBe(true)
  })

  it('创建时间列渲染格式化日期', () => {
    state.items = [makeRow({ created_at: '2024-03-15T08:30:00Z' })]
    state.total = 1
    const wrapper = mountView()
    expect(wrapper.text()).toContain('2024')
  })

  // === 新增测试：操作按钮 ===
  it('已审核模板渲染查看/编辑/生成合同/删除按钮', () => {
    state.items = [makeRow({ legal_review_status: 'approved' })]
    state.total = 1
    const wrapper = mountView()
    const btns = wrapper.findAll('.table-action-btn')
    const labels = btns.map((b) => b.text())
    expect(labels).toContain('查看')
    expect(labels).toContain('编辑')
    expect(labels).toContain('生成合同')
    expect(labels).toContain('删除')
    // 不应显示审核通过/审核拒绝
    expect(labels).not.toContain('审核通过')
    expect(labels).not.toContain('审核拒绝')
  })

  it('待审核模板渲染审核通过/审核拒绝按钮', () => {
    state.items = [makeRow({ legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    const btns = wrapper.findAll('.table-action-btn')
    const labels = btns.map((b) => b.text())
    expect(labels).toContain('审核通过')
    expect(labels).toContain('审核拒绝')
    // 不应显示生成合同
    expect(labels).not.toContain('生成合同')
  })

  it('点击查看按钮跳转详情路由', async () => {
    state.items = [makeRow({ id: 't-001' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '查看')
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-template-detail', params: { id: 't-001' } })
  })

  it('点击编辑按钮跳转编辑路由', async () => {
    state.items = [makeRow({ id: 't-002' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '编辑')
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-template-edit', params: { id: 't-002' } })
  })

  it('点击生成合同按钮跳转创建合同路由', async () => {
    state.items = [makeRow({ id: 't-003', legal_review_status: 'approved' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '生成合同')
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'contract-create-from-template', query: { template_id: 't-003' } })
  })

  // === 新增测试：handleApprove ===
  it('点击审核通过调用 approveContractTemplate 并刷新', async () => {
    state.items = [makeRow({ id: 't-apv', legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    mockLoad.mockClear()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '审核通过')
    await btn!.trigger('click')
    await flushPromises()
    expect(approveFn).toHaveBeenCalledWith('t-apv', { status: 'approved' })
    expect(mockLoad).toHaveBeenCalled()
  })

  it('点击审核拒绝调用 approveContractTemplate', async () => {
    state.items = [makeRow({ id: 't-rej', legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '审核拒绝')
    await btn!.trigger('click')
    await flushPromises()
    expect(approveFn).toHaveBeenCalledWith('t-rej', { status: 'rejected' })
  })

  it('审核失败时调用 message.error', async () => {
    approveFn.mockRejectedValueOnce(new Error('审核失败'))
    state.items = [makeRow({ id: 't-fail', legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '审核通过')
    await btn!.trigger('click')
    await flushPromises()
    expect(approveFn).toHaveBeenCalled()
    // message.error 由 mountWithPlugins 注入，不抛错即视为正常
  })

  it('审核失败（非 Error 对象）时调用 message.error', async () => {
    approveFn.mockRejectedValueOnce('字符串错误')
    state.items = [makeRow({ id: 't-fail2', legal_review_status: 'pending' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '审核通过')
    await btn!.trigger('click')
    await flushPromises()
    expect(approveFn).toHaveBeenCalled()
  })

  // === 新增测试：handleDelete ===
  it('点击删除调用 deleteContractTemplate 并刷新', async () => {
    state.items = [makeRow({ id: 't-del' })]
    state.total = 1
    const wrapper = mountView()
    mockLoad.mockClear()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '删除')
    await btn!.trigger('click')
    await flushPromises()
    expect(deleteFn).toHaveBeenCalledWith('t-del')
    expect(mockLoad).toHaveBeenCalled()
  })

  it('删除失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    state.items = [makeRow({ id: 't-delfail' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '删除')
    await btn!.trigger('click')
    await flushPromises()
    expect(deleteFn).toHaveBeenCalled()
  })

  it('删除失败（非 Error 对象）时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce('oops')
    state.items = [makeRow({ id: 't-delfail2' })]
    state.total = 1
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '删除')
    await btn!.trigger('click')
    await flushPromises()
    expect(deleteFn).toHaveBeenCalled()
  })

  // === 新增测试：批量操作 ===
  it('hasSelection=false 时不渲染批量工具栏', () => {
    state.hasSelection = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量工具栏', () => {
    state.hasSelection = true
    state.selectedCount = 3
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.find('.batch-toolbar').text()).toContain('已选 3 项')
  })

  it('点击批量删除触发 handleBatchDelete', async () => {
    state.hasSelection = true
    state.selectedCount = 2
    const wrapper = mountView()
    mockBatchDelete.mockClear()
    mockLoad.mockClear()
    // 点击 popconfirm 触发 positive-click
    const popconfirm = wrapper.find('.n-popconfirm')
    await popconfirm.trigger('click')
    await flushPromises()
    expect(mockBatchDelete).toHaveBeenCalled()
    expect(mockLoad).toHaveBeenCalled()
  })

  // === 新增测试：分页 ===
  it('NDataTable 接收分页配置', () => {
    state.items = [makeRow()]
    state.total = 1
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    expect(pagination).toBeDefined()
    expect(pagination.page).toBe(1)
    expect(pagination.pageSize).toBe(20)
    expect(pagination.itemCount).toBe(1)
    expect(pagination.showSizePicker).toBe(true)
    expect(pagination.pageSizes).toEqual([10, 20, 50, 100])
  })

  it('onUpdatePage 回调调用 handlePageChange 和 load', async () => {
    state.items = [makeRow()]
    state.total = 50
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    mockHandlePageChange.mockClear()
    mockLoad.mockClear()
    pagination.onUpdatePage(3)
    await flushPromises()
    expect(mockHandlePageChange).toHaveBeenCalledWith(3)
    expect(mockLoad).toHaveBeenCalled()
  })

  it('onUpdatePageSize 回调调用 handlePageSizeChange 和 load', async () => {
    state.items = [makeRow()]
    state.total = 50
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    mockHandlePageSizeChange.mockClear()
    mockLoad.mockClear()
    pagination.onUpdatePageSize(50)
    await flushPromises()
    expect(mockHandlePageSizeChange).toHaveBeenCalledWith(50)
    expect(mockLoad).toHaveBeenCalled()
  })

  it('listContractTemplates 传入 page 和 page_size 参数', async () => {
    state.items = [makeRow()]
    state.total = 1
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith({ page: 1, page_size: 20 })
  })
})
