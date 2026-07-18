import { useCallback, useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import useSWR from 'swr'
import { Button, Empty, Space, Spin, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { contractAction, listContracts, CONTRACT_STATUS, CONTRACT_TYPES, type Contract } from '@shared/api/contract'
import { GlassCard } from '@/components/PageLayout'
import { swrKeyString } from '@/swrKey'

interface ContractRelatedPanelProps {
  referenceType?: string
  referenceId?: string
  correlationId?: string
  projectId?: string
  batchId?: string
  stage?: string
  excludeId?: string
  compact?: boolean
  panelTitle?: string
}

function buildQuery(props: ContractRelatedPanelProps) {
  const q: Record<string, string> = {}
  if (props.referenceType && props.referenceId) {
    q.reference_type = props.referenceType
    q.reference_id = props.referenceId
  } else if (props.correlationId) {
    q.correlation_id = props.correlationId
  } else if (props.projectId) {
    q.project_id = props.projectId
  } else if (props.batchId) {
    q.batch_id = props.batchId
  }
  if (props.stage) q.stage = props.stage
  return q
}

export function ContractRelatedPanel(props: ContractRelatedPanelProps) {
  const navigate = useNavigate()
  const query = useMemo(() => buildQuery(props), [
    props.batchId, props.correlationId, props.projectId,
    props.referenceId, props.referenceType, props.stage,
  ])
  const hasFilter = Object.keys(query).length > 0

  // SWR key 用稳定字符串（dedup 友好），依赖 query 浅序列化
  const swrKey = hasFilter ? swrKeyString('contract-related', query) : null

  const { data, isLoading, mutate } = useSWR<{ items: Contract[] }>(
    swrKey,
    async () => {
      const res = await listContracts({ page: 1, page_size: 20, ...query })
      return { items: res.data.items }
    },
    { revalidateOnFocus: false, dedupingInterval: 5000 },
  )

  const items = data?.items ?? []
  const displayItems = useMemo(
    () => (props.excludeId ? items.filter((c) => c.id !== props.excludeId) : items),
    [items, props.excludeId],
  )

  const doAction = useCallback(async (id: string, action: 'submit' | 'sign') => {
    try {
      await contractAction(id, action)
      void mutate()
    } catch { /* silent */ }
  }, [mutate])

  // 一次性：把 buildQuery 的引用稳定为函数体
  const buildQueryRef = useCallback(() => query, [query])

  const columns = useMemo<ColumnsType<Contract>>(() => [
    {
      title: '编号',
      dataIndex: 'contract_no',
      render: (no, r) => (
        <Button type="link" size="small" onClick={() => navigate(`/contracts/${r.id}`)}>
          {no}
        </Button>
      ),
    },
    { title: '标题', dataIndex: 'title', ellipsis: true },
    { title: '类型', dataIndex: 'contract_type', width: 90, render: (t: string) => CONTRACT_TYPES[t] ?? t },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (s: string) => {
        const st = CONTRACT_STATUS[s] ?? { label: s, type: 'default' as const }
        return <Tag>{st.label}</Tag>
      },
    },
    {
      title: '操作',
      key: 'actions',
      width: 140,
      render: (_, r) => (
        <Space size={4}>
          {r.status === 'draft' && <Button size="small" onClick={() => void doAction(r.id, 'submit')}>提交</Button>}
          {r.status === 'pending' && <Button size="small" type="primary" onClick={() => void doAction(r.id, 'sign')}>签署</Button>}
          <Button size="small" type="link" onClick={() => navigate(`/contracts?${new URLSearchParams(buildQueryRef()).toString()}`)}>全部</Button>
        </Space>
      ),
    },
  ], [navigate, doAction, buildQueryRef])

  if (!hasFilter) return null

  return (
    <GlassCard className="mt-section">
      <div className="flex-between mb-12">
        <h3 className="m-0">
          {props.panelTitle}
          {displayItems.length > 0 && <Tag style={{ marginLeft: 8 }}>{displayItems.length}</Tag>}
        </h3>
        <Button size="small" type="link" onClick={() => navigate(`/contracts?${new URLSearchParams(query).toString()}`)}>
          合同中心
        </Button>
      </div>
      <Spin spinning={isLoading}>
        {displayItems.length ? (
          <Table rowKey="id" size={props.compact ? 'small' : 'middle'} columns={columns} dataSource={displayItems} pagination={false} />
        ) : (
          <Empty description="暂无关联合同，业务流转后将自动生成" image={Empty.PRESENTED_IMAGE_SIMPLE}>
            <Button size="small" onClick={() => navigate('/contracts')}>前往合同管理</Button>
          </Empty>
        )}
      </Spin>
    </GlassCard>
  )
}
