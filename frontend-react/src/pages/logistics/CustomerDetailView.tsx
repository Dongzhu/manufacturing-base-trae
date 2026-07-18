import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, Form, Input, Modal, Space, Spin, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { getCustomer, updateCustomer, type Customer } from '@shared/api/logistics'
import { getCustomerReferences, type RefItem } from '@shared/api/references'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { useBreakpoints } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

function RefTable({ title, items }: { title: string; items?: RefItem[] }) {
  const columns: ColumnsType<RefItem> = [
    { title: '单号', dataIndex: 'doc_no', key: 'doc_no' },
    { title: '说明', dataIndex: 'label', key: 'label', render: (v) => v ?? '—' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (v) => v ?? '—' },
  ]
  if (!items?.length) return null
  return (
    <GlassCard className="mt-section">
      <h3>{title}</h3>
      <Table rowKey="entity_id" columns={columns} dataSource={items} pagination={false} size="small" style={{ marginTop: 12 }} />
    </GlassCard>
  )
}

export default function CustomerDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [customer, setCustomer] = useState<Customer | null>(null)
  const [refs, setRefs] = useState<Awaited<ReturnType<typeof getCustomerReferences>>['data'] | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const [cRes, rRes] = await Promise.all([getCustomer(id), getCustomerReferences(id)])
      setCustomer(cRes.data)
      setRefs(rRes.data)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  function openEdit() {
    if (!customer) return
    form.setFieldsValue({
      code: customer.code,
      name: customer.name,
      contact_name: customer.contact_name ?? '',
      contact_phone: customer.contact_phone ?? '',
      address: customer.address ?? '',
    })
    setEditOpen(true)
  }

  async function saveEdit() {
    if (!id) return
    try {
      const values = await form.validateFields()
      const res = await updateCustomer(id, values)
      setCustomer(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '保存失败'))
    }
  }

  return (
    <PageShell>
      <Spin spinning={loading}>
        {customer && (
          <>
            <PageHeader
              title={`客户 · ${customer.code}`}
              extra={
                <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
                  <Button type="link" onClick={() => navigate('/logistics/customers')}>
                    ← 返回
                  </Button>
                  <Button onClick={openEdit}>编辑</Button>
                </Space>
              }
            />
            <GlassCard>
              <h3>基本信息</h3>
              <Descriptions bordered column={isMobile ? 1 : 2} style={{ marginTop: 12 }}>
                <Descriptions.Item label="编码">{customer.code}</Descriptions.Item>
                <Descriptions.Item label="名称">{customer.name}</Descriptions.Item>
                <Descriptions.Item label="联系人">{customer.contact_name ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="电话">{customer.contact_phone ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="地址">{customer.address ?? '—'}</Descriptions.Item>
              </Descriptions>
            </GlassCard>
            <RefTable title="销售订单" items={refs?.sales_orders} />
            <RefTable title="发货记录" items={refs?.shipments} />
            <RefTable title="关联项目" items={refs?.projects} />
            <RefTable title="发票记录" items={refs?.invoices} />
          </>
        )}
      </Spin>

      <Modal title="编辑客户" open={editOpen} onCancel={() => setEditOpen(false)} onOk={saveEdit} width={480}>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="contact_name" label="联系人">
            <Input />
          </Form.Item>
          <Form.Item name="contact_phone" label="电话">
            <Input />
          </Form.Item>
          <Form.Item name="address" label="地址">
            <Input />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
