import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Input, Popconfirm, Space, Spin, Tag, message } from 'antd'
import {
  INSPECTION_RESULT,
  deleteInspection,
  generateReport,
  getInspection,
  parseMeasurements,
  parseSchema,
  previewReport,
  reviseInspection,
  submitInspection,
  type QualityInspection,
} from '@shared/api/quality'
import { formatInspectionType } from '@shared/config/displayLabels'
import { DynamicSchemaForm } from '@/components/DynamicSchemaForm'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ReportActions } from '@/components/ReportActions'
import { ReportPreviewModal } from '@/components/ReportPreviewModal'
import { ReviseAction } from '@/components/ReviseAction'
import { useBreakpoints } from '@/hooks'

export default function InspectionDetailView() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [inspection, setInspection] = useState<QualityInspection | null>(null)
  const [measurements, setMeasurements] = useState<Record<string, unknown>>({})
  const [remark, setRemark] = useState('')
  const [generating, setGenerating] = useState(false)
  const [showPreview, setShowPreview] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')
  const [reportUrl, setReportUrl] = useState<string>()
  const [pdfReportUrl, setPdfReportUrl] = useState<string>()
  const [traceReloadToken, setTraceReloadToken] = useState(0)

  const schema = useMemo(() => parseSchema(inspection?.template), [inspection])
  const isPending = inspection?.result === 'pending'
  const canRevise = inspection?.result != null && inspection.result !== 'pending'
  const resultTag = useMemo(() => {
    const r = inspection?.result ?? 'pending'
    return INSPECTION_RESULT[r] ?? { label: r, type: 'default' as const }
  }, [inspection])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getInspection(id)
      setInspection(res.data)
      setMeasurements(parseMeasurements(res.data))
      setRemark(res.data.remark ?? '')
      setReportUrl(res.data.report_url)
      setPdfReportUrl(res.data.pdf_report_url)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    void load()
  }, [load])

  async function onSubmit() {
    try {
      const res = await submitInspection(id, { measurements, remark })
      setInspection(res.data)
      message.success('检验已提交')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '提交失败')
    }
  }

  async function handleRevise(reason: string) {
    try {
      const res = await reviseInspection(id, reason)
      setInspection(res.data)
      setMeasurements(parseMeasurements(res.data))
      message.success('已退回修正，可重新录入')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '修正失败')
    }
  }

  async function handleDelete() {
    try {
      await deleteInspection(id)
      message.success('已删除')
      navigate('/quality/inspections')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  async function onPreview() {
    try {
      setPreviewHtml(await previewReport(id))
      setShowPreview(true)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '预览失败')
    }
  }

  async function onGenerate() {
    setGenerating(true)
    try {
      const res = await generateReport(id)
      setReportUrl(res.data.report_url)
      setPdfReportUrl(res.data.pdf_report_url)
      message.success(res.data.pdf_report_url ? '版式报告已生成并备份' : '报告已生成并备份')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '生成失败')
    } finally {
      setGenerating(false)
    }
  }

  return (
    <PageShell>
      <PageHeader
        title={`检验详情 · ${inspection?.inspection_no ?? '…'}`}
        tags={
          <Space wrap>
            <Tag color={resultTag.type === 'success' ? 'success' : resultTag.type === 'error' ? 'error' : resultTag.type === 'warning' ? 'warning' : 'default'}>
              {resultTag.label}
            </Tag>
            <Tag>{formatInspectionType(inspection?.inspection_type ?? '')}</Tag>
            {inspection?.report_generated && <Tag color="success">报告已生成</Tag>}
            <EntityCapabilityTags entityKey="quality_inspections" />
          </Space>
        }
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            {isPending && (
              <Button type="primary" onClick={onSubmit}>
                提交检验
              </Button>
            )}
            {isPending && (
              <Popconfirm title="确认删除该检验单？" onConfirm={handleDelete}>
                <Button danger>删除</Button>
              </Popconfirm>
            )}
            {canRevise && <ReviseAction onRevise={handleRevise} />}
            <ReportActions
              disabled={isPending}
              generating={generating}
              reportUrl={reportUrl}
              pdfReportUrl={pdfReportUrl}
              onPreview={onPreview}
              onGenerate={onGenerate}
            />
            {inspection?.correlation_id && (
              <Button onClick={() => navigate(`/traceability?id=${inspection.correlation_id}`)}>全链路图谱</Button>
            )}
            <Button onClick={() => navigate(-1)}>← 返回</Button>
          </Space>
        }
      />
      <Spin spinning={loading}>
        <div className="detail-grid">
          <GlassCard>
            <h3>检验数据</h3>
            {schema ? (
              <DynamicSchemaForm schema={schema} value={measurements} onChange={setMeasurements} disabled={!isPending} />
            ) : (
              <p className="meta">无模板定义</p>
            )}
            <Input.TextArea placeholder="备注" value={remark} onChange={(e) => setRemark(e.target.value)} style={{ marginTop: 12 }} rows={3} disabled={!isPending} />
          </GlassCard>
        </div>
        {inspection?.correlation_id && (
          <>
            <TraceTimelinePanel
              correlationId={inspection.correlation_id}
              highlightEntityId={inspection.id}
              reloadToken={traceReloadToken}
            />
            <EntityLinkagePanel correlationId={inspection.correlation_id} className="mt-section" />
          </>
        )}
      </Spin>
      <ReportPreviewModal
        open={showPreview}
        html={previewHtml}
        title={`检验报告 · ${inspection?.inspection_no ?? ''}`}
        onClose={() => setShowPreview(false)}
      />
    </PageShell>
  )
}
