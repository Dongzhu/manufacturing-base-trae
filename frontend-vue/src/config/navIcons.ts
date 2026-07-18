import type { LucideIcon } from '@lucide/vue'
import {
  LayoutDashboard,
  ShoppingCart,
  Building2,
  Package,
  ClipboardList,
  Cog,
  Puzzle,
  ScanSearch,
  Ruler,
  Upload,
  Truck,
  User,
  FileText,
  FileSignature,
  Inbox,
  Wrench,
  CircleCheckBig,
  Landmark,
  FolderOpen,
  Warehouse,
  CircleDollarSign,
  CreditCard,
  GitBranch,
  Settings,
  Menu,
  Factory,
  Palette,
  FileSpreadsheet,
  Stamp,
  Pencil,
  Receipt,
  FileBadge,
  Construction,
  TrendingUp,
  Wallet,
  ShieldCheck,
  PackageCheck,
  Building,
  PenTool,
  Layers,
  HelpCircle,
  Lock,
} from '@lucide/vue'

/** 侧栏 / 底栏菜单 key → Lucide SVG 图标 */
export const NAV_ICON_MAP: Record<string, LucideIcon> = {
  // 一级导航
  dashboard: LayoutDashboard,
  projects: FolderOpen,

  // 全链路工序 - 分组
  'procurement-group': ShoppingCart,
  'quality_incoming-group': ScanSearch,
  'quality_final-group': ScanSearch,
  'production-group': Cog,
  'outbound-group': Warehouse,
  'shipping-group': Truck,
  'installation-group': Wrench,
  'acceptance-group': CircleCheckBig,
  'delivery-receipt-group': Inbox,
  'assets-group': Landmark,

  // 原料采购子项
  'purchase-suppliers': Building2,
  'purchase-materials': Package,
  'purchase-orders': ClipboardList,

  // 生产制造子项
  'production-orders': ClipboardList,
  'production-boms': Puzzle,
  'production-bom-studio': Palette,
  'production-bom-v2': Layers,
  'production-products': Factory,

  // 质量检验子项
  'quality-inspections': ScanSearch,
  'quality-templates': Ruler,

  // 出库备运子项
  'warehouse-outbound': Upload,
  'warehouse-inventory': Warehouse,

  // 物流发货子项
  shipments: Truck,
  'logistics-customers': User,
  'sales-orders': FileText,

  // 现场交付（单工序无子菜单）
  'delivery-receipts': Inbox,
  installations: Wrench,
  acceptances: CircleCheckBig,
  assets: Landmark,

  // 协同支撑
  contracts: FileSignature,
  'contract-template-list': FileBadge,
  'finance-invoices': CircleDollarSign,
  'finance-invoice-templates': Receipt,
  'finance-invoice-design': Palette,
  'finance-payments': CreditCard,
  'finance-receivable': Wallet,
  'finance-payable': CreditCard,
  'finance-receipt-hub': Wallet,
  'trace-graph': GitBranch,
  'custom-templates': FileText,
  'report-seals': Stamp,
  'template-data-sources': FileSpreadsheet,
  'template-samples': FileText,
  'visual-editor': Pencil,
  'field-dashboard': Construction,
  'finance-dashboard': TrendingUp,
  'cash-receipts': Wallet,
  'customs-payments': ShieldCheck,
  'goods-settlement': PackageCheck,
  'project-settlement': Building,
  'purchase-invoices': Receipt,
  'signature-manage': PenTool,
  'process-flow': GitBranch,
  'api-help-center': HelpCircle,
  'bom-approval-center': Lock,
  'settings-bom-sandbox': ShieldCheck,

  // 系统
  settings: Settings,

  // 底部导航等
  more: Menu,
  brand: Factory,
}

export function getNavIcon(key: string): LucideIcon | undefined {
  return NAV_ICON_MAP[key]
}
