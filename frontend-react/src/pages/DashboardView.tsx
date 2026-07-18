import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Card, Col, Progress, Row, Spin, Table, Tag, Typography, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { checkHealth } from '@shared/api/auth'
import { getDashboardSummary, type DashboardSummary } from '@shared/api/dashboard'
import { ORDER_STATUS } from '@shared/api/purchase'
import { formatHealthStatus } from '@shared/config/displayLabels'
import { ROUTE_PATHS } from '@/router'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useAuthStore } from '@/stores/auth'
import { useWorkScope } from '@/hooks'

const { Text, Title } = Typography

const PIPELINE_ROUTES: Record<string, string> = {
  purchase: 'purchase-orders',
  production: 'production-orders',
  quality: 'quality-inspections',
  warehouse: 'warehouse-inventory',
  logistics: 'shipments',
  finance: 'finance-invoices',
}

export default function DashboardView() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()
  const [loading, setLoading] = useState(true)
  const [healthStatus, setHealthStatus] = useState('checking')
  const [healthVersion, setHealthVersion] = useState('-')
  const [summary, setSummary] = useState<DashboardSummary | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [health, dash] = await Promise.all([
        checkHealth().catch(() => ({ data: { status: 'offline', version: '-' } })),
        getDashboardSummary(scopeParams),
      ])
      setHealthStatus(health.data?.status ?? 'offline')
      setHealthVersion(String(health.data?.version ?? '-'))
      setSummary(dash.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载驾驶舱失败')
    } finally {
      setLoading(false)
    }
  }, [scopeParams])

  useEffect(() => {
    load()
  }, [load])

  const greeting = useMemo(() => {
    const hour = new Date().getHours()
    const period = hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
    return `${period}，${user?.display_name ?? '管理员'}`
  }, [user])

  const kpis = useMemo(() => {
    const s = summary
    if (!s) return []
    return [
      { title: '采购订单', value: s.purchase_orders, sub: '进行中', color: '#165DFF', route: 'purchase-orders' },
      { title: '生产工单', value: s.production_orders, sub: '在制', color: '#00B42A', route: 'production-orders' },
      { title: '质检合格率', value: s.inspection_pass_rate > 0 ? `${s.inspection_pass_rate.toFixed(1)}%` : '—', sub: `${s.pending_inspections} 待检`, color: '#FF7D00', route: 'quality-inspections' },
      { title: '库存预警', value: s.low_stock_items, sub: `共 ${s.inventory_items} 批次`, color: '#F53F3F', route: 'warehouse-inventory' },
      { title: '在途发货', value: s.shipments_in_transit, sub: '物流配送', color: '#722ED1', route: 'shipments' },
      { title: '待处理发票', value: s.unpaid_invoices, sub: '财务', color: '#14C9C9', route: 'finance-invoices' },
    ]
  }, [summary])

  const orderColumns: ColumnsType<NonNullable<DashboardSummary['recent_orders']>[number]> = useMemo(() => [
    { title: '单号', dataIndex: 'order_no', key: 'order_no' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t) => (t === 'purchase' ? '采购' : '生产') },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => {
      const st = ORDER_STATUS[s]
      return <Tag color={st?.type === 'success' ? 'success' : st?.type === 'error' ? 'error' : 'default'}>{st?.label ?? s}</Tag>
    }},
    { title: '金额', dataIndex: 'amount', key: 'amount', render: (a) => (a ? `¥${Number(a).toLocaleString()}` : '—') },
  ], [])

  if (loading && !summary) {
    return (
      <PageShell>
        <div className="page-loading"><Spin size="large" /></div>
      </PageShell>
    )
  }

  return (
    <PageShell>
      <PageHeader
        title={greeting}
        subtitle={isScoped ? `正在查看 · ${scopeLabel}` : '今日全链路运营一览，优先处理待办事项'}
        extra={
          <Tag color={healthStatus === 'ok' ? 'success' : 'warning'}>
            后端 {formatHealthStatus(healthStatus)} · v{healthVersion}
          </Tag>
        }
      />
      <ListScopeBar />

      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        {kpis.map((k) => (
          <Col xs={12} sm={8} lg={4} key={k.title}>
            <GlassCard className="kpi-card-clickable" onClick={() => navigate(ROUTE_PATHS[k.route] ?? '/')}>
              <Text type="secondary">{k.title}</Text>
              <Title level={3} style={{ margin: '4px 0', color: k.color }}>{k.value}</Title>
              <Text type="secondary" style={{ fontSize: 12 }}>{k.sub}</Text>
            </GlassCard>
          </Col>
        ))}
      </Row>

      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <GlassCard>
            <Title level={5}>全链路管道</Title>
            {(summary?.pipeline ?? []).map((stage) => (
              <div key={stage.key} style={{ marginBottom: 12 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <Text>{stage.label}</Text>
                  <Button type="link" size="small" onClick={() => navigate(ROUTE_PATHS[PIPELINE_ROUTES[stage.key] ?? ''] ?? '/')}>
                    {stage.count}
                  </Button>
                </div>
                <Progress percent={Math.min(stage.count * 15, 100)} showInfo={false} status={stage.status === 'warning' ? 'exception' : 'active'} />
              </div>
            ))}
          </GlassCard>
        </Col>
        <Col xs={24} lg={12}>
          <GlassCard>
            <Title level={5}>最近订单</Title>
            <Table
              size="small"
              rowKey="id"
              pagination={false}
              columns={orderColumns}
              dataSource={summary?.recent_orders ?? []}
            />
          </GlassCard>
        </Col>
      </Row>
    </PageShell>
  )
}
