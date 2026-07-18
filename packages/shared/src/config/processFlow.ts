/**
 * 智造全链路工序配置（V2.0 十步工序）
 */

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

export interface DemoProject {
  id: string
  code: string
  name: string
  customer: string
  flowLineId: FlowLineId
  status: 'planning' | 'executing' | 'delivering' | 'completed'
  currentStage: ProcessStageKey
  correlationId: string
}

export interface DemoBatch {
  id: string
  lotNo: string
  materialName: string
  projectId: string
  projectName: string
  flowLineId: FlowLineId
  currentStage: ProcessStageKey
  correlationId: string
}

/** 工序定义 — order 越小越早发生（V2.0 十步工序） */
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
    icon: '🔬',
    color: '#FF9A2E',
    route: 'quality-inspections',
    menuKey: 'quality-inspections',
    phase: 'supply',
    description: '采购收货后自动创建来料检验（IQC），合格后方可生产',
    hint: '收货后自动创建IQC；合格→推进生产，不合格→阻断',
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
    icon: '🔍',
    color: '#F53F3F',
    route: 'quality-inspections',
    menuKey: 'quality-inspections',
    phase: 'supply',
    description: '生产完工后自动创建成品检验（FQC），合格后方可出库',
    hint: '完工后自动创建FQC；合格→创建出库单，不合格→阻断',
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
    hint: 'FQC通过后自动创建出库单，扣减库存批次',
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
    hint: '出库确认后自动创建发货单→运输→轨迹更新',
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
    hint: '发货送达后自动创建安装单→调试记录→试运行',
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
    hint: '安装完成后自动创建验收单→验收清单→签字确认',
  },
  {
    key: 'delivery-receipt',
    order: 9,
    label: '签收入库',
    shortLabel: '签收',
    icon: '📥',
    color: '#3491FA',
    route: 'delivery-receipts',
    menuKey: 'delivery-receipts',
    phase: 'close',
    description: '验收通过后正式签收入库（终库），完成项目交付',
    hint: '验收通过后自动创建签收单→终库入库→正式交付',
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
    hint: '签收确认后自动转固，纳入资产台账',
  },
]

export const STAGE_MAP = Object.fromEntries(PROCESS_STAGES.map((s) => [s.key, s])) as Record<
  ProcessStageKey,
  ProcessStage
>

/** 中文工序键到工序对象的映射（兼容数据库返回的中文 current_stage） */
export const STAGE_LABEL_TO_KEY: Record<string, ProcessStageKey> = {
  采购: 'procurement',
  采购下单: 'procurement',
  来料检验: 'quality_incoming',
  来料检: 'quality_incoming',
  生产: 'production',
  生产制造: 'production',
  成品检验: 'quality_final',
  成品检: 'quality_final',
  出库: 'outbound',
  出库备运: 'outbound',
  发货: 'shipping',
  物流发货: 'shipping',
  配送: 'shipping',
  安装: 'installation',
  安装调试: 'installation',
  验收: 'acceptance',
  验收上线: 'acceptance',
  签收: 'delivery-receipt',
  签收入库: 'delivery-receipt',
  资产: 'assets',
  资产管理: 'assets',
  // 数据库中实际使用的英文阶段名
  quality_incoming: 'quality_incoming',
  quality_final: 'quality_final',
  execution: 'procurement',
  // 向后兼容：旧数据中的 quality 映射到 quality_incoming
  quality: 'quality_incoming',
  质检: 'quality_incoming',
  质量检验: 'quality_incoming',
}

/** 根据任意键（英文或中文）解析工序 */
export function resolveStage(key: string): ProcessStage | undefined {
  if (!key) return undefined
  return STAGE_MAP[key as ProcessStageKey] ?? STAGE_MAP[STAGE_LABEL_TO_KEY[key]]
}

/**
 * 实体类型 → 固定工序映射（单一真相源）
 * 对于工序固定的实体类型（如发票恒属资产工序），始终以此映射为准，
 * 不受后端返回的 stage 字段影响，避免数据归类错误。
 */
const ENTITY_TYPE_FIXED_STAGE: Record<string, ProcessStageKey> = {
  purchase_order: 'procurement',
  production_order: 'production',
  outbound_order: 'outbound',
  shipment: 'shipping',
  delivery_receipt: 'delivery-receipt',
  installation: 'installation',
  acceptance: 'acceptance',
  asset: 'assets',
  invoice: 'assets',
  payment: 'assets',
}

/**
 * 根据实体类型获取其固定所属工序（如果有）。
 * invoice / payment 恒属 assets，purchase_order 恒属 procurement 等。
 */
export function fixedStageByType(entityType: string): ProcessStageKey | undefined {
  return ENTITY_TYPE_FIXED_STAGE[entityType]
}

/**
 * 归一化实体链接的工序：优先使用实体类型的固定工序映射，
 * 其次尝试解析 raw stage，最后回退到实体类型默认工序。
 * 这确保 invoice/payment 永远归类到 assets，即使后端返回了错误的 stage。
 */
export function resolveEntityStage(entityType: string, rawStage?: string): ProcessStageKey | undefined {
  const fixed = fixedStageByType(entityType)
  if (fixed) return fixed
  if (rawStage) {
    const resolved = resolveStage(rawStage)
    if (resolved) return resolved.key
  }
  // 可变工序实体类型（contract / sales_order / field_document / quality_inspection）的回退
  const variableFallback: Record<string, ProcessStageKey> = {
    contract: 'procurement',
    sales_order: 'shipping',
    field_document: 'delivery-receipt',
    quality_inspection: 'quality_incoming',
    inspection: 'quality_incoming',
    project: 'procurement',
    goods_batch: 'procurement',
  }
  return variableFallback[entityType]
}

/** 按时间正序（从早到晚） */
export const STAGES_CHRONOLOGICAL = [...PROCESS_STAGES].sort((a, b) => a.order - b.order)

/** 按时间倒序（用于侧栏自下而上：最晚工序在上） */
export const STAGES_SIDEBAR_ORDER = [...PROCESS_STAGES].sort((a, b) => b.order - a.order)

/** 多条主线流程（V2.0 十步工序） */
export const FLOW_LINES: FlowLine[] = [
  {
    id: 'standard',
    name: '标准制造交付线',
    description: '采购→来料检→生产→成品检→出库→发货→安装→验收→签收→资产，完整十步闭环',
    stages: STAGES_CHRONOLOGICAL.map((s) => s.key),
  },
  {
    id: 'direct-ship',
    name: '直发调拨线',
    description: '跳过生产制造和成品检验，来料检验后直接出库发货至项目现场',
    stages: ['procurement', 'quality_incoming', 'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'],
    skipped: [
      { key: 'production', reason: '外购整机直发，无需厂内生产' },
      { key: 'quality_final', reason: '外购整机沿用原厂质检，无需成品检验' },
    ],
  },
  {
    id: 'service-only',
    name: '纯服务上线线',
    description: '已有设备，仅安装调试、验收上线与签收转资',
    stages: ['installation', 'acceptance', 'delivery-receipt', 'assets'],
    skipped: [
      { key: 'procurement', reason: '设备已到位' },
      { key: 'quality_incoming', reason: '沿用原厂质检' },
      { key: 'production', reason: '不涉及制造' },
      { key: 'quality_final', reason: '不涉及制造' },
      { key: 'outbound', reason: '无厂内出库' },
      { key: 'shipping', reason: '无物流发运' },
    ],
  },
]

export const FLOW_LINE_MAP = Object.fromEntries(FLOW_LINES.map((f) => [f.id, f])) as Record<
  FlowLineId,
  FlowLine
>

/** 侧栏导航结构：工序自下而上，系统设置始终最底 */
export function buildNavSections(): NavSection[] {
  // V2.0: quality_incoming 和 quality_final 合并为一个"质量检验"导航组
  const sidebarStages = STAGES_SIDEBAR_ORDER.filter((s) => s.key !== 'quality_final')
  const processChildren: NavMenuItem[] = sidebarStages.map((stage) => {
    if (stage.key === 'procurement') {
      return {
        label: stage.label,
        key: 'procurement-group',
        icon: stage.icon,
        children: [
          { label: '采购订单', key: 'purchase-orders', icon: '📋' },
          { label: '供应商', key: 'purchase-suppliers', icon: '🏢' },
          { label: '物料主数据', key: 'purchase-materials', icon: '📦' },
        ],
      }
    }
    if (stage.key === 'production') {
      return {
        label: stage.label,
        key: 'production-group',
        icon: stage.icon,
        children: [
          { label: '生产工单', key: 'production-orders', icon: '📋' },
          { label: '产品主数据', key: 'production-products', icon: '📦' },
          { label: '物料清单', key: 'production-boms', icon: '🧩' },
        ],
      }
    }
    if (stage.key === 'quality_incoming') {
      return {
        label: '质量检验',
        key: 'quality-group',
        icon: '🔍',
        children: [
          { label: '检验记录', key: 'quality-inspections', icon: '🔍' },
          { label: '检验模板', key: 'quality-templates', icon: '📐' },
        ],
      }
    }
    if (stage.key === 'outbound') {
      return {
        label: stage.label,
        key: 'outbound-group',
        icon: stage.icon,
        children: [
          { label: '出库备运', key: 'warehouse-outbound', icon: '📤' },
          { label: '仓储库存', key: 'warehouse-inventory', icon: '🏭' },
        ],
      }
    }
    if (stage.key === 'shipping') {
      return {
        label: stage.label,
        key: 'shipping-group',
        icon: stage.icon,
        children: [
          { label: '物流发货', key: 'shipments', icon: '🚚' },
          { label: '客户档案', key: 'logistics-customers', icon: '👤' },
          { label: '销售订单', key: 'sales-orders', icon: '📋' },
        ],
      }
    }
    if (stage.key === 'installation') {
      return {
        label: stage.label,
        key: 'installation-group',
        icon: stage.icon,
        children: [
          { label: '安装调试', key: 'installations', icon: '🔧' },
        ],
      }
    }
    if (stage.key === 'acceptance') {
      return {
        label: stage.label,
        key: 'acceptance-group',
        icon: stage.icon,
        children: [
          { label: '验收上线', key: 'acceptances', icon: '✅' },
        ],
      }
    }
    if (stage.key === 'delivery-receipt') {
      return {
        label: stage.label,
        key: 'delivery-receipt-group',
        icon: stage.icon,
        children: [
          { label: '签收入库', key: 'delivery-receipts', icon: '📥' },
        ],
      }
    }
    if (stage.key === 'assets') {
      return {
        label: stage.label,
        key: 'assets-group',
        icon: stage.icon,
        children: [
          { label: '资产管理', key: 'assets', icon: '🏛️' },
        ],
      }
    }
    return { label: stage.label, key: stage.menuKey, icon: stage.icon }
  })

  return [
    { type: 'item', label: '智能驾驶舱', key: 'dashboard', icon: '🏠' },
    { type: 'divider', key: 'nav-div-process' },
    {
      type: 'group',
      label: '全链路工序',
      key: 'nav-group-business',
      children: processChildren,
    },
    { type: 'divider', key: 'nav-div-support' },
    {
      type: 'group',
      label: '协同支撑',
      key: 'nav-group-support',
      children: [
        { label: '项目管理', key: 'projects', icon: '📁' },
        { label: '合同管理', key: 'contracts', icon: '📜' },
        {
          label: '收付款管理',
          key: 'finance-cash-hub',
          icon: '💰',
          children: [
            {
              label: '收款管理',
              key: 'finance-receivable',
              icon: '📈',
              children: [
                { label: '备付金管理', key: 'finance-receivable-imprest', icon: '💰' },
                { label: '保证金管理', key: 'finance-receivable-guarantee', icon: '🛡️' },
                { label: '货款管理', key: 'finance-receivable-goods', icon: '📦' },
                { label: '财务结算', key: 'finance-invoices', icon: '🧾' },
                { label: '收款记录', key: 'finance-payments', icon: '💳' },
              ],
            },
            {
              label: '付款管理',
              key: 'finance-payable',
              icon: '📉',
              children: [
                { label: '备付金支付', key: 'finance-payable-imprest', icon: '💰' },
                { label: '保证金支付', key: 'finance-payable-guarantee', icon: '🛡️' },
                { label: '货款支付', key: 'finance-payable-goods', icon: '📦' },
              ],
            },
          ],
        },
        { label: '项目结算管理', key: 'finance-project-settlement', icon: '📁' },
        { label: '货物结算管理', key: 'finance-goods-settlement', icon: '📦' },
        { label: '全链路追溯', key: 'trace-graph', icon: '🔗' },
      ],
    },
    { type: 'divider', key: 'nav-div-system' },
    {
      type: 'group',
      label: '系统',
      key: 'nav-group-system',
      children: [
        { label: '报告模板', key: 'custom-templates', icon: '📄' },
        { label: '系统设置', key: 'settings', icon: '⚙️' },
      ],
    },
  ]
}

/** 演示项目 — 用于首页按项目展开（与 seed-data 同步） */
import { DEMO_PROJECTS as _P, DEMO_BATCHES as _B } from '../api/demo/seed-data'

export const DEMO_PROJECTS: DemoProject[] = _P.map((p) => ({
  id: p.id,
  code: p.code,
  name: p.name,
  customer: p.customer,
  flowLineId: p.flow_line_id as FlowLineId,
  status: p.status as DemoProject['status'],
  currentStage: p.current_stage as ProcessStageKey,
  correlationId: p.root_correlation_id,
}))

export const DEMO_BATCHES: DemoBatch[] = _B.map((b) => ({
  id: b.id,
  lotNo: b.lot_no,
  materialName: b.material_name,
  projectId: b.project_id,
  projectName: b.project_name,
  flowLineId: b.flow_line_id as FlowLineId,
  currentStage: b.current_stage as ProcessStageKey,
  correlationId: b.correlation_id,
}))

export type StageStatus = 'completed' | 'active' | 'pending' | 'skipped'

export function getStageStatus(
  stageKey: ProcessStageKey,
  currentStage: ProcessStageKey,
  flowLineId: FlowLineId,
): StageStatus {
  const line = FLOW_LINE_MAP[flowLineId]
  if (!line.stages.includes(stageKey)) return 'skipped'
  const currentStageInfo = resolveStage(currentStage as string)
  const stageInfo = resolveStage(stageKey as string)
  if (!currentStageInfo || !stageInfo) return 'pending'
  const currentOrder = currentStageInfo.order
  const stageOrder = stageInfo.order
  if (stageOrder < currentOrder) return 'completed'
  if (stageOrder === currentOrder) return 'active'
  return 'pending'
}

export function getFlowProgress(flowLineId: FlowLineId, currentStage: ProcessStageKey): number {
  const line = FLOW_LINE_MAP[flowLineId]
  const resolvedStage = resolveStage(currentStage as string)
  const activeIndex = resolvedStage ? line.stages.indexOf(resolvedStage.key) : -1
  if (activeIndex < 0) return 0
  return Math.round(((activeIndex + 1) / line.stages.length) * 100)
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
