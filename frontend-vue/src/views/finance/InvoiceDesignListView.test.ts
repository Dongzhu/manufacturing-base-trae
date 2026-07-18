import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NDataTable, NButton, NInput, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NPopconfirm,
} from 'naive-ui'
import { computed } from 'vue'
import InvoiceDesignListView from './InvoiceDesignListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const {
  listFn, createFn, updateFn, deleteFn, approveFn, archiveFn,
} = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  approveFn: vi.fn(async () => ({ data: {} })),
  archiveFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/finance', () => ({
  listInvoiceDesigns: (...args: any[]) => listFn(...args),
  createInvoiceDesign: (...args: any[]) => createFn(...args),
  updateInvoiceDesign: (...args: any[]) => updateFn(...args),
  deleteInvoiceDesign: (...args: any[]) => deleteFn(...args),
  approveInvoiceDesign: (...args: any[]) => approveFn(...args),
  archiveInvoiceDesign: (...args: any[]) => archiveFn(...args),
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
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function getColumns(wrapper: any): any[] {
  return wrapper.findComponent(NDataTable).props('columns') as any[]
}

function getActionsCol(wrapper: any): any {
  return getColumns(wrapper).find((c: any) => c.key === 'actions')
}

function mountView() {
  return mountWithPlugins(InvoiceDesignListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('InvoiceDesignListView', () => {
  beforeEach(() => {
    listFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.invoice-design-page').exists()).toBe(true)
  })

  it('渲染"发票样式"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('发票样式')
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

  it('挂载时调用 listInvoiceDesigns', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('点击"新增"按钮打开弹窗', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.find('.n-modal-title').text()).toContain('新增发票样式')
  })

  it('弹窗中渲染表单字段（样式名称/模板类型/备注）', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('样式名称')
    expect(text).toContain('模板类型')
    expect(text).toContain('备注')
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.invoice-design-page').exists()).toBe(true)
  })

  it('有数据时正确加载', async () => {
    listFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', name: '样式A', template_type: 'normal', status: 'draft' },
        ],
        total: 1,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })
})

describe('InvoiceDesignListView - 交互与分支覆盖', () => {
  beforeEach(() => {
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
    approveFn.mockClear()
    archiveFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  const draftRow = { id: 'd1', name: '样式草稿', template_type: 'normal', status: 'draft', updated_at: '2024-01-01T10:00:00Z', remark: '备注' }
  const activeRow = { id: 'a1', name: '样式启用', template_type: 'vat', status: 'active', updated_at: '2024-02-01T10:00:00Z', remark: '' }
  const archivedRow = { id: 'ar1', name: '样式归档', template_type: 'special', status: 'archived', updated_at: '2024-03-01T10:00:00Z', remark: '归档备注' }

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

  it('点击"新增"按钮 → 打开弹窗 → 点击"确认新增" → 调用 createFn', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增'))!
    await createBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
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
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('取消'))!
    await cancelBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('draft 行操作列渲染 编辑/审核通过/删除 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    expect(vnode).toBeTruthy()
    const allText = collectAllText(vnode)
    expect(allText).toContain('编辑')
    expect(allText).toContain('审核通过')
    expect(allText).toContain('删除')
  })

  it('active 行操作列渲染 归档 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [activeRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(activeRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('归档')
  })

  it('archived 行操作列渲染 删除 按钮', async () => {
    listFn.mockResolvedValue({ data: { items: [archivedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(archivedRow)
    const allText = collectAllText(vnode)
    expect(allText).toContain('删除')
  })

  it('draft 行点击"编辑"打开编辑弹窗（标题=编辑发票样式）', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const editHandler = collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!
    editHandler.fn()
    await flushPromises()
    expect(wrapper.find('.n-modal-title').text()).toContain('编辑发票样式')
  })

  it('draft 行点击"审核通过"Popconfirm → 调用 approveFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const positiveHandlers = collectPositiveClickHandlers(vnode)
    const approveHandler = positiveHandlers.find((h) => h.text.includes('审核通过'))!
    await approveHandler.fn()
    expect(approveFn).toHaveBeenCalledWith('d1')
  })

  it('draft 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const positiveHandlers = collectPositiveClickHandlers(vnode)
    const deleteHandler = positiveHandlers.find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('d1')
  })

  it('active 行点击"归档" → 调用 archiveFn', async () => {
    listFn.mockResolvedValue({ data: { items: [activeRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(activeRow)
    const archiveHandler = collectClickHandlers(vnode).find((h) => h.text.includes('归档'))!
    await archiveHandler.fn()
    expect(archiveFn).toHaveBeenCalledWith('a1')
  })

  it('archived 行点击"删除"Popconfirm → 调用 deleteFn', async () => {
    listFn.mockResolvedValue({ data: { items: [archivedRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(archivedRow)
    const positiveHandlers = collectPositiveClickHandlers(vnode)
    const deleteHandler = positiveHandlers.find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    expect(deleteFn).toHaveBeenCalledWith('ar1')
  })

  it('编辑弹窗 → 点击"保存" → 调用 updateFn', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const editHandler = collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!
    editHandler.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect(updateFn).toHaveBeenCalledWith('d1', expect.any(Object))
  })

  it('updateFn 失败时调用 message.error', async () => {
    updateFn.mockRejectedValueOnce(new Error('修改失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    collectClickHandlers(vnode).find((h) => h.text.includes('编辑'))!.fn()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))!
    await saveBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('approveFn 失败时调用 message.error', async () => {
    approveFn.mockRejectedValueOnce(new Error('审核失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const approveHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('审核通过'))!
    await approveHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('archiveFn 失败时调用 message.error', async () => {
    archiveFn.mockRejectedValueOnce(new Error('归档失败'))
    listFn.mockResolvedValue({ data: { items: [activeRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(activeRow)
    const archiveHandler = collectClickHandlers(vnode).find((h) => h.text.includes('归档'))!
    await archiveHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('deleteFn 失败时调用 message.error', async () => {
    deleteFn.mockRejectedValueOnce(new Error('删除失败'))
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const actionsCol = getActionsCol(wrapper)
    const vnode = actionsCol.render(draftRow)
    const deleteHandler = collectPositiveClickHandlers(vnode).find((h) => h.text.includes('删除'))!
    await deleteHandler.fn()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('template_type 列 render 返回中文标签', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const typeCol = cols.find((c) => c.key === 'template_type')
    expect(typeCol.render({ template_type: 'normal' })).toBe('普通发票')
    expect(typeCol.render({ template_type: 'vat' })).toBe('增值税发票')
    expect(typeCol.render({ template_type: 'special' })).toBe('专用发票')
    expect(typeCol.render({ template_type: 'unknown' })).toBe('unknown')
    expect(typeCol.render({ template_type: undefined })).toBe('-')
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

  it('updated_at 列 render 格式化日期时间', async () => {
    listFn.mockResolvedValue({ data: { items: [draftRow], total: 1 } })
    const wrapper = mountView()
    await flushPromises()
    const cols = getColumns(wrapper)
    const dateCol = cols.find((c) => c.key === 'updated_at')
    expect(dateCol.render({ updated_at: '2024-01-15T10:30:00Z' })).toBe('2024-01-15 10:30:00')
    expect(dateCol.render({ updated_at: null })).toBe('-')
    expect(dateCol.render({ updated_at: undefined })).toBe('-')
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

/** 收集 VNode 树中的所有文本（用于检测按钮是否渲染） */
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
        const r = v.children()
        if (Array.isArray(r)) r.forEach(walk); else walk(r)
      } else if (Array.isArray(v.children)) {
        v.children.forEach(walk)
      } else if (typeof v.children === 'object') {
        Object.values(v.children).forEach((s: any) => {
          if (typeof s === 'function') { const r = s(); if (Array.isArray(r)) r.forEach(walk); else walk(r) }
          else walk(s)
        })
      }
    }
  }
  walk(vnode)
  return texts.join('')
}

/** 收集 VNode 树中的 onClick 处理函数 */
function collectClickHandlers(vnode: any): Array<{ fn: Function; text: string }> {
  const handlers: Array<{ fn: Function; text: string }> = []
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
      if (typeof v.props.onClick === 'function') handlers.push({ fn: v.props.onClick, text: getText(v) })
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

/** 收集 VNode 树中的 onPositiveClick 处理函数（NPopconfirm） */
function collectPositiveClickHandlers(vnode: any): Array<{ fn: Function; text: string }> {
  const handlers: Array<{ fn: Function; text: string }> = []
  function getText(v: any): string {
    if (v == null) return ''
    if (typeof v === 'string') return v
    if (v.children != null) {
      if (typeof v.children === 'function') {
        const r = v.children()
        return Array.isArray(r) ? r.map(getText).join('') : getText(r)
      }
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
    if (v.props) {
      if (typeof v.props.onPositiveClick === 'function') handlers.push({ fn: v.props.onPositiveClick, text: getText(v) })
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
