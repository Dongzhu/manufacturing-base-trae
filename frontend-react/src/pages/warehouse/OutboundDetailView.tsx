import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  Button,
  Descriptions,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Space,
  Spin,
  Tag,
  message,
} from 'antd'
import {
  getOutboundOrder,
  updateOutboundOrder,
  deleteOutboundOrder,
  confirmOutboundOrder,
  reviseOutboundOrder,
  OUTBOUND_STATUS,
  type OutboundOrder,
} from '@shared/api/warehouse'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { useBreakpoints } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const STATUS_COLOR: Record<string, string> = {
  draft: 'default',
  confirmed: 'success',
  shipped: 'processing',
}

export default function OutboundDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [order, setOrder] = useState<OutboundOrder | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [reviseOpen, setReviseOpen] = useState(false)
  const [reviseReason, setReviseReason] = useState('')
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getOutboundOrder(id)
      setOrder(res.data)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  const canEdit = order?.status === 'draft'
  const canConfirm = order?.status === 'draft'
  const canDelete = order?.status === 'draft'
  const canRevise = order?.status === 'confirmed'

  function openEdit() {
    if (!order) return
    form.setFieldsValue({
      quantity: order.quantity,
      lot_no: order.lot_no,
      remark: order.remark ?? '',
    })
    setEditOpen(true)
  }

  async function saveEdit() {
    if (!id) return
    setActing(true)
    try {
      const values = await form.validateFields()
      const res = await updateOutboundOrder(id, values)
      setOrder(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '保存失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleConfirm() {
    if (!id) return
    setActing(true)
    try {
      const res = await confirmOutboundOrder(id)
      setOrder(res.data)
      message.success('已确认出库，库存已扣减')
    } catch (e) {
      message.error(errMsg(e, '确认失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleDelete() {
    if (!id) return
    try {
      await deleteOutboundOrder(id)
      message.success('已删除')
      navigate('/warehouse/outbound')
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }

  async function handleRevise() {
    if (!id) return
    setActing(true)
    try {
      const res = await reviseOutboundOrder(id, reviseReason)
      setOrder(res.data)
      setReviseOpen(false)
      message.success('已退回草稿')
    } catch (e) {
      message.error(errMsg(e, '退回失败'))
    } finally {
      setActing(false)
    }
  }

  if (loading) {
    return (
      <PageShell>
        <Spin style={{ marginTop: 48, display: 'block' }} />
      </PageShell>
    )
  }

  if (!order) {
    return (
      <PageShell>
        <p>出库单不存在或加载失败</p>
      </PageShell>
    )
  }

  return (
    <PageShell>
      <PageHeader
        title={order.doc_no}
        tags={<Tag color={STATUS_COLOR[order.status] ?? 'default'}>{OUTBOUND_STATUS[order.status] ?? order.status}</Tag>}
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            <Button type="link" onClick={() => navigate('/warehouse/outbound')}>
              ← 返回
            </Button>
            {canEdit && <Button onClick={openEdit}>编辑</Button>}
            {canDelete && (
              <Popconfirm title="确认删除该出库单？" onConfirm={handleDelete}>
                <Button danger>删除</Button>
              </Popconfirm>
            )}
            {canRevise && <Button onClick={() => setReviseOpen(true)}>退回修正</Button>}
            {canConfirm && (
              <Button type="primary" loading={acting} onClick={handleConfirm}>
                确认出库
              </Button>
            )}
            {order.shipment_id && (
              <Button onClick={() => navigate(`/logistics/shipments/${order.shipment_id}`)}>
                关联发货单
              </Button>
            )}
          </Space>
        }
      />

      <GlassCard>
        <h3>出库信息</h3>
        <Descriptions bordered column={isMobile ? 1 : 2} style={{ marginTop: 12 }}>
          <Descriptions.Item label="出库单号">{order.doc_no}</Descriptions.Item>
          <Descriptions.Item label="状态">
            <Tag color={STATUS_COLOR[order.status] ?? 'default'}>{OUTBOUND_STATUS[order.status] ?? order.status}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="物料">{order.material_name ?? order.material_id}</Descriptions.Item>
          <Descriptions.Item label="仓库">{order.warehouse_id}</Descriptions.Item>
          <Descriptions.Item label="批次号">{order.lot_no}</Descriptions.Item>
          <Descriptions.Item label="数量">{order.quantity}</Descriptions.Item>
          <Descriptions.Item label="链路标识">{order.correlation_id}</Descriptions.Item>
          {order.project_id && <Descriptions.Item label="关联项目">{order.project_id}</Descriptions.Item>}
          {order.batch_id && <Descriptions.Item label="关联批次">{order.batch_id}</Descriptions.Item>}
          <Descriptions.Item label="备注">{order.remark ?? '-'}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{order.created_at?.slice(0, 19)}</Descriptions.Item>
        </Descriptions>
      </GlassCard>

      <EntityLinkagePanel correlationId={order.correlation_id} className="mt-section" />

      <Modal title="编辑出库单" open={editOpen} onCancel={() => setEditOpen(false)} onOk={saveEdit} confirmLoading={acting} width={480}>
        <Form form={form} layout="vertical">
          <Form.Item name="lot_no" label="批次号">
            <Input />
          </Form.Item>
          <Form.Item name="quantity" label="数量" rules={[{ required: true }]}>
            <InputNumber min={0.001} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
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
