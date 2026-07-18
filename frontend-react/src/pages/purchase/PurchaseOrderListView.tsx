import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { deleteOrder, listOrders, ORDER_STATUS, type PurchaseOrder } from '@shared/api/purchase'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope } from '@/hooks'

const TAG_COLOR: Record<string, string> = {
  default: 'default', info: 'processing', success: 'success', warning: 'warning', error: 'error',
}

const STATUS_OPTIONS = Object.entries(ORDER_STATUS).map(([value, { label }]) => ({ value, label }))

export default function PurchaseOrderListView() {
  const navigate = useNavigate()
  const { scopeParams, isScoped } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [status, setStatus] = useState<string | undefined>()
  const [data, setData] = useState<PurchaseOrder[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)

  // latest refs
  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams
  const statusRef = useRef(status)
  statusRef.current = status
  const pageSizeRef = useRef(pageSize)
  pageSizeRef.current = pageSize

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listOrders({
        page: p, page_size: pageSizeRef.current, status: statusRef.current,
        ...scopeRef.current,
      })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page])

  // 合并 useScopeReload + useEffect(load) 双触发的瀑布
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

  const handleDelete = useCallback(async (row: PurchaseOrder) => {
    try {
      await deleteOrder(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }, [load])

  const columns = useMemo<ColumnsType<PurchaseOrder>>(() => [
    { title: '采购单号', dataIndex: 'order_no', minWidth: 140 },
    { title: '供应商', key: 'supplier', minWidth: 140, render: (_, r) => r.supplier?.name ?? '-' },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: string) => {
        const st = ORDER_STATUS[s] ?? { label: s, type: 'default' as const }
        return <Tag color={TAG_COLOR[st.type]}>{st.label}</Tag>
      },
    },
    { title: '金额', dataIndex: 'total_amount', width: 110, render: (v: number) => `¥${v.toFixed(2)}` },
    {
      title: '链路标识', dataIndex: 'correlation_id', width: 120, ellipsis: true,
      render: (v: string) => `${v.slice(0, 8)}…`,
    },
    {
      title: '操作', key: 'actions', width: 160,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => navigate(`/purchase/orders/${row.id}`)}>详情</Button>
          {row.status === 'draft' && (
            <Popconfirm title="确认删除该采购单？" onConfirm={() => void handleDelete(row)}>
              <Button type="link" size="small" danger>删除</Button>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ], [navigate, handleDelete])

  return (
    <PageShell>
      <PageHeader
        title="采购订单"
        subtitle={isScoped ? '当前工作上下文内的采购记录' : '原料采购与供应商订单全流程管理'}
        extra={(
          <Space wrap>
            <ListScopeBar />
            <Select
              allowClear
              placeholder="筛选状态"
              options={STATUS_OPTIONS}
              value={status}
              onChange={(v) => { setStatus(v); setPage(1) }}
              style={{ minWidth: 140 }}
            />
            <ImportExportToolbar entity="purchase_orders" label="采购" importable={false} />
            <Button type="primary" onClick={() => navigate('/purchase/orders/create')}>新建采购单</Button>
          </Space>
        )}
      />
      <GlassCard>
        {!loading && !data.length ? (
          <EmptyHint
            title="暂无采购单"
            description="创建采购单后可走审批与收货流程"
            action={<Button type="primary" onClick={() => navigate('/purchase/orders/create')}>新建采购单</Button>}
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 720, y: 520 }}
            pagination={{
              current: page, pageSize, total,
              onChange: (p, ps) => { setPage(p); setPageSize(ps) },
            }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
