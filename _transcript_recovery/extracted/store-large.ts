  if (next === 'delivered') {
    onShipmentDelivered(demoStore, sh)
  }
  return sh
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
  const passed = insps.filter((i) => i.result === 'passed').length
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
    shipments_in_transit: ships.filter((s) => s.status === 'shipped').length,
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
  const push = (entity_type: string, entity: { id: string; status: string; created_at?: string }, doc_no: string, stage: string, route_hint: string) => {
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
  if (status) list = list.filter((i) => ('status' in i && (i as { status?: string }).status === status) || ('result' in i && (i as { result?: string }).result === status))
  return pageSlice(list, Number(params?.page ?? 1), Number(params?.page_size ?? 20))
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
    case 'dashboard/summary':
      return buildDashboardSummary(params)
    case 'projects':
      return listProjects({ page, page_size: pageSize, status: params?.status as string | undefined })
    case 'projects/batches':
      return listBatches({
        page,
        page_size: pageSize,
        project_id: params?.project_id as string | undefined,
        lifecycle: params?.lifecycle as string | undefined,
      })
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
    case 'finance/payments':
      return pageSlice(demoStore.payments, page, pageSize)
    case 'templates':
      return demoStore.customTemplates
    case 'data/entities':
      return []
    case 'files':
      return []
    case 'traceability/graph':
      return buildTraceGraph(String(params?.correlation_id ?? resolveScopeCorrelation(scopeFromParams(params)) ?? demoStore.purchaseOrders[0]?.correlation_id ?? ''))
    case 'traceability/links':
      return buildLinkGraph(String(params?.correlation_id ?? resolveScopeCorrelation(scopeFromParams(params)) ?? ''))
    default: {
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
      if (supMatch) return demoStore.suppliers.find((s) => s.id === supMatch[1]) ?? null
      const matMatch = path.match(/^purchase\/materials\/([^/]+)$/)
      if (matMatch) return demoStore.materials.find((m) => m.id === matMatch[1]) ?? null
      const poMatch = path.match(/^purchase\/orders\/([^/]+)$/)
      if (poMatch) return demoStore.purchaseOrders.find((o) => o.id === poMatch[1]) ?? null
      const poTrace = path.match(/^purchase\/orders\/([^/]+)\/trace$/)
      if (poTrace) return demoStore.traces.get(poTrace[1]) ?? []
      const prodMatch = path.match(/^production\/orders\/([^/]+)$/)
      if (prodMatch) return demoStore.productionOrders.find((o) => o.id === prodMatch[1]) ?? null
      const inspMatch = path.match(/^quality\/inspections\/([^/]+)$/)
      if (inspMatch) return demoStore.inspections.find((i) => i.id === inspMatch[1]) ?? null
      const obMatch = path.match(/^warehouse\/outbound\/([^/]+)$/)
      if (obMatch) return getOutbound(demoStore, obMatch[1])
      const shipMatch = path.match(/^logistics\/shipments\/([^/]+)$/)
      if (shipMatch) return demoStore.shipments.find((s) => s.id === shipMatch[1]) ?? null
      const invMatch = path.match(/^finance\/invoices\/([^/]+)$/)
      if (invMatch) return demoStore.invoices.find((i) => i.id === invMatch[1]) ?? null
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
  const batchMerge = path.match(/^projects\/batches\/merge$/)
  if (batchMerge) return mergeBatches(body as Parameters<typeof mergeBatches>[0])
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
    const b = body as { result?: string }
    insp.result = b?.result ?? 'passed'
    if (insp.result === 'passed') onInspectionPassed(demoStore, insp)
    return insp
  }
  const inspReport = path.match(/^quality\/inspections\/([^/]+)\/generate-report$/)
  if (inspReport) return { report_url: '/demo/report.html', file_id: `file-${Date.now()}` }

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

  if (path === 'logistics/shipments') {
    const b = body as Record<string, unknown>
    const sh = {
      id: `sh-${shipSeq++}`,
      shipment_no: `SH${Date.now()}`,
      correlation_id: String(b.correlation_id ?? crypto.randomUUID()),
      project_id: b.project_id as string | undefined,
      batch_id: b.batch_id as string | undefined,
      status: 'created',
      created_at: new Date().toISOString(),
      tracks: [],
      ...b,
    }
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
  if (invPay) return invoiceAction(invPay[1], 'pay')

  for (const mod of Object.values(FIELD_MODULES)) {
    if (path === mod.apiPath) return createField(demoStore, mod.apiPath, body as Record<string, unknown>)
    const confirm = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)\\/confirm$`))
    if (confirm) return confirmField(demoStore, mod.apiPath, confirm[1])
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
    const s = demoStore.suppliers.find((x) => x.id === supMatch[1])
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
  const invMatch = path.match(/^finance\/invoices\/([^/]+)$/)
  if (invMatch) {
    const i = demoStore.invoices.find((x) => x.id === invMatch[1])
    if (!i) throw new Error('发票不存在')
    Object.assign(i, body)
    return i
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
  if (projMatch && projMatch[1] !== 'batches') {
    const idx = projectsStore.projects.findIndex((p) => p.id === projMatch[1])
    if (idx < 0) throw new Error('项目不存在')
    projectsStore.projects.splice(idx, 1)
    return { ok: true }
  }
  const batchMatch = path.match(/^projects\/batches\/([^/]+)$/)
  if (batchMatch) {
    const idx = projectsStore.batches.findIndex((b) => b.id === batchMatch[1])
    if (idx < 0) throw new Error('批次不存在')
    projectsStore.batches.splice(idx, 1)
    return { ok: true }
  }
  const supMatch = path.match(/^purchase\/suppliers\/([^/]+)$/)
  if (supMatch) {
    const idx = demoStore.suppliers.findIndex((s) => s.id === supMatch[1])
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
  for (const mod of Object.values(FIELD_MODULES)) {
    const m = path.match(new RegExp(`^${mod.apiPath.replace(/\//g, '\\/')}\\/([^/]+)$`))
    if (m) return deleteField(demoStore, mod.apiPath, m[1])
  }
  throw new Error(`演示模式暂不支持: DELETE ${path}`)
}