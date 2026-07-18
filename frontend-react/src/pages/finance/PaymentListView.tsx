import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Space, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { listPayments, type Payment } from '@shared/api/finance'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function PaymentListView() {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<Payment[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  const load = useCallback(async (p = page) => {
    setLoading(true)
    try {
      const res = await listPayments({ page: p })
      setData(res.data.items)
      setTotal(res.data.total)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 单一入口：page 变化即触发
  useEffect(() => {
    void load(page)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page])

  const columns: ColumnsType<Payment> = useMemo(() => [
    { title: '收款单号', dataIndex: 'payment_no', key: 'payment_no', minWidth: 140 },
    { title: '发票 ID', dataIndex: 'invoice_id', key: 'invoice_id', minWidth: 120, ellipsis: true },
    { title: '金额', key: 'amount', width: 120, render: (_, r) => `¥${r.amount.toFixed(2)}` },
    { title: '方式', dataIndex: 'payment_method', key: 'payment_method', width: 100 },
    {
      title: '收款时间',
      dataIndex: 'paid_at',
      key: 'paid_at',
      width: 160,
      render: (v: string) => v?.slice(0, 19) ?? '-',
    },
    {
      title: '操作',
      key: 'actions',
      width: 100,
      render: (_, r) => (
        <Button type="link" onClick={() => navigate(`/finance/invoices/${r.invoice_id}`)}>查看发票</Button>
      ),
    },
  ], [navigate])

  return (
    <PageShell>
      <PageHeader
        title="收款记录"
        subtitle="发票收款流水与关联追溯"
        extra={(
          <Space wrap>
            <ImportExportToolbar entity="payments" label="收款" importable={false} />
            <Button onClick={() => navigate('/finance/invoices')}>发票列表</Button>
          </Space>
        )}
      />
      <GlassCard>
        {!loading && data.length === 0 ? (
          <EmptyHint title="暂无收款记录" description="发票发送并登记收款后将在此展示" />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data}
            loading={loading}
            scroll={{ x: 720, y: 520 }}
            pagination={{ current: page, total, onChange: (p) => setPage(p) }}
          />
        )}
      </GlassCard>
    </PageShell>
  )
}
