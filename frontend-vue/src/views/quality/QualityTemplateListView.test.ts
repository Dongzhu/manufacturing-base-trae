import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NTabs, NTabPane,
} from 'naive-ui'
import QualityTemplateListView from './QualityTemplateListView.vue'

const { state, listFn, createFn, updateFn, deleteFn } = vi.hoisted(() => ({
  state: {
    loading: false,
    data: [] as any[],
    hasSelection: false,
    selectedCount: 0,
  },
  listFn: vi.fn(async () => ({ data: [] })),
  createFn: vi.fn(async () => ({ data: {} })),
  updateFn: vi.fn(async () => ({ data: {} })),
  deleteFn: vi.fn(async () => ({ data: {} })),
}))

vi.mock('@/api/quality', () => ({
  listTemplates: (...args: any[]) => listFn(...args),
  createQualityTemplate: (...args: any[]) => createFn(...args),
  updateQualityTemplate: (...args: any[]) => updateFn(...args),
  deleteQualityTemplate: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatInspectionType: (t: string) => t || '',
}))

vi.mock('@/components/SchemaFieldEditor.vue', () => ({
  default: { name: 'SchemaFieldEditor', props: ['fields'], template: '<div class="schema-field-editor-stub" />' },
}))
vi.mock('@/components/DynamicSchemaForm.vue', () => ({
  default: { name: 'DynamicSchemaForm', props: ['schema', 'modelValue'], template: '<div class="dynamic-schema-form-stub" />' },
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
  default: { name: 'TableActions', template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: { props: ['data', 'loading', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /><slot name="footer" /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NTabs.name]: { props: ['type'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane">{{ tab }}<slot /></div>' },
}

function mountView() {
  return mountWithPlugins(QualityTemplateListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeTemplate(overrides: Partial<any> = {}) {
  return {
    id: 't1',
    template_code: 'IQC001',
    template_name: 'IQC检验模板',
    template_type: 'IQC',
    is_default: false,
    schema_definition: { fields: [{ key: 'dim', type: 'number', label: '尺寸' }] },
    ...overrides,
  }
}

describe('QualityTemplateListView', () => {
  beforeEach(() => {
    state.loading = false
    state.data = []
    state.hasSelection = false
    state.selectedCount = 0
    listFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    deleteFn.mockClear()
  })

  it('渲染页面标题与副标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('检验模板')
    expect(wrapper.text()).toContain('字段定义 → 字段编辑 → 驱动动态检验表单')
  })

  it('渲染新建模板按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))
    expect(btn).toBeTruthy()
  })

  it('点击新建模板按钮打开新建弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))!
    await btn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('空数据时显示 EmptyHint', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无检验模板')
  })

  it('有数据时渲染 NDataTable', async () => {
    listFn.mockResolvedValueOnce({ data: [makeTemplate()] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(false)
  })

  it('hasSelection=true 时渲染批量操作栏', async () => {
    listFn.mockResolvedValueOnce({ data: [makeTemplate()] })
    const wrapper = mountView()
    await flushPromises()
    // 通过组件实例设置选择状态
    const comp = wrapper.findComponent(QualityTemplateListView)
    ;(comp.vm as any).hasSelection = true
    ;(comp.vm as any).selectedCount = 2
    await flushPromises()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('已选 2 项')
  })

  it('挂载时调用 listTemplates 加载数据', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalled()
  })

  it('新建弹窗渲染模板编码、名称、类型表单项', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))!
    await btn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('模板编码')
    expect(text).toContain('模板名称')
    expect(text).toContain('检验类型')
  })

  it('listTemplates 失败时显示错误消息', async () => {
    listFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('新建弹窗包含字段定义与表单预览 Tab', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模板'))!
    await btn.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('字段定义')
    expect(text).toContain('表单预览')
  })
})
