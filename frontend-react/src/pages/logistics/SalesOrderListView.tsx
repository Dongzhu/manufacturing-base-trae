import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { listSalesOrders, SALES_ORDER_STATUS, type SalesOrder } from '@shared/api/logistics'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function SalesOrderListView() {
  const navigate = useNavigate()
  const { scopeParams } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<SalesOrder[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listSalesOrders({ page: p, page_size: 20, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 合并 useScopeReload + useEffect(load) 瀑布
  const lastScopeRef = useRef(scopeParams)
  useEffect(() => {
    if (lastScopeRef.current === scopeParams) {
      void load(page)
    } else {
      lastScopeRef.current = scopeParams
      setPage(1)
      void load(1)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scopeParams, page])

  const columns: ColumnsType<SalesOrder> = useMemo(() => [
    { title: '销售单号', dataIndex: 'order_no', key: 'order_no', minWidth: 150 },
    {
      title: '客户',
      key: 'customer',
      minWidth: 140,
      render: (_, r) => r.customer?.name ?? '—',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => <Tag color="blue">{SALES_ORDER_STATUS[s] ?? s}</Tag>,
    },
    {
      title: '金额',
      dataIndex: 'total_amount',
      key: 'total_amount',
      width: 110,
      render: (v: number) => `¥${v.toFixed(2)}`,
    },
    {
      title: '链路',
      dataIndex: 'correlation_id',
      key: 'correlation_id',
      width: 130,
      ellipsis: true,
    },
    {
      title: '操作',
      key: 'actions',
      width: 240,
      render: (_, r) => (
        <Space size={4} wrap>
          <Button type="link" onClick={() => navigate(`/logistics/sales-orders/${r.id}`)}>详情</Button>
          {['confirmed', 'shipped'].includes(r.status) && (
            <Button type="link" onClick={() => navigate(`/logistics/shipments/create?sales_order_id=${r.id}`)}>创建发货</Button>
          )}
          <Button type="link" onClick={() => navigate(traceUrl(r.correlation_id))}>追溯</Button>
        </Space>
      ),
    },
  ], [navigate])

  return (
    <PageShell>
      <PageHeader
        title="销售订单"
        subtitle="客户下单后生成销售订单，衔接物流发货与财务开票"
        tags={<EntityCapabilityTags entityKey="sales_orders" />}
        extra={
          <Space wrap>
            <ListScopeBar />
            <Button type="primary" onClick={() => navigate('/logistics/sales-orders/create')}>
              新建销售订单
            </Button>
          </Space>
        }
      />
      <GlassCard>
        {!loading && data.length === 0 ? (
          <EmptyHint
            title="暂无销售订单"
            description="创建销售订单后可关联发货单"
            action={
              <Button type="primary" onClick={() => navigate('/logistics/sales-orders/create')}>
                新建销售订单
              </Button>
            }
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 720 }}
            pagination={{
              current: page,
              total,
              onChange: (p) => setPage(p),
            }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
