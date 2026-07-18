import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Button, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  createSupplier, deleteSupplier, listSuppliers, updateSupplier, type Supplier,
} from '@shared/api/purchase'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'

const STATUS_OPTIONS = [
  { label: '启用', value: 'active' },
  { label: '停用', value: 'inactive' },
]

export default function SupplierListView() {
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [data, setData] = useState<Supplier[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [modalOpen, setModalOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await listSuppliers({ page, page_size: pageSize, search: search || undefined })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page, pageSize, search])

  useEffect(() => { void load() }, [load])

  const openCreate = () => {
    setEditingId(null)
    form.setFieldsValue({
      code: '', name: '', contact_name: '', contact_phone: '', contact_email: '',
      address: '', rating: 4.0, status: 'active',
    })
    setModalOpen(true)
  }

  const openEdit = (row: Supplier) => {
    setEditingId(row.id)
    form.setFieldsValue({
      code: row.code, name: row.name, contact_name: row.contact_name ?? '',
      contact_phone: row.contact_phone ?? '', contact_email: row.contact_email ?? '',
      address: row.address ?? '', rating: row.rating ?? 4, status: row.status,
    })
    setModalOpen(true)
  }

  const submitForm = async () => {
    const values = await form.validateFields()
    try {
      if (editingId) {
        await updateSupplier(editingId, values)
        message.success('已更新')
      } else {
        await createSupplier(values)
        message.success('已创建')
      }
      setModalOpen(false)
      void load()
    } catch (e) {
      if (e instanceof Error && e.message) message.error(e.message)
    }
  }

  const handleDelete = async (row: Supplier) => {
    try {
      await deleteSupplier(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const columns: ColumnsType<Supplier> = [
    { title: '编码', dataIndex: 'code', width: 100, ellipsis: true },
    { title: '名称', dataIndex: 'name', minWidth: 160, ellipsis: true },
    { title: '联系人', dataIndex: 'contact_name', width: 100 },
    { title: '电话', dataIndex: 'contact_phone', width: 120 },
    { title: '评分', dataIndex: 'rating', width: 80, render: (v: number) => v?.toFixed(1) ?? '-' },
    {
      title: '状态', dataIndex: 'status', width: 90,
      render: (s: string) => <Tag color={s === 'active' ? 'success' : 'default'}>{s === 'active' ? '启用' : s}</Tag>,
    },
    {
      title: '操作', key: 'actions', width: 180,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => navigate(`/purchase/suppliers/${row.id}`)}>详情</Button>
          <Button type="link" size="small" onClick={() => openEdit(row)}>编辑</Button>
          <Popconfirm title="确认删除该供应商？" onConfirm={() => void handleDelete(row)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <PageShell>
      <PageHeader
        title="供应商管理"
        subtitle="维护供应商主数据，供采购单引用"
        extra={(
          <Space wrap>
            <ImportExportToolbar entity="suppliers" label="供应商" onImported={() => void load()} />
            <Button type="primary" onClick={openCreate}>新建供应商</Button>
            <Button onClick={() => navigate('/purchase/orders/create')}>新建采购单</Button>
          </Space>
        )}
      />
      <GlassCard className="filter-bar">
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginBottom: 0 }}>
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
      </GlassCard>
      <div style={{ marginBottom: 16 }} />
      <GlassCard>
        {!loading && !data.length ? (
          <EmptyHint title="暂无供应商" description="添加供应商后可创建采购订单" action={<Button type="primary" onClick={openCreate}>新建供应商</Button>} />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 760 }}
            pagination={{
              current: page, pageSize, total, showSizeChanger: true,
              onChange: (p, ps) => { setPage(p); setPageSize(ps) },
            }}
          />
        )}
      </GlassCard>
      <Modal
        title={editingId ? '编辑供应商' : '新建供应商'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={() => void submitForm()}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true, message: '请输入编码' }]}>
            <Input disabled={!!editingId} />
          </Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="contact_name" label="联系人"><Input /></Form.Item>
          <Form.Item name="contact_phone" label="电话"><Input /></Form.Item>
          <Form.Item name="contact_email" label="邮箱"><Input /></Form.Item>
          <Form.Item name="address" label="地址"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="rating" label="评分"><InputNumber min={0} max={5} step={0.1} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="status" label="状态"><Select options={STATUS_OPTIONS} /></Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
