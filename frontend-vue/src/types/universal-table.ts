/**
 * universal-table types — shared across the UniversalTable component family
 * Mirrors and extends the existing useListTable / useTableConfig contracts
 * while adding hover-preview, multi-source, backup, and import-export surface.
 */

// ---------------------------------------------------------------------------
// Core query / response
// ---------------------------------------------------------------------------

export interface TableQuery {
  page?: number
  pageNo?: number
  page_size?: number
  pageSize?: number
  keyword?: string
  search?: string
  status?: string | null
  [key: string]: string | number | boolean | null | undefined
}

export interface ListResult<T = Record<string, unknown>> {
  items: T[]
  records?: T[]
  total: number
}

export interface BatchProgress {
  completed: number
  total: number
  successCount: number
  failCount: number
}

// ---------------------------------------------------------------------------
// Column definitions
// ---------------------------------------------------------------------------

export type ColumnAlign = 'left' | 'center' | 'right'
export type ColumnFixed = 'left' | 'right' | false
export type ColumnWidth = number | 'auto' | undefined

export interface UniversalColumn<T = Record<string, unknown>> {
  /** Vue path key, e.g. "orderNo" */
  key: keyof T & string
  /** Column header label */
  title: string
  /** Element Plus: width, Naive UI: undefined = auto */
  width?: ColumnWidth
  /** Minimum width for adaptive layout */
  minWidth?: number
  /** Fixed position */
  fixed?: ColumnFixed
  /** Text alignment */
  align?: ColumnAlign
  /** Truncation + tooltip baseline — defaults true */
  ellipsis?: boolean
  /** Enable column resize handle */
  resizable?: boolean
  /** Column slot name override (default: `col-{key}`) */
  slot?: string
  /** Custom cell renderer — receives row + column, returns VNode or string */
  render?: (row: T, col: UniversalColumn<T>) => unknown
  /** Sort configuration */
  sortable?: boolean | 'custom'
  /** Filter configuration */
  filters?: { text: string; value: string | number }[]
  /** For multi-source: which dataSource id provides this column */
  sourceId?: string
  /** Hover preview field — if set, row-hover triggers preview card for this cell */
  previewField?: boolean
}

// ---------------------------------------------------------------------------
// Batch actions
// ---------------------------------------------------------------------------

export type BatchActionType =
  | 'delete'
  | 'export'
  | 'import'
  | 'approve'
  | 'reject'
  | 'submit'
  | 'archive'
  | 'custom'

export interface BatchAction<T = Record<string, unknown>> {
  key: string
  label: string
  type: BatchActionType
  /** icon name from Lucide / Element Plus icons */
  icon?: string
  /** danger-colored confirm */
  danger?: boolean
  /** Require confirmation */
  confirm?: boolean
  /** Confirmation message */
  confirmMessage?: string
  /** Whether this action requires the row to be selected (default: any selected rows) */
  requireCount?: boolean
  /** Execute the action — receives selected row ids */
  handler: (ids: (string | number)[], rows: T[]) => Promise<void>
}

// ---------------------------------------------------------------------------
// Import / Export
// ---------------------------------------------------------------------------

export type ExportFormat = 'xlsx' | 'csv' | 'json'
export type ImportFormat = 'xlsx' | 'csv' | 'json'

export interface ImportExportConfig<T = Record<string, unknown>> {
  formats?: ExportFormat[]
  /** Enable "Download Template" button */
  downloadTemplate?: boolean
  /** POST URL for import */
  importUrl?: string
  /** Additional fields to include in export beyond visible columns */
  exportExtraFields?: (keyof T & string)[]
  /** Import API function (overrides importUrl) */
  importFn?: (file: File) => Promise<void>
  /** Export API function (overrides default client-side export) */
  exportFn?: (rows: T[]) => Promise<void>
}

// ---------------------------------------------------------------------------
// Hover preview card
// ---------------------------------------------------------------------------

export interface HoverCardConfig<T = Record<string, unknown>> {
  /** Delay before showing (ms). Defaults 300. */
  delay?: number
  /** Fetch full row data for the preview card */
  fetch?: (row: T) => Promise<Record<string, unknown>>
  /** Custom card renderer — receives full row data */
  render?: (row: T) => unknown
  /** Card width in px */
  width?: number
  /** Show on which columns (default: all) */
  triggerColumns?: (keyof T & string)[]
}

// ---------------------------------------------------------------------------
// Backup / Restore (dual-mode)
// ---------------------------------------------------------------------------

export type BackupMode = 'backend' | 'local' | 'both'

export interface BackupConfig {
  mode?: BackupMode
  /** Backend snapshot endpoint */
  endpoint?: string
  /** Snapshot name prefix */
  namePrefix?: string
  /** Auto-backup before destructive batch actions */
  autoBeforeBatch?: boolean
}

// ---------------------------------------------------------------------------
// Multi-source data
// ---------------------------------------------------------------------------

export interface DataSourceConfig<T = Record<string, unknown>> {
  /** Unique identifier, e.g. "inventory" / "sales" */
  id: string
  /** Human label */
  label: string
  /** API fetch function */
  fetch: (query: TableQuery) => Promise<ListResult<T>>
  /** Columns unique to this source (columns shared across sources are listed once) */
  columns?: UniversalColumn<T>[]
  /** Merge mode: "union" | "inner" | "left" | "right" */
  mergeMode?: 'union' | 'inner' | 'left' | 'right'
  /** For "associate" mode: foreign key to join on */
  joinKey?: string
  /** Join on this key of another dataSource */
  joinOn?: string
}

// ---------------------------------------------------------------------------
// Feature flags (granular opt-in)
// ---------------------------------------------------------------------------

export interface TableFeatures {
  /** Column resize handles */
  resize?: boolean
  /** Cross-page row selection */
  crossPageSelect?: boolean
  /** Row click handler */
  rowClick?: boolean
  /** Double-click handler */
  rowDblClick?: boolean
  /** Hover preview card */
  hoverCard?: boolean
  /** Batch toolbar */
  batchToolbar?: boolean
  /** Search bar */
  searchBar?: boolean
  /** Scope tree filter */
  scopeBar?: boolean
  /** Column reorder (drag-to-reorder) */
  reorder?: boolean
}

// ---------------------------------------------------------------------------
// UniversalTable root props
// ---------------------------------------------------------------------------

export interface UniversalTableProps<T = Record<string, unknown>> {
  /** API to fetch page data */
  api?: (query: TableQuery) => Promise<ListResult<T>>
  /** Multi-source config (if set, api is ignored and dataSources store is used) */
  dataSources?: DataSourceConfig<T>[]
  /** Column definitions */
  columns: UniversalColumn<T>[]
  /** Row key field — defaults "id" */
  rowKey?: keyof T & string
  /** Feature toggles */
  features?: TableFeatures
  /** Hover preview config */
  hoverCard?: HoverCardConfig<T>
  /** Import / Export config */
  importExport?: ImportExportConfig<T>
  /** Backup / Restore config */
  backup?: BackupConfig
  /** Batch action definitions */
  batchActions?: BatchAction<T>[]
  /** Table id (for localStorage col-width persistence) */
  tableId?: string
  /** Initial page size */
  pageSize?: number
  /** Callback: row single-clicked */
  onRowClick?: (row: T, event: MouseEvent) => void
  /** Callback: row double-clicked */
  onRowDblClick?: (row: T, event: MouseEvent) => void
  /** Callback: selection changed */
  onSelectionChange?: (rows: T[]) => void
  /** Callback: pagination changed */
  onPageChange?: (page: number, pageSize: number) => void
  /** Callback: sort changed */
  onSortChange?: (col: keyof T & string, order: 'asc' | 'desc' | null) => void
}

// ---------------------------------------------------------------------------
// Adapter return type
// ---------------------------------------------------------------------------

export type UIAdapter = 'element-plus' | 'naive-ui'

export interface TableAdapterResult {
  adapter: UIAdapter
  /** el-table / n-data-table props map */
  tableProps: Record<string, unknown>
  /** Column props array */
  columnProps: unknown[]
  /** Loading */
  loading: boolean
  /** Data */
  data: unknown[]
  /** Total */
  total: number
  /** Selected row keys */
  selectedRowKeys: (string | number)[]
  /** Page */
  page: number
  /** Page size */
  pageSize: number
}
