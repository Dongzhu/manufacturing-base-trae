import type {
  DemoAcceptance,
  DemoAsset,
  DemoDeliveryReceipt,
  DemoInstallation,
  DemoOutboundOrder,
  DemoWarehouseTransaction,
} from './field-seed'

/** 避免 chain-sync 与 store 循环依赖的类型导出 */
export type DemoStore = {
  suppliers: unknown[]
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
  purchaseOrders: Array<{
    id: string
    order_no: string
    status: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    total_amount?: number
    created_at?: string
    items?: { material_id: string; quantity: number; lot_no?: string }[]
  }>
  productionOrders: Array<{
    id: string
    order_no: string
    status: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    product_id: string
    planned_qty: number
    completed_qty?: number
    actual_qty?: number
    created_at?: string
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
  salesOrders: Array<{ id: string; order_no: string; customer_id: string; customer?: { id: string; name: string }; total_amount: number; correlation_id?: string; status: string; created_at?: string; items?: unknown[] }>
  customers: { id: string; name: string }[]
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
  contracts: Array<{
    id: string
    contract_no: string
    title: string
    contract_type: string
    stage?: string
    reference_type?: string
    reference_id?: string
    party_name?: string
    material_name?: string
    correlation_id: string
    project_id?: string
    batch_id?: string
    total_amount: number
    currency: string
    status: string
    created_at: string
  }>
  deliveryReceipts: DemoDeliveryReceipt[]
  installations: DemoInstallation[]
  acceptances: DemoAcceptance[]
  assets: DemoAsset[]
  outboundOrders: DemoOutboundOrder[]
  transactions: DemoWarehouseTransaction[]
  customTemplates: unknown[]
  qualityTemplates: unknown[]
  payments: unknown[]
}
