import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button, Form, InputNumber, Select, Space, message } from 'antd'
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons'
import { listCustomers, createSalesOrder } from '@shared/api/logistics'
import { listProducts } from '@shared/api/production'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { useWorkScope } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

interface LineItem {
  product_id?: string
  quantity: number
  unit_price: number
}

export default function SalesOrderCreateView() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { ctx, scopeParams } = useWorkScope()
  const [form] = Form.useForm<{ customer_id?: string; items: LineItem[] }>()
  const [submitting, setSubmitting] = useState(false)
  const [customers, setCustomers] = useState<{ label: string; value: string }[]>([])
  const [products, setProducts] = useState<{ label: string; value: string }[]>([])

  const items = Form.useWatch('items', form) ?? []
  const totalAmount = useMemo(
    () => items.reduce((sum: number, it: LineItem) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),
    [items],
  )

  useEffect(() => {
    Promise.all([listCustomers(), listProducts({ page: 1, page_size: 100 })])
      .then(([cust, prod]) => {
        setCustomers(cust.data.map((c) => ({ label: `${c.code} - ${c.name}`, value: c.id })))
        setProducts(prod.data.items.map((p) => ({ label: `${p.code} - ${p.name}`, value: p.id })))
      })
      .catch((e) => message.error(errMsg(e, '加载基础数据失败')))
  }, [])

  useEffect(() => {
    const customerId = searchParams.get('customer_id')
    if (customerId) form.setFieldValue('customer_id', customerId)
  }, [searchParams, form])

  async function submit() {
    try {
      const values = await form.validateFields()
      if (!values.customer_id) {
        message.warning('请选择客户')
        return
      }
      const validItems = (values.items ?? []).filter((it) => it.product_id && it.quantity > 0)
      if (!validItems.length) {
        message.warning('请添加至少一条明细')
        return
      }
      setSubmitting(true)
      const res = await createSalesOrder({
        customer_id: values.customer_id,
        items: validItems.map((it) => ({
          product_id: it.product_id!,
          quantity: it.quantity,
          unit_price: it.unit_price,
        })),
        ...scopeParams,
      })
      message.success('销售订单已创建')
      navigate(`/logistics/sales-orders/${res.data.id}`)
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
        title="新建销售订单"
        subtitle={`选择客户并填写明细 · 合计 ¥${totalAmount.toFixed(2)}`}
        extra={
          <Button type="link" onClick={() => navigate(-1)}>
            ← 返回
          </Button>
        }
      />
      <GlassCard>
        <Form
          form={form}
          layout="vertical"
          initialValues={{ items: [{ quantity: 1, unit_price: 0 }] }}
          style={{ maxWidth: 640 }}
        >
          <Form.Item name="customer_id" label="客户" rules={[{ required: true, message: '请选择客户' }]}>
            <Select options={customers} placeholder="选择客户" showSearch optionFilterProp="label" />
          </Form.Item>
          <Form.Item label="订单明细" required>
            <Form.List name="items">
              {(fields, { add, remove }) => (
                <>
                  {fields.map(({ key, name, ...rest }) => (
                    <Space key={key} align="baseline" style={{ display: 'flex', marginBottom: 8 }} wrap>
                      <Form.Item
                        {...rest}
                        name={[name, 'product_id']}
                        rules={[{ required: true, message: '选择产品' }]}
                        style={{ flex: 1, minWidth: 180 }}
                      >
                        <Select options={products} placeholder="产品" showSearch optionFilterProp="label" />
                      </Form.Item>
                      <Form.Item {...rest} name={[name, 'quantity']} rules={[{ required: true }]}>
                        <InputNumber min={1} placeholder="数量" style={{ width: 100 }} />
                      </Form.Item>
                      <Form.Item {...rest} name={[name, 'unit_price']} rules={[{ required: true }]}>
                        <InputNumber min={0} placeholder="单价" style={{ width: 120 }} />
                      </Form.Item>
                      {fields.length > 1 && (
                        <MinusCircleOutlined onClick={() => remove(name)} style={{ color: '#ff4d4f' }} />
                      )}
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add({ quantity: 1, unit_price: 0 })} block icon={<PlusOutlined />}>
                    添加明细
                  </Button>
                </>
              )}
            </Form.List>
          </Form.Item>
          <Button type="primary" block loading={submitting} onClick={submit}>
            创建销售订单
          </Button>
        </Form>
        {ctx.correlation_id && (
          <p style={{ marginTop: 16, color: '#888' }}>当前链路：{ctx.correlation_id}</p>
        )}
      </GlassCard>
    </PageShell>
  )
}
