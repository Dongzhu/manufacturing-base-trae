import { useNavigate } from 'react-router-dom'
import { Button, Space, Spin, Tag } from 'antd'
import { GlassCard } from '@/components/PageLayout'
import { TraceTimeline } from '@/components/TraceTimeline'
import { useTraceTimeline } from '@/hooks/useTraceTimeline'
import { traceUrl } from '@/utils/routeNavigation'

interface TraceTimelinePanelProps {
  correlationId?: string
  highlightEntityId?: string
  title?: string
  emptyText?: string
  showGraphLink?: boolean
  reloadToken?: number | string
}

export function TraceTimelinePanel({
  correlationId,
  highlightEntityId,
  title = '追溯时间轴',
  emptyText = '暂无追溯记录',
  showGraphLink = true,
  reloadToken,
}: TraceTimelinePanelProps) {
  const navigate = useNavigate()
  const { items, loading, error, reload } = useTraceTimeline(correlationId, reloadToken)

  if (!correlationId) return null

  return (
    <GlassCard className="mt-section">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
        <Space>
          <h3 style={{ margin: 0 }}>{title}</h3>
          {items.length > 0 && !loading && <Tag color="blue">{items.length} 条</Tag>}
        </Space>
        <Space>
          {error && (
            <Button size="small" onClick={() => void reload()}>
              重试
            </Button>
          )}
          {showGraphLink && items.length > 0 && (
            <Button type="link" size="small" onClick={() => navigate(traceUrl(correlationId))}>
              全链路图谱
            </Button>
          )}
        </Space>
      </div>
      <Spin spinning={loading}>
        {error ? (
          <p style={{ color: '#cf1322', margin: 0 }}>{error}</p>
        ) : (
          <TraceTimeline items={items} highlightEntityId={highlightEntityId} emptyText={emptyText} />
        )}
      </Spin>
    </GlassCard>
  )
}
