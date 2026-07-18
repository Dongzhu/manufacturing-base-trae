import type { ProcessStageKey } from '../../config/processFlow'
import { STAGE_MAP } from '../../config/processFlow'
import type {
  DemoAcceptance,
  DemoAsset,
  DemoDeliveryReceipt,
  DemoInstallation,
  DemoOutboundOrder,
  DemoWarehouseTransaction,
} from './field-seed'
import { projectsStore } from './projects-store'
import { computeProjectStage, deriveProjectStatus } from '../../domain/project-batch'

type DemoStore = {
  materials: { id: string; name: string }[]
  products: { id: string; name: string; code?: string }[]
  warehouses: { id: string; code: string; name: string }[]
  inventory: Array<{
    id: string
    material_id: string
    material?: { name: string }
    warehouse_id: string
    warehouse?: { name: string }
    lot_no: string
    quantity: number
  }>
  inspections: Array<{
    id: string
    inspection_no: string
    inspection_type: string
    result: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    material_id: string
    lot_no: string
    created_at: string
    defect_count?: number
    inspection_date?: string
  }>
  invoices: Array<{
    id: string
    invoice_no: string
    customer_id: string
    customer: { id: string; name: string }
    status: string
    total_amount: number
    correlation_id: string
    project_id?: string
    batch_id?: string
    created_at: string
  }>
  shipments: Array<{
    id: string
    shipment_no: string
    sales_order_id?: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    status: string
    carrier?: string
    tracking_no?: string
    created_at: string
    tracks?: { status: string; location?: string; tracked_at: string }[]
  }>
  salesOrders: Array<{ id: string; customer_id: string; customer?: { id: string; name: string }; total_amount: number }>
  customers: { id: string; name: string }[]
  productionOrders: Array<{ id: string; order_no: string; correlation_id: string; project_id?: string; batch_id?: string; product_id: string; planned_qty: number }>
  deliveryReceipts: DemoDeliveryReceipt[]
  installations: DemoInstallation[]
  acceptances: DemoAcceptance[]
  assets: DemoAsset[]
  outboundOrders: DemoOutboundOrder[]
  transactions: DemoWarehouseTransaction[]
}

let inspSeq = 100
let invSeq = 100
let drSeq = 1
let insSeq = 2
let accSeq = 1
let astSeq = 1
let obSeq = 2
let txSeq = 1
let shipSeq = 2

export function syncBatchByCorrelation(correlationId: string, stage: ProcessStageKey) {
  const batch = projectsStore.batches.find((b) => b.correlation_id === correlationId && b.lifecycle === 'active')
  if (!batch) return
  const cur = STAGE_MAP[batch.current_stage]?.order ?? 0
  const next = STAGE_MAP[stage]?.order ?? 0
  if (next >= cur) {
    batch.current_stage = stage
    batch.updated_at = new Date().toISOString()
  }
  const project = projectsStore.projects.find((p) => p.id === batch.project_id)
  if (project) {
    const batches = projectsStore.batches.filter((b) => b.project_id === project.id)
    project.current_stage = computeProjectStage(batches)
    project.status = deriveProjectStatus(project.current_stage)
  }
}

function recordTx(
  store: DemoStore,
  input: Omit<DemoWarehouseTransaction, 'id' | 'transaction_no' | 'created_at'>,
) {
  store.transactions.unshift({
    id: `tx-${txSeq++}`,
    transaction_no: `TX${Date.now()}`,
    created_at: new Date().toISOString(),
    ...input,
  })
}

export function warehouseReceiptSync(
  store: DemoStore,
  input: {
    material_id: string
    warehouse_id: string
    quantity: number
    lot_no: string
    reference_no?: string
    correlation_id?: string
    project_id?: string
    batch_id?: string
  },
) {
  const material = store.materials.find((m) => m.id === input.material_id) ?? store.products.find((p) => p.id === input.material_id)
  const warehouse = store.warehouses.find((w) => w.id === input.warehouse_id)
  if (!material || !warehouse) return
  const existing = store.inventory.find(
    (i) =>
      i.material_id === input.material_id &&
      i.warehouse_id === input.warehouse_id &&
      i.lot_no === input.lot_no,
  )
  const before = existing?.quantity ?? 0
  if (existing) {
    existing.quantity += input.quantity
  } else {
    store.inventory.unshift({
      id: `inv-${Date.now()}`,
      material_id: input.material_id,
      material: material as { name: string },
      warehouse_id: input.warehouse_id,
      warehouse,
      lot_no: input.lot_no,
      quantity: input.quantity,
    })
  }
  recordTx(store, {
    transaction_type: 'receipt',
    material_id: input.material_id,
    material_name: material.name,
    warehouse_id: input.warehouse_id,
    warehouse_name: warehouse.name,
    lot_no: input.lot_no,
    quantity: input.quantity,
    reference_no: input.reference_no,
    correlation_id: input.correlation_id,
    project_id: input.project_id,
    batch_id: input.batch_id,
  })
  void before
}

export function warehouseIssueSync(
  store: DemoStore,
  input: {
    material_id: string
    warehouse_id: string
    quantity: number
    lot_no: string
    reference_no?: string
    correlation_id?: string
    project_id?: string
    batch_id?: string
  },
) {
  const material = store.materials.find((m) => m.id === input.material_id)
  const warehouse = store.warehouses.find((w) => w.id === input.warehouse_id)
  const existing = store.inventory.find(
    (i) =>
      i.material_id === input.material_id &&
      i.warehouse_id === input.warehouse_id &&
      i.lot_no === input.lot_no,
  )
  if (!material || !warehouse || !existing || existing.quantity < input.quantity) return
  existing.quantity -= input.quantity
  recordTx(store, {
    transaction_type: 'issue',
    material_id: input.material_id,
    material_name: material.name,
    warehouse_id: input.warehouse_id,
    warehouse_name: warehouse.name,
    lot_no: input.lot_no,
    quantity: input.quantity,
    reference_no: input.reference_no,
    correlation_id: input.correlation_id,
    project_id: input.project_id,
    batch_id: input.batch_id,
  })
}

export function onPurchaseReceived(
  store: DemoStore,
  order: {
    id: string
    order_no: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    items?: { material_id: string; quantity: number; lot_no?: string }[]
  },
) {
  const rawWh = store.warehouses.find((w) => w.code === 'RAW')
  if (!rawWh) return
  for (const item of order.items ?? []) {
    const lotNo = item.lot_no || `PO-${order.order_no}`
    warehouseReceiptSync(store, {
      material_id: item.material_id,
      warehouse_id: rawWh.id,
      quantity: item.quantity,
      lot_no: lotNo,
      reference_no: order.order_no,
      correlation_id: order.correlation_id,
      project_id: order.project_id,
      batch_id: order.batch_id,
    })
    const exists = store.inspections.some(
      (i) => i.correlation_id === order.correlation_id && i.result === 'pending' && i.material_id === item.material_id,
    )
    if (!exists) {
      store.inspections.unshift({
        id: `q-sync-${inspSeq++}`,
        inspection_no: `IQC${Date.now()}`,
        inspection_type: 'IQC',
        result: 'pending',
        correlation_id: order.correlation_id,
        project_id: order.project_id,
        batch_id: order.batch_id,
        material_id: item.material_id,
        lot_no: lotNo,
        defect_count: 0,
        inspection_date: new Date().toISOString(),
        created_at: new Date().toISOString(),
      })
    }
  }
  syncBatchByCorrelation(order.correlation_id, 'quality')
}

export function onProductionStart(
  store: DemoStore,
  order: { id: string; order_no: string; correlation_id: string; project_id?: string; batch_id?: string; planned_qty: number; product_id: string },
) {
  const rawWh = store.warehouses.find((w) => w.code === 'RAW')
  if (!rawWh) return
  const bomMaterials = store.materials.slice(0, 2)
  for (const mat of bomMaterials) {
    warehouseIssueSync(store, {
      material_id: mat.id,
      warehouse_id: rawWh.id,
      quantity: Math.min(10, order.planned_qty),
      lot_no: 'LOT001',
      reference_no: order.order_no,
      correlation_id: order.correlation_id,
      project_id: order.project_id,
      batch_id: order.batch_id,
    })
  }
  syncBatchByCorrelation(order.correlation_id, 'production')
}

export function onProductionComplete(
  store: DemoStore,
  order: { order_no: string; correlation_id: string; project_id?: string; batch_id?: string; product_id: string; planned_qty: number },
) {
  const fgWh = store.warehouses.find((w) => w.code === 'FG')
  const product = store.products.find((p) => p.id === order.product_id)
  if (fgWh && product) {
    warehouseReceiptSync(store, {
      material_id: product.id,
      warehouse_id: fgWh.id,
      quantity: order.planned_qty,
      lot_no: `FG-${order.order_no}`,
      reference_no: order.order_no,
      correlation_id: order.correlation_id,
      project_id: order.project_id,
      batch_id: order.batch_id,
    })
  }
  store.inspections.unshift({
    id: `q-fqc-${inspSeq++}`,
    inspection_no: `FQC${Date.now()}`,
    inspection_type: 'FQC',
    result: 'pending',
    correlation_id: order.correlation_id,
    project_id: order.project_id,
    batch_id: order.batch_id,
    material_id: order.product_id,
    lot_no: `FG-${order.order_no}`,
    created_at: new Date().toISOString(),
  })
  syncBatchByCorrelation(order.correlation_id, 'quality')
}

export function onInspectionPassed(
  store: DemoStore,
  insp: { inspection_type: string; correlation_id: string; project_id?: string; batch_id?: string; material_id: string; lot_no?: string },
) {
  if (insp.inspection_type === 'IQC') {
    syncBatchByCorrelation(insp.correlation_id, 'production')
    return
  }
  if (insp.inspection_type === 'FQC') {
    const exists = store.outboundOrders.some((o) => o.correlation_id === insp.correlation_id && o.status !== 'cancelled')
    if (!exists) {
      const fgWh = store.warehouses.find((w) => w.code === 'FG') ?? store.warehouses[0]
      const mat = store.materials.find((m) => m.id === insp.material_id) ?? store.products.find((p) => p.id === insp.material_id)
      store.outboundOrders.unshift({
        id: `ob-${obSeq++}`,
        doc_no: `OB${Date.now()}`,
        project_id: insp.project_id,
        batch_id: insp.batch_id,
        correlation_id: insp.correlation_id,
        material_id: insp.material_id,
        material_name: mat?.name,
        warehouse_id: fgWh.id,
        quantity: 10,
        lot_no: insp.lot_no ?? 'LOT-DEMO',
        status: 'draft',
        created_at: new Date().toISOString(),
      })
    }
    syncBatchByCorrelation(insp.correlation_id, 'outbound')
  }
}

export function onOutboundConfirmed(store: DemoStore, ob: DemoOutboundOrder) {
  warehouseIssueSync(store, {
    material_id: ob.material_id,
    warehouse_id: ob.warehouse_id,
    quantity: ob.quantity,
    lot_no: ob.lot_no,
    reference_no: ob.doc_no,
    correlation_id: ob.correlation_id,
    project_id: ob.project_id,
    batch_id: ob.batch_id,
  })
  ob.status = 'confirmed'
  const exists = store.shipments.some((s) => s.correlation_id === ob.correlation_id && !['delivered', 'closed'].includes(s.status))
  if (!exists) {
    const so = store.salesOrders[0]
    store.shipments.unshift({
      id: `sh-sync-${shipSeq++}`,
      shipment_no: `SH${Date.now()}`,
      sales_order_id: so?.id,
      correlation_id: ob.correlation_id,
      project_id: ob.project_id,
      batch_id: ob.batch_id,
      carrier: '顺丰速运',
      tracking_no: `SF${Date.now()}`,
      status: 'created',
      created_at: new Date().toISOString(),
      tracks: [],
    })
  }
  syncBatchByCorrelation(ob.correlation_id, 'shipping')
}

export function onShipmentDelivered(
  store: DemoStore,
  sh: { id: string; shipment_no: string; correlation_id: string; project_id?: string; batch_id?: string },
) {
  if (!store.invoices.some((i) => i.correlation_id === sh.correlation_id)) {
    const customer = store.customers[0]
    store.invoices.unshift({
      id: `fi-sync-${invSeq++}`,
      invoice_no: `INV${Date.now()}`,
      customer_id: customer.id,
      customer,
      project_id: sh.project_id,
      batch_id: sh.batch_id,
      status: 'draft',
      total_amount: 9999,
      correlation_id: sh.correlation_id,
      created_at: new Date().toISOString(),
    })
  }
  if (!store.deliveryReceipts.some((d) => d.shipment_id === sh.id)) {
    store.deliveryReceipts.unshift({
      id: `dr-${drSeq++}`,
      doc_no: `DR${Date.now()}`,
      shipment_id: sh.id,
      shipment_no: sh.shipment_no,
      project_id: sh.project_id,
      batch_id: sh.batch_id,
      correlation_id: sh.correlation_id,
      status: 'pending',
      received_qty: 0,
      created_at: new Date().toISOString(),
    })
  }
  syncBatchByCorrelation(sh.correlation_id, 'delivery-receipt')
}

export function onDeliveryReceiptConfirmed(store: DemoStore, dr: DemoDeliveryReceipt) {
  dr.status = 'confirmed'
  const wipWh = store.warehouses.find((w) => w.code === 'WIP') ?? store.warehouses[0]
  warehouseReceiptSync(store, {
    material_id: store.products[0]?.id ?? store.materials[0].id,
    warehouse_id: wipWh.id,
    quantity: dr.received_qty || 1,
    lot_no: `PRJ-${dr.doc_no}`,
    reference_no: dr.doc_no,
    correlation_id: dr.correlation_id,
    project_id: dr.project_id,
    batch_id: dr.batch_id,
  })
  if (!store.installations.some((i) => i.correlation_id === dr.correlation_id && i.status !== 'cancelled')) {
    store.installations.unshift({
      id: `ins-${insSeq++}`,
      doc_no: `INS${Date.now()}`,
      project_id: dr.project_id,
      batch_id: dr.batch_id,
      correlation_id: dr.correlation_id,
      status: 'planned',
      created_at: new Date().toISOString(),
    })
  }
  syncBatchByCorrelation(dr.correlation_id, 'installation')
}

export function onInstallationComplete(store: DemoStore, task: DemoInstallation) {
  task.status = 'completed'
  if (!store.acceptances.some((a) => a.correlation_id === task.correlation_id && a.status !== 'cancelled')) {
    store.acceptances.unshift({
      id: `acc-${accSeq++}`,
      doc_no: `ACC${Date.now()}`,
      project_id: task.project_id,
      batch_id: task.batch_id,
      correlation_id: task.correlation_id,
      status: 'pending',
      created_at: new Date().toISOString(),
    })
  }
  syncBatchByCorrelation(task.correlation_id, 'acceptance')
}

export function onAcceptancePassed(store: DemoStore, acc: DemoAcceptance) {
  acc.status = 'passed'
  if (!store.assets.some((a) => a.correlation_id === acc.correlation_id)) {
    store.assets.unshift({
      id: `ast-${astSeq++}`,
      doc_no: `AST${Date.now()}`,
      asset_name: '产线设备资产',
      asset_value: 99999,
      depreciation_years: 5,
      acceptance_id: acc.id,
      project_id: acc.project_id,
      batch_id: acc.batch_id,
      correlation_id: acc.correlation_id,
      status: 'active',
      created_at: new Date().toISOString(),
    })
  }
  syncBatchByCorrelation(acc.correlation_id, 'assets')
}
