import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '@/stores/auth'



const router = createRouter({

  history: createWebHistory(),

  routes: [

    { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true } },

    {

      path: '/',

      component: () => import('@/layouts/AppShell.vue'),

      meta: { requiresAuth: true },

      children: [

        { path: '', redirect: { name: 'dashboard' } },
        { path: 'dashboard', name: 'dashboard', component: () => import('@/views/DashboardView.vue') },

        { path: 'purchase/suppliers', name: 'purchase-suppliers', component: () => import('@/views/purchase/SupplierListView.vue') },
        { path: 'purchase/suppliers/:id', name: 'purchase-supplier-detail', component: () => import('@/views/purchase/SupplierDetailView.vue') },
        { path: 'purchase/materials', name: 'purchase-materials', component: () => import('@/views/purchase/MaterialListView.vue') },
        { path: 'purchase/materials/:id', name: 'purchase-material-detail', component: () => import('@/views/purchase/MaterialDetailView.vue') },

        { path: 'purchase/orders', name: 'purchase-orders', component: () => import('@/views/purchase/PurchaseOrderListView.vue') },

        { path: 'purchase/orders/create', name: 'purchase-orders-create', component: () => import('@/views/purchase/PurchaseOrderCreateView.vue') },

        { path: 'purchase/orders/:id', name: 'purchase-order-detail', component: () => import('@/views/purchase/PurchaseOrderDetailView.vue') },

        { path: 'production/orders', name: 'production-orders', component: () => import('@/views/production/ProductionOrderListView.vue') },

        { path: 'production/orders/create', name: 'production-order-create', component: () => import('@/views/production/ProductionOrderCreateView.vue') },

        { path: 'production/orders/:id', name: 'production-order-detail', component: () => import('@/views/production/ProductionOrderDetailView.vue') },

        { path: 'production/boms', name: 'production-boms', component: () => import('@/views/production/BOMListView.vue') },
        { path: 'production/boms/:id', name: 'production-bom-detail', component: () => import('@/views/production/BOMDetailView.vue') },
        { path: 'production/bom-studio', name: 'production-bom-studio', component: () => import('@/views/production/BomStudioView.vue') },
        { path: 'production/bom-v2', name: 'production-bom-v2', component: () => import('@/views/production/BomV2View.vue'), meta: { title: '三级BOM管理 V2' } },
        { path: 'production/model-library', name: 'model-library', component: () => import('@/views/bom/components/studio/ModelLibraryView.vue'), meta: { title: '模型库' } },

        { path: 'quality/inspections', name: 'quality-inspections', component: () => import('@/views/quality/InspectionListView.vue') },

        { path: 'quality/inspections/:id', name: 'inspection-detail', component: () => import('@/views/quality/InspectionDetailView.vue') },

        { path: 'quality/templates', name: 'quality-templates', component: () => import('@/views/quality/QualityTemplateListView.vue') },

        { path: 'templates/reports', name: 'custom-templates', component: () => import('@/views/templates/CustomTemplateListView.vue') },
        { path: 'templates/seals', redirect: { name: 'signature-manage' } },
        { path: 'templates/data-sources', name: 'template-data-sources', component: () => import('@/views/templates/TemplateDataSourceManager.vue') },
        { path: 'templates/samples', name: 'template-samples', component: () => import('@/views/templates/TemplateSampleStudio.vue') },

        { path: 'visual-editor', name: 'visual-editor', component: () => import('@/views/VisualEditorView.vue') },
        { path: 'visual-editor/:type', name: 'visual-editor-type', component: () => import('@/views/VisualEditorView.vue') },

        { path: 'contract/templates', name: 'contract-template-list', component: () => import('@/views/contract/ContractTemplateListView.vue') },
        { path: 'contract/templates/create', name: 'contract-template-create', component: () => import('@/views/contract/ContractTemplateFormView.vue') },
        { path: 'contract/templates/:id', name: 'contract-template-detail', component: () => import('@/views/contract/ContractTemplateFormView.vue'), meta: { view: true } },
        { path: 'contract/templates/:id/edit', name: 'contract-template-edit', component: () => import('@/views/contract/ContractTemplateFormView.vue'), meta: { edit: true } },
        { path: 'contracts/create-from-template', name: 'contract-create-from-template', component: () => import('@/views/contracts/ContractDetailView.vue') },

        { path: 'warehouse/inventory', name: 'warehouse-inventory', component: () => import('@/views/warehouse/InventoryView.vue') },

        { path: 'warehouse/outbound', name: 'warehouse-outbound', component: () => import('@/views/warehouse/OutboundView.vue') },

        { path: 'warehouse/outbound/:id', name: 'warehouse-outbound-detail', component: () => import('@/views/warehouse/OutboundDetailView.vue') },

        { path: 'logistics/shipments', name: 'shipments', component: () => import('@/views/logistics/ShipmentListView.vue') },

        { path: 'logistics/customers', name: 'logistics-customers', component: () => import('@/views/logistics/CustomerListView.vue') },
        { path: 'logistics/customers/:id', name: 'logistics-customer-detail', component: () => import('@/views/logistics/CustomerDetailView.vue') },

        { path: 'logistics/sales-orders', name: 'sales-orders', component: () => import('@/views/logistics/SalesOrderListView.vue') },

        { path: 'logistics/sales-orders/create', name: 'sales-orders-create', component: () => import('@/views/logistics/SalesOrderCreateView.vue') },

        { path: 'logistics/sales-orders/:id', name: 'sales-order-detail', component: () => import('@/views/logistics/SalesOrderDetailView.vue') },

        {
          path: 'logistics/receipts',
          name: 'delivery-receipts',
          component: () => import('@/views/field/FieldRecordListView.vue'),
          meta: { fieldModuleKey: 'delivery-receipts' },
        },
        {
          path: 'logistics/receipts/create',
          name: 'delivery-receipt-create',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'delivery-receipts' },
        },
        {
          path: 'logistics/receipts/:id',
          name: 'delivery-receipt-detail',
          component: () => import('@/views/field/FieldRecordDetailView.vue'),
          meta: { fieldModuleKey: 'delivery-receipts' },
        },
        {
          path: 'logistics/receipts/:id/edit',
          name: 'delivery-receipt-edit',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'delivery-receipts', edit: true },
        },

        {
          path: 'field/installations',
          name: 'installations',
          component: () => import('@/views/field/FieldRecordListView.vue'),
          meta: { fieldModuleKey: 'installations' },
        },
        {
          path: 'field/installations/create',
          name: 'installation-create',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'installations' },
        },
        {
          path: 'field/installations/:id',
          name: 'installation-detail',
          component: () => import('@/views/field/FieldRecordDetailView.vue'),
          meta: { fieldModuleKey: 'installations' },
        },
        {
          path: 'field/installations/:id/edit',
          name: 'installation-edit',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'installations', edit: true },
        },

        {
          path: 'field/acceptances',
          name: 'acceptances',
          component: () => import('@/views/field/FieldRecordListView.vue'),
          meta: { fieldModuleKey: 'acceptances' },
        },
        {
          path: 'field/acceptances/create',
          name: 'acceptance-create',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'acceptances' },
        },
        {
          path: 'field/acceptances/:id',
          name: 'acceptance-detail',
          component: () => import('@/views/field/FieldRecordDetailView.vue'),
          meta: { fieldModuleKey: 'acceptances' },
        },
        {
          path: 'field/acceptances/:id/edit',
          name: 'acceptance-edit',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'acceptances', edit: true },
        },

        {
          path: 'assets',
          name: 'assets',
          component: () => import('@/views/field/FieldRecordListView.vue'),
          meta: { fieldModuleKey: 'assets' },
        },
        {
          path: 'assets/create',
          name: 'asset-create',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'assets' },
        },
        {
          path: 'assets/:id',
          name: 'asset-detail',
          component: () => import('@/views/field/FieldRecordDetailView.vue'),
          meta: { fieldModuleKey: 'assets' },
        },
        {
          path: 'assets/:id/edit',
          name: 'asset-edit',
          component: () => import('@/views/field/FieldRecordFormView.vue'),
          meta: { fieldModuleKey: 'assets', edit: true },
        },

        { path: 'projects', name: 'projects', component: () => import('@/views/project/ProjectListView.vue') },
        { path: 'projects/create', name: 'project-create', component: () => import('@/views/project/ProjectFormView.vue') },
        { path: 'projects/:id', name: 'project-detail', component: () => import('@/views/project/ProjectDetailView.vue') },
        { path: 'projects/:id/edit', name: 'project-edit', component: () => import('@/views/project/ProjectFormView.vue') },
        { path: 'batches/create', name: 'batch-create', component: () => import('@/views/project/BatchFormView.vue') },
        { path: 'batches/:id', name: 'batch-detail', component: () => import('@/views/project/BatchDetailView.vue') },

        { path: 'settings', name: 'settings', component: () => import('@/views/settings/SettingsView.vue') },
        { path: 'settings/users', name: 'settings-users', component: () => import('@/views/settings/UserListView.vue') },
        { path: 'settings/roles', name: 'settings-roles', component: () => import('@/views/settings/RolePermissionView.vue') },
        { path: 'settings/params', name: 'settings-params', component: () => import('@/views/settings/SystemParamsView.vue') },
        { path: 'settings/audit-logs', name: 'settings-audit-logs', component: () => import('@/views/settings/AuditLogView.vue'), meta: { title: '审计日志' } },

        // BOM 安全机制
        { path: 'bom/approval-center', name: 'bom-approval-center', component: () => import('@/views/bom/approval-center.vue'), meta: { requiresAuth: true } },
        { path: 'settings/bom-sandbox', name: 'settings-bom-sandbox', component: () => import('@/views/settings/bom-sandbox-settings.vue'), meta: { requiresAuth: true } },

        { path: 'production/products', name: 'production-products', component: () => import('@/views/production/ProductListView.vue') },
        { path: 'production/products/:id', name: 'production-product-detail', component: () => import('@/views/production/ProductDetailView.vue') },

        // WMS/MES 生产执行
        { path: 'mes/dashboard', name: 'mes-dashboard', component: () => import('@/views/mes/MesDashboardView.vue'), meta: { title: 'MES生产看板' } },
        { path: 'mes/sn', name: 'mes-sn', component: () => import('@/views/mes/SnManagementView.vue'), meta: { title: 'SN序列号管理' } },
        { path: 'mes/scan', name: 'mes-scan', component: () => import('@/views/mes/ScanPassView.vue'), meta: { title: '扫码过站' } },
        { path: 'mes/testlogs', name: 'mes-testlogs', component: () => import('@/views/mes/TestLogsView.vue'), meta: { title: '测试日志' } },
        { path: 'mes/equipment', name: 'mes-equipment', component: () => import('@/views/mes/EquipmentMonitorView.vue'), meta: { title: '设备监控' } },

        { path: 'logistics/shipments/create', name: 'shipment-create', component: () => import('@/views/logistics/ShipmentCreateView.vue') },

        { path: 'logistics/shipments/:id', name: 'shipment-detail', component: () => import('@/views/logistics/ShipmentDetailView.vue') },

        { path: 'finance/invoices', name: 'finance-invoices', component: () => import('@/views/finance/InvoiceListView.vue') },
        { path: 'finance/invoices/:id', name: 'finance-invoice-detail', component: () => import('@/views/finance/InvoiceDetailView.vue') },
        { path: 'finance/invoice-templates', name: 'finance-invoice-templates', component: () => import('@/views/finance/InvoiceTemplateListView.vue') },
        { path: 'finance/invoice-design', name: 'finance-invoice-design', component: () => import('@/views/finance/InvoiceDesignListView.vue') },
        { path: 'finance/payments', name: 'finance-payments', component: () => import('@/views/finance/PaymentListView.vue') },

        { path: 'contracts', name: 'contracts', component: () => import('@/views/contracts/ContractHubView.vue') },
        { path: 'contracts/create', name: 'contract-create', component: () => import('@/views/contracts/ContractDetailView.vue') },
        { path: 'contracts/:id', name: 'contract-detail', component: () => import('@/views/contracts/ContractDetailView.vue') },
        { path: 'contracts/:id/edit', name: 'contract-edit', component: () => import('@/views/contracts/ContractEditorView.vue') },
        { path: 'contracts/:id/scan', name: 'contract-scan', component: () => import('@/views/contracts/ContractScanView.vue') },
        { path: 'contracts/:id/sign', name: 'contract-sign', component: () => import('@/views/contracts/ContractSignView.vue') },
        { path: 'contracts/:id/archive', name: 'contract-archive', component: () => import('@/views/contracts/ContractArchiveView.vue') },
        { path: 'contracts/:id/render', name: 'contract-render', component: () => import('@/views/contracts/TemplateRenderView.vue') },

        { path: 'traceability', name: 'trace-graph', component: () => import('@/views/traceability/TraceGraphView.vue') },

        // 现场交付仪表盘
        { path: 'field', name: 'field-dashboard', component: () => import('@/views/field/FieldDeliveryDashboardView.vue') },

        // 财务驾驶舱
        { path: 'finance/dashboard', name: 'finance-dashboard', component: () => import('@/views/finance/FinanceDashboardView.vue') },

        // 收付款管理
        { path: 'finance/cash-receipts', name: 'cash-receipts', component: () => import('@/views/finance/CashReceiptHubView.vue') },
        { path: 'finance/cash-receipts/:id', name: 'finance-cash-receipt-detail', component: () => import('@/views/finance/CashReceiptDetailView.vue') },

        // 收款管理
        { path: 'finance/receivable', name: 'finance-receivable', component: () => import('@/views/finance/ReceivableListView.vue') },
        { path: 'finance/receivable/imprest', name: 'finance-receivable-imprest', component: () => import('@/views/finance/ReceivableImprestView.vue') },
        { path: 'finance/receivable/guarantee', name: 'finance-receivable-guarantee', component: () => import('@/views/finance/ReceivableGuaranteeView.vue') },
        { path: 'finance/receivable/goods', name: 'finance-receivable-goods', component: () => import('@/views/finance/ReceivableGoodsView.vue') },

        // 付款管理
        { path: 'finance/payable', name: 'finance-payable', component: () => import('@/views/finance/PayableListView.vue') },
        { path: 'finance/payable/imprest', name: 'finance-payable-imprest', component: () => import('@/views/finance/PayableImprestView.vue') },
        { path: 'finance/payable/guarantee', name: 'finance-payable-guarantee', component: () => import('@/views/finance/PayableGuaranteeView.vue') },
        { path: 'finance/payable/goods', name: 'finance-payable-goods', component: () => import('@/views/finance/PayableGoodsView.vue') },

        // 发票模板表单
        { path: 'finance/invoice-templates/create', name: 'finance-invoice-template-create', component: () => import('@/views/finance/InvoiceTemplateFormView.vue') },
        { path: 'finance/invoice-templates/:id/edit', name: 'finance-invoice-template-edit', component: () => import('@/views/finance/InvoiceTemplateFormView.vue') },

        // 海关付款
        { path: 'finance/customs-payments', name: 'customs-payments', component: () => import('@/views/finance/CustomsPaymentListView.vue') },

        // 货物结算
        { path: 'finance/goods-settlement', name: 'goods-settlement', component: () => import('@/views/finance/GoodsSettlementListView.vue') },

        // 项目结算
        { path: 'finance/project-settlement', name: 'project-settlement', component: () => import('@/views/finance/ProjectSettlementListView.vue') },

        // 采购进项发票
        { path: 'finance/purchase-invoices', name: 'purchase-invoices', component: () => import('@/views/finance/PurchaseInvoiceListView.vue') },

        // 收款中心
        { path: 'finance/receipt-hub', name: 'finance-receipt-hub', component: () => import('@/views/finance/ReceiptHubView.vue') },

        // 签章管理
        { path: 'settings/signatures', name: 'signature-manage', component: () => import('@/views/settings/SignatureManageView.vue') },

        // 流程视图
        { path: 'process-flow', name: 'process-flow', component: () => import('@/views/ProcessFlowView.vue') },

        // API帮助中心
        { path: 'api-help', name: 'api-help-center', component: () => import('@/views/ApiHelpCenterView.vue') },

      ],

    },

    // 404 页面
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFoundView.vue'),
    },

  ],

})



router.beforeEach(async (to) => {

  const auth = useAuthStore()

  if (!auth.ready) await auth.bootstrap()



  const requiresAuth = to.matched.some((record) => record.meta.requiresAuth)



  if (to.name === 'login' && auth.isLoggedIn) {

    const redirect = to.query.redirect as string | undefined

    return redirect && redirect !== '/login' ? redirect : { name: 'dashboard' }

  }

  if (to.meta.public) return true

  if (requiresAuth && !auth.isLoggedIn) {

    return { name: 'login', query: { redirect: to.fullPath } }

  }

  // RBAC: 如果路由声明了 meta.permissions，检查用户是否拥有任一权限
  // 当前 admin 角色拥有 system:admin 权限，可访问所有页面
  // 其他角色需要显式声明所需权限
  const requiredPermissions = to.meta.permissions as string[] | undefined
  if (requiredPermissions && requiredPermissions.length > 0 && auth.isLoggedIn) {
    const userPerms = auth.permissions ?? []
    const hasPermission = userPerms.some((p) => requiredPermissions.includes(p))
    if (!hasPermission) {
      // 无权限时重定向到仪表盘，避免页面空白
      console.warn(`[RBAC] 访问 ${String(to.name)} 需要权限: ${requiredPermissions.join(', ')}，用户仅拥有: ${userPerms.join(', ')}`)
      return { name: 'dashboard' }
    }
  }

  return true

})



export default router


