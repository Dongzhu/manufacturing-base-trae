import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listInvoices,
  sendInvoice,
  recordPayment,
  deleteInvoice,
  createInvoice,
  updateInvoice,
  INVOICE_STATUS,
  type Invoice,
} from '@shared/api/finance'
import { listCustomers } from '@shared/api/logistics'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope, useBreakpoints } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const TAG_COLOR: Record<string, string> = {
  draft: 'default',
  sent: 'processing',
  paid: 'success',
  overdue: 'warning',
}

export default function InvoiceListView() {
  const navigate = useNavigate()
  const { scopeParams, isScoped } = useWorkScope()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<Invoice[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [formOpen, setFormOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [customerOptions, setCustomerOptions] = useState<{ label: string; value: string }[]>([])
  const [form] = Form.useForm<{ customer_id?: string; total_amount: number }>()

  const scopeRef = useRef(scopeParams)
  scopeRef.current = scopeParams

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listInvoices({ page: p, ...scopeRef.current })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 合并 useScopeReload + useEffect(load) 瀑布
  const lastScopeRef = useRef(scopeParams)
  useEffect(() => {
    if (lastScopeRef.current === scopeParams) {
      void load(page)
    } else {
      lastScopeRef.current = scopeParams
      setPage(1)
      void load(1)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scopeParams, page])

  useEffect(() => {
    listCustomers()
      .then((res) => setCustomerOptions(res.data.map((c) => ({ label: c.name, value: c.id }))))
      .catch(() => {})
  }, [])

  const openCreate = useCallback(() => {
    setEditingId(null)
    form.setFieldsValue({ customer_id: customerOptions[0]?.value, total_amount: 10000 })
    setFormOpen(true)
  }, [form, customerOptions])

  const openEdit = useCallback((inv: Invoice) => {
    setEditingId(inv.id)
    form.setFieldsValue({
      customer_id: (inv as Invoice & { customer_id?: string }).customer_id ?? customerOptions[0]?.value,
      total_amount: inv.total_amount,
    })
    setFormOpen(true)
  }, [form, customerOptions])

  async function submitForm() {
    try {
      const values = await form.validateFields()
      if (editingId) {
        await updateInvoice(editingId, { total_amount: values.total_amount })
        message.success('已保存')
      } else {
        await createInvoice({ ...values, ...scopeParams })
        message.success('发票已创建')
      }
      setFormOpen(false)
      void load()
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '保存失败'))
    }
  }

  const handleSend = useCallback(async (inv: Invoice) => {
    try {
      await sendInvoice(inv.id)
      message.success('发票已发送')
      void load()
    } catch (e) {
      message.error(errMsg(e, '发送失败'))
    }
  }, [load])

  const handlePay = useCallback(async (inv: Invoice) => {
    try {
      await recordPayment(inv.id, { amount: inv.total_amount })
      message.success('收款已登记')
      void load()
    } catch (e) {
      message.error(errMsg(e, '收款失败'))
    }
  }, [load])

  const handleDelete = useCallback(async (inv: Invoice) => {
    try {
      await deleteInvoice(inv.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }, [load])

  const columns: ColumnsType<Invoice> = useMemo(() => [
    {
      title: '发票号',
      dataIndex: 'invoice_no',
      key: 'invoice_no',
      minWidth: 140,
      render: (no, r) => (
        <Button type="link" onClick={() => navigate(`/finance/invoices/${r.id}`)}>
          {no}
        </Button>
      ),
    },
    { title: '客户', key: 'customer', render: (_, r) => r.customer?.name ?? '-' },
    { title: '金额', key: 'total_amount', render: (_, r) => `¥${r.total_amount.toFixed(2)}` },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (s: string) => {
        const info = INVOICE_STATUS[s] ?? { label: s, type: 'default' as const }
        return <Tag color={TAG_COLOR[s] ?? 'default'}>{info.label}</Tag>
      },
    },
    {
      title: '操作',
      key: 'actions',
      width: 280,
      render: (_, r) => (
        <Space size={4} wrap>
          {r.status === 'draft' && (
            <Button type="link" onClick={() => openEdit(r)}>
              编辑
            </Button>
          )}
          {r.status === 'draft' && (
            <Button type="link" onClick={() => handleSend(r)}>
              发送
            </Button>
          )}
          {r.status === 'sent' && (
            <Button type="link" onClick={() => handlePay(r)}>
              收款
            </Button>
          )}
          {r.status === 'draft' && (
            <Popconfirm title="确认删除？" onConfirm={() => handleDelete(r)}>
              <Button type="link" danger>
                删除
              </Button>
            </Popconfirm>
          )}
          {r.correlation_id && (
            <Button type="link" onClick={() => navigate(traceUrl(r.correlation_id!))}>
              追溯
            </Button>
          )}
        </Space>
      ),
    },
  ], [navigate, openEdit, handleSend, handlePay, handleDelete])

  return (
    <PageShell>
      <PageHeader
        title="财务发票"
        subtitle={isScoped ? '当前上下文下的发票' : '签收后自动生成发票，支持手工创建'}
        tags={<EntityCapabilityTags entityKey="invoices" />}
        extra={
          <Space wrap>
            <ListScopeBar />
            <ImportExportToolbar entity="invoices" label="发票" importable={false} onImported={() => void load()} />
            <Button onClick={() => navigate('/finance/payments')}>收款记录</Button>
            <Button type="primary" onClick={openCreate}>
              新建发票
            </Button>
          </Space>
        }
      />
      <GlassCard>
        {!loading && data.length === 0 ? (
          <EmptyHint
            title="暂无发票"
            description="发货签收完成后将自动生成，也可手工创建"
            action={
              <Button type="primary" onClick={openCreate}>
                新建发票
              </Button>
            }
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 720, y: 520 }}
            pagination={{
              current: page,
              total,
              onChange: (p) => setPage(p),
            }}
          />
        )}
      </GlassCard>

      <Modal
        title={editingId ? '编辑发票' : '新建发票'}
        open={formOpen}
        onCancel={() => setFormOpen(false)}
        onOk={submitForm}
        width={isMobile ? '95%' : 420}
      >
        <Form form={form} layout="vertical">
          {!editingId && (
            <Form.Item name="customer_id" label="客户" rules={[{ required: true }]}>
              <Select options={customerOptions} placeholder="选择客户" />
            </Form.Item>
          )}
          <Form.Item name="total_amount" label="金额" rules={[{ required: true }]}>
            <InputNumber min={0} precision={2} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
