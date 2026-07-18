import { useCallback, useEffect, useMemo, useRef, useState, useTransition } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Button, Card, Col, Input, Row, Select, Space, Spin, Statistic, Table, Tabs, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listContracts, getContractSummary, contractAction,
  CONTRACT_TYPES, CONTRACT_STATUS, CONTRACT_VIEWS, type Contract, type ContractView,
} from '@shared/api/contract'
import { STAGE_MAP, type ProcessStageKey } from '@shared/config/processFlow'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { WorkContextBar } from '@/components/WorkContextBar'
import { useBreakpoints, useWorkScope } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const STATUS_OPTIONS = Object.entries(CONTRACT_STATUS).map(([value, s]) => ({ label: s.label, value }))
const TYPE_OPTIONS = Object.entries(CONTRACT_TYPES).map(([value, label]) => ({ label, value }))

/** 简单的 300ms debounce hook（避免敲字触发请求） */
function useDebouncedValue<T>(value: T, delay = 300): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(t)
  }, [value, delay])
  return debounced
}

export default function ContractHubView() {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const { scopeParams, isScoped } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [summaryLoading, setSummaryLoading] = useState(false)
  const [data, setData] = useState<Contract[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [activeView, setActiveView] = useState<ContractView>('')
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebouncedValue(search, 300)
  const [statusFilter, setStatusFilter] = useState<string | undefined>()
  const [typeFilter, setTypeFilter] = useState<string | undefined>()
  const [summary, setSummary] = useState<Awaited<ReturnType<typeof getContractSummary>>['data'] | null>(null)
  const [, startTransition] = useTransition()

  // latest refs：load/loadSummary 不再因 filter 变化重建回调
  const filterRef = useRef({ activeView, debouncedSearch, statusFilter, typeFilter, scopeParams })
  filterRef.current = { activeView, debouncedSearch, statusFilter, typeFilter, scopeParams }

  const loadSummary = useCallback(async () => {
    setSummaryLoading(true)
    const { activeView: av, scopeParams: sp, statusFilter: sf } = filterRef.current
    try {
      const res = await getContractSummary({ view: av || undefined, ...sp, status: sf })
      setSummary(res.data)
    } catch {
      setSummary(null)
    } finally {
      setSummaryLoading(false)
    }
  }, [])

  const load = useCallback(async (p = page) => {
    setLoading(true)
    const { activeView: av, debouncedSearch: ds, statusFilter: sf, typeFilter: tf, scopeParams: sp } = filterRef.current
    try {
      const res = await listContracts({
        page: p,
        view: av || undefined,
        search: ds || undefined,
        status: sf,
        contract_type: tf,
        ...sp,
      })
      startTransition(() => {
        setData(res.data.items)
        setTotal(res.data.total)
      })
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 合并 summary + 列表的双 effect 为一个并行触发
  // 修复"切换 view 触发 2 个 effect + useScopeReload 三次请求"
  const lastKeyRef = useRef<string>('')
  useEffect(() => {
    const filtersKey = JSON.stringify({ activeView, debouncedSearch, statusFilter, typeFilter, scopeParams })
    const scopeChanged = lastKeyRef.current.split('|')[0] !== filtersKey
    lastKeyRef.current = `${filtersKey}|${page}`
    if (scopeChanged) setPage(1)
    void loadSummary()
    void load(scopeChanged ? 1 : page)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeView, debouncedSearch, statusFilter, typeFilter, scopeParams, page])

  const handleAction = useCallback(async (c: Contract, action: 'submit' | 'sign' | 'execute' | 'complete' | 'terminate') => {
    try {
      await contractAction(c.id, action)
      message.success('操作成功')
      void load()
      void loadSummary()
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    }
  }, [load, loadSummary])

  const columns = useMemo<ColumnsType<Contract>>(() => [
    {
      title: '合同编号',
      dataIndex: 'contract_no',
      render: (no, r) => <Button type="link" onClick={() => navigate(`/contracts/${r.id}`)}>{no}</Button>,
    },
    { title: '标题', dataIndex: 'title', ellipsis: true },
    { title: '类型', dataIndex: 'contract_type', width: 100, render: (t: string) => CONTRACT_TYPES[t] ?? t },
    {
      title: '工序',
      dataIndex: 'stage',
      width: 100,
      render: (s?: string) => (s ? STAGE_MAP[s as ProcessStageKey]?.label ?? s : '-'),
    },
    { title: '签约方', dataIndex: 'party_name', ellipsis: true },
    { title: '货品', dataIndex: 'material_name', ellipsis: true, render: (v?: string) => v || '-' },
    { title: '金额', dataIndex: 'total_amount', width: 110, render: (v: number) => `¥${v.toLocaleString()}` },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (s: string) => {
        const st = CONTRACT_STATUS[s] ?? { label: s }
        return <Tag>{st.label}</Tag>
      },
    },
    {
      title: '操作',
      key: 'actions',
      width: 240,
      render: (_, r) => (
        <Space size={4} wrap>
          {r.status === 'draft' && <Button size="small" onClick={() => void handleAction(r, 'submit')}>提交</Button>}
          {r.status === 'pending' && <Button size="small" type="primary" onClick={() => void handleAction(r, 'sign')}>签署</Button>}
          {r.status === 'signed' && <Button size="small" onClick={() => void handleAction(r, 'execute')}>执行</Button>}
          {r.status === 'executing' && <Button size="small" onClick={() => void handleAction(r, 'complete')}>完成</Button>}
          {['draft', 'pending', 'signed', 'executing'].includes(r.status) && (
            <Button size="small" danger onClick={() => void handleAction(r, 'terminate')}>终止</Button>
          )}
          <Button size="small" type="link" onClick={() => navigate(traceUrl(r.correlation_id))}>追溯</Button>
        </Space>
      ),
    },
  ], [navigate, handleAction])

  const dimensionItems = useMemo(() => {
    if (!summary?.dimensions) return []
    if (activeView === '') return summary.dimensions.project ?? []
    return summary.dimensions[activeView] ?? []
  }, [activeView, summary])

  return (
    <PageShell>
      <PageHeader
        title="合同管理"
        subtitle="以项目、货品、工序、财务多维度统一管理全链路合同"
        extra={<EntityCapabilityTags entityKey="contracts" />}
      />
      {isScoped && <WorkContextBar />}
      <Tabs
        activeKey={activeView}
        onChange={(k) => { setActiveView(k as ContractView); setPage(1) }}
        items={CONTRACT_VIEWS.map((v) => ({ key: v.key, label: v.label }))}
        style={{ marginBottom: 16 }}
      />
      <Spin spinning={summaryLoading}>
        {summary && (
          <Row gutter={[12, 12]} className="mb-section">
            <Col xs={12} sm={6}><Card size="small"><Statistic title="合同总数" value={summary.total} /></Card></Col>
            <Col xs={12} sm={6}><Card size="small"><Statistic title="待签/草稿" value={(summary.by_status?.draft ?? 0) + (summary.by_status?.pending ?? 0)} /></Card></Col>
            <Col xs={12} sm={6}><Card size="small"><Statistic title="执行中" value={(summary.by_status?.signed ?? 0) + (summary.by_status?.executing ?? 0)} /></Card></Col>
            <Col xs={12} sm={6}><Card size="small"><Statistic title="已完成" value={summary.by_status?.completed ?? 0} /></Card></Col>
          </Row>
        )}
        {dimensionItems.length > 0 && activeView && (
          <GlassCard className="mb-section">
            <h4>维度概览</h4>
            <Space wrap>
              {dimensionItems.map((item) => (
                <Button key={item.key} type="text">
                  <strong>{item.label}</strong> · {item.count} 份 · ¥{item.total_amount.toLocaleString()}
                </Button>
              ))}
            </Space>
          </GlassCard>
        )}
      </Spin>
      <GlassCard>
        <Space wrap className="mb-12">
          <Input
            placeholder="搜索编号/标题/签约方/货品"
            allowClear
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ minWidth: 200 }}
          />
          <Select placeholder="状态" allowClear style={{ width: 120 }} options={STATUS_OPTIONS} value={statusFilter} onChange={setStatusFilter} />
          <Select placeholder="类型" allowClear style={{ width: 130 }} options={TYPE_OPTIONS} value={typeFilter} onChange={setTypeFilter} />
          <Button onClick={() => { setPage(1); void load(1) }}>查询</Button>
          <ImportExportToolbar entity="contracts" label="合同" importable={false} exportParams={scopeParams} onImported={() => void load()} />
          <Button type="primary" onClick={() => navigate('/contracts/create')}>新建合同</Button>
        </Space>
        {!loading && !data.length ? (
          <EmptyHint
            title="暂无合同"
            description="业务单据审批/确认后将自动生成合同草稿，也可手动新建"
            action={<Button type="primary" onClick={() => navigate('/contracts/create')}>新建合同</Button>}
          />
        ) : (
          <Table
            rowKey="id"
            loading={loading}
            columns={columns}
            dataSource={data}
            scroll={{ x: isMobile ? 960 : 960, y: 520 }}
            pagination={{ current: page, pageSize: 20, total, onChange: (p) => setPage(p) }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
