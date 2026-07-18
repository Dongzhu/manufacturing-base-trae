import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  NCard, NSpace, NButton, NInput, NSelect, NTag, NDataTable, NForm, NFormItem,
  NSwitch, NModal, NPopconfirm, NSpin, NDrawer, NDrawerContent,
  NText, NScrollbar, NCode,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import TemplateDataSourceManager from './TemplateDataSourceManager.vue'

const state = vi.hoisted(() => ({
  list: [] as any[],
  listFn: vi.fn(),
  createFn: vi.fn(),
  updateFn: vi.fn(),
  deleteFn: vi.fn(),
  previewFn: vi.fn(),
}))

vi.mock('@/api/template-samples', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listTemplateDataSources: (...args: any[]) => state.listFn(...args),
    createTemplateDataSource: (...args: any[]) => state.createFn(...args),
    updateTemplateDataSource: (...args: any[]) => state.updateFn(...args),
    deleteTemplateDataSource: (...args: any[]) => state.deleteFn(...args),
    previewTemplateDataSource: (...args: any[]) => state.previewFn(...args),
    DATA_SOURCE_TYPES: [
      { label: '常量', value: 'constant', description: '常量数据源' },
      { label: '数据库表', value: 'db_table', description: '数据库表查询' },
      { label: '数据库查询', value: 'db_query', description: '自定义 SQL 查询' },
      { label: '聚合', value: 'aggregate', description: '聚合数据源' },
      { label: 'API', value: 'api', description: 'API 数据源' },
    ],
  }
})

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(TemplateDataSourceManager, {
    global: {
      stubs: {
        [NCard.name]: NoAttrs(
          '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>',
          ['title'],
        ),
        [NSpace.name]: NoAttrs('<div class="n-space" :align="align"><slot /></div>', ['align']),
        [NButton.name]: NoAttrs(
          '<button class="n-button" :loading="loading" @click="$emit(\'click\')"><slot /></button>',
          ['loading'],
        ),
        [NInput.name]: NoAttrs(
          '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
          ['value'],
        ),
        [NSelect.name]: NoAttrs(
          '<div class="n-select" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value', 'options'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.source_code }}</div></div>',
          ['data', 'columns'],
        ),
        [NForm.name]: NoAttrs('<div class="n-form"><slot /></div>'),
        [NFormItem.name]: NoAttrs('<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>', ['label']),
        [NSwitch.name]: NoAttrs(
          '<div class="n-switch" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value'],
        ),
        [NModal.name]: NoAttrs(
          '<div v-if="show" class="n-modal"><slot /></div>',
          ['show'],
        ),
        [NPopconfirm.name]: NoAttrs(
          '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        ),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot v-if="!show" /></div>', ['show']),
        [NDrawer.name]: NoAttrs(
          '<div v-if="show" class="n-drawer"><slot /></div>',
          ['show'],
        ),
        [NDrawerContent.name]: NoAttrs(
          '<div class="n-drawer-content"><div v-if="title" class="drawer-title">{{ title }}</div><slot /></div>',
          ['title'],
        ),
        [NText.name]: NoAttrs('<span class="n-text"><slot /></span>'),
        [NScrollbar.name]: NoAttrs('<div class="n-scrollbar"><slot /></div>'),
        [NCode.name]: NoAttrs('<div class="n-code"></div>'),
      },
    },
  })
}

describe('TemplateDataSourceManager', () => {
  beforeEach(() => {
    state.list = []
    state.listFn.mockReset()
    state.listFn.mockResolvedValue([])
    state.createFn.mockReset()
    state.updateFn.mockReset()
    state.deleteFn.mockReset()
    state.previewFn.mockReset()
  })

  it('渲染卡片标题字段数据源管理', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-card-title').text()).toBe('字段数据源管理')
  })

  it('渲染类型筛选 NSelect', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })

  it('渲染查询按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '查询')
    expect(btn).toBeTruthy()
  })

  it('渲染新增数据源按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    expect(btn).toBeTruthy()
  })

  it('点击新增数据源按钮打开编辑器抽屉', async () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-drawer').exists()).toBe(false)
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-drawer').exists()).toBe(true)
  })

  it('新增时抽屉标题为新建数据源', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    await btn!.trigger('click')
    expect(wrapper.find('.drawer-title').text()).toBe('新建数据源')
  })

  it('渲染编码/名称/类型/说明/启用/Config 表单项', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    await btn!.trigger('click')
    const labels = wrapper.findAll('.n-form-item label').map((l) => l.text())
    expect(labels).toContain('编码')
    expect(labels).toContain('名称')
    expect(labels).toContain('类型')
    expect(labels).toContain('说明')
    expect(labels).toContain('启用')
    expect(labels.some((l) => l.includes('Config'))).toBe(true)
  })

  it('点击取消按钮关闭编辑器', async () => {
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    await createBtn!.trigger('click')
    expect(wrapper.find('.n-drawer').exists()).toBe(true)
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().trim() === '取消')
    await cancelBtn!.trigger('click')
    expect(wrapper.find('.n-drawer').exists()).toBe(false)
  })

  it('点击保存按钮调用 createTemplateDataSource', async () => {
    state.createFn.mockResolvedValue({ id: 'ds-1' })
    const wrapper = mountView()
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('新增数据源'))
    await createBtn!.trigger('click')
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.createFn).toHaveBeenCalled()
  })

  it('有数据时渲染数据行', async () => {
    state.list = [
      { id: 'ds-1', source_code: 'const.user', source_name: '当前用户', source_type: 'constant', enabled: true, is_builtin: true },
      { id: 'ds-2', source_code: 'db.orders', source_name: '订单表', source_type: 'db_table', enabled: false, is_builtin: false },
    ]
    state.listFn.mockResolvedValue(state.list)
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const rows = wrapper.findAll('.data-row')
    expect(rows.length).toBe(2)
    expect(rows[0].text()).toContain('const.user')
  })
})
