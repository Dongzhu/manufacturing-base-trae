import { FIELD_MODULES } from '@/config/fieldModules'
import { ENTITY_CAPABILITIES } from '@/config/entityCapabilities'
import { STAGE_MAP } from '@/config/processFlow'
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

let orderSeq = 10
let prodSeq = 10
let inspSeq = 10
let supSeq = 10
let matSeq = 10
let shipSeq = 10
let invSeq = 10
let tplSeq = 10
let bomSeq = 10
let fileSeq = 10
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
  let correlation_id = crypto.randomUUID()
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
  let correlation_id = crypto.randomUUID()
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
  { key: 'suppliers', label: '供应商', exportable: true, importable: true, columns: [{ key: 'code', label: '编码', required: true }, { key: 'name', label: '名称', required: true }] },
  { key: 'materials', label: '物料', exportable: true, importable: true, columns: [{ key: 'code', label: '编码', required: true }, { key: 'name', label: '名称', required: true }] },
  { key: 'purchase_orders', label: '采购订单', exportable: true, importable: false, columns: [{ key: 'order_no', label: '单号' }] },
  { key: 'production_orders', label: '生产工单', exportable: true, importable: false, columns: [{ key: 'order_no', label: '单号' }] },
  { key: 'quality_inspections', label: '质量检验', exportable: true, importable: true, columns: [{ key: 'inspection_no', label: '单号' }] },
  { key: 'inventory', label: '库存', exportable: true, importable: false, columns: [{ key: 'lot_no', label: '批次' }] },
  { key: 'boms', label: '物料清单', exportable: true, importable: true, columns: [{ key: 'version', label: '版本' }] },
]

export function buildDemoExportCSV(entity: string): string {
  switch (entity) {
    case 'suppliers':
      return toCSV(['code', 'name', 'contact_name', 'status'], demoStore.suppliers as Record<string, unknown>[])
    case 'materials':
      return toCSV(['code', 'name', 'unit', 'category'], demoStore.materials as Record<string, unknown>[])
    case 'purchase_orders':
      return toCSV(['order_no', 'status', 'total_amount'], demoStore.purchaseOrders as Record<string, unknown>[])
    case 'production_orders':
      return toCSV(['order_no', 'status', 'planned_qty'], demoStore.productionOrders as Record<string, unknown>[])
    case 'quality_inspections':
      return toCSV(['inspection_no', 'inspection_type', 'result'], demoStore.inspections as Record<string, unknown>[])
    case 'inventory':
      return toCSV(['lot_no', 'quantity'], demoStore.inventory as Record<string, unknown>[])
    case 'boms':
      return toCSV(['version', 'is_active'], demoStore.boms as Record<string, unknown>[])
    default:
      throw new Error(`演示模式不支持导出: ${entity}`)
  }
}
