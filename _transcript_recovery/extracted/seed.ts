/** 与 backend migrate seed 对齐的演示数据，后端离线时供前端展示 */

export const DEMO_USER = {
  id: '00000000-0000-0000-0000-000000000001',
  username: 'admin',
  display_name: '系统管理员',
  roles: ['admin'],
}

export const DEMO_SUPPLIERS = [
  { id: 'a1000001-0000-0000-0000-000000000001', code: 'SUP001', name: '华东精密零部件有限公司', contact_name: '张经理', contact_phone: '13800001111', status: 'active', rating: 4.5 },
  { id: 'a1000001-0000-0000-0000-000000000002', code: 'SUP002', name: '深圳电子科技供应站', contact_name: '李工', contact_phone: '13900002222', status: 'active', rating: 4.2 },
]

export const DEMO_MATERIALS = [
  { id: '10000000-0000-0000-0000-000000000001', code: 'MAT-001', name: '铝合金外壳', spec: '100x50x20mm', unit: 'pcs', category: '结构件' },
  { id: '10000000-0000-0000-0000-000000000002', code: 'MAT-002', name: '主控 PCB 板', spec: 'V2.1', unit: 'pcs', category: '电子件' },
  { id: '10000000-0000-0000-0000-000000000003', code: 'MAT-003', name: 'M3 不锈钢螺丝', spec: '8mm', unit: 'pcs', category: '标准件' },
]

const corr1 = 'c1000001-0000-0000-0000-000000000001'
const corr2 = 'c1000001-0000-0000-0000-000000000002'

export const DEMO_PURCHASE_ORDERS = [
  {
    id: 'p1000001-0000-0000-0000-000000000001',
    order_no: 'PO202601010001',
    supplier_id: DEMO_SUPPLIERS[0].id,
    supplier: DEMO_SUPPLIERS[0],
    correlation_id: corr1,
    status: 'approved',
    order_date: '2026-01-05',
    expected_date: '2026-01-15',
    total_amount: 12500,
    currency: 'CNY',
    created_at: '2026-01-05T08:00:00Z',
    items: [
      { id: 'pi1', material_id: DEMO_MATERIALS[0].id, material: DEMO_MATERIALS[0], quantity: 100, unit_price: 50, amount: 5000 },
      { id: 'pi2', material_id: DEMO_MATERIALS[1].id, material: DEMO_MATERIALS[1], quantity: 50, unit_price: 150, amount: 7500 },
    ],
  },
  {
    id: 'p1000001-0000-0000-0000-000000000002',
    order_no: 'PO202601080002',
    supplier_id: DEMO_SUPPLIERS[1].id,
    supplier: DEMO_SUPPLIERS[1],
    correlation_id: corr2,
    status: 'received',
    order_date: '2026-01-08',
    total_amount: 3200,
    currency: 'CNY',
    created_at: '2026-01-08T10:30:00Z',
    items: [
      { id: 'pi3', material_id: DEMO_MATERIALS[2].id, material: DEMO_MATERIALS[2], quantity: 2000, unit_price: 1.6, amount: 3200 },
    ],
  },
]

export const DEMO_PRODUCTS = [
  { id: '20000000-0000-0000-0000-000000000001', code: 'PROD-001', name: '智能控制器 V3', spec: '标准版', unit: 'pcs', category: '成品' },
]

export const DEMO_PRODUCTION_ORDERS = [
  {
    id: 'pr100001-0000-0000-0000-000000000001',
    order_no: 'MO202601100001',
    product_id: DEMO_PRODUCTS[0].id,
    product: DEMO_PRODUCTS[0],
    correlation_id: corr1,
    status: 'in_progress',
    planned_qty: 50,
    completed_qty: 20,
    planned_start: '2026-01-10',
    planned_end: '2026-01-20',
    created_at: '2026-01-10T09:00:00Z',
  },
  {
    id: 'pr100001-0000-0000-0000-000000000002',
    order_no: 'MO202601120002',
    product_id: DEMO_PRODUCTS[0].id,
    product: DEMO_PRODUCTS[0],
    correlation_id: corr2,
    status: 'planned',
    planned_qty: 30,
    completed_qty: 0,
    planned_start: '2026-01-12',
    planned_end: '2026-01-25',
    created_at: '2026-01-12T14:00:00Z',
  },
]

export const DEMO_INSPECTIONS = [
  {
    id: 'q1000001-0000-0000-0000-000000000001',
    inspection_no: 'IQC202601090001',
    inspection_type: 'IQC',
    status: 'pending',
    correlation_id: corr2,
    material_id: DEMO_MATERIALS[2].id,
    lot_no: 'LOT001',
    created_at: '2026-01-09T11:00:00Z',
  },
  {
    id: 'q1000001-0000-0000-0000-000000000002',
    inspection_no: 'IQC202601060001',
    inspection_type: 'IQC',
    status: 'passed',
    correlation_id: corr1,
    material_id: DEMO_MATERIALS[0].id,
    lot_no: 'LOT001',
    created_at: '2026-01-06T16:00:00Z',
  },
]

export const DEMO_WAREHOUSES = [
  { id: '30000000-0000-0000-0000-000000000001', code: 'RAW', name: '原材料仓', type: 'raw' },
  { id: '30000000-0000-0000-0000-000000000002', code: 'WIP', name: '在制品仓', type: 'wip' },
  { id: '30000000-0000-0000-0000-000000000003', code: 'FG', name: '成品仓', type: 'finished' },
]

export const DEMO_INVENTORY = [
  { id: 'inv1', material_id: DEMO_MATERIALS[0].id, material: DEMO_MATERIALS[0], warehouse_id: DEMO_WAREHOUSES[0].id, warehouse: DEMO_WAREHOUSES[0], lot_no: 'LOT001', quantity: 100 },
  { id: 'inv2', material_id: DEMO_MATERIALS[1].id, material: DEMO_MATERIALS[1], warehouse_id: DEMO_WAREHOUSES[0].id, warehouse: DEMO_WAREHOUSES[0], lot_no: 'LOT001', quantity: 50 },
  { id: 'inv3', material_id: DEMO_MATERIALS[2].id, material: DEMO_MATERIALS[2], warehouse_id: DEMO_WAREHOUSES[0].id, warehouse: DEMO_WAREHOUSES[0], lot_no: 'LOT001', quantity: 8 },
  { id: 'inv4', material_id: DEMO_PRODUCTS[0].id, material: { ...DEMO_PRODUCTS[0], code: 'PROD-001', name: '智能控制器 V3', unit: 'pcs' }, warehouse_id: DEMO_WAREHOUSES[2].id, warehouse: DEMO_WAREHOUSES[2], lot_no: 'FG001', quantity: 20 },
]

export const DEMO_CUSTOMERS = [
  { id: '40000000-0000-0000-0000-000000000001', code: 'CUST001', name: '华东智能制造有限公司', contact_name: '王总', contact_phone: '13700001111' },
]

export const DEMO_SALES_ORDERS = [
  {
    id: 'so100001-0000-0000-0000-000000000001',
    order_no: 'SO202601010001',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    correlation_id: corr1,
    status: 'confirmed',
    total_amount: 9999,
    created_at: '2026-01-01T08:00:00Z',
  },
]

export const DEMO_SHIPMENTS = [
  {
    id: 'sh100001-0000-0000-0000-000000000001',
    shipment_no: 'SH202601150001',
    sales_order_id: DEMO_SALES_ORDERS[0].id,
    carrier: '顺丰速运',
    tracking_no: 'SF1234567890',
    status: 'shipped',
    correlation_id: corr1,
    created_at: '2026-01-15T09:00:00Z',
  },
]

export const DEMO_INVOICES = [
  {
    id: 'fi100001-0000-0000-0000-000000000001',
    invoice_no: 'INV202601160001',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    status: 'draft',
    total_amount: 9999,
    correlation_id: corr1,
    created_at: '2026-01-16T10:00:00Z',
  },
]

export function demoDashboardSummary() {
  const pending = DEMO_INSPECTIONS.filter((i) => i.status === 'pending').length
  const passed = DEMO_INSPECTIONS.filter((i) => i.status === 'passed').length
  const total = pending + passed
  return {
    purchase_orders: DEMO_PURCHASE_ORDERS.length,
    production_orders: DEMO_PRODUCTION_ORDERS.length,
    pending_inspections: pending,
    inventory_items: DEMO_INVENTORY.length,
    low_stock_items: DEMO_INVENTORY.filter((i) => i.quantity < 10).length,
    shipments_in_transit: DEMO_SHIPMENTS.filter((s) => s.status === 'shipped').length,
    unpaid_invoices: DEMO_INVOICES.filter((i) => i.status === 'draft' || i.status === 'sent').length,
    inspection_pass_rate: total > 0 ? (passed / total) * 100 : 0,
    recent_orders: DEMO_PURCHASE_ORDERS.map((o) => ({
      id: o.id,
      order_no: o.order_no,
      type: 'purchase',
      status: o.status,
      amount: o.total_amount,
      correlation_id: o.correlation_id,
      created_at: o.created_at,
    })),
    pipeline: [
      { key: 'purchase', label: '采购', count: DEMO_PURCHASE_ORDERS.filter((o) => o.status === 'approved').length, status: 'active' },
      { key: 'production', label: '生产', count: DEMO_PRODUCTION_ORDERS.filter((o) => o.status === 'in_progress').length, status: 'active' },
      { key: 'quality', label: '质检', count: pending, status: 'warning' },
      { key: 'warehouse', label: '仓储', count: DEMO_INVENTORY.length, status: 'active' },
      { key: 'logistics', label: '物流', count: 1, status: 'active' },
      { key: 'finance', label: '财务', count: 1, status: 'warning' },
    ],
  }
}

export function demoTraceGraph(correlationId: string) {
  return {
    correlation_id: correlationId,
    nodes: [
      { id: 'n1', type: 'purchase_order', label: 'PO202601010001', status: 'approved' },
      { id: 'n2', type: 'production_order', label: 'MO202601100001', status: 'in_progress' },
      { id: 'n3', type: 'inspection', label: 'IQC202601060001', status: 'passed' },
      { id: 'n4', type: 'shipment', label: 'SH202601150001', status: 'shipped' },
      { id: 'n5', type: 'invoice', label: 'INV202601160001', status: 'draft' },
    ],
    edges: [
      { from: 'n1', to: 'n2', relation: 'triggers' },
      { from: 'n1', to: 'n3', relation: 'inspects' },
      { from: 'n2', to: 'n4', relation: 'ships' },
      { from: 'n4', to: 'n5', relation: 'invoices' },
    ],
  }
}

function pageSlice<T>(items: T[], page = 1, pageSize = 20) {
  const start = (page - 1) * pageSize
  return { items: items.slice(start, start + pageSize), total: items.length, page, page_size: pageSize }
}

export function handleDemoGet(url: string, params?: Record<string, unknown>) {
  const path = url.replace(/^\//, '')
  const page = Number(params?.page ?? 1)
  const pageSize = Number(params?.page_size ?? 20)
  const status = params?.status as string | undefined

  switch (path) {
    case 'health':
      return { status: 'ok', version: '0.3.0-demo', database: 'demo' }
    case 'auth/me':
      return DEMO_USER
    case 'dashboard/summary':
      return demoDashboardSummary()
    case 'purchase/suppliers':
      return pageSlice(DEMO_SUPPLIERS, page, pageSize)
    case 'purchase/materials':
      return pageSlice(DEMO_MATERIALS, page, pageSize)
    case 'purchase/orders': {
      let list = [...DEMO_PURCHASE_ORDERS]
      if (status) list = list.filter((o) => o.status === status)
      return pageSlice(list, page, pageSize)
    }
    case 'production/products':
      return pageSlice(DEMO_PRODUCTS, page, pageSize)
    case 'production/orders': {
      let list = [...DEMO_PRODUCTION_ORDERS]
      if (status) list = list.filter((o) => o.status === status)
      return pageSlice(list, page, pageSize)
    }
    case 'quality/inspections': {
      let list = [...DEMO_INSPECTIONS]
      if (status) list = list.filter((i) => i.status === status)
      return pageSlice(list, page, pageSize)
    }
    case 'warehouse/warehouses':
      return pageSlice(DEMO_WAREHOUSES, page, pageSize)
    case 'warehouse/inventory':
      return pageSlice(DEMO_INVENTORY, page, pageSize)
    case 'logistics/customers':
      return pageSlice(DEMO_CUSTOMERS, page, pageSize)
    case 'logistics/sales-orders':
      return pageSlice(DEMO_SALES_ORDERS, page, pageSize)
    case 'logistics/shipments':
      return pageSlice(DEMO_SHIPMENTS, page, pageSize)
    case 'finance/invoices':
      return pageSlice(DEMO_INVOICES, page, pageSize)
    case 'traceability/graph':
      return demoTraceGraph(String(params?.correlation_id ?? corr1))
    default:
      if (path.match(/^purchase\/orders\/[^/]+$/)) {
        const id = path.split('/')[2]
        return DEMO_PURCHASE_ORDERS.find((o) => o.id === id) ?? DEMO_PURCHASE_ORDERS[0]
      }
      return null
  }
}
