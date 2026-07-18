import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Input, InputNumber, Select, message } from 'antd'
import { createProductionOrder, listBOMs, listProducts } from '@shared/api/production'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useWorkScope } from '@/hooks'

export default function ProductionOrderCreateView() {
  const navigate = useNavigate()
  const { scopeParams } = useWorkScope()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [productOptions, setProductOptions] = useState<{ label: string; value: string }[]>([])
  const [bomOptions, setBomOptions] = useState<{ label: string; value: string }[]>([])

  useEffect(() => {
    void listProducts({ page: 1, page_size: 100 }).then((res) => {
      setProductOptions(res.data.items.map((p) => ({ label: `${p.code} - ${p.name}`, value: p.id })))
    }).catch((e) => message.error(e instanceof Error ? e.message : '加载产品失败'))
  }, [])

  const onProductChange = async (productId: string) => {
    form.setFieldValue('bom_id', undefined)
    setBomOptions([])
    if (!productId) return
    try {
      const res = await listBOMs(productId)
      const opts = res.data.filter((b) => b.is_active).map((b) => ({ label: `物料清单 v${b.version}`, value: b.id }))
      setBomOptions(opts)
      if (opts.length) form.setFieldValue('bom_id', opts[0].value)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载 BOM 失败')
    }
  }

  const submit = async () => {
    const values = await form.validateFields()
    if (!values.product_id) {
      message.warning('请选择产品')
      return
    }
    setLoading(true)
    try {
      const res = await createProductionOrder({
        product_id: values.product_id,
        bom_id: values.bom_id,
        planned_qty: values.planned_qty,
        remark: values.remark,
        ...scopeParams,
      })
      message.success('工单创建成功')
      navigate(`/production/orders/${res.data.id}`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <PageShell>
      <Button type="link" style={{ padding: 0, marginBottom: 8 }} onClick={() => navigate(-1)}>← 返回</Button>
      <PageHeader title="新建生产工单" subtitle="选择产品与物料清单，下达制造任务" />
      <div style={{ maxWidth: 480 }}>
        <GlassCard>
        <Form form={form} layout="vertical" initialValues={{ planned_qty: 1 }}>
          <Form.Item name="product_id" label="产品" rules={[{ required: true, message: '请选择产品' }]}>
            <Select showSearch optionFilterProp="label" options={productOptions} onChange={(v) => void onProductChange(v)} />
          </Form.Item>
          <Form.Item name="bom_id" label="物料清单">
            <Select allowClear options={bomOptions} />
          </Form.Item>
          <Form.Item name="planned_qty" label="计划数量" rules={[{ required: true }]}>
            <InputNumber min={1} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Button type="primary" loading={loading} onClick={() => void submit()}>创建</Button>
        </Form>
      </GlassCard>
      </div>
    </PageShell>
  )
}
