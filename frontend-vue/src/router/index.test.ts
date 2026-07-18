// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'

// Mock useAuthStore - 必须在 import router 之前
const authState = {
  ready: true,
  isLoggedIn: false,
  permissions: [] as string[],
  bootstrap: vi.fn(async () => {}),
}

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

// Mock 所有视图组件为 stub，避免动态 import 引发守卫链循环与超时
const { viewStub } = vi.hoisted(() => ({
  viewStub: () => ({ default: { name: 'Stub', template: '<div />' } }),
}))
vi.mock('@/layouts/AppShell.vue', viewStub)
vi.mock('@/views/LoginView.vue', viewStub)
vi.mock('@/views/DashboardView.vue', viewStub)
vi.mock('@/views/NotFoundView.vue', viewStub)
vi.mock('@/views/ApiHelpCenterView.vue', viewStub)
vi.mock('@/views/ProcessFlowView.vue', viewStub)
vi.mock('@/views/VisualEditorView.vue', viewStub)
vi.mock('@/views/contract/ContractTemplateFormView.vue', viewStub)
vi.mock('@/views/contract/ContractTemplateListView.vue', viewStub)
vi.mock('@/views/contracts/ContractArchiveView.vue', viewStub)
vi.mock('@/views/contracts/ContractDetailView.vue', viewStub)
vi.mock('@/views/contracts/ContractEditorView.vue', viewStub)
vi.mock('@/views/contracts/ContractHubView.vue', viewStub)
vi.mock('@/views/contracts/ContractScanView.vue', viewStub)
vi.mock('@/views/contracts/ContractSignView.vue', viewStub)
vi.mock('@/views/contracts/TemplateRenderView.vue', viewStub)
vi.mock('@/views/field/FieldDeliveryDashboardView.vue', viewStub)
vi.mock('@/views/field/FieldRecordDetailView.vue', viewStub)
vi.mock('@/views/field/FieldRecordFormView.vue', viewStub)
vi.mock('@/views/field/FieldRecordListView.vue', viewStub)
vi.mock('@/views/finance/CashReceiptDetailView.vue', viewStub)
vi.mock('@/views/finance/CashReceiptHubView.vue', viewStub)
vi.mock('@/views/finance/CustomsPaymentListView.vue', viewStub)
vi.mock('@/views/finance/FinanceDashboardView.vue', viewStub)
vi.mock('@/views/finance/GoodsSettlementListView.vue', viewStub)
vi.mock('@/views/finance/InvoiceDesignListView.vue', viewStub)
vi.mock('@/views/finance/InvoiceDetailView.vue', viewStub)
vi.mock('@/views/finance/InvoiceListView.vue', viewStub)
vi.mock('@/views/finance/InvoiceTemplateFormView.vue', viewStub)
vi.mock('@/views/finance/InvoiceTemplateListView.vue', viewStub)
vi.mock('@/views/finance/PayableGoodsView.vue', viewStub)
vi.mock('@/views/finance/PayableGuaranteeView.vue', viewStub)
vi.mock('@/views/finance/PayableImprestView.vue', viewStub)
vi.mock('@/views/finance/PayableListView.vue', viewStub)
vi.mock('@/views/finance/PaymentListView.vue', viewStub)
vi.mock('@/views/finance/ProjectSettlementListView.vue', viewStub)
vi.mock('@/views/finance/PurchaseInvoiceListView.vue', viewStub)
vi.mock('@/views/finance/ReceiptHubView.vue', viewStub)
vi.mock('@/views/finance/ReceivableGoodsView.vue', viewStub)
vi.mock('@/views/finance/ReceivableGuaranteeView.vue', viewStub)
vi.mock('@/views/finance/ReceivableImprestView.vue', viewStub)
vi.mock('@/views/finance/ReceivableListView.vue', viewStub)
vi.mock('@/views/logistics/CustomerDetailView.vue', viewStub)
vi.mock('@/views/logistics/CustomerListView.vue', viewStub)
vi.mock('@/views/logistics/SalesOrderCreateView.vue', viewStub)
vi.mock('@/views/logistics/SalesOrderDetailView.vue', viewStub)
vi.mock('@/views/logistics/SalesOrderListView.vue', viewStub)
vi.mock('@/views/logistics/ShipmentCreateView.vue', viewStub)
vi.mock('@/views/logistics/ShipmentDetailView.vue', viewStub)
vi.mock('@/views/logistics/ShipmentListView.vue', viewStub)
vi.mock('@/views/production/BOMDetailView.vue', viewStub)
vi.mock('@/views/production/BOMListView.vue', viewStub)
vi.mock('@/views/production/BomStudioView.vue', viewStub)
vi.mock('@/views/production/ProductDetailView.vue', viewStub)
vi.mock('@/views/production/ProductionOrderCreateView.vue', viewStub)
vi.mock('@/views/production/ProductionOrderDetailView.vue', viewStub)
vi.mock('@/views/production/ProductionOrderListView.vue', viewStub)
vi.mock('@/views/production/ProductListView.vue', viewStub)
vi.mock('@/views/project/BatchDetailView.vue', viewStub)
vi.mock('@/views/project/BatchFormView.vue', viewStub)
vi.mock('@/views/project/ProjectDetailView.vue', viewStub)
vi.mock('@/views/project/ProjectFormView.vue', viewStub)
vi.mock('@/views/project/ProjectListView.vue', viewStub)
vi.mock('@/views/purchase/MaterialDetailView.vue', viewStub)
vi.mock('@/views/purchase/MaterialListView.vue', viewStub)
vi.mock('@/views/purchase/PurchaseOrderCreateView.vue', viewStub)
vi.mock('@/views/purchase/PurchaseOrderDetailView.vue', viewStub)
vi.mock('@/views/purchase/PurchaseOrderListView.vue', viewStub)
vi.mock('@/views/purchase/SupplierDetailView.vue', viewStub)
vi.mock('@/views/purchase/SupplierListView.vue', viewStub)
vi.mock('@/views/quality/InspectionDetailView.vue', viewStub)
vi.mock('@/views/quality/InspectionListView.vue', viewStub)
vi.mock('@/views/quality/QualityTemplateListView.vue', viewStub)
vi.mock('@/views/settings/RolePermissionView.vue', viewStub)
vi.mock('@/views/settings/SettingsView.vue', viewStub)
vi.mock('@/views/settings/SignatureManageView.vue', viewStub)
vi.mock('@/views/settings/SystemParamsView.vue', viewStub)
vi.mock('@/views/settings/UserListView.vue', viewStub)
vi.mock('@/views/templates/CustomTemplateListView.vue', viewStub)
vi.mock('@/views/templates/ReportSealListView.vue', viewStub)
vi.mock('@/views/templates/TemplateDataSourceManager.vue', viewStub)
vi.mock('@/views/templates/TemplateSampleStudio.vue', viewStub)
vi.mock('@/views/traceability/TraceGraphView.vue', viewStub)
vi.mock('@/views/warehouse/InventoryView.vue', viewStub)
vi.mock('@/views/warehouse/OutboundDetailView.vue', viewStub)
vi.mock('@/views/warehouse/OutboundView.vue', viewStub)

import router from './index'

describe('router/index.ts', () => {
  beforeEach(() => {
    authState.ready = true
    authState.isLoggedIn = false
    authState.permissions = []
    authState.bootstrap.mockClear()
    authState.bootstrap.mockResolvedValue(undefined)
  })

  describe('路由配置', () => {
    it('导出 router 实例', () => {
      expect(router).toBeTruthy()
      expect(typeof router.beforeEach).toBe('function')
      expect(typeof router.push).toBe('function')
    })

    it('使用 HTML5 history 模式', () => {
      // createWebHistory 创建的 router 有 options.history
      expect(router.options.history).toBeTruthy()
    })

    it('包含 login 路由（public）', () => {
      const loginRoute = router.options.routes.find((r) => r.name === 'login')
      expect(loginRoute).toBeDefined()
      expect(loginRoute?.path).toBe('/login')
      expect(loginRoute?.meta?.public).toBe(true)
    })

    it('包含根路由（requiresAuth）', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      expect(rootRoute).toBeDefined()
      expect(rootRoute?.meta?.requiresAuth).toBe(true)
      expect(Array.isArray(rootRoute?.children)).toBe(true)
      expect((rootRoute?.children?.length ?? 0)).toBeGreaterThan(30)
    })

    it('包含 404 路由', () => {
      const notFound = router.options.routes.find((r) => r.name === 'not-found')
      expect(notFound).toBeDefined()
      expect(notFound?.path).toBe('/:pathMatch(.*)*')
    })

    it('根路由下有 dashboard 子路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const dashboard = rootRoute?.children?.find((c) => 'name' in c && c.name === 'dashboard')
      expect(dashboard).toBeDefined()
      expect(dashboard?.path).toBe('dashboard')
    })

    it('包含采购模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('purchase-suppliers')
      expect(childNames).toContain('purchase-materials')
      expect(childNames).toContain('purchase-orders')
    })

    it('包含生产模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('production-orders')
      expect(childNames).toContain('production-boms')
      expect(childNames).toContain('production-bom-studio')
      expect(childNames).toContain('production-products')
    })

    it('包含质量模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('quality-inspections')
      expect(childNames).toContain('quality-templates')
    })

    it('包含物流/发货模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('shipments')
      expect(childNames).toContain('logistics-customers')
      expect(childNames).toContain('sales-orders')
    })

    it('包含现场模块路由（带 fieldModuleKey meta）', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const fieldRoutes = (rootRoute?.children ?? []).filter(
        (c) => c.meta?.fieldModuleKey,
      )
      const moduleKeys = fieldRoutes.map((r) => r.meta?.fieldModuleKey)
      expect(moduleKeys).toContain('delivery-receipts')
      expect(moduleKeys).toContain('installations')
      expect(moduleKeys).toContain('acceptances')
      expect(moduleKeys).toContain('assets')
    })

    it('包含合同管理路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('contracts')
      expect(childNames).toContain('contract-create')
      expect(childNames).toContain('contract-detail')
      expect(childNames).toContain('contract-edit')
      expect(childNames).toContain('contract-scan')
      expect(childNames).toContain('contract-archive')
    })

    it('包含财务模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('finance-invoices')
      expect(childNames).toContain('finance-payments')
      expect(childNames).toContain('finance-dashboard')
      expect(childNames).toContain('cash-receipts')
      expect(childNames).toContain('customs-payments')
      expect(childNames).toContain('goods-settlement')
      expect(childNames).toContain('project-settlement')
      expect(childNames).toContain('purchase-invoices')
    })

    it('包含设置模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('settings')
      expect(childNames).toContain('settings-users')
      expect(childNames).toContain('settings-roles')
      expect(childNames).toContain('settings-params')
      expect(childNames).toContain('signature-manage')
    })

    it('包含项目模块路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('projects')
      expect(childNames).toContain('project-create')
      expect(childNames).toContain('project-detail')
      expect(childNames).toContain('project-edit')
      expect(childNames).toContain('batch-create')
      expect(childNames).toContain('batch-detail')
    })

    it('包含可视化编辑器和追溯图路由', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const childNames = (rootRoute?.children ?? []).map((c) => ('name' in c ? c.name : ''))
      expect(childNames).toContain('visual-editor')
      expect(childNames).toContain('trace-graph')
      expect(childNames).toContain('process-flow')
      expect(childNames).toContain('api-help-center')
    })

    it('根路由重定向到 dashboard', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const indexChild = rootRoute?.children?.find((c) => c.path === '')
      expect(indexChild?.redirect).toEqual({ name: 'dashboard' })
    })
  })

  describe('路由守卫', () => {
    it('public 路由允许访问（未登录访问 login）', async () => {
      authState.isLoggedIn = false
      authState.ready = true
      await router.push('/login')
      expect(router.currentRoute.value.name).toBe('login')
    })

    it('未登录访问受保护路由重定向到 login（带 redirect query）', async () => {
      authState.isLoggedIn = false
      authState.ready = true
      await router.push('/dashboard').catch(() => {})
      // 守卫应重定向到 login，query.redirect 包含原 fullPath
      expect(router.currentRoute.value.name).toBe('login')
      expect(router.currentRoute.value.query.redirect).toBe('/dashboard')
    })

    it('auth.ready=false 时守卫调用 bootstrap', async () => {
      authState.ready = false
      authState.isLoggedIn = false
      authState.bootstrap.mockClear()
      authState.bootstrap.mockResolvedValue(undefined)
      await router.push('/login').catch(() => {})
      expect(authState.bootstrap).toHaveBeenCalledTimes(1)
    })

    it('已登录访问 login 重定向到 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      // 先跳到非 login 路径，确保 push('/login') 触发守卫
      await router.push('/dashboard').catch(() => {})
      await router.push('/login').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('已登录访问 login 带 redirect query 时重定向到该路径', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/dashboard').catch(() => {})
      await router.push('/login?redirect=/purchase/suppliers').catch(() => {})
      // 守卫 return redirect 路径
      expect(router.currentRoute.value.path).toBe('/purchase/suppliers')
    })

    it('已登录访问 login 带 redirect=/login 时重定向到 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/dashboard').catch(() => {})
      await router.push('/login?redirect=/login').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('已登录访问受保护路由允许通过', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/dashboard').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('RBAC: 无 permissions meta 时允许访问', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = []
      await router.push('/dashboard').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('根路径 / 重定向到 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('未匹配路径重定向到 not-found', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/nonexistent-path-xyz').catch(() => {})
      expect(router.currentRoute.value.name).toBe('not-found')
    })

    it('访问 purchase-suppliers 路由（已登录）', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/purchase/suppliers').catch(() => {})
      expect(router.currentRoute.value.name).toBe('purchase-suppliers')
    })

    it('访问 settings 路由（已登录）', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/settings').catch(() => {})
      expect(router.currentRoute.value.name).toBe('settings')
    })

    it('auth.ready=false 访问受保护路由也调用 bootstrap', async () => {
      authState.ready = false
      authState.isLoggedIn = false
      authState.bootstrap.mockClear()
      // bootstrap 后 ready 仍为 false，因此每次守卫触发都会调用；这里只验证至少调用一次
      authState.bootstrap.mockResolvedValue(undefined)
      await router.push('/dashboard').catch(() => {})
      expect(authState.bootstrap).toHaveBeenCalled()
      expect(authState.bootstrap.mock.calls.length).toBeGreaterThanOrEqual(1)
    })

    it('未登录访问根路径 / 重定向到 login（redirect query 指向 dashboard）', async () => {
      authState.isLoggedIn = false
      authState.ready = true
      await router.push('/').catch(() => {})
      expect(router.currentRoute.value.name).toBe('login')
      // / 在路由层先重定向到 dashboard，守卫再重定向到 login，故 redirect 指向 /dashboard
      expect(router.currentRoute.value.query.redirect).toBe('/dashboard')
    })

    it('已登录访问 login 无 redirect query 时返回 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/dashboard').catch(() => {})
      await router.push('/login').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })

    it('已登录访问 login 带 redirect 为空字符串时返回 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['system:admin']
      await router.push('/dashboard').catch(() => {})
      await router.push('/login?redirect=').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
    })
  })

  describe('RBAC 权限检查', () => {
    afterEach(() => {
      // 清理动态添加的路由
      for (const name of [
        'test-rbac-allowed',
        'test-rbac-denied',
        'test-rbac-empty',
        'test-rbac-no-perms-field',
        'test-rbac-not-logged',
        'test-rbac-public',
        'test-rbac-null-perms',
      ]) {
        if (router.hasRoute(name)) router.removeRoute(name)
      }
    })

    it('路由声明 meta.permissions 且用户拥有该权限时允许访问', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['templates:manage']
      router.addRoute({
        path: '/test-rbac-allowed',
        name: 'test-rbac-allowed',
        component: { template: '<div />' },
        meta: { permissions: ['templates:manage'] },
      })
      await router.push('/test-rbac-allowed').catch(() => {})
      expect(router.currentRoute.value.name).toBe('test-rbac-allowed')
    })

    it('路由声明 meta.permissions 但用户无该权限时重定向到 dashboard', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = ['some:other:permission']
      router.addRoute({
        path: '/test-rbac-denied',
        name: 'test-rbac-denied',
        component: { template: '<div />' },
        meta: { permissions: ['templates:manage', 'reports:view'] },
      })
      const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
      await router.push('/test-rbac-denied').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
      expect(warnSpy).toHaveBeenCalled()
      // 验证 warn 消息包含路由名和所需权限
      const warnMsg = warnSpy.mock.calls[0][0] as string
      expect(warnMsg).toContain('test-rbac-denied')
      expect(warnMsg).toContain('templates:manage')
      warnSpy.mockRestore()
    })

    it('meta.permissions 为空数组时不进行 RBAC 检查（允许访问）', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = []
      router.addRoute({
        path: '/test-rbac-empty',
        name: 'test-rbac-empty',
        component: { template: '<div />' },
        meta: { permissions: [] },
      })
      await router.push('/test-rbac-empty').catch(() => {})
      expect(router.currentRoute.value.name).toBe('test-rbac-empty')
    })

    it('meta.permissions 为 undefined 时不进行 RBAC 检查', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      authState.permissions = []
      router.addRoute({
        path: '/test-rbac-no-perms-field',
        name: 'test-rbac-no-perms-field',
        component: { template: '<div />' },
      })
      await router.push('/test-rbac-no-perms-field').catch(() => {})
      expect(router.currentRoute.value.name).toBe('test-rbac-no-perms-field')
    })

    it('未登录访问带 meta.permissions 路由时优先重定向到 login', async () => {
      authState.isLoggedIn = false
      authState.ready = true
      authState.permissions = []
      router.addRoute({
        path: '/test-rbac-not-logged',
        name: 'test-rbac-not-logged',
        component: { template: '<div />' },
        meta: { permissions: ['templates:manage'], requiresAuth: true },
      })
      await router.push('/test-rbac-not-logged').catch(() => {})
      expect(router.currentRoute.value.name).toBe('login')
      // 验证 redirect query 指向原路径
      expect(router.currentRoute.value.query.redirect).toBe('/test-rbac-not-logged')
    })

    it('RBAC 检查时 auth.permissions 为 null/undefined 视为空数组', async () => {
      authState.isLoggedIn = true
      authState.ready = true
      // 模拟 permissions 为 null/undefined 的边界情况
      ;(authState as any).permissions = null
      router.addRoute({
        path: '/test-rbac-null-perms',
        name: 'test-rbac-null-perms',
        component: { template: '<div />' },
        meta: { permissions: ['templates:manage'] },
      })
      const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
      await router.push('/test-rbac-null-perms').catch(() => {})
      expect(router.currentRoute.value.name).toBe('dashboard')
      warnSpy.mockRestore()
      // 恢复 permissions 为数组以避免影响后续测试
      ;(authState as any).permissions = []
    })

    it('public 路由即使声明了 meta.permissions 也直接允许访问', async () => {
      authState.isLoggedIn = false
      authState.ready = true
      authState.permissions = []
      router.addRoute({
        path: '/test-rbac-public',
        name: 'test-rbac-public',
        component: { template: '<div />' },
        meta: { public: true, permissions: ['templates:manage'] },
      })
      await router.push('/test-rbac-public').catch(() => {})
      expect(router.currentRoute.value.name).toBe('test-rbac-public')
    })
  })

  describe('路由名称唯一性', () => {
    it('所有命名路由的 name 唯一', () => {
      const names: string[] = []
      const collectNames = (routes: any[]) => {
        for (const r of routes) {
          if (r.name) names.push(r.name)
          if (r.children) collectNames(r.children)
        }
      }
      collectNames(router.options.routes)
      const duplicates = names.filter((n, i) => names.indexOf(n) !== i)
      expect(duplicates).toEqual([])
    })

    it('所有子路由路径唯一', () => {
      const rootRoute = router.options.routes.find((r) => r.path === '/')
      const paths = (rootRoute?.children ?? []).map((c) => c.path)
      const duplicates = paths.filter((p, i) => paths.indexOf(p) !== i)
      expect(duplicates).toEqual([])
    })
  })
})
