export type DemoInspection = {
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
  source_type?: string
  source_id?: string
  measurements?: Record<string, unknown>
}

export const DEMO_USER = {
  id: '00000000-0000-0000-0000-000000000001',
  username: 'admin',
  display_name: '系统管理员',
  email: 'admin@manufacturing.local',
  roles: ['admin'],
}

export const DEMO_USERS = [
  {
    ...DEMO_USER,
    is_active: true,
    last_login_at: new Date().toISOString(),
  },
  {
    id: '00000000-0000-0000-0000-000000000002',
    username: 'qc',
    display_name: '质检员',
    email: 'qc@manufacturing.local',
    is_active: true,
    roles: ['quality_inspector'],
    last_login_at: '2026-01-15T08:30:00Z',
  },
]

export const DEMO_CORR1 = 'c1000001-0000-0000-0000-000000000001'
export const DEMO_CORR2 = 'c1000001-0000-0000-0000-000000000002'
export const DEMO_CORR3 = 'c1000001-0000-0000-0000-000000000003'
export const DEMO_CORR1A = 'c1000001-0000-0000-0000-000000000011'
export const DEMO_CORR1B = 'c1000001-0000-0000-0000-000000000012'
export const DEMO_CORR20 = 'c1000001-0000-0000-0000-000000000020'
export const DEMO_CORR_E2E = 'c1000001-0000-0000-0000-000000000099'

export const DEMO_PROJECT_IDS = {
  sh: 'a0000001-0000-0000-0000-000000000001',
  sz: 'a0000001-0000-0000-0000-000000000002',
  bj: 'a0000001-0000-0000-0000-000000000003',
} as const

export const DEMO_BATCH_IDS = {
  shMain: 'b0000001-0000-0000-0000-000000000001',
  shSplitA: 'b0000001-0000-0000-0000-000000000002',
  shSplitB: 'b0000001-0000-0000-0000-000000000003',
  sz: 'b0000001-0000-0000-0000-000000000004',
  bj: 'b0000001-0000-0000-0000-000000000005',
  merged: 'b0000001-0000-0000-0000-000000000006',
} as const

export const DEMO_SUPPLIERS = [
  {
    id: 'f1000001-0000-0000-0000-000000000001',
    code: 'SUP001',
    name: '华东精密零部件有限公司',
    contact_name: '张经理',
    contact_phone: '13800001111',
    status: 'active',
    rating: 4.5,
  },
  {
    id: 'f1000001-0000-0000-0000-000000000002',
    code: 'SUP002',
    name: '深圳电子科技供应站',
    contact_name: '李工',
    contact_phone: '13900002222',
    status: 'active',
    rating: 4.2,
  },
]

export const DEMO_MATERIALS = [
  {
    id: '10000000-0000-0000-0000-000000000001',
    code: 'MAT-001',
    name: '铝合金外壳',
    spec: '100x50x20mm',
    unit: 'pcs',
    category: '结构件',
  },
  {
    id: '10000000-0000-0000-0000-000000000002',
    code: 'MAT-002',
    name: '主控 PCB 板',
    spec: 'V2.1',
    unit: 'pcs',
    category: '电子件',
  },
  {
    id: '10000000-0000-0000-0000-000000000003',
    code: 'MAT-003',
    name: 'M3 不锈钢螺丝',
    spec: '8mm',
    unit: 'pcs',
    category: '标准件',
  },
]

export const DEMO_PRODUCTS = [
  {
    id: '20000000-0000-0000-0000-000000000001',
    code: 'PROD-001',
    name: '智能控制器 V3',
    spec: '标准版',
    unit: 'pcs',
    category: '成品',
  },
]

export const DEMO_BOMS = [
  {
    id: 'bom-v09',
    product_id: '20000000-0000-0000-0000-000000000001',
    version: 'V0.9',
    is_active: false,
    remark: '历史 BOM',
    items: [
      {
        material_id: '10000000-0000-0000-0000-000000000001',
        material: { name: '铝合金外壳', code: 'MAT-001' },
        quantity: 1,
      },
    ],
  },
  {
    id: 'bom-v10',
    product_id: '20000000-0000-0000-0000-000000000001',
    version: 'V1.0',
    is_active: true,
    items: [
      {
        material_id: '10000000-0000-0000-0000-000000000001',
        material: { name: '铝合金外壳', code: 'MAT-001' },
        quantity: 1,
      },
      {
        material_id: '10000000-0000-0000-0000-000000000002',
        material: { name: '主控 PCB 板', code: 'MAT-002' },
        quantity: 1,
      },
    ],
  },
]

export const DEMO_WAREHOUSES = [
  { id: '30000000-0000-0000-0000-000000000001', code: 'RAW', name: '原材料仓', type: 'raw' },
  { id: '30000000-0000-0000-0000-000000000002', code: 'WIP', name: '在制品仓', type: 'wip' },
  { id: '30000000-0000-0000-0000-000000000003', code: 'FG', name: '成品仓', type: 'finished' },
]

export const DEMO_INVENTORY = [
  {
    id: 'inv-001',
    material_id: DEMO_MATERIALS[0].id,
    material: { name: DEMO_MATERIALS[0].name },
    warehouse_id: DEMO_WAREHOUSES[0].id,
    warehouse: { name: DEMO_WAREHOUSES[0].name },
    lot_no: 'LOT001',
    quantity: 100,
  },
  {
    id: 'inv-002',
    material_id: DEMO_MATERIALS[1].id,
    material: { name: DEMO_MATERIALS[1].name },
    warehouse_id: DEMO_WAREHOUSES[0].id,
    warehouse: { name: DEMO_WAREHOUSES[0].name },
    lot_no: 'LOT001',
    quantity: 50,
  },
  {
    id: 'inv-003',
    material_id: DEMO_MATERIALS[2].id,
    material: { name: DEMO_MATERIALS[2].name },
    warehouse_id: DEMO_WAREHOUSES[0].id,
    warehouse: { name: DEMO_WAREHOUSES[0].name },
    lot_no: 'LOT001',
    quantity: 1000,
  },
]

export const DEMO_CUSTOMERS = [
  {
    id: '40000000-0000-0000-0000-000000000001',
    code: 'CUST001',
    name: '华东智能制造有限公司',
    contact_name: '王总',
    contact_phone: '13700001111',
    address: '上海市浦东新区',
  },
]

export const DEMO_PURCHASE_ORDERS = [
  {
    id: 'p1000001-0000-0000-0000-000000000001',
    order_no: 'PO202601010001',
    supplier_id: DEMO_SUPPLIERS[0].id,
    supplier: DEMO_SUPPLIERS[0],
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    correlation_id: DEMO_CORR1,
    status: 'received',
    order_date: '2026-01-01',
    total_amount: 2500,
    currency: 'CNY',
    created_at: '2026-01-01T08:00:00Z',
    items: [
      {
        id: 'pi1',
        material_id: DEMO_MATERIALS[0].id,
        material: DEMO_MATERIALS[0],
        quantity: 100,
        unit_price: 25,
        amount: 2500,
        lot_no: 'LOT-2026-0115-A',
      },
    ],
  },
  {
    id: 'p1000001-0000-0000-0000-000000000002',
    order_no: 'PO202601150002',
    supplier_id: DEMO_SUPPLIERS[1].id,
    supplier: DEMO_SUPPLIERS[1],
    project_id: DEMO_PROJECT_IDS.sz,
    batch_id: DEMO_BATCH_IDS.sz,
    correlation_id: DEMO_CORR2,
    status: 'approved',
    order_date: '2026-01-15',
    total_amount: 5000,
    currency: 'CNY',
    created_at: '2026-01-15T08:00:00Z',
    items: [
      {
        id: 'pi2',
        material_id: DEMO_MATERIALS[1].id,
        material: DEMO_MATERIALS[1],
        quantity: 100,
        unit_price: 50,
        amount: 5000,
        lot_no: 'LOT-2026-0120-B',
      },
    ],
  },
  {
    id: 'e0000001-0000-0000-0000-000000000001',
    order_no: 'PO-CHAIN-001',
    supplier_id: DEMO_SUPPLIERS[0].id,
    supplier: DEMO_SUPPLIERS[0],
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    correlation_id: DEMO_CORR1A,
    status: 'approved',
    order_date: '2026-01-16',
    total_amount: 5000,
    currency: 'CNY',
    remark: '全链路演示采购单',
    created_at: '2026-01-16T08:00:00Z',
    items: [
      {
        id: 'pi3',
        material_id: DEMO_MATERIALS[1].id,
        material: DEMO_MATERIALS[1],
        quantity: 20,
        unit_price: 250,
        amount: 5000,
        lot_no: 'LOT-2026-0115-A-1',
      },
    ],
  },

  {
    id: 'p1000001-0000-0000-0000-000000000003',
    order_no: 'PO202601200003',
    supplier_id: DEMO_SUPPLIERS[0].id,
    supplier: DEMO_SUPPLIERS[0],
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitB,
    correlation_id: DEMO_CORR1B,
    status: 'draft',
    order_date: '2026-01-20',
    total_amount: 800,
    currency: 'CNY',
    created_at: '2026-01-20T08:00:00Z',
    items: [
      {
        id: 'pi4',
        material_id: DEMO_MATERIALS[2].id,
        material: DEMO_MATERIALS[2],
        quantity: 500,
        unit_price: 1.6,
        amount: 800,
      },
    ],
  },
]

export const DEMO_PRODUCTION_ORDERS = [
  {
    id: 'pr100001-0000-0000-0000-000000000001',
    order_no: 'MO202601020001',
    product_id: DEMO_PRODUCTS[0].id,
    product: DEMO_PRODUCTS[0],
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    correlation_id: DEMO_CORR1,
    status: 'completed',
    planned_qty: 50,
    completed_qty: 50,
    planned_start: '2026-01-02',
    planned_end: '2026-01-10',
    created_at: '2026-01-02T08:00:00Z',
  },
  {
    id: 'pr100001-0000-0000-0000-000000000002',
    order_no: 'MO202601160002',
    product_id: DEMO_PRODUCTS[0].id,
    product: DEMO_PRODUCTS[0],
    project_id: DEMO_PROJECT_IDS.sz,
    batch_id: DEMO_BATCH_IDS.sz,
    correlation_id: DEMO_CORR2,
    status: 'in_progress',
    planned_qty: 100,
    completed_qty: 60,
    planned_start: '2026-01-16',
    created_at: '2026-01-16T08:00:00Z',
  },
  {
    id: 'e0000001-0000-0000-0000-000000000002',
    order_no: 'MO-CHAIN-001',
    product_id: DEMO_PRODUCTS[0].id,
    product: DEMO_PRODUCTS[0],
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    correlation_id: DEMO_CORR1A,
    status: 'in_progress',
    planned_qty: 20,
    completed_qty: 12,
    remark: '全链路演示工单',
    planned_start: '2026-01-17',
    created_at: '2026-01-17T08:00:00Z',
  },
]

export const DEMO_INSPECTIONS: DemoInspection[] = [
  {
    id: 'q1000001-0000-0000-0000-000000000001',
    inspection_no: 'IQC202601010001',
    inspection_type: 'IQC',
    result: 'passed',
    correlation_id: DEMO_CORR1,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    material_id: DEMO_MATERIALS[0].id,
    lot_no: 'LOT-2026-0115-A',
    defect_count: 0,
    inspection_date: '2026-01-01',
    created_at: '2026-01-01T10:00:00Z',
  },
  {
    id: 'q1000001-0000-0000-0000-000000000002',
    inspection_no: 'FQC202601180002',
    inspection_type: 'FQC',
    result: 'pending',
    correlation_id: DEMO_CORR1B,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitB,
    material_id: DEMO_PRODUCTS[0].id,
    lot_no: 'LOT-2026-0115-A-2',
    created_at: '2026-01-18T09:00:00Z',
  },
]

export const DEMO_SALES_ORDERS = [
  {
    id: 'so-001',
    order_no: 'SO202601010001',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    correlation_id: DEMO_CORR1A,
    status: 'confirmed',
    total_amount: 9999,
    created_at: '2026-01-01T08:00:00Z',
  },

]

export const DEMO_SHIPMENTS = [
  {
    id: 'sh-001',
    shipment_no: 'SH202601200001',
    sales_order_id: 'so-001',
    correlation_id: DEMO_CORR1A,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    carrier: '顺丰速运',
    tracking_no: 'SF1234567890',
    status: 'shipped',
    created_at: '2026-01-20T08:00:00Z',
    tracks: [{ status: 'shipped', location: '上海转运中心', tracked_at: '2026-01-20T10:00:00Z' }],
  },
  {
    id: 'sh-002',
    shipment_no: 'SH202601150002',
    correlation_id: DEMO_CORR2,
    project_id: DEMO_PROJECT_IDS.sz,
    batch_id: DEMO_BATCH_IDS.sz,
    carrier: '德邦物流',
    tracking_no: 'DB9876543210',
    status: 'created',
    created_at: '2026-01-15T14:00:00Z',
    tracks: [],
  },
]

export const DEMO_INVOICES = [
  {
    id: 'fi-001',
    invoice_no: 'INV202601010001',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    correlation_id: DEMO_CORR1,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    status: 'paid',
    total_amount: 50000,
    remark: '项目验收后整体开票金额（含多批次汇总）',
    created_at: '2026-01-10T08:00:00Z',
  },
  {
    id: 'fi-002',
    invoice_no: 'INV202601200002',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    correlation_id: DEMO_CORR1A,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    status: 'sent',
    total_amount: 9999,
    created_at: '2026-01-20T08:00:00Z',
  },
  {
    id: 'fi-003',
    invoice_no: 'INV202601150001',
    customer_id: DEMO_CUSTOMERS[0].id,
    customer: DEMO_CUSTOMERS[0],
    correlation_id: DEMO_CORR2,
    project_id: DEMO_PROJECT_IDS.sz,
    batch_id: DEMO_BATCH_IDS.sz,
    status: 'sent',
    total_amount: 5000,
    remark: '深圳项目 PCB 板采购开票',
    created_at: '2026-01-15T08:00:00Z',
  },
]

export const DEMO_CONTRACTS = [
  {
    id: 'ct-001',
    contract_no: 'PC202601010001',
    title: '采购合同 - PO202601010001',
    contract_type: 'purchase',
    stage: 'procurement',
    reference_type: 'purchase_order',
    reference_id: 'p1000001-0000-0000-0000-000000000001',
    party_type: 'supplier',
    party_id: DEMO_SUPPLIERS[0].id,
    party_name: DEMO_SUPPLIERS[0].name,
    material_id: DEMO_MATERIALS[0].id,
    material_name: DEMO_MATERIALS[0].name,
    correlation_id: DEMO_CORR1,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    total_amount: 2500,
    currency: 'CNY',
    status: 'signed',
    created_at: '2026-01-02T08:00:00Z',
  },
  {
    id: 'ct-002',
    contract_no: 'PC202601150002',
    title: '采购合同 - PO202601150002',
    contract_type: 'purchase',
    stage: 'procurement',
    reference_type: 'purchase_order',
    reference_id: 'p1000001-0000-0000-0000-000000000002',
    party_type: 'supplier',
    party_id: DEMO_SUPPLIERS[1].id,
    party_name: DEMO_SUPPLIERS[1].name,
    material_id: DEMO_MATERIALS[1].id,
    material_name: DEMO_MATERIALS[1].name,
    correlation_id: DEMO_CORR2,
    project_id: DEMO_PROJECT_IDS.sz,
    batch_id: DEMO_BATCH_IDS.sz,
    total_amount: 5000,
    currency: 'CNY',
    status: 'pending',
    created_at: '2026-01-16T08:00:00Z',
  },
  {
    id: 'ct-003',
    contract_no: 'SC202601010001',
    title: '销售合同 - SO202601010001',
    contract_type: 'sales',
    stage: 'shipping',
    reference_type: 'sales_order',
    reference_id: 'so-001',
    party_type: 'customer',
    party_id: DEMO_CUSTOMERS[0].id,
    party_name: DEMO_CUSTOMERS[0].name,
    correlation_id: DEMO_CORR1A,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shSplitA,
    total_amount: 9999,
    currency: 'CNY',
    status: 'executing',
    created_at: '2026-01-02T10:00:00Z',
  },
  {
    id: 'ct-004',
    contract_no: 'FC202601100001',
    title: '财务合同 - INV202601010001',
    contract_type: 'finance',
    stage: 'procurement',
    reference_type: 'invoice',
    reference_id: 'fi-001',
    party_type: 'customer',
    party_id: DEMO_CUSTOMERS[0].id,
    party_name: DEMO_CUSTOMERS[0].name,
    correlation_id: DEMO_CORR1,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    total_amount: 50000,
    currency: 'CNY',
    status: 'completed',
    created_at: '2026-01-10T09:00:00Z',
  },
  {
    id: 'ct-005',
    contract_no: 'AC202601250001',
    title: '验收合同 - ACC-2026-001',
    contract_type: 'acceptance',
    stage: 'acceptance',
    reference_type: 'field_document',
    reference_id: 'acc-001',
    party_type: 'customer',
    party_name: DEMO_CUSTOMERS[0].name,
    material_name: '精密伺服电机组件',
    correlation_id: DEMO_CORR1,
    project_id: DEMO_PROJECT_IDS.sh,
    batch_id: DEMO_BATCH_IDS.shMain,
    total_amount: 0,
    currency: 'CNY',
    status: 'draft',
    created_at: '2026-01-25T08:00:00Z',
  },
]

export const DEMO_TEMPLATES = [
  {
    id: 'qt-001',
    template_code: 'IQC-DEFAULT',
    template_name: '来料检验标准模板',
    template_type: 'IQC',
    is_default: true,
    schema_definition: {
      fields: [
        { key: 'dimension', type: 'number', label: '关键尺寸(mm)', required: true, min: 9.8, max: 10.2 },
        { key: 'appearance', type: 'text', label: '外观', required: false },
      ],
    },
  },
]

export const DEMO_CUSTOM_TEMPLATES = [
  {
    id: 'ct-001',
    template_code: 'QR-DEFAULT',
    template_name: '标准质检报告',
    entity_type: 'quality_report',
    template_type: 'html',
    is_default: true,
    version: 1,
    content: '<html><body><h1>{{InspectionNo}}</h1></body></html>',
  },
  {
    id: 'ct-e2e',
    template_code: 'RPT-QC-DEMO',
    template_name: 'E2E 质检报告模板',
    entity_type: 'quality_report',
    template_type: 'html',
    is_default: false,
    version: 1,
    content: '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{InspectionNo}}</title></head><body><h1>{{InspectionNo}}</h1></body></html>',
  },
]

export const DEMO_PROJECTS = [
  {
    id: DEMO_PROJECT_IDS.sh,
    code: 'PROJ-2026-001',
    name: '上海智慧工厂一期',
    customer: '华东智造集团',
    flow_line_id: 'standard',
    status: 'delivering',
    current_stage: 'installation',
    root_correlation_id: DEMO_CORR1,
    remark: '标准九步全链路，含批次拆分场景',
    created_at: '2026-01-01T00:00:00Z',
  },
  {
    id: DEMO_PROJECT_IDS.sz,
    code: 'PROJ-2026-002',
    name: '深圳研发中心扩容',
    customer: '深圳电子科技',
    flow_line_id: 'direct-ship',
    status: 'executing',
    current_stage: 'shipping',
    root_correlation_id: DEMO_CORR2,
    created_at: '2026-01-05T00:00:00Z',
  },
  {
    id: DEMO_PROJECT_IDS.bj,
    code: 'PROJ-2026-003',
    name: '北京产线升级改造',
    customer: '北方装备股份',
    flow_line_id: 'service-only',
    status: 'executing',
    current_stage: 'acceptance',
    root_correlation_id: DEMO_CORR3,
    created_at: '2026-01-08T00:00:00Z',
  },
]

export const DEMO_BATCHES = [
  {
    id: DEMO_BATCH_IDS.shMain,
    lot_no: 'LOT-2026-0115-A',
    project_id: DEMO_PROJECT_IDS.sh,
    project_name: '上海智慧工厂一期',
    material_id: DEMO_PRODUCTS[0].id,
    material_name: '智能控制器 V3',
    quantity: 50,
    unit: 'pcs',
    flow_line_id: 'standard',
    lifecycle: 'split',
    current_stage: 'installation',
    correlation_id: DEMO_CORR1,
  },
  {
    id: DEMO_BATCH_IDS.shSplitA,
    lot_no: 'LOT-2026-0115-A-1',
    project_id: DEMO_PROJECT_IDS.sh,
    project_name: '上海智慧工厂一期',
    material_id: DEMO_PRODUCTS[0].id,
    material_name: '智能控制器 V3',
    quantity: 20,
    unit: 'pcs',
    flow_line_id: 'standard',
    lifecycle: 'active',
    current_stage: 'shipping',
    correlation_id: DEMO_CORR1A,
    parent_batch_id: DEMO_BATCH_IDS.shMain,
  },
  {
    id: DEMO_BATCH_IDS.shSplitB,
    lot_no: 'LOT-2026-0115-A-2',
    project_id: DEMO_PROJECT_IDS.sh,
    project_name: '上海智慧工厂一期',
    material_id: DEMO_PRODUCTS[0].id,
    material_name: '智能控制器 V3',
    quantity: 30,
    unit: 'pcs',
    flow_line_id: 'standard',
    lifecycle: 'active',
    current_stage: 'quality',
    correlation_id: DEMO_CORR1B,
    parent_batch_id: DEMO_BATCH_IDS.shMain,
  },
  {
    id: DEMO_BATCH_IDS.sz,
    lot_no: 'LOT-2026-0120-B',
    project_id: DEMO_PROJECT_IDS.sz,
    project_name: '深圳研发中心扩容',
    material_id: DEMO_MATERIALS[1].id,
    material_name: '主控 PCB 板',
    quantity: 100,
    unit: 'pcs',
    flow_line_id: 'direct-ship',
    lifecycle: 'merged',
    current_stage: 'shipping',
    correlation_id: DEMO_CORR2,
  },
  {
    id: DEMO_BATCH_IDS.bj,
    lot_no: 'LOT-EXISTING-C',
    project_id: DEMO_PROJECT_IDS.bj,
    project_name: '北京产线升级改造',
    material_name: '产线控制系统（既有）',
    quantity: 1,
    unit: 'set',
    flow_line_id: 'service-only',
    lifecycle: 'active',
    current_stage: 'acceptance',
    correlation_id: DEMO_CORR3,
  },
  {
    id: DEMO_BATCH_IDS.merged,
    lot_no: 'LOT-MERGE-SH-SZ-01',
    project_id: DEMO_PROJECT_IDS.sh,
    project_name: '上海智慧工厂一期',
    material_id: DEMO_MATERIALS[1].id,
    material_name: '主控 PCB 板（合并批次）',
    quantity: 80,
    unit: 'pcs',
    flow_line_id: 'direct-ship',
    lifecycle: 'active',
    current_stage: 'outbound',
    correlation_id: DEMO_CORR20,
    merged_from: [DEMO_BATCH_IDS.sz],
    remark: '深圳批次 80pcs 合并至上海项目现场备货',
  },
]

export const DEMO_LINEAGE_EVENTS = [
  {
    id: 'lin-001',
    event_type: 'split',
    source_batch_ids: [DEMO_BATCH_IDS.shMain],
    target_batch_id: DEMO_BATCH_IDS.shSplitA,
    project_id: DEMO_PROJECT_IDS.sh,
    quantity: 50,
    remark: '拆分为现场 A 区 20 台 + B 区 30 台',
    created_at: '2026-01-15T10:00:00Z',
  },
  {
    id: 'lin-002',
    event_type: 'merge',
    source_batch_ids: [DEMO_BATCH_IDS.sz],
    target_batch_id: DEMO_BATCH_IDS.merged,
    project_id: DEMO_PROJECT_IDS.sh,
    quantity: 80,
    remark: '深圳 PCB 批次合并至上海项目',
    created_at: '2026-01-17T14:00:00Z',
  },
]
