import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Space, Table, Tag, Popconfirm, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listShipments,
  deleteShipment,
  SHIPMENT_STATUS,
  type Shipment,
} from '@shared/api/logistics'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function ShipmentListView() {
  const navigate = useNavigate()
  const { scopeParams, isScoped } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<Shipment[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listShipments({ page: p, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 单一 effect，合并 useScopeReload + useEffect(load) 瀑布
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

  const handleDelete = useCallback(async (row: Shipment) => {
    try {
      await deleteShipment(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }, [load])

  const columns = useMemo<ColumnsType<Shipment>>(() => [
    { title: '发货单号', dataIndex: 'shipment_no', key: 'shipment_no', minWidth: 130 },
    { title: '承运商', dataIndex: 'carrier', key: 'carrier', width: 100 },
    { title: '运单号', dataIndex: 'tracking_no', key: 'tracking_no', width: 120 },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (s: string) => <Tag>{SHIPMENT_STATUS[s] ?? s}</Tag>,
    },
    {
      title: '操作',
      key: 'actions',
      width: 160,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" onClick={() => navigate(`/logistics/shipments/${row.id}`)}>详情</Button>
          {row.status === 'created' && (
            <Popconfirm title="确认删除该发货单？" onConfirm={() => void handleDelete(row)}>
              <Button type="link" danger>删除</Button>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ], [navigate, handleDelete])

  return (
    <PageShell>
      <PageHeader
        title="物流发货"
        subtitle={isScoped ? '当前工作上下文内的发货记录' : '出库后物流发货与运单跟踪管理'}
        tags={<EntityCapabilityTags entityKey="shipments" />}
        extra={
          <Space wrap>
            <ListScopeBar />
            <ImportExportToolbar entity="shipments" label="发货" importable={false} onImported={() => void load()} />
            <Button type="primary" onClick={() => navigate('/logistics/shipments/create')}>
              新建发货单
            </Button>
          </Space>
        }
      />
      <GlassCard>
        {!loading && data.length === 0 ? (
          <EmptyHint
            title="暂无发货单"
            description="创建发货单后可跟踪物流状态"
            action={
              <Button type="primary" onClick={() => navigate('/logistics/shipments/create')}>
                新建发货单
              </Button>
            }
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 560 }}
            pagination={{
              current: page,
              total,
              onChange: (p) => {
                setPage(p)
                load(p)
              },
            }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
