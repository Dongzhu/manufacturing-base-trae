import { ORDER_STATUS } from '@/api/purchase'
import { SHIPMENT_STATUS } from '@/api/logistics'
import { PRODUCTION_STATUS } from '@/api/production'
import { INVOICE_STATUS } from '@/api/finance'
import { FIELD_STATUS } from '@/api/field'
import { OUTBOUND_STATUS } from '@/api/warehouse'
import { INSPECTION_RESULT } from '@/api/quality'
import { STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'
import { TRACE_EVENT_LABELS } from '@/config/traceEvents'

/** 实体类型 → 中文名称 */
export const ENTITY_TYPE_LABELS: Record<string, string> = {
  purchase_order: '采购订单',
  production_order: '生产工单',
  quality_inspection: '质量检验',
  inspection: '质量检验',
  shipment: '物流发货',
  invoice: '财务发票',
  contract: '合同',
  delivery_receipt: '签收入库',
  installation: '安装调试',
  acceptance: '验收上线',
  asset: '资产管理',
  outbound_order: '出库单',
  correlation: '链路起点',
  info: '提示',
  quality_report: '质检报告',
  acceptance_report: '验收报告',
  inventory: '库存流水',
  payment: '收款记录',
  workflow: '业务流程',
  sales_order: '销售订单',
  goods_batch: '货物批次',
  project: '项目',
}

/** 追溯事件类型 → 中文描述 */
export const EVENT_TYPE_LABELS: Record<string, string> = {
  'purchase.created': '采购单已创建',
  'purchase.submit': '采购单已提交',
  'purchase.approve': '采购单已审批',
  'purchase.reject': '采购单已驳回',
  'purchase.ship': '采购单已发货',
  'purchase.receive': '采购单已收货',
  'purchase.close': '采购单已关闭',
  'purchase.cancel': '采购单已取消',
  'production.created': '生产工单已创建',
  'production.release': '生产工单已下达',
  'production.start': '生产已开工',
  'production.complete': '生产已完工',
  'quality.created': '检验单已创建',
  'quality.submit': '检验结果已提交',
  'shipment.created': '发货单已创建',
  'shipment.shipped': '已发货',
  'shipment.in_transit': '运输中',
  'shipment.delivered': '已签收',
  'invoice.created': '发票已创建',
  'invoice.sent': '发票已发送',
  'invoice.paid': '发票已付款',
  split: '批次拆分',
  merge: '批次合并',
}

const ACTION_LABELS: Record<string, string> = {
  created: '已创建',
  submit: '已提交',
  approve: '已审批',
  reject: '已驳回',
  ship: '已发货',
  receive: '已收货',
  close: '已关闭',
  cancel: '已取消',
  release: '已下达',
  start: '已开工',
  complete: '已完工',
  sent: '已发送',
  paid: '已付款',
  pick: '已拣货',
  pack: '已打包',
  in_transit: '运输中',
  deliver: '已送达',
  exception: '异常',
}

const MODULE_LABELS: Record<string, string> = {
  purchase: '采购单',
  production: '生产工单',
  quality: '检验单',
  shipment: '发货单',
  invoice: '发票',
  outbound: '出库单',
}

/** 合并各模块状态为统一查找表 */
const STATUS_LABELS: Record<string, string> = {
  ...Object.fromEntries(Object.entries(ORDER_STATUS).map(([k, v]) => [k, v.label])),
  ...SHIPMENT_STATUS,
  ...Object.fromEntries(Object.entries(PRODUCTION_STATUS).map(([k, v]) => [k, v.label])),
  ...Object.fromEntries(Object.entries(INVOICE_STATUS).map(([k, v]) => [k, v.label])),
  ...FIELD_STATUS,
  ...OUTBOUND_STATUS,
  ...Object.fromEntries(Object.entries(INSPECTION_RESULT).map(([k, v]) => [k, v.label])),
  pass: '合格',
  fail: '不合格',
  pending: '待检',
  active: '活跃',
  inactive: '停用',
  planning: '规划中',
  executing: '执行中',
  delivering: '交付中',
  completed: '已完成',
  sent: '已发送',
  overdue: '逾期',
  paid: '已付款',
}

export function formatEntityType(type: string): string {
  if (!type) return '—'
  return ENTITY_TYPE_LABELS[type] ?? type
}

export function formatEventType(eventType: string): string {
  if (!eventType) return '—'
  if (EVENT_TYPE_LABELS[eventType]) return EVENT_TYPE_LABELS[eventType]
  const dot = eventType.indexOf('.')
  if (dot > 0) {
    const mod = eventType.slice(0, dot)
    const action = eventType.slice(dot + 1)
    const modLabel = MODULE_LABELS[mod]
    const actionLabel = ACTION_LABELS[action]
    if (modLabel && actionLabel) return `${modLabel}${actionLabel}`
  }
  if (TRACE_EVENT_LABELS[eventType]) return TRACE_EVENT_LABELS[eventType]
  // 后端追溯事件（PURCHASE_ORDER_shipped 等）— 完整解析见 traceEvents.formatTraceEventLabel
  if (eventType.includes('_')) {
    const parts = eventType.split('_')
    const action = parts[parts.length - 1]
    const actionLabel = ACTION_LABELS[action] ?? STATUS_LABELS[action]
    if (actionLabel && eventType.startsWith('PURCHASE_ORDER_')) return `采购单${actionLabel}`
    if (actionLabel && eventType.startsWith('PRODUCTION_ORDER_')) return `生产工单${actionLabel}`
    if (actionLabel && eventType.startsWith('SHIPMENT_')) return `发货单${actionLabel}`
    if (actionLabel && eventType.startsWith('QUALITY_INSPECTION_')) return `质量检验${actionLabel}`
    if (eventType.startsWith('INVENTORY_')) return `库存${ACTION_LABELS[parts[1]] ?? parts[1]}`
    if (eventType.startsWith('WORKFLOW_')) return `流程：${parts.slice(1).join('')}`
  }
  return ACTION_LABELS[eventType] ?? eventType
}

export function formatStatus(status: string): string {
  if (!status) return '—'
  return STATUS_LABELS[status] ?? status
}

export function formatStageKey(stage: string): string {
  return STAGE_MAP[stage as ProcessStageKey]?.label ?? stage
}

/** 追溯节点标题：保留单号，状态转为中文 */
export function formatTraceNodeLabel(label: string): string {
  if (!label) return '—'
  if (label === 'TraceID' || label === '链路起点') return '链路起点'
  if (label === '暂无关联节点') return label
  const paren = label.match(/^(.+?)\s*\(([^)]+)\)$/)
  if (paren) {
    const docNo = paren[1].trim()
    const status = formatStatus(paren[2].trim())
    return `${docNo} · ${status}`
  }
  if (TRACE_EVENT_LABELS[label]) return TRACE_EVENT_LABELS[label]
  return formatEventType(label)
}

export function formatTraceNodeType(type: string): string {
  return formatEntityType(type)
}

/** 检验类型（IQC/IPQC 等）→ 中文 */
export const INSPECTION_TYPE_LABELS: Record<string, string> = {
  IQC: '来料检验',
  IPQC: '过程检验',
  FQC: '成品检验',
  OQC: '出货检验',
}

export function formatInspectionType(type: string): string {
  if (!type) return '—'
  return INSPECTION_TYPE_LABELS[type] ?? type
}

export const INSPECTION_TYPE_OPTIONS = Object.entries(INSPECTION_TYPE_LABELS).map(([value, label]) => ({
  value,
  label,
}))

/** 文件/报告格式 → 中文（展示用） */
export const FILE_FORMAT_LABELS: Record<string, string> = {
  json: '结构化数据',
  csv: '表格数据',
  xlsx: '电子表格工作簿',
  txt: '纯文本',
  pdf: '版式文档',
  doc: '文字文档',
  docx: '文字文档',
  html: '网页报告',
  png: '图片',
  jpg: '图片',
  jpeg: '图片',
}

export function formatFileFormat(format: string): string {
  if (!format) return '—'
  return FILE_FORMAT_LABELS[format.toLowerCase()] ?? format
}

/** 计量单位 → 中文 */
export const UNIT_LABELS: Record<string, string> = {
  pcs: '件',
  pc: '件',
  kg: '千克',
  g: '克',
  m: '米',
  mm: '毫米',
  cm: '厘米',
  L: '升',
  ml: '毫升',
  set: '套',
  box: '箱',
}

export function formatUnit(unit: string): string {
  if (!unit) return '—'
  return UNIT_LABELS[unit] ?? unit
}

/** 库存流水类型 → 中文 */
export const TRANSACTION_TYPE_LABELS: Record<string, string> = {
  receipt: '入库',
  issue: '出库',
}

export function formatTransactionType(type: string): string {
  if (!type) return '—'
  return TRANSACTION_TYPE_LABELS[type] ?? type
}

/** 文件分类 → 中文 */
export const FILE_CATEGORY_LABELS: Record<string, string> = {
  attachment: '附件',
  original_report: '原始报告',
  report: '报告',
  backup: '备份',
  photo: '照片',
  certificate: '证书',
}

export function formatFileCategory(category: string): string {
  if (!category) return '—'
  return FILE_CATEGORY_LABELS[category] ?? category
}

/** 文件大小（展示用） */
export function formatFileSize(bytes: number): string {
  if (!bytes || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} 字节`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} 千字节`
  return `${(bytes / (1024 * 1024)).toFixed(1)} 兆字节`
}

/** 健康检查状态 → 中文 */
export const HEALTH_STATUS_LABELS: Record<string, string> = {
  ok: '系统正常',
  offline: '后端离线',
  checking: '检测中',
  degraded: '部分异常',
}

export function formatHealthStatus(status: string): string {
  if (!status) return '—'
  return HEALTH_STATUS_LABELS[status] ?? status
}

/** 用户角色 → 中文 */
export const ROLE_LABELS: Record<string, string> = {
  admin: '系统管理员',
  super_admin: '超级管理员',
  operator: '操作员',
  viewer: '只读用户',
  quality: '质检员',
  warehouse: '仓管员',
  finance: '财务',
}

export function formatRole(role: string): string {
  if (!role) return '—'
  return ROLE_LABELS[role] ?? role
}

/** 链路标识短码 — UUID 仅后台使用，前台展示短码 */
export function formatLinkCode(id: string | undefined | null): string {
  if (!id) return '—'
  if (id.length <= 12) return id
  const compact = id.replace(/-/g, '').toUpperCase()
  return compact.slice(0, 8)
}
