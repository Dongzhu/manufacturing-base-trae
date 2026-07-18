import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  Button,
  Descriptions,
  Input,
  Modal,
  Popconfirm,
  Space,
  Spin,
  Tag,
  Timeline,
  message,
} from 'antd'
import {
  getShipment,
  shipmentAction,
  confirmDelivery,
  updateShipment,
  reviseShipment,
  deleteShipment,
  previewShipmentReport,
  generateShipmentReport,
  SHIPMENT_STATUS,
  SHIPMENT_TRACK_DESC,
  SHIPMENT_ACTION_LABELS,
  type Shipment,
} from '@shared/api/logistics'
import { getTraceGraph } from '@shared/api/traceability'
import { graphNodeToTimelineEntry, type TraceTimelineEntry } from '@shared/config/traceEvents'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { ReportActions } from '@/components/ReportActions'
import { ReportPreviewModal } from '@/components/ReportPreviewModal'
import { TraceTimeline } from '@/components/TraceTimeline'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { useBreakpoints, useEntityReport } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const ACTION_MAP: Record<string, string[]> = {
  created: ['shipped'],
  shipped: ['in_transit'],
  in_transit: ['exception'],
  exception: ['in_transit'],
  delivered: ['closed'],
}

export default function ShipmentDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [shipment, setShipment] = useState<Shipment | null>(null)
  const [signer, setSigner] = useState('')
  const [editOpen, setEditOpen] = useState(false)
  const [editCarrier, setEditCarrier] = useState('')
  const [editTracking, setEditTracking] = useState('')
  const [reviseOpen, setReviseOpen] = useState(false)
  const [reviseReason, setReviseReason] = useState('')
  const [traceReloadToken, setTraceReloadToken] = useState(0)
  const [traceItems, setTraceItems] = useState<TraceTimelineEntry[]>([])

  const report = useEntityReport({
    preview: () => previewShipmentReport(shipment!.id),
    generate: () => generateShipmentReport(shipment!.id),
    previewTitle: () => `发货报告 · ${shipment?.shipment_no ?? ''}`,
    previewFilename: () => `${shipment?.shipment_no ?? 'shipment'}-report.html`,
    generateSuccessMessage: (hasPdf) => (hasPdf ? '发货版式报告已生成' : '发货报告已生成'),
  })

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getShipment(id)
      setShipment(res.data)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  useEffect(() => {
    if (!shipment?.correlation_id) return
    getTraceGraph(shipment.correlation_id)
      .then((res) =>
        setTraceItems(
          res.data.nodes
            .filter((n) => n.label !== '暂无关联节点')
            .map((n) => graphNodeToTimelineEntry(n)),
        ),
      )
      .catch(() => setTraceItems([]))
  }, [shipment?.correlation_id, traceReloadToken])

  const canEdit = shipment?.status === 'created'
  const canRevise = shipment?.status != null && ['shipped', 'in_transit', 'exception'].includes(shipment.status)
  const actions = useMemo(() => ACTION_MAP[shipment?.status ?? ''] ?? [], [shipment?.status])

  async function doAction(action: string) {
    if (!shipment) return
    try {
      const res = await shipmentAction(shipment.id, action)
      setShipment(res.data)
      message.success('操作成功')
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    }
  }

  async function submitSign() {
    if (!shipment || !signer.trim()) {
      message.warning('请填写签收人')
      return
    }
    try {
      await confirmDelivery(shipment.id, signer.trim())
      message.success('签收成功，已自动生成开票草稿')
      load()
    } catch (e) {
      message.error(errMsg(e, '签收失败'))
    }
  }

  function openEdit() {
    setEditCarrier(shipment?.carrier ?? '')
    setEditTracking(shipment?.tracking_no ?? '')
    setEditOpen(true)
  }

  async function saveEdit() {
    if (!shipment) return
    setActing(true)
    try {
      const res = await updateShipment(shipment.id, { carrier: editCarrier, tracking_no: editTracking })
      setShipment(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(errMsg(e, '保存失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleRevise() {
    if (!shipment) return
    setActing(true)
    try {
      const res = await reviseShipment(shipment.id, reviseReason)
      setShipment(res.data)
      setReviseOpen(false)
      message.success('已退回修正')
      load()
    } catch (e) {
      message.error(errMsg(e, '修正失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleDelete() {
    if (!shipment) return
    try {
      await deleteShipment(shipment.id)
      message.success('已删除')
      navigate('/logistics/shipments')
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }

  if (loading) {
    return (
      <PageShell>
        <Spin style={{ marginTop: 48, display: 'block' }} />
      </PageShell>
    )
  }

  if (!shipment) {
    return (
      <PageShell>
        <p>发货单不存在或加载失败</p>
      </PageShell>
    )
  }

  return (
    <PageShell>
      <PageHeader
        title={shipment.shipment_no}
        tags={<Tag color="blue">{SHIPMENT_STATUS[shipment.status] ?? shipment.status}</Tag>}
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            <Button type="link" onClick={() => navigate(-1)}>
              ← 返回
            </Button>
            {canEdit && <Button onClick={openEdit}>编辑</Button>}
            {canEdit && (
              <Popconfirm title="确认删除该发货单？" onConfirm={handleDelete}>
                <Button danger>删除</Button>
              </Popconfirm>
            )}
            {canRevise && (
              <Button onClick={() => setReviseOpen(true)}>退回修正</Button>
            )}
            {actions.map((a) => (
              <Button key={a} type="primary" onClick={() => doAction(a)}>
                {SHIPMENT_ACTION_LABELS[a] ?? SHIPMENT_STATUS[a] ?? a}
              </Button>
            ))}
            <ReportActions
              generating={report.generating}
              reportUrl={report.reportUrl}
              pdfReportUrl={report.pdfReportUrl}
              generateLabel="生成发货报告"
              onPreview={report.onPreview}
              onGenerate={report.onGenerate}
            />
            <Button onClick={() => navigate(traceUrl(shipment.correlation_id))}>
              全链路追溯
            </Button>
          </Space>
        }
      />

      <GlassCard>
        <h3>基本信息</h3>
        <Descriptions bordered column={isMobile ? 1 : 2} style={{ marginTop: 12 }}>
          <Descriptions.Item label="承运商">{shipment.carrier ?? '—'}</Descriptions.Item>
          <Descriptions.Item label="运单号">{shipment.tracking_no ?? '—'}</Descriptions.Item>
          <Descriptions.Item label="销售订单">{shipment.sales_order?.order_no ?? '—'}</Descriptions.Item>
          <Descriptions.Item label="链路标识">{shipment.correlation_id}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{shipment.created_at?.slice(0, 19) ?? '—'}</Descriptions.Item>
        </Descriptions>
      </GlassCard>

      <GlassCard className="mt-section">
        <h3>物流轨迹</h3>
        {shipment.tracks?.length ? (
          <Timeline
            style={{ marginTop: 16 }}
            items={shipment.tracks.map((t) => ({
              children: (
                <>
                  <strong>{SHIPMENT_STATUS[t.status] ?? t.status}</strong>
                  <div style={{ color: '#888' }}>{SHIPMENT_TRACK_DESC[t.status] ?? '状态已更新'}</div>
                  <div style={{ fontSize: 12, color: '#aaa' }}>{t.tracked_at?.slice(0, 19)}</div>
                </>
              ),
            }))}
          />
        ) : (
          <p style={{ color: '#888' }}>暂无轨迹记录</p>
        )}
      </GlassCard>

      <GlassCard className="mt-section">
        <h3>全链路追溯时间轴</h3>
        <TraceTimeline items={traceItems} highlightEntityId={shipment.id} />
      </GlassCard>

      {shipment.status === 'in_transit' && (
        <GlassCard className="mt-section">
          <h3>客户签收</h3>
          <Input
            value={signer}
            onChange={(e) => setSigner(e.target.value)}
            placeholder="签收人"
            style={{ maxWidth: 280, marginBottom: 12 }}
          />
          <Button type="primary" disabled={!signer.trim()} onClick={submitSign}>
            确认签收
          </Button>
        </GlassCard>
      )}

      <EntityLinkagePanel correlationId={shipment.correlation_id} className="mt-section" />

      <ContractRelatedPanel
        correlationId={shipment.correlation_id}
        referenceType="shipment"
        referenceId={shipment.id}
      />

      <ReportPreviewModal
        open={report.showPreview}
        html={report.previewHtml}
        title={report.previewTitle}
        filename={report.previewFilename}
        onClose={() => report.setShowPreview(false)}
      />

      <Modal
        title="编辑发货单"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={saveEdit}
        confirmLoading={acting}
      >
        <Input value={editCarrier} onChange={(e) => setEditCarrier(e.target.value)} placeholder="承运商" style={{ marginBottom: 12 }} />
        <Input value={editTracking} onChange={(e) => setEditTracking(e.target.value)} placeholder="运单号" />
      </Modal>

      <Modal
        title="退回修正"
        open={reviseOpen}
        onCancel={() => setReviseOpen(false)}
        onOk={handleRevise}
        confirmLoading={acting}
      >
        <Input.TextArea
          value={reviseReason}
          onChange={(e) => setReviseReason(e.target.value)}
          placeholder="修正原因"
          rows={3}
        />
      </Modal>
    </PageShell>
  )
}
