import type { ProcessStageKey } from './processFlow'

export interface FieldModuleConfig {
  key: string
  apiPath: string
  storeKey: string
  title: string
  stage: ProcessStageKey
  noPrefix: string
  description: string
  listRoute: string
  createRoute: string
  detailRoute: string
  editRoute: string
}

export const FIELD_MODULES: Record<string, FieldModuleConfig> = {
  'delivery-receipts': {
    key: 'delivery-receipts',
    apiPath: 'field/delivery-receipts',
    storeKey: 'deliveryReceipts',
    title: '签收入库',
    stage: 'delivery-receipt',
    noPrefix: 'DR',
    description: '现场到货清点、签收确认、项目仓入库',
    listRoute: 'delivery-receipts',
    createRoute: 'delivery-receipt-create',
    detailRoute: 'delivery-receipt-detail',
    editRoute: 'delivery-receipt-edit',
  },
  installations: {
    key: 'installations',
    apiPath: 'field/installations',
    storeKey: 'installations',
    title: '安装调试',
    stage: 'installation',
    noPrefix: 'INS',
    description: '设备就位、接线、单机调试与联调',
    listRoute: 'installations',
    createRoute: 'installation-create',
    detailRoute: 'installation-detail',
    editRoute: 'installation-edit',
  },
  acceptances: {
    key: 'acceptances',
    apiPath: 'field/acceptances',
    storeKey: 'acceptances',
    title: '验收上线',
    stage: 'acceptance',
    noPrefix: 'ACC',
    description: '功能验收、性能测试、正式上线',
    listRoute: 'acceptances',
    createRoute: 'acceptance-create',
    detailRoute: 'acceptance-detail',
    editRoute: 'acceptance-edit',
  },
  assets: {
    key: 'assets',
    apiPath: 'field/assets',
    storeKey: 'assets',
    title: '资产管理',
    stage: 'assets',
    noPrefix: 'AST',
    description: '转固登记、折旧、维保与报废',
    listRoute: 'assets',
    createRoute: 'asset-create',
    detailRoute: 'asset-detail',
    editRoute: 'asset-edit',
  },
}

export function getFieldModule(key: string): FieldModuleConfig {
  const m = FIELD_MODULES[key]
  if (!m) throw new Error(`未知现场模块: ${key}`)
  return m
}
