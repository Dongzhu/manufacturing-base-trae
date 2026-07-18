import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button, Empty, Input, Space, Typography, message } from 'antd'
import { getTraceGraph, type TraceGraph } from '@shared/api/traceability'
import { graphNodeToTimelineEntry } from '@shared/config/traceEvents'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { TraceTimeline } from '@/components/TraceTimeline'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useBreakpoints, useWorkScope } from '@/hooks'

const { Text } = Typography

export default function TraceGraphView() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { isMobile } = useBreakpoints()
  const { ctx, isScoped, label: scopeLabel } = useWorkScope()
  const [traceId, setTraceId] = useState(searchParams.get('id') || ctx.correlation_id || '')
  const [graph, setGraph] = useState<TraceGraph | null>(null)
  const [loading, setLoading] = useState(false)

  const timelineItems = useMemo(
    () =>
      (graph?.nodes ?? [])
        .filter((n) => n.label !== '暂无关联节点')
        .map((n) => ({
          ...graphNodeToTimelineEntry(n),
          correlationId: n.type === 'correlation' ? traceId : undefined,
        })),
    [graph, traceId],
  )

  const subtitle =
    isScoped && traceId === ctx.correlation_id
      ? `当前工作上下文 · ${scopeLabel}`
      : '输入链路标识，查看跨模块关联节点与时间线'

  const load = useCallback(async () => {
    if (!traceId) return
    setLoading(true)
    try {
      const res = await getTraceGraph(traceId)
      setGraph(res.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [traceId])

  useEffect(() => {
    const id = searchParams.get('id')
    if (id) {
      setTraceId(id)
    }
  }, [searchParams])

  useEffect(() => {
    if (!searchParams.get('id') && ctx.correlation_id) {
      setTraceId(ctx.correlation_id)
    }
  }, [ctx.correlation_id, searchParams])

  useEffect(() => {
    void load()
  }, [load])

  function handleSearch() {
    if (traceId) {
      setSearchParams({ id: traceId })
    }
    void load()
  }

  return (
    <PageShell>
      <PageHeader
        title="全链路追溯"
        subtitle={subtitle}
        extra={<Button onClick={() => navigate(-1)}>← 返回</Button>}
      />
      <div className="search-row" style={{ display: 'flex', gap: 12, marginBottom: 16, flexWrap: 'wrap' }}>
        <Input
          value={traceId}
          placeholder="输入链路标识"
          onChange={(e) => setTraceId(e.target.value)}
          style={{ flex: 1, maxWidth: isMobile ? '100%' : 480 }}
        />
        <Button type="primary" loading={loading} onClick={handleSearch}>
          查询
        </Button>
      </div>
      {timelineItems.length > 0 ? (
        <GlassCard className="section">
          <h3>追溯时间轴</h3>
          <Text type="secondary">
            共 {timelineItems.length} 个关键节点 · {graph?.edges.length ?? 0} 条链路
          </Text>
          <TraceTimeline items={timelineItems} />
        </GlassCard>
      ) : !loading && traceId ? (
        <EmptyHint title="暂无追溯节点" description="该链路标识尚无事件记录，可查看下方关联单据面板" />
      ) : !loading && !traceId ? (
        <Empty description="请输入链路标识，或进入项目/批次工作台后查看" style={{ marginTop: 24 }} />
      ) : null}
      {traceId && <EntityLinkagePanel correlationId={traceId} className="mt-section" />}
    </PageShell>
  )
}
