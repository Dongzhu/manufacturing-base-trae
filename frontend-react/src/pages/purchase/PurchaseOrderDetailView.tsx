import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons'
import {
  Button, Descriptions, Form, Input, InputNumber, Modal, Select, Space, Spin, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  getOrder, listMaterials, orderAction, ORDER_STATUS, revisePurchaseOrder,
  previewPurchaseReport, generatePurchaseReport,
  updateOrder, type PurchaseOrder, type PurchaseOrderItem,
} from '@shared/api/purchase'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { ReportActions } from '@/components/ReportActions'
import { ReportPreviewModal } from '@/components/ReportPreviewModal'
import { useEntityReport } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

const TAG_COLOR: Record<string, string> = {
  default: 'default', info: 'processing', success: 'success', warning: 'warning', error: 'error',
}

const ACTION_MAP: Record<string, { key: string; label: string; danger?: boolean }[]> = {
  draft: [{ key: 'submit', label: '提交审批' }],
  submitted: [{ key: 'approve', label: '审批通过' }, { key: 'reject', label: '驳回', danger: true }],
  approved: [{ key: 'ship', label: '确认发货' }],
  shipped: [{ key: 'receive', label: '确认收货' }],
  received: [{ key: 'close', label: '关闭订单' }],
  rejected: [{ key: 'cancel', label: '取消', danger: true }],
}

type EditItem = { material_id?: string; quantity: number; unit_price: number; lot_no?: string }

export default function PurchaseOrderDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [editForm] = Form.useForm<{ remark?: string; items: EditItem[] }>()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [order, setOrder] = useState<PurchaseOrder | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [materialOptions, setMaterialOptions] = useState<{ label: string; value: string }[]>([])
  const [traceReloadToken, setTraceReloadToken] = useState(0)

  const report = useEntityReport({
    preview: () => previewPurchaseReport(order!.id),
    generate: () => generatePurchaseReport(order!.id),
    previewTitle: () => `采购报告 · ${order?.order_no ?? ''}`,
    previewFilename: () => `${order?.order_no ?? 'purchase'}-report.html`,
    generateSuccessMessage: (hasPdf) => (hasPdf ? '采购版式报告已生成' : '采购报告已生成'),
  })

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getOrder(id)
      setOrder(res.data)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => { void load() }, [load])

  const canEdit = ['draft', 'rejected'].includes(order?.status ?? '')
  const canRevise = ['submitted', 'approved', 'rejected', 'shipped'].includes(order?.status ?? '')
  const actions = ACTION_MAP[order?.status ?? ''] ?? []

  const editItems = Form.useWatch('items', editForm) ?? []
  const editTotal = useMemo(
    () => editItems.reduce((sum: number, it: EditItem) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),
    [editItems],
  )

  const doAction = async (action: string) => {
    if (!id) return
    setActing(true)
    try {
      const res = await orderAction(id, action)
      setOrder(res.data)
      message.success('操作成功')
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '操作失败')
    } finally {
      setActing(false)
    }
  }

  const openEdit = async () => {
    const mats = await listMaterials({ page: 1, page_size: 100 })
    setMaterialOptions(mats.data.items.map((m) => ({ label: `${m.code} - ${m.name}`, value: m.id })))
    editForm.setFieldsValue({
      remark: order?.remark ?? '',
      items: (order?.items ?? []).length
        ? order!.items!.map((it) => ({
            material_id: it.material_id, quantity: it.quantity,
            unit_price: it.unit_price, lot_no: it.lot_no ?? '',
          }))
        : [{ quantity: 1, unit_price: 0, lot_no: '' }],
    })
    setEditOpen(true)
  }

  const saveEdit = async () => {
    if (!id) return
    const values = await editForm.validateFields()
    const validItems = (values.items ?? []).filter((it) => it.material_id && it.quantity > 0)
    if (!validItems.length) {
      message.warning('请添加至少一条明细')
      return
    }
    setActing(true)
    try {
      const res = await updateOrder(id, {
        remark: values.remark,
        items: validItems.map((it) => ({
          material_id: it.material_id!,
          quantity: it.quantity,
          unit_price: it.unit_price,
          lot_no: it.lot_no || undefined,
        })),
      })
      setOrder(res.data)
      setEditOpen(false)
      message.success('已保存')
      await load()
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
          const res = await revisePurchaseOrder(id, reason || undefined)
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

  const itemColumns: ColumnsType<PurchaseOrderItem> = [
    { title: '物料', key: 'material', render: (_, r) => r.material?.name ?? r.material_id },
    { title: '数量', dataIndex: 'quantity', width: 80 },
    { title: '单价', dataIndex: 'unit_price', width: 100, render: (v: number) => `¥${v}` },
    { title: '金额', dataIndex: 'amount', width: 100, render: (v: number) => `¥${v.toFixed(2)}` },
  ]

  const statusMeta = order ? ORDER_STATUS[order.status] : null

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
                  {canEdit && <Button onClick={() => void openEdit()}>编辑</Button>}
                  {canRevise && (
                    <Button loading={acting} onClick={handleRevise}>退回修正</Button>
                  )}
                  <ReportActions
                    generating={report.generating}
                    reportUrl={report.reportUrl}
                    pdfReportUrl={report.pdfReportUrl}
                    generateLabel="生成采购报告"
                    onPreview={() => void report.onPreview()}
                    onGenerate={() => void report.onGenerate()}
                  />
                  {actions.map((act) => (
                    <Button
                      key={act.key}
                      type="primary"
                      danger={act.danger}
                      loading={acting}
                      onClick={() => void doAction(act.key)}
                    >
                      {act.label}
                    </Button>
                  ))}
                  <Button onClick={() => navigate(traceUrl(order.correlation_id))}>全链路图谱</Button>
                </Space>
              )}
            />
            <GlassCard>
              <h3 style={{ marginTop: 0 }}>基本信息</h3>
              <Descriptions bordered column={{ xs: 1, sm: 2 }}>
                <Descriptions.Item label="供应商">{order.supplier?.name}</Descriptions.Item>
                <Descriptions.Item label="金额">¥{order.total_amount.toFixed(2)}</Descriptions.Item>
                <Descriptions.Item label="链路标识">{order.correlation_id}</Descriptions.Item>
                <Descriptions.Item label="创建时间">{order.created_at?.slice(0, 19)}</Descriptions.Item>
                {order.remark && <Descriptions.Item label="备注" span={2}>{order.remark}</Descriptions.Item>}
              </Descriptions>
            </GlassCard>
            <div style={{ marginTop: 16 }}>
              <GlassCard>
                <h3 style={{ marginTop: 0 }}>订单明细</h3>
                {order.items?.length ? (
                  <Table rowKey="id" columns={itemColumns} dataSource={order.items} pagination={false} scroll={{ x: 480 }} />
                ) : (
                  <EmptyHint title="暂无明细" description="该采购单尚未添加物料行" />
                )}
              </GlassCard>
            </div>
            <TraceTimelinePanel
              correlationId={order.correlation_id}
              highlightEntityId={order.id}
              reloadToken={traceReloadToken}
            />
            <ContractRelatedPanel
              referenceType="purchase_order"
              referenceId={order.id}
              correlationId={order.correlation_id}
              stage="procurement"
            />
            <EntityLinkagePanel correlationId={order.correlation_id} className="mt-section" />
          </>
        )}
      </Spin>
      <ReportPreviewModal
        open={report.showPreview}
        html={report.previewHtml}
        title={report.previewTitle}
        filename={report.previewFilename}
        onClose={() => report.setShowPreview(false)}
      />
      <Modal
        title="编辑采购单"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={() => void saveEdit()}
        width={640}
        confirmLoading={acting}
        destroyOnClose
      >
        <Form form={editForm} layout="vertical">
          <Form.Item name="remark"><Input.TextArea rows={2} placeholder="备注" /></Form.Item>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <Space key={key} align="baseline" wrap style={{ display: 'flex', marginBottom: 8 }}>
                    <Form.Item {...rest} name={[name, 'material_id']} rules={[{ required: true }]}>
                      <Select showSearch optionFilterProp="label" placeholder="物料" options={materialOptions} style={{ minWidth: 180 }} />
                    </Form.Item>
                    <Form.Item {...rest} name={[name, 'quantity']} rules={[{ required: true }]}>
                      <InputNumber min={0.001} placeholder="数量" />
                    </Form.Item>
                    <Form.Item {...rest} name={[name, 'unit_price']}>
                      <InputNumber min={0} placeholder="单价" />
                    </Form.Item>
                    <MinusCircleOutlined onClick={() => remove(name)} />
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add({ quantity: 1, unit_price: 0, lot_no: '' })} icon={<PlusOutlined />}>添加明细</Button>
              </>
            )}
          </Form.List>
          <p style={{ marginTop: 12, fontWeight: 600 }}>合计：¥{editTotal.toFixed(2)}</p>
        </Form>
      </Modal>
    </PageShell>
  )
}
