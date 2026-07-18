import { lazy } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'
import AppShell from '@/layouts/AppShell'
import { FieldModuleLayout } from '@/layouts/FieldModuleLayout'
import LoginView from '@/pages/LoginView'
import { FieldRecordDetailRoute } from '@/pages/field/FieldRecordDetailRoute'
import { FieldRecordFormRoute } from '@/pages/field/FieldRecordFormRoute'
import { FieldRecordListRoute } from '@/pages/field/FieldRecordListRoute'

const DashboardView = lazy(() => import('@/pages/DashboardView'))
const SupplierListView = lazy(() => import('@/pages/purchase/SupplierListView'))
const SupplierDetailView = lazy(() => import('@/pages/purchase/SupplierDetailView'))
const MaterialListView = lazy(() => import('@/pages/purchase/MaterialListView'))
const MaterialDetailView = lazy(() => import('@/pages/purchase/MaterialDetailView'))
const PurchaseOrderListView = lazy(() => import('@/pages/purchase/PurchaseOrderListView'))
const PurchaseOrderCreateView = lazy(() => import('@/pages/purchase/PurchaseOrderCreateView'))
const PurchaseOrderDetailView = lazy(() => import('@/pages/purchase/PurchaseOrderDetailView'))
const ProductionOrderListView = lazy(() => import('@/pages/production/ProductionOrderListView'))
const ProductionOrderCreateView = lazy(() => import('@/pages/production/ProductionOrderCreateView'))
const ProductionOrderDetailView = lazy(() => import('@/pages/production/ProductionOrderDetailView'))
const BOMListView = lazy(() => import('@/pages/production/BOMListView'))
const InspectionListView = lazy(() => import('@/pages/quality/InspectionListView'))
const InspectionDetailView = lazy(() => import('@/pages/quality/InspectionDetailView'))
const QualityTemplateListView = lazy(() => import('@/pages/quality/QualityTemplateListView'))
const CustomTemplateListView = lazy(() => import('@/pages/templates/CustomTemplateListView'))
const InventoryView = lazy(() => import('@/pages/warehouse/InventoryView'))
const OutboundView = lazy(() => import('@/pages/warehouse/OutboundView'))
const OutboundDetailView = lazy(() => import('@/pages/warehouse/OutboundDetailView'))
const ShipmentListView = lazy(() => import('@/pages/logistics/ShipmentListView'))
const ShipmentCreateView = lazy(() => import('@/pages/logistics/ShipmentCreateView'))
const ShipmentDetailView = lazy(() => import('@/pages/logistics/ShipmentDetailView'))
const CustomerListView = lazy(() => import('@/pages/logistics/CustomerListView'))
const CustomerDetailView = lazy(() => import('@/pages/logistics/CustomerDetailView'))
const SalesOrderListView = lazy(() => import('@/pages/logistics/SalesOrderListView'))
const SalesOrderCreateView = lazy(() => import('@/pages/logistics/SalesOrderCreateView'))
const SalesOrderDetailView = lazy(() => import('@/pages/logistics/SalesOrderDetailView'))
const ProjectListView = lazy(() => import('@/pages/project/ProjectListView'))
const ProjectFormView = lazy(() => import('@/pages/project/ProjectFormView'))
const ProjectDetailView = lazy(() => import('@/pages/project/ProjectDetailView'))
const BatchFormView = lazy(() => import('@/pages/project/BatchFormView'))
const BatchDetailView = lazy(() => import('@/pages/project/BatchDetailView'))
const InvoiceListView = lazy(() => import('@/pages/finance/InvoiceListView'))
const InvoiceDetailView = lazy(() => import('@/pages/finance/InvoiceDetailView'))
const PaymentListView = lazy(() => import('@/pages/finance/PaymentListView'))
const TraceGraphView = lazy(() => import('@/pages/traceability/TraceGraphView'))
const ContractHubView = lazy(() => import('@/pages/contracts/ContractHubView'))
const ContractDetailView = lazy(() => import('@/pages/contracts/ContractDetailView'))
const SettingsView = lazy(() => import('@/pages/settings/SettingsView'))
const UserListView = lazy(() => import('@/pages/settings/UserListView'))

const fieldRoutes = (key: string, base: string) => ({
  path: base,
  element: <FieldModuleLayout fieldModuleKey={key} />,
  children: [
    { index: true, element: <FieldRecordListRoute /> },
    { path: 'create', element: <FieldRecordFormRoute /> },
    { path: ':id', element: <FieldRecordDetailRoute /> },
    { path: ':id/edit', element: <FieldRecordFormRoute /> },
  ],
})

/** 兼容旧 import：ROUTE_PATHS 现在从 navManifest 代理（保持原 key 集） */
export { ROUTE_PATHS } from '@/config/navManifest'

export const router = createBrowserRouter([
  { path: '/login', element: <LoginView /> },
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <DashboardView /> },
      { path: 'purchase/suppliers', element: <SupplierListView /> },
      { path: 'purchase/suppliers/:id', element: <SupplierDetailView /> },
      { path: 'purchase/materials', element: <MaterialListView /> },
      { path: 'purchase/materials/:id', element: <MaterialDetailView /> },
      { path: 'purchase/orders', element: <PurchaseOrderListView /> },
      { path: 'purchase/orders/create', element: <PurchaseOrderCreateView /> },
      { path: 'purchase/orders/:id', element: <PurchaseOrderDetailView /> },
      { path: 'production/orders', element: <ProductionOrderListView /> },
      { path: 'production/orders/create', element: <ProductionOrderCreateView /> },
      { path: 'production/orders/:id', element: <ProductionOrderDetailView /> },
      { path: 'production/boms', element: <BOMListView /> },
      { path: 'quality/inspections', element: <InspectionListView /> },
      { path: 'quality/inspections/:id', element: <InspectionDetailView /> },
      { path: 'quality/templates', element: <QualityTemplateListView /> },
      { path: 'templates/reports', element: <CustomTemplateListView /> },
      { path: 'warehouse/inventory', element: <InventoryView /> },
      { path: 'warehouse/outbound', element: <OutboundView /> },
      { path: 'warehouse/outbound/:id', element: <OutboundDetailView /> },
      { path: 'logistics/shipments', element: <ShipmentListView /> },
      { path: 'logistics/shipments/create', element: <ShipmentCreateView /> },
      { path: 'logistics/shipments/:id', element: <ShipmentDetailView /> },
      { path: 'logistics/customers', element: <CustomerListView /> },
      { path: 'logistics/customers/:id', element: <CustomerDetailView /> },
      { path: 'logistics/sales-orders', element: <SalesOrderListView /> },
      { path: 'logistics/sales-orders/create', element: <SalesOrderCreateView /> },
      { path: 'logistics/sales-orders/:id', element: <SalesOrderDetailView /> },
      fieldRoutes('delivery-receipts', 'logistics/receipts'),
      fieldRoutes('installations', 'field/installations'),
      fieldRoutes('acceptances', 'field/acceptances'),
      fieldRoutes('assets', 'assets'),
      { path: 'projects', element: <ProjectListView /> },
      { path: 'projects/create', element: <ProjectFormView /> },
      { path: 'projects/:id', element: <ProjectDetailView /> },
      { path: 'projects/:id/edit', element: <ProjectFormView /> },
      { path: 'batches/create', element: <BatchFormView /> },
      { path: 'batches/:id', element: <BatchDetailView /> },
      { path: 'finance/invoices', element: <InvoiceListView /> },
      { path: 'finance/invoices/:id', element: <InvoiceDetailView /> },
      { path: 'finance/payments', element: <PaymentListView /> },
      { path: 'contracts', element: <ContractHubView /> },
      { path: 'contracts/create', element: <ContractDetailView /> },
      { path: 'contracts/:id', element: <ContractDetailView /> },
      { path: 'traceability', element: <TraceGraphView /> },
      { path: 'settings', element: <SettingsView /> },
      { path: 'settings/users', element: <UserListView /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
])
