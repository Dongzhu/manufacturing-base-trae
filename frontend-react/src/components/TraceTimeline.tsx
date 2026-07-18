import type { ReactNode } from 'react'
import { Timeline, Tag, Typography } from 'antd'
import { formatEntityType } from '@shared/config/displayLabels'
import {
  formatTraceEventDescription,
  formatTraceEventLabel,
  type TraceTimelineEntry,
} from '@shared/config/traceEvents'

const { Text } = Typography

interface TraceTimelineProps {
  items: TraceTimelineEntry[]
  highlightEntityId?: string
  emptyText?: string
}

export function TraceTimeline({ items, highlightEntityId, emptyText = '暂无追溯记录' }: TraceTimelineProps) {
  if (!items.length) {
    return <Text type="secondary">{emptyText}</Text>
  }

  return (
    <Timeline
      items={items.map((item) => {
        const eventType = item.eventType ?? item.label ?? ''
        const isCorrelation =
          item.aggregateType === 'correlation' || item.eventType === 'correlation' || item.label === 'TraceID' || item.label === '链路起点'
        const title = isCorrelation ? '链路起点' : formatTraceEventLabel(eventType)
        const description = isCorrelation
          ? '同一业务链路下的所有节点从此标识关联'
          : formatTraceEventDescription(eventType, item.eventData)
        const time = (item.occurredAt ?? item.timestamp)?.slice(0, 19)
        const typeLabel = formatEntityType(item.aggregateType ?? '')
        const isHighlight = Boolean(highlightEntityId && item.aggregateId && item.aggregateId === highlightEntityId)

        return {
          color: isHighlight ? 'blue' : isCorrelation ? 'green' : 'gray',
          children: (
            <div>
              <SpaceLike>
                <strong>{title}</strong>
                {typeLabel && <Tag>{typeLabel}</Tag>}
                {isHighlight && <Tag color="blue">当前</Tag>}
              </SpaceLike>
              {description && (
                <div>
                  <Text type="secondary">{description}</Text>
                </div>
              )}
              {time && (
                <div>
                  <Text type="secondary">{time}</Text>
                </div>
              )}
            </div>
          ),
        }
      })}
    />
  )
}

function SpaceLike({ children }: { children: ReactNode }) {
  return <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap', marginBottom: 4 }}>{children}</div>
}
