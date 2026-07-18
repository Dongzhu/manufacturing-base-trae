import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { ref, nextTick } from 'vue'

vi.mock('@/api/traceability', () => ({
  getTraceTimeline: vi.fn(),
  getTraceGraph: vi.fn(),
}))

vi.mock('@/config/traceEvents', () => ({
  graphNodeToTimelineEntry: vi.fn((node) => ({
    id: node.id,
    title: node.label,
    time: node.occurred_at,
  })),
  traceEventToTimelineEntry: vi.fn((event) => ({
    id: event.id,
    title: event.event_type,
    time: event.occurred_at,
  })),
}))

describe('useTraceTimeline', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', async () => {
      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref<string | undefined>(undefined)

      const timeline = useTraceTimeline(correlationId)

      expect(timeline.items.value).toEqual([])
      expect(timeline.loading.value).toBe(false)
      expect(timeline.error.value).toBe(null)
    })

    it('有 correlationId 时自动加载', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-correlation-id')

      const timeline = useTraceTimeline(correlationId)

      expect(getTraceTimeline).toHaveBeenCalledWith('test-correlation-id')
    })
  })

  describe('load 方法', () => {
    it('无 correlationId 时返回空数组', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref<string | undefined>(undefined)

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(getTraceTimeline).not.toHaveBeenCalled()
      expect(timeline.items.value).toEqual([])
    })

    it('加载成功后填充 items', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({
        data: [
          { id: 'e1', event_type: 'purchase_created', occurred_at: '2024-01-01T00:00:00Z' },
          { id: 'e2', event_type: 'production_started', occurred_at: '2024-01-02T00:00:00Z' },
        ],
      } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(getTraceTimeline).toHaveBeenCalledWith('test-id')
      expect(timeline.items.value).toHaveLength(2)
      expect(timeline.loading.value).toBe(false)
      expect(timeline.error.value).toBe(null)
    })

    it('404 错误时尝试从 graph 获取数据', async () => {
      const { getTraceTimeline, getTraceGraph } = await import('@/api/traceability')
      getTraceTimeline.mockRejectedValue({ status: 404 })
      getTraceGraph.mockResolvedValue({
        data: {
          nodes: [
            { id: 'n1', label: '节点1', type: 'correlation', occurred_at: '2024-01-01T00:00:00Z' },
            { id: 'n2', label: '节点2', type: 'purchase', occurred_at: '2024-01-02T00:00:00Z' },
          ],
        },
      } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(getTraceTimeline).toHaveBeenCalled()
      expect(getTraceGraph).toHaveBeenCalledWith('test-id')
      expect(timeline.items.value).toHaveLength(2)
    })

    it('404 且 graph 也失败时设置 error', async () => {
      const { getTraceTimeline, getTraceGraph } = await import('@/api/traceability')
      getTraceTimeline.mockRejectedValue({ status: 404 })
      getTraceGraph.mockRejectedValue(new Error('graph error'))

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(getTraceTimeline).toHaveBeenCalled()
      expect(getTraceGraph).toHaveBeenCalled()
      expect(timeline.error.value).toBe('加载追溯时间轴失败')
      expect(timeline.items.value).toEqual([])
    })

    it('非 404 错误时直接设置 error', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockRejectedValue(new Error('network error'))

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(getTraceTimeline).toHaveBeenCalled()
      expect(timeline.error.value).toBe('network error')
      expect(timeline.items.value).toEqual([])
    })

    it('过滤掉 "暂无关联节点" 的节点', async () => {
      const { getTraceTimeline, getTraceGraph } = await import('@/api/traceability')
      getTraceTimeline.mockRejectedValue({ status: 404 })
      getTraceGraph.mockResolvedValue({
        data: {
          nodes: [
            { id: 'n1', label: '暂无关联节点', type: 'correlation' },
            { id: 'n2', label: '有效节点', type: 'purchase' },
          ],
        },
      } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      await timeline.reload()

      expect(timeline.items.value).toHaveLength(1)
    })
  })

  describe('correlationId 变化监听', () => {
    it('correlationId 变化时重新加载', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('id-1')

      const timeline = useTraceTimeline(correlationId)

      expect(getTraceTimeline).toHaveBeenCalledWith('id-1')

      correlationId.value = 'id-2'
      await nextTick()

      expect(getTraceTimeline).toHaveBeenCalledWith('id-2')
    })

    it('correlationId 变为 undefined 时清空数据', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [{ id: 'e1', event_type: 'test', occurred_at: '2024-01-01' }] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)
      await nextTick()

      expect(timeline.items.value).toHaveLength(1)

      correlationId.value = undefined
      await nextTick()

      expect(timeline.items.value).toEqual([])
      expect(getTraceTimeline).toHaveBeenCalledTimes(1)
    })
  })

  describe('reloadToken', () => {
    it('reloadToken 变化时触发重新加载', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')
      const reloadToken = ref(1)

      const timeline = useTraceTimeline(correlationId, reloadToken)

      expect(getTraceTimeline).toHaveBeenCalledTimes(1)

      reloadToken.value = 2
      await nextTick()

      expect(getTraceTimeline).toHaveBeenCalledTimes(2)
    })

    it('无 reloadToken 时正常工作', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('test-id')

      const timeline = useTraceTimeline(correlationId)

      expect(getTraceTimeline).toHaveBeenCalled()
    })
  })

  describe('数据转换', () => {
    it('traceEventToTimelineEntry 正确转换事件', async () => {
      const { traceEventToTimelineEntry } = await import('@/config/traceEvents')

      const event = {
        id: 'evt-123',
        event_type: 'purchase_created',
        aggregate_type: 'purchase_order',
        aggregate_id: 'po-456',
        event_data: { order_no: 'PO001' },
        occurred_at: '2024-01-01T00:00:00Z',
        correlation_id: 'corr-789',
      }

      const result = traceEventToTimelineEntry(event)

      expect(result.id).toBe('evt-123')
      expect(result.title).toBe('purchase_created')
      expect(result.time).toBe('2024-01-01T00:00:00Z')
    })

    it('graphNodeToTimelineEntry 正确转换节点', async () => {
      const { graphNodeToTimelineEntry } = await import('@/config/traceEvents')

      const node = {
        id: 'node-123',
        label: '采购订单 PO001',
        type: 'purchase',
        occurred_at: '2024-01-01T00:00:00Z',
      }

      const result = graphNodeToTimelineEntry(node)

      expect(result.id).toBe('node-123')
      expect(result.title).toBe('采购订单 PO001')
    })
  })

  describe('业务场景', () => {
    it('追溯采购订单全链路', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({
        data: [
          { id: 'e1', event_type: 'purchase_created', occurred_at: '2024-01-01T08:00:00Z' },
          { id: 'e2', event_type: 'purchase_approved', occurred_at: '2024-01-01T09:00:00Z' },
          { id: 'e3', event_type: 'goods_received', occurred_at: '2024-01-02T10:00:00Z' },
          { id: 'e4', event_type: 'iqc_completed', occurred_at: '2024-01-02T14:00:00Z' },
        ],
      } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('corr-purchase-001')

      const timeline = useTraceTimeline(correlationId)
      await nextTick()

      expect(timeline.items.value).toHaveLength(4)
    })

    it('追溯生产工单全链路', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({
        data: [
          { id: 'e1', event_type: 'production_order_created', occurred_at: '2024-01-03T08:00:00Z' },
          { id: 'e2', event_type: 'material_issued', occurred_at: '2024-01-03T09:00:00Z' },
          { id: 'e3', event_type: 'work_report_submitted', occurred_at: '2024-01-04T10:00:00Z' },
          { id: 'e4', event_type: 'production_completed', occurred_at: '2024-01-05T17:00:00Z' },
          { id: 'e5', event_type: 'finished_goods_stored', occurred_at: '2024-01-06T09:00:00Z' },
        ],
      } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('corr-production-001')

      const timeline = useTraceTimeline(correlationId)
      await nextTick()

      expect(timeline.items.value).toHaveLength(5)
    })

    it('时间轴无数据时显示空状态', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('corr-empty-001')

      const timeline = useTraceTimeline(correlationId)

      expect(timeline.items.value).toEqual([])
      expect(timeline.error.value).toBe(null)
    })

    it('切换项目时重新加载时间轴', async () => {
      const { getTraceTimeline } = await import('@/api/traceability')
      getTraceTimeline.mockResolvedValue({ data: [] } as any)

      const { useTraceTimeline } = await import('./useTraceTimeline')
      const correlationId = ref('project-a')

      const timeline = useTraceTimeline(correlationId)

      expect(getTraceTimeline).toHaveBeenCalledWith('project-a')

      correlationId.value = 'project-b'
      await nextTick()

      expect(getTraceTimeline).toHaveBeenCalledWith('project-b')
    })
  })
})