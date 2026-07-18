import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button, Form, Input, Select, message } from 'antd'
import { listSalesOrders, createShipment } from '@shared/api/logistics'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { useWorkScope } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function ShipmentCreateView() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { ctx } = useWorkScope()
  const [form] = Form.useForm()
  const [submitting, setSubmitting] = useState(false)
  const [salesOrders, setSalesOrders] = useState<{ label: string; value: string }[]>([])

  useEffect(() => {
    listSalesOrders({ page: 1 })
      .then((res) =>
        setSalesOrders(
          res.data.items.map((o) => ({
            label: `${o.order_no} - ${o.customer?.name ?? ''}`,
            value: o.id,
          })),
        ),
      )
      .catch((e) => message.error(errMsg(e, '加载销售订单失败')))
  }, [])

  useEffect(() => {
    const soId = searchParams.get('sales_order_id')
    if (soId) form.setFieldValue('sales_order_id', soId)
  }, [searchParams, form])

  async function submit() {
    try {
      const values = await form.validateFields()
      setSubmitting(true)
      const res = await createShipment({
        sales_order_id: values.sales_order_id,
        carrier: values.carrier,
        tracking_no: values.tracking_no,
      })
      message.success('发货单已创建')
      navigate(`/logistics/shipments/${res.data.id}`)
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '创建失败'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <PageShell>
      <PageHeader
        title="新建发货单"
        subtitle="关联销售订单并填写承运信息，创建后进入物流跟踪"
        extra={
          <Button type="link" onClick={() => navigate(-1)}>
            ← 返回
          </Button>
        }
      />
      <GlassCard className="form-card--narrow">
        <Form
          form={form}
          layout="vertical"
          initialValues={{ carrier: '顺丰速运', tracking_no: '' }}
          style={{ maxWidth: 480 }}
        >
          <Form.Item name="sales_order_id" label="关联销售订单">
            <Select options={salesOrders} placeholder="选择销售订单" allowClear showSearch optionFilterProp="label" />
          </Form.Item>
          <Form.Item name="carrier" label="承运商">
            <Input placeholder="承运商" />
          </Form.Item>
          <Form.Item name="tracking_no" label="运单号">
            <Input placeholder="运单号" />
          </Form.Item>
          <Button type="primary" block loading={submitting} onClick={submit}>
            创建
          </Button>
        </Form>
        {ctx.correlation_id && (
          <p style={{ marginTop: 16, color: 'var(--text-secondary, #888)' }}>
            当前链路：{ctx.correlation_id}
          </p>
        )}
      </GlassCard>
    </PageShell>
  )
}
