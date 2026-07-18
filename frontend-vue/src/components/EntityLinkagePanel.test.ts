import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { NCard, NTag, NSpin, NButton, NEmpty, NCollapse, NCollapseItem, NSpace } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import EntityLinkagePanel from './EntityLinkagePanel.vue'
import type { LinkGraph, EntityLink } from '@/api/traceability'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  RouterLink: { name: 'RouterLink', props: ['to'], template: '<a class="router-link"><slot /></a>' },
}))

const mockNavigateLinkageHint = vi.fn()
vi.mock('@/config/traceEvents', () => ({
  navigateLinkageHint: (...args: unknown[]) => mockNavigateLinkageHint(...args),
}))

const mockGetTraceLinks = vi.fn()
vi.mock('@/api/traceability', async () => {
  const actual = await vi.importActual<typeof import('@/api/traceability')>('@/api/traceability')
  return {
    ...actual,
    getTraceLinks: (...args: unknown[]) => mockGetTraceLinks(...args),
  }
})

const mockGetFileDownloadUrl = vi.fn((id: string) => `/files/${id}/download`)
vi.mock('@/api/files', () => ({
  getFileDownloadUrl: (...args: unknown[]) => mockGetFileDownloadUrl(...args),
}))

// useEntityPermission 默认允许编辑
const mockCanEdit = vi.fn(() => true)
const mockEditRoute = vi.fn(() => ({ useEditRoute: true, routeName: 'edit-route' }))
vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canEdit: (...args: unknown[]) => mockCanEdit(...args),
    editRoute: (...args: unknown[]) => mockEditRoute(...args),
    canEditCapability: () => true,
    canWorkflowAction: () => true,
    canApprove: () => true,
    roles: { value: ['admin'] },
    permissions: { value: [] },
  }),
}))

const sampleLinks: EntityLink[] = [
  {
    entity_type: 'purchase_order',
    entity_id: 'po-1',
    doc_no: 'PO-001',
    stage: 'procurement',
    status: 'draft',
    correlation_id: 'corr-1',
    source_type: 'purchase',
    created_at: '2024-01-01',
    route_hint: 'purchase-orders',
  },
  {
    entity_type: 'shipment',
    entity_id: 'sh-1',
    doc_no: 'SH-001',
    stage: 'shipping',
    status: 'shipped',
    correlation_id: 'corr-1',
    source_type: 'shipment',
    created_at: '2024-01-02',
    route_hint: 'shipments',
  },
]

const sampleGraph: LinkGraph = {
  correlation_id: 'corr-1',
  project: { id: 'p-1', code: 'PRJ001', name: '智造项目' },
  batch: { id: 'b-1', code: 'LOT2024', name: '批次A' },
  flow_line_id: 'standard',
  current_stage: 'production',
  context: {
    product: { id: 'prod-1', code: 'PRD-001', name: '摄像机', spec: '1080P', unit: '台' },
    goods: {
      batch_id: 'b-1',
      lot_no: 'LOT2024',
      material_name: '摄像机',
      material_spec: '1080P',
      quantity: 10,
      unit: '台',
    },
    components: [
      {
        material_id: 'm-1',
        material_code: 'HW-A-PTZ',
        material_name: '球机',
        spec: '1080P',
        quantity: 5,
        unit: 'pcs',
      },
    ],
    delivery: {
      stage: 'shipping',
      status: 'shipped',
      doc_no: 'SH-001',
      entity_type: 'shipment',
      entity_id: 'sh-1',
      route_hint: 'shipments',
    },
  },
  attachments: [
    {
      id: 'f-1',
      entity_type: 'shipment',
      entity_id: 'sh-1',
      entity_doc_no: 'SH-001',
      original_name: 'report.pdf',
      file_category: 'report',
      mime_type: 'application/pdf',
      route_hint: 'shipments',
      created_at: '2024-01-02',
    },
  ],
  links: sampleLinks,
}

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(EntityLinkagePanel, {
    props: {
      correlationId: 'corr-1',
      ...props,
    },
    global: {
      stubs: {
        [NCard.name]: {
          inheritAttrs: true,
          template: '<div class="n-card"><slot name="header" /><slot /><slot name="footer" /></div>',
        },
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot /></div>'),
        [NButton.name]: NoAttrs('<button class="n-button" @click="$emit(\'click\', $event)"><slot /></button>'),
        [NEmpty.name]: NoAttrs('<div class="n-empty">{{ description }}<slot /></div>', ['description']),
        [NCollapse.name]: NoAttrs('<div class="n-collapse"><slot /></div>'),
        [NCollapseItem.name]: NoAttrs(
          '<div class="n-collapse-item"><div class="n-collapse-item-title">{{ title }}</div><div class="n-collapse-item-content"><slot /></div></div>',
          ['title', 'name'],
        ),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
      },
    },
  })
}

describe('EntityLinkagePanel', () => {
  beforeEach(() => {
    mockPush.mockReset()
    mockNavigateLinkageHint.mockReset()
    mockGetTraceLinks.mockReset()
    mockCanEdit.mockReset()
    mockEditRoute.mockReset()
    // 默认行为
    mockCanEdit.mockReturnValue(true)
    mockEditRoute.mockReturnValue({ useEditRoute: true, routeName: 'edit-route' })
    mockGetTraceLinks.mockResolvedValue({ data: sampleGraph })
  })

  it('无 correlationId 时不渲染面板', () => {
    const wrapper = mountPanel({ correlationId: undefined })
    expect(wrapper.find('.linkage-panel').exists()).toBe(false)
  })

  it('有 correlationId 时渲染面板', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.find('.linkage-panel').exists()).toBe(true)
  })

  it('渲染头部"关联上下文"标题', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('关联上下文')
  })

  it('渲染 correlationId 截断后的链路短码', async () => {
    const wrapper = mountPanel()
    await nextTick()
    // correlationId='corr-1'，slice(0,8)='corr-1'（长度 6，截不到 8）
    expect(wrapper.html()).toContain('corr-1')
  })

  it('渲染项目链接行（含 PRJ001）', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('PRJ001')
    expect(wrapper.html()).toContain('智造项目')
  })

  it('渲染批次链接行（含 LOT2024）', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('LOT2024')
  })

  it('渲染当前工序标签（production→生产制造）', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('生产制造')
  })

  it('getTraceLinks 失败时 graph 为 null，compact 模式显示 NEmpty', async () => {
    mockGetTraceLinks.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountPanel({ compact: true })
    await nextTick()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    expect(vm.graph).toBeNull()
    expect(vm.sortedLinks).toHaveLength(0)
    expect(vm.ctx).toBeFalsy()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.html()).toContain('暂无关联内容')
  })

  it('getTraceLinks 失败时非 compact 模式不渲染 NEmpty', async () => {
    mockGetTraceLinks.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountPanel()
    await nextTick()
    await nextTick()
    expect(wrapper.find('.n-empty').exists()).toBe(false)
  })

  it('compact 模式 defaultExpanded 只含 docs', async () => {
    const wrapper = mountPanel({ compact: true })
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    expect(vm.defaultExpanded).toEqual(['docs'])
  })

  it('非 compact 模式 defaultExpanded 含 scope 和 docs', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    expect(vm.defaultExpanded).toEqual(['scope', 'docs'])
  })

  it('点击追溯图谱按钮调用 router.push', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const traceBtn = buttons.find((b) => (b.text() ?? '').includes('追溯图谱'))
    expect(traceBtn).toBeTruthy()
    await traceBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({
      name: 'trace-graph',
      query: { id: 'corr-1' },
    })
  })

  it('点击项目链接调用 openProject → router.push project-detail', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openProject()
    expect(mockPush).toHaveBeenCalledWith({
      name: 'project-detail',
      params: { id: 'p-1' },
    })
  })

  it('点击批次链接调用 openBatch → router.push batch-detail', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openBatch()
    expect(mockPush).toHaveBeenCalledWith({
      name: 'batch-detail',
      params: { id: 'b-1' },
    })
  })

  it('openLink 调用 navigateLinkageHint', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openLink(sampleLinks[0])
    expect(mockNavigateLinkageHint).toHaveBeenCalledWith(
      expect.anything(),
      'purchase-orders',
      'po-1',
      'purchase_order',
      'purchase',
    )
  })

  it('openLink 在 route_hint 和 entity_type 都为空时不调用', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openLink({ ...sampleLinks[0], route_hint: '', entity_type: '' })
    expect(mockNavigateLinkageHint).not.toHaveBeenCalled()
  })

  it('openEdit 在 canEdit=false 时不跳转', async () => {
    mockCanEdit.mockReturnValue(false)
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openEdit(sampleLinks[0], new Event('click'))
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('openEdit 在 canEdit=true 时通过 useEditRoute 跳转', async () => {
    mockCanEdit.mockReturnValue(true)
    mockEditRoute.mockReturnValue({ useEditRoute: true, routeName: 'purchase-order-edit' })
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openEdit(sampleLinks[0], new Event('click'))
    expect(mockPush).toHaveBeenCalledWith({
      name: 'purchase-order-edit',
      params: { id: 'po-1' },
    })
  })

  it('openEdit 在 useEditRoute=false 时调用 navigateLinkageHint', async () => {
    mockCanEdit.mockReturnValue(true)
    mockEditRoute.mockReturnValue({ useEditRoute: false, routeName: 'purchase-orders' })
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openEdit(sampleLinks[0], new Event('click'))
    expect(mockNavigateLinkageHint).toHaveBeenCalled()
  })

  it('openTrace 在无 correlationId 时不跳转', async () => {
    const wrapper = mountPanel({ correlationId: undefined })
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openTrace()
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('openProject 在无 projectId 和 projectLink 时使用 props.projectId', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { ...sampleGraph, project: undefined } })
    const wrapper = mountPanel({ projectId: 'fallback-p' })
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openProject()
    expect(mockPush).toHaveBeenCalledWith({
      name: 'project-detail',
      params: { id: 'fallback-p' },
    })
  })

  it('openBatch 在无 batchLink 时使用 props.batchId', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { ...sampleGraph, batch: undefined } })
    const wrapper = mountPanel({ batchId: 'fallback-b' })
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openBatch()
    expect(mockPush).toHaveBeenCalledWith({
      name: 'batch-detail',
      params: { id: 'fallback-b' },
    })
  })

  it('openBom 跳转 production-boms', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openBom()
    expect(mockPush).toHaveBeenCalledWith({ name: 'production-boms' })
  })

  it('openDelivery 在无 delivery 数据时不跳转', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { ...sampleGraph, context: { ...sampleGraph.context, delivery: undefined } } })
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openDelivery()
    expect(mockNavigateLinkageHint).not.toHaveBeenCalled()
  })

  it('openDelivery 在有 route_hint 与 entity_id 时跳转', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    vm.openDelivery()
    expect(mockNavigateLinkageHint).toHaveBeenCalledWith(
      expect.anything(),
      'shipments',
      'sh-1',
      'shipment',
    )
  })

  it('attachments 渲染下载链接（含文件名）', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('report.pdf')
  })

  it('sortedLinks 按 stage order 排序（procurement 在 shipping 之前）', async () => {
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(EntityLinkagePanel)
    const vm = comp.vm as any
    const stages = vm.sortedLinks.map((l: EntityLink) => l.stage)
    expect(stages.indexOf('procurement')).toBeLessThan(stages.indexOf('shipping'))
  })
})
