import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm, NTabs, NTabPane,
} from 'naive-ui'
import { computed } from 'vue'
import CashReceiptListView from './CashReceiptListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const {
  listFn, createFn, updateFn, deleteFn, submitFn, approveFn, rejectFn, postFn, cancelFn,
} = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  submitFn: vi.fn(async () => ({ data: {} })),
  approveFn: vi.fn(async () => ({ data: {} })),
  rejectFn: vi.fn(async () => ({ data: {} })),
  postFn: vi.fn(async () => ({ data: {} })),
  cancelFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/finance', () => ({
  listCashReceipts: (...args: any[]) => listFn(...args),
  createCashReceipt: (...args: any[]) => createFn(...args),
  updateCashReceipt: (...args: any[]) => updateFn(...args),
  deleteCashReceipt: (...args: any[]) => deleteFn(...args),
  submitCashReceipt: (...args: any[]) => submitFn(...args),
  approveCashReceipt: (...args: any[]) => approveFn(...args),
  rejectCashReceipt: (...args: any[]) => rejectFn(...args),
  postCashReceipt: (...args: any[]) => postFn(...args),
  cancelCashReceipt: (...args: any[]) => cancelFn(...args),
  CASH_RECEIPT_FUND_LABELS: { imprest: '备付金', guarantee: '保证金', goods: '货款' },
  CASH_RECEIPT_STATUS_LABELS: {
    draft: { label: '草稿', type: 'default' },
    submitted: { label: '待审核', type: 'warning' },
    approved: { label: '已审核', type: 'info' },
    rejected: { label: '已退回', type: 'error' },
    posted: { label: '已记账', type: 'success' },
    reconciled: { label: '已核销', type: 'success' },
    cancelled: { label: '已作废', type: 'default' },
    void: { label: '已撤销', type: 'error' },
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

vi.mock('@/components/CollapsibleTreeSidebar.vue', () => ({
  default: { name: 'CollapsibleTreeSidebar', props: ['title', 'hint', 'storageKey', 'expandedWidth'],
    template: '<div class="collapsible-tree-sidebar-stub"><slot /></div>' },
}))
vi.mock('@/components/ProjectScopeTreeSelect.vue', () => ({
  default: { name: 'ProjectScopeTreeSelect', props: ['variant', 'autoScope', 'width'],
    template: '<div class="project-scope-tree-select-stub" />' },
}))

const stubs = {
  [NCard.name]: { props: ['bordered', 'size'], template: '<div class="n-card"><slot name="header" /><slot /></div>' },
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading', 'pagination', 'rowKey', 'scrollX'],
    template: '<div class="n-data-table" />',
  },
  [NButton.name]: {
    props: ['type', 'size', 'loading', 'disabled', 'ghost'],
    template: '<button class="n-button" :disabled="disabled" @click="$emit(\'click\')"><slot /></button>',
  },
  [NInput.name]: {
    props: ['value'],
    emits: ['update:value'],
    template: '<input class="n-input" />',
  },
  [NInputNumber.name]: {
    props: ['value'],
    emits: ['update:value'],
    template: '<input class="n-input-number" />',
  },
  [NTag.name]: { props: ['type', 'size'], template: '<span class="n-tag"><slot /></span>' },
  [NSpace.name]: { props: ['wrap'], template: '<div class="n-space"><slot /></div>' },
  [NModal.name]: {
    props: ['show', 'title'],
    template: '<div v-if="show" class="n-modal"><div class="n-modal-title">{{ title }}</div><slot /><slot name="footer" /></div>',
  },
  [NForm.name]: { props: ['model', 'rules'], methods: { validate: () => Promise.resolve() }, template: '<div class="n-form"><slot /></div>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NSelect.name]: {
    props: ['value', 'options'],
    emits: ['update:value'],
    template: '<select class="n-select" />',
  },
  [NDatePicker.name]: {
    props: ['value'],
    emits: ['update:value'],
    template: '<input class="n-date-picker" />',
  },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NTabs.name]: { props: ['value', 'type'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><span class="n-tab-label">{{ tab }}</span><slot /></div>' },
}

/** 从列 render 返回的 VNode 树中提取所有 click / positiveClick 处理函数 */
function extractHandlers(vnode: any): Array<{ type: string; fn: Function; text: string }> {
  const handlers: Array<{ type: string; fn: Function; text: string }> = []
  function getText(v: any): string {
    if (v == null) return ''
    if (typeof v === 'string') return v
    if (typeof v === 'number') return String(v)
    if (v.children != null) {
      if (typeof v.children === 'string') return v.children
      if (typeof v.children === 'function') {
        const r = v.children()
        return Array.isArray(r) ? r.map(getText).join('') : getText(r)
      }
      if (Array.isArray(v.children)) return v.children.map(getText).join('')
      if (typeof v.children === 'object') {
        // slots
        return Object.values(v.children).map((s: any) => {
          if (typeof s === 'function') { const r = s(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) }
          return ''
        }).join('')
      }
    }
    return ''
  }
  function walk(v: any) {
    if (!v || typeof v !== 'object') return
    if (v.props) {
      if (typeof v.props.onClick === 'function') handlers.push({ type: 'click', fn: v.props.onClick, text: getText(v) })
      if (typeof v.props.onPositiveClick === 'function') handlers.push({ type: 'positiveClick', fn: v.props.onPositiveClick, text: getText(v) })
    }
    if (v.children) {
      if (typeof v.children === 'function') {
        const r = v.children()
        if (Array.isArray(r)) r.forEach(walk); else walk(r)
      } else if (Array.isArray(v.children)) {
        v.children.forEach(walk)
      } else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => {
          if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
        })
      }
    }
  }
  walk(vnode)
  return handlers
}

function getColumns(wrapper: any): any[] {
  return wrapper.findComponent(NDataTable).props('columns') as any[]
}

function getActionsCol(wrapper: any): any {
  return getColumns(wrapper).find((c: any) => c.key === 'actions')
}

function mountView() {
  return mountWithPlugins(CashReceiptListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('CashReceiptListView', () => {
  beforeEach(() => {
    listFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.cash-receipt-page').exists()).toBe(true)
  })

  it('渲染"收付款单"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('收付款单')
  })

  it('渲染审批流程说明条（草稿→待审核→已审核→已记账）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('审批流程')
    expect(text).toContain('草稿')
    expect(text).toContain('待审核')
    expect(text).toContain('已审核')
    expect(text).toContain('已记账')
  })

  it('渲染方向 Tab（全部/收款/付款）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('全部')
    expect(text).toContain('收款')
    expect(text).toContain('付款')
  })

  it('渲染搜索/重置/新增按钮', () => {
    const wrapper = mountView()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('搜索'))).toBe(true)
    expect(btns.some((b) => b.text().includes('重置'))).toBe(true)
    expect(btns.some((b) => b.text().includes('新增'))).toBe(true)
  })

  it('渲染 NDataTable', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('挂载时调用 listCashReceipts', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮打开方向选择弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('请选择单据方向')
  })

  it('方向选择弹窗中渲染"新增收款单"和"新增付款单"按钮', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const btns = wrapper.findAll('.n-modal .n-button')
    expect(btns.some((b) => b.text().includes('新增收款单'))).toBe(true)
    expect(btns.some((b) => b.text().includes('新增付款单'))).toBe(true)
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.cash-receipt-page').exists()).toBe(true)
  })
})

describe('CashReceiptListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    submitFn.mockClear()
    approveFn.mockClear()
    rejectFn.mockClear()
    postFn.mockClear()
    cancelFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  const draftRow = { id: 'd1', receipt_no: 'CR001', direction: 'receivable', fund_type: 'imprest', amount: 100, status: 'draft', counterparty_name: '客户A', receipt_date: '2024-01-15' }
  const submittedRow = { id: 's1', receipt_no: 'CR002', direction: 'receivable', fund_type: 'goods', amount: 200, status: 'submitted', counterparty_name: '客户B', receipt_date: '2024-02-15' }
  const approvedRow = { id: 'a1', receipt_no: 'CR003', direction: 'payable', fund_type: 'guarantee', amount: 300, status: 'approved', counterparty_name: '供应商C', receipt_date: '2024-03-15' }
  const postedRow = { id: 'p1', receipt_no: 'CR004', direction: 'receivable', fund_type: 'imprest', amount: 400, status: 'posted', counterparty_name: '客户D', receipt_date: '2024-04-15' }
  const rejectedRow = { id: 'r1', receipt_no: 'CR005', direction: 'payable', fund_type: 'goods', amount: 500, status: 'rejected', counterparty_name: '供应商E', receipt_date: '2024-05-15' }
  const cancelledRow = { id: 'c1', receipt_no: 'CR006', direction: 'receivable', fund_type: 'imprest', amount: 600, status: 'cancelled', counterparty_name: '客户F', receipt_date: '2024-06-15' }
  const reconciledRow = { id: 'rc1', receipt_no: 'CR007', direction: 'receivable', fund_type: 'imprest', amount: 700, status: 'reconciled', counterparty_name: '客户G', receipt_date: '2024-07-15' }

  it('点击"搜索"按钮调用 listFn 且 page=1', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('搜索'))!
    await searchBtn.trigger('click')
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ page: 1 }))
  })

  it('点击"重置"按钮重置筛选并调用 listFn', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const resetBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('重置'))!
    await resetBtn.trigger('click')
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('NDataTable pagination 的 onUpdatePage 回调触发 loadList', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePage(3)
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ page: 3 }))
  })

  it('NDataTable pagination 的 onUpdatePageSize 回调触发 loadList 且 page=1', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const pagination = wrapper.findComponent(NDataTable).props('pagination') as any
    pagination.onUpdatePageSize(50)
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ page: 1, page_size: 50 }))
  })

  it('方向 Tab 切换触发 handleDirectionTabChange 并调用 loadList', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const tabs = wrapper.findComponent(NTabs)
    tabs.vm.$emit('update:value', 'receivable')
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ direction: 'receivable', page: 1 }))
  })

  it('方向 Tab 切换为 all 时 direction=undefined', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const tabs = wrapper.findComponent(NTabs)
    tabs.vm.$emit('update:value', 'all')
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮 → 方向选择弹窗 → 选择"新增收款单" → 打开表单弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const receivableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增收款单'))!
    await receivableBtn.trigger('click')
    expect(wrapper.text()).toContain('新增收款单')
    expect(wrapper.find('.n-form').exists()).toBe(true)
  })

  it('点击"新增"按钮 → 方向选择弹窗 → 选择"新增付款单" → 打开表单弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const payableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增付款单'))!
    await payableBtn.trigger('click')
    expect(wrapper.text()).toContain('新增付款单')
  })

  it('表单弹窗中点击"取消"关闭弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const receivableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增收款单'))!
    await receivableBtn.trigger('click')
    expect(wrapper.findAll('.n-modal').length).toBeGreaterThanOrEqual(1)
    const cancelBtn = wrapper.findAll('.n-button').filter((b) => b.text() === '取消')
    await cancelBtn[cancelBtn.length - 1].trigger('click')
    const modals = wrapper.findAll('.n-modal')
    const formModalExists = modals.some((m) => m.text().includes('新增收款单'))
    expect(formModalExists).toBe(false)
  })

  it('表单弹窗中点击"确认新增"调用 createCashReceipt', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const receivableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增收款单'))!
    await receivableBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').filter((b) => b.text().includes('确认新增'))
    await confirmBtn[confirmBtn.length - 1].trigger('click')
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
  })

  it('createCashReceipt 成功后关闭弹窗并刷新列表', async () => {
    createFn.mockResolvedValue({ data: {} })
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const receivableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增收款单'))!
    await receivableBtn.trigger('click')
    listFn.mockClear()
    const confirmBtn = wrapper.findAll('.n-button').filter((b) => b.text().includes('确认新增'))
    await confirmBtn[confirmBtn.length - 1].trigger('click')
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('createCashReceipt 失败时调用 message.error', async () => {
    createFn.mockRejectedValue({ response: { data: { message: '创建失败' } } })
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const receivableBtn = wrapper.findAll('.n-modal .n-button').find((b) => b.text().includes('新增收款单'))!
    await receivableBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').filter((b) => b.text().includes('确认新增'))
    await confirmBtn[confirmBtn.length - 1].trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('创建失败')
  })

  it('草稿状态行：点击"编辑"打开编辑弹窗', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const editHandler = handlers.find((h) => h.text.includes('编辑'))
    expect(editHandler).toBeTruthy()
    editHandler!.fn()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑收付款单')
  })

  it('草稿状态行：点击"提交"调用 submitCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const submitHandler = handlers.find((h) => h.text.includes('提交'))
    await submitHandler!.fn()
    expect(submitFn).toHaveBeenCalledWith('d1')
  })

  it('草稿状态行：提交失败时调用 message.error', async () => {
    submitFn.mockRejectedValue({ response: { data: { message: '提交失败' } } })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const submitHandler = handlers.find((h) => h.text.includes('提交'))
    await submitHandler!.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('提交失败')
  })

  it('草稿状态行：NPopconfirm 删除确认 → 调用 deleteCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const deleteHandler = handlers.find((h) => h.type === 'positiveClick')
    expect(deleteHandler).toBeTruthy()
    await deleteHandler!.fn()
    expect(deleteFn).toHaveBeenCalledWith('d1')
  })

  it('草稿状态行：删除失败时调用 message.error', async () => {
    deleteFn.mockRejectedValue({ message: '删除失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const deleteHandler = handlers.find((h) => h.type === 'positiveClick')
    await deleteHandler!.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('待审核状态行：点击"审核通过"按钮触发 dialog.info', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(submittedRow)
    const handlers = extractHandlers(vnode)
    const approveBtnHandler = handlers.find((h) => h.text.includes('审核通过') && h.type === 'click')
    approveBtnHandler!.fn()
    expect((wrapper as any).__naive.dialog.info).toHaveBeenCalled()
    const dialogOptions = (wrapper as any).__naive.dialog.info.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    expect(approveFn).toHaveBeenCalledWith('s1')
  })

  it('待审核状态行：审核失败时调用 message.error', async () => {
    approveFn.mockRejectedValue({ message: '审核失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(submittedRow)
    const handlers = extractHandlers(vnode)
    const approveBtnHandler = handlers.find((h) => h.text.includes('审核通过') && h.type === 'click')
    approveBtnHandler!.fn()
    const dialogOptions = (wrapper as any).__naive.dialog.info.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('待审核状态行：点击"退回"按钮触发 dialog.warning', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(submittedRow)
    const handlers = extractHandlers(vnode)
    const rejectHandler = handlers.find((h) => h.text.includes('退回') && h.type === 'click')
    rejectHandler!.fn()
    expect((wrapper as any).__naive.dialog.warning).toHaveBeenCalled()
    const dialogOptions = (wrapper as any).__naive.dialog.warning.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    expect(rejectFn).toHaveBeenCalledWith('s1')
  })

  it('待审核状态行：退回失败时调用 message.error', async () => {
    rejectFn.mockRejectedValue({ message: '退回失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(submittedRow)
    const handlers = extractHandlers(vnode)
    const rejectHandler = handlers.find((h) => h.text.includes('退回') && h.type === 'click')
    rejectHandler!.fn()
    const dialogOptions = (wrapper as any).__naive.dialog.warning.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('已审核状态行：点击"记账"按钮触发 dialog.info → onPositiveClick 调用 postCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(approvedRow)
    const handlers = extractHandlers(vnode)
    const postHandler = handlers.find((h) => h.text.includes('记账') && h.type === 'click')
    postHandler!.fn()
    expect((wrapper as any).__naive.dialog.info).toHaveBeenCalled()
    const dialogOptions = (wrapper as any).__naive.dialog.info.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    expect(postFn).toHaveBeenCalledWith('a1')
  })

  it('已审核状态行：记账失败时调用 message.error', async () => {
    postFn.mockRejectedValue({ message: '记账失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(approvedRow)
    const handlers = extractHandlers(vnode)
    const postHandler = handlers.find((h) => h.text.includes('记账') && h.type === 'click')
    postHandler!.fn()
    const dialogOptions = (wrapper as any).__naive.dialog.info.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('已审核状态行：点击"作废"按钮触发 dialog.error → onPositiveClick 调用 cancelCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(approvedRow)
    const handlers = extractHandlers(vnode)
    const cancelHandler = handlers.find((h) => h.text.includes('作废') && h.type === 'click')
    cancelHandler!.fn()
    expect((wrapper as any).__naive.dialog.error).toHaveBeenCalled()
    const dialogOptions = (wrapper as any).__naive.dialog.error.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    expect(cancelFn).toHaveBeenCalledWith('a1')
  })

  it('已审核状态行：作废失败时调用 message.error', async () => {
    cancelFn.mockRejectedValue({ message: '作废失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(approvedRow)
    const handlers = extractHandlers(vnode)
    const cancelHandler = handlers.find((h) => h.text.includes('作废') && h.type === 'click')
    cancelHandler!.fn()
    const dialogOptions = (wrapper as any).__naive.dialog.error.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('已记账状态行：渲染"已记账"禁用按钮和"作废"按钮', () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(postedRow)
    const handlers = extractHandlers(vnode)
    expect(handlers.some((h) => h.text.includes('作废'))).toBe(true)
  })

  it('已退回状态行：渲染"编辑"和"删除"按钮', () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(rejectedRow)
    const handlers = extractHandlers(vnode)
    expect(handlers.some((h) => h.text.includes('编辑'))).toBe(true)
    expect(handlers.some((h) => h.type === 'positiveClick')).toBe(true)
  })

  it('已退回状态行：点击"编辑"打开编辑弹窗', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(rejectedRow)
    const handlers = extractHandlers(vnode)
    const editHandler = handlers.find((h) => h.text.includes('编辑'))
    editHandler!.fn()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑收付款单')
  })

  it('已退回状态行：删除确认 → 调用 deleteCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(rejectedRow)
    const handlers = extractHandlers(vnode)
    const deleteHandler = handlers.find((h) => h.type === 'positiveClick')
    await deleteHandler!.fn()
    expect(deleteFn).toHaveBeenCalledWith('r1')
  })

  it('已作废状态行：删除确认 → 调用 deleteCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(cancelledRow)
    const handlers = extractHandlers(vnode)
    const deleteHandler = handlers.find((h) => h.type === 'positiveClick')
    await deleteHandler!.fn()
    expect(deleteFn).toHaveBeenCalledWith('c1')
  })

  it('已核销状态行：渲染只读 NTag（无操作按钮）', () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(reconciledRow)
    const handlers = extractHandlers(vnode)
    expect(handlers.length).toBe(0)
  })

  it('编辑弹窗：点击"保存"调用 updateCashReceipt', async () => {
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const editHandler = handlers.find((h) => h.text.includes('编辑'))
    editHandler!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').filter((b) => b.text().includes('保存'))
    await saveBtn[saveBtn.length - 1].trigger('click')
    await flushPromises()
    expect(updateFn).toHaveBeenCalled()
  })

  it('updateCashReceipt 失败时调用 message.error', async () => {
    updateFn.mockRejectedValue({ message: '修改失败' })
    const wrapper = mountView()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const handlers = extractHandlers(vnode)
    const editHandler = handlers.find((h) => h.text.includes('编辑'))
    editHandler!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').filter((b) => b.text().includes('保存'))
    await saveBtn[saveBtn.length - 1].trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('方向列 render：receivable 渲染收款标签', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const dirCol = cols.find((c: any) => c.key === 'direction')
    const vnode = dirCol.render({ ...draftRow, direction: 'receivable' })
    expect(vnode).toBeTruthy()
  })

  it('方向列 render：payable 渲染付款标签', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const dirCol = cols.find((c: any) => c.key === 'direction')
    const vnode = dirCol.render({ ...draftRow, direction: 'payable' })
    expect(vnode).toBeTruthy()
  })

  it('资金类型列 render：已知类型返回标签', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const fundCol = cols.find((c: any) => c.key === 'fund_type')
    expect(fundCol.render({ ...draftRow, fund_type: 'guarantee' })).toBe('保证金')
  })

  it('资金类型列 render：未知类型回退原值', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const fundCol = cols.find((c: any) => c.key === 'fund_type')
    expect(fundCol.render({ ...draftRow, fund_type: 'unknown' as any })).toBe('unknown')
  })

  it('金额列 render：正常值格式化', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const amtCol = cols.find((c: any) => c.key === 'amount')
    const result = amtCol.render({ ...draftRow, amount: 1234.5 })
    expect(result).toContain('¥')
    expect(result).toContain('1,234.50')
  })

  it('金额列 render：null 值回退 ¥0.00', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const amtCol = cols.find((c: any) => c.key === 'amount')
    const result = amtCol.render({ ...draftRow, amount: null as any })
    expect(result).toContain('¥0.00')
  })

  it('日期列 render：有日期', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c: any) => c.key === 'receipt_date')
    expect(dateCol.render({ ...draftRow, receipt_date: '2024-03-15T10:00:00Z' })).toBe('2024-03-15')
  })

  it('日期列 render：null 回退 -', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c: any) => c.key === 'receipt_date')
    expect(dateCol.render({ ...draftRow, receipt_date: null })).toBe('-')
  })

  it('状态列 render：已知状态', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const statusCol = cols.find((c: any) => c.key === 'status')
    const vnode = statusCol.render({ ...draftRow, status: 'submitted' })
    expect(vnode).toBeTruthy()
  })

  it('状态列 render：未知状态回退 default', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const statusCol = cols.find((c: any) => c.key === 'status')
    const vnode = statusCol.render({ ...draftRow, status: 'unknown' })
    expect(vnode).toBeTruthy()
  })

  it('往来单位列 render：null 回退 -', () => {
    const wrapper = mountView()
    const cols = getColumns(wrapper)
    const cpCol = cols.find((c: any) => c.key === 'counterparty_name')
    expect(cpCol.render({ ...draftRow, counterparty_name: null })).toBe('-')
  })

  it('listFn 抛错时调用 message.error', async () => {
    listFn.mockRejectedValue({ response: { data: { message: '加载失败' } } })
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })
})
