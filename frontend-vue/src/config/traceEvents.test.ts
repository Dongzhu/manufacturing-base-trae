import { describe, it, expect, vi } from 'vitest'
import {
  TRACE_EVENT_LABELS,
  TRACE_EVENT_DESCRIPTIONS,
  SHIPMENT_TRACK_DESC,
  ENTITY_DETAIL_ROUTES,
  TRACE_TIMELINE_SORT_PREF_KEY,
  TRACE_TIMELINE_SORT_OPTIONS,
  parseEventData,
  formatTraceEventLabel,
  formatTraceEventDescription,
  parseSourceId,
  extractDocNo,
  resolveEntityRoute,
  resolveTraceEventLinks,
  navigateTraceLink,
  navigateEntityLink,
  navigateLinkageHint,
  graphNodeToTimelineEntry,
  traceEventToTimelineEntry,
  isCorrelationTimelineEntry,
  getTraceEventStageOrder,
  getTraceEventStageLabel,
  sortTraceTimelineItems,
  type TraceTimelineEntry,
} from './traceEvents'

describe('config/traceEvents.ts', () => {
  describe('常量', () => {
    it('TRACE_EVENT_LABELS 包含采购订单事件', () => {
      expect(TRACE_EVENT_LABELS.PURCHASE_ORDER_CREATED).toBe('采购订单已创建')
      expect(TRACE_EVENT_LABELS.PURCHASE_ORDER_submitted).toBe('采购订单已提交审批')
      expect(TRACE_EVENT_LABELS.PURCHASE_ORDER_approved).toBe('采购订单已审批通过')
      expect(TRACE_EVENT_LABELS.PURCHASE_ORDER_received).toBe('采购单确认收货')
    })

    it('TRACE_EVENT_LABELS 包含生产工单事件', () => {
      expect(TRACE_EVENT_LABELS.PRODUCTION_ORDER_CREATED).toBe('生产工单已创建')
      expect(TRACE_EVENT_LABELS.PRODUCTION_ORDER_released).toBe('生产工单已下达')
      expect(TRACE_EVENT_LABELS.PRODUCTION_ORDER_completed).toBe('生产工单已完工')
      expect(TRACE_EVENT_LABELS.WORK_REPORTED).toBe('生产报工记录')
    })

    it('TRACE_EVENT_LABELS 包含质量/库存/工作流事件', () => {
      expect(TRACE_EVENT_LABELS.QUALITY_INSPECTION_pass).toBe('质量检验合格')
      expect(TRACE_EVENT_LABELS.INVENTORY_receipt).toBe('物料入库登记')
      expect(TRACE_EVENT_LABELS.WORKFLOW_PURCHASE_RECEIVED).toBe('采购到货流程')
      expect(TRACE_EVENT_LABELS.WORKFLOW_INVOICE_AUTO_CREATED).toBe('签收自动开票流程')
    })

    it('TRACE_EVENT_LABELS 包含发货/销售事件', () => {
      expect(TRACE_EVENT_LABELS.SHIPMENT_shipped).toBe('发货单已发出')
      expect(TRACE_EVENT_LABELS.SHIPMENT_delivered).toBe('发货单已签收')
      expect(TRACE_EVENT_LABELS.SALES_ORDER_created).toBe('销售订单已创建')
      expect(TRACE_EVENT_LABELS.PAYMENT_RECORDED).toBe('付款已登记')
    })

    it('TRACE_EVENT_DESCRIPTIONS 包含关键事件说明', () => {
      expect(TRACE_EVENT_DESCRIPTIONS.PURCHASE_ORDER_shipped).toContain('供应商已发货')
      expect(TRACE_EVENT_DESCRIPTIONS.QUALITY_INSPECTION_pass).toContain('合格')
      expect(TRACE_EVENT_DESCRIPTIONS.SHIPMENT_delivered).toContain('客户已签收')
    })

    it('SHIPMENT_TRACK_DESC 包含 6 个发货轨迹节点', () => {
      expect(Object.keys(SHIPMENT_TRACK_DESC).sort()).toEqual(
        ['closed', 'created', 'delivered', 'exception', 'in_transit', 'shipped'].sort(),
      )
    })

    it('ENTITY_DETAIL_ROUTES 包含主要实体路由', () => {
      expect(ENTITY_DETAIL_ROUTES.purchase_order).toBe('purchase-order-detail')
      expect(ENTITY_DETAIL_ROUTES.production_order).toBe('production-order-detail')
      expect(ENTITY_DETAIL_ROUTES.shipment).toBe('shipment-detail')
      expect(ENTITY_DETAIL_ROUTES.invoice).toBe('finance-invoice-detail')
      expect(ENTITY_DETAIL_ROUTES.inventory).toBe('warehouse-inventory')
      expect(ENTITY_DETAIL_ROUTES.payment).toBe('finance-payments')
      expect(ENTITY_DETAIL_ROUTES.correlation).toBe('trace-graph')
    })

    it('TRACE_TIMELINE_SORT_OPTIONS 有 4 个排序模式', () => {
      expect(TRACE_TIMELINE_SORT_OPTIONS).toHaveLength(4)
      const values = TRACE_TIMELINE_SORT_OPTIONS.map((o) => o.value)
      expect(values).toEqual(['time_asc', 'time_desc', 'stage_asc', 'stage_desc'])
    })

    it('TRACE_TIMELINE_SORT_PREF_KEY 是字符串', () => {
      expect(typeof TRACE_TIMELINE_SORT_PREF_KEY).toBe('string')
      expect(TRACE_TIMELINE_SORT_PREF_KEY).toBe('trace_timeline_sort_mode')
    })
  })

  describe('parseEventData', () => {
    it('null/undefined 返回空对象', () => {
      expect(parseEventData(null)).toEqual({})
      expect(parseEventData(undefined)).toEqual({})
    })

    it('JSON 字符串解析为对象', () => {
      expect(parseEventData('{"a":1,"b":"x"}')).toEqual({ a: 1, b: 'x' })
    })

    it('非法 JSON 字符串返回空对象', () => {
      expect(parseEventData('not json')).toEqual({})
    })

    it('JSON 字符串解析为非对象（数字）返回空对象', () => {
      expect(parseEventData('123')).toEqual({})
    })

    it('对象直接返回', () => {
      const obj = { a: 1 }
      expect(parseEventData(obj)).toBe(obj)
    })

    it('其他类型返回空对象', () => {
      expect(parseEventData(123)).toEqual({})
      expect(parseEventData(true)).toEqual({})
    })
  })

  describe('formatTraceEventLabel', () => {
    it('空字符串返回 —', () => {
      expect(formatTraceEventLabel('')).toBe('—')
    })

    it('correlation 返回链路起点', () => {
      expect(formatTraceEventLabel('correlation')).toBe('链路起点')
    })

    it('TRACE_EVENT_LABELS 中的事件直接返回标签', () => {
      expect(formatTraceEventLabel('PURCHASE_ORDER_CREATED')).toBe('采购订单已创建')
      expect(formatTraceEventLabel('SHIPMENT_delivered')).toBe('发货单已签收')
    })

    it('_snapshot 后缀返回业务节点', () => {
      const label = formatTraceEventLabel('purchase_order_snapshot')
      expect(label).toContain('业务节点')
    })

    it('PURCHASE_ORDER_ 前缀+动作返回 TRACE_EVENT_LABELS 预设值', () => {
      // TRACE_EVENT_LABELS 优先匹配
      expect(formatTraceEventLabel('PURCHASE_ORDER_shipped')).toBe('采购单确认发货')
      expect(formatTraceEventLabel('PURCHASE_ORDER_received')).toBe('采购单确认收货')
    })

    it('PRODUCTION_ORDER_ 前缀+动作返回 TRACE_EVENT_LABELS 预设值', () => {
      expect(formatTraceEventLabel('PRODUCTION_ORDER_released')).toBe('生产工单已下达')
      expect(formatTraceEventLabel('PRODUCTION_ORDER_completed')).toBe('生产工单已完工')
    })

    it('QUALITY_INSPECTION_ 前缀返回 TRACE_EVENT_LABELS 预设值', () => {
      expect(formatTraceEventLabel('QUALITY_INSPECTION_pass')).toBe('质量检验合格')
      expect(formatTraceEventLabel('QUALITY_INSPECTION_fail')).toBe('质量检验不合格')
    })

    it('INVENTORY_ 前缀返回 TRACE_EVENT_LABELS 预设值', () => {
      expect(formatTraceEventLabel('INVENTORY_receipt')).toBe('物料入库登记')
      expect(formatTraceEventLabel('INVENTORY_issue')).toBe('物料出库登记')
    })

    it('SHIPMENT_ 前缀返回 TRACE_EVENT_LABELS 预设值', () => {
      expect(formatTraceEventLabel('SHIPMENT_shipped')).toBe('发货单已发出')
      expect(formatTraceEventLabel('SHIPMENT_delivered')).toBe('发货单已签收')
    })

    it('WORKFLOW_ 前缀返回 TRACE_EVENT_LABELS 预设值', () => {
      expect(formatTraceEventLabel('WORKFLOW_PURCHASE_RECEIVED')).toBe('采购到货流程')
      expect(formatTraceEventLabel('WORKFLOW_PRODUCTION_MATERIAL_ISSUED')).toBe('生产领料流程')
    })

    it('未知事件类型去掉下划线', () => {
      expect(formatTraceEventLabel('SOME_UNKNOWN_EVENT')).toBe('SOMEUNKNOWNEVENT')
    })
  })

  describe('formatTraceEventDescription', () => {
    it('correlation 返回链路说明', () => {
      const desc = formatTraceEventDescription('correlation')
      expect(desc).toContain('链路')
    })

    it('_snapshot 后缀解析 doc_no/stage/status', () => {
      const desc = formatTraceEventDescription(
        'purchase_order_snapshot',
        { doc_no: 'PO-001', stage: 'procurement', status: 'approved' },
      )
      expect(desc).toContain('PO-001')
      expect(desc).toContain('采购')
    })

    it('_snapshot 无数据返回默认说明', () => {
      const desc = formatTraceEventDescription('purchase_order_snapshot', {})
      expect(desc).toBe('业务单据已纳入本链路')
    })

    it('TRACE_EVENT_DESCRIPTIONS 中的事件返回预设说明', () => {
      const desc = formatTraceEventDescription('PURCHASE_ORDER_shipped')
      expect(desc).toContain('供应商已发货')
    })

    it('from/to 数据返回状态变更说明', () => {
      const desc = formatTraceEventDescription('SOME_EVENT', { from: 'draft', to: 'approved' })
      expect(desc).toContain('草稿')
      expect(desc).toContain('已审批')
    })

    it('只有 status 数据返回当前状态', () => {
      const desc = formatTraceEventDescription('SOME_EVENT', { status: 'approved' })
      expect(desc).toContain('已审批')
    })

    it('action=auto_receipt_and_iqc 返回自动收货说明', () => {
      const desc = formatTraceEventDescription('SOME_EVENT', { action: 'auto_receipt_and_iqc' })
      expect(desc).toContain('自动收货')
    })

    it('transaction_type + quantity 返回入库/出库数量', () => {
      const desc1 = formatTraceEventDescription('SOME_EVENT', { transaction_type: 'receipt', quantity: 100 })
      expect(desc1).toContain('入库')
      expect(desc1).toContain('100')
      const desc2 = formatTraceEventDescription('SOME_EVENT', { transaction_type: 'issue', quantity: 50 })
      expect(desc2).toContain('出库')
      const desc3 = formatTraceEventDescription('SOME_EVENT', { transaction_type: 'adjust', quantity: 5 })
      expect(desc3).toContain('变动')
    })

    it('无任何匹配返回空字符串', () => {
      expect(formatTraceEventDescription('UNKNOWN_EVENT', {})).toBe('')
    })
  })

  describe('parseSourceId', () => {
    it('字符串 source_id 返回', () => {
      expect(parseSourceId({ source_id: 'po-001' })).toBe('po-001')
    })

    it('空字符串返回 undefined', () => {
      expect(parseSourceId({ source_id: '' })).toBeUndefined()
    })

    it('非字符串返回 undefined', () => {
      expect(parseSourceId({ source_id: 123 })).toBeUndefined()
      expect(parseSourceId({})).toBeUndefined()
    })
  })

  describe('extractDocNo', () => {
    it('从 order_no 提取', () => {
      expect(extractDocNo({ order_no: 'PO-001' })).toBe('PO-001')
    })

    it('从 shipment_no 提取', () => {
      expect(extractDocNo({ shipment_no: 'SH-002' })).toBe('SH-002')
    })

    it('从 invoice_no 提取', () => {
      expect(extractDocNo({ invoice_no: 'INV-003' })).toBe('INV-003')
    })

    it('从 inspection_no 提取', () => {
      expect(extractDocNo({ inspection_no: 'INS-004' })).toBe('INS-004')
    })

    it('从 doc_no 提取', () => {
      expect(extractDocNo({ doc_no: 'DOC-005' })).toBe('DOC-005')
    })

    it('从 contract_no 提取', () => {
      expect(extractDocNo({ contract_no: 'CT-006' })).toBe('CT-006')
    })

    it('从 reference_no 提取', () => {
      expect(extractDocNo({ reference_no: 'REF-007' })).toBe('REF-007')
    })

    it('从 lot_no 提取', () => {
      expect(extractDocNo({ lot_no: 'LOT-008' })).toBe('LOT-008')
    })

    it('从 transaction_no 提取', () => {
      expect(extractDocNo({ transaction_no: 'TXN-009' })).toBe('TXN-009')
    })

    it('inventory 类型优先从 reference_no 提取', () => {
      expect(extractDocNo({}, 'inventory')).toBeUndefined()
      expect(extractDocNo({ reference_no: 'REF-010' }, 'inventory')).toBe('REF-010')
    })

    it('无匹配返回 undefined', () => {
      expect(extractDocNo({ other: 'x' })).toBeUndefined()
    })

    it('空字符串跳过', () => {
      expect(extractDocNo({ order_no: '', shipment_no: 'SH-010' })).toBe('SH-010')
    })
  })

  describe('resolveEntityRoute', () => {
    it('purchase_order 返回带 useParams 的路由', () => {
      const r = resolveEntityRoute('purchase_order')
      expect(r).toEqual({ routeName: 'purchase-order-detail', useParams: true })
    })

    it('inventory 返回 useParams=false', () => {
      const r = resolveEntityRoute('inventory')
      expect(r).toEqual({ routeName: 'warehouse-inventory', useParams: false })
    })

    it('payment 返回 useParams=false', () => {
      const r = resolveEntityRoute('payment')
      expect(r).toEqual({ routeName: 'finance-payments', useParams: false })
    })

    it('field_document + sourceType 返回对应现场模块路由', () => {
      const r = resolveEntityRoute('field_document', 'delivery_receipt')
      expect(r).toEqual({ routeName: 'delivery-receipt-detail', useParams: true })
    })

    it('field_document + installation sourceType', () => {
      const r = resolveEntityRoute('field_document', 'installation')
      expect(r).toEqual({ routeName: 'installation-detail', useParams: true })
    })

    it('现场模块直接路由', () => {
      expect(resolveEntityRoute('delivery_receipt')).toEqual({ routeName: 'delivery-receipt-detail', useParams: true })
      expect(resolveEntityRoute('acceptance')).toEqual({ routeName: 'acceptance-detail', useParams: true })
    })

    it('未知实体返回 null', () => {
      expect(resolveEntityRoute('unknown_entity')).toBeNull()
    })

    it('correlation 返回 trace-graph', () => {
      const r = resolveEntityRoute('correlation')
      expect(r).toEqual({ routeName: 'trace-graph', useParams: true })
    })
  })

  describe('resolveTraceEventLinks', () => {
    it('inventory 类型优先链接来源单据', () => {
      const links = resolveTraceEventLinks({
        id: '1',
        aggregateType: 'inventory',
        aggregateId: 'inv-1',
        eventData: { source_type: 'purchase_order', source_id: 'po-1', doc_no: 'PO-001' },
      })
      expect(links.length).toBeGreaterThanOrEqual(1)
      expect(links.some((l) => l.routeName === 'purchase-order-detail')).toBe(true)
      expect(links.some((l) => l.routeName === 'warehouse-inventory')).toBe(true)
    })

    it('普通实体返回详情链接', () => {
      const links = resolveTraceEventLinks({
        id: '1',
        aggregateType: 'purchase_order',
        aggregateId: 'po-1',
        eventData: { doc_no: 'PO-001' },
      })
      expect(links.length).toBeGreaterThanOrEqual(1)
      expect(links[0].routeName).toBe('purchase-order-detail')
      expect(links[0].params?.id).toBe('po-1')
    })

    it('correlation 类型不返回详情链接', () => {
      const links = resolveTraceEventLinks({
        id: '1',
        aggregateType: 'correlation',
        aggregateId: 'corr-1',
      })
      expect(links).toEqual([])
    })

    it('有 sourceType+sourceId 但无 aggregateType 返回来源链接', () => {
      const links = resolveTraceEventLinks({
        id: '1',
        eventData: { source_type: 'shipment', source_id: 'sh-1' },
      })
      expect(links.some((l) => l.routeName === 'shipment-detail')).toBe(true)
    })
  })

  describe('navigateTraceLink', () => {
    it('path 链接调用 router.push(path)', () => {
      const router = { push: vi.fn() } as any
      navigateTraceLink(router, { label: '测试', path: '/some/path', kind: 'detail' })
      expect(router.push).toHaveBeenCalledWith('/some/path')
    })

    it('无 routeName 不调用 push', () => {
      const router = { push: vi.fn() } as any
      navigateTraceLink(router, { label: '测试', kind: 'detail' })
      expect(router.push).not.toHaveBeenCalled()
    })

    it('有 params.id 调用 push with params', () => {
      const router = { push: vi.fn() } as any
      navigateTraceLink(router, {
        label: '测试', routeName: 'detail', params: { id: '123' }, kind: 'detail',
      })
      expect(router.push).toHaveBeenCalledWith({
        name: 'detail', params: { id: '123' }, query: undefined,
      })
    })

    it('无 params.id 调用 push without params', () => {
      const router = { push: vi.fn() } as any
      navigateTraceLink(router, { label: '测试', routeName: 'list', kind: 'list' })
      expect(router.push).toHaveBeenCalledWith({ name: 'list', query: undefined })
    })

    it('带 query 调用 push with query', () => {
      const router = { push: vi.fn() } as any
      navigateTraceLink(router, {
        label: '测试', routeName: 'list', query: { tab: '1' }, kind: 'list',
      })
      expect(router.push).toHaveBeenCalledWith({ name: 'list', query: { tab: '1' } })
    })
  })

  describe('navigateEntityLink', () => {
    it('correlation 类型跳转到 trace-graph', () => {
      const router = { push: vi.fn() } as any
      navigateEntityLink(router, 'correlation', 'corr-1', undefined, 'corr-1')
      expect(router.push).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'corr-1' } })
    })

    it('普通实体跳转到详情', () => {
      const router = { push: vi.fn() } as any
      navigateEntityLink(router, 'purchase_order', 'po-1')
      expect(router.push).toHaveBeenCalledWith({
        name: 'purchase-order-detail', params: { id: 'po-1' },
      })
    })

    it('inventory 跳转到列表（useParams=false）', () => {
      const router = { push: vi.fn() } as any
      navigateEntityLink(router, 'inventory', 'inv-1')
      expect(router.push).toHaveBeenCalledWith({ name: 'warehouse-inventory' })
    })

    it('未知实体不跳转', () => {
      const router = { push: vi.fn() } as any
      navigateEntityLink(router, 'unknown', '1')
      expect(router.push).not.toHaveBeenCalled()
    })

    it('field_document + sourceType 跳转到对应模块', () => {
      const router = { push: vi.fn() } as any
      navigateEntityLink(router, 'field_document', 'dr-1', 'delivery_receipt')
      expect(router.push).toHaveBeenCalledWith({
        name: 'delivery-receipt-detail', params: { id: 'dr-1' },
      })
    })
  })

  describe('navigateLinkageHint', () => {
    it('路径开头 / 直接 push', () => {
      const router = { push: vi.fn() } as any
      navigateLinkageHint(router, '/some/path', '1')
      expect(router.push).toHaveBeenCalledWith('/some/path')
    })

    it('空 routeHint + entityType 调用 navigateEntityLink', () => {
      const router = { push: vi.fn() } as any
      navigateLinkageHint(router, '', 'po-1', 'purchase_order')
      expect(router.push).toHaveBeenCalledWith({
        name: 'purchase-order-detail', params: { id: 'po-1' },
      })
    })

    it('listOnly 路由名不带 params', () => {
      const router = { push: vi.fn() } as any
      navigateLinkageHint(router, 'warehouse-inventory', '1')
      expect(router.push).toHaveBeenCalledWith({ name: 'warehouse-inventory' })
    })

    it('非 listOnly 路由名带 params', () => {
      const router = { push: vi.fn() } as any
      navigateLinkageHint(router, 'purchase-order-detail', 'po-1')
      expect(router.push).toHaveBeenCalledWith({
        name: 'purchase-order-detail', params: { id: 'po-1' },
      })
    })

    it('purchase-orders 是 listOnly', () => {
      const router = { push: vi.fn() } as any
      navigateLinkageHint(router, 'purchase-orders', '1')
      expect(router.push).toHaveBeenCalledWith({ name: 'purchase-orders' })
    })
  })

  describe('graphNodeToTimelineEntry', () => {
    it('转换 graph 节点为 timeline entry', () => {
      const entry = graphNodeToTimelineEntry({
        id: 'n1',
        label: '采购订单',
        type: 'purchase_order',
        timestamp: '2024-01-01T00:00:00Z',
        event_type: 'PURCHASE_ORDER_CREATED',
        aggregate_type: 'purchase_order',
        aggregate_id: 'po-1',
        data: { foo: 'bar' },
      })
      expect(entry.id).toBe('n1')
      expect(entry.eventType).toBe('PURCHASE_ORDER_CREATED')
      expect(entry.label).toBe('采购订单')
      expect(entry.aggregateType).toBe('purchase_order')
      expect(entry.aggregateId).toBe('po-1')
      expect(entry.eventData).toEqual({ foo: 'bar' })
      expect(entry.occurredAt).toBe('2024-01-01T00:00:00Z')
      expect(entry.timestamp).toBe('2024-01-01T00:00:00Z')
    })

    it('无 event_type 时从 label 推断（排除 TraceID/链路起点）', () => {
      const entry1 = graphNodeToTimelineEntry({
        id: 'n1', label: 'TraceID', type: 'correlation',
      })
      expect(entry1.eventType).toBeUndefined()

      const entry2 = graphNodeToTimelineEntry({
        id: 'n2', label: '链路起点', type: 'correlation',
      })
      expect(entry2.eventType).toBeUndefined()

      const entry3 = graphNodeToTimelineEntry({
        id: 'n3', label: 'PURCHASE_ORDER_CREATED', type: 'event',
      })
      expect(entry3.eventType).toBe('PURCHASE_ORDER_CREATED')
    })

    it('无 aggregate_type 时用 type 兜底', () => {
      const entry = graphNodeToTimelineEntry({
        id: 'n1', label: '测试', type: 'some_type',
      })
      expect(entry.aggregateType).toBe('some_type')
    })
  })

  describe('traceEventToTimelineEntry', () => {
    it('转换后端事件为 timeline entry', () => {
      const entry = traceEventToTimelineEntry({
        id: 'e1',
        event_type: 'PURCHASE_ORDER_CREATED',
        aggregate_type: 'purchase_order',
        aggregate_id: 'po-1',
        event_data: { a: 1 },
        occurred_at: '2024-01-01T00:00:00Z',
        correlation_id: 'corr-1',
      })
      expect(entry.id).toBe('e1')
      expect(entry.eventType).toBe('PURCHASE_ORDER_CREATED')
      expect(entry.aggregateType).toBe('purchase_order')
      expect(entry.aggregateId).toBe('po-1')
      expect(entry.eventData).toEqual({ a: 1 })
      expect(entry.occurredAt).toBe('2024-01-01T00:00:00Z')
      expect(entry.correlationId).toBe('corr-1')
    })
  })

  describe('isCorrelationTimelineEntry', () => {
    it('aggregateType=correlation 返回 true', () => {
      expect(isCorrelationTimelineEntry({ id: '1', aggregateType: 'correlation' } as any)).toBe(true)
    })

    it('eventType=correlation 返回 true', () => {
      expect(isCorrelationTimelineEntry({ id: '1', eventType: 'correlation' } as any)).toBe(true)
    })

    it('label=TraceID 返回 true', () => {
      expect(isCorrelationTimelineEntry({ id: '1', label: 'TraceID' } as any)).toBe(true)
    })

    it('label=链路起点 返回 true', () => {
      expect(isCorrelationTimelineEntry({ id: '1', label: '链路起点' } as any)).toBe(true)
    })

    it('普通事件返回 false', () => {
      expect(isCorrelationTimelineEntry({ id: '1', aggregateType: 'purchase_order' } as any)).toBe(false)
    })
  })

  describe('getTraceEventStageOrder', () => {
    it('correlation 返回 -1', () => {
      const order = getTraceEventStageOrder({ id: '1', aggregateType: 'correlation' } as any)
      expect(order).toBe(-1)
    })

    it('eventData.stage 优先', () => {
      const order = getTraceEventStageOrder({
        id: '1', aggregateType: 'purchase_order', eventData: { stage: 'production' },
      } as any)
      // production 的 order
      expect(order).toBeGreaterThan(0)
    })

    it('INVENTORY_ issue + production_order 返回生产工序', () => {
      const order = getTraceEventStageOrder({
        id: '1', eventType: 'INVENTORY_issue', eventData: { transaction_type: 'issue', source_type: 'production_order' },
      } as any)
      expect(order).toBeGreaterThan(0)
    })

    it('INVENTORY_ issue 非 production 返回出库工序', () => {
      const order = getTraceEventStageOrder({
        id: '1', eventType: 'INVENTORY_issue', eventData: { transaction_type: 'issue' },
      } as any)
      // outbound order
      expect(order).toBeGreaterThan(0)
    })

    it('PURCHASE_ORDER_ 前缀返回采购工序', () => {
      const order = getTraceEventStageOrder({
        id: '1', eventType: 'PURCHASE_ORDER_CREATED',
      } as any)
      expect(order).toBeGreaterThanOrEqual(0)
    })

    it('aggregateType=purchase_order 返回采购工序', () => {
      const order = getTraceEventStageOrder({
        id: '1', aggregateType: 'purchase_order',
      } as any)
      expect(order).toBeGreaterThanOrEqual(0)
    })

    it('未知事件返回 99', () => {
      const order = getTraceEventStageOrder({
        id: '1', eventType: 'UNKNOWN_EVENT', aggregateType: 'unknown',
      } as any)
      expect(order).toBe(99)
    })

    it('field_document + source_type 推断工序', () => {
      const order = getTraceEventStageOrder({
        id: '1', aggregateType: 'field_document', eventData: { source_type: 'installation' },
      } as any)
      expect(order).toBeGreaterThanOrEqual(0)
    })
  })

  describe('getTraceEventStageLabel', () => {
    it('correlation 返回 undefined', () => {
      expect(getTraceEventStageLabel({ id: '1', aggregateType: 'correlation' } as any)).toBeUndefined()
    })

    it('未知工序返回 undefined', () => {
      expect(getTraceEventStageLabel({
        id: '1', eventType: 'UNKNOWN', aggregateType: 'unknown',
      } as any)).toBeUndefined()
    })

    it('已知工序返回短标签', () => {
      const label = getTraceEventStageLabel({
        id: '1', eventType: 'PURCHASE_ORDER_CREATED',
      } as any)
      expect(typeof label).toBe('string')
      expect(label).toBeTruthy()
    })
  })

  describe('sortTraceTimelineItems', () => {
    const items: TraceTimelineEntry[] = [
      { id: '1', occurredAt: '2024-01-03T00:00:00Z', aggregateType: 'purchase_order', eventType: 'PURCHASE_ORDER_CREATED' },
      { id: '2', occurredAt: '2024-01-01T00:00:00Z', aggregateType: 'shipment', eventType: 'SHIPMENT_shipped' },
      { id: '3', occurredAt: '2024-01-02T00:00:00Z', aggregateType: 'correlation', eventType: 'correlation' },
    ]

    it('空数组返回空数组副本', () => {
      const result = sortTraceTimelineItems([], 'time_asc')
      expect(result).toEqual([])
      expect(result).not.toBe([]) // 是副本
    })

    it('单元素数组返回副本', () => {
      const single = [items[0]]
      const result = sortTraceTimelineItems(single, 'time_asc')
      expect(result).toEqual(single)
      expect(result).not.toBe(single)
    })

    it('time_asc 按时间升序，correlation 在前', () => {
      const result = sortTraceTimelineItems(items, 'time_asc')
      expect(result[0].id).toBe('3') // correlation 最前
      expect(result[1].id).toBe('2') // 2024-01-01
      expect(result[2].id).toBe('1') // 2024-01-03
    })

    it('time_desc 按时间倒序，correlation 在后', () => {
      const result = sortTraceTimelineItems(items, 'time_desc')
      // correlation 在最后
      expect(result[result.length - 1].id).toBe('3')
    })

    it('stage_asc 按工序升序', () => {
      const result = sortTraceTimelineItems(items, 'stage_asc')
      expect(result[0].id).toBe('3') // correlation 最前
    })

    it('stage_desc 按工序倒序', () => {
      const result = sortTraceTimelineItems(items, 'stage_desc')
      expect(result[result.length - 1].id).toBe('3') // correlation 最后
    })

    it('不修改原数组', () => {
      const original = [...items]
      sortTraceTimelineItems(items, 'time_asc')
      expect(items.map((i) => i.id)).toEqual(original.map((i) => i.id))
    })
  })
})
