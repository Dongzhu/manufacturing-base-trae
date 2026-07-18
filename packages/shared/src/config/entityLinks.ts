import { getEntityCapability, FIELD_CAPABILITY_KEYS } from './entityCapabilities'
import { FIELD_MODULES } from './fieldModules'

const FIELD_SOURCE_TO_MODULE: Record<string, string> = {
  delivery_receipt: 'delivery-receipts',
  installation: 'installations',
  acceptance: 'acceptances',
  asset: 'assets',
}

/** 实体类型 → 能力 registry key */
export const ENTITY_CAPABILITY_KEYS: Record<string, string> = {
  purchase_order: 'purchase_orders',
  production_order: 'production_orders',
  quality_inspection: 'quality_inspections',
  outbound_order: 'outbound_orders',
  shipment: 'shipments',
  sales_order: 'sales_orders',
  invoice: 'invoices',
  contract: 'contracts',
  payment: 'payments',
  project: 'projects',
  goods_batch: 'projects',
}

/** 实体类型 → 编辑路由（有独立编辑页时使用 editRoute，否则详情页内联编辑） */
export interface EntityEditRoute {
  routeName: string
  useEditRoute?: boolean
  capKey: string
}

export function resolveEntityEditRoute(entityType: string, sourceType?: string): EntityEditRoute | null {
  if (entityType === 'field_document' && sourceType) {
    const moduleKey = FIELD_SOURCE_TO_MODULE[sourceType]
    const mod = moduleKey ? FIELD_MODULES[moduleKey] : undefined
    if (mod) {
      const capKey = FIELD_CAPABILITY_KEYS[mod.key] ?? mod.key
      return { routeName: mod.editRoute, useEditRoute: true, capKey }
    }
  }
  const capKey = ENTITY_CAPABILITY_KEYS[entityType]
  if (!capKey) return null
  const detailRoutes: Record<string, string> = {
    purchase_order: 'purchase-order-detail',
    production_order: 'production-order-detail',
    quality_inspection: 'inspection-detail',
    outbound_order: 'warehouse-outbound',
    shipment: 'shipment-detail',
    sales_order: 'sales-order-detail',
    invoice: 'finance-invoice-detail',
    contract: 'contract-detail',
    payment: 'finance-payments',
    project: 'project-detail',
  }
  const routeName = detailRoutes[entityType]
  if (!routeName) return null
  return { routeName, capKey }
}

/** 能力 key → 后端 permission code */
export const CAPABILITY_PERMISSIONS: Record<string, { read?: string; write?: string; approve?: string }> = {
  materials: { read: 'purchase:read', write: 'purchase:write' },
  suppliers: { read: 'purchase:read', write: 'purchase:write' },
  purchase_orders: { read: 'purchase:read', write: 'purchase:write', approve: 'purchase:approve' },
  production_orders: { read: 'production:read', write: 'production:write', approve: 'production:approve' },
  quality_inspections: { read: 'quality:read', write: 'quality:write', approve: 'quality:approve' },
  quality_templates: { read: 'quality:read', write: 'quality:write' },
  report_templates: { read: 'template:read', write: 'template:write' },
  outbound_orders: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  shipments: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  sales_orders: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  customers: { read: 'warehouse:read', write: 'warehouse:write' },
  invoices: { read: 'purchase:read', write: 'purchase:write', approve: 'purchase:approve' },
  contracts: { read: 'purchase:read', write: 'purchase:write', approve: 'purchase:approve' },
  delivery_receipts: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  installations: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  acceptances: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  assets: { read: 'warehouse:read', write: 'warehouse:write', approve: 'warehouse:approve' },
  projects: { read: 'purchase:read', write: 'purchase:write' },
}

/** approve/reject 仅允许持有 approve 权限的用户执行 */
export const STRICT_APPROVE_ACTIONS = new Set(['approve', 'reject'])

export function hasAdminAccess(roles: string[], permissions?: string[]): boolean {
  return roles.includes('admin') || roles.includes('super_admin') || (permissions?.includes('system:admin') ?? false)
}

/** 检查单个权限码，兼容粗粒度 :manage */
function hasPermission(permissions: string[] | undefined, required: string): boolean {
  if (!permissions?.length) return false
  if (permissions.includes(required) || permissions.includes('system:admin')) return true
  const parts = required.split(':')
  if (parts.length >= 2) {
    const suffix = parts[parts.length - 1]
    if (suffix === 'read' || suffix === 'write' || suffix === 'approve') {
      return permissions.includes(`${parts[0]}:manage`)
    }
  }
  return false
}

export function canEditEntity(
  entityType: string,
  sourceType: string | undefined,
  roles: string[],
  permissions?: string[],
): boolean {
  if (hasAdminAccess(roles, permissions)) return true
  const edit = resolveEntityEditRoute(entityType, sourceType)
  if (!edit) return false
  const perm = CAPABILITY_PERMISSIONS[edit.capKey]?.write
  if (perm) return hasPermission(permissions, perm)
  const cap = getEntityCapability(edit.capKey)
  return cap?.update === true
}

export function canEditCapability(capKey: string, roles: string[], permissions?: string[]): boolean {
  if (hasAdminAccess(roles, permissions)) return true
  const perm = CAPABILITY_PERMISSIONS[capKey]?.write
  if (perm) return hasPermission(permissions, perm)
  return getEntityCapability(capKey)?.update === true
}

/** 状态流转 / 审批按钮权限（与后端 RequireWorkflowAction 对齐） */
export function canPerformWorkflowAction(
  capKey: string,
  action: string,
  roles: string[],
  permissions?: string[],
): boolean {
  if (hasAdminAccess(roles, permissions)) return true
  const mapped = CAPABILITY_PERMISSIONS[capKey]
  const act = action.toLowerCase()
  if (mapped?.approve) {
    if (STRICT_APPROVE_ACTIONS.has(act)) {
      return hasPermission(permissions, mapped.approve)
    }
    const write = mapped.write ?? mapped.read
    if (hasPermission(permissions, mapped.approve)) return true
    if (write && hasPermission(permissions, write)) return true
    return false
  }
  if (mapped?.write) {
    return hasPermission(permissions, mapped.write) || hasPermission(permissions, mapped.read ?? '')
  }
  return getEntityCapability(capKey)?.approve === true
}

export function canApproveCapability(capKey: string, roles: string[], permissions?: string[]): boolean {
  if (hasAdminAccess(roles, permissions)) return true
  const approve = CAPABILITY_PERMISSIONS[capKey]?.approve
  if (approve) return hasPermission(permissions, approve)
  return getEntityCapability(capKey)?.approve === true
}
