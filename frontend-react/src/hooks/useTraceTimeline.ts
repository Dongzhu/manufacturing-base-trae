import useSWR from 'swr'
import { getTraceGraph, getTraceTimeline, type TraceTimelineEvent } from '@shared/api/traceability'
import {
  graphNodeToTimelineEntry,
  traceEventToTimelineEntry,
  type TraceTimelineEntry,
} from '@shared/config/traceEvents'

interface TimelineResponse { data: TraceTimelineEvent[]; source: 'timeline' | 'graph' }

/**
 * 追溯时间轴 —— 改用 SWR：
 * - 自动 dedup：同一 correlationId 在 EntityLinkagePanel + TraceTimelinePanel
 *   同时挂载只发一次请求
 * - 自动取消：组件卸载后未完成请求被丢弃
 * - 错误降级：404 时回退到 /traceability/graph 节点
 */
export function useTraceTimeline(correlationId?: string, reloadToken?: number | string) {
  const { data, error, isLoading, mutate } = useSWR<TimelineResponse>(
    correlationId ? ['trace-timeline', correlationId, reloadToken] : null,
    async ([, cid]) => {
      try {
        const res = await getTraceTimeline(cid as string)
        return { source: 'timeline' as const, data: res.data }
      } catch (e) {
        const status = (e as Error & { status?: number }).status
        const isNotFound = status === 404 || (e instanceof Error && /404/.test(e.message))
        if (!isNotFound) throw e
        // 降级：拉取链路图作为时间轴数据
        const graphRes = await getTraceGraph(cid as string)
        const nodes = (graphRes.data?.nodes ?? []).filter((n) => n.label !== '暂无关联节点')
        return {
          source: 'graph' as const,
          data: nodes.map((n) => ({
            id: n.id,
            event_type: n.type,
            aggregate_type: n.type,
            aggregate_id: n.id,
            event_data: n.data,
            occurred_at: n.timestamp ?? '',
            correlation_id: cid as string,
          })) as TraceTimelineEvent[],
        }
      }
    },
    { revalidateOnFocus: false, dedupingInterval: 5000 },
  )

  const items: TraceTimelineEntry[] = (data?.data ?? []).map((ev) => {
    if (data?.source === 'graph') {
      const n = ev as unknown as Parameters<typeof graphNodeToTimelineEntry>[0]
      return { ...graphNodeToTimelineEntry(n), correlationId: n.type === 'correlation' ? correlationId : undefined }
    }
    return traceEventToTimelineEntry({
      id: ev.id,
      event_type: ev.event_type,
      aggregate_type: ev.aggregate_type,
      aggregate_id: ev.aggregate_id,
      event_data: ev.event_data,
      occurred_at: ev.occurred_at,
      correlation_id: ev.correlation_id,
    })
  })

  return {
    items,
    loading: isLoading,
    error: error ? (error instanceof Error ? error.message : '加载追溯时间轴失败') : null,
    reload: () => void mutate(),
  }
}
