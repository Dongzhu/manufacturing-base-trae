import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NDatePicker, NPopconfirm,
} from 'naive-ui'
import { computed } from 'vue'
import ProjectSettlementListView from './ProjectSettlementListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { listFn, createFn, updateFn, deleteFn, settleFn } = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  settleFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/finance', () => ({
  listProjectSettlements: (...args: any[]) => listFn(...args),
  createProjectSettlement: (...args: any[]) => createFn(...args),
  updateProjectSettlement: (...args: any[]) => updateFn(...args),
  deleteProjectSettlement: (...args: any[]) => deleteFn(...args),
  settleProjectSettlement: (...args: any[]) => settleFn(...args),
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
  return mountWithPlugins(ProjectSettlementListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProjectSettlementListView', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    settleFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.project-settlement-page').exists()).toBe(true)
  })

  it('渲染"项目结算"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('项目结算')
  })

  it('渲染搜索按钮、新增按钮', () => {
    const wrapper = mountView()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('搜索'))).toBe(true)
    expect(btns.some((b) => b.text().includes('新增'))).toBe(true)
  })

  it('渲染 NDataTable', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('挂载时调用 listProjectSettlements', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮打开弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.find('.n-modal-title').text()).toContain('新增项目结算')
  })

  it('渲染搜索输入框', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-input').exists()).toBe(true)
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.project-settlement-page').exists()).toBe(true)
  })

  it('有数据时正确加载', async () => {
    listFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', project_name: '项目A', amount: 1000, status: 'draft', settlement_date: '2024-01-01' },
        ],
        total: 1,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('弹窗中渲染表单字段（项目名称/金额/结算日期/备注）', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('项目名称')
    expect(text).toContain('金额')
    expect(text).toContain('结算日期')
    expect(text).toContain('备注')
  })
})

describe('ProjectSettlementListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    settleFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  const draftRow = { id: 'd1', project_name: '项目A', amount: 1000, status: 'draft', settlement_date: '2024-01-01', remark: '备注' }
  const settledRow = { id: 's1', project_name: '项目B', amount: 2000, status: 'settled', settlement_date: '2024-02-01', remark: '' }

  it('点击"搜索"按钮调用 listFn 且 page=1', async () => {
    const wrapper = mountView()
    await flushPromises()
    listFn.mockClear()
    const searchBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('搜索'))!
    await searchBtn.trigger('click')
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({ page: 1 }))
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

  it('draft 行操作列渲染 编辑/结算/删除 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('结算')
    expect(allText).toContain('删除')
  })

  it('settled 行操作列仅渲染 删除 按钮（无编辑/结算）', async () => {
    listFn.mockResolvedValue({ data: { items: [settledRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(settledRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('删除')
    expect(allText).not.toContain('编辑')
    expect(allText).not.toContain('结算')
  })

  it('draft 行点击"编辑"打开编辑弹窗', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    expect(wrapper.find('.n-modal-title').text()).toContain('编辑项目结算')
  })

  it('draft 行点击"结算"Popconfirm → 调用 settleFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    const settleHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('结算'))!
    await settleHandler.fn()
    expect(settleFn).toHaveBeenCalledWith('d1')
  })

  it('draft 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('d1')
  })

  it('settled 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [settledRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(settledRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('s1')
  })

  it('编辑弹窗 → 点击"保存" → 调用 updateFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('d1', expect.any(Object))
  })

  it('settleFn 失败时调用 message.error', async () => {
    settleFn.mockRejectedValueOnce(new Error('结算失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    const settleHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('结算'))!
    await settleHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('deleteFn 失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('updateFn 失败时调用 message.error', async () => {
    updateFn.mockRejectedValueOnce(new Error('修改失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const vnode = getActionsCol(wrapper).render(draftRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('amount 列 render 格式化金额', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const amtCol = cols.find((c) => c.key === 'amount')
    expect(amtCol.render({ amount: 1000 })).toBe('¥1000.00')
    expect(amtCol.render({ amount: null })).toBe('¥0.00')
    expect(amtCol.render({ amount: undefined })).toBe('¥0.00')
  })

  it('settlement_date 列 render 格式化日期', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c) => c.key === 'settlement_date')
    expect(dateCol.render({ settlement_date: '2024-01-15T00:00:00Z' })).toBe('2024-01-15')
    expect(dateCol.render({ settlement_date: null })).toBe('-')
    expect(dateCol.render({ settlement_date: undefined })).toBe('-')
  })

  it('status 列 render 返回 NTag VNode', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const statusCol = cols.find((c) => c.key === 'status')
    const vnode = statusCol.render({ status: 'draft' })
    expect(vnode).toBeTruthy()
    expect(vnode.type).toBeTruthy()
  })

  it('remark 列 render 处理空值', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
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
