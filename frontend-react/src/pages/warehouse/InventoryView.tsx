import { useCallback, useEffect, useState } from 'react'
import { Button, Form, Input, InputNumber, Modal, Select, Space, Table, Tabs, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { formatTransactionType } from '@shared/config/displayLabels'
import {
  listInventory,
  listTransactions,
  listWarehouses,
  receipt,
  issue,
  type InventoryRow,
  type InventoryTransaction,
} from '@shared/api/warehouse'
import { listMaterials } from '@shared/api/purchase'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { useBreakpoints, useWorkScope } from '@/hooks'
import { useWorkContextStore } from '@/stores/workContext'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function InventoryView() {
  const { isMobile } = useBreakpoints()
  const { scopeParams, isScoped } = useWorkScope()
  const workCtx = useWorkContextStore()
  const [tab, setTab] = useState('inventory')
  const [loading, setLoading] = useState(false)
  const [inventory, setInventory] = useState<InventoryRow[]>([])
  const [transactions, setTransactions] = useState<InventoryTransaction[]>([])
  const [moveOpen, setMoveOpen] = useState(false)
  const [moveType, setMoveType] = useState<'receipt' | 'issue'>('receipt')
  const [warehouses, setWarehouses] = useState<{ label: string; value: string }[]>([])
  const [materials, setMaterials] = useState<{ label: string; value: string }[]>([])
  const [form] = Form.useForm()

  const loadInventory = useCallback(async () => {
    setLoading(true)
    try {
      const res = await listInventory({ page: 1, page_size: 50 })
      setInventory(res.data.items)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [])

  const loadTransactions = useCallback(async () => {
    setLoading(true)
    try {
      const res = await listTransactions({ page: 1 })
      setTransactions(res.data.items)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadInventory()
    loadTransactions()
  }, [loadInventory, loadTransactions])

  async function openMove(type: 'receipt' | 'issue') {
    setMoveType(type)
    const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })])
    setWarehouses(wh.data.map((w) => ({ label: w.name, value: w.id })))
    setMaterials(mat.data.items.map((m) => ({ label: m.name, value: m.id })))
    form.setFieldsValue({
      material_id: undefined,
      warehouse_id: wh.data[0]?.id,
      quantity: 1,
      lot_no: workCtx.mode === 'batch' ? (workCtx.label.split(' · ')[0] ?? '') : '',
    })
    setMoveOpen(true)
  }

  async function submitMove() {
    try {
      const values = await form.validateFields()
      const payload = {
        material_id: values.material_id,
        warehouse_id: values.warehouse_id,
        quantity: values.quantity,
        lot_no: values.lot_no || undefined,
        ...scopeParams,
        correlation_id: workCtx.correlation_id || undefined,
      }
      if (moveType === 'receipt') await receipt(payload)
      else await issue(payload)
      message.success(moveType === 'receipt' ? '入库成功' : '出库成功')
      setMoveOpen(false)
      loadInventory()
      loadTransactions()
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '操作失败'))
    }
  }

  const invColumns: ColumnsType<InventoryRow> = [
    { title: '物料', key: 'material', render: (_, r) => r.material?.name ?? '-' },
    { title: '仓库', key: 'warehouse', render: (_, r) => r.warehouse?.name ?? '-' },
    { title: '批次', dataIndex: 'lot_no', key: 'lot_no', width: 100 },
    { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 90 },
  ]

  const txColumns: ColumnsType<InventoryTransaction> = [
    { title: '单号', dataIndex: 'transaction_no', key: 'transaction_no', width: 140 },
    {
      title: '类型',
      dataIndex: 'transaction_type',
      key: 'transaction_type',
      width: 80,
      render: (t: string) => formatTransactionType(t),
    },
    { title: '物料', key: 'material', render: (_, r) => r.material?.name ?? '-' },
    { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 80 },
    {
      title: '时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (v: string) => v?.slice(0, 19),
    },
  ]

  return (
    <PageShell>
      <PageHeader
        title="仓储管理"
        subtitle={`库存批次查询与出入库流水${isScoped ? ' · 当前工作上下文' : ''}`}
        tags={<EntityCapabilityTags entityKey="inventory" />}
        extra={
          <Space wrap>
            <ImportExportToolbar entity="inventory" label="库存" importable={false} />
            <Button type="primary" onClick={() => openMove('receipt')}>
              入库
            </Button>
            <Button onClick={() => openMove('issue')}>出库</Button>
          </Space>
        }
      />

      <Tabs
        activeKey={tab}
        onChange={setTab}
        items={[
          {
            key: 'inventory',
            label: '库存',
            children: (
              <GlassCard>
                {!loading && inventory.length === 0 ? (
                  <EmptyHint title="暂无库存" description="执行入库操作后库存批次将在此显示" />
                ) : (
                  <Table rowKey="id" columns={invColumns} dataSource={inventory} loading={loading} scroll={{ x: 480 }} />
                )}
              </GlassCard>
            ),
          },
          {
            key: 'transactions',
            label: '流水',
            children: (
              <GlassCard>
                {!loading && transactions.length === 0 ? (
                  <EmptyHint title="暂无流水" description="出入库操作后将记录在此" />
                ) : (
                  <Table rowKey="id" columns={txColumns} dataSource={transactions} loading={loading} scroll={{ x: 520 }} />
                )}
              </GlassCard>
            ),
          },
        ]}
      />

      <Modal
        title={moveType === 'receipt' ? '入库' : '出库'}
        open={moveOpen}
        onCancel={() => setMoveOpen(false)}
        onOk={submitMove}
        width={isMobile ? '95%' : 440}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="material_id" label="物料" rules={[{ required: true, message: '请选择物料' }]}>
            <Select options={materials} showSearch optionFilterProp="label" />
          </Form.Item>
          <Form.Item name="warehouse_id" label="仓库" rules={[{ required: true, message: '请选择仓库' }]}>
            <Select options={warehouses} />
          </Form.Item>
          <Form.Item name="lot_no" label="批次">
            <Input />
          </Form.Item>
          <Form.Item name="quantity" label="数量" rules={[{ required: true }]}>
            <InputNumber min={0.001} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
