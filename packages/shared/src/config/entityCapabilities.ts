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
  { key: 'quality_inspections', stage: 'quality', label: '质量检验', route: 'quality-inspections', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, report_template: true, data_io_key: 'quality_inspections', template_types: ['quality_report'], approve_actions: ['submit'] },
  { key: 'quality_templates', stage: 'quality', label: '检验模板', route: 'quality-templates', create: true, read: true, update: true, delete: true },
  { key: 'report_templates', stage: 'quality', label: '报告模板', route: 'custom-templates', create: true, read: true, update: true, delete: true },
  { key: 'outbound_orders', stage: 'outbound', label: '出库备运', route: 'warehouse-outbound', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, data_io_key: 'outbound_orders', approve_actions: ['confirm'] },
  { key: 'inventory', stage: 'outbound', label: '仓储库存', route: 'warehouse-inventory', read: true, export: true, data_io_key: 'inventory' },
  { key: 'shipments', stage: 'shipping', label: '物流发货', route: 'shipments', create: true, read: true, update: true, delete: true, correct: true, approve: true, export: true, report_template: true, data_io_key: 'shipments', template_types: ['shipment'], approve_actions: ['shipped', 'in_transit', 'delivered', 'exception'] },
  { key: 'customers', stage: 'shipping', label: '客户档案', route: 'logistics-customers', create: true, read: true, update: true, delete: true },
  { key: 'sales_orders', stage: 'shipping', label: '销售订单', route: 'sales-orders', create: true, read: true, update: true, delete: true, approve: true, approve_actions: ['confirm', 'ship', 'close', 'cancel'] },
  { key: 'delivery_receipts', stage: 'delivery-receipt', label: '签收入库', route: 'delivery-receipts', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_delivery_receipts', approve_actions: ['confirm'] },
  { key: 'installations', stage: 'installation', label: '安装调试', route: 'installations', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_installations', approve_actions: ['confirm'] },
  { key: 'acceptances', stage: 'acceptance', label: '验收上线', route: 'acceptances', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, report_template: true, data_io_key: 'field_acceptances', template_types: ['acceptance_report'], approve_actions: ['confirm'] },
  { key: 'assets', stage: 'assets', label: '资产管理', route: 'assets', create: true, read: true, update: true, delete: true, correct: true, approve: true, import: true, export: true, data_io_key: 'field_assets', approve_actions: ['confirm'] },
  { key: 'projects', stage: 'procurement', label: '项目管理', route: 'projects', create: true, read: true, update: true, export: true, data_io_key: 'projects' },
  { key: 'invoices', stage: 'procurement', label: '财务发票', route: 'finance-invoices', create: true, read: true, update: true, delete: true, approve: true, export: true, data_io_key: 'invoices', approve_actions: ['send', 'pay'] },
  { key: 'contracts', stage: 'procurement', label: '合同管理', route: 'contracts', create: true, read: true, update: true, delete: true, approve: true, export: true, data_io_key: 'contracts', approve_actions: ['submit', 'sign', 'execute', 'complete', 'terminate'] },
  { key: 'payments', stage: 'procurement', label: '收款记录', route: 'finance-payments', read: true, export: true, data_io_key: 'payments' },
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
