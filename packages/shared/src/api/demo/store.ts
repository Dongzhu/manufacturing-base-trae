import { FIELD_MODULES } from '../../config/fieldModules'
import { ENTITY_CAPABILITIES } from '../../config/entityCapabilities'
import { STAGE_MAP } from '../../config/processFlow'
import {
  onInspectionPassed,
  onProductionComplete,
  onProductionStart,
  onPurchaseReceived,
  onShipmentDelivered,
  warehouseIssueSync,
  warehouseReceiptSync,
} from './chain-sync'
import {
  confirmField,
  confirmOutbound,
  createField,
  createOutbound,
  deleteField,
  deleteOutbound,
  getField,
  getOutbound,
  listField,
  listOutbound,
  reviseField,
  updateField,
  updateOutbound,
} from './field-handlers'
import {
  DEMO_ACCEPTANCES,
  DEMO_ASSETS,
  DEMO_DELIVERY_RECEIPTS,
  DEMO_INSTALLATIONS,
  DEMO_OUTBOUND_ORDERS,
  DEMO_WAREHOUSE_TRANSACTIONS,
} from './field-seed'
import { createDemoToken } from './mode'
import {
  advanceBatchStage,
  createBatch,
  createProject,
  deleteBatch,
  deleteProject,
  filterByScope,
  getBatch,
  getProject,
  getProjectBatchOptions,
  listBatches,
  listProjects,
  mergeBatches,
  projectsStore,
  resolveScopeCorrelation,
  splitBatch,
  updateBatch,
  updateProject,
} from './projects-store'
import {
  DEMO_BOMS,
  DEMO_CONTRACTS,
  DEMO_CUSTOM_TEMPLATES,
  DEMO_CUSTOMERS,
  DEMO_INSPECTIONS,
  DEMO_INVENTORY,
  DEMO_INVOICES,
  DEMO_MATERIALS,
  DEMO_PRODUCTION_ORDERS,
  DEMO_PRODUCTS,
  DEMO_PURCHASE_ORDERS,
  DEMO_SALES_ORDERS,
  DEMO_SHIPMENTS,
  DEMO_SUPPLIERS,
  DEMO_TEMPLATES,
  DEMO_USER,
  DEMO_USERS,
  DEMO_WAREHOUSES,
} from './seed-data'
import type { DemoStore } from './store-types'

type DemoTraceEvent = {
  id: string
  event_type: string
  aggregate_type: string
  aggregate_id: string
  correlation_id: string
  event_data: string
  occurred_at: string
}

function clone<T>(v: T): T {
  return JSON.parse(JSON.stringify(v)) as T
}

const PURCHASE_ACTIONS: Record<string, string> = {
  submit: 'submitted',
  approve: 'approved',
  reject: 'rejected',
  ship: 'shipped',
  receive: 'received',
  close: 'closed',
  cancel: 'cancelled',
}

const PRODUCTION_ACTIONS: Record<string, string> = {
  release: 'released',
  start: 'in_progress',
  pause: 'paused',
  resume: 'in_progress',
  inspect: 'quality_check',
  complete: 'completed',
  close: 'closed',
  cancel: 'cancelled',
}

const SHIPMENT_ACTIONS: Record<string, string> = {
  shipped: 'shipped',
  in_transit: 'in_transit',
  delivered: 'delivered',
  exception: 'exception',
  closed: 'closed',
}

const SALES_ORDER_ACTIONS: Record<string, string> = {
  confirm: 'confirmed',
  ship: 'shipped',
  close: 'closed',
  cancel: 'cancelled',
}

let orderSeq = 10
let prodSeq = 10
let inspSeq = 10
let supSeq = 10
let matSeq = 10
let shipSeq = 10
let invSeq = 10
let ctSeq = 10
let tplSeq = 10
let bomSeq = 10
let fileSeq = 10
let custSeq = 10
let soSeq = 10
let traceSeq = 1

export const demoStore: DemoStore & {
  traces: Map<string, DemoTraceEvent[]>
  boms: Array<{
    id: string
    product_id: string
    version: string
    is_active: boolean
    remark?: string
    items?: unknown[]
  }>
} = {
  suppliers: clone(DEMO_SUPPLIERS),
  materials: clone(DEMO_MATERIALS),
  purchaseOrders: clone(DEMO_PURCHASE_ORDERS),
  products: clone(DEMO_PRODUCTS),
  productionOrders: clone(DEMO_PRODUCTION_ORDERS),
  inspections: clone(DEMO_INSPECTIONS),
  warehouses: clone(DEMO_WAREHOUSES),
  inventory: clone(DEMO_INVENTORY),
  customers: clone(DEMO_CUSTOMERS),
  salesOrders: clone(DEMO_SALES_ORDERS),
  shipments: clone(DEMO_SHIPMENTS),
  invoices: clone(DEMO_INVOICES),
  contracts: clone(DEMO_CONTRACTS),
  deliveryReceipts: clone(DEMO_DELIVERY_RECEIPTS),
  installations: clone(DEMO_INSTALLATIONS),
  acceptances: clone(DEMO_ACCEPTANCES),
  assets: clone(DEMO_ASSETS),
  outboundOrders: clone(DEMO_OUTBOUND_ORDERS),
  transactions: clone(DEMO_WAREHOUSE_TRANSACTIONS),
  customTemplates: clone(DEMO_CUSTOM_TEMPLATES),
  qualityTemplates: clone(DEMO_TEMPLATES),
  payments: [],
  boms: clone(DEMO_BOMS),
  traces: new Map<string, DemoTraceEvent[]>(),
}

function recordTrace(orderId: string, eventType: string, aggregateType: string, correlationId: string, data: unknown) {
  const events = demoStore.traces.get(orderId) ?? []
  events.unshift({
    id: `tr-${traceSeq++}`,
    event_type: eventType,
    aggregate_type: aggregateType,
    aggregate_id: orderId,
    correlation_id: correlationId,
    event_data: JSON.stringify(data),
    occurred_at: new Date().toISOString(),
  })
  demoStore.traces.set(orderId, events)
}

function mockReport(title: string) {
  return { report_url: '/demo/report.html', file_id: `file-${Date.now()}`, title }
}

export function purchaseAction(orderId: string, action: string) {
  const order = demoStore.purchaseOrders.find((o) => o.id === orderId)
  if (!order) throw new Error('采购单不存在')
  const next = PURCHASE_ACTIONS[action]
  if (!next) throw new Error(`未知操作: ${action}`)
  order.status = next
  if (action === 'receive') onPurchaseReceived(demoStore, order)
  recordTrace(orderId, action, 'purchase_order', order.correlation_id, { status: next })
  return order
}

export function createPurchaseOrder(body: {
  supplier_id: string
  remark?: string
  project_id?: string
  batch_id?: string
  items: { material_id: string; quantity: number; unit_price: number; lot_no?: string }[]
}) {
  const supplier = demoStore.suppliers.find((s) => (s as { id: string }).id === body.supplier_id)
  if (!supplier) throw new Error('供应商不存在')
  let correlation_id: string = crypto.randomUUID()
  let project_id = body.project_id
  let batch_id = body.batch_id
  if (body.batch_id) {
    const batch = projectsStore.batches.find((b) => b.id === body.batch_id)
    if (batch) {
      correlation_id = batch.correlation_id
      project_id = batch.project_id
      batch_id = batch.id
    }
  } else if (body.project_id) {
    const project = projectsStore.projects.find((p) => p.id === body.project_id)
    if (project) correlation_id = project.root_correlation_id
  }
  const items = body.items.map((item, i) => {
    const material = demoStore.materials.find((m) => m.id === item.material_id)
    const amount = item.quantity * item.unit_price
    return {
      id: `pi-new-${Date.now()}-${i}`,
      material_id: item.material_id,
      material,
      quantity: item.quantity,
      unit_price: item.unit_price,
      amount,
      lot_no: item.lot_no,
    }
  })
  const total_amount = items.reduce((s, x) => s + x.amount, 0)
  const order = {
    id: `p1000001-0000-0000-0000-0000000000${orderSeq++}`,
    order_no: `PO${Date.now()}`,
    supplier_id: body.supplier_id,
    supplier,
    project_id,
    batch_id,
    correlation_id,
    status: 'draft',
    order_date: new Date().toISOString().slice(0, 10),
    total_amount,
    currency: 'CNY',
    remark: body.remark,
    created_at: new Date().toISOString(),
    items,
  }
  demoStore.purchaseOrders.unshift(order)
  return order
}

export function productionAction(orderId: string, action: string) {
  const order = demoStore.productionOrders.find((o) => o.id === orderId)
  if (!order) throw new Error('生产工单不存在')
  const next = PRODUCTION_ACTIONS[action]
  if (!next) throw new Error(`未知操作: ${action}`)
  order.status = next
  if (action === 'start') onProductionStart(demoStore, order as never)
  if (action === 'complete') onProductionComplete(demoStore, order as never)
  return order
}

export function createProductionOrder(body: {
  product_id: string
  planned_qty: number
  planned_start?: string
  planned_end?: string
  project_id?: string
  batch_id?: string
  remark?: string
}) {
  const product = demoStore.products.find((p) => p.id === body.product_id)
  if (!product) throw new Error('产品不存在')
  let correlation_id: string = crypto.randomUUID()
  let project_id = body.project_id
  let batch_id = body.batch_id
  if (body.batch_id) {
    const batch = projectsStore.batches.find((b) => b.id === body.batch_id)
    if (batch) {
      correlation_id = batch.correlation_id
      project_id = batch.project_id
      batch_id = batch.id
    }
  } else if (body.project_id) {
    const project = projectsStore.projects.find((p) => p.id === body.project_id)
    if (project) correlation_id = project.root_correlation_id
  }
  const order = {
    id: `pr100001-0000-0000-0000-0000000000${prodSeq++}`,
    order_no: `MO${Date.now()}`,
    product_id: body.product_id,
    product,
    project_id,
    batch_id,
    correlation_id,
    status: 'planned',
    planned_qty: body.planned_qty,
    completed_qty: 0,
    planned_start: body.planned_start,
    planned_end: body.planned_end,
    remark: body.remark,
    created_at: new Date().toISOString(),
  }
  demoStore.productionOrders.unshift(order)
  return order
}

export function shipmentAction(shipmentId: string, action: string) {
  const sh = demoStore.shipments.find((s) => s.id === shipmentId)
  if (!sh) throw new Error('发货单不存在')
  const next = SHIPMENT_ACTIONS[action]
  if (!next) throw new Error(`未知操作: ${action}`)
  sh.status = next
  if (!sh.tracks) sh.tracks = []
  sh.tracks.unshift({ status: next, location: '演示节点', tracked_at: new Date().toISOString() })
  if (next === 'delivered') onShipmentDelivered(demoStore, sh)
  return sh
}

export function salesOrderAction(orderId: string, action: string) {
  const order = demoStore.salesOrders.find((o) => o.id === orderId)
  if (!order) throw new Error('销售订单不存在')
  const next = SALES_ORDER_ACTIONS[action]
  if (!next) throw new Error(`未知操作: ${action}`)
  order.status = next
  return order
}

export function invoiceAction(invoiceId: string, action: string, body?: { amount?: number; payment_method?: string }) {
  const inv = demoStore.invoices.find((i) => i.id === invoiceId)
  if (!inv) throw new Error('发票不存在')
  if (action === 'send') {
    inv.status = 'sent'
    return inv
  }
  if (action === 'pay') {
    inv.status = 'paid'
    const payment = {
      id: `pay-${Date.now()}`,
      payment_no: `PAY${Date.now()}`,
      invoice_id: inv.id,
      amount: body?.amount ?? inv.total_amount,
      payment_method: body?.payment_method ?? 'bank_transfer',
      paid_at: new Date().toISOString(),
    }
    demoStore.payments.unshift(payment)
    return { invoice: inv, payment }
  }
  throw new Error(`未知操作: ${action}`)
}

function scopeFromParams(params?: Record<string, unknown>) {
  return {
    project_id: params?.project_id as string | undefined,
    batch_id: params?.batch_id as string | undefined,
    correlation_id: params?.correlation_id as string | undefined,
  }
}

export function buildDashboardSummary(params?: Record<string, unknown>) {
  const scope = scopeFromParams(params)
  const pos = filterByScope(demoStore.purchaseOrders, scope)
  const mos = filterByScope(demoStore.productionOrders, scope)
  const insps = filterByScope(demoStore.inspections, scope)
  const ships = filterByScope(demoStore.shipments, scope)
  const invs = filterByScope(demoStore.invoices, scope)
  const pending = insps.filter((i) => i.result === 'pending').length
  const passed = insps.filter((i) => i.result === 'passed' || i.result === 'pass').length
  const total = pending + passed
  const project = scope.project_id ? projectsStore.projects.find((p) => p.id === scope.project_id) : undefined
  const batch = scope.batch_id ? projectsStore.batches.find((b) => b.id === scope.batch_id) : undefined
  const stage = batch?.current_stage ?? project?.current_stage
  const flowProgress = stage ? ((STAGE_MAP[stage]?.order ?? 1) / 9) * 100 : undefined
  return {
    scope: scope.project_id || scope.batch_id || scope.correlation_id ? scope : undefined,
    context_label: batch ? `${batch.lot_no}` : project ? `${project.code} · ${project.name}` : undefined,
    flow_progress: flowProgress,
    purchase_orders: pos.length,
    production_orders: mos.length,
    pending_inspections: pending,
    inventory_items: demoStore.inventory.length,
    low_stock_items: demoStore.inventory.filter((i) => i.quantity < 10).length,
    shipments_in_transit: ships.filter((s) => s.status === 'shipped' || s.status === 'in_transit').length,
    unpaid_invoices: invs.filter((i) => i.status === 'draft' || i.status === 'sent').length,
    inspection_pass_rate: total > 0 ? (passed / total) * 100 : 0,
    recent_orders: pos.slice(0, 5).map((o) => ({
      id: o.id,
      order_no: o.order_no,
      type: 'purchase',
      status: o.status,
      amount: o.total_amount,
      correlation_id: o.correlation_id,
      created_at: o.created_at,
    })),
    pipeline: [
      { key: 'purchase', label: '采购', count: pos.filter((o) => o.status === 'approved').length, status: 'active' },
      { key: 'production', label: '生产', count: mos.filter((o) => o.status === 'in_progress').length, status: 'active' },
      { key: 'quality', label: '质检', count: pending, status: pending > 0 ? 'warning' : 'active' },
      { key: 'warehouse', label: '仓储', count: demoStore.inventory.length, status: 'active' },
      { key: 'logistics', label: '物流', count: ships.filter((s) => ['shipped', 'in_transit'].includes(s.status)).length, status: 'active' },
      { key: 'finance', label: '财务', count: invs.filter((i) => i.status === 'draft' || i.status === 'sent').length, status: 'warning' },
    ],
  }
}

export function buildTraceGraph(correlationId: string) {
  const po = demoStore.purchaseOrders.find((o) => o.correlation_id === correlationId)
  const mo = demoStore.productionOrders.find((o) => o.correlation_id === correlationId)
  const iq = demoStore.inspections.find((i) => i.correlation_id === correlationId)
  const sh = demoStore.shipments.find((s) => s.correlation_id === correlationId)
  const inv = demoStore.invoices.find((i) => i.correlation_id === correlationId)
  const nodes: { id: string; label: string; type: string; timestamp?: string }[] = []
  const edges: { source: string; target: string; label: string }[] = []
  let prev: string | null = null
  const add = (id: string, type: string, label: string, status: string, ts?: string) => {
    nodes.push({ id, type, label: `${label} (${status})`, timestamp: ts })
    if (prev) edges.push({ source: prev, target: id, label: 'next' })
    prev = id
  }
  if (po) add('n-po', 'purchase_order', po.order_no, po.status, po.created_at)
  if (iq) add('n-iq', 'inspection', iq.inspection_no, iq.result, iq.created_at)
  if (mo) add('n-mo', 'production_order', mo.order_no, mo.status, mo.created_at)
  if (sh) add('n-sh', 'shipment', sh.shipment_no, sh.status, sh.created_at)
  if (inv) add('n-inv', 'invoice', inv.invoice_no, inv.status, inv.created_at)
  if (nodes.length === 0) {
    return { correlation_id: correlationId, nodes: [{ id: 'empty', type: 'info', label: '暂无关联节点' }], edges: [] }
  }
  return { correlation_id: correlationId, nodes, edges }
}

function filterContracts(params?: Record<string, unknown>) {
  const scope = scopeFromParams(params)
  let list = filterByScope(demoStore.contracts, scope)
  const status = params?.status as string | undefined
  if (status) list = list.filter((c) => c.status === status)
  const contractType = params?.contract_type as string | undefined
  if (contractType) list = list.filter((c) => c.contract_type === contractType)
  const stage = params?.stage as string | undefined
  if (stage) list = list.filter((c) => c.stage === stage)
  const view = params?.view as string | undefined
  if (view === 'finance') list = list.filter((c) => ['purchase', 'sales', 'finance', 'framework'].includes(c.contract_type))
  if (view === 'goods') list = list.filter((c) => c.material_name || c.batch_id)
  if (view === 'stage') list = list.filter((c) => c.stage)
  if (view === 'project') list = list.filter((c) => c.project_id)
  const refType = params?.reference_type as string | undefined
  if (refType) list = list.filter((c) => c.reference_type === refType)
  const refId = params?.reference_id as string | undefined
  if (refId) list = list.filter((c) => c.reference_id === refId)
  const search = params?.search as string | undefined
  if (search) {
    const q = search.toLowerCase()
    list = list.filter(
      (c) =>
        c.contract_no.toLowerCase().includes(q) ||
        c.title.toLowerCase().includes(q) ||
        (c.party_name ?? '').toLowerCase().includes(q) ||
        (c.material_name ?? '').toLowerCase().includes(q),
    )
  }
  return list
}

function listContractsDemo(params?: Record<string, unknown>) {
  return pageSlice(filterContracts(params), Number(params?.page ?? 1), Number(params?.page_size ?? 20))
}

function buildContractSummaryDemo(params?: Record<string, unknown>) {
  const list = filterContracts(params)
  const by_status: Record<string, number> = {}
  const by_type: Record<string, number> = {}
  const projectMap = new Map<string, { count: number; total: number; pending: number; signed: number }>()
  const stageMap = new Map<string, { count: number; total: number; pending: number; signed: number }>()
  for (const c of list) {
    by_status[c.status] = (by_status[c.status] ?? 0) + 1
    by_type[c.contract_type] = (by_type[c.contract_type] ?? 0) + 1
    if (c.project_id) {
      const p = projectMap.get(c.project_id) ?? { count: 0, total: 0, pending: 0, signed: 0 }
      p.count += 1
      p.total += c.total_amount
      if (c.status === 'draft' || c.status === 'pending') p.pending += 1
      if (c.status === 'signed' || c.status === 'executing') p.signed += 1
      projectMap.set(c.project_id, p)
    }
    if (c.stage) {
      const s = stageMap.get(c.stage) ?? { count: 0, total: 0, pending: 0, signed: 0 }
      s.count += 1
      s.total += c.total_amount
      if (c.status === 'draft' || c.status === 'pending') s.pending += 1
      if (c.status === 'signed' || c.status === 'executing') s.signed += 1
      stageMap.set(c.stage, s)
    }
  }
  const projectLabel = (id: string) => projectsStore.projects.find((p) => p.id === id)?.name ?? id
  const stageLabel = (key: string) => STAGE_MAP[key as keyof typeof STAGE_MAP]?.label ?? key
  return {
    total: list.length,
    by_status,
    by_type,
    dimensions: {
      project: [...projectMap.entries()].map(([key, v]) => ({ key, label: projectLabel(key), count: v.count, total_amount: v.total, pending_count: v.pending, signed_count: v.signed })),
      stage: [...stageMap.entries()].map(([key, v]) => ({ key, label: stageLabel(key), count: v.count, total_amount: v.total, pending_count: v.pending, signed_count: v.signed })),
      goods: [],
      finance: Object.entries(by_type)
        .filter(([k]) => ['purchase', 'sales', 'finance', 'framework'].includes(k))
        .map(([key, count]) => ({ key, label: key, count, total_amount: list.filter((c) => c.contract_type === key).reduce((s, c) => s + c.total_amount, 0), pending_count: 0, signed_count: 0 })),
    },
  }
}

function contractActionDemo(id: string, action: string) {
  const c = demoStore.contracts.find((x) => x.id === id)
  if (!c) throw new Error('合同不存在')
  const next: Record<string, string> = { submit: 'pending', sign: 'signed', execute: 'executing', complete: 'completed', terminate: 'terminated' }
  const status = next[action]
  if (!status) throw new Error('未知操作')
  c.status = status
  return c
}

function buildLinkGraph(correlationId: string) {
  const batch = projectsStore.batches.find((b) => b.correlation_id === correlationId)
  const project = batch
    ? projectsStore.projects.find((p) => p.id === batch.project_id)
    : projectsStore.projects.find((p) => p.root_correlation_id === correlationId)
  const links: Array<Record<string, string | undefined>> = []
  const push = (
    entity_type: string,
    entity: { id: string; status: string; created_at?: string },
    doc_no: string,
    stage: string,
    route_hint: string,
  ) => {
    links.push({
      entity_type,
      entity_id: entity.id,
      doc_no,
      stage,
      status: entity.status,
      project_id: batch?.project_id ?? project?.id,
      batch_id: batch?.id,
      correlation_id: correlationId,
      created_at: entity.created_at ?? new Date().toISOString(),
      route_hint,
    })
  }
  demoStore.purchaseOrders.filter((o) => o.correlation_id === correlationId).forEach((o) => push('purchase_order', o, o.order_no, 'procurement', `/purchase/orders/${o.id}`))
  demoStore.productionOrders.filter((o) => o.correlation_id === correlationId).forEach((o) => push('production_order', o, o.order_no, 'production', `/production/orders/${o.id}`))
  demoStore.inspections.filter((i) => i.correlation_id === correlationId).forEach((i) => push('quality_inspection', { id: i.id, status: i.result, created_at: i.created_at }, i.inspection_no, 'quality', `/quality/inspections/${i.id}`))
  demoStore.shipments.filter((s) => s.correlation_id === correlationId).forEach((s) => push('shipment', s, s.shipment_no, 'shipping', `/logistics/shipments/${s.id}`))
  demoStore.invoices.filter((i) => i.correlation_id === correlationId).forEach((i) => push('invoice', i, i.invoice_no, 'finance', `/finance/invoices/${i.id}`))
  demoStore.contracts.filter((c) => c.correlation_id === correlationId).forEach((c) => push('contract', c, c.contract_no, c.stage ?? 'procurement', `/contracts/${c.id}`))
  return {
    correlation_id: correlationId,
    project: project ? { id: project.id, code: project.code, name: project.name } : undefined,
    batch: batch ? { id: batch.id, code: batch.lot_no, name: batch.material_name } : undefined,
    flow_line_id: batch?.flow_line_id ?? project?.flow_line_id,
    current_stage: batch?.current_stage ?? project?.current_stage,
    links,
  }
}

function pageSlice<T>(items: T[], page = 1, pageSize = 20) {
  const start = (page - 1) * pageSize
  return { items: items.slice(start, start + pageSize), total: items.length, page, page_size: pageSize }
}

function scopedPageSlice<T extends { project_id?: string; batch_id?: string; correlation_id?: string }>(
  items: T[],
  params?: Record<string, unknown>,
) {
  const scope = scopeFromParams(params)
  let list = filterByScope(items, scope)
  const status = params?.status as string | undefined
  if (status) {
    list = list.filter(
      (i) =>
        ('status' in i && (i as { status?: string }).status === status) ||
        ('result' in i && (i as { result?: string }).result === status),
    )
  }
  return pageSlice(list, Number(params?.page ?? 1), Number(params?.page_size ?? 20))
}

function buildDemoPreviewReportHTML(inspectionId: string): string {
  const insp = demoStore.inspections.find((i) => i.id === inspectionId)
  if (!insp) throw new Error('检验单不存在')
  const tpl = demoStore.customTemplates.find((t) => (t as { template_code?: string }).template_code === 'RPT-QC-DEMO') as { content?: string } | undefined
  let html = tpl?.content ?? '<html><body><h1>{{InspectionNo}}</h1></body></html>'
  html = html.replace(/\{\{InspectionNo\}\}/g, insp.inspection_no)
  return html
}

function csvEscape(val: unknown): string {
  const s = val == null ? '' : String(val)
  if (/[",\n]/.test(s)) return `"${s.replace(/"/g, '""')}"`
  return s
}

function toCSV(headers: string[], rows: Record<string, unknown>[]): string {
  const lines = [headers.join(',')]
  for (const row of rows) {
    lines.push(headers.map((h) => csvEscape(row[h])).join(','))
  }
  return lines.join('\n')
}

const DATA_ENTITY_REGISTRY = [
  { key: 'suppliers', label: '供应商', exportable: true, importable: true, columns: [{ key: 'code', label: '编码', required: true }, { key: 'name', label: '名称', required: true }, { key: 'contact_name', label: '联系人' }, { key: 'status', label: '状态' }] },
  { key: 'materials', label: '物料', exportable: true, importable: true, columns: [{ key: 'code', label: '编码', required: true }, { key: 'name', label: '名称', required: true }, { key: 'unit', label: '单位' }, { key: 'category', label: '分类' }] },
  { key: 'purchase_orders', label: '采购订单', exportable: true, importable: false, columns: [{ key: 'order_no', label: '单号' }] },
  { key: 'production_orders', label: '生产工单', exportable: true, importable: false, columns: [{ key: 'order_no', label: '单号' }] },
  { key: 'quality_inspections', label: '质量检验', exportable: true, importable: true, columns: [{ key: 'inspection_no', label: '单号' }, { key: 'inspection_type', label: '类型', required: true }, { key: 'result', label: '结果' }] },
  { key: 'inventory', label: '库存', exportable: true, importable: false, columns: [{ key: 'lot_no', label: '批次' }] },
  { key: 'boms', label: '物料清单', exportable: true, importable: true, columns: [{ key: 'product_code', label: '产品编码', required: true }, { key: 'version', label: '版本', required: true }, { key: 'material_code', label: '物料编码', required: true }, { key: 'quantity', label: '用量', required: true }] },
  { key: 'field_delivery_receipts', label: '签收入库', exportable: true, importable: true, columns: [{ key: 'doc_no', label: '单号', required: true }, { key: 'status', label: '状态' }, { key: 'correlation_id', label: '链路 ID' }, { key: 'remark', label: '备注' }] },
  { key: 'field_installations', label: '安装调试', exportable: true, importable: true, columns: [{ key: 'doc_no', label: '单号', required: true }, { key: 'status', label: '状态' }, { key: 'correlation_id', label: '链路 ID' }, { key: 'remark', label: '备注' }] },
  { key: 'field_acceptances', label: '验收上线', exportable: true, importable: true, columns: [{ key: 'doc_no', label: '单号', required: true }, { key: 'status', label: '状态' }, { key: 'correlation_id', label: '链路 ID' }, { key: 'remark', label: '备注' }] },
  { key: 'field_assets', label: '资产管理', exportable: true, importable: true, columns: [{ key: 'doc_no', label: '单号', required: true }, { key: 'status', label: '状态' }, { key: 'correlation_id', label: '链路 ID' }, { key: 'remark', label: '备注' }] },
  { key: 'contracts', label: '合同', exportable: true, importable: false, columns: [{ key: 'contract_no', label: '合同编号' }, { key: 'title', label: '标题' }, { key: 'contract_type', label: '类型' }, { key: 'status', label: '状态' }, { key: 'total_amount', label: '金额' }] },
]

const FIELD_ENTITY_API: Record<string, string> = {
  field_delivery_receipts: 'field/delivery-receipts',
  field_installations: 'field/installations',
  field_acceptances: 'field/acceptances',
  field_assets: 'field/assets',
}

function fieldStoreKey(entity: string): string | undefined {
  const apiPath = FIELD_ENTITY_API[entity]
  if (!apiPath) return undefined
  return Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)?.storeKey
}

function filterExportRows<T extends Record<string, unknown>>(rows: T[], params?: Record<string, unknown>): T[] {
  let list = filterByScope(rows as Array<{ project_id?: string; batch_id?: string; correlation_id?: string }>, scopeFromParams(params)) as T[]
  const status = params?.status as string | undefined
  if (status) {
    list = list.filter(
      (row) =>
        row.status === status ||
        row.result === status,
    )
  }
  const idsRaw = params?.ids as string | undefined
  if (idsRaw) {
    const ids = idsRaw.split(',').map((s) => s.trim()).filter(Boolean)
    if (ids.length) list = list.filter((row) => ids.includes(String(row.id)))
  }
  return list
}

export function buildDemoExportCSV(entity: string, params?: Record<string, unknown>): string {
  return buildDemoExport(entity, params).content
}

export function buildDemoExport(entity: string, params?: Record<string, unknown>): { content: string; content_type: string } {
  const format = String(params?.format ?? 'csv')
  let headers: string[] = []
  let rows: Record<string, unknown>[] = []

  switch (entity) {
    case 'suppliers':
      headers = ['code', 'name', 'contact_name', 'status']
      rows = filterExportRows(demoStore.suppliers as Record<string, unknown>[], params)
      break
    case 'materials':
      headers = ['code', 'name', 'unit', 'category']
      rows = filterExportRows(demoStore.materials as Record<string, unknown>[], params)
      break
    case 'purchase_orders':
      headers = ['order_no', 'status', 'total_amount']
      rows = filterExportRows(demoStore.purchaseOrders as Record<string, unknown>[], params)
      break
    case 'production_orders':
      headers = ['order_no', 'status', 'planned_qty']
      rows = filterExportRows(demoStore.productionOrders as Record<string, unknown>[], params)
      break
    case 'quality_inspections':
      headers = ['inspection_no', 'inspection_type', 'result']
      rows = filterExportRows(demoStore.inspections as Record<string, unknown>[], params)
      break
    case 'inventory':
      headers = ['lot_no', 'quantity']
      rows = filterExportRows(demoStore.inventory as Record<string, unknown>[], params)
      break
    case 'boms':
      headers = ['version', 'is_active']
      rows = filterExportRows(demoStore.boms as Record<string, unknown>[], params)
      break
    case 'shipments':
      headers = ['shipment_no', 'status', 'carrier']
      rows = filterExportRows(demoStore.shipments as Record<string, unknown>[], params)
      break
    case 'invoices':
      headers = ['invoice_no', 'status', 'total_amount']
      rows = filterExportRows(demoStore.invoices as Record<string, unknown>[], params)
      break
    case 'payments':
      headers = ['payment_no', 'amount', 'payment_method']
      rows = filterExportRows(demoStore.payments as Record<string, unknown>[], params)
      break
    case 'outbound_orders':
      headers = ['doc_no', 'status', 'quantity']
      rows = filterExportRows(demoStore.outboundOrders as Record<string, unknown>[], params)
      break
    case 'projects':
      headers = ['code', 'name', 'status']
      rows = filterExportRows(projectsStore.projects as unknown as Record<string, unknown>[], params)
      break
    case 'contracts':
      headers = ['contract_no', 'title', 'contract_type', 'status', 'total_amount', 'party_name']
      rows = filterExportRows(demoStore.contracts as Record<string, unknown>[], params)
      break
    case 'field_delivery_receipts':
    case 'field_installations':
    case 'field_acceptances':
    case 'field_assets': {
      const storeKey = fieldStoreKey(entity)
      if (!storeKey) throw new Error(`演示模式不支持导出: ${entity}`)
      headers = ['doc_no', 'status', 'correlation_id', 'remark']
      rows = filterExportRows((demoStore as unknown as Record<string, Record<string, unknown>[]>)[storeKey], params)
      break
    }
    default:
      throw new Error(`演示模式不支持导出: ${entity}`)
  }

  if (format === 'json') {
    return { content: JSON.stringify(rows, null, 2), content_type: 'application/json' }
  }
  return { content: toCSV(headers, rows), content_type: 'text/csv' }
}

type DemoImportResult = {
  operation_id: string
  total_rows: number
  success_rows: number
  failed_rows: number
  errors: string[]
}

function parseCSVRows(text: string): string[][] {
  const lines = text.replace(/^\uFEFF/, '').trim().split(/\r?\n/).filter(Boolean)
  return lines.map((line) => {
    const cells: string[] = []
    let cur = ''
    let inQuote = false
    for (let i = 0; i < line.length; i++) {
      const ch = line[i]
      if (inQuote) {
        if (ch === '"' && line[i + 1] === '"') { cur += '"'; i++ }
        else if (ch === '"') inQuote = false
        else cur += ch
      } else if (ch === '"') inQuote = true
      else if (ch === ',') { cells.push(cur.trim()); cur = '' }
      else cur += ch
    }
    cells.push(cur.trim())
    return cells
  })
}

function mapImportHeader(headerCells: string[], columns: Array<{ key: string; label: string }>): Record<number, string> {
  const map: Record<number, string> = {}
  for (let i = 0; i < headerCells.length; i++) {
    const col = columns.find((c) => c.key === headerCells[i] || c.label === headerCells[i])
    if (col) map[i] = col.key
  }
  return map
}

function importDemoRow(entity: string, row: Record<string, string>) {
  switch (entity) {
    case 'suppliers': {
      const code = row.code?.trim()
      if (!code) throw new Error('编码必填')
      if ((demoStore.suppliers as Array<{ code?: string }>).some((s) => s.code === code)) throw new Error(`编码 ${code} 已存在`)
      demoStore.suppliers.unshift({ id: `sup-${supSeq++}`, code, name: row.name?.trim() || code, contact_name: row.contact_name || undefined, status: row.status || 'active' })
      return
    }
    case 'materials': {
      const code = row.code?.trim()
      if (!code) throw new Error('编码必填')
      if (demoStore.materials.some((m) => (m as { code?: string }).code === code)) throw new Error(`编码 ${code} 已存在`)
      demoStore.materials.unshift({ id: `mat-${matSeq++}`, code, name: row.name?.trim() || code, unit: row.unit || 'pcs', category: row.category || undefined } as never)
      return
    }
    case 'quality_inspections': {
      const inspection_type = row.inspection_type?.trim()
      if (!inspection_type) throw new Error('检验类型必填')
      demoStore.inspections.unshift({
        id: `q-${inspSeq++}`, inspection_no: row.inspection_no?.trim() || `QC${Date.now()}`, inspection_type,
        result: row.result || 'pending', correlation_id: row.correlation_id || crypto.randomUUID(),
        material_id: demoStore.materials[0]?.id ?? '', lot_no: 'LOT-IMPORT', created_at: new Date().toISOString(),
      })
      return
    }
    case 'boms': {
      const product = demoStore.products.find((p) => p.code === row.product_code)
      if (!product) throw new Error(`产品不存在: ${row.product_code}`)
      const material = demoStore.materials.find((m) => (m as { code?: string }).code === row.material_code)
      if (!material) throw new Error(`物料不存在: ${row.material_code}`)
      const version = row.version?.trim() || 'V1.0'
      let bom = (demoStore.boms as Array<{ id: string; product_id: string; version: string; is_active: boolean; items?: unknown[] }>).find((b) => b.product_id === product.id && b.version === version)
      if (!bom) {
        bom = { id: `bom-${bomSeq++}`, product_id: product.id, version, is_active: false, items: [] }
        demoStore.boms.unshift(bom)
      }
      bom.items = [...(bom.items ?? []), { material_id: material.id, quantity: Number(row.quantity) || 1, unit: row.unit || 'pcs' }]
      return
    }
    default: {
      const apiPath = FIELD_ENTITY_API[entity]
      if (!apiPath) throw new Error(`不支持导入: ${entity}`)
      const docNo = row.doc_no?.trim()
      if (!docNo) throw new Error('单号必填')
      const storeKey = fieldStoreKey(entity)
      if (storeKey) {
        const list = (demoStore as unknown as Record<string, Array<{ doc_no: string }>>)[storeKey]
        if (list.some((d) => d.doc_no === docNo)) throw new Error(`单号 ${docNo} 已存在`)
      }
      createField(demoStore, apiPath, { doc_no: docNo, status: row.status || 'draft', correlation_id: row.correlation_id || crypto.randomUUID(), remark: row.remark || undefined })
    }
  }
}

export function handleDemoImport(entity: string, fileContent: string, fileName?: string): DemoImportResult {
  const def = DATA_ENTITY_REGISTRY.find((d) => d.key === entity)
  if (!def?.importable) throw new Error(`演示模式不支持导入: ${entity}`)
  let rows: Record<string, string>[] = []
  const trimmed = fileContent.trim()
  if (fileName?.endsWith('.json') || trimmed.startsWith('{') || trimmed.startsWith('[')) {
    const parsed = JSON.parse(trimmed) as unknown
    const list = Array.isArray(parsed) ? parsed : (parsed as { rows?: Record<string, unknown>[] }).rows ?? []
    rows = list.map((r) => Object.fromEntries(Object.entries(r as Record<string, unknown>).map(([k, v]) => [k, String(v ?? '')])))
  } else {
    const table = parseCSVRows(fileContent)
    if (table.length < 2) throw new Error('文件无数据行')
    const headerMap = mapImportHeader(table[0], def.columns)
    if (!Object.keys(headerMap).length) throw new Error('无法识别表头，请使用导出模板格式')
    for (let ri = 1; ri < table.length; ri++) {
      const row: Record<string, string> = {}
      for (const [idx, key] of Object.entries(headerMap)) row[key] = table[ri][Number(idx)] ?? ''
      rows.push(row)
    }
  }
  const errors: string[] = []
  let success = 0
  for (let i = 0; i < rows.length; i++) {
    try {
      for (const col of def.columns) {
        if (col.required && !rows[i][col.key]?.trim()) throw new Error(`缺少必填列 ${col.label ?? col.key}`)
      }
      importDemoRow(entity, rows[i])
      success++
    } catch (e) {
      errors.push(`第 ${i + 2} 行: ${e instanceof Error ? e.message : '导入失败'}`)
    }
  }
  return { operation_id: crypto.randomUUID(), total_rows: rows.length, success_rows: success, failed_rows: rows.length - success, errors }
}

export function handleDemoGet(url: string, params?: Record<string, unknown>) {
  const path = url.replace(/^\//, '')
  const page = Number(params?.page ?? 1)
  const pageSize = Number(params?.page_size ?? 20)

  switch (path) {
    case 'health':
      return { status: 'ok', version: '0.7.0-demo', database: 'demo' }
    case 'auth/me':
      return DEMO_USER
    case 'auth/users':
      return DEMO_USERS
    case 'dashboard/summary':
      return buildDashboardSummary(params)
    case 'projects':
      return listProjects({ page, page_size: pageSize, status: params?.status as string | undefined })
    case 'projects/batches':
      return listBatches({ page, page_size: pageSize, project_id: params?.project_id as string | undefined, lifecycle: params?.lifecycle as string | undefined })
    case 'projects/options':
      return getProjectBatchOptions()
    case 'purchase/suppliers':
      return pageSlice(demoStore.suppliers, page, pageSize)
    case 'purchase/materials':
      return pageSlice(demoStore.materials, page, pageSize)
    case 'purchase/orders':
      return scopedPageSlice(demoStore.purchaseOrders, params)
    case 'production/products':
      return pageSlice(demoStore.products, page, pageSize)
    case 'production/orders':
      return scopedPageSlice(demoStore.productionOrders, params)
    case 'quality/templates':
      return demoStore.qualityTemplates
    case 'quality/inspections':
      return scopedPageSlice(demoStore.inspections, params)
    case 'warehouse/warehouses':
      return demoStore.warehouses
    case 'warehouse/inventory':
      return pageSlice(demoStore.inventory, page, pageSize)
    case 'warehouse/transactions':
      return pageSlice(demoStore.transactions, page, pageSize)
    case 'warehouse/outbound':
      return listOutbound(demoStore, params as never)
    case 'logistics/customers':
      return demoStore.customers
    case 'logistics/sales-orders':
      return scopedPageSlice(demoStore.salesOrders, params)
    case 'logistics/shipments':
      return scopedPageSlice(demoStore.shipments, params)
    case 'finance/invoices':
      return scopedPageSlice(demoStore.invoices, params)
    case 'contracts':
      return listContractsDemo(params)
    case 'contracts/summary':
      return buildContractSummaryDemo(params)
    case 'finance/payments':
      return pageSlice(demoStore.payments, page, pageSize)
    case 'capabilities/entities':
      return ENTITY_CAPABILITIES
    case 'templates':
      return demoStore.customTemplates
    case 'data/entities':
      return DATA_ENTITY_REGISTRY
    case 'files':
      return []
    case 'traceability/graph':
      return buildTraceGraph(String(params?.correlation_id ?? resolveScopeCorrelation(scopeFromParams(params)) ?? demoStore.purchaseOrders[0]?.correlation_id ?? ''))
    case 'traceability/links':
      return buildLinkGraph(String(params?.correlation_id ?? resolveScopeCorrelation(scopeFromParams(params)) ?? ''))
    default: {
      const exportMatch = path.match(/^data\/export\/([^/]+)$/)
      if (exportMatch) return buildDemoExport(exportMatch[1], params)
      const previewInsp = path.match(/^quality\/inspections\/([^/]+)\/preview-report$/)
      if (previewInsp) return buildDemoPreviewReportHTML(previewInsp[1])
      const previewPo = path.match(/^purchase\/orders\/([^/]+)\/preview-report$/)
      if (previewPo) {
        const po = demoStore.purchaseOrders.find((o) => o.id === previewPo[1])
        if (!po) throw new Error('采购单不存在')
        return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>${po.order_no}</title></head><body><h1>采购单 ${po.order_no}</h1><p>状态：${po.status}</p></body></html>`
      }
      const previewSh = path.match(/^logistics\/shipments\/([^/]+)\/preview-report$/)
      if (previewSh) {
        const sh = demoStore.shipments.find((s) => s.id === previewSh[1])
        if (!sh) throw new Error('发货单不存在')
        return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>${sh.shipment_no}</title></head><body><h1>发货单 ${sh.shipment_no}</h1><p>承运商：${sh.carrier ?? '-'} · 运单号：${sh.tracking_no ?? '-'}</p></body></html>`
      }
      const previewAcc = path.match(/^field\/acceptances\/([^/]+)\/preview-report$/)
      if (previewAcc) {
        const doc = demoStore.acceptances.find((a) => a.id === previewAcc[1])
        if (!doc) throw new Error('验收单不存在')
        return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>${doc.doc_no}</title></head><body><h1>验收报告 ${doc.doc_no}</h1><p>状态：${doc.status}</p></body></html>`
      }
      for (const mod of Object.values(FIELD_MODULES)) {
        if (path === mod.apiPath) return listField(demoStore, mod.apiPath, params as never)
        const m = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)$`))
        if (m) return getField(demoStore, mod.apiPath, m[1])
      }
      const projMatch = path.match(/^projects\/([^/]+)$/)
      if (projMatch && projMatch[1] !== 'batches') return getProject(projMatch[1])
      const batchMatch = path.match(/^projects\/batches\/([^/]+)$/)
      if (batchMatch) return getBatch(batchMatch[1])
      const supMatch = path.match(/^purchase\/suppliers\/([^/]+)$/)
      if (supMatch) return (demoStore.suppliers as Array<{ id: string }>).find((s) => s.id === supMatch[1]) ?? null
      const matMatch = path.match(/^purchase\/materials\/([^/]+)$/)
      if (matMatch) return demoStore.materials.find((m) => m.id === matMatch[1]) ?? null
      const poMatch = path.match(/^purchase\/orders\/([^/]+)$/)
      if (poMatch) return demoStore.purchaseOrders.find((o) => o.id === poMatch[1]) ?? null
      const poTrace = path.match(/^purchase\/orders\/([^/]+)\/trace$/)
      if (poTrace) return demoStore.traces.get(poTrace[1]) ?? []
      const prodMatch = path.match(/^production\/orders\/([^/]+)$/)
      if (prodMatch) return demoStore.productionOrders.find((o) => o.id === prodMatch[1]) ?? null
      const bomListMatch = path.match(/^production\/products\/([^/]+)\/boms$/)
      if (bomListMatch) return (demoStore.boms as Array<{ product_id: string }>).filter((b) => b.product_id === bomListMatch[1])
      const bomMatch = path.match(/^production\/boms\/([^/]+)$/)
      if (bomMatch) return (demoStore.boms as Array<{ id: string }>).find((b) => b.id === bomMatch[1]) ?? null
      const capMatch = path.match(/^capabilities\/entities\/([^/]+)$/)
      if (capMatch) return ENTITY_CAPABILITIES.find((c) => c.key === capMatch[1]) ?? null
      const tplMatch = path.match(/^templates\/([^/]+)$/)
      if (tplMatch) return (demoStore.customTemplates as Array<{ id: string }>).find((t) => t.id === tplMatch[1]) ?? null
      const qtMatch = path.match(/^quality\/templates\/([^/]+)$/)
      if (qtMatch) return (demoStore.qualityTemplates as Array<{ id: string }>).find((t) => t.id === qtMatch[1]) ?? null
      const inspMatch = path.match(/^quality\/inspections\/([^/]+)$/)
      if (inspMatch) {
        const insp = demoStore.inspections.find((i) => i.id === inspMatch[1])
        if (!insp) return null
        return { ...insp, template: clone(DEMO_TEMPLATES)[0] }
      }
      const obMatch = path.match(/^warehouse\/outbound\/([^/]+)$/)
      if (obMatch) return getOutbound(demoStore, obMatch[1])
      const shipMatch = path.match(/^logistics\/shipments\/([^/]+)$/)
      if (shipMatch) return demoStore.shipments.find((s) => s.id === shipMatch[1]) ?? null
      const custMatch = path.match(/^logistics\/customers\/([^/]+)$/)
      if (custMatch) return demoStore.customers.find((c) => c.id === custMatch[1]) ?? null
      const soMatch = path.match(/^logistics\/sales-orders\/([^/]+)$/)
      if (soMatch) return demoStore.salesOrders.find((o) => o.id === soMatch[1]) ?? null
      const invMatch = path.match(/^finance\/invoices\/([^/]+)$/)
      if (invMatch) return demoStore.invoices.find((i) => i.id === invMatch[1]) ?? null
      const contractMatch = path.match(/^contracts\/([^/]+)$/)
      if (contractMatch) return demoStore.contracts.find((c) => c.id === contractMatch[1]) ?? null
      return null
    }
  }
}

export function handleDemoPost(url: string, body?: unknown) {
  const path = url.replace(/^\//, '')

  if (path === 'auth/login') {
    const b = body as { username?: string; password?: string }
    if (b?.username === 'admin' && b?.password === 'admin123') {
      return { access_token: createDemoToken(), refresh_token: '', expires_in: 86400, user: DEMO_USER }
    }
    throw new Error('演示模式仅支持 admin / admin123')
  }

  if (path === 'projects') return createProject(body as Parameters<typeof createProject>[0])
  if (path === 'projects/batches') return createBatch(body as Parameters<typeof createBatch>[0])
  if (path === 'projects/batches/merge') return mergeBatches(body as Parameters<typeof mergeBatches>[0])
  const batchSplit = path.match(/^projects\/batches\/([^/]+)\/split$/)
  if (batchSplit) return splitBatch(batchSplit[1], (body as { splits: Parameters<typeof splitBatch>[1] }).splits)
  const batchAdvance = path.match(/^projects\/batches\/([^/]+)\/advance$/)
  if (batchAdvance) return advanceBatchStage(batchAdvance[1], (body as { stage: Parameters<typeof advanceBatchStage>[1] }).stage)

  if (path === 'purchase/suppliers') {
    const b = body as Record<string, unknown>
    const supplier = { id: `sup-${supSeq++}`, code: String(b.code ?? ''), name: String(b.name ?? ''), status: 'active', ...b }
    demoStore.suppliers.unshift(supplier)
    return supplier
  }
  if (path === 'purchase/materials') {
    const b = body as Record<string, unknown>
    const material = { id: `mat-${matSeq++}`, code: String(b.code ?? ''), name: String(b.name ?? ''), unit: 'pcs', ...b }
    demoStore.materials.unshift(material)
    return material
  }
  if (path === 'purchase/orders') return createPurchaseOrder(body as Parameters<typeof createPurchaseOrder>[0])
  const poReport = path.match(/^purchase\/orders\/([^/]+)\/generate-report$/)
  if (poReport) {
    const po = demoStore.purchaseOrders.find((o) => o.id === poReport[1])
    if (!po) throw new Error('采购单不存在')
    return mockReport(`采购单 ${po.order_no}`)
  }
  const poRevise = path.match(/^purchase\/orders\/([^/]+)\/revise$/)
  if (poRevise) {
    const order = demoStore.purchaseOrders.find((o) => o.id === poRevise[1])
    if (!order) throw new Error('采购单不存在')
    order.status = 'draft'
    return order
  }
  const poAction = path.match(/^purchase\/orders\/([^/]+)\/([^/]+)$/)
  if (poAction && !['revise'].includes(poAction[2])) return purchaseAction(poAction[1], poAction[2])

  if (path === 'production/orders') return createProductionOrder(body as Parameters<typeof createProductionOrder>[0])
  const prodRevise = path.match(/^production\/orders\/([^/]+)\/revise$/)
  if (prodRevise) {
    const order = demoStore.productionOrders.find((o) => o.id === prodRevise[1])
    if (!order) throw new Error('生产工单不存在')
    order.status = 'planned'
    return order
  }
  const prodAction = path.match(/^production\/orders\/([^/]+)\/([^/]+)$/)
  if (prodAction && !['report', 'revise'].includes(prodAction[2])) return productionAction(prodAction[1], prodAction[2])
  const prodReport = path.match(/^production\/orders\/([^/]+)\/report$/)
  if (prodReport) {
    const order = demoStore.productionOrders.find((o) => o.id === prodReport[1])
    if (!order) throw new Error('生产工单不存在')
    const qty = Number((body as { qty?: number })?.qty ?? 1)
    order.completed_qty = Math.min(order.planned_qty, (order.completed_qty ?? 0) + qty)
    return order
  }

  if (path === 'quality/templates') {
    const tpl = { id: `qt-${tplSeq++}`, ...(body as object) }
    demoStore.qualityTemplates.unshift(tpl)
    return tpl
  }
  if (path === 'quality/inspections') {
    const b = body as Record<string, unknown>
    const insp = {
      id: `q-${inspSeq++}`,
      inspection_no: `QC${Date.now()}`,
      inspection_type: String(b.inspection_type ?? 'IQC'),
      result: 'pending',
      correlation_id: String(b.correlation_id ?? crypto.randomUUID()),
      project_id: b.project_id as string | undefined,
      batch_id: b.batch_id as string | undefined,
      material_id: String(b.material_id ?? demoStore.materials[0].id),
      lot_no: String(b.lot_no ?? 'LOT-DEMO'),
      created_at: new Date().toISOString(),
      ...b,
    }
    demoStore.inspections.unshift(insp)
    return insp
  }
  const inspSubmit = path.match(/^quality\/inspections\/([^/]+)\/submit$/)
  if (inspSubmit) {
    const insp = demoStore.inspections.find((i) => i.id === inspSubmit[1])
    if (!insp) throw new Error('检验单不存在')
    const b = body as { measurements?: Record<string, unknown> }
    if (b?.measurements) (insp as { measurements?: Record<string, unknown> }).measurements = b.measurements
    insp.result = 'passed'
    onInspectionPassed(demoStore, insp)
    return insp
  }
  const inspRevise = path.match(/^quality\/inspections\/([^/]+)\/revise$/)
  if (inspRevise) {
    const insp = demoStore.inspections.find((i) => i.id === inspRevise[1])
    if (!insp) throw new Error('检验单不存在')
    insp.result = 'pending'
    return insp
  }
  const inspReport = path.match(/^quality\/inspections\/([^/]+)\/generate-report$/)
  if (inspReport) {
    const insp = demoStore.inspections.find((i) => i.id === inspReport[1])
    if (!insp) throw new Error('检验单不存在')
    ;(insp as { report_generated?: boolean }).report_generated = true
    return mockReport(`${insp.inspection_no} 检验报告`)
  }
  if (path === 'quality/inspections/batch-generate-reports') {
    const ids = ((body as { ids?: string[] })?.ids ?? []) as string[]
    const items = ids.map((id) => {
      const insp = demoStore.inspections.find((i) => i.id === id)
      if (!insp) return { id, inspection_no: '', error: '检验单不存在' }
      if (insp.result === 'pending') return { id, inspection_no: insp.inspection_no, error: '待检不可生成报告' }
      ;(insp as { report_generated?: boolean }).report_generated = true
      return { id, inspection_no: insp.inspection_no, report_url: '/demo/report.html', pdf_report_url: '/demo/report.pdf' }
    })
    const success = items.filter((i) => !i.error).length
    return { total: items.length, success, failed: items.length - success, items }
  }
  if (path === 'quality/inspections/batch-export-reports') {
    const ids = ((body as { ids?: string[] })?.ids ?? []) as string[]
    const html = ids
      .map((id) => {
        try {
          return buildDemoPreviewReportHTML(id)
        } catch {
          return `<!-- 检验单 ${id} 不存在 -->`
        }
      })
      .join('\n<hr/>\n')
    return { content: html, content_type: 'text/html' }
  }

  if (path === 'production/boms') {
    const b = body as Record<string, unknown>
    const bom = { id: `bom-${bomSeq++}`, product_id: String(b.product_id), version: String(b.version ?? 'V1.0'), is_active: Boolean(b.is_active ?? false), items: b.items as unknown[] }
    demoStore.boms.unshift(bom)
    return bom
  }
  const bomActivate = path.match(/^production\/boms\/([^/]+)\/activate$/)
  if (bomActivate) {
    const bom = (demoStore.boms as Array<{ id: string; product_id: string; is_active: boolean }>).find((x) => x.id === bomActivate[1])
    if (!bom) throw new Error('物料清单不存在')
    for (const x of demoStore.boms as Array<{ product_id: string; is_active: boolean }>) {
      if (x.product_id === bom.product_id) x.is_active = false
    }
    bom.is_active = true
    return bom
  }

  if (path === 'templates') {
    const tpl = { id: `ct-${tplSeq++}`, version: 1, ...(body as object) }
    demoStore.customTemplates.unshift(tpl)
    return tpl
  }
  if (path === 'templates/render') {
    const b = body as { entity_type?: string; data?: Record<string, unknown> }
    const tpl = (demoStore.customTemplates as Array<{ entity_type: string; content: string }>).find((t) => t.entity_type === b.entity_type)
    let html = tpl?.content ?? '<html><body><h1>{{InspectionNo}}</h1></body></html>'
    for (const [k, v] of Object.entries(b.data ?? {})) html = html.replace(new RegExp(`\\{\\{${k}\\}\\}`, 'g'), String(v))
    return { html }
  }
  const dataImport = path.match(/^data\/import\/([^/]+)$/)
  if (dataImport) throw new Error('演示模式导入请通过 importEntity 客户端解析文件')

  if (path === 'warehouse/receipt') {
    const b = body as { material_id: string; warehouse_id: string; quantity: number; lot_no?: string; reference_no?: string }
    warehouseReceiptSync(demoStore, { material_id: b.material_id, warehouse_id: b.warehouse_id, quantity: b.quantity, lot_no: b.lot_no ?? 'LOT-DEMO', reference_no: b.reference_no })
    return { ok: true }
  }
  if (path === 'warehouse/issue') {
    const b = body as { material_id: string; warehouse_id: string; quantity: number; lot_no?: string; reference_no?: string }
    warehouseIssueSync(demoStore, { material_id: b.material_id, warehouse_id: b.warehouse_id, quantity: b.quantity, lot_no: b.lot_no ?? 'LOT-DEMO', reference_no: b.reference_no })
    return { ok: true }
  }
  if (path === 'warehouse/outbound') return createOutbound(demoStore, body as Record<string, unknown>)
  const obConfirm = path.match(/^warehouse\/outbound\/([^/]+)\/confirm$/)
  if (obConfirm) return confirmOutbound(demoStore, obConfirm[1])
  const obRevise = path.match(/^warehouse\/outbound\/([^/]+)\/revise$/)
  if (obRevise) {
    const ob = demoStore.outboundOrders.find((o) => o.id === obRevise[1])
    if (!ob) throw new Error('出库单不存在')
    ob.status = 'draft'
    return ob
  }

  if (path === 'logistics/customers') {
    const b = body as Record<string, unknown>
    const customer = {
      id: `cust-${custSeq++}`,
      code: String(b.code ?? ''),
      name: String(b.name ?? ''),
      contact_name: b.contact_name as string | undefined,
      contact_phone: b.contact_phone as string | undefined,
      address: b.address as string | undefined,
      ...b,
    }
    demoStore.customers.unshift(customer)
    return customer
  }
  if (path === 'logistics/sales-orders') {
    const b = body as {
      customer_id: string
      items: Array<{ product_id: string; quantity: number; unit_price: number }>
      project_id?: string
      batch_id?: string
      correlation_id?: string
    }
    const customer = demoStore.customers.find((c) => c.id === b.customer_id)
    if (!customer) throw new Error('客户不存在')
    const items = (b.items ?? []).map((item, i) => {
      const product = demoStore.products.find((p) => p.id === item.product_id)
      const amount = item.quantity * item.unit_price
      return {
        id: `soi-${Date.now()}-${i}`,
        product_id: item.product_id,
        product,
        quantity: item.quantity,
        unit_price: item.unit_price,
        amount,
      }
    })
    const total_amount = items.reduce((sum, it) => sum + it.amount, 0)
    const order = {
      id: `so-${soSeq++}`,
      order_no: `SO${Date.now()}`,
      customer_id: b.customer_id,
      customer,
      correlation_id: String(b.correlation_id ?? crypto.randomUUID()),
      project_id: b.project_id,
      batch_id: b.batch_id,
      status: 'draft',
      total_amount,
      items,
      created_at: new Date().toISOString(),
    }
    demoStore.salesOrders.unshift(order)
    return order
  }
  const soAction = path.match(/^logistics\/sales-orders\/([^/]+)\/([^/]+)$/)
  if (soAction) return salesOrderAction(soAction[1], soAction[2])

  if (path === 'logistics/shipments') {
    const b = body as Record<string, unknown>
    const sh = { id: `sh-${shipSeq++}`, shipment_no: `SH${Date.now()}`, correlation_id: String(b.correlation_id ?? crypto.randomUUID()), project_id: b.project_id as string | undefined, batch_id: b.batch_id as string | undefined, status: 'created', created_at: new Date().toISOString(), tracks: [], ...b }
    demoStore.shipments.unshift(sh)
    return sh
  }
  const shipRevise = path.match(/^logistics\/shipments\/([^/]+)\/revise$/)
  if (shipRevise) {
    const sh = demoStore.shipments.find((s) => s.id === shipRevise[1])
    if (!sh) throw new Error('发货单不存在')
    sh.status = 'created'
    return sh
  }
  const shipConfirm = path.match(/^logistics\/shipments\/([^/]+)\/confirm$/)
  if (shipConfirm) {
    const sh = demoStore.shipments.find((s) => s.id === shipConfirm[1])
    if (!sh) throw new Error('发货单不存在')
    sh.status = 'delivered'
    onShipmentDelivered(demoStore, sh)
    return sh
  }
  const shipAction = path.match(/^logistics\/shipments\/([^/]+)\/([^/]+)$/)
  if (shipAction && !['confirm', 'revise'].includes(shipAction[2])) return shipmentAction(shipAction[1], shipAction[2])
  const shipReport = path.match(/^logistics\/shipments\/([^/]+)\/generate-report$/)
  if (shipReport) {
    const sh = demoStore.shipments.find((s) => s.id === shipReport[1])
    if (!sh) throw new Error('发货单不存在')
    return mockReport(`发货单 ${sh.shipment_no}`)
  }

  const accReport = path.match(/^field\/acceptances\/([^/]+)\/generate-report$/)
  if (accReport) {
    const doc = demoStore.acceptances.find((a) => a.id === accReport[1])
    if (!doc) throw new Error('验收单不存在')
    return mockReport(`验收 ${doc.doc_no}`)
  }

  if (path === 'finance/invoices') {
    const b = body as Record<string, unknown>
    const inv = {
      id: `fi-${invSeq++}`,
      invoice_no: `INV${Date.now()}`,
      customer_id: demoStore.customers[0].id,
      customer: demoStore.customers[0],
      status: 'draft',
      total_amount: Number(b.total_amount ?? 0),
      correlation_id: String(b.correlation_id ?? crypto.randomUUID()),
      project_id: b.project_id as string | undefined,
      batch_id: b.batch_id as string | undefined,
      created_at: new Date().toISOString(),
      ...b,
    }
    demoStore.invoices.unshift(inv)
    return inv
  }
  const invSend = path.match(/^finance\/invoices\/([^/]+)\/send$/)
  if (invSend) return invoiceAction(invSend[1], 'send')
  const invPay = path.match(/^finance\/invoices\/([^/]+)\/pay$/)
  if (invPay) return invoiceAction(invPay[1], 'pay', body as { amount?: number; payment_method?: string })

  if (path === 'contracts') {
    const b = body as Record<string, unknown>
    const ct = {
      id: `ct-${ctSeq++}`,
      contract_no: `CT${Date.now()}`,
      title: String(b.title ?? '新合同'),
      contract_type: String(b.contract_type ?? 'framework'),
      stage: b.stage as string | undefined,
      correlation_id: String(b.correlation_id ?? crypto.randomUUID()),
      project_id: b.project_id as string | undefined,
      batch_id: b.batch_id as string | undefined,
      party_name: b.party_name as string | undefined,
      material_name: b.material_name as string | undefined,
      total_amount: Number(b.total_amount ?? 0),
      currency: 'CNY',
      status: 'draft',
      created_at: new Date().toISOString(),
      ...b,
    }
    demoStore.contracts.unshift(ct as (typeof demoStore.contracts)[number])
    return ct
  }
  const ctAction = path.match(/^contracts\/([^/]+)\/(submit|sign|execute|complete|terminate)$/)
  if (ctAction) return contractActionDemo(ctAction[1], ctAction[2])

  if (path === 'ocr/extract') {
    return { confidence: 0.92, raw_text: '演示 OCR 识别文本', measurements: { dimension: 10.0 }, layout_hints: [], source_format: 'demo' }
  }
  if (path === 'files/upload') {
    return {
      id: `file-${fileSeq++}`,
      file_no: `F${Date.now()}`,
      original_name: 'upload.pdf',
      mime_type: 'application/pdf',
      file_size: 1024,
      entity_type: String((body as { entity_type?: string })?.entity_type ?? 'unknown'),
      entity_id: String((body as { entity_id?: string })?.entity_id ?? ''),
      file_category: 'attachment',
      is_backup: false,
      created_at: new Date().toISOString(),
    }
  }

  for (const mod of Object.values(FIELD_MODULES)) {
    if (path === mod.apiPath) return createField(demoStore, mod.apiPath, body as Record<string, unknown>)
    const confirm = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)\\/confirm$`))
    if (confirm) return confirmField(demoStore, mod.apiPath, confirm[1])
    const revise = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)\\/revise$`))
    if (revise) return reviseField(demoStore, mod.apiPath, revise[1], body as { reason?: string })
  }

  throw new Error(`演示模式暂不支持: POST ${path}`)
}

export function handleDemoPut(url: string, body?: unknown) {
  const path = url.replace(/^\//, '')
  const projMatch = path.match(/^projects\/([^/]+)$/)
  if (projMatch && projMatch[1] !== 'batches') return updateProject(projMatch[1], body as Parameters<typeof updateProject>[1])
  const batchMatch = path.match(/^projects\/batches\/([^/]+)$/)
  if (batchMatch) return updateBatch(batchMatch[1], body as Parameters<typeof updateBatch>[1])
  const supMatch = path.match(/^purchase\/suppliers\/([^/]+)$/)
  if (supMatch) {
    const s = demoStore.suppliers.find((x) => (x as { id: string }).id === supMatch[1]) as Record<string, unknown> | undefined
    if (!s) throw new Error('供应商不存在')
    Object.assign(s, body)
    return s
  }
  const matMatch = path.match(/^purchase\/materials\/([^/]+)$/)
  if (matMatch) {
    const m = demoStore.materials.find((x) => x.id === matMatch[1])
    if (!m) throw new Error('物料不存在')
    Object.assign(m, body)
    return m
  }
  const poMatch = path.match(/^purchase\/orders\/([^/]+)$/)
  if (poMatch) {
    const o = demoStore.purchaseOrders.find((x) => x.id === poMatch[1])
    if (!o) throw new Error('采购单不存在')
    Object.assign(o, body)
    return o
  }
  const moMatch = path.match(/^production\/orders\/([^/]+)$/)
  if (moMatch) {
    const o = demoStore.productionOrders.find((x) => x.id === moMatch[1])
    if (!o) throw new Error('生产工单不存在')
    Object.assign(o, body)
    return o
  }
  const bomMatch = path.match(/^production\/boms\/([^/]+)$/)
  if (bomMatch) {
    const b = (demoStore.boms as Array<Record<string, unknown>>).find((x) => x.id === bomMatch[1])
    if (!b) throw new Error('物料清单不存在')
    Object.assign(b, body)
    return b
  }
  const templateMatch = path.match(/^templates\/([^/]+)$/)
  if (templateMatch) {
    const t = (demoStore.customTemplates as Array<Record<string, unknown>>).find((x) => x.id === templateMatch[1])
    if (!t) throw new Error('模板不存在')
    Object.assign(t, body)
    return t
  }
  const tplMatch = path.match(/^quality\/templates\/([^/]+)$/)
  if (tplMatch) {
    const t = (demoStore.qualityTemplates as Array<Record<string, unknown>>).find((x) => x.id === tplMatch[1])
    if (!t) throw new Error('模板不存在')
    Object.assign(t, body)
    return t
  }
  const inspMatch = path.match(/^quality\/inspections\/([^/]+)$/)
  if (inspMatch) {
    const i = demoStore.inspections.find((x) => x.id === inspMatch[1])
    if (!i) throw new Error('检验单不存在')
    Object.assign(i, body)
    return i
  }
  const obMatch = path.match(/^warehouse\/outbound\/([^/]+)$/)
  if (obMatch) return updateOutbound(demoStore, obMatch[1], body as Record<string, unknown>)
  const shMatch = path.match(/^logistics\/shipments\/([^/]+)$/)
  if (shMatch) {
    const s = demoStore.shipments.find((x) => x.id === shMatch[1])
    if (!s) throw new Error('发货单不存在')
    Object.assign(s, body)
    return s
  }
  const custMatch = path.match(/^logistics\/customers\/([^/]+)$/)
  if (custMatch) {
    const c = demoStore.customers.find((x) => x.id === custMatch[1])
    if (!c) throw new Error('客户不存在')
    Object.assign(c, body)
    return c
  }
  const soMatch = path.match(/^logistics\/sales-orders\/([^/]+)$/)
  if (soMatch) {
    const o = demoStore.salesOrders.find((x) => x.id === soMatch[1])
    if (!o) throw new Error('销售订单不存在')
    Object.assign(o, body)
    return o
  }
  const invMatch = path.match(/^finance\/invoices\/([^/]+)$/)
  if (invMatch) {
    const i = demoStore.invoices.find((x) => x.id === invMatch[1])
    if (!i) throw new Error('发票不存在')
    Object.assign(i, body)
    return i
  }
  const contractPutMatch = path.match(/^contracts\/([^/]+)$/)
  if (contractPutMatch) {
    const c = demoStore.contracts.find((x) => x.id === contractPutMatch[1])
    if (!c) throw new Error('合同不存在')
    Object.assign(c, body)
    return c
  }
  for (const mod of Object.values(FIELD_MODULES)) {
    const m = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)$`))
    if (m) return updateField(demoStore, mod.apiPath, m[1], body as Record<string, unknown>)
  }
  throw new Error(`演示模式暂不支持: PUT ${path}`)
}

export function handleDemoDelete(url: string) {
  const path = url.replace(/^\//, '')
  const projMatch = path.match(/^projects\/([^/]+)$/)
  if (projMatch && projMatch[1] !== 'batches') return deleteProject(projMatch[1])
  const batchMatch = path.match(/^projects\/batches\/([^/]+)$/)
  if (batchMatch) return deleteBatch(batchMatch[1])
  const supMatch = path.match(/^purchase\/suppliers\/([^/]+)$/)
  if (supMatch) {
    const idx = (demoStore.suppliers as Array<{ id: string }>).findIndex((s) => s.id === supMatch[1])
    if (idx < 0) throw new Error('供应商不存在')
    demoStore.suppliers.splice(idx, 1)
    return { ok: true }
  }
  const matMatch = path.match(/^purchase\/materials\/([^/]+)$/)
  if (matMatch) {
    const idx = demoStore.materials.findIndex((m) => m.id === matMatch[1])
    if (idx < 0) throw new Error('物料不存在')
    demoStore.materials.splice(idx, 1)
    return { deleted: true }
  }
  const poMatch = path.match(/^purchase\/orders\/([^/]+)$/)
  if (poMatch) {
    const idx = demoStore.purchaseOrders.findIndex((o) => o.id === poMatch[1])
    if (idx < 0) throw new Error('采购单不存在')
    demoStore.purchaseOrders.splice(idx, 1)
    return { ok: true }
  }
  const moMatch = path.match(/^production\/orders\/([^/]+)$/)
  if (moMatch) {
    const idx = demoStore.productionOrders.findIndex((o) => o.id === moMatch[1])
    if (idx < 0) throw new Error('生产工单不存在')
    demoStore.productionOrders.splice(idx, 1)
    return { ok: true }
  }
  const bomMatch = path.match(/^production\/boms\/([^/]+)$/)
  if (bomMatch) {
    const idx = (demoStore.boms as Array<{ id: string }>).findIndex((b) => b.id === bomMatch[1])
    if (idx < 0) throw new Error('物料清单不存在')
    demoStore.boms.splice(idx, 1)
    return { ok: true }
  }
  const templateDelMatch = path.match(/^templates\/([^/]+)$/)
  if (templateDelMatch) {
    const tpl = (demoStore.customTemplates as Array<{ id: string; is_default?: boolean }>).find((t) => t.id === templateDelMatch[1])
    if (!tpl) throw new Error('模板不存在')
    if (tpl.is_default) throw new Error('默认模板不可删除')
    const idx = (demoStore.customTemplates as Array<{ id: string }>).findIndex((t) => t.id === templateDelMatch[1])
    demoStore.customTemplates.splice(idx, 1)
    return { ok: true }
  }
  const tplMatch = path.match(/^quality\/templates\/([^/]+)$/)
  if (tplMatch) {
    const idx = (demoStore.qualityTemplates as Array<{ id: string }>).findIndex((t) => t.id === tplMatch[1])
    if (idx < 0) throw new Error('模板不存在')
    demoStore.qualityTemplates.splice(idx, 1)
    return { ok: true }
  }
  const inspMatch = path.match(/^quality\/inspections\/([^/]+)$/)
  if (inspMatch) {
    const idx = demoStore.inspections.findIndex((i) => i.id === inspMatch[1])
    if (idx < 0) throw new Error('检验单不存在')
    demoStore.inspections.splice(idx, 1)
    return { ok: true }
  }
  const obMatch = path.match(/^warehouse\/outbound\/([^/]+)$/)
  if (obMatch) return deleteOutbound(demoStore, obMatch[1])
  const custMatch = path.match(/^logistics\/customers\/([^/]+)$/)
  if (custMatch) {
    const idx = demoStore.customers.findIndex((c) => c.id === custMatch[1])
    if (idx < 0) throw new Error('客户不存在')
    demoStore.customers.splice(idx, 1)
    return { ok: true }
  }
  const soMatch = path.match(/^logistics\/sales-orders\/([^/]+)$/)
  if (soMatch) {
    const order = demoStore.salesOrders.find((o) => o.id === soMatch[1])
    if (!order) throw new Error('销售订单不存在')
    if (order.status !== 'draft') throw new Error('仅草稿销售订单可删除')
    const idx = demoStore.salesOrders.findIndex((o) => o.id === soMatch[1])
    demoStore.salesOrders.splice(idx, 1)
    return { ok: true }
  }
  const shMatch = path.match(/^logistics\/shipments\/([^/]+)$/)
  if (shMatch) {
    const idx = demoStore.shipments.findIndex((s) => s.id === shMatch[1])
    if (idx < 0) throw new Error('发货单不存在')
    demoStore.shipments.splice(idx, 1)
    return { ok: true }
  }
  const invMatch = path.match(/^finance\/invoices\/([^/]+)$/)
  if (invMatch) {
    const idx = demoStore.invoices.findIndex((i) => i.id === invMatch[1])
    if (idx < 0) throw new Error('发票不存在')
    demoStore.invoices.splice(idx, 1)
    return { ok: true }
  }
  const contractDelMatch = path.match(/^contracts\/([^/]+)$/)
  if (contractDelMatch) {
    const c = demoStore.contracts.find((x) => x.id === contractDelMatch[1])
    if (!c) throw new Error('合同不存在')
    if (c.status !== 'draft') throw new Error('仅草稿合同可删除')
    const idx = demoStore.contracts.findIndex((x) => x.id === contractDelMatch[1])
    demoStore.contracts.splice(idx, 1)
    return { ok: true }
  }
  for (const mod of Object.values(FIELD_MODULES)) {
    const m = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)$`))
    if (m) return deleteField(demoStore, mod.apiPath, m[1])
  }
  throw new Error(`演示模式暂不支持: DELETE ${path}`)
}