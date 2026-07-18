/**
 * 各工序实体能力矩阵 — 与后端 capability.Registry 对齐
 * 数据量增减不影响主线逻辑：CRUD/审批/模板/I/O 能力由工序定义，不由记录数决定
 */

import type { ProcessStageKey } from './processFlow'

export interface EntityCapability {
  key: string
  stage: ProcessStageKey | string
  label: string
  route: string
  create?: boolean
  read?: boolean
  update?: boolean
  delete?: boolean
  correct?: boolean
  approve?: boolean
  report_template?: boolean
  import?: boolean
  export?: boolean
  data_io_key?: string
  template_types?: string[]
  approve_actions?: string[]
}

/** 现场模块 key → 能力 key 映射 */
export const FIELD_CAPABILITY_KEYS: Record<string, string> = {
  'delivery-receipts': 'delivery_receipts',
  installations: 'installations',
  acceptances: 'acceptances',
  assets: 'assets',
}

export const ENTITY_CAPABILITIES: EntityCapability[] = [
  { key: 'suppliers', stage: 'procurement', label: '供应商', route: 'purchase-suppliers', create: true, read: true, update: true, delete: true, import: true, export: true, data_io_key: 'suppliers' },
  { key: 'materials', stage: 'procurement', label: '物料主数据', route: 'purchase-materials', create: true, read: true, update: true, delete: true, import: true, export: true, data_io_key: 'materials' },
  { key: 'purchase_orders', stage: 'procurement', label: '采购订单', route: 'purchase-orders', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, report_template: true, data_io_key: 'purchase_orders', template_types: ['purchase_order'], approve_actions: ['submit', 'approve', 'reject', 'ship', 'receive', 'close', 'cancel'] },
  { key: 'production_orders', stage: 'production', label: '生产工单', route: 'production-orders', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, data_io_key: 'production_orders', approve_actions: ['release', 'start', 'pause', 'inspect', 'complete', 'close'] },
  { key: 'boms', stage: 'production', label: '物料清单', route: 'production-boms', create: true, read: true, update: true, delete: true, import: true, export: true, data_io_key: 'boms' },
  { key: 'bom_studio', stage: 'production', label: 'BOM Studio', route: 'production-bom-studio', create: true, read: true, update: true },
  { key: 'products', stage: 'production', label: '产品主数据', route: 'production-products', create: true, read: true, update: true, delete: true },
  { key: 'quality_inspections', stage: 'quality_incoming', label: '质量检验', route: 'quality-inspections', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, report_template: true, data_io_key: 'quality_inspections', template_types: ['quality_report'], approve_actions: ['submit'] },
  { key: 'quality_templates', stage: 'quality_final', label: '检验模板', route: 'quality-templates', create: true, read: true, update: true, delete: true },
  { key: 'outbound_orders', stage: 'outbound', label: '出库备运', route: 'warehouse-outbound', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, data_io_key: 'outbound_orders', approve_actions: ['confirm'] },
  { key: 'inventory', stage: 'outbound', label: '仓储库存', route: 'warehouse-inventory', read: true, export: true, data_io_key: 'inventory' },
  { key: 'shipments', stage: 'shipping', label: '物流发货', route: 'shipments', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, report_template: true, data_io_key: 'shipments', template_types: ['shipment'], approve_actions: ['shipped', 'in_transit', 'delivered', 'exception'] },
  { key: 'customers', stage: 'shipping', label: '客户档案', route: 'logistics-customers', create: true, read: true, update: true, delete: true, export: true, data_io_key: 'customers' },
  { key: 'sales_orders', stage: 'shipping', label: '销售订单', route: 'sales-orders', create: true, read: true, update: true, delete: true, approve: true, export: true, data_io_key: 'sales_orders', approve_actions: ['confirm', 'ship', 'close', 'cancel'] },
  { key: 'delivery_receipts', stage: 'delivery-receipt', label: '签收入库', route: 'delivery-receipts', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_delivery_receipts', approve_actions: ['confirm'] },
  { key: 'installations', stage: 'installation', label: '安装调试', route: 'installations', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_installations', approve_actions: ['confirm'] },
  { key: 'acceptances', stage: 'acceptance', label: '验收上线', route: 'acceptances', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, report_template: true, data_io_key: 'field_acceptances', template_types: ['acceptance_report'], approve_actions: ['confirm'] },
  { key: 'assets', stage: 'assets', label: '资产管理', route: 'assets', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_assets', approve_actions: ['confirm'] },
  // 项目管理（顶级导航，不在协同支撑分组中重复显示）
  { key: 'projects', stage: '__top_level', label: '项目管理', route: 'projects', create: true, read: true, update: true, delete: true, export: true, data_io_key: 'projects' },
  // 协同支撑模块（不属于九步工序）
  { key: 'contracts', stage: 'support', label: '合同管理', route: 'contracts', create: true, read: true, update: true, delete: true, approve: true, export: true, report_template: true, data_io_key: 'contracts', template_types: ['contract', 'contract_purchase', 'contract_sales'], approve_actions: ['submit', 'sign', 'execute', 'complete', 'terminate'] },
  { key: 'contract_templates', stage: 'support', label: '合同模板', route: 'contract-template-list', create: true, read: true, update: true, delete: true, approve: true },
  { key: 'invoices', stage: 'support', label: '发票管理', route: 'finance-invoices', create: true, read: true, update: true, delete: true, approve: true, export: true, data_io_key: 'invoices', approve_actions: ['send', 'pay'] },
  { key: 'invoice_templates', stage: 'support', label: '发票模板', route: 'finance-invoice-templates', create: true, read: true, update: true, delete: true },
  { key: 'invoice_design', stage: 'support', label: '发票设计', route: 'finance-invoice-design', create: true, read: true, update: true },
  { key: 'payments', stage: 'support', label: '收付款', route: 'finance-payments', read: true, export: true, data_io_key: 'payments' },
  { key: 'custom_templates', stage: 'support', label: '报告模板', route: 'custom-templates', create: true, read: true, update: true, delete: true },
  { key: 'report_seals', stage: 'support', label: '签章管理', route: 'signature-manage', create: true, read: true, update: true, delete: true },
  { key: 'template_data_sources', stage: 'support', label: '模板数据源', route: 'template-data-sources', create: true, read: true, update: true, delete: true },
  { key: 'template_samples', stage: 'support', label: '模板样例', route: 'template-samples', create: true, read: true, update: true },
  { key: 'visual_editor', stage: 'support', label: '可视化编辑器', route: 'visual-editor', create: true, read: true, update: true },
  { key: 'trace', stage: 'support', label: '全链路追溯', route: 'trace-graph', read: true },
  { key: 'field_dashboard', stage: 'support', label: '现场交付', route: 'field-dashboard', read: true },
  { key: 'finance_dashboard', stage: 'support', label: '财务驾驶舱', route: 'finance-dashboard', read: true },
  { key: 'cash_receipts', stage: 'support', label: '收付款管理', route: 'cash-receipts', read: true, create: true, update: true, approve: true, export: true, data_io_key: 'cash_receipts' },
  { key: 'customs_payments', stage: 'support', label: '海关付款', route: 'customs-payments', read: true, create: true, update: true, export: true },
  { key: 'goods_settlement', stage: 'support', label: '货物结算', route: 'goods-settlement', read: true, create: true, update: true },
  { key: 'project_settlement', stage: 'support', label: '项目结算', route: 'project-settlement', read: true, create: true, update: true },
  { key: 'purchase_invoices', stage: 'support', label: '采购进项发票', route: 'purchase-invoices', read: true, create: true, update: true },
  { key: 'signature_manage', stage: 'support', label: '签章管理', route: 'signature-manage', read: true, create: true, update: true, delete: true },
]

const CAP_MAP = Object.fromEntries(ENTITY_CAPABILITIES.map((c) => [c.key, c]))

export function getEntityCapability(key: string): EntityCapability | undefined {
  return CAP_MAP[key] ?? ENTITY_CAPABILITIES.find((c) => c.data_io_key === key)
}

export function getFieldModuleCapability(moduleKey: string): EntityCapability | undefined {
  const capKey = FIELD_CAPABILITY_KEYS[moduleKey]
  return capKey ? CAP_MAP[capKey] : undefined
}

export function getStageCapabilities(stage: ProcessStageKey): EntityCapability[] {
  return ENTITY_CAPABILITIES.filter((c) => c.stage === stage)
}

/** 能力标签（用于 UI 展示） */
export function capabilityTags(cap: EntityCapability): string[] {
  const tags: string[] = []
  if (cap.create) tags.push('新建')
  if (cap.read) tags.push('查询')
  if (cap.update) tags.push('编辑')
  if (cap.delete) tags.push('删除')
  if (cap.correct) tags.push('修正')
  if (cap.approve) tags.push('审批')
  if (cap.report_template) tags.push('报告模板')
  if (cap.import) tags.push('导入')
  if (cap.export) tags.push('导出')
  return tags
}
