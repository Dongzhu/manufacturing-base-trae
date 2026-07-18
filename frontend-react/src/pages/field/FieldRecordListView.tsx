import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Popconfirm, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { FIELD_STATUS, deleteFieldRecord, listFieldRecords, type FieldRecord } from '@shared/api/field'
import { capabilityTags, getFieldModuleCapability } from '@shared/config/entityCapabilities'
import { getFieldModule } from '@shared/config/fieldModules'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useBreakpoints, useWorkScope } from '@/hooks'
import { fieldModulePaths } from './fieldPaths'

const statusColor: Record<string, string> = {
  draft: 'default',
  planned: 'default',
  pending: 'warning',
  in_progress: 'processing',
  confirmed: 'success',
  completed: 'success',
  passed: 'success',
  active: 'success',
}

interface FieldRecordListViewProps {
  moduleKey: string
}

export function FieldRecordListView({ moduleKey }: FieldRecordListViewProps) {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const { scopeParams } = useWorkScope()
  const mod = getFieldModule(moduleKey)
  const cap = getFieldModuleCapability(moduleKey)
  const paths = fieldModulePaths(moduleKey)
  const capTags = cap ? capabilityTags(cap) : []

  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<FieldRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  // latest refs
  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams
  const moduleKeyRef = useRef(moduleKey)
  moduleKeyRef.current = moduleKey

  const load = useCallback(async (p = page) => {
    if (!moduleKeyRef.current) return
    setLoading(true)
    try {
      const res = await listFieldRecords(moduleKeyRef.current, { page: p, page_size: 20, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page])

  // 单一 effect 入口，修复双触发瀑布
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

  const handleDelete = useCallback(async (row: FieldRecord) => {
    try {
      await deleteFieldRecord(moduleKeyRef.current, row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }, [load])

  const columns: ColumnsType<FieldRecord> = useMemo(
    () => [
      { title: '单号', dataIndex: 'doc_no', minWidth: 150 },
      {
        title: '状态',
        dataIndex: 'status',
        width: 100,
        render: (status: string) => (
          <Tag color={statusColor[status] ?? 'default'}>{FIELD_STATUS[status] ?? status}</Tag>
        ),
      },
      {
        title: '链路标识',
        dataIndex: 'correlation_id',
        width: 120,
        ellipsis: true,
        render: (v: string) => (v ? `${v.slice(0, 8)}…` : '-'),
      },
      {
        title: '创建时间',
        dataIndex: 'created_at',
        width: 160,
        render: (v: string) => v?.slice(0, 19) ?? '-',
      },
      {
        title: '操作',
        key: 'actions',
        width: 220,
        render: (_, row) => (
          <Space size={4}>
            <Button type="link" onClick={() => navigate(paths.detail(row.id))}>详情</Button>
            {['draft', 'planned', 'pending'].includes(row.status) && (
              <Button type="link" onClick={() => navigate(paths.edit(row.id))}>编辑</Button>
            )}
            {['draft', 'planned', 'pending', 'cancelled'].includes(row.status) && (
              <Popconfirm title="确认删除该记录？" onConfirm={() => void handleDelete(row)}>
                <Button type="link" danger>删除</Button>
              </Popconfirm>
            )}
          </Space>
        ),
      },
    ],
    [navigate, paths, handleDelete],
  )

  return (
    <PageShell>
      <PageHeader
        title={mod.title}
        subtitle={mod.description}
        tags={
          capTags.length ? (
            <Space size={8} wrap>
              {capTags.map((tag) => (
                <Tag key={tag} bordered={false}>{tag}</Tag>
              ))}
            </Space>
          ) : undefined
        }
        extra={
          <Space wrap>
            <ListScopeBar />
            {cap?.data_io_key && (
              <ImportExportToolbar
                entity={cap.data_io_key}
                label={mod.title}
                importable={cap.import}
                exportable={cap.export}
                exportParams={scopeParams}
                onImported={load}
              />
            )}
            <Button type="primary" onClick={() => navigate(paths.create)}>新建</Button>
          </Space>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !data.length ? (
          <EmptyHint
            title="暂无记录"
            description={`点击右上角新建${mod.title}记录`}
            action={<Button type="primary" onClick={() => navigate(paths.create)}>新建</Button>}
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: isMobile ? 720 : 720, y: 520 }}
            pagination={{ current: page, total, onChange: (p) => setPage(p) }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}

export default FieldRecordListView
