import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons'
import {
  Button, Form, Input, InputNumber, Select, Space, Steps, message,
} from 'antd'
import { createOrder, listMaterials, listSuppliers } from '@shared/api/purchase'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useWorkScope } from '@/hooks'

type LineItem = { material_id?: string; quantity: number; unit_price: number; lot_no?: string }

export default function PurchaseOrderCreateView() {
  const navigate = useNavigate()
  const { scopeParams } = useWorkScope()
  const [step, setStep] = useState(0)
  const [loading, setLoading] = useState(false)
  const [supplierOptions, setSupplierOptions] = useState<{ label: string; value: string }[]>([])
  const [materialOptions, setMaterialOptions] = useState<{ label: string; value: string }[]>([])
  const [form] = Form.useForm<{ supplier_id?: string; remark?: string; items: LineItem[] }>()

  useEffect(() => {
    void (async () => {
      try {
        const [sup, mat] = await Promise.all([
          listSuppliers({ page: 1, page_size: 100 }),
          listMaterials({ page: 1, page_size: 100 }),
        ])
        setSupplierOptions(sup.data.items.map((s) => ({ label: `${s.code} - ${s.name}`, value: s.id })))
        setMaterialOptions(mat.data.items.map((m) => ({ label: `${m.code} - ${m.name}`, value: m.id })))
      } catch (e) {
        message.error(e instanceof Error ? e.message : '加载基础数据失败')
      }
    })()
  }, [])

  const items = Form.useWatch('items', form) ?? []
  const supplierId = Form.useWatch('supplier_id', form)
  const totalAmount = useMemo(
    () => items.reduce((sum: number, it: LineItem) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),
    [items],
  )

  const submit = async () => {
    const values = await form.validateFields()
    if (!values.supplier_id) {
      message.warning('请选择供应商')
      return
    }
    const validItems = (values.items ?? []).filter((it) => it.material_id && it.quantity > 0)
    if (!validItems.length) {
      message.warning('请添加至少一条明细')
      return
    }
    setLoading(true)
    try {
      const res = await createOrder({
        supplier_id: values.supplier_id,
        remark: values.remark,
        ...scopeParams,
        items: validItems.map((it) => ({
          material_id: it.material_id!,
          quantity: it.quantity,
          unit_price: it.unit_price,
          lot_no: it.lot_no || undefined,
        })),
      })
      message.success('采购单创建成功')
      navigate(`/purchase/orders/${res.data.id}`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建失败')
    } finally {
      setLoading(false)
    }
  }

  const supplierLabel = supplierOptions.find((o) => o.value === supplierId)?.label

  return (
    <PageShell>
      <Button type="link" style={{ padding: 0, marginBottom: 8 }} onClick={() => navigate(-1)}>← 返回</Button>
      <PageHeader title="新建采购单" subtitle="选择供应商、填写明细并提交审批" />
      <Steps
        current={step}
        style={{ marginBottom: 24 }}
        items={[{ title: '选择供应商' }, { title: '填写明细' }, { title: '确认提交' }]}
      />
      <GlassCard>
        <Form
          form={form}
          layout="vertical"
          initialValues={{ items: [{ quantity: 1, unit_price: 0, lot_no: '' }] }}
        >
          {step === 0 && (
            <>
              <Form.Item name="supplier_id" label="供应商" rules={[{ required: true, message: '请选择供应商' }]}>
                <Select showSearch optionFilterProp="label" placeholder="选择供应商" options={supplierOptions} />
              </Form.Item>
              <Form.Item name="remark" label="备注">
                <Input.TextArea rows={2} placeholder="可选" />
              </Form.Item>
            </>
          )}
          {step === 1 && (
            <>
              <Form.List name="items">
                {(fields, { add, remove }) => (
                  <>
                    {fields.map(({ key, name, ...rest }) => (
                      <Space key={key} align="baseline" wrap style={{ display: 'flex', marginBottom: 8 }}>
                        <Form.Item {...rest} name={[name, 'material_id']} rules={[{ required: true, message: '选择物料' }]}>
                          <Select showSearch optionFilterProp="label" placeholder="物料" options={materialOptions} style={{ minWidth: 200 }} />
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
                    <Button type="dashed" onClick={() => add({ quantity: 1, unit_price: 0, lot_no: '' })} icon={<PlusOutlined />}>
                      添加明细
                    </Button>
                  </>
                )}
              </Form.List>
              <p style={{ marginTop: 16, fontWeight: 600 }}>合计：¥{totalAmount.toFixed(2)}</p>
            </>
          )}
          {step === 2 && (
            <div>
              <p>供应商：{supplierLabel ?? '—'}</p>
              <p>明细行数：{items.length}</p>
              <p style={{ fontWeight: 600 }}>合计金额：¥{totalAmount.toFixed(2)}</p>
            </div>
          )}
        </Form>
        <Space style={{ marginTop: 24, justifyContent: 'flex-end', width: '100%' }}>
          {step > 0 && <Button onClick={() => setStep((s) => s - 1)}>上一步</Button>}
          {step < 2 && <Button type="primary" onClick={() => setStep((s) => s + 1)}>下一步</Button>}
          {step === 2 && <Button type="primary" loading={loading} onClick={() => void submit()}>创建订单</Button>}
        </Space>
      </GlassCard>
    </PageShell>
  )
}
