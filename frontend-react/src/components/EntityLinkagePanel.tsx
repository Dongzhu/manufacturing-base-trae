import { useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import useSWR from 'swr'
import { Button, Collapse, Empty, Space, Spin, Tag, Typography } from 'antd'
import { getTraceLinks, type LinkGraph } from '@shared/api/traceability'
import { STAGE_MAP, type ProcessStageKey } from '@shared/config/processFlow'
import { formatEntityType, formatStatus } from '@shared/config/displayLabels'
import { GlassCard } from '@/components/PageLayout'
import { navigateLinkageHint, traceUrl } from '@/utils/routeNavigation'

const { Text } = Typography

interface EntityLinkagePanelProps {
  correlationId?: string
  projectId?: string
  batchId?: string
  currentEntityId?: string
  compact?: boolean
  className?: string
}

function stageLabel(key: string) {
  return STAGE_MAP[key as ProcessStageKey]?.label ?? key
}

/** 一次性预建 STAGE 顺序表，避免排序时反复查 */
const STAGE_ORDER = (() => {
  const m = new Map<string, number>()
  for (const k of Object.keys(STAGE_MAP) as ProcessStageKey[]) {
    m.set(k, STAGE_MAP[k].order)
  }
  return m
})()

export function EntityLinkagePanel({
  correlationId,
  projectId,
  batchId,
  currentEntityId,
  compact,
  className,
}: EntityLinkagePanelProps) {
  const navigate = useNavigate()
  // SWR 自动 dedup：同 correlationId 在多个面板共享一次请求
  const { data: graph, isLoading } = useSWR<LinkGraph | null>(
    correlationId ? ['trace-links', correlationId] : null,
    async ([, cid]) => {
      try {
        const res = await getTraceLinks(cid as string)
        return res.data
      } catch {
        return null
      }
    },
    { revalidateOnFocus: false, dedupingInterval: 5000 },
  )

  // 一次性预计算：排序 + 分组（O(n log n) + O(n)）
  const linksByStage = useMemo(() => {
    if (!graph?.links) return []
    const sorted = [...graph.links].sort((a, b) => {
      return (STAGE_ORDER.get(a.stage as ProcessStageKey) ?? 99)
           - (STAGE_ORDER.get(b.stage as ProcessStageKey) ?? 99)
    })
    const groups = new Map<string, typeof sorted>()
    for (const link of sorted) {
      const stage = link.stage || 'other'
      let arr = groups.get(stage)
      if (!arr) { arr = []; groups.set(stage, arr) }
      arr.push(link)
    }
    return [...groups.entries()].map(([stage, links]) => ({
      stage,
      label: stageLabel(stage),
      links,
    }))
  }, [graph?.links])

  if (!correlationId) return null

  const totalLinks = graph?.links?.length ?? 0

  function openLink(routeHint: string, entityId: string) {
    navigateLinkageHint(navigate, routeHint, entityId)
  }

  return (
    <GlassCard className={className}>
      <div className="flex-between mb-12">
        <h3 className="m-0">{compact ? '关联链路' : '关联上下文'}</h3>
        {!compact && (
          <Button type="link" size="small" onClick={() => navigate(traceUrl(correlationId!))}>
            追溯图谱
          </Button>
        )}
      </div>
      <Spin spinning={isLoading}>
        <div className="flex-wrap-gap-16 mb-12">
          <div>
            <Text type="secondary">链路 </Text>
            <Text code>{correlationId.slice(0, 8)}…</Text>
          </div>
          {(graph?.project || projectId) && (
            <div>
              <Text type="secondary">项目 </Text>
              <Button type="link" size="small" className="p-0" onClick={() => navigate(`/projects/${graph?.project?.id ?? projectId}`)}>
                {graph?.project ? `${graph.project.code} · ${graph.project.name}` : '查看项目'}
              </Button>
            </div>
          )}
          {(graph?.batch || batchId) && (
            <div>
              <Text type="secondary">批次 </Text>
              <Button type="link" size="small" className="p-0" onClick={() => navigate(`/batches/${graph?.batch?.id ?? batchId}`)}>
                {graph?.batch?.code ?? '查看批次'}
              </Button>
            </div>
          )}
          {graph?.current_stage && (
            <div>
              <Text type="secondary">工序 </Text>
              <Tag>{stageLabel(graph.current_stage)}</Tag>
            </div>
          )}
        </div>

        {totalLinks === 0 && !isLoading ? (
          <Empty description="暂无关联内容" image={Empty.PRESENTED_IMAGE_SIMPLE} />
        ) : compact ? (
          <Space direction="vertical" className="w-full">
            {(graph?.links ?? []).map((link) => (
              <Button key={`${link.entity_type}-${link.entity_id}`} type="link" block className="text-left" onClick={() => openLink(link.route_hint, link.entity_id)}>
                {stageLabel(link.stage)} · {formatEntityType(link.entity_type)} · {link.doc_no} · {formatStatus(link.status)}
              </Button>
            ))}
          </Space>
        ) : (
          <Collapse
            defaultActiveKey={['docs']}
            items={[{
              key: 'docs',
              label: `关联单据（${totalLinks}）`,
              children: linksByStage.map((group) => (
                <div key={group.stage} className="mb-12">
                  <Text strong>{group.label}</Text>
                  <div className="mt-8">
                    {group.links.map((link) => {
                      const isCurrent = currentEntityId === link.entity_id
                      return (
                        <div
                          key={`${link.entity_type}-${link.entity_id}`}
                          className="linkage-row"
                          data-current={isCurrent ? 'true' : undefined}
                          onClick={() => openLink(link.route_hint, link.entity_id)}
                        >
                          <Tag>{formatEntityType(link.entity_type)}</Tag>
                          <span>{link.doc_no}</span>
                          <Tag color={link.status === 'draft' ? 'default' : 'success'}>{formatStatus(link.status)}</Tag>
                        </div>
                      )
                    })}
                  </div>
                </div>
              )),
            }]}
          />
        )}
      </Spin>
    </GlassCard>
  )
}
