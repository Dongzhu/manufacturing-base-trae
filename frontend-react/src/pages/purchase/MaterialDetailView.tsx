import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, Form, Input, List, Modal, Space, Spin, Tag, message } from 'antd'
import { getMaterial, updateMaterial, type Material } from '@shared/api/purchase'
import { getMaterialReferences, type RefItem } from '@shared/api/references'
import { formatUnit } from '@shared/config/displayLabels'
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
            </Space>
          </List.Item>
        )}
      />
    </GlassCard>
    </div>
  )
}

export default function MaterialDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [material, setMaterial] = useState<Material | null>(null)
  const [refs, setRefs] = useState<Awaited<ReturnType<typeof getMaterialReferences>>['data'] | null>(null)
  const [editOpen, setEditOpen] = useState(false)

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const [mRes, rRes] = await Promise.all([getMaterial(id), getMaterialReferences(id)])
      setMaterial(mRes.data)
      setRefs(rRes.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => { void load() }, [load])

  const openEdit = () => {
    if (!material) return
    form.setFieldsValue({
      code: material.code, name: material.name, spec: material.spec ?? '',
      unit: material.unit, category: material.category ?? '',
    })
    setEditOpen(true)
  }

  const saveEdit = async () => {
    if (!id) return
    const values = await form.validateFields()
    try {
      const res = await updateMaterial(id, values)
      setMaterial(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  return (
    <PageShell>
      <Spin spinning={loading}>
        {material && (
          <>
            <Button type="link" style={{ padding: 0, marginBottom: 8 }} onClick={() => navigate('/purchase/materials')}>
              ← 返回
            </Button>
            <PageHeader title={`物料 · ${material.code}`} extra={<Button onClick={openEdit}>编辑</Button>} />
            <GlassCard>
              <h3 style={{ marginTop: 0 }}>基本信息</h3>
              <Descriptions bordered column={{ xs: 1, sm: 2 }}>
                <Descriptions.Item label="编码">{material.code}</Descriptions.Item>
                <Descriptions.Item label="名称">{material.name}</Descriptions.Item>
                <Descriptions.Item label="规格">{material.spec ?? '—'}</Descriptions.Item>
                <Descriptions.Item label="单位">{formatUnit(material.unit)}</Descriptions.Item>
                <Descriptions.Item label="分类">{material.category ?? '—'}</Descriptions.Item>
              </Descriptions>
            </GlassCard>
            <RefPanel title="采购引用" items={refs?.purchase_orders} />
            <RefPanel title="物料清单组成引用" items={refs?.bom_usages} />
            <RefPanel title="库存记录" items={refs?.inventory} />
            <RefPanel title="出库引用" items={refs?.outbound_orders} />
          </>
        )}
      </Spin>
      <Modal title="编辑物料" open={editOpen} onCancel={() => setEditOpen(false)} onOk={() => void saveEdit()} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="spec" label="规格"><Input /></Form.Item>
          <Form.Item name="unit" label="单位"><Input placeholder="如 件、千克" /></Form.Item>
          <Form.Item name="category" label="分类"><Input /></Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
