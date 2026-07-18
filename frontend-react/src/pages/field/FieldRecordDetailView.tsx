import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Descriptions, Popconfirm, Space, Tag, message } from 'antd'
import {
  FIELD_STATUS,
  confirmFieldRecord,
  deleteFieldRecord,
  generateAcceptanceReport,
  getFieldRecord,
  previewAcceptanceReport,
  reviseFieldRecord,
  type FieldRecord,
} from '@shared/api/field'
import { getFieldModuleCapability } from '@shared/config/entityCapabilities'
import { getFieldModule } from '@shared/config/fieldModules'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ReportActions } from '@/components/ReportActions'
import { ReportPreviewModal } from '@/components/ReportPreviewModal'
import { ReviseAction } from '@/components/ReviseAction'
import { useBreakpoints } from '@/hooks'
import { fieldModulePaths } from './fieldPaths'

function detailFieldsForModule(moduleKey: string) {
  switch (moduleKey) {
    case 'delivery-receipts':
      return [
        { key: 'shipment_no', label: '发货单号' },
        { key: 'signer_name', label: '签收人' },
        { key: 'received_qty', label: '实收数量' },
        { key: 'discrepancy', label: '差异说明' },
      ]
    case 'installations':
      return [
        { key: 'technician', label: '安装工程师' },
        { key: 'location', label: '安装位置' },
        { key: 'debug_result', label: '调试结果' },
      ]
    case 'acceptances':
      return [
        { key: 'signoff_by', label: '验收签字人' },
        { key: 'acceptance_score', label: '验收得分' },
        { key: 'go_live_date', label: '上线日期' },
      ]
    case 'assets':
      return [
        { key: 'asset_name', label: '资产名称' },
        { key: 'asset_value', label: '资产原值' },
        { key: 'depreciation_years', label: '折旧年限' },
      ]
    default:
      return []
  }
}

interface FieldRecordDetailViewProps {
  moduleKey: string
  recordId: string
}

export function FieldRecordDetailView({ moduleKey, recordId }: FieldRecordDetailViewProps) {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const mod = getFieldModule(moduleKey)
  const cap = getFieldModuleCapability(moduleKey)
  const paths = fieldModulePaths(moduleKey)
  const detailFields = useMemo(() => detailFieldsForModule(moduleKey), [moduleKey])

  const [loading, setLoading] = useState(false)
  const [record, setRecord] = useState<FieldRecord | null>(null)
  const [generating, setGenerating] = useState(false)
  const [showPreview, setShowPreview] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')
  const [reportUrl, setReportUrl] = useState<string>()
  const [pdfReportUrl, setPdfReportUrl] = useState<string>()
  const [traceReloadToken, setTraceReloadToken] = useState(0)

  const canEdit = record && ['draft', 'planned', 'pending'].includes(record.status)
  const canDelete = record && ['draft', 'planned', 'pending', 'cancelled'].includes(record.status)
  const canConfirm =
    record &&
    (moduleKey === 'assets'
      ? record.status === 'draft'
      : ['draft', 'planned', 'pending', 'in_progress'].includes(record.status))
  const canRevise =
    record &&
    cap?.correct &&
    ['received', 'completed', 'accepted', 'active', 'confirmed'].includes(record.status)

  const confirmLabel = useMemo(() => {
    switch (moduleKey) {
      case 'delivery-receipts':
        return '确认签收'
      case 'installations':
        return '完成安装'
      case 'acceptances':
        return '验收通过'
      case 'assets':
        return '激活资产'
      default:
        return '确认'
    }
  }, [moduleKey])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getFieldRecord(moduleKey, recordId)
      setRecord(res.data)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [moduleKey, recordId])

  useEffect(() => {
    void load()
  }, [load])

  async function handleConfirm() {
    try {
      const res = await confirmFieldRecord(moduleKey, recordId)
      setRecord(res.data)
      message.success('已确认，下游环节已自动同步')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '确认失败')
    }
  }

  async function handleRevise(reason: string) {
    try {
      const res = await reviseFieldRecord(moduleKey, recordId, reason)
      setRecord(res.data)
      message.success('已退回草稿，可重新编辑后再次确认')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '修正失败')
    }
  }

  async function handleDelete() {
    try {
      await deleteFieldRecord(moduleKey, recordId)
      message.success('已删除')
      navigate(paths.list)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  async function onPreview() {
    try {
      setPreviewHtml(await previewAcceptanceReport(recordId))
      setShowPreview(true)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '预览失败')
    }
  }

  async function onGenerate() {
    setGenerating(true)
    try {
      const res = await generateAcceptanceReport(recordId)
      setReportUrl(res.data.report_url)
      setPdfReportUrl(res.data.pdf_file_id ? res.data.report_url : undefined)
      message.success(res.data.pdf_file_id ? '验收版式报告已生成' : '验收报告已生成')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '生成失败')
    } finally {
      setGenerating(false)
    }
  }

  return (
    <PageShell>
      <PageHeader
        title={`${mod.title} · ${record?.doc_no ?? '…'}`}
        tags={
          <Space wrap>
            {record && <Tag>{FIELD_STATUS[record.status] ?? record.status}</Tag>}
            {cap && <EntityCapabilityTags entityKey={cap.key} />}
          </Space>
        }
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            {canEdit && <Button onClick={() => navigate(paths.edit(recordId))}>编辑</Button>}
            {canDelete && (
              <Popconfirm title="确认删除该记录？" onConfirm={handleDelete}>
                <Button danger>删除</Button>
              </Popconfirm>
            )}
            {canRevise && <ReviseAction onRevise={handleRevise} />}
            {moduleKey === 'acceptances' && record && (
              <ReportActions
                generating={generating}
                reportUrl={reportUrl}
                pdfReportUrl={pdfReportUrl}
                previewLabel="预览验收报告"
                generateLabel="生成验收报告"
                onPreview={onPreview}
                onGenerate={onGenerate}
              />
            )}
            {canConfirm && (
              <Button type="primary" loading={loading} onClick={handleConfirm}>
                {confirmLabel}
              </Button>
            )}
            <Button onClick={() => navigate(paths.list)}>← 返回</Button>
          </Space>
        }
      />
      {record && (
        <GlassCard className="section">
          <h3>基本信息</h3>
          <Descriptions bordered column={isMobile ? 1 : 2} labelStyle={{ width: 120 }}>
            <Descriptions.Item label="单号">{record.doc_no}</Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag>{FIELD_STATUS[record.status] ?? record.status}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="链路标识">{record.correlation_id}</Descriptions.Item>
            {detailFields.map((f) => (
              <Descriptions.Item key={f.key} label={f.label}>
                {String(record[f.key] ?? '-')}
              </Descriptions.Item>
            ))}
            <Descriptions.Item label="备注">{record.remark ?? '-'}</Descriptions.Item>
            <Descriptions.Item label="创建时间">{record.created_at?.slice(0, 19)}</Descriptions.Item>
          </Descriptions>
        </GlassCard>
      )}
      {record?.correlation_id && (
        <>
          <TraceTimelinePanel
            correlationId={record.correlation_id}
            highlightEntityId={record.id}
            reloadToken={traceReloadToken}
          />
          <ContractRelatedPanel
            referenceType="field_document"
            referenceId={record.id}
            correlationId={record.correlation_id}
            projectId={record.project_id}
            batchId={record.batch_id}
          />
          <EntityLinkagePanel
            correlationId={record.correlation_id}
            projectId={record.project_id}
            batchId={record.batch_id}
            currentEntityId={record.id}
            className="mt-section"
          />
        </>
      )}
      <ReportPreviewModal
        open={showPreview}
        html={previewHtml}
        title={`验收报告 · ${record?.doc_no ?? ''}`}
        onClose={() => setShowPreview(false)}
      />
    </PageShell>
  )
}

export default FieldRecordDetailView
