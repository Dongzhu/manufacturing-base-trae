import { ref, watch, type Ref } from 'vue'
import { getTraceGraph, getTraceTimeline } from '@/api/traceability'
import {
  graphNodeToTimelineEntry,
  traceEventToTimelineEntry,
  type TraceTimelineEntry,
} from '@/config/traceEvents'

export function useTraceTimeline(
  correlationId: Ref<string | undefined>,
  reloadToken?: Ref<number | string | undefined>,
) {
  const items = ref<TraceTimelineEntry[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function load() {
    const id = correlationId.value
    if (!id) {
      items.value = []
      return
    }
    loading.value = true
    error.value = null
    try {
      const res = await getTraceTimeline(id)
      items.value = res.map((ev) =>
        traceEventToTimelineEntry({
          id: ev.id,
          event_type: ev.event_type,
          aggregate_type: ev.aggregate_type,
          aggregate_id: ev.aggregate_id,
          event_data: ev.event_data,
          occurred_at: ev.occurred_at,
          correlation_id: ev.correlation_id,
        }),
      )
    } catch (e) {
      const status = (e as Error & { status?: number }).status
      const isNotFound = status === 404 || (e instanceof Error && /404/.test(e.message))
      if (isNotFound) {
        try {
          const graphRes = await getTraceGraph(id)
          items.value = (graphRes.nodes ?? [])
            .filter((n) => n.label !== '暂无关联节点')
            .map((n) => ({
              ...graphNodeToTimelineEntry(n),
              correlationId: n.type === 'correlation' ? id : undefined,
            }))
          return
        } catch {
          // fall through to error display
        }
      }
      error.value = e instanceof Error ? e.message : '加载追溯时间轴失败'
      items.value = []
    } finally {
      loading.value = false
    }
  }

  watch(correlationId, load, { immediate: true })
  if (reloadToken) {
    watch(reloadToken, (value, previous) => {
      // 跳过挂载时 token 的初始值，避免与 correlationId 首次加载重复请求
      if (previous === undefined && (value === 0 || value === '')) return
      void load()
    })
  }

  return { items, loading, error, reload: load }
}
