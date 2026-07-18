import { DEMO_BATCH_IDS, DEMO_CORR1A, DEMO_CORR20, DEMO_PROJECT_IDS, DEMO_PRODUCTS } from './seed-data'

export type ScopedDoc = {
  id: string
  doc_no: string
  project_id?: string
  batch_id?: string
  correlation_id: string
  status: string
  remark?: string
  created_at: string
  updated_at?: string
}

export type DemoDeliveryReceipt = ScopedDoc & {
  shipment_id?: string
  shipment_no?: string
  signer_name?: string
  received_qty: number
  discrepancy?: string
}

export type DemoInstallation = ScopedDoc & {
  technician?: string
  location?: string
  debug_result?: string
}

export type DemoAcceptance = ScopedDoc & {
  signoff_by?: string
  acceptance_score?: number
  go_live_date?: string
}

export type DemoAsset = ScopedDoc & {
  asset_name: string
  asset_value: number
  depreciation_years?: number
  acceptance_id?: string
}

export type DemoOutboundOrder = ScopedDoc & {
  material_id: string
  material_name?: string
  warehouse_id: string
  quantity: number
  lot_no: string
  shipment_id?: string
}

export type DemoWarehouseTransaction = {
  id: string
  transaction_no: string
  transaction_type: 'receipt' | 'issue'
  material_id: string
  material_name?: string
  warehouse_id: string
  warehouse_name?: string
  lot_no: string
  quantity: number
  reference_no?: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
  created_at: string
}

export const DEMO_DELIVERY_RECEIPTS: DemoDeliveryReceipt[] = []

export const DEMO_INSTALLATIONS: DemoInstallation[] = [
  {
    id: 'ins-001',
    doc_no: 'INS202601200001',
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    correlation_id: DEMO_CORR1A,
    status: 'in_progress',
    technician: '李工',
    location: '上海 A 区产线',
    created_at: '2026-01-20T09:00:00Z',
  },
]

export const DEMO_ACCEPTANCES: DemoAcceptance[] = []

export const DEMO_ASSETS: DemoAsset[] = []

export const DEMO_OUTBOUND_ORDERS: DemoOutboundOrder[] = [
  {
    id: 'ob-chain-001',
    doc_no: 'OB-CHAIN-001',
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    correlation_id: DEMO_CORR1A,
    material_id: DEMO_PRODUCTS[0].id,
    material_name: DEMO_PRODUCTS[0].name,
    warehouse_id: '30000000-0000-0000-0000-000000000003',
    quantity: 10,
    lot_no: 'FG-MO-CHAIN-001',
    status: 'draft',
    remark: '全链路演示出库单',
    created_at: '2026-01-24T07:00:00Z',
  },
  {
    id: 'ob-001',
    doc_no: 'OB202601180001',
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.merged,
    correlation_id: DEMO_CORR20,
    material_id: '10000000-0000-0000-0000-000000000002',
    material_name: '主控 PCB 板（合并批次）',
    warehouse_id: '30000000-0000-0000-0000-000000000001',
    quantity: 80,
    lot_no: 'LOT-MERGE-SH-SZ-01',
    status: 'confirmed',
    created_at: '2026-01-18T14:00:00Z',
  },
]

export const DEMO_WAREHOUSE_TRANSACTIONS: DemoWarehouseTransaction[] = []
