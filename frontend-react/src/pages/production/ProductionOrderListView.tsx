import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  deleteProductionOrder, listProductionOrders, PRODUCTION_STATUS, type ProductionOrder,
} from '@shared/api/production'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope } from '@/hooks'

const TAG_COLOR: Record<string, string> = {
  default: 'default', info: 'processing', success: 'success', warning: 'warning', error: 'error',
}

const STATUS_OPTIONS = Object.entries(PRODUCTION_STATUS).map(([value, { label }]) => ({ value, label }))

export default function ProductionOrderListView() {
  const navigate = useNavigate()
  const { scopeParams, isScoped } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [status, setStatus] = useState<string | undefined>()
  const [data, setData] = useState<ProductionOrder[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  // latest refs 保证 load 稳定 identity
  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams
  const statusRef = useRef(status)
  statusRef.current = status

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listProductionOrders({ page: p, status: statusRef.current, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page])

  // 单一 effect：合并 scope + page 触发
  // 修复原 useScopeReload + useEffect(load) 双触发瀑布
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

  const handleDelete = useCallback(async (row: ProductionOrder) => {
    try {
      await deleteProductionOrder(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }, [load])

  // 稳定 columns：navigate 与 handleDelete 已稳定
  const columns = useMemo<ColumnsType<ProductionOrder>>(() => [
    { title: '工单号', dataIndex: 'order_no', minWidth: 130 },
    { title: '产品', key: 'product', render: (_, r) => r.product?.name ?? '-' },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: string) => {
        const st = PRODUCTION_STATUS[s] ?? { label: s, type: 'default' as const }
        return <Tag color={TAG_COLOR[st.type]}>{st.label}</Tag>
      },
    },
    { title: '计划', dataIndex: 'planned_qty', width: 70 },
    { title: '实际', dataIndex: 'actual_qty', width: 70 },
    {
      title: '操作', key: 'actions', width: 160,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => navigate(`/production/orders/${row.id}`)}>详情</Button>
          {row.status === 'planned' && (
            <Popconfirm title="确认删除该生产工单？" onConfirm={() => void handleDelete(row)}>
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
        title="生产工单"
        subtitle={isScoped ? '当前工作上下文内的生产工单' : '生产制造工序工单与进度管理'}
        extra={(
          <Space wrap>
            <ListScopeBar />
            <Select
              allowClear
              placeholder="状态"
              options={STATUS_OPTIONS}
              value={status}
              onChange={(v) => { setStatus(v); setPage(1) }}
              style={{ width: 140 }}
            />
            <ImportExportToolbar entity="production_orders" label="工单" importable={false} />
            <Button type="primary" onClick={() => navigate('/production/orders/create')}>新建工单</Button>
          </Space>
        )}
      />
      <GlassCard>
        {!loading && !data.length ? (
          <EmptyHint
            title="暂无生产工单"
            description="创建工单后可跟踪生产进度"
            action={<Button type="primary" onClick={() => navigate('/production/orders/create')}>新建工单</Button>}
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 640, y: 520 }}
            pagination={{ current: page, total, pageSize: 20, onChange: (p) => setPage(p) }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
