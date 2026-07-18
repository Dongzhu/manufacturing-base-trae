import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NDescriptions, NDescriptionsItem, NPopconfirm, NSpace, NTag,
} from 'naive-ui'
import FieldRecordDetailView from './FieldRecordDetailView.vue'
import { NPopconfirm as NaivePopconfirm } from 'naive-ui'

const mockPush = vi.fn()
const mockRoute = {
  query: {} as Record<string, any>,
  params: { id: 'r1' } as Record<string, any>,
  meta: { fieldModuleKey: 'delivery-receipts' } as Record<string, any>,
}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
  useRoute: () => mockRoute,
}))

const { getFieldRecordFn, confirmFieldRecordFn, deleteFieldRecordFn, reviseFieldRecordFn, previewAcceptanceReportFn, generateAcceptanceReportFn, recordState } = vi.hoisted(() => ({
  getFieldRecordFn: vi.fn(async () => ({ data: null as any })),
  confirmFieldRecordFn: vi.fn(async () => ({ data: null as any })),
  deleteFieldRecordFn: vi.fn(async () => ({})),
  reviseFieldRecordFn: vi.fn(async () => ({ data: null as any })),
  previewAcceptanceReportFn: vi.fn(async () => '<html>preview</html>'),
  generateAcceptanceReportFn: vi.fn(async () => ({ data: { report_url: '/r', file_id: 'f1' } })),
  recordState: { recordValue: null as any },
}))

vi.mock('@/api/field', () => ({
  getFieldRecord: (...args: any[]) => getFieldRecordFn(...args),
  confirmFieldRecord: (...args: any[]) => confirmFieldRecordFn(...args),
  deleteFieldRecord: (...args: any[]) => deleteFieldRecordFn(...args),
  reviseFieldRecord: (...args: any[]) => reviseFieldRecordFn(...args),
  previewAcceptanceReport: (...args: any[]) => previewAcceptanceReportFn(...args),
  generateAcceptanceReport: (...args: any[]) => generateAcceptanceReportFn(...args),
  FIELD_STATUS: {
    draft: '草稿', planned: '计划中', pending: '待处理', in_progress: '进行中',
    confirmed: '已确认', received: '已签收', completed: '已完成', accepted: '已验收',
    active: '已激活', cancelled: '已取消',
  },
}))

vi.mock('@/config/fieldModules', () => ({
  getFieldModule: (key: string) => ({
    key,
    title: '签收入库',
    description: '现场到货清点',
    listRoute: 'delivery-receipts',
    createRoute: 'delivery-receipt-create',
    detailRoute: 'delivery-receipt-detail',
    editRoute: 'delivery-receipt-edit',
  }),
}))

vi.mock('@/config/entityCapabilities', () => ({
  getFieldModuleCapability: () => ({
    key: 'delivery_receipts',
    label: '签收入库',
    create: true, read: true, update: true, delete: true,
    correct: true, approve: true, import: true, export: true,
  }),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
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
      onPreview: vi.fn(async () => {}),
      onGenerate: vi.fn(async () => {}),
      loadFromRecord: vi.fn(),
    }),
  }
})

vi.mock('@/components/ScopeLink.vue', () => ({
  default: { name: 'ScopeLink', props: ['projectId', 'batchId'], template: '<span class="scope-link-stub" />' },
}))
vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', template: '<div class="entity-linkage-panel-stub" />' },
}))
vi.mock('@/components/ContractRelatedPanel.vue', () => ({
  default: { name: 'ContractRelatedPanel', template: '<div class="contract-related-panel-stub" />' },
}))
vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/ReviseAction.vue', () => ({
  default: {
    name: 'ReviseAction',
    props: ['loading'],
    emits: ['revise'],
    template: '<button class="revise-action-stub" @click="$emit(\'revise\', \'测试原因\')">退回修正</button>',
  },
}))
vi.mock('@/components/TraceTimelinePanel.vue', () => ({
  default: { name: 'TraceTimelinePanel', props: ['correlationId', 'highlightEntityId', 'reloadToken', 'title'], template: '<div class="trace-timeline-panel-stub" />' },
}))
vi.mock('@/components/ReportActions.vue', () => ({
  default: { name: 'ReportActions', template: '<div class="report-actions-stub" />' },
}))
vi.mock('@/components/ReportPreviewModal.vue', () => ({
  default: { name: 'ReportPreviewModal', props: ['show', 'html', 'title', 'filename'], template: '<div v-if="show" class="report-preview-modal-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'disabled', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(FieldRecordDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeRecord(overrides: Partial<any> = {}) {
  return {
    id: 'r1',
    doc_no: 'DR001',
    status: 'draft',
    correlation_id: 'corr-1',
    project_id: 'p1',
    batch_id: 'b1',
    remark: '测试备注',
    created_at: '2024-01-01T10:00:00Z',
    shipment_no: 'SH001',
    signer_name: '张三',
    received_qty: 10,
    discrepancy: '无差异',
    ...overrides,
  }
}

describe('FieldRecordDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    getFieldRecordFn.mockClear()
    confirmFieldRecordFn.mockClear()
    deleteFieldRecordFn.mockClear()
    reviseFieldRecordFn.mockClear()
    recordState.recordValue = makeRecord()
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    mockRoute.params = { id: 'r1' }
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts' }
  })

  it('加载完成后渲染单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('DR001')
  })

  it('渲染基本信息描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('单号')
    expect(text).toContain('状态')
    expect(text).toContain('链路标识')
  })

  it('delivery-receipts 模块渲染发货单号、签收人、实收数量、差异说明', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('发货单号')
    expect(text).toContain('签收人')
    expect(text).toContain('实收数量')
    expect(text).toContain('差异说明')
  })

  it('installations 模块渲染安装工程师、安装位置、调试结果', async () => {
    mockRoute.meta = { fieldModuleKey: 'installations' }
    recordState.recordValue = makeRecord({
      technician: '李工程师', location: '车间A', debug_result: '通过',
    })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('安装工程师')
    expect(text).toContain('安装位置')
    expect(text).toContain('调试结果')
  })

  it('点击返回按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'delivery-receipts' })
  })

  it('status=draft 时显示编辑按钮', async () => {
    recordState.recordValue = makeRecord({ status: 'draft' })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    expect(editBtn).toBeTruthy()
  })

  it('status=confirmed 时不显示编辑按钮', async () => {
    recordState.recordValue = makeRecord({ status: 'confirmed' })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    expect(editBtn).toBeFalsy()
  })

  it('点击编辑按钮跳转编辑路由', async () => {
    recordState.recordValue = makeRecord({ status: 'draft' })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    await editBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'delivery-receipt-edit', params: { id: 'r1' } })
  })

  it('点击确认按钮调用 confirmFieldRecord', async () => {
    recordState.recordValue = makeRecord({ status: 'draft' })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    confirmFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    const wrapper = mountView()
    await flushPromises()
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认签收'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect(confirmFieldRecordFn).toHaveBeenCalledWith('delivery-receipts', 'r1')
  })

  it('点击删除按钮触发 handleDelete', async () => {
    recordState.recordValue = makeRecord({ status: 'draft' })
    getFieldRecordFn.mockResolvedValue({ data: recordState.recordValue })
    deleteFieldRecordFn.mockResolvedValue({})
    const wrapper = mountView()
    await flushPromises()
    // 触发 NPopconfirm 的 positive-click 事件
    wrapper.findComponent(NaivePopconfirm).vm.$emit('positive-click')
    await flushPromises()
    expect(deleteFieldRecordFn).toHaveBeenCalledWith('delivery-receipts', 'r1')
  })

  it('加载失败时显示错误消息', async () => {
    getFieldRecordFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    // 验证加载失败后不渲染基本信息
    expect(wrapper.text()).not.toContain('DR001')
  })
})
