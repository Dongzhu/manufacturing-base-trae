/**
 * UniversalTable — public API barrel
 */
export { default as UniversalTable } from './UniversalTable.vue'
export { default as PaginationBar } from './PaginationBar.vue'
export { default as BatchToolbar } from './BatchToolbar.vue'
export { default as SearchFilterBar } from './SearchFilterBar.vue'
export { default as ErrorState } from './ErrorState.vue'
export { default as EmptyState } from './EmptyState.vue'
export { default as HoverPreviewCard } from './columns/HoverPreviewCard.vue'
export { default as ColumnResizer } from './columns/ColumnResizer.vue'
export { useTableAdapter, buildColumns } from './adapter'
export type {
  UniversalTableProps,
  UniversalColumn,
  BatchAction,
  HoverCardConfig,
  ImportExportConfig,
  BackupConfig,
  DataSourceConfig,
  TableFeatures,
  TableQuery,
  ListResult,
  BatchProgress,
} from '@/types/universal-table'
