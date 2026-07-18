/**
 * 智造全链路工序配置
 */

import { ENTITY_CAPABILITIES } from './entityCapabilities'

export type ProcessStageKey =
  | 'procurement'
  | 'quality_incoming'
  | 'production'
  | 'quality_final'
  | 'outbound'
  | 'shipping'
  | 'installation'
  | 'acceptance'
  | 'delivery-receipt'
  | 'assets'

export type FlowLineId = 'standard' | 'direct-ship' | 'service-only'

export interface ProcessStage {
  key: ProcessStageKey
  order: number
  label: string
  shortLabel: string
  icon: string
  color: string
  route: string
  description: string
  hint: string
  phase: 'supply' | 'delivery' | 'close'
  /** 关联的导航菜单 key */
  menuKey: string
}

export interface FlowLine {
  id: FlowLineId
  name: string
  description: string
  /** 该主线包含的工序 key，按时间顺序 */
  stages: ProcessStageKey[]
  /** 跳过的工序及原因 */
  skipped?: Array<{ key: ProcessStageKey; reason: string }>
}

export interface NavMenuItem {
  label: string
  key: string
  icon?: string
  children?: NavMenuItem[]
}

export interface NavSection {
  type: 'item' | 'group' | 'divider'
  label?: string
  key: string
  icon?: string
  children?: NavMenuItem[]
}

export interface FlowProject {
  id: string
  code: string
  name: string
  customer: string
  flowLineId: FlowLineId
  status: 'planning' | 'executing' | 'delivering' | 'completed'
  currentStage: ProcessStageKey
  correlationId: string
}

export interface FlowBatch {
  id: string
  lotNo: string
  materialName: string
  projectId: string
  projectName: string
  flowLineId: FlowLineId
  currentStage: ProcessStageKey
  correlationId: string
}

/** 工序定义 — order 越小越早发生 */
export const PROCESS_STAGES: ProcessStage[] = [
  {
    key: 'procurement',
    order: 1,
    label: '采购下单',
    shortLabel: '采购',
    icon: '🛒',
    color: '#165DFF',
    route: 'purchase-orders',
    menuKey: 'purchase-orders',
    phase: 'supply',
    description: '供应商寻源、询比价、采购下单与到货',
    hint: '草稿→审批→发货→收货，自动生成链路标识',
  },
  {
    key: 'quality_incoming',
    order: 2,
    label: '来料检验',
    shortLabel: '来料检',
    icon: '🔍',
    color: '#FF7D00',
    route: 'quality-inspections',
    menuKey: 'quality-inspections',
    phase: 'supply',
    description: '来料检验(IQC)，收货后自动触发',
    hint: '采购收货后自动创建来料检验单',
  },
  {
    key: 'production',
    order: 3,
    label: '生产制造',
    shortLabel: '生产',
    icon: '⚙️',
    color: '#00B42A',
    route: 'production-orders',
    menuKey: 'production-orders',
    phase: 'supply',
    description: '工单下达、领料、报工与完工入库',
    hint: '下达→开工(自动领料)→报工→完工',
  },
  {
    key: 'quality_final',
    order: 4,
    label: '成品检验',
    shortLabel: '成品检',
    icon: '🔎',
    color: '#F7BA1E',
    route: 'quality-inspections',
    menuKey: 'quality-inspections',
    phase: 'supply',
    description: '成品检验(FQC)，完工后自动触发',
    hint: '生产完工后自动创建成品检验单',
  },
  {
    key: 'outbound',
    order: 5,
    label: '出库备运',
    shortLabel: '出库',
    icon: '📤',
    color: '#F77234',
    route: 'warehouse-outbound',
    menuKey: 'warehouse-outbound',
    phase: 'supply',
    description: '成品/物料拣配出库，绑定批次与发货单',
    hint: '按工单或销售单拣配，扣减库存批次',
  },
  {
    key: 'shipping',
    order: 6,
    label: '物流发货',
    shortLabel: '发货',
    icon: '🚚',
    color: '#722ED1',
    route: 'shipments',
    menuKey: 'shipments',
    phase: 'delivery',
    description: '装车发运、在途跟踪、异常处理',
    hint: '创建发货单→运输→轨迹更新',
  },
  {
    key: 'installation',
    order: 7,
    label: '安装调试',
    shortLabel: '安装',
    icon: '🔧',
    color: '#9FDB1D',
    route: 'installations',
    menuKey: 'installations',
    phase: 'delivery',
    description: '设备就位、接线、单机调试与联调',
    hint: '安装任务→调试记录→试运行',
  },
  {
    key: 'acceptance',
    order: 8,
    label: '验收上线',
    shortLabel: '验收',
    icon: '✅',
    color: '#0FC6C2',
    route: 'acceptances',
    menuKey: 'acceptances',
    phase: 'delivery',
    description: '功能验收、性能测试、正式上线',
    hint: '验收清单→签字确认→上线切换',
  },
  {
    key: 'delivery-receipt',
    order: 9,
    label: '交付签收',
    shortLabel: '签收',
    icon: '📥',
    color: '#3491FA',
    route: 'delivery-receipts',
    menuKey: 'delivery-receipts',
    phase: 'close',
    description: '项目交付签收、竣工确认',
    hint: '验收通过后签署交付签收单',
  },
  {
    key: 'assets',
    order: 10,
    label: '资产管理',
    shortLabel: '资产',
    icon: '🏛️',
    color: '#D91AD9',
    route: 'assets',
    menuKey: 'assets',
    phase: 'close',
    description: '转固登记、折旧、维保与报废',
    hint: '验收通过后自动转固，纳入资产台账',
  },
]

export const STAGE_MAP = Object.fromEntries(PROCESS_STAGES.map((s) => [s.key, s])) as Record<
  ProcessStageKey,
  ProcessStage
>

/** 中文/别名 → 标准工序键 映射 */
const STAGE_ALIAS_MAP: Record<string, ProcessStageKey> = {
  // 中文标签
  '采购': 'procurement',
  '采购下单': 'procurement',
  '原料采购': 'procurement',
  '来料检验': 'quality_incoming',
  '来料检': 'quality_incoming',
  '质检': 'quality_incoming',
  '质量检验': 'quality_incoming',
  '生产': 'production',
  '生产制造': 'production',
  '成品检验': 'quality_final',
  '成品检': 'quality_final',
  '出库': 'outbound',
  '出库备运': 'outbound',
  '发货': 'shipping',
  '物流发货': 'shipping',
  '安装': 'installation',
  '安装调试': 'installation',
  '验收': 'acceptance',
  '验收上线': 'acceptance',
  '签收': 'delivery-receipt',
  '签收入库': 'delivery-receipt',
  '交付签收': 'delivery-receipt',
  '资产': 'assets',
  '资产管理': 'assets',
  // 向后兼容英文别名
  'quality': 'quality_incoming',
  'iqc': 'quality_incoming',
  'fqc': 'quality_final',
  'execution': 'procurement',
}

/** 中文/别名 → 标准工序键（对外导出） */
export const STAGE_LABEL_TO_KEY: Record<string, ProcessStageKey> = {
  ...STAGE_ALIAS_MAP,
  // 标准英文键自映射
  procurement: 'procurement',
  quality_incoming: 'quality_incoming',
  production: 'production',
  quality_final: 'quality_final',
  outbound: 'outbound',
  shipping: 'shipping',
  installation: 'installation',
  acceptance: 'acceptance',
  'delivery-receipt': 'delivery-receipt',
  assets: 'assets',
}

/** 根据key获取阶段定义（支持中文/别名向后兼容） */
export function resolveStage(key: ProcessStageKey | string | undefined | null): ProcessStage | undefined {
  if (!key) return undefined
  if ((key as string) in STAGE_MAP) return STAGE_MAP[key as ProcessStageKey]
  const resolved = STAGE_ALIAS_MAP[key as string]
  if (resolved) return STAGE_MAP[resolved]
  return undefined
}

/** 实体类型 → 固定工序映射（不随状态变化） */
const FIXED_STAGE_BY_TYPE: Record<string, ProcessStageKey> = {
  purchase_request: 'procurement',
  purchase_order: 'procurement',
  inbound: 'procurement',
  production_order: 'production',
  work_order: 'production',
  process_task: 'production',
  bom: 'production',
  outbound_order: 'outbound',
  shipment: 'shipping',
  delivery_receipt: 'delivery-receipt',
  installation: 'installation',
  acceptance: 'acceptance',
  asset: 'assets',
  invoice: 'assets',
  payment: 'assets',
  field_delivery: 'delivery-receipt',
}

/** 根据实体类型获取固定工序 */
export function fixedStageByType(entityType: string): ProcessStageKey | undefined {
  return FIXED_STAGE_BY_TYPE[entityType]
}

/** 无 rawStage 时的回退工序 */
const FALLBACK_STAGE_BY_TYPE: Record<string, ProcessStageKey> = {
  contract: 'procurement',
  sales_order: 'shipping',
  field_document: 'delivery-receipt',
  quality_inspection: 'quality_incoming',
  inspection: 'quality_incoming',
  nonconformance: 'quality_final',
  project: 'procurement',
  goods_batch: 'procurement',
}

/** 根据实体类型和状态解析当前所处阶段 */
export function resolveEntityStage(entityType: string, rawStage?: string): ProcessStageKey | undefined {
  // 优先使用固定工序映射
  const fixed = FIXED_STAGE_BY_TYPE[entityType]
  if (fixed) return fixed
  // 尝试解析 rawStage
  if (rawStage) {
    const resolved = resolveStage(rawStage)
    if (resolved) return resolved.key
  }
  // 使用回退工序
  return FALLBACK_STAGE_BY_TYPE[entityType]
}

/** 按时间正序（从早到晚） */
export const STAGES_CHRONOLOGICAL = [...PROCESS_STAGES].sort((a, b) => a.order - b.order)

/** 按时间倒序（用于侧栏自下而上：最晚工序在上） */
export const STAGES_SIDEBAR_ORDER = [...PROCESS_STAGES].sort((a, b) => b.order - a.order)

/** 多条主线流程 */
export const FLOW_LINES: FlowLine[] = [
  {
    id: 'standard',
    name: '标准制造交付线',
    description: '采购→来料检→生产→成品检→出库→发货→安装→验收→签收→资产，完整十步闭环',
    stages: ['procurement', 'quality_incoming', 'production', 'quality_final', 'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'],
  },
  {
    id: 'direct-ship',
    name: '直发调拨线',
    description: '跳过生产制造和成品检验，采购来料检后直接出库发货至项目现场',
    stages: ['procurement', 'quality_incoming', 'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'],
    skipped: [
      { key: 'production', reason: '外购整机直发，无需厂内生产' },
      { key: 'quality_final', reason: '直发物料无成品检验环节' },
    ],
  },
  {
    id: 'service-only',
    name: '纯服务上线线',
    description: '已有设备，仅安装调试、验收与交付签收',
    stages: ['installation', 'acceptance', 'delivery-receipt', 'assets'],
    skipped: [
      { key: 'procurement', reason: '设备已到位' },
      { key: 'quality_incoming', reason: '沿用原厂来料检验' },
      { key: 'production', reason: '不涉及制造' },
      { key: 'quality_final', reason: '不涉及成品检验' },
      { key: 'outbound', reason: '无厂内出库' },
      { key: 'shipping', reason: '无物流发运' },
    ],
  },
]

export const FLOW_LINE_MAP = Object.fromEntries(FLOW_LINES.map((f) => [f.id, f])) as Record<
  FlowLineId,
  FlowLine
>

/** 工序阶段 → 主要控制点（实体能力）映射 */
const STAGE_CONTROL_ICONS: Record<string, string> = {
  // 采购阶段
  suppliers: '🏢',
  materials: '📦',
  purchase_orders: '📋',
  // 生产阶段
  production_orders: '📋',
  boms: '🧩',
  bom_studio: '🎨',
  products: '🏭',
  // 质检阶段
  quality_inspections: '🔍',
  quality_templates: '📐',
  // 出库阶段
  outbound_orders: '📤',
  inventory: '📦',
  // 物流阶段
  shipments: '🚚',
  customers: '👤',
  sales_orders: '📋',
  // 现场交付阶段
  delivery_receipts: '📥',
  installations: '🔧',
  acceptances: '✅',
  assets: '🏛️',
  // MES生产执行
  mes_dashboard: '📊',
  mes_sn: '🏷️',
  mes_scan: '📷',
  mes_testlogs: '📋',
  mes_equipment: '🖥️',
  // 协同支撑模块
  contracts: '📜',
  contract_templates: '📝',
  invoices: '💰',
  invoice_templates: '🧾',
  invoice_design: '🎨',
  payments: '💳',
  custom_templates: '📄',
  report_seals: '🔏',
  template_data_sources: '📊',
  template_samples: '📋',
  visual_editor: '✏️',
  trace: '🔗',
  field_dashboard: '🏗️',
  finance_dashboard: '💹',
  cash_receipts: '💰',
  customs_payments: '🛃',
  goods_settlement: '📦',
  project_settlement: '🏗️',
  purchase_invoices: '🧾',
  signature_manage: '✍️',
}

function controlPointsForStage(stageKey: ProcessStageKey): NavMenuItem[] {
  return ENTITY_CAPABILITIES.filter(
    (c) => c.stage === stageKey && c.route && c.read !== false,
  ).map((cap) => ({
    label: cap.label,
    key: cap.route,
    icon: STAGE_CONTROL_ICONS[cap.key] ?? '•',
  }))
}

/** 获取协同支撑模块导航项 */
function getSupportMenuItems(): NavMenuItem[] {
  return ENTITY_CAPABILITIES.filter(
    (c) => c.stage === 'support' && c.route && c.read !== false,
  ).map((cap) => ({
    label: cap.label,
    key: cap.route,
    icon: STAGE_CONTROL_ICONS[cap.key] ?? '📌',
  }))
}

/** 侧栏导航结构：工序自下而上 + 各工序主要控制点，系统设置始终最底 */
export function buildNavSections(): NavSection[] {
  const usedKeys = new Set<string>()

  const processChildren: NavMenuItem[] = []
  for (const stage of STAGES_SIDEBAR_ORDER) {
    const controlPoints = controlPointsForStage(stage.key)
    const uniquePoints = controlPoints.filter((cp) => {
      if (usedKeys.has(cp.key)) return false
      usedKeys.add(cp.key)
      return true
    })

    if (uniquePoints.length === 0) {
      if (stage.menuKey && !usedKeys.has(stage.menuKey)) {
        usedKeys.add(stage.menuKey)
        processChildren.push({
          label: stage.label,
          key: stage.menuKey,
          icon: stage.icon,
        })
      }
      continue
    }
    if (uniquePoints.length === 1) {
      processChildren.push({
        label: stage.label,
        key: uniquePoints[0].key,
        icon: stage.icon,
      })
      continue
    }
    const groupKey = `${stage.key}-group`
    usedKeys.add(groupKey)
    processChildren.push({
      label: stage.label,
      key: groupKey,
      icon: stage.icon,
      children: uniquePoints,
    })
  }

  const supportItems = getSupportMenuItems().filter((item) => {
    if (usedKeys.has(item.key)) return false
    usedKeys.add(item.key)
    return true
  })

  const templateItems: NavMenuItem[] = [
    { label: '报告模板', key: 'custom-templates', icon: '📄' },
    { label: '模板样例', key: 'template-samples', icon: '📋' },
    { label: '模板数据源', key: 'template-data-sources', icon: '📊' },
    { label: '可视化编辑器', key: 'visual-editor', icon: '✏️' },
  ].filter((item) => {
    usedKeys.add(item.key)
    return true
  })

  const documentItems: NavMenuItem[] = [
    { label: '合同模板', key: 'contract-template-list', icon: '📝' },
    { label: '发票设计', key: 'finance-invoice-design', icon: '🎨' },
    { label: '签章管理', key: 'signature-manage', icon: '✍️' },
  ].filter((item) => {
    if (usedKeys.has(item.key)) return false
    usedKeys.add(item.key)
    return true
  })

  const systemItems: NavMenuItem[] = [
    { label: '系统设置', key: 'settings', icon: '⚙️' },
    { label: 'BOM 审批中心', key: 'bom-approval-center', icon: '🔒' },
    { label: 'BOM 沙箱设置', key: 'settings-bom-sandbox', icon: '🛡️' },
    { label: 'API 帮助中心', key: 'api-help-center', icon: '📚' },
  ].filter((item) => {
    if (usedKeys.has(item.key)) return false
    usedKeys.add(item.key)
    return true
  })

  const remainingSupport = supportItems.filter((item) => !usedKeys.has(item.key))

  return [
    { type: 'item', label: '智能驾驶舱', key: 'dashboard', icon: '🏠' },
    { type: 'item', label: '项目管理', key: 'projects', icon: '📁' },
    { type: 'divider', key: 'nav-div-process' },
    {
      type: 'group',
      label: '全链路工序',
      key: 'nav-group-process',
      children: processChildren,
    },
    { type: 'divider', key: 'nav-div-mes' },
    {
      type: 'group',
      label: 'MES生产执行',
      key: 'mes-group',
      children: [
        { label: 'MES看板', key: 'mes-dashboard', icon: '📊' },
        { label: 'SN序列号管理', key: 'mes-sn', icon: '🏷️' },
        { label: '扫码过站', key: 'mes-scan', icon: '📷' },
        { label: '测试日志', key: 'mes-testlogs', icon: '📋' },
        { label: '设备监控', key: 'mes-equipment', icon: '🖥️' },
      ],
    },
    { type: 'divider', key: 'nav-div-template' },
    {
      type: 'group',
      label: '模板与报告',
      key: 'nav-group-template',
      children: templateItems,
    },
    { type: 'divider', key: 'nav-div-doc' },
    {
      type: 'group',
      label: '单据与签章',
      key: 'nav-group-doc',
      children: documentItems,
    },
    { type: 'divider', key: 'nav-div-support' },
    {
      type: 'group',
      label: '协同支撑',
      key: 'nav-group-support',
      children: remainingSupport,
    },
    { type: 'divider', key: 'nav-div-system' },
    {
      type: 'group',
      label: '系统',
      key: 'nav-group-system',
      children: systemItems,
    },
  ]
}

export type StageStatus = 'completed' | 'active' | 'pending' | 'skipped'

export function getStageStatus(
  stageKey: ProcessStageKey,
  currentStage: ProcessStageKey,
  flowLineId: FlowLineId,
): StageStatus {
  const line = FLOW_LINE_MAP[flowLineId]
  if (!line) return 'pending'
  if (!line.stages.includes(stageKey)) return 'skipped'
  const currentStageDef = STAGE_MAP[currentStage]
  const stageDef = STAGE_MAP[stageKey]
  if (!currentStageDef || !stageDef) return 'pending'
  if (stageDef.order < currentStageDef.order) return 'completed'
  if (stageDef.order === currentStageDef.order) return 'active'
  return 'pending'
}

export function getFlowProgress(flowLineId: FlowLineId, currentStage: ProcessStageKey): number {
  const line = FLOW_LINE_MAP[flowLineId]
  if (!line) return 0
  const activeIndex = line.stages.indexOf(currentStage)
  if (activeIndex < 0) return 0
  return Math.round(((activeIndex + 1) / line.stages.length) * 100)
}

/** 简单的管理员权限检查（演示模式始终返回 true） */
export function hasAdminAccess(): boolean {
  return true
}

const FLOW_PREF_KEY = 'mfg-flow-preferences'

export interface FlowPreferences {
  activeFlowLineId: FlowLineId
  trackerMode: 'project' | 'batch'
  selectedProjectId: string
  selectedBatchId: string
}

export const DEFAULT_FLOW_PREFERENCES: FlowPreferences = {
  activeFlowLineId: 'standard',
  trackerMode: 'project',
  selectedProjectId: '',
  selectedBatchId: '',
}

export function loadFlowPreferences(): FlowPreferences {
  try {
    const raw = localStorage.getItem(FLOW_PREF_KEY)
    if (!raw) return { ...DEFAULT_FLOW_PREFERENCES }
    return { ...DEFAULT_FLOW_PREFERENCES, ...JSON.parse(raw) }
  } catch {
    return { ...DEFAULT_FLOW_PREFERENCES }
  }
}

export function saveFlowPreferences(prefs: FlowPreferences) {
  localStorage.setItem(FLOW_PREF_KEY, JSON.stringify(prefs))
}
