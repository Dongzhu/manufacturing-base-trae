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
      if (exportMatch) return { content: buildDemoExportCSV(exportMatch[1]), content_type: 'text/csv' }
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
      if (supMatch) return demoStore.suppliers.find((s) => (s as { id: string }).id === supMatch[1]) ?? null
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
    if (b?.measurements) insp.measurements = b.measurements
    insp.result = 'pass'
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
    return mockReport(`${insp.inspection_no} 检验报告`)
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
    if (!bom) throw new Error('BOM 不存在')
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
  if (dataImport) return { operation_id: crypto.randomUUID(), total_rows: 1, success_rows: 1, failed_rows: 0, errors: [] }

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
    if (!b) throw new Error('BOM 不存在')
    Object.assign(b, body)
    return b
  }
  const ctMatch = path.match(/^templates\/([^/]+)$/)
  if (ctMatch) {
    const t = (demoStore.customTemplates as Array<Record<string, unknown>>).find((x) => x.id === ctMatch[1])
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
  if (projMatch && projMatch[1] !== 'batches') return deleteProject(projMatch[1])
  const batchMatch = path.match(/^projects\/batches\/([^/]+)$/)
  if (batchMatch) return deleteBatch(batchMatch[1])
  const supMatch = path.match(/^purchase\/suppliers\/([^/]+)$/)
  if (supMatch) {
    const idx = demoStore.suppliers.findIndex((s) => (s as { id: string }).id === supMatch[1])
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
    if (idx < 0) throw new Error('BOM 不存在')
    demoStore.boms.splice(idx, 1)
    return { ok: true }
  }
  const ctMatch = path.match(/^templates\/([^/]+)$/)
  if (ctMatch) {
    const idx = (demoStore.customTemplates as Array<{ id: string }>).findIndex((t) => t.id === ctMatch[1])
    if (idx < 0) throw new Error('模板不存在')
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