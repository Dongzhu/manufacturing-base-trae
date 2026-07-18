import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Input, Modal, Popconfirm, Space, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  createMaterial, deleteMaterial, listMaterials, updateMaterial, type Material,
} from '@shared/api/purchase'
import { formatUnit } from '@shared/config/displayLabels'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'

export default function MaterialListView() {
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [data, setData] = useState<Material[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await listMaterials({ page, page_size: 20, search: search || undefined })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page, search])

  useEffect(() => { void load() }, [load])

  const openCreate = () => {
    setEditingId(null)
    form.setFieldsValue({ code: '', name: '', spec: '', unit: '件', category: '' })
    setModalOpen(true)
  }

  const openEdit = (row: Material) => {
    setEditingId(row.id)
    form.setFieldsValue({
      code: row.code, name: row.name, spec: row.spec ?? '',
      unit: row.unit, category: row.category ?? '',
    })
    setModalOpen(true)
  }

  const submitForm = async () => {
    const values = await form.validateFields()
    try {
      if (editingId) {
        await updateMaterial(editingId, values)
        message.success('已更新')
      } else {
        await createMaterial(values)
        message.success('已创建')
      }
      setModalOpen(false)
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  const handleDelete = async (row: Material) => {
    try {
      await deleteMaterial(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const columns: ColumnsType<Material> = [
    { title: '编码', dataIndex: 'code', width: 120 },
    { title: '名称', dataIndex: 'name', minWidth: 160 },
    { title: '规格', dataIndex: 'spec', minWidth: 120 },
    { title: '单位', dataIndex: 'unit', width: 70, render: (u: string) => formatUnit(u) },
    { title: '分类', dataIndex: 'category', width: 100 },
    {
      title: '操作', key: 'actions', width: 180,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => navigate(`/purchase/materials/${row.id}`)}>详情</Button>
          <Button type="link" size="small" onClick={() => openEdit(row)}>编辑</Button>
          <Popconfirm title="确认删除该物料？" onConfirm={() => void handleDelete(row)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <PageShell>
      <PageHeader
        title="物料主数据"
        subtitle="采购、生产、库存共用物料编码 · 支持表格导入导出"
        extra={(
          <Space wrap>
            <ImportExportToolbar entity="materials" label="物料" onImported={() => void load()} />
            <Button type="primary" onClick={openCreate}>新建物料</Button>
          </Space>
        )}
      />
      <GlassCard>
        <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        <Input
          placeholder="搜索编码/名称"
          allowClear
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          onPressEnter={() => { setPage(1); void load() }}
          style={{ flex: 1, maxWidth: 320 }}
        />
        <Button type="primary" onClick={() => { setPage(1); void load() }}>搜索</Button>
        </div>
        {!loading && !data.length ? (
          <EmptyHint title="暂无物料" description="新建或导入物料主数据" action={<Button type="primary" onClick={openCreate}>新建物料</Button>} />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 680 }}
            pagination={{ current: page, total, pageSize: 20, onChange: (p) => setPage(p) }}
          />
        )}
      </GlassCard>
      <Modal
        title={editingId ? '编辑物料' : '新建物料'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={() => void submitForm()}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input disabled={!!editingId} /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="spec" label="规格"><Input /></Form.Item>
          <Form.Item name="unit" label="单位"><Input placeholder="如 件、千克" /></Form.Item>
          <Form.Item name="category" label="分类"><Input /></Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
