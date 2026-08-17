/**
 * UniversalTable adapter — dual UI ecosystem support
 *
 * Produces an adapter result that normalises the two UI libraries into one
 * interface consumed by UniversalTable.vue. The caller always talks to the
 * adapter; the template conditionally renders <el-table> or <n-data-table>.
 *
 * Supported libraries:
 *  - element-plus   (el-table / el-table-column)
 *  - naive-ui       (n-data-table, DataTableColumns)
 */
import { ref, computed, watch, type Ref } from 'vue'
import type { UniversalColumn, TableAdapterResult, UIAdapter, TableQuery, ListResult } from '@/types/universal-table'

// ---------------------------------------------------------------------------
// Internal shared state (not exposed to callers — encapsulated per instance)
// ---------------------------------------------------------------------------

export interface UseTableAdapterOptions<T = Record<string, unknown>> {
  /** Force a specific adapter; otherwise auto-detect from installed libs */
  forcedAdapter?: UIAdapter
  rowKey?: keyof T & string
  initialPageSize?: number
}

export interface UseTableAdapterReturn<T = Record<string, unknown>> {
  adapter: Ref<UIAdapter>
  tableProps: Ref<Record<string, unknown>>
  columnProps: Ref<unknown[]>
  loading: Ref<boolean>
  data: Ref<T[]>
  total: Ref<number>
  checkedRowKeys: Ref<(string | number)[]>
  page: Ref<number>
  pageSize: Ref<number>
  /** Re-fetch using the current query */
  reload: () => void
  /** Navigate to a specific page */
  setPage: (p: number) => void
  /** Update page size */
  setPageSize: (s: number) => void
  /** Replace the raw data directly (for multi-source merge) */
  setData: (items: T[]) => void
  /** Replace total */
  setTotal: (n: number) => void
  /** Set loading */
  setLoading: (v: boolean) => void
  /** Trigger sort programmatically */
  triggerSort: (key: string, order: 'asc' | 'desc' | null) => void
}

/** Detect which UI library is available */
function detectAdapter(): UIAdapter {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    require('element-plus')
    return 'element-plus'
  } catch {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    require('naive-ui')
    return 'naive-ui'
  }
}

// ---------------------------------------------------------------------------
// Element Plus column builder
// ---------------------------------------------------------------------------

function buildElColumns<T extends Record<string, unknown>>(
  columns: UniversalColumn<T>[],
  emitSelection: boolean,
): unknown[] {
  return columns.map(col => {
    const slot = col.slot ?? `col-${String(col.key)}`
    return {
      type: emitSelection ? 'selection' : undefined,
      prop: col.key,
      label: col.title,
      width: col.width ?? undefined,
      minWidth: col.minWidth ?? (col.width ? undefined : 120),
      fixed: col.fixed === false ? undefined : col.fixed,
      align: col.align ?? 'left',
      sortable: col.sortable === 'custom' ? 'custom' : !!col.sortable,
      showOverflowTooltip: col.ellipsis ?? true,
      resizable: col.resizable ?? true,
      filters: col.filters
        ? col.filters.map(f => ({ text: f.text, value: f.value }))
        : undefined,
      filterMethod: col.filters ? () => true : undefined,
      // Pass full column config so slot components can read it
      _col: col,
      // Slot name for cell renderer
      [slot]: undefined, // handled in template via v-slot
    }
  })
}

// ---------------------------------------------------------------------------
// Naive UI column builder
// ---------------------------------------------------------------------------

function buildNColumns<T extends Record<string, unknown>>(
  columns: UniversalColumn<T>[],
): unknown[] {
  return columns.map(col => {
    const cfg: Record<string, unknown> = {
      key: col.key,
      title: col.title,
      width: col.width,
      minWidth: col.minWidth ?? (col.width ? undefined : 120),
      fixed: col.fixed === false ? undefined : col.fixed,
      align: col.align ?? 'left',
      ellipsis: col.ellipsis !== false ? { tooltip: true } : false,
      sortable: col.sortable === 'custom' ? 'manual' : !!col.sortable,
      filters: col.filters
        ? col.filters.map(f => ({ label: f.text, value: f.value }))
        : undefined,
      filter: col.filters ? (values: unknown[]) => values : undefined,
      resizable: col.resizable ?? true,
      // Pass through for render fn access
      _col: col,
    }
    return cfg
  })
}

// ---------------------------------------------------------------------------
// Shared reactive state
// ---------------------------------------------------------------------------

export function useTableAdapter<T extends Record<string, unknown>>(
  options: UseTableAdapterOptions<T> = {},
): UseTableAdapterReturn<T> {
  const rowKey = (options.rowKey ?? 'id') as keyof T & string
  const initPageSize = options.initialPageSize ?? 20

  // ---- UI library detection ----------------------------------------------
  const adapter = ref<UIAdapter>(options.forcedAdapter ?? detectAdapter())

  // ---- Core data state (mirrors useListTable) -----------------------------
  const loading = ref(false)
  const data = ref<T[]>([]) as Ref<T[]>
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(initPageSize)
  const checkedRowKeys = ref<(string | number)[]>([])

  // ---- Table-level props (adapter-specific) --------------------------------
  const tableProps = ref<Record<string, unknown>>({})

  // ---- Column config array (passed to template to build columns dynamically)
  // This is a placeholder — real columns are built in the template
  const columnProps = ref<unknown[]>([])

  // ---- Helpers ------------------------------------------------------------
  function reload() {
    // Caller wires this to their load() function
    // Adapter itself is stateless — data must be pushed in via setData/setLoading
  }

  function setPage(p: number) {
    page.value = p
  }

  function setPageSize(s: number) {
    pageSize.value = s
    page.value = 1
  }

  function setData(items: T[]) {
    data.value = items
  }

  function setTotal(n: number) {
    total.value = n
  }

  function setLoading(v: boolean) {
    loading.value = v
  }

  function triggerSort(key: string, order: 'asc' | 'desc' | null) {
    tableProps.value = {
      ...tableProps.value,
      sortKey: key,
      sortOrder: order,
    }
  }

  return {
    adapter,
    tableProps,
    columnProps,
    loading,
    data,
    total,
    checkedRowKeys,
    page,
    pageSize,
    reload,
    setPage,
    setPageSize,
    setData,
    setTotal,
    setLoading,
    triggerSort,
  }
}

// ---------------------------------------------------------------------------
// Public column builders (called by the template to produce the correct shape)
// ---------------------------------------------------------------------------

export function buildColumns<T extends Record<string, unknown>>(
  adapter: UIAdapter,
  columns: UniversalColumn<T>[],
  _emits?: (event: string, ...args: unknown[]) => void,
): unknown[] {
  if (adapter === 'element-plus') {
    return buildElColumns(columns, _emits!)
  }
  return buildNColumns(columns)
}
