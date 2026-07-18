import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Input, Modal, Popconfirm, Space, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listCustomers,
  createCustomer,
  updateCustomer,
  deleteCustomer,
  type Customer,
} from '@shared/api/logistics'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { useBreakpoints } from '@/hooks'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function CustomerListView() {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [data, setData] = useState<Customer[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await listCustomers()
      setData(res.data)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return data
    return data.filter((c) => c.code.toLowerCase().includes(q) || c.name.toLowerCase().includes(q))
  }, [data, search])

  function openCreate() {
    setEditingId(null)
    form.resetFields()
    setFormOpen(true)
  }

  function openEdit(row: Customer) {
    setEditingId(row.id)
    form.setFieldsValue({
      code: row.code,
      name: row.name,
      contact_name: row.contact_name ?? '',
      contact_phone: row.contact_phone ?? '',
      address: row.address ?? '',
    })
    setFormOpen(true)
  }

  async function submitForm() {
    try {
      const values = await form.validateFields()
      if (editingId) {
        await updateCustomer(editingId, values)
        message.success('已更新')
      } else {
        await createCustomer(values)
        message.success('客户已创建')
      }
      setFormOpen(false)
      load()
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '保存失败'))
    }
  }

  async function handleDelete(row: Customer) {
    try {
      await deleteCustomer(row.id)
      message.success('已删除')
      load()
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }

  const columns: ColumnsType<Customer> = [
    { title: '编码', dataIndex: 'code', key: 'code', width: 110 },
    { title: '名称', dataIndex: 'name', key: 'name', minWidth: 180 },
    { title: '联系人', dataIndex: 'contact_name', key: 'contact_name', width: 100 },
    { title: '电话', dataIndex: 'contact_phone', key: 'contact_phone', width: 130 },
    { title: '地址', dataIndex: 'address', key: 'address', ellipsis: true },
    {
      title: '操作',
      key: 'actions',
      width: 220,
      render: (_, row) => (
        <Space size={4} wrap>
          <Button type="link" onClick={() => navigate(`/logistics/customers/${row.id}`)}>
            详情
          </Button>
          <Button type="link" onClick={() => openEdit(row)}>
            编辑
          </Button>
          <Popconfirm title="确认删除该客户？" onConfirm={() => handleDelete(row)}>
            <Button type="link" danger>
              删除
            </Button>
          </Popconfirm>
          <Button type="link" onClick={() => navigate(`/logistics/sales-orders/create?customer_id=${row.id}`)}>
            下单
          </Button>
        </Space>
      ),
    },
  ]

  return (
    <PageShell>
      <PageHeader
        title="客户档案"
        subtitle="维护客户主数据，供销售订单与发货单引用"
        extra={
          <Space direction={isMobile ? 'vertical' : 'horizontal'} wrap>
            <ImportExportToolbar entity="customers" label="客户" importable={false} />
            <Button type="primary" onClick={openCreate}>
              新建客户
            </Button>
            <Button onClick={() => navigate('/logistics/sales-orders/create')}>新建销售订单</Button>
          </Space>
        }
      />
      <div style={{ marginBottom: 16 }}>
        <GlassCard>
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="搜索编码/名称"
            allowClear
            style={{ maxWidth: 320 }}
          />
        </GlassCard>
      </div>
      <GlassCard>
        {!loading && filtered.length === 0 ? (
          <EmptyHint
            title="暂无客户"
            description="添加客户后可创建销售订单与发货单"
            action={
              <Button type="primary" onClick={openCreate}>
                新建客户
              </Button>
            }
          />
        ) : (
          <Table rowKey="id" columns={columns} dataSource={filtered} loading={loading} scroll={{ x: 800 }} />
        )}
      </GlassCard>

      <Modal
        title={editingId ? '编辑客户' : '新建客户'}
        open={formOpen}
        onCancel={() => setFormOpen(false)}
        onOk={submitForm}
        width={480}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}>
            <Input disabled={!!editingId} placeholder="如 KH-002" />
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
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
