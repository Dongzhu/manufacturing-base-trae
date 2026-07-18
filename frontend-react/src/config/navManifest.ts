/**
 * 统一导航/路由清单 —— 单一真相源
 *
 * 之前同时存在三处重复定义：
 *   - router/index.tsx 的 ROUTE_PATHS（路径字典）
 *   - AppShell.tsx 的 DETAIL_MENU_MAP（详情页→父菜单 映射）
 *   - utils/routeNavigation.ts 的 ROUTE_NAME_PATHS（Vue 命名→React 路径）
 *
 * 合并到本文件后：
 *   - 路由路径 = NAV_MENU 的 path 字段
 *   - 父菜单归属 = parentKey 字段
 *   - 详情页 pattern = detailPattern 字段
 *   - 默认展开 = groupKey
 */
import { buildNavSections, type NavSection, type NavMenuItem } from '@shared/config/processFlow'

/** 业务菜单项：完整描述一个可导航节点 */
export interface NavEntry {
  key: string
  label: string
  path: string
  parentKey: string
  groupKey: string
  icon?: string
  /** 详情页路径模板，例如 /purchase/orders/:id */
  detailPattern?: string
}

/** 由 buildNavSections 派生：所有顶级菜单项 + 子项的扁平化清单 */
function flatten(sections: NavSection[]): NavEntry[] {
  const out: NavEntry[] = []
  for (const sec of sections) {
    if (sec.type === 'item') {
      out.push({
        key: sec.key,
        label: sec.label ?? sec.key,
        path: sec.key === 'dashboard' ? '/' : `/${sec.key}`,
        parentKey: '',
        groupKey: '',
        icon: sec.icon,
      })
    } else if (sec.type === 'group') {
      const groupKey = sec.key
      walkChildren(sec.children ?? [], '', groupKey, out)
    }
  }
  return out
}

function walkChildren(items: NavMenuItem[], parentKey: string, groupKey: string, out: NavEntry[]) {
  for (const it of items) {
    out.push({
      key: it.key,
      label: it.label,
      path: `/${it.key}`,
      parentKey,
      groupKey,
      icon: it.icon,
    })
    if (it.children?.length) walkChildren(it.children, it.key, groupKey, out)
  }
}

let cached: NavEntry[] | null = null
export function getNavEntries(): NavEntry[] {
  if (!cached) cached = flatten(buildNavSections())
  return cached
}

const PATH_BY_KEY: Map<string, string> = new Map()
const KEY_BY_PATH: Map<string, string> = new Map()
const DETAIL_BY_KEY: Map<string, string> = new Map()
const PARENT_BY_KEY: Map<string, string> = new Map()
const GROUP_BY_KEY: Map<string, string> = new Map()
const DEFAULT_OPEN_GROUPS: string[] = []
let initialized = false

function buildIndexes() {
  if (initialized) return
  for (const e of getNavEntries()) {
    PATH_BY_KEY.set(e.key, e.path)
    KEY_BY_PATH.set(e.path, e.key)
    if (e.parentKey) PARENT_BY_KEY.set(e.key, e.parentKey)
    if (e.groupKey) GROUP_BY_KEY.set(e.key, e.groupKey)
  }
  // 详情页 pattern：来自 processFlow.PROCESS_STAGES[*].route + field module
  for (const e of getNavEntries()) {
    if (e.path.startsWith('/') && e.path !== '/' && !e.path.includes(':')) {
      DETAIL_BY_KEY.set(e.key, `${e.path}/:id`)
    }
  }
  // 详情页特殊 pattern（保持与原 ROUTE_PATHS 兼容）
  const extra: Array<[string, string]> = [
    ['purchase-order-detail', '/purchase/orders/:id'],
    ['purchase-orders-create', '/purchase/orders/create'],
    ['purchase-material-detail', '/purchase/materials/:id'],
    ['purchase-supplier-detail', '/purchase/suppliers/:id'],
    ['production-order-detail', '/production/orders/:id'],
    ['production-order-create', '/production/orders/create'],
    ['inspection-detail', '/quality/inspections/:id'],
    ['shipment-detail', '/logistics/shipments/:id'],
    ['shipment-create', '/logistics/shipments/create'],
    ['logistics-customer-detail', '/logistics/customers/:id'],
    ['sales-order-detail', '/logistics/sales-orders/:id'],
    ['sales-orders-create', '/logistics/sales-orders/create'],
    ['warehouse-outbound-detail', '/warehouse/outbound/:id'],
    ['finance-invoice-detail', '/finance/invoices/:id'],
    ['contract-detail', '/contracts/:id'],
    ['contract-create', '/contracts/create'],
    ['project-detail', '/projects/:id'],
    ['project-create', '/projects/create'],
    ['project-edit', '/projects/:id/edit'],
    ['batch-detail', '/batches/:id'],
    ['batch-create', '/batches/create'],
    ['delivery-receipt-detail', '/logistics/receipts/:id'],
    ['installation-detail', '/field/installations/:id'],
    ['acceptance-detail', '/field/acceptances/:id'],
    ['asset-detail', '/assets/:id'],
  ]
  for (const [k, p] of extra) DETAIL_BY_KEY.set(k, p)

  // 默认展开的 group（来自所有 group 类型 section）
  for (const sec of buildNavSections()) {
    if (sec.type === 'group') DEFAULT_OPEN_GROUPS.push(sec.key)
  }
  initialized = true
}

export function getPathByKey(key: string): string | undefined {
  buildIndexes()
  return PATH_BY_KEY.get(key) ?? DETAIL_BY_KEY.get(key)
}

export function getKeyByPath(path: string): string | undefined {
  buildIndexes()
  // 详情页 fallback：父级 key
  const exact = KEY_BY_PATH.get(path)
  if (exact) return exact
  // 找最长前缀匹配
  for (const [p, k] of KEY_BY_PATH) {
    if (p !== '/' && (path === p || path.startsWith(p + '/'))) return k
  }
  return undefined
}

export function getDetailPattern(key: string): string | undefined {
  buildIndexes()
  return DETAIL_BY_KEY.get(key)
}

export function getParentKey(key: string): string | undefined {
  buildIndexes()
  return PARENT_BY_KEY.get(key)
}

export function getGroupKey(key: string): string | undefined {
  buildIndexes()
  return GROUP_BY_KEY.get(key)
}

export function getDefaultOpenGroups(): string[] {
  buildIndexes()
  return DEFAULT_OPEN_GROUPS
}

/** 兼容旧 ROUTE_PATHS 引用（用于 router/index.tsx） */
export const ROUTE_PATHS: Record<string, string> = new Proxy(
  {},
  {
    get(_t, key: string) {
      return getPathByKey(key)
    },
    has(_t, key: string) {
      return getPathByKey(key) !== undefined
    },
    ownKeys() {
      return Array.from(getNavEntries().map((e) => e.key))
    },
    getOwnPropertyDescriptor(_t, key: string) {
      const v = getPathByKey(key)
      return v ? { configurable: true, enumerable: true, value: v, writable: false } : undefined
    },
  },
)
