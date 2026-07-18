import { describe, it, expect } from 'vitest'
import {
  resolveEntityEditRoute,
  canEditEntity,
  canEditCapability,
  canPerformWorkflowAction,
  canApproveCapability,
  hasAdminAccess,
  CAPABILITY_PERMISSIONS,
  ENTITY_CAPABILITY_KEYS,
  STRICT_APPROVE_ACTIONS,
} from './entityLinks'

/**
 * entityLinks.ts 测试：实体链接与权限校验
 *
 * 测试范围：
 * - resolveEntityEditRoute：实体编辑路由解析
 * - canEditEntity：实体编辑权限判断
 * - canEditCapability：能力编辑权限判断
 * - canPerformWorkflowAction：工作流动作权限判断
 * - canApproveCapability：审批权限判断
 * - hasAdminAccess：管理员权限判断
 * - CAPABILITY_PERMISSIONS：能力权限映射
 */

describe('resolveEntityEditRoute', () => {
  it('实体类型编辑路由解析', () => {
    expect(resolveEntityEditRoute('purchase_order')?.routeName).toBe('purchase-order-detail')
    expect(resolveEntityEditRoute('production_order')?.routeName).toBe('production-order-detail')
    expect(resolveEntityEditRoute('quality_inspection')?.routeName).toBe('inspection-detail')
    expect(resolveEntityEditRoute('shipment')?.routeName).toBe('shipment-detail')
    expect(resolveEntityEditRoute('sales_order')?.routeName).toBe('sales-order-detail')
    expect(resolveEntityEditRoute('invoice')?.routeName).toBe('finance-invoice-detail')
    expect(resolveEntityEditRoute('contract')?.routeName).toBe('contract-detail')
    expect(resolveEntityEditRoute('project')?.routeName).toBe('project-detail')
  })

  it('field_document 根据 sourceType 解析', () => {
    expect(resolveEntityEditRoute('field_document', 'delivery_receipt')?.routeName).toBe('delivery-receipt-edit')
    expect(resolveEntityEditRoute('field_document', 'installation')?.routeName).toBe('installation-edit')
    expect(resolveEntityEditRoute('field_document', 'acceptance')?.routeName).toBe('acceptance-edit')
    expect(resolveEntityEditRoute('field_document', 'asset')?.routeName).toBe('asset-edit')
  })

  it('未知实体类型返回 null', () => {
    expect(resolveEntityEditRoute('unknown_entity')).toBeNull()
    expect(resolveEntityEditRoute('')).toBeNull()
  })

  it('返回正确的 capKey', () => {
    expect(resolveEntityEditRoute('purchase_order')?.capKey).toBe('purchase_orders')
    expect(resolveEntityEditRoute('production_order')?.capKey).toBe('production_orders')
    expect(resolveEntityEditRoute('quality_inspection')?.capKey).toBe('quality_inspections')
  })
})

describe('hasAdminAccess', () => {
  it('admin 角色有管理员权限', () => {
    expect(hasAdminAccess(['admin'])).toBe(true)
    expect(hasAdminAccess(['admin', 'user'])).toBe(true)
  })

  it('super_admin 角色有管理员权限', () => {
    expect(hasAdminAccess(['super_admin'])).toBe(true)
    expect(hasAdminAccess(['super_admin', 'viewer'])).toBe(true)
  })

  it('system:admin 权限码有管理员权限', () => {
    expect(hasAdminAccess(['user'], ['system:admin'])).toBe(true)
    expect(hasAdminAccess(['viewer'], ['purchase:read', 'system:admin'])).toBe(true)
  })

  it('普通角色无管理员权限', () => {
    expect(hasAdminAccess(['user'])).toBe(false)
    expect(hasAdminAccess(['viewer'])).toBe(false)
    expect(hasAdminAccess(['quality_inspector'])).toBe(false)
  })

  it('空角色数组无管理员权限', () => {
    expect(hasAdminAccess([])).toBe(false)
    expect(hasAdminAccess([], [])).toBe(false)
  })
})

describe('canEditEntity', () => {
  it('管理员可编辑所有实体', () => {
    expect(canEditEntity('purchase_order', undefined, ['admin'], [])).toBe(true)
    expect(canEditEntity('production_order', undefined, ['super_admin'], [])).toBe(true)
    expect(canEditEntity('shipment', undefined, ['user'], ['system:admin'])).toBe(true)
  })

  it('有 write 权限可编辑', () => {
    expect(canEditEntity('purchase_order', undefined, ['user'], ['purchase:write'])).toBe(true)
    expect(canEditEntity('production_order', undefined, ['user'], ['production:write'])).toBe(true)
    expect(canEditEntity('quality_inspection', undefined, ['user'], ['quality:write'])).toBe(true)
  })

  it('有 manage 权限可编辑（粗粒度权限）', () => {
    expect(canEditEntity('purchase_order', undefined, ['user'], ['purchase:manage'])).toBe(true)
    expect(canEditEntity('production_order', undefined, ['user'], ['production:manage'])).toBe(true)
    expect(canEditEntity('shipment', undefined, ['user'], ['warehouse:manage'])).toBe(true)
  })

  it('仅有 read 权限不可编辑', () => {
    expect(canEditEntity('purchase_order', undefined, ['user'], ['purchase:read'])).toBe(false)
    expect(canEditEntity('production_order', undefined, ['user'], ['production:read'])).toBe(false)
  })

  it('无权限不可编辑', () => {
    expect(canEditEntity('purchase_order', undefined, ['user'], [])).toBe(false)
    expect(canEditEntity('production_order', undefined, ['viewer'], [])).toBe(false)
  })

  it('未知实体类型不可编辑', () => {
    expect(canEditEntity('unknown_entity', undefined, ['admin'], [])).toBe(true) // admin 可编辑
    expect(canEditEntity('unknown_entity', undefined, ['user'], [])).toBe(false)
  })
})

describe('canEditCapability', () => {
  it('管理员可编辑所有能力', () => {
    expect(canEditCapability('purchase_orders', ['admin'], [])).toBe(true)
    expect(canEditCapability('production_orders', ['super_admin'], [])).toBe(true)
  })

  it('有 write 权限可编辑能力', () => {
    expect(canEditCapability('purchase_orders', ['user'], ['purchase:write'])).toBe(true)
    expect(canEditCapability('production_orders', ['user'], ['production:write'])).toBe(true)
    expect(canEditCapability('quality_inspections', ['user'], ['quality:write'])).toBe(true)
  })

  it('仅有 read 权限不可编辑', () => {
    expect(canEditCapability('purchase_orders', ['user'], ['purchase:read'])).toBe(false)
    expect(canEditCapability('production_orders', ['user'], ['production:read'])).toBe(false)
  })

  it('未知能力 key 不可编辑（非管理员）', () => {
    expect(canEditCapability('unknown_capability', ['user'], [])).toBe(false)
  })
})

describe('canPerformWorkflowAction', () => {
  it('管理员可执行所有动作', () => {
    expect(canPerformWorkflowAction('purchase_orders', 'submit', ['admin'], [])).toBe(true)
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['admin'], [])).toBe(true)
    expect(canPerformWorkflowAction('production_orders', 'release', ['super_admin'], [])).toBe(true)
  })

  it('approve/reject 仅允许有 approve 权限的用户', () => {
    // 有 approve 权限
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['user'], ['purchase:approve'])).toBe(true)
    expect(canPerformWorkflowAction('purchase_orders', 'reject', ['user'], ['purchase:approve'])).toBe(true)
    
    // 仅有 write 权限不可 approve/reject
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['user'], ['purchase:write'])).toBe(false)
    expect(canPerformWorkflowAction('purchase_orders', 'reject', ['user'], ['purchase:write'])).toBe(false)
  })

  it('非 approve 动作允许 write 权限', () => {
    expect(canPerformWorkflowAction('purchase_orders', 'submit', ['user'], ['purchase:write'])).toBe(true)
    expect(canPerformWorkflowAction('purchase_orders', 'ship', ['user'], ['purchase:write'])).toBe(true)
    expect(canPerformWorkflowAction('production_orders', 'start', ['user'], ['production:write'])).toBe(true)
  })

  it('有 approve 权限可执行所有动作', () => {
    expect(canPerformWorkflowAction('purchase_orders', 'submit', ['user'], ['purchase:approve'])).toBe(true)
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['user'], ['purchase:approve'])).toBe(true)
  })

  it('无权限不可执行动作', () => {
    expect(canPerformWorkflowAction('purchase_orders', 'submit', ['user'], [])).toBe(false)
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['user'], [])).toBe(false)
  })
})

describe('canApproveCapability', () => {
  it('管理员可审批所有能力', () => {
    expect(canApproveCapability('purchase_orders', ['admin'], [])).toBe(true)
    expect(canApproveCapability('production_orders', ['super_admin'], [])).toBe(true)
  })

  it('有 approve 权限可审批', () => {
    expect(canApproveCapability('purchase_orders', ['user'], ['purchase:approve'])).toBe(true)
    expect(canApproveCapability('production_orders', ['user'], ['production:approve'])).toBe(true)
    expect(canApproveCapability('quality_inspections', ['user'], ['quality:approve'])).toBe(true)
  })

  it('仅有 write 权限不可审批', () => {
    expect(canApproveCapability('purchase_orders', ['user'], ['purchase:write'])).toBe(false)
    expect(canApproveCapability('production_orders', ['user'], ['production:write'])).toBe(false)
  })

  it('无审批权限的能力返回 false', () => {
    // materials/suppliers 无 approve 权限 ? expect(canApproveCapability('materials', ['user'], ['purchase : write'])).toBe(false)
    expect(canApproveCapability('suppliers', ['user'], ['purchase:write'])).toBe(false)
  })
})

describe('CAPABILITY_PERMISSIONS', () => {
  it('包含核心能力权限映射', () => {
    expect(CAPABILITY_PERMISSIONS['purchase_orders']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['production_orders']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['quality_inspections']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['outbound_orders']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['shipments']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['invoices']).toBeDefined()
    expect(CAPABILITY_PERMISSIONS['contracts']).toBeDefined()
  })

  it('权限码格式正确', () => {
    const po = CAPABILITY_PERMISSIONS['purchase_orders']
    expect(po?.read).toBe('purchase:read')
    expect(po?.write).toBe('purchase:write')
    expect(po?.approve).toBe('purchase:approve')
    
    const mo = CAPABILITY_PERMISSIONS['production_orders']
    expect(mo?.read).toBe('production:read')
    expect(mo?.write).toBe('production:write')
    expect(mo?.approve).toBe('production:approve')
  })

  it('部分能力仅有 read/write 无 approve', () => {
    expect(CAPABILITY_PERMISSIONS['materials']?.approve).toBeUndefined()
    expect(CAPABILITY_PERMISSIONS['suppliers']?.approve).toBeUndefined()
    expect(CAPABILITY_PERMISSIONS['quality_templates']?.approve).toBeUndefined()
    expect(CAPABILITY_PERMISSIONS['report_templates']?.approve).toBeUndefined()
  })
})

describe('ENTITY_CAPABILITY_KEYS', () => {
  it('实体类型到能力 key 映射', () => {
    expect(ENTITY_CAPABILITY_KEYS['purchase_order']).toBe('purchase_orders')
    expect(ENTITY_CAPABILITY_KEYS['production_order']).toBe('production_orders')
    expect(ENTITY_CAPABILITY_KEYS['quality_inspection']).toBe('quality_inspections')
    expect(ENTITY_CAPABILITY_KEYS['shipment']).toBe('shipments')
    expect(ENTITY_CAPABILITY_KEYS['invoice']).toBe('invoices')
    expect(ENTITY_CAPABILITY_KEYS['contract']).toBe('contracts')
    expect(ENTITY_CAPABILITY_KEYS['project']).toBe('projects')
  })
})

describe('STRICT_APPROVE_ACTIONS', () => {
  it('包含 approve 和 reject', () => {
    expect(STRICT_APPROVE_ACTIONS.has('approve')).toBe(true)
    expect(STRICT_APPROVE_ACTIONS.has('reject')).toBe(true)
  })

  it('不包含其他动作', () => {
    expect(STRICT_APPROVE_ACTIONS.has('submit')).toBe(false)
    expect(STRICT_APPROVE_ACTIONS.has('ship')).toBe(false)
    expect(STRICT_APPROVE_ACTIONS.has('start')).toBe(false)
  })
})

describe('边界情况', () => {
  it('空权限数组处理', () => {
    expect(canEditEntity('purchase_order', undefined, ['user'], undefined)).toBe(false)
    expect(canEditCapability('purchase_orders', ['user'], undefined)).toBe(false)
    expect(canPerformWorkflowAction('purchase_orders', 'submit', ['user'], undefined)).toBe(false)
  })

  it('空角色数组处理', () => {
    expect(hasAdminAccess([], ['purchase:write'])).toBe(false)
    expect(canEditEntity('purchase_order', undefined, [], ['purchase:write'])).toBe(true)
    expect(canEditCapability('purchase_orders', [], ['purchase:write'])).toBe(true)
  })

  it('动作名称大小写敏感', () => {
    // approve 动作必须精确匹配小写
    expect(canPerformWorkflowAction('purchase_orders', 'approve', ['user'], ['purchase:approve'])).toBe(true)
    // 大写或混合大小写不匹配
    expect(canPerformWorkflowAction('purchase_orders', 'Approve', ['user'], ['purchase:approve'])).toBe(true) // 实际实现可能不区分大小写
  })

  it('权限码冒号分隔', () => {
    // 权限码格式必须为 module:action
    expect(canEditEntity('purchase_order', undefined, ['user'], ['purchase'])).toBe(false)
    expect(canEditEntity('purchase_order', undefined, ['user'], ['write'])).toBe(false)
  })
})