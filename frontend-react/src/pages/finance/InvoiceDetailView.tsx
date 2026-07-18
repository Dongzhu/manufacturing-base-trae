import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, InputNumber, Modal, Space, Spin, Tag, message } from 'antd'
import {
  getInvoice,
  sendInvoice,
  recordPayment,
  updateInvoice,
  deleteInvoice,
  INVOICE_STATUS,
  type Invoice,
} from '@shared/api/finance'
import { PageHeader, PageShell, GlassCard } from '@/components/PageLayout'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { useBreakpoints } from '@/hooks'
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

export default function InvoiceDetailView() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [acting, setActing] = useState(false)
  const [invoice, setInvoice] = useState<Invoice | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [editAmount, setEditAmount] = useState(0)
  const [traceReloadToken, setTraceReloadToken] = useState(0)

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const res = await getInvoice(id)
      setInvoice(res.data)
      setEditAmount(res.data.total_amount)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  const canEdit = invoice?.status === 'draft'

  async function handleSend() {
    if (!id) return
    setActing(true)
    try {
      const res = await sendInvoice(id)
      setInvoice(res.data)
      message.success('发票已发送')
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    } finally {
      setActing(false)
    }
  }

  async function handlePay() {
    if (!invoice || !id) return
    setActing(true)
    try {
      await recordPayment(id, { amount: invoice.total_amount })
      message.success('收款登记成功')
      load()
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleDelete() {
    if (!id) return
    setActing(true)
    try {
      await deleteInvoice(id)
      message.success('已删除')
      navigate('/finance/invoices')
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    } finally {
      setActing(false)
    }
  }

  async function saveEdit() {
    if (!id) return
    setActing(true)
    try {
      const res = await updateInvoice(id, { total_amount: editAmount })
      setInvoice(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(errMsg(e, '保存失败'))
    } finally {
      setActing(false)
    }
  }

  if (loading) {
    return (
      <PageShell>
        <Spin style={{ marginTop: 48, display: 'block' }} />
      </PageShell>
    )
  }

  if (!invoice) {
    return (
      <PageShell>
        <p>发票不存在或加载失败</p>
      </PageShell>
    )
  }

  const statusInfo = INVOICE_STATUS[invoice.status]

  return (
    <PageShell>
      <PageHeader
        title={invoice.invoice_no}
        tags={
          <Tag color={TAG_COLOR[invoice.status] ?? 'default'}>
            {statusInfo?.label ?? invoice.status}
          </Tag>
        }
        extra={
          <Space wrap direction={isMobile ? 'vertical' : 'horizontal'}>
            <Button type="link" onClick={() => navigate(-1)}>
              ← 返回
            </Button>
            {canEdit && <Button onClick={() => setEditOpen(true)}>编辑</Button>}
            {invoice.status === 'draft' && (
              <Button type="primary" loading={acting} onClick={handleSend}>
                发送
              </Button>
            )}
            {invoice.status === 'sent' && (
              <Button type="primary" loading={acting} onClick={handlePay}>
                登记收款
              </Button>
            )}
            <Button onClick={() => navigate('/finance/payments')}>收款记录</Button>
            {invoice.correlation_id && (
              <Button onClick={() => navigate(traceUrl(invoice.correlation_id!))}>
                全链路追溯
              </Button>
            )}
            {canEdit && (
              <Button danger ghost loading={acting} onClick={handleDelete}>
                删除
              </Button>
            )}
          </Space>
        }
      />

      <GlassCard>
        <h3>发票信息</h3>
        <Descriptions bordered column={isMobile ? 1 : 2} style={{ marginTop: 12 }}>
          <Descriptions.Item label="客户">{invoice.customer?.name ?? '-'}</Descriptions.Item>
          <Descriptions.Item label="金额">¥{invoice.total_amount.toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="税额">¥{invoice.tax_amount.toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="开票日期">{invoice.issue_date?.slice(0, 10) ?? '-'}</Descriptions.Item>
          <Descriptions.Item label="到期日">{invoice.due_date?.slice(0, 10) ?? '-'}</Descriptions.Item>
          <Descriptions.Item label="链路标识">{invoice.correlation_id ?? '-'}</Descriptions.Item>
        </Descriptions>
      </GlassCard>

      {invoice.correlation_id && (
        <>
          <TraceTimelinePanel
            correlationId={invoice.correlation_id}
            highlightEntityId={invoice.id}
            reloadToken={traceReloadToken}
          />
          <ContractRelatedPanel
            referenceType="invoice"
            referenceId={invoice.id}
            correlationId={invoice.correlation_id}
            stage="procurement"
          />
          <EntityLinkagePanel correlationId={invoice.correlation_id} className="mt-section" />
        </>
      )}

      <Modal
        title="编辑发票"
        open={editOpen}
        onCancel={() => setEditOpen(false)}
        onOk={saveEdit}
        confirmLoading={acting}
        width={400}
      >
        <InputNumber min={0.01} value={editAmount} onChange={(v) => setEditAmount(v ?? 0)} style={{ width: '100%' }} />
      </Modal>
    </PageShell>
  )
}
