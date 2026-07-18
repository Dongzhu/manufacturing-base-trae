// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { h, nextTick } from 'vue'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInputNumber, NInput,
  NTag, NSpace, NPopconfirm,
} from 'naive-ui'
import OutboundView from './OutboundView.vue'

const mockPush = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { listState, listOutboundOrdersFn, createOutboundOrderFn, updateOutboundOrderFn, deleteOutboundOrderFn, confirmOutboundOrderFn, reviseOutboundOrderFn, listWarehousesFn, listMaterialsFn, scopeState, workCtxState, loadFn, handlePageChangeFn, handlePageSizeChangeFn, handleCheckFn, batchDeleteFn } = vi.hoisted(() => ({
  listState: {
    loadingValue: false,
    dataValue: [] as any[],
    totalValue: 0,
    hasSelectionValue: false,
    selectedCountValue: 0,
  },
  listOutboundOrdersFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  createOutboundOrderFn: vi.fn(async () => ({})),
  updateOutboundOrderFn: vi.fn(async () => ({})),
  deleteOutboundOrderFn: vi.fn(async () => ({})),
  confirmOutboundOrderFn: vi.fn(async () => ({})),
  reviseOutboundOrderFn: vi.fn(async () => ({})),
  listWarehousesFn: vi.fn(async () => ({ data: [{ id: 'w1', name: '仓库A' }] })),
  listMaterialsFn: vi.fn(async () => ({ data: { items: [{ id: 'm1', name: '物料A' }] } })),
  scopeState: { scopeParams: {} },
  workCtxState: { correlation_id: '', mode: 'global', label: '' },
  loadFn: vi.fn(async () => {}),
  handlePageChangeFn: vi.fn(),
  handlePageSizeChangeFn: vi.fn(),
  handleCheckFn: vi.fn(),
  batchDeleteFn: vi.fn(async () => {}),
}))

vi.mock('@/api/warehouse', () => ({
  listOutboundOrders: (...args: any[]) => listOutboundOrdersFn(...args),
  createOutboundOrder: (...args: any[]) => createOutboundOrderFn(...args),
  updateOutboundOrder: (...args: any[]) => updateOutboundOrderFn(...args),
  deleteOutboundOrder: (...args: any[]) => deleteOutboundOrderFn(...args),
  confirmOutboundOrder: (...args: any[]) => confirmOutboundOrderFn(...args),
  reviseOutboundOrder: (...args: any[]) => reviseOutboundOrderFn(...args),
  listWarehouses: (...args: any[]) => listWarehousesFn(...args),
  OUTBOUND_STATUS: { draft: '草稿', confirmed: '已确认', shipped: '已发货' },
}))

vi.mock('@/api/purchase', () => ({
  listMaterials: (...args: any[]) => listMaterialsFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: workCtxState,
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => workCtxState,
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: computed(() => listState.loadingValue),
      data: computed(() => listState.dataValue),
      total: computed(() => listState.totalValue),
      page: ref(1),
      pageSize: ref(10),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => listState.hasSelectionValue),
      selectedCount: computed(() => listState.selectedCountValue),
      statusFilter: ref(''),
      load: loadFn,
      handlePageChange: handlePageChangeFn,
      handlePageSizeChange: handlePageSizeChangeFn,
      handleCheck: handleCheckFn,
      getRowKey: (row: any) => row.id,
      batchDelete: batchDeleteFn,
    }),
  }
})

vi.mock('@/components/ImportExportToolbar.vue', () => ({
  default: { name: 'ImportExportToolbar', template: '<div class="import-export-toolbar-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', props: ['correlationId', 'compact'], template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/LinkageSummaryChip.vue', () => ({
  default: { name: 'LinkageSummaryChip', props: ['correlationId'], template: '<span class="linkage-summary-chip-stub" />' },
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
  default: {
    name: 'TableActions',
    props: ['row', 'actions'],
    computed: {
      visibleActions() {
        return (this as any).actions.filter((a: any) => !a.showWhen || a.showWhen((this as any).row))
      },
    },
    template: '<div class="table-actions-stub"><button v-for="a in visibleActions" :key="a.key" class="ta-btn" @click="a.handler(row)">{{ a.label }}</button></div>',
  },
}))

const stubs = {
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading'],
    setup(props: any) {
      return () => h('div', { class: 'n-data-table' },
        (props.data || []).map((row: any, i: number) =>
          h('div', { class: 'data-row', key: i },
            (props.columns || []).map((col: any) => {
              if (col.type === 'selection') return null
              if (typeof col.render === 'function') return col.render(row)
              return h('span', { class: `col-${col.key}` }, row[col.key] ?? '')
            }).filter(Boolean),
          ),
        ),
      )
    },
  },
  [NButton.name]: { props: ['type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NModal.name]: { props: ['show', 'title'], template: '<div v-if="show" class="n-modal"><div class="n-modal-title">{{ title }}</div><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" :value="value" @change="$emit(\'update:value\', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>', emits: ['update:value'] },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" :value="value" @input="$emit(\'update:value\', Number($event.target.value))" />', emits: ['update:value'] },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />', emits: ['update:value'] },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag" :data-type="type"><slot /></span>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /><button class="n-popconfirm-positive" @click="$emit(\'positive-click\')">确认</button></div>', emits: ['positive-click'] },
}

function mountView() {
  return mountWithPlugins(OutboundView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('OutboundView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listOutboundOrdersFn.mockClear()
    createOutboundOrderFn.mockClear()
    updateOutboundOrderFn.mockClear()
    deleteOutboundOrderFn.mockClear()
    confirmOutboundOrderFn.mockClear()
    reviseOutboundOrderFn.mockClear()
    listWarehousesFn.mockClear()
    listMaterialsFn.mockClear()
    loadFn.mockClear()
    handlePageChangeFn.mockClear()
    handlePageSizeChangeFn.mockClear()
    handleCheckFn.mockClear()
    batchDeleteFn.mockClear()
    listState.loadingValue = false
    listState.dataValue = []
    listState.totalValue = 0
    listState.hasSelectionValue = false
    listState.selectedCountValue = 0
    scopeState.scopeParams = {}
    workCtxState.correlation_id = ''
    workCtxState.mode = 'global'
    workCtxState.label = ''
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('出库备运')
  })

  it('渲染副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('FQC')
  })

  it('渲染新建出库单按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    expect(btn).toBeTruthy()
  })

  it('点击新建出库单按钮打开 Modal', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空数据时显示 EmptyHint', () => {
    listState.dataValue = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无出库单')
  })

  it('有数据时渲染数据表格', () => {
    listState.dataValue = [
      { id: 'o1', doc_no: 'OUT001', status: 'draft' },
      { id: 'o2', doc_no: 'OUT002', status: 'confirmed' },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(2)
    expect(wrapper.text()).toContain('OUT001')
  })

  it('hasSelection 时显示批量工具栏', () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.find('.batch-toolbar').text()).toContain('已选 2 项')
  })

  it('无选择时不显示批量工具栏', () => {
    listState.hasSelectionValue = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  it('渲染 ImportExportToolbar 与 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('点击 EmptyHint action 打开新建 Modal', async () => {
    const wrapper = mountView()
    await wrapper.findComponent({ name: 'EmptyHint' }).vm.$emit('action')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  // ─────────────────────────────────────────────────────────────
  // 行操作（详情 / 编辑 / 确认 / 退回 / 删除）
  // ─────────────────────────────────────────────────────────────
  it('点击详情按钮跳转到出库单详情页', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const detailBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('详情'))
    expect(detailBtn).toBeTruthy()
    await detailBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'warehouse-outbound-detail', params: { id: 'o1' } })
  })

  it('点击编辑按钮打开 Modal 并预填表单（仅 draft 状态）', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', material_id: 'm1', warehouse_id: 'w1', quantity: 5, lot_no: 'L001', remark: '备注', correlation_id: 'corr1' }]
    const wrapper = mountView()
    const editBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeTruthy()
    await editBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('编辑出库单')
    expect(listWarehousesFn).toHaveBeenCalled()
    expect(listMaterialsFn).toHaveBeenCalled()
  })

  it('点击确认出库按钮调用 confirmOutboundOrder 并显示成功消息', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const confirmBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('确认出库'))
    expect(confirmBtn).toBeTruthy()
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect(confirmOutboundOrderFn).toHaveBeenCalledWith('o1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已确认出库，库存已扣减')
    expect(loadFn).toHaveBeenCalled()
  })

  it('确认出库失败时显示错误消息', async () => {
    confirmOutboundOrderFn.mockRejectedValueOnce(new Error('确认失败原因'))
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const confirmBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('确认出库'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('确认失败原因')
  })

  it('确认出库失败时非 Error 显示默认错误消息', async () => {
    confirmOutboundOrderFn.mockRejectedValueOnce('boom')
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const confirmBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('确认出库'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('确认失败')
  })

  it('点击退回修正按钮调用 reviseOutboundOrder 并显示成功消息（仅 confirmed 状态）', async () => {
    listState.dataValue = [{ id: 'o2', doc_no: 'OUT002', status: 'confirmed' }]
    const wrapper = mountView()
    const reviseBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('退回修正'))
    expect(reviseBtn).toBeTruthy()
    await reviseBtn!.trigger('click')
    await flushPromises()
    expect(reviseOutboundOrderFn).toHaveBeenCalledWith('o2', '退回修正')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已退回草稿')
    expect(loadFn).toHaveBeenCalled()
  })

  it('退回修正失败时显示错误消息', async () => {
    reviseOutboundOrderFn.mockRejectedValueOnce(new Error('退回出错'))
    listState.dataValue = [{ id: 'o2', doc_no: 'OUT002', status: 'confirmed' }]
    const wrapper = mountView()
    const reviseBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('退回修正'))
    await reviseBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('退回出错')
  })

  it('退回修正失败时非 Error 显示默认错误消息', async () => {
    reviseOutboundOrderFn.mockRejectedValueOnce(null)
    listState.dataValue = [{ id: 'o2', doc_no: 'OUT002', status: 'confirmed' }]
    const wrapper = mountView()
    const reviseBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('退回修正'))
    await reviseBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('退回失败')
  })

  it('点击删除按钮调用 deleteOutboundOrder 并显示成功消息', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    expect(deleteBtn).toBeTruthy()
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect(deleteOutboundOrderFn).toHaveBeenCalledWith('o1')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已删除')
    expect(loadFn).toHaveBeenCalled()
  })

  it('删除失败时显示错误消息', async () => {
    deleteOutboundOrderFn.mockRejectedValueOnce(new Error('删除失败原因'))
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('删除失败原因')
  })

  it('删除失败时非 Error 显示默认错误消息', async () => {
    deleteOutboundOrderFn.mockRejectedValueOnce(undefined)
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const deleteBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('删除'))
    await deleteBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('draft 状态显示全部操作按钮（详情/编辑/确认/删除）', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '编辑', '确认出库', '删除']))
    expect(labels).not.toContain('退回修正')
  })

  it('confirmed 状态显示退回修正按钮（不显示编辑/确认/删除）', () => {
    listState.dataValue = [{ id: 'o2', doc_no: 'OUT002', status: 'confirmed' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(expect.arrayContaining(['详情', '退回修正']))
    expect(labels).not.toContain('编辑')
    expect(labels).not.toContain('确认出库')
    expect(labels).not.toContain('删除')
  })

  it('shipped 状态只显示详情按钮', () => {
    listState.dataValue = [{ id: 'o3', doc_no: 'OUT003', status: 'shipped' }]
    const wrapper = mountView()
    const labels = wrapper.findAll('.ta-btn').map((b) => b.text())
    expect(labels).toEqual(['详情'])
  })

  // ─────────────────────────────────────────────────────────────
  // 表单提交（新建 / 编辑 / 校验 / 错误）
  // ─────────────────────────────────────────────────────────────
  it('新建出库单时调用 loadOptions 加载物料与仓库', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    expect(listWarehousesFn).toHaveBeenCalled()
    expect(listMaterialsFn).toHaveBeenCalled()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('新建出库单')
  })

  it('提交表单未选择物料和仓库时显示警告', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请选择物料和仓库')
    expect(createOutboundOrderFn).not.toHaveBeenCalled()
  })

  it('提交新建表单调用 createOutboundOrder 并显示成功消息', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    // 选择物料（第一个 select）和仓库（第二个 select）
    const selects = wrapper.findAll('.n-select')
    await selects[0].setValue('m1')
    await selects[1].setValue('w1')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(createOutboundOrderFn).toHaveBeenCalledWith(expect.objectContaining({ material_id: 'm1', warehouse_id: 'w1' }))
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('出库单已创建')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    expect(loadFn).toHaveBeenCalled()
  })

  it('提交编辑表单调用 updateOutboundOrder 并显示成功消息', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', material_id: 'm1', warehouse_id: 'w1', quantity: 5, lot_no: 'L001', remark: '', correlation_id: '' }]
    const wrapper = mountView()
    const editBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('编辑'))
    await editBtn!.trigger('click')
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(updateOutboundOrderFn).toHaveBeenCalledWith('o1', expect.objectContaining({ material_id: 'm1', warehouse_id: 'w1' }))
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('已更新')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    expect(loadFn).toHaveBeenCalled()
  })

  it('提交表单失败时显示错误消息', async () => {
    createOutboundOrderFn.mockRejectedValue(new Error('服务器错误'))
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    const selects = wrapper.findAll('.n-select')
    await selects[0].setValue('m1')
    await selects[1].setValue('w1')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    await nextTick()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('服务器错误')
    expect((wrapper as any).__naive.message.success).not.toHaveBeenCalled()
    createOutboundOrderFn.mockReset()
    createOutboundOrderFn.mockImplementation(async () => ({}))
  })

  it('提交表单失败时非 Error 显示默认错误消息', async () => {
    createOutboundOrderFn.mockRejectedValueOnce('boom')
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    const selects = wrapper.findAll('.n-select')
    await selects[0].setValue('m1')
    await selects[1].setValue('w1')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text() === '保存')
    await saveBtn!.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('操作失败')
  })

  it('点击取消按钮关闭 Modal', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text() === '取消')
    await cancelBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  // ─────────────────────────────────────────────────────────────
  // 批量删除
  // ─────────────────────────────────────────────────────────────
  it('批量删除点击确认后调用 batchDelete 与 load', async () => {
    listState.hasSelectionValue = true
    listState.selectedCountValue = 2
    const wrapper = mountView()
    const positiveBtn = wrapper.find('.n-popconfirm-positive')
    expect(positiveBtn.exists()).toBe(true)
    await positiveBtn.trigger('click')
    await flushPromises()
    expect(batchDeleteFn).toHaveBeenCalled()
    expect(loadFn).toHaveBeenCalled()
  })

  // ─────────────────────────────────────────────────────────────
  // 列渲染函数
  // ─────────────────────────────────────────────────────────────
  it('物料列渲染 material_name 或 material_id', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', material_name: '物料A' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('物料A')
  })

  it('物料列无 material_name 时渲染 material_id', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', material_id: 'mid-123' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('mid-123')
  })

  it('状态列渲染对应 NTag type（draft→default）', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.exists()).toBe(true)
    expect(tag.attributes('data-type')).toBe('default')
    expect(tag.text()).toContain('草稿')
  })

  it('状态列渲染对应 NTag type（confirmed→success）', () => {
    listState.dataValue = [{ id: 'o2', doc_no: 'OUT002', status: 'confirmed' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('success')
    expect(tag.text()).toContain('已确认')
  })

  it('状态列渲染对应 NTag type（shipped→info）', () => {
    listState.dataValue = [{ id: 'o3', doc_no: 'OUT003', status: 'shipped' }]
    const wrapper = mountView()
    const tag = wrapper.find('.n-tag')
    expect(tag.attributes('data-type')).toBe('info')
    expect(tag.text()).toContain('已发货')
  })

  it('链路列有 correlation_id 时渲染 LinkageSummaryChip', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', correlation_id: 'corr-1' }]
    const wrapper = mountView()
    expect(wrapper.find('.linkage-summary-chip-stub').exists()).toBe(true)
  })

  it('链路列无 correlation_id 时显示短横线', () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', correlation_id: '' }]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('—')
  })

  // ─────────────────────────────────────────────────────────────
  // EntityLinkagePanel
  // ─────────────────────────────────────────────────────────────
  it('Modal 打开且 linkageCorrelationId 存在时渲染 EntityLinkagePanel', async () => {
    workCtxState.correlation_id = 'ctx-corr-1'
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建出库单'))
    await btn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(true)
  })

  it('编辑时 linkageCorrelationId 从订单数据获取', async () => {
    listState.dataValue = [{ id: 'o1', doc_no: 'OUT001', status: 'draft', material_id: 'm1', warehouse_id: 'w1', quantity: 1, lot_no: '', remark: '', correlation_id: 'order-corr-1' }]
    const wrapper = mountView()
    const editBtn = wrapper.findAll('.ta-btn').find((b) => b.text().includes('编辑'))
    await editBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(true)
  })
})
