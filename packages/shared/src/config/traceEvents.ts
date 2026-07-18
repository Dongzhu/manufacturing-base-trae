import type { RouteLocationRaw, TraceRouter } from './traceEvents.types'
import { formatEntityType, formatStatus } from './displayLabels'

/** 追溯事件 → 中文标题 */
export const TRACE_EVENT_LABELS: Record<string, string> = {
  PURCHASE_ORDER_CREATED: '采购订单已创建',
  PURCHASE_ORDER_draft: '采购订单草稿',
  PURCHASE_ORDER_submitted: '采购订单已提交审批',
  PURCHASE_ORDER_approved: '采购订单已审批通过',
  PURCHASE_ORDER_rejected: '采购订单已驳回',
  PURCHASE_ORDER_shipped: '采购单确认发货',
  PURCHASE_ORDER_received: '采购单确认收货',
  PURCHASE_ORDER_closed: '采购订单已关闭',
  PURCHASE_ORDER_cancelled: '采购订单已取消',

  PRODUCTION_ORDER_CREATED: '生产工单已创建',
  PRODUCTION_ORDER_planned: '生产工单已计划',
  PRODUCTION_ORDER_released: '生产工单已下达',
  PRODUCTION_ORDER_in_progress: '生产工单已开工',
  PRODUCTION_ORDER_paused: '生产工单已暂停',
  PRODUCTION_ORDER_quality_check: '生产工单进入质检',
  PRODUCTION_ORDER_completed: '生产工单已完工',
  PRODUCTION_ORDER_closed: '生产工单已关闭',
  WORK_REPORTED: '生产报工记录',

  QUALITY_INSPECTION_pending: '质量检验待判定',
  QUALITY_INSPECTION_pass: '质量检验合格',
  QUALITY_INSPECTION_fail: '质量检验不合格',

  INVENTORY_receipt: '物料入库登记',
  INVENTORY_issue: '物料出库登记',
  INVENTORY_adjust: '库存调整',
  INVENTORY_transfer: '库存调拨',

  WORKFLOW_PURCHASE_RECEIVED: '采购到货流程',
  WORKFLOW_PRODUCTION_MATERIAL_ISSUED: '生产领料流程',
  WORKFLOW_PRODUCTION_FINISHED_GOODS: '生产完工入库流程',
  WORKFLOW_SHIPMENT_FROM_OUTBOUND: '出库转发货流程',
  WORKFLOW_INVOICE_AUTO_CREATED: '签收自动开票流程',

  SHIPMENT_CREATED: '发货单已创建',
  SHIPMENT_created: '发货单已创建',
  SHIPMENT_shipped: '发货单已发出',
  SHIPMENT_in_transit: '货物运输中',
  SHIPMENT_delivered: '发货单已签收',
  SHIPMENT_exception: '物流异常',
  SHIPMENT_closed: '发货单已关闭',

  SALES_ORDER_created: '销售订单已创建',
  PAYMENT_RECORDED: '付款已登记',
}

/** 追溯事件 → 补充说明（帮助用户理解发生了什么） */
export const TRACE_EVENT_DESCRIPTIONS: Record<string, string> = {
  PURCHASE_ORDER_shipped: '供应商已发货，等待仓库收货确认',
  PURCHASE_ORDER_received: '仓库确认收到采购物料，触发后续入库流程',
  INVENTORY_receipt: '物料已登记入库，库存数量增加',
  INVENTORY_issue: '物料已从仓库出库，用于生产或发货',
  WORKFLOW_PURCHASE_RECEIVED: '系统自动完成收货入库，并创建来料检验单',
  QUALITY_INSPECTION_pass: '检验结果合格，可进入下一工序',
  QUALITY_INSPECTION_fail: '检验结果不合格，需处理后再流转',
  PRODUCTION_ORDER_quality_check: '生产完工后进入成品检验环节',
  PRODUCTION_ORDER_completed: '生产任务完成，等待成品入库与成品检验',
  WORKFLOW_PRODUCTION_FINISHED_GOODS: '成品已入成品仓，并自动创建成品检验单',
  WORKFLOW_SHIPMENT_FROM_OUTBOUND: '出库单审核通过后，自动生成对应发货单',
  SHIPMENT_shipped: '承运商已揽收，货物离开仓库',
  SHIPMENT_in_transit: '货物正在运输途中',
  SHIPMENT_delivered: '客户已签收，触发自动开票',
  WORKFLOW_INVOICE_AUTO_CREATED: '签收完成后，系统根据发货单自动生成发票',
  WORKFLOW_PRODUCTION_MATERIAL_ISSUED: '按物料清单从原料仓领料，供生产使用',
  WORK_REPORTED: '操作员提交生产报工，记录实际产量',
}

/** 发货轨迹节点说明（详情页时间轴） */
export const SHIPMENT_TRACK_DESC: Record<string, string> = {
  created: '发货单已创建，待揽收',
  shipped: '承运商已揽收，货物离开仓库',
  in_transit: '货物正在运输途中',
  delivered: '客户已签收，触发自动开票',
  exception: '物流异常，待处理',
  closed: '发货流程已关闭',
}

const PREFIX_ACTION_LABELS: Record<string, Record<string, string>> = {
  PURCHASE_ORDER: {
    created: '已创建', draft: '草稿', submitted: '已提交', approved: '已审批',
    rejected: '已驳回', shipped: '已发货', received: '已收货', closed: '已关闭', cancelled: '已取消',
  },
  PRODUCTION_ORDER: {
    created: '已创建', planned: '已计划', released: '已下达', in_progress: '生产中',
    paused: '已暂停', quality_check: '质检中', completed: '已完工', closed: '已关闭',
  },
  QUALITY_INSPECTION: { pending: '待检', pass: '合格', fail: '不合格' },
  INVENTORY: { receipt: '入库', issue: '出库', adjust: '调整', transfer: '调拨' },
  SHIPMENT: {
    created: '已创建', shipped: '已发货', in_transit: '运输中',
    delivered: '已签收', exception: '异常', closed: '已关闭',
  },
  WORKFLOW: {
    PURCHASE_RECEIVED: '采购到货',
    PRODUCTION_MATERIAL_ISSUED: '生产领料',
    PRODUCTION_FINISHED_GOODS: '完工入库',
    SHIPMENT_FROM_OUTBOUND: '出库发货',
    INVOICE_AUTO_CREATED: '自动开票',
  },
}

/** 实体类型 → 详情页路由名 */
export const ENTITY_DETAIL_ROUTES: Record<string, string> = {
  purchase_order: 'purchase-order-detail',
  production_order: 'production-order-detail',
  quality_inspection: 'inspection-detail',
  inspection: 'inspection-detail',
  shipment: 'shipment-detail',
  invoice: 'finance-invoice-detail',
  outbound_order: 'warehouse-outbound',
  inventory: 'warehouse-inventory',
  payment: 'finance-payments',
  delivery_receipt: 'delivery-receipt-detail',
  installation: 'installation-detail',
  acceptance: 'acceptance-detail',
  asset: 'asset-detail',
  sales_order: 'sales-order-detail',
  goods_batch: 'batch-detail',
  project: 'project-detail',
  contract: 'contract-detail',
  field_document: 'delivery-receipt-detail',
  correlation: 'trace-graph',
}

const FIELD_MODULE_ROUTES: Record<string, string> = {
  delivery_receipt: 'delivery-receipt-detail',
  installation: 'installation-detail',
  acceptance: 'acceptance-detail',
  asset: 'asset-detail',
  sales_order: 'sales-order-detail',
  goods_batch: 'batch-detail',
  project: 'project-detail',
}

export interface TraceTimelineEntry {
  id: string
  eventType?: string
  label?: string
  aggregateType?: string
  aggregateId?: string
  eventData?: unknown
  occurredAt?: string
  timestamp?: string
  correlationId?: string
}

export interface TraceEventLink {
  label: string
  routeName?: string
  path?: string
  params?: Record<string, string>
  query?: Record<string, string>
  kind: 'detail' | 'report' | 'list'
}

export function parseEventData(data: unknown): Record<string, unknown> {
  if (!data) return {}
  if (typeof data === 'string') {
    try {
      const parsed = JSON.parse(data) as unknown
      return typeof parsed === 'object' && parsed !== null ? parsed as Record<string, unknown> : {}
    } catch {
      return {}
    }
  }
  if (typeof data === 'object') return data as Record<string, unknown>
  return {}
}

export function formatTraceEventLabel(eventType: string): string {
  if (!eventType) return '—'
  if (TRACE_EVENT_LABELS[eventType]) return TRACE_EVENT_LABELS[eventType]
  if (eventType.endsWith('_snapshot')) {
    const base = eventType.slice(0, -'_snapshot'.length)
    return `${formatEntityType(base)} · 业务节点`
  }

  for (const [prefix, actions] of Object.entries(PREFIX_ACTION_LABELS)) {
    const key = prefix + '_'
    if (eventType.startsWith(key)) {
      const action = eventType.slice(key.length)
      const actionLabel = actions[action]
      if (actionLabel) {
        const modLabel = formatEntityType(prefix.toLowerCase().replace(/_order$/, '_order').replace('quality_inspection', 'quality_inspection'))
        if (prefix === 'WORKFLOW') return `流程：${actionLabel}`
        if (prefix === 'INVENTORY') return `库存${actionLabel}`
        if (prefix === 'QUALITY_INSPECTION') return `质量检验${actionLabel}`
        if (prefix === 'SHIPMENT') return `发货单${actionLabel}`
        if (prefix === 'PURCHASE_ORDER') return `采购单${actionLabel}`
        if (prefix === 'PRODUCTION_ORDER') return `生产工单${actionLabel}`
        return `${modLabel}${actionLabel}`
      }
    }
  }
  return eventType.replace(/_/g, ' ')
}

export function formatTraceEventDescription(eventType: string, eventData?: unknown): string {
  if (TRACE_EVENT_DESCRIPTIONS[eventType]) return TRACE_EVENT_DESCRIPTIONS[eventType]
  const data = parseEventData(eventData)
  const from = data.from as string | undefined
  const to = data.to as string | undefined
  if (from && to) {
    return `状态由「${formatStatus(from)}」变更为「${formatStatus(to)}」`
  }
  const status = data.status as string | undefined
  if (status) return `当前状态：${formatStatus(status)}`
  const action = data.action as string | undefined
  if (action === 'auto_receipt_and_iqc') return '自动收货入库并触发来料检验'
  const qty = data.quantity as number | undefined
  const txnType = data.transaction_type as string | undefined
  if (txnType && qty != null) {
    const verb = txnType === 'receipt' ? '入库' : txnType === 'issue' ? '出库' : '变动'
    return `${verb}数量 ${qty}`
  }
  return ''
}

const SOURCE_TYPE_ROUTES: Record<string, string> = {
  purchase_order: 'purchase-order-detail',
  production_order: 'production-order-detail',
  quality_inspection: 'inspection-detail',
  shipment: 'shipment-detail',
  outbound_order: 'warehouse-outbound',
  invoice: 'finance-invoice-detail',
  delivery_receipt: 'delivery-receipt-detail',
  installation: 'installation-detail',
  acceptance: 'acceptance-detail',
  asset: 'asset-detail',
}

export function parseSourceId(data: Record<string, unknown>): string | undefined {
  const raw = data.source_id
  if (typeof raw === 'string' && raw) return raw
  return undefined
}

export function extractDocNo(eventData: unknown, aggregateType?: string): string | undefined {
  const data = parseEventData(eventData)
  const keys = ['order_no', 'shipment_no', 'invoice_no', 'inspection_no', 'doc_no', 'reference_no', 'lot_no', 'transaction_no']
  for (const k of keys) {
    const v = data[k]
    if (typeof v === 'string' && v) return v
  }
  if (aggregateType === 'inventory') {
    const ref = data.reference_no
    if (typeof ref === 'string' && ref) return ref
  }
  return undefined
}

export function resolveEntityRoute(
  entityType: string,
  sourceType?: string,
): { routeName: string; useParams: boolean } | { path: string } | null {
  if (entityType === 'field_document' && sourceType) {
    const name = FIELD_MODULE_ROUTES[sourceType]
    if (name) return { routeName: name, useParams: true }
  }
  const direct = FIELD_MODULE_ROUTES[entityType]
  if (direct) return { routeName: direct, useParams: true }
  const routeName = ENTITY_DETAIL_ROUTES[entityType]
  if (!routeName) return null
  if (routeName === 'warehouse-outbound' || routeName === 'warehouse-inventory' || routeName === 'finance-payments') {
    return { routeName, useParams: false }
  }
  return { routeName, useParams: true }
}

export function resolveTraceEventLinks(entry: TraceTimelineEntry): TraceEventLink[] {
  const links: TraceEventLink[] = []
  const data = parseEventData(entry.eventData)
  const entityType = entry.aggregateType
  const entityId = entry.aggregateId ?? (typeof data.id === 'string' ? data.id : undefined)
  const sourceType = typeof data.source_type === 'string' ? data.source_type
    : typeof data.module_type === 'string' ? data.module_type : undefined
  const sourceId = parseSourceId(data)
  const docNo = extractDocNo(entry.eventData, entityType)

  // 库存流水：优先链接来源业务单据
  if (entityType === 'inventory' && sourceType && sourceId) {
    const srcRoute = SOURCE_TYPE_ROUTES[sourceType]
      ?? (() => {
        const r = resolveEntityRoute(sourceType)
        return r && 'routeName' in r ? r.routeName : undefined
      })()
    if (srcRoute) {
      const listOnly = srcRoute === 'warehouse-outbound' || srcRoute === 'warehouse-inventory'
      links.push({
        label: docNo ? `关联单据 · ${docNo}` : `查看${formatEntityType(sourceType)}`,
        routeName: srcRoute,
        params: listOnly ? undefined : { id: sourceId },
        kind: listOnly ? 'list' : 'detail',
      })
    }
    links.push({
      label: '查看库存',
      routeName: 'warehouse-inventory',
      kind: 'list',
    })
    return links
  }

  if (entityType && entityId && entityType !== 'correlation') {
    const route = resolveEntityRoute(entityType, sourceType)
    const typeLabel = formatEntityType(entityType)
    if (route && 'routeName' in route) {
      links.push({
        label: docNo ? `${typeLabel} · ${docNo}` : `查看${typeLabel}`,
        routeName: route.routeName,
        params: route.useParams ? { id: entityId } : undefined,
        kind: route.useParams ? 'detail' : 'list',
      })
    } else if (route && 'path' in route) {
      links.push({ label: docNo ? `${typeLabel} · ${docNo}` : `查看${typeLabel}`, path: route.path, kind: 'detail' })
    }
  }

  if (sourceType && sourceId && !links.some((l) => l.params?.id === sourceId)) {
    const srcRouteName = SOURCE_TYPE_ROUTES[sourceType]
    if (srcRouteName) {
      const listOnly = srcRouteName === 'warehouse-outbound'
      links.push({
        label: `来源 · ${formatEntityType(sourceType)}`,
        routeName: srcRouteName,
        params: listOnly ? undefined : { id: sourceId },
        kind: listOnly ? 'list' : 'detail',
      })
    }
  }

  return links
}

export function navigateTraceLink(router: TraceRouter, link: TraceEventLink) {
  if (link.path) {
    void router.push(link.path)
    return
  }
  if (!link.routeName) return
  if (link.params?.id) {
    void router.push({ name: link.routeName, params: link.params, query: link.query })
  } else {
    void router.push({ name: link.routeName, query: link.query })
  }
}

export function navigateEntityLink(
  router: TraceRouter,
  entityType: string,
  entityId: string,
  sourceType?: string,
  correlationId?: string,
) {
  if (entityType === 'correlation' && correlationId) {
    void router.push({ name: 'trace-graph', query: { id: correlationId } })
    return
  }
  const route = resolveEntityRoute(entityType, sourceType)
  if (!route) return
  if ('path' in route) {
    void router.push(route.path.replace(':id', entityId))
    return
  }
  if (route.useParams) {
    void router.push({ name: route.routeName, params: { id: entityId } })
  } else {
    void router.push({ name: route.routeName })
  }
}

/** 解析 linkage panel 的 route_hint（兼容路由名或路径） */
export function navigateLinkageHint(
  router: TraceRouter,
  routeHint: string,
  entityId: string,
  entityType?: string,
  sourceType?: string,
) {
  if (routeHint.startsWith('/')) {
    void router.push(routeHint)
    return
  }
  if (!routeHint && entityType) {
    navigateEntityLink(router, entityType, entityId, sourceType)
    return
  }
  const listOnly = new Set([
    'warehouse-outbound', 'warehouse-inventory', 'finance-payments',
    'purchase-orders', 'production-orders', 'quality-inspections', 'shipments', 'finance-invoices',
  ])
  const needsId = !listOnly.has(routeHint)
  void router.push({
    name: routeHint,
    ...(needsId ? { params: { id: entityId } } : {}),
  })
}

export function graphNodeToTimelineEntry(node: {
  id: string
  label: string
  type: string
  timestamp?: string
  event_type?: string
  aggregate_type?: string
  aggregate_id?: string
  data?: unknown
}): TraceTimelineEntry {
  const eventType = node.event_type ?? (node.label !== 'TraceID' && node.label !== '链路起点' ? node.label : undefined)
  return {
    id: node.id,
    eventType,
    label: node.label,
    aggregateType: node.aggregate_type ?? node.type,
    aggregateId: node.aggregate_id,
    eventData: node.data,
    occurredAt: node.timestamp,
    timestamp: node.timestamp,
  }
}

export function traceEventToTimelineEntry(ev: {
  id: string
  event_type: string
  aggregate_type: string
  aggregate_id: string
  event_data?: unknown
  occurred_at?: string
  correlation_id?: string
}): TraceTimelineEntry {
  return {
    id: ev.id,
    eventType: ev.event_type,
    aggregateType: ev.aggregate_type,
    aggregateId: ev.aggregate_id,
    eventData: ev.event_data,
    occurredAt: ev.occurred_at,
    correlationId: ev.correlation_id,
  }
}
