import { describe, expect, it, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import { useEntityPermission } from './useEntityPermission'

const mockLocalStorage = () => {
  let store: Record<string, string> = {}
  return {
    getItem: vi.fn((key: string) => store[key] ?? null),
    setItem: vi.fn((key: string, value: string) => { store[key] = value }),
    removeItem: vi.fn((key: string) => { delete store[key] }),
    clear: () => { store = {} },
    getStore: () => store,
  }
}

describe('useEntityPermission', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const localStorageMock = mockLocalStorage()
    vi.stubGlobal('localStorage', localStorageMock)
    setActivePinia(createPinia())
  })

  describe('admin 权限绕过', () => {
    it('admin 角色拥有所有编辑权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['admin'], permissions: [] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(true)
    })

    it('super_admin 角色拥有所有编辑权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['super_admin'], permissions: [] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('production_order')).toBe(true)
    })

    it('system:admin 权限拥有所有编辑权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['system:admin'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('quality_inspection')).toBe(true)
    })

    it('admin 拥有审批权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['admin'], permissions: [] } as any
      const { canApprove } = useEntityPermission()
      expect(canApprove('purchase_orders')).toBe(true)
    })
  })

  describe('canEdit 权限校验', () => {
    it('有 write 权限时返回 true', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(true)
    })

    it('有 manage 权限时返回 true', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:manage'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(true)
    })

    it('只有 read 权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:read'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(false)
    })

    it('无权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: [] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(false)
    })

    it('未知实体类型返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('unknown_entity')).toBe(false)
    })

    it('field_document 类型配合 sourceType 返回正确权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['warehouse:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('field_document', 'delivery_receipt')).toBe(true)
    })
  })

  describe('canEditCapability 权限校验', () => {
    it('有 write 权限时返回 true', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['quality:write'] } as any
      const { canEditCapability } = useEntityPermission()
      expect(canEditCapability('quality_inspections')).toBe(true)
    })

    it('无权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: [] } as any
      const { canEditCapability } = useEntityPermission()
      expect(canEditCapability('quality_inspections')).toBe(false)
    })
  })

  describe('canWorkflowAction 权限校验', () => {
    it('approve 动作需要 approve 权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:approve'] } as any
      const { canWorkflowAction } = useEntityPermission()
      expect(canWorkflowAction('purchase_orders', 'approve')).toBe(true)
    })

    it('reject 动作需要 approve 权限', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['purchase:approve'] } as any
      const { canWorkflowAction } = useEntityPermission()
      expect(canWorkflowAction('purchase_orders', 'reject')).toBe(true)
    })

    it('普通动作有 write 权限即可', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['production:write'] } as any
      const { canWorkflowAction } = useEntityPermission()
      expect(canWorkflowAction('production_orders', 'start')).toBe(true)
    })

    it('无权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: [] } as any
      const { canWorkflowAction } = useEntityPermission()
      expect(canWorkflowAction('purchase_orders', 'approve')).toBe(false)
    })
  })

  describe('canApprove 权限校验', () => {
    it('有 approve 权限时返回 true', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['quality:approve'] } as any
      const { canApprove } = useEntityPermission()
      expect(canApprove('quality_inspections')).toBe(true)
    })

    it('无 approve 权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: ['quality:write'] } as any
      const { canApprove } = useEntityPermission()
      expect(canApprove('quality_inspections')).toBe(false)
    })

    it('无权限时返回 false', () => {
      const auth = useAuthStore()
      auth.user = { roles: [], permissions: [] } as any
      const { canApprove } = useEntityPermission()
      expect(canApprove('quality_inspections')).toBe(false)
    })
  })

  describe('editRoute 路由解析', () => {
    it('返回采购订单编辑路由', () => {
      const { editRoute } = useEntityPermission()
      const route = editRoute('purchase_order')
      expect(route?.routeName).toBe('purchase-order-detail')
      expect(route?.capKey).toBe('purchase_orders')
    })

    it('返回生产订单编辑路由', () => {
      const { editRoute } = useEntityPermission()
      const route = editRoute('production_order')
      expect(route?.routeName).toBe('production-order-detail')
      expect(route?.capKey).toBe('production_orders')
    })

    it('未知实体类型返回 null', () => {
      const { editRoute } = useEntityPermission()
      const route = editRoute('unknown_entity')
      expect(route).toBeNull()
    })

    it('field_document 返回对应模块路由', () => {
      const { editRoute } = useEntityPermission()
      const route = editRoute('field_document', 'delivery_receipt')
      expect(route?.useEditRoute).toBe(true)
    })
  })

  describe('用户未登录时', () => {
    it('未登录用户无任何权限', () => {
      const auth = useAuthStore()
      auth.user = null
      const { canEdit, canEditCapability, canApprove, canWorkflowAction } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(false)
      expect(canEditCapability('purchase_orders')).toBe(false)
      expect(canApprove('purchase_orders')).toBe(false)
      expect(canWorkflowAction('purchase_orders', 'approve')).toBe(false)
    })

    it('未登录用户 roles 和 permissions 为空数组', () => {
      const auth = useAuthStore()
      auth.user = null
      const { roles, permissions } = useEntityPermission()
      expect(roles.value).toEqual([])
      expect(permissions.value).toEqual([])
    })
  })

  describe('业务场景覆盖', () => {
    it('采购人员编辑采购订单', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['purchaser'], permissions: ['purchase:read', 'purchase:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('purchase_order')).toBe(true)
    })

    it('质检员编辑检验记录', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['inspector'], permissions: ['quality:read', 'quality:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('quality_inspection')).toBe(true)
    })

    it('审批人员审批采购订单', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['approver'], permissions: ['purchase:approve'] } as any
      const { canApprove } = useEntityPermission()
      expect(canApprove('purchase_orders')).toBe(true)
    })

    it('仓库管理员编辑出库单', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['warehouse'], permissions: ['warehouse:read', 'warehouse:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('outbound_order')).toBe(true)
    })

    it('财务人员编辑发票', () => {
      const auth = useAuthStore()
      auth.user = { roles: ['finance'], permissions: ['purchase:read', 'purchase:write'] } as any
      const { canEdit } = useEntityPermission()
      expect(canEdit('invoice')).toBe(true)
    })
  })
})
