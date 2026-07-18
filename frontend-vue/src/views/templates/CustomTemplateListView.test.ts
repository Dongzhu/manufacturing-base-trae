import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed } from 'vue'
import {
  NButton, NDataTable, NSpin, NCard, NTag, NModal, NForm, NFormItem,
  NInput, NSelect, NSpace, NTabPane, NTabs, NPopconfirm,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import CustomTemplateListView from './CustomTemplateListView.vue'

// 共享 mock 状态
const state = vi.hoisted(() => ({
  items: [] as any[],
  hasSelection: false,
  selectedCount: 0,
  loadFn: vi.fn(async () => {}),
  batchDeleteFn: vi.fn(async () => true),
  listFn: vi.fn(),
  createFn: vi.fn(),
  updateFn: vi.fn(),
  deleteFn: vi.fn(),
  renderFn: vi.fn(),
  listInspectionsFn: vi.fn(),
  listOrdersFn: vi.fn(),
  listShipmentsFn: vi.fn(),
  listFieldRecordsFn: vi.fn(),
  listContractsFn: vi.fn(),
}))

vi.mock('@/api/templates', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listCustomTemplates: (...args: any[]) => state.listFn(...args),
    createCustomTemplate: (...args: any[]) => state.createFn(...args),
    updateCustomTemplate: (...args: any[]) => state.updateFn(...args),
    deleteCustomTemplate: (...args: any[]) => state.deleteFn(...args),
    renderTemplate: (...args: any[]) => state.renderFn(...args),
  }
})

vi.mock('@/api/quality', () => ({
  listInspections: (...args: any[]) => state.listInspectionsFn(...args),
}))
vi.mock('@/api/purchase', () => ({
  listOrders: (...args: any[]) => state.listOrdersFn(...args),
  ORDER_STATUS: {},
}))
vi.mock('@/api/logistics', () => ({
  listShipments: (...args: any[]) => state.listShipmentsFn(...args),
  SHIPMENT_STATUS: {},
}))
vi.mock('@/api/field', () => ({
  listFieldRecords: (...args: any[]) => state.listFieldRecordsFn(...args),
  FIELD_STATUS: {},
}))
vi.mock('@/api/contract', () => ({
  listContracts: (...args: any[]) => state.listContractsFn(...args),
  CONTRACT_TYPES: { purchase: '采购合同', sales: '销售合同' },
  CONTRACT_STATUS: { draft: { label: '草稿' } },
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(false),
      data: ref(state.items),
      total: ref(state.items.length),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref<(string | number)[]>([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      searchKeyword: ref(''),
      statusFilter: ref(null),
      load: state.loadFn,
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      batchDelete: state.batchDeleteFn,
    }),
  }
})

vi.mock('@/components/ReportLayoutEditor.vue', () => ({
  default: { name: 'ReportLayoutEditor', props: ['modelValue', 'entityType'], emits: ['update:modelValue', 'compiled'], template: '<div class="report-layout-editor-stub"></div>' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', props: ['entityKey'], template: '<div class="capability-tags-stub"></div>' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: { name: 'EmptyHint', props: ['title', 'description', 'actionLabel'], emits: ['action'], template: '<div class="empty-hint-stub">{{ title }}</div>' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', props: ['row', 'actions'], template: '<div class="table-actions-stub"></div>' },
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(CustomTemplateListView, {
    global: {
      stubs: {
        [NButton.name]: NoAttrs(
          '<button class="n-button" :loading="loading" @click="$emit(\'click\')"><slot /></button>',
          ['loading'],
        ),
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.template_code }}</div></div>',
          ['data', 'columns'],
        ),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot v-if="!show" /></div>', ['show']),
        [NCard.name]: NoAttrs(
          '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot name="header-extra" /><slot /></div>',
          ['title'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NModal.name]: NoAttrs(
          '<div v-if="show" class="n-modal"><div v-if="title" class="modal-title">{{ title }}</div><slot /><slot name="footer" /></div>',
          ['show', 'title'],
        ),
        [NForm.name]: NoAttrs('<div class="n-form"><slot /></div>'),
        [NFormItem.name]: NoAttrs('<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>', ['label']),
        [NInput.name]: NoAttrs(
          '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
          ['value'],
        ),
        [NSelect.name]: NoAttrs(
          '<div class="n-select" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value', 'options'],
        ),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NTabPane.name]: NoAttrs('<div class="n-tab-pane">{{ tab }}<slot /></div>', ['name', 'tab']),
        [NTabs.name]: NoAttrs('<div class="n-tabs"><slot /></div>'),
        [NPopconfirm.name]: NoAttrs(
          '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        ),
      },
    },
  })
}

describe('CustomTemplateListView', () => {
  beforeEach(() => {
    state.items = []
    state.hasSelection = false
    state.selectedCount = 0
    state.listFn.mockReset()
    state.createFn.mockReset()
    state.updateFn.mockReset()
    state.deleteFn.mockReset()
    state.renderFn.mockReset()
    state.listInspectionsFn.mockReset()
    state.listOrdersFn.mockReset()
    state.listShipmentsFn.mockReset()
    state.listFieldRecordsFn.mockReset()
    state.listContractsFn.mockReset()
    state.loadFn.mockClear()
    state.batchDeleteFn.mockClear()
    state.batchDeleteFn.mockResolvedValue(true)
  })

  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('h2').text()).toBe('报告模板')
    expect(wrapper.find('.subtitle').text()).toContain('网页模板')
  })

  it('渲染 EntityCapabilityTags 组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.capability-tags-stub').exists()).toBe(true)
  })

  it('渲染新建模板按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    expect(btn).toBeTruthy()
  })

  it('点击新建模板按钮打开编辑器模态框', async () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('编辑器标题为新建报告模板', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await btn!.trigger('click')
    expect(wrapper.find('.modal-title').text()).toBe('新建报告模板')
  })

  it('编辑器中渲染模板编码/名称/关联实体表单项', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await btn!.trigger('click')
    const labels = wrapper.findAll('.n-form-item label').map((l) => l.text())
    expect(labels).toContain('模板编码')
    expect(labels).toContain('模板名称')
    expect(labels).toContain('关联实体')
  })

  it('编辑器中渲染 NTabs 三个标签页', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await btn!.trigger('click')
    const tabs = wrapper.findAll('.n-tab-pane').map((t) => t.text())
    // source 和 preview 一定存在；layout 仅合同类型显示
    expect(tabs.some((t) => t.includes('源码编辑'))).toBe(true)
    expect(tabs.some((t) => t.includes('实时预览'))).toBe(true)
  })

  it('空数据时渲染 EmptyHint 组件', () => {
    state.items = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
  })

  it('有数据时渲染 NDataTable 与数据行', () => {
    state.items = [
      { id: 't1', template_code: 'RPT-001', template_name: '质检报告模板', entity_type: 'quality_report', is_default: true },
      { id: 't2', template_code: 'RPT-002', template_name: '采购报告模板', entity_type: 'purchase_order', is_default: false },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    const rows = wrapper.findAll('.data-row')
    expect(rows.length).toBe(2)
    expect(rows[0].text()).toContain('RPT-001')
  })

  it('点击取消按钮关闭编辑器', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await createBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().trim() === '取消')
    await cancelBtn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('点击保存按钮调用 createCustomTemplate', async () => {
    state.createFn.mockResolvedValue({ id: 'new-1' })
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    await createBtn!.trigger('click')
    // 填入 template_name 以通过 submit 校验
    const comp = wrapper.findComponent(CustomTemplateListView)
    ;(comp.vm as any).form.template_name = '测试模板'
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.createFn).toHaveBeenCalled()
  })
})

describe('CustomTemplateListView - 编辑与删除', () => {
  beforeEach(() => {
    state.items = []
    state.hasSelection = false
    state.selectedCount = 0
    state.listFn.mockReset()
    state.createFn.mockReset()
    state.updateFn.mockReset()
    state.deleteFn.mockReset()
    state.renderFn.mockReset()
    state.listInspectionsFn.mockReset()
    state.listOrdersFn.mockReset()
    state.listShipmentsFn.mockReset()
    state.listFieldRecordsFn.mockReset()
    state.listContractsFn.mockReset()
    state.loadFn.mockClear()
    state.batchDeleteFn.mockClear()
    state.batchDeleteFn.mockResolvedValue(true)
  })

  it('openEdit 加载 quality_report 模板填入表单（非合同实体不显示布局编辑器）', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't1',
      template_code: 'RPT-001',
      template_name: '质检模板',
      entity_type: 'quality_report',
      template_type: 'html',
      content: '<html>quality</html>',
      is_default: true,
      data_mapping: {},
    })
    await wrapper.vm.$nextTick()
    expect(vm.form.template_code).toBe('RPT-001')
    expect(vm.form.template_name).toBe('质检模板')
    expect(vm.form.entity_type).toBe('quality_report')
    expect(vm.form.content).toBe('<html>quality</html>')
    expect(vm.form.is_default).toBe(true)
    expect(vm.editingId).toBe('t1')
    // 非合同实体不显示布局标签页
    expect(vm.showLayoutEditor).toBe(false)
    expect(vm.editorTab).toBe('source')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('openEdit 加载 contract 模板时显示布局编辑器并解析 layout_blocks', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't2',
      template_code: 'RPT-CONTRACT',
      template_name: '合同模板',
      entity_type: 'contract',
      template_type: 'html',
      content: '',
      is_default: false,
      data_mapping: { layout_blocks: ['header', 'title', 'signature'] },
    })
    await wrapper.vm.$nextTick()
    expect(vm.showLayoutEditor).toBe(true)
    expect(vm.editorTab).toBe('layout')
    expect(vm.layoutBlockIds).toEqual(['header', 'title', 'signature'])
  })

  it('openEdit 加载 contract 模板无 layout_blocks 时使用默认布局', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't3',
      template_code: 'RPT-C2',
      template_name: '合同模板2',
      entity_type: 'contract',
      content: '',
      data_mapping: {},
    })
    await wrapper.vm.$nextTick()
    expect(vm.layoutBlockIds.length).toBeGreaterThan(0)
    // 默认布局应包含必选 block
    expect(vm.layoutBlockIds).toContain('header')
    expect(vm.layoutBlockIds).toContain('title')
  })

  it('openEdit 处理 data_mapping 为字符串的情况', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't4',
      template_code: 'RPT-C3',
      template_name: '合同模板3',
      entity_type: 'contract',
      content: '',
      data_mapping: '{"layout_blocks":["header","body"]}',
    })
    await wrapper.vm.$nextTick()
    expect(vm.layoutBlockIds).toEqual(['header', 'body'])
  })

  it('openEdit 处理 data_mapping 为 null 的情况', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't5',
      template_code: 'RPT-C4',
      template_name: '合同模板4',
      entity_type: 'contract',
      content: '',
      data_mapping: null,
    })
    await wrapper.vm.$nextTick()
    expect(vm.layoutBlockIds.length).toBeGreaterThan(0)
  })

  it('submit 编辑模式调用 updateCustomTemplate', async () => {
    state.updateFn.mockResolvedValue({ id: 't1' })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openEdit({
      id: 't1',
      template_code: 'RPT-001',
      template_name: '原名称',
      entity_type: 'quality_report',
      content: '<html/>',
      data_mapping: {},
    })
    vm.form.template_name = '新名称'
    await vm.submit()
    await vi.dynamicImportSettled()
    expect(state.updateFn).toHaveBeenCalledWith('t1', expect.objectContaining({ template_name: '新名称' }))
    expect(state.createFn).not.toHaveBeenCalled()
    // 保存后关闭编辑器并重新加载
    expect(vm.showEditor).toBe(false)
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('submit 编码或名称为空时显示警告不保存', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.template_code = ''
    vm.form.template_name = ''
    await vm.submit()
    expect(state.createFn).not.toHaveBeenCalled()
    expect(state.updateFn).not.toHaveBeenCalled()
    expect(vm.showEditor).toBe(true)
  })

  it('submit 创建失败时显示错误消息', async () => {
    state.createFn.mockRejectedValue(new Error('服务器错误'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.template_code = 'RPT-X'
    vm.form.template_name = '测试'
    await vm.submit()
    await vi.dynamicImportSettled()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('服务器错误')
  })

  it('submit 合同实体时调用 syncLayoutToContent 同步布局', async () => {
    state.createFn.mockResolvedValue({ id: 'new-c' })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openCreate()
    vm.form.entity_type = 'contract'
    vm.form.template_code = 'RPT-CONTRACT'
    vm.form.template_name = '合同模板'
    await vm.submit()
    await vi.dynamicImportSettled()
    expect(state.createFn).toHaveBeenCalled()
    const payload = state.createFn.mock.calls[0][0]
    // content 应为编译后的布局 JSON，data_mapping 应包含 layout_blocks
    expect(payload.data_mapping).toHaveProperty('layout_blocks')
  })

  it('handleDelete 成功时调用 deleteCustomTemplate 并重新加载', async () => {
    state.deleteFn.mockResolvedValue(undefined)
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    await vm.handleDelete('t-del')
    await vi.dynamicImportSettled()
    expect(state.deleteFn).toHaveBeenCalledWith('t-del')
    expect(wrapper.__naive!.message.success).toHaveBeenCalledWith('已删除')
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('handleDelete 失败时显示错误消息', async () => {
    state.deleteFn.mockRejectedValue(new Error('删除失败'))
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    await vm.handleDelete('t-del')
    await vi.dynamicImportSettled()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('删除失败')
  })

  it('handleBatchDelete 调用 batchDelete 并重新加载', async () => {
    state.batchDeleteFn.mockResolvedValue(true)
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    await vm.handleBatchDelete()
    await vi.dynamicImportSettled()
    expect(state.batchDeleteFn).toHaveBeenCalled()
    // batchDelete 接收回调函数和成功消息
    const [callback, successMsg] = state.batchDeleteFn.mock.calls[0]
    expect(typeof callback).toBe('function')
    expect(successMsg).toBe('已删除选中模板')
    expect(state.loadFn).toHaveBeenCalled()
  })

  it('hasSelection=true 时显示批量删除工具栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.items = [{ id: 't1', template_code: 'R1', template_name: 'A', entity_type: 'quality_report' }]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })
})

describe('CustomTemplateListView - 预览与布局同步', () => {
  beforeEach(() => {
    state.items = []
    state.hasSelection = false
    state.selectedCount = 0
    state.listFn.mockReset()
    state.createFn.mockReset()
    state.updateFn.mockReset()
    state.deleteFn.mockReset()
    state.renderFn.mockReset()
    state.listInspectionsFn.mockReset()
    state.listOrdersFn.mockReset()
    state.listShipmentsFn.mockReset()
    state.listFieldRecordsFn.mockReset()
    state.listContractsFn.mockReset()
    state.loadFn.mockClear()
    state.batchDeleteFn.mockClear()
  })

  it('onLayoutCompiled 更新 form.content 和 data_mapping', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.layoutBlockIds = ['header', 'title']
    vm.onLayoutCompiled('<compiled-html>')
    expect(vm.form.content).toBe('<compiled-html>')
    expect(vm.form.data_mapping).toEqual({ layout_blocks: ['header', 'title'] })
  })

  it('syncLayoutToContent 在合同实体时编译布局到 content', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'contract'
    vm.layoutBlockIds = ['header', 'title', 'body']
    vm.syncLayoutToContent()
    // content 应为 JSON 字符串，包含编译后的布局
    expect(typeof vm.form.content).toBe('string')
    const parsed = JSON.parse(vm.form.content)
    expect(Array.isArray(parsed)).toBe(true)
    expect(parsed.length).toBeGreaterThan(0)
    expect(vm.form.data_mapping).toEqual({ layout_blocks: ['header', 'title', 'body'] })
  })

  it('syncLayoutToContent 在非合同实体时不操作', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'quality_report'
    vm.form.content = 'original'
    vm.syncLayoutToContent()
    expect(vm.form.content).toBe('original')
  })

  it('onPreview quality_report 加载检验数据并渲染模板', async () => {
    state.listInspectionsFn.mockResolvedValue({
      data: {
        items: [{
          inspection_no: 'INS-001',
          inspection_type: '外观',
          result: 'pass',
          measurements: '{"length": 10}',
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<rendered-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'quality_report'
    vm.form.content = '<template>'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listInspectionsFn).toHaveBeenCalled()
    expect(state.renderFn).toHaveBeenCalledWith('quality_report', expect.any(Object), '<template>')
    expect(vm.previewHtml).toBe('<rendered-html>')
    expect(vm.previewLoading).toBe(false)
  })

  it('onPreview purchase_order 加载采购订单数据', async () => {
    state.listOrdersFn.mockResolvedValue({
      data: {
        items: [{
          order_no: 'PO-001',
          supplier: { name: '供应商A' },
          status: 'confirmed',
          order_date: '2024-01-01',
          currency: 'CNY',
          total_amount: 1000,
          items: [{ material: { code: 'M1', name: '物料1' }, quantity: 10, unit_price: 100, amount: 1000 }],
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<po-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'purchase_order'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listOrdersFn).toHaveBeenCalled()
    expect(state.renderFn).toHaveBeenCalled()
    expect(vm.previewHtml).toBe('<po-html>')
  })

  it('onPreview shipment 加载发货单数据', async () => {
    state.listShipmentsFn.mockResolvedValue({
      data: {
        items: [{
          shipment_no: 'SH-001',
          carrier: '快递A',
          tracking_no: 'T123',
          status: 'shipped',
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<ship-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'shipment'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listShipmentsFn).toHaveBeenCalled()
    expect(vm.previewHtml).toBe('<ship-html>')
  })

  it('onPreview acceptance_report 加载验收记录数据', async () => {
    state.listFieldRecordsFn.mockResolvedValue({
      data: {
        items: [{
          doc_no: 'ACC-001',
          status: 'completed',
          ext_data: { field1: 'value1' },
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<acc-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'acceptance_report'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listFieldRecordsFn).toHaveBeenCalledWith('acceptances', expect.any(Object))
    expect(vm.previewHtml).toBe('<acc-html>')
  })

  it('onPreview contract_purchase 加载采购合同数据', async () => {
    state.listContractsFn.mockResolvedValue({
      data: {
        items: [{
          contract_no: 'C-001',
          title: '采购合同',
          contract_type: 'purchase',
          status: 'draft',
          party_type: 'supplier',
          party_name: '供应商',
          stage: 'signed',
          material_name: '物料',
          currency: 'CNY',
          total_amount: 5000,
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<contract-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'contract_purchase'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listContractsFn).toHaveBeenCalledWith(expect.objectContaining({ contract_type: 'purchase' }))
    expect(vm.previewHtml).toBe('<contract-html>')
  })

  it('onPreview contract_sales 加载销售合同数据', async () => {
    state.listContractsFn.mockResolvedValue({
      data: {
        items: [{
          contract_no: 'S-001',
          title: '销售合同',
          contract_type: 'sales',
          status: 'active',
          party_type: 'customer',
          party_name: '客户A',
          stage: 'executing',
          material_name: '产品',
          currency: 'USD',
          total_amount: 10000,
        }],
        total: 1,
      },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<sales-html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'contract_sales'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(state.listContractsFn).toHaveBeenCalledWith(expect.objectContaining({ contract_type: 'sales' }))
    expect(vm.previewHtml).toBe('<sales-html>')
  })

  it('onPreview 无数据时显示错误消息', async () => {
    state.listInspectionsFn.mockResolvedValue({ data: { items: [], total: 0 } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'quality_report'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('暂无检验记录，请先运行数据库种子')
    expect(vm.previewLoading).toBe(false)
  })

  it('onPreview 合同实体时先调用 syncLayoutToContent', async () => {
    state.listContractsFn.mockResolvedValue({
      data: { items: [{ contract_no: 'C-1', title: 'T', contract_type: 'sales', status: 'draft', party_type: 'customer', currency: 'CNY', total_amount: 0 }], total: 1 },
    })
    state.renderFn.mockResolvedValue({ data: { html: '<html>' } })
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'contract'
    vm.layoutBlockIds = ['header', 'title']
    await vm.onPreview()
    await vi.dynamicImportSettled()
    // 渲染时应使用 syncLayoutToContent 后的 content（JSON 字符串）
    const renderCall = state.renderFn.mock.calls[0]
    expect(typeof renderCall[2]).toBe('string')
    // 应为编译后的布局 JSON
    expect(() => JSON.parse(renderCall[2])).not.toThrow()
  })

  it('watch entity_type 切换到合同类型时自动设置默认布局', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.openCreate()
    // 初始为 quality_report，layoutBlockIds 为空
    expect(vm.layoutBlockIds).toEqual([])
    // 切换到合同类型
    vm.form.entity_type = 'contract'
    await wrapper.vm.$nextTick()
    // watch 应触发，设置默认布局
    expect(vm.layoutBlockIds.length).toBeGreaterThan(0)
    expect(vm.layoutBlockIds).toContain('header')
  })

  it('未知实体类型 onPreview 显示错误', async () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const vm = comp.vm as any
    vm.form.entity_type = 'unknown_type'
    await vm.onPreview()
    await vi.dynamicImportSettled()
    expect(wrapper.__naive!.message.error).toHaveBeenCalledWith('未知实体类型: unknown_type')
  })
})

describe('CustomTemplateListView - 列定义 render 函数', () => {
  it('is_default 列 render 返回"是"或"否"', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const columns = (comp.vm as any).columns as any[]
    const isDefaultCol = columns.find((c) => c.key === 'is_default')
    expect(isDefaultCol).toBeDefined()
    expect(isDefaultCol.render({ is_default: true })).toBe('是')
    expect(isDefaultCol.render({ is_default: false })).toBe('否')
  })

  it('actions 列 render 返回 TableActions VNode', () => {
    const wrapper = mountView()
    const comp = wrapper.findComponent(CustomTemplateListView)
    const columns = (comp.vm as any).columns as any[]
    const actionsCol = columns.find((c) => c.key === 'actions')
    expect(actionsCol).toBeDefined()
    const vnode = actionsCol.render({ id: 't1', template_code: 'C1', template_name: 'N1', entity_type: 'quality_report' })
    // h(TableActions, ...) 返回 VNode 对象
    expect(vnode).toBeTruthy()
    expect(typeof vnode).toBe('object')
  })
})
