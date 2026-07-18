import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NButton, NSpace, NTag, NInput, NSpin, NPopconfirm,
} from 'naive-ui'
import InspectionDetailView from './InspectionDetailView.vue'

const { state, getFn, submitFn, generateFn, previewFn, reviseFn, deleteFn, parseSchemaFn, parseMeasurementsFn, pushFn, backFn } = vi.hoisted(() => ({
  state: {
    inspection: null as any,
  },
  getFn: vi.fn(async () => ({ data: state.inspection })),
  submitFn: vi.fn(async () => ({ data: state.inspection })),
  generateFn: vi.fn(async () => ({})),
  previewFn: vi.fn(async () => ({})),
  reviseFn: vi.fn(async () => ({ data: state.inspection })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  parseSchemaFn: vi.fn(() => ({ fields: [{ key: 'dim', type: 'number', label: '尺寸' }] })),
  parseMeasurementsFn: vi.fn(() => ({})),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'i1' }, query: {} }),
}))

vi.mock('@/api/quality', async () => {
  const { INSPECTION_RESULT } = await vi.importActual<typeof import('@/api/quality')>('@/api/quality')
  return {
    INSPECTION_RESULT,
    getInspection: (...args: any[]) => getFn(...args),
    submitInspection: (...args: any[]) => submitFn(...args),
    generateReport: (...args: any[]) => generateFn(...args),
    previewReport: (...args: any[]) => previewFn(...args),
    reviseInspection: (...args: any[]) => reviseFn(...args),
    deleteInspection: (...args: any[]) => deleteFn(...args),
    parseSchema: (...args: any[]) => parseSchemaFn(...args),
    parseMeasurements: (...args: any[]) => parseMeasurementsFn(...args),
  }
})

vi.mock('@/config/displayLabels', () => ({
  formatInspectionType: (t: string) => t || '',
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/composables/useEntityReport', async () => {
  const { ref } = await vi.importActual('vue')
  return {
    useEntityReport: () => ({
      showPreview: ref(false),
      previewHtml: ref(''),
      previewTitle: ref(''),
      previewFilename: ref(''),
      reportUrl: ref(''),
      pdfReportUrl: ref(''),
      generating: ref(false),
      onPreview: vi.fn(),
      onGenerate: vi.fn(),
      loadFromRecord: vi.fn(),
    }),
  }
})

vi.mock('@/components/DynamicSchemaForm.vue', () => ({
  default: { name: 'DynamicSchemaForm', props: ['schema', 'modelValue'], template: '<div class="dynamic-schema-form-stub" />' },
}))
vi.mock('@/components/OCRUploadDialog.vue', () => ({
  default: { name: 'OCRUploadDialog', props: ['show'], template: '<div class="ocr-upload-dialog-stub" />' },
}))
vi.mock('@/components/FileAttachments.vue', () => ({
  default: { name: 'FileAttachments', template: '<div class="file-attachments-stub" />' },
}))
vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/ReviseAction.vue', () => ({
  default: {
    name: 'ReviseAction',
    props: ['loading'],
    emits: ['revise'],
    template: '<button class="revise-action-stub" @click="$emit(\'revise\', \'原因\')" />',
  },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', template: '<div class="trace-timeline-panel-stub" />' },
}))
vi.mock('@/components/ReportActions.vue', () => ({
  default: { name: 'ReportActions', template: '<div class="report-actions-stub" />' },
}))
vi.mock('@/components/ReportPreviewModal.vue', () => ({
  default: { name: 'ReportPreviewModal', props: ['show'], template: '<div class="report-preview-modal-stub" />' },
}))
vi.mock('@/components/InspectionReportSealPanel.vue', () => ({
  default: { name: 'InspectionReportSealPanel', template: '<div class="inspection-report-seal-panel-stub" />' },
}))

const stubs = {
  [NCard.name]: { props: ['title'], template: '<div class="n-card"><h3>{{ title }}</h3><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type', 'disabled'], template: '<button class="n-button" @click="$emit(\'click\')" :disabled="disabled"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(InspectionDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeInspection(overrides: Partial<any> = {}) {
  return {
    id: 'i1',
    inspection_no: 'INSP-001',
    inspection_type: 'IQC',
    result: 'pending',
    defect_count: 0,
    report_generated: false,
    correlation_id: 'corr-1',
    remark: '',
    template: { schema_definition: { fields: [{ key: 'dim', type: 'number', label: '尺寸' }] } },
    measurements: {},
    ...overrides,
  }
}

describe('InspectionDetailView', () => {
  beforeEach(() => {
    state.inspection = makeInspection()
    getFn.mockClear()
    submitFn.mockClear()
    generateFn.mockClear()
    previewFn.mockClear()
    reviseFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getInspection 加载详情', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('i1')
  })

  it('渲染检验单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('检验详情')
    expect(wrapper.text()).toContain('INSP-001')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('返回')
  })

  it('渲染结果标签', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })

  it('result=pending 时渲染提交检验按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const submitBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('提交检验'))
    expect(submitBtn).toBeTruthy()
  })

  it('result=pending 时渲染删除按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const delBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(delBtn).toBeTruthy()
  })

  it('result=pending 时渲染报告识别录入按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const ocrBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('报告识别录入'))
    expect(ocrBtn).toBeTruthy()
  })

  it('result!=pending 时不渲染提交检验按钮', async () => {
    state.inspection = makeInspection({ result: 'pass' })
    const wrapper = mountView()
    await flushPromises()
    const submitBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('提交检验'))
    expect(submitBtn).toBeFalsy()
  })

  it('result!=pending 时渲染 ReviseAction 组件', async () => {
    state.inspection = makeInspection({ result: 'pass' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.revise-action-stub').exists()).toBe(true)
  })

  it('点击全链路图谱按钮跳转 trace-graph', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('全链路图谱'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
  })

  it('渲染 DynamicSchemaForm 检验数据卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('检验数据')
    expect(wrapper.find('.dynamic-schema-form-stub').exists()).toBe(true)
  })

  it('getInspection 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('report_generated=true 时渲染报告已生成标签', async () => {
    state.inspection = makeInspection({ report_generated: true, result: 'pass' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('报告已生成')
  })
})
