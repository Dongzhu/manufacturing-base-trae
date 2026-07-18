import { useCallback, useEffect, useMemo, useRef, useState, useTransition } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  listOutboundOrders,
  createOutboundOrder,
  updateOutboundOrder,
  deleteOutboundOrder,
  confirmOutboundOrder,
  reviseOutboundOrder,
  listWarehouses,
  OUTBOUND_STATUS,
  type OutboundOrder,
} from '@shared/api/warehouse'
import { listMaterials } from '@shared/api/purchase'
import { PageHeader, PageShell, GlassCard, EmptyHint } from '@/components/PageLayout'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { ListScopeBar } from '@/components/WorkContextBar'
import { useWorkScope, useBreakpoints } from '@/hooks'
import { useWorkContextStore } from '@/stores/workContext'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

const STATUS_COLOR: Record<string, string> = {
  draft: 'default',
  confirmed: 'success',
  shipped: 'processing',
}

export default function OutboundView() {
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const { scopeParams } = useWorkScope()
  // selector 订阅：仅取 correlation_id，避免无关字段变化触发重渲染
  const correlationId = useWorkContextStore((s) => s.correlation_id)
  const [page, setPage] = useState(1)
  const [orders, setOrders] = useState<OutboundOrder[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [formOpen, setFormOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [warehouses, setWarehouses] = useState<{ label: string; value: string }[]>([])
  const [materials, setMaterials] = useState<{ label: string; value: string }[]>([])
  const [, startTransition] = useTransition()
  const [form] = Form.useForm()

  // latest ref 模式：load 稳定，下游不会被打穿
  const scopeParamsRef = useRef(scopeParams)
  scopeParamsRef.current = scopeParams

  const load = useCallback(async (p = page, sp = scopeParamsRef.current) => {
    setLoading(true)
    try {
      const res = await listOutboundOrders({ page: p, page_size: 20, ...sp })
      startTransition(() => {
        setOrders(res.data.items)
        setTotal(res.data.total)
      })
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [page])

  // 单一入口：scope 变化 → setPage(1) + load(1, scope)
  // 之前 useEffect(load) 二次触发的瀑布已修复
  const lastScopeRef = useRef(scopeParams)
  useEffect(() => {
    if (lastScopeRef.current === scopeParams) {
      // 首次挂载 + 显式 page 变化
      void load(page)
    } else {
      lastScopeRef.current = scopeParams
      setPage(1)
      void load(1, scopeParams)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scopeParams, page])

  const loadOptions = useCallback(async () => {
    const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })])
    setWarehouses(wh.data.map((w) => ({ label: w.name, value: w.id })))
    setMaterials(mat.data.items.map((m) => ({ label: m.name, value: m.id })))
  }, [])

  const openCreate = useCallback(async () => {
    setEditingId(null)
    await loadOptions()
    form.setFieldsValue({
      material_id: undefined,
      warehouse_id: undefined,
      quantity: 1,
      lot_no: 'LOT-DEMO',
      remark: '',
      correlation_id: correlationId ?? '',
    })
    setFormOpen(true)
  }, [loadOptions, form, correlationId])

  const openEdit = useCallback(async (row: OutboundOrder) => {
    setEditingId(row.id)
    await loadOptions()
    form.setFieldsValue({
      material_id: row.material_id,
      warehouse_id: row.warehouse_id,
      quantity: row.quantity,
      lot_no: row.lot_no,
      remark: row.remark ?? '',
      correlation_id: row.correlation_id,
    })
    setFormOpen(true)
  }, [loadOptions, form])

  const submitForm = useCallback(async () => {
    try {
      const values = await form.validateFields()
      const mat = materials.find((m) => m.value === values.material_id)
      const payload = {
        material_id: values.material_id,
        material_name: mat?.label,
        warehouse_id: values.warehouse_id,
        quantity: values.quantity,
        lot_no: values.lot_no,
        remark: values.remark,
        correlation_id: values.correlation_id || undefined,
        ...scopeParams,
      }
      if (editingId) {
        await updateOutboundOrder(editingId, payload)
        message.success('已更新')
      } else {
        await createOutboundOrder(payload)
        message.success('出库单已创建')
      }
      setFormOpen(false)
      void load()
    } catch (e) {
      if (e && typeof e === 'object' && 'errorFields' in e) return
      message.error(errMsg(e, '操作失败'))
    }
  }, [form, materials, scopeParams, editingId, load])

  const handleConfirm = useCallback(async (row: OutboundOrder) => {
    try {
      await confirmOutboundOrder(row.id)
      message.success('已确认出库，库存已扣减')
      void load()
    } catch (e) {
      message.error(errMsg(e, '确认失败'))
    }
  }, [load])

  const handleDelete = useCallback(async (row: OutboundOrder) => {
    try {
      await deleteOutboundOrder(row.id)
      message.success('已删除')
      void load()
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    }
  }, [load])

  const handleRevise = useCallback(async (row: OutboundOrder) => {
    try {
      await reviseOutboundOrder(row.id, '退回修正')
      message.success('已退回草稿')
      void load()
    } catch (e) {
      message.error(errMsg(e, '退回失败'))
    }
  }, [load])

  // 稳定 columns 引用：依赖 navigate（稳定）+ 回调（已稳定）
  const columns = useMemo<ColumnsType<OutboundOrder>>(() => [
    { title: '出库单号', dataIndex: 'doc_no', key: 'doc_no', minWidth: 150 },
    { title: '物料', key: 'material_name', minWidth: 120, render: (_, r) => r.material_name ?? r.material_id },
    { title: '批次', dataIndex: 'lot_no', key: 'lot_no', width: 100 },
    { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 80 },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (s: string) => <Tag color={STATUS_COLOR[s] ?? 'default'}>{OUTBOUND_STATUS[s] ?? s}</Tag>,
    },
    {
      title: '操作',
      key: 'actions',
      width: 260,
      render: (_, r) => (
        <Space size={4} wrap>
          <Button type="link" onClick={() => navigate(`/warehouse/outbound/${r.id}`)}>详情</Button>
          {r.status === 'draft' && <Button type="link" onClick={() => void openEdit(r)}>编辑</Button>}
          {r.status === 'draft' && <Button type="link" onClick={() => void handleConfirm(r)}>确认出库</Button>}
          {r.status === 'draft' && (
            <Popconfirm title="确认删除该出库单？" onConfirm={() => void handleDelete(r)}>
              <Button type="link" danger>删除</Button>
            </Popconfirm>
          )}
          {r.status === 'confirmed' && <Button type="link" onClick={() => void handleRevise(r)}>退回修正</Button>}
        </Space>
      ),
    },
  ], [navigate, openEdit, handleConfirm, handleDelete, handleRevise])

  return (
    <PageShell>
      <PageHeader
        title="出库备运"
        subtitle="FQC 通过后成品拣配出库，确认后自动扣减库存并衔接物流发货"
        tags={<EntityCapabilityTags entityKey="outbound" />}
        extra={
          <Space wrap>
            <ListScopeBar />
            <ImportExportToolbar entity="outbound_orders" label="出库单" importable={false} onImported={() => void load()} />
            <Button type="primary" onClick={() => void openCreate()}>新建出库单</Button>
          </Space>
        }
      />
      <GlassCard>
        {!loading && orders.length === 0 ? (
          <EmptyHint
            title="暂无出库单"
            description="创建出库单后可确认扣减库存"
            action={<Button type="primary" onClick={() => void openCreate()}>新建出库单</Button>}
          />
        ) : (
          <Table
            rowKey="id"
            columns={columns}
            dataSource={orders}
            loading={loading}
            // 大列表开启纵向虚拟化（rendering-content-visibility）
            scroll={{ x: isMobile ? 720 : 720, y: 520 }}
            pagination={{
              current: page,
              total,
              onChange: (p) => setPage(p),
            }}
          />
        )}
      </GlassCard>

      <Modal
        title={editingId ? '编辑出库单' : '新建出库单'}
        open={formOpen}
        onCancel={() => setFormOpen(false)}
        onOk={submitForm}
        width={480}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="material_id" label="物料" rules={[{ required: true }]}>
            <Select options={materials} placeholder="选择物料" disabled={!!editingId} />
          </Form.Item>
          <Form.Item name="warehouse_id" label="仓库" rules={[{ required: true }]}>
            <Select options={warehouses} placeholder="选择仓库" disabled={!!editingId} />
          </Form.Item>
          <Form.Item name="lot_no" label="批次号"><Input /></Form.Item>
          <Form.Item name="quantity" label="数量" rules={[{ required: true }]}>
            <InputNumber min={0.001} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="correlation_id" label="链路标识">
            <Input placeholder="默认继承项目/批次上下文" />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
