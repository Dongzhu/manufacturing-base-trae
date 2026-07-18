import useSWR from 'swr'
import { Empty, Spin, Timeline } from 'antd'
import { listApprovalRecords, type ApprovalRecord } from '@shared/api/approval'
import { GlassCard } from '@/components/PageLayout'

interface ApprovalHistoryPanelProps {
  entityType: string
  entityId: string
}

export function ApprovalHistoryPanel({ entityType, entityId }: ApprovalHistoryPanelProps) {
  const { data: records = [], isLoading } = useSWR<ApprovalRecord[]>(
    entityId ? ['approval-records', entityType, entityId] : null,
    async ([, et, eid]) => {
      try {
        const res = await listApprovalRecords(et as string, eid as string)
        return res.data ?? []
      } catch {
        return []
      }
    },
    { revalidateOnFocus: false, dedupingInterval: 5000 },
  )

  if (!records.length && !isLoading) return null

  return (
    <GlassCard className="mt-section">
      <h3>审批历史</h3>
      <Spin spinning={isLoading}>
        {records.length ? (
          <Timeline
            items={records.map((rec) => ({
              children: (
                <div>
                  <div><strong>{rec.action}</strong> · {rec.from_status} → {rec.to_status}</div>
                  <div className="text-meta">
                    {rec.actor?.display_name ?? rec.actor?.username ?? rec.actor_id}
                    {rec.created_at ? ` · ${rec.created_at.slice(0, 19)}` : ''}
                  </div>
                </div>
              ),
            }))}
          />
        ) : (
          <Empty description="暂无审批记录" image={Empty.PRESENTED_IMAGE_SIMPLE} />
        )}
      </Spin>
    </GlassCard>
  )
}
