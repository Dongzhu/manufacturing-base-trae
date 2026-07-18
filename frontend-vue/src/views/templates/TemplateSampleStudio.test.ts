import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  NLayout, NLayoutContent, NLayoutSider,
  NSpace, NButton, NInput, NSelect, NTag, NEmpty,
  NDataTable, NForm, NFormItem, NSwitch,
  NDivider, NPopconfirm, NSpin, NTabs, NTabPane,
  NText, NDrawer, NDrawerContent, NTimeline, NTimelineItem,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import TemplateSampleStudio from './TemplateSampleStudio.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: {} }),
  useRouter: () => ({ push: mockPush }),
}))

const state = vi.hoisted(() => ({
  list: [] as any[],
  total: 0,
  listFn: vi.fn(),
  getFn: vi.fn(),
  createFn: vi.fn(),
  updateFn: vi.fn(),
  microFn: vi.fn(),
  deleteFn: vi.fn(),
  cloneFn: vi.fn(),
  publishFn: vi.fn(),
  listFieldsFn: vi.fn(),
  addFieldFn: vi.fn(),
  updateFieldFn: vi.fn(),
  deleteFieldFn: vi.fn(),
  listBindingsFn: vi.fn(),
  resolveBindingsFn: vi.fn(),
  previewFn: vi.fn(),
  listRevisionsFn: vi.fn(),
  rollbackFn: vi.fn(),
  listDataSourcesFn: vi.fn(),
}))

vi.mock('@/api/template-samples', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listTemplateSamples: (...args: any[]) => state.listFn(...args),
    getTemplateSample: (...args: any[]) => state.getFn(...args),
    createTemplateSample: (...args: any[]) => state.createFn(...args),
    updateTemplateSample: (...args: any[]) => state.updateFn(...args),
    microAdjustTemplateSample: (...args: any[]) => state.microFn(...args),
    deleteTemplateSample: (...args: any[]) => state.deleteFn(...args),
    cloneTemplateSample: (...args: any[]) => state.cloneFn(...args),
    publishTemplateSample: (...args: any[]) => state.publishFn(...args),
    listSampleFields: (...args: any[]) => state.listFieldsFn(...args),
    addSampleField: (...args: any[]) => state.addFieldFn(...args),
    updateSampleField: (...args: any[]) => state.updateFieldFn(...args),
    deleteSampleField: (...args: any[]) => state.deleteFieldFn(...args),
    listSampleBindings: (...args: any[]) => state.listBindingsFn(...args),
    resolveSampleBindings: (...args: any[]) => state.resolveBindingsFn(...args),
    previewSample: (...args: any[]) => state.previewFn(...args),
    listSampleRevisions: (...args: any[]) => state.listRevisionsFn(...args),
    rollbackSample: (...args: any[]) => state.rollbackFn(...args),
    listTemplateDataSources: (...args: any[]) => state.listDataSourcesFn(...args),
    FIELD_TYPES: [
      { label: '字符串', value: 'string' },
      { label: '数字', value: 'number' },
      { label: '布尔', value: 'boolean' },
      { label: '日期', value: 'date' },
      { label: '公式', value: 'formula' },
      { label: '聚合', value: 'aggregate' },
      { label: '数组', value: 'array' },
      { label: '对象', value: 'object' },
    ],
    DATA_SOURCE_TYPES: [
      { label: '常量', value: 'constant' },
      { label: '数据库表', value: 'db_table' },
    ],
  }
})

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(TemplateSampleStudio, {
    global: {
      stubs: {
        [NLayout.name]: NoAttrs('<div class="n-layout"><slot /></div>'),
        [NLayoutContent.name]: NoAttrs('<div class="n-layout-content"><slot /></div>'),
        [NLayoutSider.name]: NoAttrs('<div class="n-layout-sider"><slot /></div>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>', ['vertical', 'size']),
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
        [NEmpty.name]: NoAttrs('<div class="n-empty"><slot /></div>'),
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.sample_code }}</div></div>',
          ['data', 'columns'],
        ),
        [NForm.name]: NoAttrs('<div class="n-form"><slot /></div>'),
        [NFormItem.name]: NoAttrs('<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>', ['label']),
        [NSwitch.name]: NoAttrs(
          '<div class="n-switch" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value'],
        ),
        [NDivider.name]: NoAttrs('<div class="n-divider"></div>'),
        [NPopconfirm.name]: NoAttrs(
          '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        ),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot v-if="!show" /></div>', ['show']),
        [NTabs.name]: NoAttrs('<div class="n-tabs"><slot /></div>'),
        [NTabPane.name]: NoAttrs('<div class="n-tab-pane">{{ tab }}<slot /></div>', ['name', 'tab']),
        [NText.name]: NoAttrs('<span class="n-text"><slot /></span>'),
        [NDrawer.name]: NoAttrs(
          '<div v-if="show" class="n-drawer"><slot /></div>',
          ['show'],
        ),
        [NDrawerContent.name]: NoAttrs(
          '<div class="n-drawer-content"><div v-if="title" class="drawer-title">{{ title }}</div><slot /></div>',
          ['title'],
        ),
        [NTimeline.name]: NoAttrs('<div class="n-timeline"><slot /></div>'),
        [NTimelineItem.name]: NoAttrs(
          '<div class="n-timeline-item"><div class="timeline-title">{{ title }}</div><slot /></div>',
          ['title', 'type'],
        ),
      },
    },
  })
}

describe('TemplateSampleStudio', () => {
  beforeEach(() => {
    state.list = []
    state.total = 0
    state.listFn.mockReset()
    state.getFn.mockReset()
    state.createFn.mockReset()
    state.updateFn.mockReset()
    state.microFn.mockReset()
    state.deleteFn.mockReset()
    state.cloneFn.mockReset()
    state.publishFn.mockReset()
    state.listFieldsFn.mockReset()
    state.addFieldFn.mockReset()
    state.updateFieldFn.mockReset()
    state.deleteFieldFn.mockReset()
    state.listBindingsFn.mockReset()
    state.resolveBindingsFn.mockReset()
    state.previewFn.mockReset()
    state.listRevisionsFn.mockReset()
    state.rollbackFn.mockReset()
    state.listDataSourcesFn.mockReset()
    state.listFn.mockResolvedValue({ items: [], total: 0 })
    state.listDataSourcesFn.mockResolvedValue([])
  })

  it('渲染 NLayout 侧边栏与内容区', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-layout').exists()).toBe(true)
    expect(wrapper.find('.n-layout-sider').exists()).toBe(true)
    expect(wrapper.find('.n-layout-content').exists()).toBe(true)
  })

  it('侧边栏渲染查询按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '查询')
    expect(btn).toBeTruthy()
  })

  it('侧边栏渲染新建样例按钮', () => {
    const wrapper = mountView()
    // 源码按钮文本为"+ 新建模例"
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模例'))
    expect(btn).toBeTruthy()
  })

  it('侧边栏渲染管理数据源按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('管理数据源'))
    expect(btn).toBeTruthy()
  })

  it('点击管理数据源按钮跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('管理数据源'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/template-data-sources')
  })

  it('点击新建样例按钮打开抽屉', async () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-drawer').exists()).toBe(false)
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模例'))
    await btn!.trigger('click')
    expect(wrapper.find('.n-drawer').exists()).toBe(true)
  })

  it('新建样例抽屉标题为新建样例', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模例'))
    await btn!.trigger('click')
    expect(wrapper.find('.drawer-title').text()).toBe('新建样例')
  })

  it('新建样例抽屉渲染 5 个 Tab', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模例'))
    await btn!.trigger('click')
    const tabs = wrapper.findAll('.n-tab-pane').map((t) => t.text())
    expect(tabs.some((t) => t.includes('基础信息'))).toBe(true)
    expect(tabs.some((t) => t.includes('自定义字段'))).toBe(true)
    expect(tabs.some((t) => t.includes('数据源绑定'))).toBe(true)
    expect(tabs.some((t) => t.includes('实时预览'))).toBe(true)
    expect(tabs.some((t) => t.includes('修订历史'))).toBe(true)
  })

  it('基础信息 Tab 渲染模板ID/样例编码/样例名称表单项', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建模例'))
    await btn!.trigger('click')
    const labels = wrapper.findAll('.n-form-item label').map((l) => l.text())
    expect(labels).toContain('模板ID')
    expect(labels).toContain('样例编码')
    expect(labels).toContain('样例名称')
  })

  it('有数据时渲染 NDataTable 数据行', async () => {
    state.list = [
      { id: 's1', sample_code: 'quality_v1', sample_name: '质检报告样例', template_id: 'tmpl_q', status: 'active', source: 'preset' },
      { id: 's2', sample_code: 'purchase_v1', sample_name: '采购报告样例', template_id: 'tmpl_p', status: 'draft', source: 'custom' },
    ]
    state.listFn.mockResolvedValue({ items: state.list, total: state.list.length })
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const rows = wrapper.findAll('.data-row')
    expect(rows.length).toBe(2)
    expect(rows[0].text()).toContain('quality_v1')
  })

  it('点击查询按钮调用 listTemplateSamples', async () => {
    state.listFn.mockResolvedValue({ items: [], total: 0 })
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    state.listFn.mockClear()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '查询')
    await btn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.listFn).toHaveBeenCalled()
  })
})
