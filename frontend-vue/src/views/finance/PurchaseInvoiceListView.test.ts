import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm,
} from 'naive-ui'
import { computed } from 'vue'
import PurchaseInvoiceListView from './PurchaseInvoiceListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const {
  listFn, createFn, updateFn, deleteFn, certifyFn, revokeFn,
} = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  certifyFn: vi.fn(async () => ({ data: {} })),
  revokeFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/finance', () => ({
  listPurchaseInvoices: (...args: any[]) => listFn(...args),
  createPurchaseInvoice: (...args: any[]) => createFn(...args),
  updatePurchaseInvoice: (...args: any[]) => updateFn(...args),
  deletePurchaseInvoice: (...args: any[]) => deleteFn(...args),
  certifyPurchaseInvoice: (...args: any[]) => certifyFn(...args),
  revokeCertPurchaseInvoice: (...args: any[]) => revokeFn(...args),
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

const stubs = {
  [NCard.name]: { props: ['bordered'], template: '<div class="n-card"><slot name="header" /><slot /></div>' },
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
}

function getColumns(wrapper: any): any[] {
  return wrapper.findComponent(NDataTable).props('columns') as any[]
}
function getActionsCol(wrapper: any): any {
  return getColumns(wrapper).find((c: any) => c.key === 'actions')
}
function collectAllText(vnode: any): string {
  const texts: string[] = []
  function walk(v: any) {
    if (v == null) return
    if (typeof v === 'string') { texts.push(v); return }
    if (typeof v === 'number') { texts.push(String(v)); return }
    if (typeof v !== 'object') return
    if (v.children != null) {
      if (typeof v.children === 'string') { texts.push(v.children) }
      else if (typeof v.children === 'number') { texts.push(String(v.children)) }
      else if (typeof v.children === 'function') {
        const r = v.children(); if (Array.isArray(r)) r.forEach(walk); else walk(r)
      } else if (Array.isArray(v.children)) { v.children.forEach(walk) }
      else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => {
          if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
          else walk(s)
        })
      }
    }
  }
  walk(vnode); return texts.join('')
}
function collectClickHandlers(vnode: any): Array<{ fn: Function; text: string }> {
  const handlers: Array<{ fn: Function; text: string }> = []
  function getText(v: any): string {
    if (v == null) return ''
    if (typeof v === 'string') return v
    if (typeof v === 'number') return String(v)
    if (v.children != null) {
      if (typeof v.children === 'string') return v.children
      if (typeof v.children === 'function') { const r = v.children(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) }
      if (Array.isArray(v.children)) return v.children.map(getText).join('')
      if (typeof v.children === 'object') {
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
    if (v.props && typeof v.props.onClick === 'function') handlers.push({ fn: v.props.onClick, text: getText(v) })
    if (v.children) {
      if (typeof v.children === 'function') { const r = v.children(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
      else if (Array.isArray(v.children)) v.children.forEach(walk)
      else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => { if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) } })
      }
    }
  }
  walk(vnode); return handlers
}
function collectPositiveClickHandlers(vnode: any): Array<{ fn: Function; text: string }> {
  const handlers: Array<{ fn: Function; text: string }> = []
  function getText(v: any): string {
    if (v == null) return ''
    if (typeof v === 'string') return v
    if (v.children != null) {
      if (typeof v.children === 'function') { const r = v.children(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) }
      if (typeof v.children === 'object') {
        return Object.values(v.children).map((s: any) => {
          if (typeof s === 'function') { const r = s(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) }
          return ''
        }).join('')
      }
      if (Array.isArray(v.children)) return v.children.map(getText).join('')
    }
    return ''
  }
  function walk(v: any) {
    if (!v || typeof v !== 'object') return
    if (v.props && typeof v.props.onPositiveClick === 'function') handlers.push({ fn: v.props.onPositiveClick, text: getText(v) })
    if (v.children) {
      if (typeof v.children === 'function') { const r = v.children(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
      else if (Array.isArray(v.children)) v.children.forEach(walk)
      else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => { if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) } })
      }
    }
  }
  walk(vnode); return handlers
}

function mountView() {
  return mountWithPlugins(PurchaseInvoiceListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('PurchaseInvoiceListView', () => {
  beforeEach(() => {
    listFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.purchase-invoice-page').exists()).toBe(true)
  })

  it('渲染"采购发票"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('采购发票')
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

  it('渲染状态筛选 NSelect', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })

  it('挂载时调用 listPurchaseInvoices', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮打开弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.find('.n-modal-title').text()).toContain('新增采购发票')
  })

  it('弹窗中渲染表单字段（发票号/供应商/金额/税额/开票日期）', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('发票号')
    expect(text).toContain('供应商')
    expect(text).toContain('金额')
    expect(text).toContain('税额')
    expect(text).toContain('开票日期')
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.purchase-invoice-page').exists()).toBe(true)
  })

  it('有数据时正确加载', async () => {
    listFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', invoice_no: 'PI001', supplier_name: '供应商A', amount: 100, status: 'pending' },
        ],
        total: 1,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })
})

describe('PurchaseInvoiceListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    certifyFn.mockClear()
    revokeFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  const pendingRow = { id: 'p1', invoice_no: 'PI001', supplier_name: '供应商A', amount: 100, tax_amount: 10, status: 'pending', invoice_date: '2024-01-15' }
  const verifiedRow = { id: 'v1', invoice_no: 'PI002', supplier_name: '供应商B', amount: 200, tax_amount: 20, status: 'verified', invoice_date: '2024-02-15' }

  it('点击"搜索"按钮调用 listFn 且 page=1', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('搜索'))!
    await searchBtn.trigger('click')
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ page: 1 }))
  })

  it('点击"重置"按钮调用 listFn', async () => {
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

  it('点击"新增" → 弹窗 → "确认新增" → 调用 createFn', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认新增'))!
    await confirmBtn.trigger('click')
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
  })

  it('createFn 成功后关闭弹窗并调用 message.success', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认新增'))!
    await confirmBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('新增成功')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('createFn 失败时调用 message.error', async () => {
    createFn.mockRejectedValueOnce(new Error('创建失败'))
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认新增'))!
    await confirmBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('点击"取消"按钮关闭弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('取消'))!
    await cancelBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('pending 行操作列渲染 编辑/认证/删除 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('认证')
    expect(allText).toContain('删除')
  })

  it('verified 行操作列渲染 编辑/撤销认证/删除 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [verifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(verifiedRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('撤销认证')
    expect(allText).toContain('删除')
  })

  it('pending 行点击"编辑"打开编辑弹窗', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    expect(wrapper.find('.n-modal-title').text()).toContain('编辑采购发票')
  })

  it('pending 行点击"认证" → 调用 certifyFn', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const certifyHandler = collectClickHandlers(vnode).find((h) => h.text.includes('认证'))!
    await certifyHandler.fn()
    expect(certifyFn).toHaveBeenCalledWith('p1')
  })

  it('verified 行点击"撤销认证" → 调用 revokeFn', async () => {
    listFn.mockResolvedValue({ data: { items: [verifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(verifiedRow)
    const revokeHandler = collectClickHandlers(vnode).find((h) => h.text.includes('撤销认证'))!
    await revokeHandler.fn()
    expect(revokeFn).toHaveBeenCalledWith('v1')
  })

  it('pending 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('p1')
  })

  it('verified 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [verifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(verifiedRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('v1')
  })

  it('编辑弹窗 → 点击"保存" → 调用 updateFn', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('p1', expect.any(Object))
  })

  it('certifyFn 失败时调用 message.error', async () => {
    certifyFn.mockRejectedValueOnce(new Error('认证失败'))
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const certifyHandler = collectClickHandlers(vnode).find((h) => h.text.includes('认证'))!
    await certifyHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('revokeFn 失败时调用 message.error', async () => {
    revokeFn.mockRejectedValueOnce(new Error('撤销失败'))
    listFn.mockResolvedValue({ data: { items: [verifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(verifiedRow)
    const revokeHandler = collectClickHandlers(vnode).find((h) => h.text.includes('撤销认证'))!
    await revokeHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('deleteFn 失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('updateFn 失败时调用 message.error', async () => {
    updateFn.mockRejectedValueOnce(new Error('修改失败'))
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('amount 列 render 格式化金额', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const amtCol = cols.find((c) => c.key === 'amount')
    expect(amtCol.render({ amount: 100 })).toBe('¥100.00')
    expect(amtCol.render({ amount: null })).toBe('¥0.00')
    expect(amtCol.render({ amount: undefined })).toBe('¥0.00')
  })

  it('tax_amount 列 render 格式化税额', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const taxCol = cols.find((c) => c.key === 'tax_amount')
    expect(taxCol.render({ tax_amount: 10 })).toBe('¥10.00')
    expect(taxCol.render({ tax_amount: null })).toBe('¥0.00')
  })

  it('invoice_date 列 render 格式化日期', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c) => c.key === 'invoice_date')
    expect(dateCol.render({ invoice_date: '2024-01-15T00:00:00Z' })).toBe('2024-01-15')
    expect(dateCol.render({ invoice_date: null })).toBe('-')
    expect(dateCol.render({ invoice_date: undefined })).toBe('-')
  })

  it('status 列 render 返回 NTag VNode', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const statusCol = cols.find((c) => c.key === 'status')
    const vnode = statusCol.render({ status: 'pending' })
    expect(vnode).toBeTruthy()
    expect(vnode.type).toBeTruthy()
  })

  it('listFn 抛错时调用 message.error', async () => {
    listFn.mockRejectedValue(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('createFn 抛出非 Error 对象时也能处理', async () => {
    createFn.mockRejectedValueOnce('字符串错误')
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认新增'))!
    await confirmBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })
})
