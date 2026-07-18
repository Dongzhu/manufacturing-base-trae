import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm,
} from 'naive-ui'
import { computed } from 'vue'
import CustomsPaymentListView from './CustomsPaymentListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const {
  listFn, createFn, updateFn, deleteFn, certifyFn, revokeFn, payFn, statsFn,
} = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  certifyFn: vi.fn(async () => ({ data: {} })),
  revokeFn: vi.fn(async () => ({ data: {} })),
  payFn: vi.fn(async () => ({ data: {} })),
  statsFn: vi.fn(async () => ({
    data: { total_count: 0, pending_count: 0, paid_count: 0, total_amount: 0, pending_amount: 0 },
  })),
}))

vi.mock('@/api/finance', () => ({
  listCustomsPayments: (...args: any[]) => listFn(...args),
  createCustomsPayment: (...args: any[]) => createFn(...args),
  updateCustomsPayment: (...args: any[]) => updateFn(...args),
  deleteCustomsPayment: (...args: any[]) => deleteFn(...args),
  certifyCustomsPayment: (...args: any[]) => certifyFn(...args),
  revokeCustomsPayment: (...args: any[]) => revokeFn(...args),
  payCustomsPayment: (...args: any[]) => payFn(...args),
  getCustomsPaymentStats: (...args: any[]) => statsFn(...args),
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
      else if (typeof v.children === 'function') { const r = v.children(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
      else if (Array.isArray(v.children)) { v.children.forEach(walk) }
      else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => { if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) } else walk(s) })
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
      if (typeof v.children === 'object') { return Object.values(v.children).map((s: any) => { if (typeof s === 'function') { const r = s(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) } return '' }).join('') }
    }
    return ''
  }
  function walk(v: any) {
    if (!v || typeof v !== 'object') return
    if (v.props && typeof v.props.onClick === 'function') handlers.push({ fn: v.props.onClick, text: getText(v) })
    if (v.children) {
      if (typeof v.children === 'function') { const r = v.children(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
      else if (Array.isArray(v.children)) v.children.forEach(walk)
      else if (typeof v.children === 'object') { Object.values(v.children).forEach((s: any) => { if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) } }) }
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
      if (typeof v.children === 'object') { return Object.values(v.children).map((s: any) => { if (typeof s === 'function') { const r = s(); return Array.isArray(r) ? r.map(getText).join('') : getText(r) } return '' }).join('') }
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
      else if (typeof v.children === 'object') { Object.values(v.children).forEach((s: any) => { if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) } }) }
    }
  }
  walk(vnode); return handlers
}

function mountView() {
  return mountWithPlugins(CustomsPaymentListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('CustomsPaymentListView', () => {
  beforeEach(() => {
    listFn.mockClear()
    statsFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
    statsFn.mockResolvedValue({
      data: { total_count: 0, pending_count: 0, paid_count: 0, total_amount: 0, pending_amount: 0 },
    })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.customs-payment-page').exists()).toBe(true)
  })

  it('渲染"海关缴款书"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('海关缴款书')
  })

  it('渲染 4 个统计卡片（总数/待认证/已缴纳/待缴金额）', () => {
    const wrapper = mountView()
    expect(wrapper.findAll('.stat-card').length).toBe(4)
    const text = wrapper.text()
    expect(text).toContain('总数')
    expect(text).toContain('待认证')
    expect(text).toContain('已缴纳')
    expect(text).toContain('待缴金额')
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

  it('挂载时调用 listCustomsPayments 与 getCustomsPaymentStats', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
    expect(statsFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮打开弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.find('.n-modal-title').text()).toContain('新增海关缴款书')
  })

  it('统计卡片显示统计值（有数据时）', async () => {
    statsFn.mockResolvedValue({
      data: { total_count: 10, pending_count: 3, paid_count: 7, total_amount: 1000, pending_amount: 300 },
    })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('10')
    expect(text).toContain('7')
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.customs-payment-page').exists()).toBe(true)
  })

  it('statsFn 抛错时不崩溃（统计失败不阻塞主流程）', async () => {
    statsFn.mockRejectedValue(new Error('stats error'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.customs-payment-page').exists()).toBe(true)
  })

  it('弹窗中渲染表单字段（报关单号/金额/缴纳日期/备注）', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('报关单号')
    expect(text).toContain('金额')
    expect(text).toContain('缴纳日期')
    expect(text).toContain('备注')
  })
})

describe('CustomsPaymentListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    certifyFn.mockClear()
    revokeFn.mockClear()
    payFn.mockClear()
    statsFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
    statsFn.mockResolvedValue({ data: { total_count: 0, pending_count: 0, paid_count: 0, total_amount: 0, pending_amount: 0 } })
  })

  const pendingRow = { id: 'p1', declaration_no: 'CD001', amount: 100, status: 'pending', payment_date: '2024-01-15', remark: '备注' }
  const certifiedRow = { id: 'c1', declaration_no: 'CD002', amount: 200, status: 'certified', payment_date: '2024-02-15', remark: '' }
  const paidRow = { id: 'pd1', declaration_no: 'CD003', amount: 300, status: 'paid', payment_date: '2024-03-15', remark: '已缴' }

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

  it('pending 行操作列渲染 编辑/认证 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('认证')
  })

  it('certified 行操作列渲染 编辑/撤销认证/缴纳 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [certifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(certifiedRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('撤销认证')
    expect(allText).toContain('缴纳')
  })

  it('paid 行操作列渲染 删除 按钮（无编辑）', async () => {
    listFn.mockResolvedValue({ data: { items: [paidRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(paidRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('删除')
    expect(allText).not.toContain('编辑')
  })

  it('pending 行点击"编辑"打开编辑弹窗', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(pendingRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    expect(wrapper.find('.n-modal-title').text()).toContain('编辑海关缴款书')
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

  it('certified 行点击"撤销认证" → 调用 revokeFn', async () => {
    listFn.mockResolvedValue({ data: { items: [certifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(certifiedRow)
    const revokeHandler = collectClickHandlers(vnode).find((h) => h.text.includes('撤销认证'))!
    await revokeHandler.fn()
    expect(revokeFn).toHaveBeenCalledWith('c1')
  })

  it('certified 行点击"缴纳" → dialog.warning → onPositiveClick → 调用 payFn', async () => {
    listFn.mockResolvedValue({ data: { items: [certifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(certifiedRow)
    const payHandler = collectClickHandlers(vnode).find((h) => h.text.includes('缴纳'))!
    payHandler.fn()
    expect((wrapper as any).__naive.dialog.warning).toHaveBeenCalled()
    const dialogOptions = (wrapper as any).__naive.dialog.warning.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    expect(payFn).toHaveBeenCalledWith('c1')
  })

  it('paid 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [paidRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(paidRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('pd1')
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
    listFn.mockResolvedValue({ data: { items: [certifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(certifiedRow)
    const revokeHandler = collectClickHandlers(vnode).find((h) => h.text.includes('撤销认证'))!
    await revokeHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('payFn 失败时调用 message.error', async () => {
    payFn.mockRejectedValueOnce(new Error('缴纳失败'))
    listFn.mockResolvedValue({ data: { items: [certifiedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(certifiedRow)
    const payHandler = collectClickHandlers(vnode).find((h) => h.text.includes('缴纳'))!
    payHandler.fn()
    const dialogOptions = (wrapper as any).__naive.dialog.warning.mock.calls.at(-1)![0]
    await dialogOptions.onPositiveClick()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('deleteFn 失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    listFn.mockResolvedValue({ data: { items: [paidRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(paidRow)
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

  it('payment_date 列 render 格式化日期', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c) => c.key === 'payment_date')
    expect(dateCol.render({ payment_date: '2024-01-15T00:00:00Z' })).toBe('2024-01-15')
    expect(dateCol.render({ payment_date: null })).toBe('-')
    expect(dateCol.render({ payment_date: undefined })).toBe('-')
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

  it('remark 列 render 处理空值', async () => {
    listFn.mockResolvedValue({ data: { items: [pendingRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const remarkCol = cols.find((c) => c.key === 'remark')
    expect(remarkCol.render({ remark: '测试' })).toBe('测试')
    expect(remarkCol.render({ remark: null })).toBe('-')
    expect(remarkCol.render({})).toBe('-')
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
