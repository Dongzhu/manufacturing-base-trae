import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  Button,
  Descriptions,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  message,
} from 'antd'
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import {
  getSalesOrder,
  salesOrderAction,
  updateSalesOrder,
  deleteSalesOrder,
  SALES_ORDER_STATUS,
  SALES_ORDER_ACTION_LABELS,
  type SalesOrder,
  type SalesOrderItem,
} from '@shared/api/logistics'
import { listProducts } from '@shared/api/production'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { ApprovalHistoryPanel } from '@/components/ApprovalHistoryPanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { useBreakpoints } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const ACTION_MAP: Record<string, string[]> = {
  draft: ['confirm', 'cancel'],
  confirmed: ['ship', 'cancel'],
  shipped: ['close'],
}

interface EditLineItem {
  product_id?: string
  quantity: number
  unit_price: number
}

export default function SalesOrderDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [order, setOrder] = useState<SalesOrder | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [productOptions, setProductOptions] = useState<{ label: string; value: string }[]>([])
  const [form] = Form.useForm<{ remark: string; items: EditLineItem[] }>()

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getSalesOrder(id)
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
  const canDelete = order?.status === 'draft'
  const canCreateShipment = order?.status === 'confirmed' || order?.status === 'shipped'
  const actions = useMemo(() => ACTION_MAP[order?.status ?? ''] ?? [], [order?.status])

  const itemColumns: ColumnsType<SalesOrderItem> = [
    { title: '产品', key: 'product', render: (_, r) => r.product?.name ?? r.product_id },
    { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 80 },
    { title: '单价', key: 'unit_price', width: 100, render: (_, r) => `¥${r.unit_price.toFixed(2)}` },
    { title: '金额', key: 'amount', width: 100, render: (_, r) => `¥${r.amount.toFixed(2)}` },
  ]

  async function doAction(action: string) {
    if (!order) return
    setActing(true)
    try {
      const res = await salesOrderAction(order.id, action)
      setOrder(res.data)
      message.success('操作成功')
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    } finally {
      setActing(false)
    }
  }

  async function openEdit() {
    const prod = await listProducts({ page: 1, page_size: 100 })
    setProductOptions(prod.data.items.map((p) => ({ label: `${p.code} - ${p.name}`, value: p.id })))
    form.setFieldsValue({
      remark: order?.remark ?? '',
      items: order?.items?.length
        ? order.items.map((it) => ({
            product_id: it.product_id,
            quantity: it.quantity,
            unit_price: it.unit_price,
          }))
        : [{ quantity: 1, unit_price: 0 }],
    })
    setEditOpen(true)
  }

  async function saveEdit() {
    if (!id) return
    try {
      const values = await form.validateFields()
      const validItems = (values.items ?? []).filter((it) => it.product_id && it.quantity > 0)
      if (!validItems.length) {
        message.warning('请添加至少一条明细')
        return
      }
      setActing(true)
      const res = await updateSalesOrder(id, {
        remark: values.remark,
        items: validItems.map((it) => ({
          product_id: it.product_id!,
          quantity: it.quantity,
          unit_price: it.unit_price,
        })),
      })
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

  async function handleDelete() {
    if (!id) return
    try {
      await deleteSalesOrder(id)
      message.success('已删除')
      navigate('/logistics/sales-orders')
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

  if (!order) {
    return (
      <PageShell>
        <p>销售订单不存在或加载失败</p>
      </PageShell>
    )
  }

  return (
    <PageShell>
      <PageHeader
        title={order.order_no}
        tags={<Tag color="blue">{SALES_ORDER_STATUS[order.status] ?? order.status}</Tag>}
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            <Button type="link" onClick={() => navigate(-1)}>
              ← 返回
            </Button>
            {canEdit && <Button onClick={openEdit}>编辑</Button>}
            {canDelete && (
              <Popconfirm title="确认删除该销售订单？" onConfirm={handleDelete}>
                <Button danger>删除</Button>
              </Popconfirm>
            )}
            {actions.map((action) => (
              <Button
                key={action}
                type={action === 'cancel' ? 'default' : 'primary'}
                loading={acting}
                onClick={() => doAction(action)}
              >
                {SALES_ORDER_ACTION_LABELS[action] ?? action}
              </Button>
            ))}
            {canCreateShipment && (
              <Button
                type="primary"
                ghost
                onClick={() => navigate(`/logistics/shipments/create?sales_order_id=${order.id}`)}
              >
                创建发货
              </Button>
            )}
            <Button onClick={() => navigate(traceUrl(order.correlation_id))}>
              全链路追溯
            </Button>
          </Space>
        }
      />

      <GlassCard>
        <h3>基本信息</h3>
        <Descriptions bordered column={isMobile ? 1 : 2} style={{ marginTop: 12 }}>
          <Descriptions.Item label="客户">{order.customer?.name ?? '—'}</Descriptions.Item>
          <Descriptions.Item label="金额">¥{order.total_amount.toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="链路标识">{order.correlation_id}</Descriptions.Item>
          <Descriptions.Item label="备注">{order.remark ?? '—'}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{order.created_at?.slice(0, 19) ?? '—'}</Descriptions.Item>
        </Descriptions>
      </GlassCard>

      <GlassCard className="mt-section">
        <h3>订单明细</h3>
        {order.items?.length ? (
          <Table rowKey="id" columns={itemColumns} dataSource={order.items} pagination={false} scroll={{ x: 480 }} style={{ marginTop: 12 }} />
        ) : (
          <EmptyHint title="暂无明细" description="该订单尚未添加产品行" />
        )}
      </GlassCard>

      <EntityLinkagePanel correlationId={order.correlation_id} projectId={order.project_id} batchId={order.batch_id} currentEntityId={order.id} className="mt-section" />
      <TraceTimelinePanel correlationId={order.correlation_id} highlightEntityId={order.id} />
      <ContractRelatedPanel correlationId={order.correlation_id} referenceType="sales_order" referenceId={order.id} />
      <ApprovalHistoryPanel entityType="sales_order" entityId={order.id} />

      <Modal
        title="编辑销售订单"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={saveEdit}
        confirmLoading={acting}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item label="订单明细" required>
            <Form.List name="items">
              {(fields, { add, remove }) => (
                <>
                  {fields.map(({ key, name, ...rest }) => (
                    <Space key={key} align="baseline" style={{ display: 'flex', marginBottom: 8 }} wrap>
                      <Form.Item {...rest} name={[name, 'product_id']} rules={[{ required: true }]} style={{ minWidth: 180 }}>
                        <Select options={productOptions} placeholder="产品" showSearch optionFilterProp="label" />
                      </Form.Item>
                      <Form.Item {...rest} name={[name, 'quantity']} rules={[{ required: true }]}>
                        <InputNumber min={1} placeholder="数量" />
                      </Form.Item>
                      <Form.Item {...rest} name={[name, 'unit_price']} rules={[{ required: true }]}>
                        <InputNumber min={0} placeholder="单价" />
                      </Form.Item>
                      {fields.length > 1 && <MinusCircleOutlined onClick={() => remove(name)} style={{ color: '#ff4d4f' }} />}
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add({ quantity: 1, unit_price: 0 })} block icon={<PlusOutlined />}>
                    添加明细
                  </Button>
                </>
              )}
            </Form.List>
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
