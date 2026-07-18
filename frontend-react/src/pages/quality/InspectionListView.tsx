import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Modal, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  INSPECTION_RESULT,
  createInspection,
  deleteInspection,
  listInspections,
  listTemplates,
  parseSchema,
  type QualityInspection,
} from '@shared/api/quality'
import { DynamicSchemaForm } from '@/components/DynamicSchemaForm'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useBreakpoints, useWorkScope } from '@/hooks'

export default function InspectionListView() {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const { scopeParams, isScoped } = useWorkScope()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<QualityInspection[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [showCreate, setShowCreate] = useState(false)
  const [templates, setTemplates] = useState<{ label: string; value: string }[]>([])
  const [selectedTemplate, setSelectedTemplate] = useState<string | null>(null)
  const [measurements, setMeasurements] = useState<Record<string, unknown>>({})
  const [activeSchema, setActiveSchema] = useState<{ fields?: Array<{ key: string; type: string; label?: string; required?: boolean; min?: number; max?: number }> } | null>(null)

  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listInspections({ page: p, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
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

  async function handleDelete(row: QualityInspection) {
    try {
      await deleteInspection(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  async function openCreate() {
    const res = await listTemplates('IQC')
    const opts = res.data.map((t) => ({ label: t.template_name, value: t.id }))
    setTemplates(opts)
    if (opts.length) {
      setSelectedTemplate(opts[0].value)
      setActiveSchema(parseSchema(res.data[0]))
    }
    setMeasurements({})
    setShowCreate(true)
  }

  async function onTemplateChange(id: string) {
    setSelectedTemplate(id)
    const res = await listTemplates('IQC')
    setActiveSchema(parseSchema(res.data.find((t) => t.id === id)))
    setMeasurements({})
  }

  async function submit() {
    try {
      await createInspection({
        template_id: selectedTemplate ?? undefined,
        inspection_type: 'IQC',
        source_type: 'manual',
        source_id: '00000000-0000-0000-0000-000000000099',
        measurements,
        ...scopeParams,
      })
      message.success('检验单已创建')
      setShowCreate(false)
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建失败')
    }
  }

  const columns: ColumnsType<QualityInspection> = useMemo(
    () => [
      { title: '检验单号', dataIndex: 'inspection_no', width: 140 },
      { title: '类型', dataIndex: 'inspection_type', width: 80 },
      {
        title: '结果',
        dataIndex: 'result',
        width: 90,
        render: (result: string) => {
          const s = INSPECTION_RESULT[result] ?? { label: result, type: 'default' as const }
          return <Tag color={s.type === 'success' ? 'success' : s.type === 'error' ? 'error' : s.type === 'warning' ? 'warning' : 'default'}>{s.label}</Tag>
        },
      },
      { title: '缺陷数', dataIndex: 'defect_count', width: 80 },
      { title: '报告', dataIndex: 'report_generated', width: 70, render: (v: boolean) => (v ? '已生成' : '—') },
      { title: '检验时间', dataIndex: 'inspection_date', width: 160, render: (v: string) => v?.slice(0, 19) },
      {
        title: '操作',
        key: 'actions',
        width: 160,
        render: (_, row) => (
          <Space size={4}>
            <Button type="link" onClick={() => navigate(`/quality/inspections/${row.id}`)}>
              {row.result === 'pending' ? '录入' : '详情'}
            </Button>
            {row.result === 'pending' && (
              <Popconfirm title="确认删除该检验单？" onConfirm={() => handleDelete(row)}>
                <Button type="link" danger>
                  删除
                </Button>
              </Popconfirm>
            )}
          </Space>
        ),
      },
    ],
    [navigate],
  )

  return (
    <PageShell>
      <PageHeader
        title="质量检验"
        subtitle={isScoped ? '当前工作上下文内的检验记录' : 'IQC/IPQC 来料与过程检验管理'}
        tags={<EntityCapabilityTags entityKey="quality_inspections" />}
        extra={
          <Space wrap>
            <ListScopeBar />
            <ImportExportToolbar entity="quality_inspections" label="检验" onImported={load} />
            <Button onClick={() => navigate('/quality/templates')}>检验模板</Button>
            <Button type="primary" onClick={openCreate}>
              新建检验
            </Button>
          </Space>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !data.length ? (
          <EmptyHint title="暂无检验记录" description="创建检验单后可录入测量数据并生成报告" />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: isMobile ? 680 : undefined }}
            pagination={{
              current: page,
              total,
              onChange: (p) => {
                setPage(p)
              },
            }}
          />
        )}
      </GlassCard>
      <Modal
        title="新建检验"
        open={showCreate}
        onCancel={() => setShowCreate(false)}
        footer={null}
        width={isMobile ? '95%' : 520}
      >
        <Form layout="vertical">
          <Form.Item label="模板">
            <Select value={selectedTemplate ?? undefined} options={templates} onChange={onTemplateChange} />
          </Form.Item>
          {activeSchema && <DynamicSchemaForm schema={activeSchema} value={measurements} onChange={setMeasurements} />}
          <Button type="primary" block style={{ marginTop: 12 }} onClick={submit}>
            提交
          </Button>
        </Form>
      </Modal>
    </PageShell>
  )
}
