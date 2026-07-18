import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, Form, Input, List, Modal, Space, Spin, Tag, message } from 'antd'
import { getSupplier, updateSupplier, type Supplier } from '@shared/api/purchase'
import { getSupplierReferences, type RefItem } from '@shared/api/references'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

function RefPanel({ title, items }: { title: string; items?: RefItem[] }) {
  if (!items?.length) return null
  return (
    <div style={{ marginTop: 16 }}>
      <GlassCard>
      <h3 style={{ marginTop: 0 }}>{title}</h3>
      <List
        size="small"
        dataSource={items}
        renderItem={(item) => (
          <List.Item>
            <Space>
              <span>{item.doc_no}</span>
              {item.status && <Tag>{item.status}</Tag>}
              {item.label && <span style={{ color: 'var(--text-secondary)' }}>{item.label}</span>}
            </Space>
          </List.Item>
        )}
      />
    </GlassCard>
    </div>
  )
}

export default function SupplierDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [supplier, setSupplier] = useState<Supplier | null>(null)
  const [refs, setRefs] = useState<{ purchase_orders?: RefItem[] } | null>(null)
  const [editOpen, setEditOpen] = useState(false)

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const [sRes, rRes] = await Promise.all([getSupplier(id), getSupplierReferences(id)])
      setSupplier(sRes.data)
      setRefs(rRes.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => { void load() }, [load])

  const openEdit = () => {
    if (!supplier) return
    form.setFieldsValue({
      code: supplier.code, name: supplier.name,
      contact_name: supplier.contact_name ?? '', contact_phone: supplier.contact_phone ?? '',
      address: supplier.address ?? '',
    })
    setEditOpen(true)
  }

  const saveEdit = async () => {
    if (!id) return
    const values = await form.validateFields()
    try {
      const res = await updateSupplier(id, values)
      setSupplier(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  return (
    <PageShell>
      <Spin spinning={loading}>
        {supplier && (
          <>
            <PageHeader
              title={`供应商 · ${supplier.code}`}
              tags={<Tag>{supplier.status === 'active' ? '启用' : supplier.status}</Tag>}
              extra={<Button onClick={openEdit}>编辑</Button>}
            />
            <Button type="link" style={{ padding: 0, marginBottom: 16 }} onClick={() => navigate('/purchase/suppliers')}>
              ← 返回
            </Button>
            <GlassCard>
              <h3 style={{ marginTop: 0 }}>基本信息</h3>
              <Descriptions bordered column={{ xs: 1, sm: 2 }}>
                <Descriptions.Item label="编码">{supplier.code}</Descriptions.Item>
                <Descriptions.Item label="名称">{supplier.name}</Descriptions.Item>
                <Descriptions.Item label="联系人">{supplier.contact_name ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="电话">{supplier.contact_phone ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="地址">{supplier.address ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="评级">{supplier.rating ?? '—'}</Descriptions.Item>
              </Descriptions>
            </GlassCard>
            <RefPanel title="关联采购单" items={refs?.purchase_orders} />
          </>
        )}
      </Spin>
      <Modal title="编辑供应商" open={editOpen} onCancel={() => setEditOpen(false)} onOk={() => void saveEdit()} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="contact_name" label="联系人"><Input /></Form.Item>
          <Form.Item name="contact_phone" label="电话"><Input /></Form.Item>
          <Form.Item name="address" label="地址"><Input /></Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
