import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  Button, Descriptions, Form, Input, InputNumber, Modal, Space, Spin, Tag, message,
} from 'antd'
import {
  getProductionOrder, productionAction, PRODUCTION_STATUS, reportWork,
  reviseProductionOrder, updateProductionOrder, type ProductionOrder,
} from '@shared/api/production'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { traceUrl } from '@/utils/routeNavigation'

const TAG_COLOR: Record<string, string> = {
  default: 'default', info: 'processing', success: 'success', warning: 'warning', error: 'error',
}

const ACTION_MAP: Record<string, { key: string; label: string }[]> = {
  planned: [{ key: 'release', label: '下达' }],
  released: [{ key: 'start', label: '开工' }],
  in_progress: [
    { key: 'report', label: '报工' },
    { key: 'inspect', label: '送检' },
    { key: 'pause', label: '暂停' },
  ],
  paused: [{ key: 'resume', label: '恢复' }],
  quality_check: [{ key: 'complete', label: '完工' }],
  completed: [{ key: 'close', label: '关闭' }],
}

export default function ProductionOrderDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [editForm] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [order, setOrder] = useState<ProductionOrder | null>(null)
  const [reportOpen, setReportOpen] = useState(false)
  const [reportQty, setReportQty] = useState(1)
  const [traceReloadToken, setTraceReloadToken] = useState(0)
  const [editOpen, setEditOpen] = useState(false)

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getProductionOrder(id)
      setOrder(res.data)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => { void load() }, [load])

  const canEdit = order?.status === 'planned'
  const canRevise = ['released', 'in_progress', 'paused', 'quality_check'].includes(order?.status ?? '')
  const actions = useMemo(() => ACTION_MAP[order?.status ?? ''] ?? [], [order?.status])

  const doAction = async (key: string) => {
    if (key === 'report') {
      setReportOpen(true)
      return
    }
    if (!id) return
    setActing(true)
    try {
      const res = await productionAction(id, key)
      setOrder(res.data)
      message.success('操作成功')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '操作失败')
    } finally {
      setActing(false)
    }
  }

  const submitReport = async () => {
    if (!id) return
    setActing(true)
    try {
      await reportWork(id, { qty: reportQty })
      message.success('报工成功')
      setReportOpen(false)
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '报工失败')
    } finally {
      setActing(false)
    }
  }

  const openEdit = () => {
    editForm.setFieldsValue({
      planned_qty: order?.planned_qty ?? 1,
      remark: order?.remark ?? '',
    })
    setEditOpen(true)
  }

  const saveEdit = async () => {
    if (!id) return
    const values = await editForm.validateFields()
    setActing(true)
    try {
      const res = await updateProductionOrder(id, values)
      setOrder(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    } finally {
      setActing(false)
    }
  }

  const handleRevise = () => {
    let reason = ''
    Modal.confirm({
      title: '退回修正',
      content: <Input.TextArea rows={3} placeholder="修正原因（可选）" onChange={(e) => { reason = e.target.value }} />,
      onOk: async () => {
        if (!id) return
        setActing(true)
        try {
          const res = await reviseProductionOrder(id, reason || undefined)
          setOrder(res.data)
          message.success('已退回修正')
          await load()
        } catch (e) {
          message.error(e instanceof Error ? e.message : '修正失败')
        } finally {
          setActing(false)
        }
      },
    })
  }

  const statusMeta = order ? PRODUCTION_STATUS[order.status] : null

  return (
    <PageShell>
      <Spin spinning={loading}>
        {order && (
          <>
            <Button type="link" style={{ padding: 0, marginBottom: 8 }} onClick={() => navigate(-1)}>← 返回</Button>
            <PageHeader
              title={order.order_no}
              tags={<Tag color={statusMeta ? TAG_COLOR[statusMeta.type] : 'default'}>{statusMeta?.label ?? order.status}</Tag>}
              extra={(
                <Space wrap>
                  {canEdit && <Button onClick={openEdit}>编辑</Button>}
                  {canRevise && <Button loading={acting} onClick={handleRevise}>退回修正</Button>}
                  {actions.map((act) => (
                    <Button key={act.key} type="primary" loading={acting} onClick={() => void doAction(act.key)}>
                      {act.label}
                    </Button>
                  ))}
                  <Button onClick={() => navigate(traceUrl(order.correlation_id))}>全链路图谱</Button>
                </Space>
              )}
            />
            <GlassCard>
              <h3 style={{ marginTop: 0 }}>工单信息</h3>
              <Descriptions bordered column={{ xs: 1, sm: 2 }}>
                <Descriptions.Item label="产品">{order.product?.name}</Descriptions.Item>
                <Descriptions.Item label="计划/实际">{order.planned_qty} / {order.actual_qty}</Descriptions.Item>
                <Descriptions.Item label="链路标识">{order.correlation_id}</Descriptions.Item>
                {order.remark && <Descriptions.Item label="备注">{order.remark}</Descriptions.Item>}
              </Descriptions>
            </GlassCard>
            <TraceTimelinePanel
              correlationId={order.correlation_id}
              highlightEntityId={order.id}
              reloadToken={traceReloadToken}
            />
            <EntityLinkagePanel correlationId={order.correlation_id} className="mt-section" />
          </>
        )}
      </Spin>
      <Modal
        title="工序报工"
        open={reportOpen}
        onCancel={() => setReportOpen(false)}
        onOk={() => void submitReport()}
        confirmLoading={acting}
      >
        <InputNumber min={1} value={reportQty} onChange={(v) => setReportQty(v ?? 1)} style={{ width: '100%' }} />
      </Modal>
      <Modal
        title="编辑工单"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={() => void saveEdit()}
        confirmLoading={acting}
        destroyOnClose
      >
        <Form form={editForm} layout="vertical">
          <Form.Item name="planned_qty" label="计划数量" rules={[{ required: true }]}>
            <InputNumber min={1} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={3} placeholder="备注" />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
