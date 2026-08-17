<script setup lang="ts" generic="T extends Record<string, unknown>">
/**
 * UniversalTable — dual-adapter (Element Plus + Naive UI) data table
 *
 * Architecture:
 *   1. useTableAdapter normalises state across el-table / n-data-table
 *   2. UniversalTable manages: load / pagination / selection / batch / search / hover
 *   3. Sub-components: ColumnResizer, HoverPreviewCard, PaginationBar, BatchToolbar
 *   4. Slots: toolbar-start, toolbar-end, row-actions, [col-{key}], hover-card
 *
 * Usage:
 *   <UniversalTable
 *     :api="fetchOrders"
 *     :columns="orderColumns"
 *     row-key="id"
 *     :features="{ resize: true, hoverCard: true, batchToolbar: true }"
 *     @row-click="onRowClick"
 *   />
 */
import { ref, computed, watch, onMounted, provide } from 'vue'
import type {
  UniversalTableProps,
  UniversalColumn,
  TableQuery,
  ListResult,
  BatchAction,
} from '@/types/universal-table'
import { useTableAdapter, buildColumns } from './adapter'
import HoverPreviewCard from './columns/HoverPreviewCard.vue'
import ColumnResizer from './columns/ColumnResizer.vue'
import PaginationBar from './PaginationBar.vue'
import BatchToolbar from './BatchToolbar.vue'
import SearchFilterBar from './SearchFilterBar.vue'
import ErrorState from './ErrorState.vue'
import EmptyState from './EmptyState.vue'

// ---------------------------------------------------------------------------
// Props & Emits
// ---------------------------------------------------------------------------

const props = withDefaults(defineProps<UniversalTableProps>(), {
  rowKey: 'id',
  pageSize: 20,
  tableId: 'ut-default',
  features: () => ({
    resize: true,
    hoverCard: false,
    batchToolbar: true,
    searchBar: true,
  }),
})

const emit = defineEmits<{
  'row-click': [row: T, event: MouseEvent]
  'row-dbl-click': [row: T, event: MouseEvent]
  'selection-change': [rows: T[]]
  'page-change': [page: number, pageSize: number]
  'sort-change': [key: string, order: 'asc' | 'desc' | null]
}>()

// ---------------------------------------------------------------------------
// Adapter
// ---------------------------------------------------------------------------

const {
  adapter,
  loading,
  data,
  total,
  checkedRowKeys,
  page,
  pageSize,
  setPage,
  setPageSize,
  setData,
  setTotal,
  setLoading,
} = useTableAdapter<T>({
  rowKey: props.rowKey as any,
  initialPageSize: props.pageSize,
})

// ---------------------------------------------------------------------------
// Internal state
// ---------------------------------------------------------------------------

const searchKeyword = ref('')
const error = ref<unknown>(null)
const sortKey = ref<string>('')
const sortOrder = ref<'asc' | 'desc' | null>(null)

// ---------------------------------------------------------------------------
// Column definitions passed to adapter
// ---------------------------------------------------------------------------

const colProps = computed(() =>
  buildColumns(adapter.value, props.columns as UniversalColumn<T>[])
)

// ---------------------------------------------------------------------------
// Computed: selected rows
// ---------------------------------------------------------------------------

const selectedRows = computed<T[]>(() =>
  (data.value as T[]).filter(row =>
    checkedRowKeys.value.includes(row[props.rowKey] as string | number)
  )
)

// ---------------------------------------------------------------------------
// Table query builder
// ---------------------------------------------------------------------------

function buildQuery(): TableQuery {
  const q: TableQuery = {}
  const p = page.value
  const ps = pageSize.value
  if (p) q.page = p
  if (ps) q.pageSize = ps
  if (searchKeyword.value) q.keyword = searchKeyword.value
  if (sortKey.value) {
    q.sortField = sortKey.value
    q.sortOrder = sortOrder.value ?? undefined
  }
  return q
}

// ---------------------------------------------------------------------------
// Data loading
// ---------------------------------------------------------------------------

async function load() {
  if (!props.api) return
  setLoading(true)
  error.value = null
  try {
    const q = buildQuery()
    const res = await props.api(q)
    setData((res?.items ?? res?.records ?? []) as T[])
    setTotal(res?.total ?? 0)
  } catch (e) {
    error.value = e
    setData([])
    setTotal(0)
  } finally {
    setLoading(false)
  }
}

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

function handlePageChange(p: number) {
  setPage(p)
  emit('page-change', p, pageSize.value)
  load()
}

function handlePageSizeChange(s: number) {
  setPageSize(s)
  emit('page-change', page.value, s)
  load()
}

// ---------------------------------------------------------------------------
// Sort
// ---------------------------------------------------------------------------

function handleSortChange({ prop, order }: { prop: string; order: string | null }) {
  sortKey.value = prop
  sortOrder.value = order === 'asc' ? 'asc' : order === 'desc' ? 'desc' : null
  emit('sort-change', sortKey.value, sortOrder.value)
  load()
}

// ---------------------------------------------------------------------------
// Row events
// ---------------------------------------------------------------------------

function handleRowClick(row: T, event: MouseEvent) {
  emit('row-click', row, event)
}

function handleRowDblClick(row: T, event: MouseEvent) {
  emit('row-dbl-click', row, event)
}

// ---------------------------------------------------------------------------
// Selection
// ---------------------------------------------------------------------------

function handleSelectionChange(rows: T[]) {
  const keys = rows.map(r => r[props.rowKey] as string | number)
  checkedRowKeys.value = keys
  emit('selection-change', rows)
}

function clearSelection() {
  checkedRowKeys.value = []
}

// ---------------------------------------------------------------------------
// Search
// ---------------------------------------------------------------------------

function handleSearch() {
  setPage(1)
  load()
}

function handleReset() {
  searchKeyword.value = ''
  setPage(1)
  load()
}

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------

onMounted(() => {
  load()
})

// Re-load when api reference changes
watch(() => props.api, () => load())

// ---------------------------------------------------------------------------
// Batch action proxy (delegated to BatchToolbar)
// ---------------------------------------------------------------------------

provide('universalTable', {
  checkedRowKeys,
  selectedRows,
  clearSelection,
  reload: load,
})

// ---------------------------------------------------------------------------
// Colwidth persistence (localStorage)
// ---------------------------------------------------------------------------

const STORAGE_KEY = computed(
  () => `ut-colwidths-${props.tableId}-${adapter.value}`
)

const savedColWidths = ref<Record<string, number>>({})

onMounted(() => {
  try {
    const raw = localStorage.getItem(STORAGE_KEY.value)
    if (raw) savedColWidths.value = JSON.parse(raw)
  } catch {
    // ignore corrupt storage
  }
})

function handleColumnResize({ key, width }: { key: string; width: number }) {
  savedColWidths.value = { ...savedColWidths.value, [key]: width }
  try {
    localStorage.setItem(STORAGE_KEY.value, JSON.stringify(savedColWidths.value))
  } catch {
    // quota exceeded — ignore
  }
}

// ---------------------------------------------------------------------------
// Status helpers
// ---------------------------------------------------------------------------

const isEmpty = computed(() => !loading.value && data.value.length === 0 && !error.value)
const hasError = computed(() => !!error.value)
const hasData = computed(() => !loading.value && data.value.length > 0)
</script>

<template>
  <div class="universal-table" :data-adapter="adapter">
    <!-- ======================== TOOLBAR ======================== -->
    <div v-if="features.searchBar || features.batchToolbar || $slots['toolbar-start'] || $slots['toolbar-end']"
      class="ut-toolbar">
      <div class="ut-toolbar__start">
        <slot name="toolbar-start" />
        <SearchFilterBar
          v-if="features.searchBar"
          v-model="searchKeyword"
          @search="handleSearch"
          @reset="handleReset"
        />
      </div>
      <div class="ut-toolbar__end">
        <slot name="toolbar-end" />
        <BatchToolbar
          v-if="features.batchToolbar && batchActions?.length"
          :actions="batchActions"
          :selected-count="checkedRowKeys.length"
          :loading="loading"
        />
      </div>
    </div>

    <!-- ======================== TABLE ======================== -->
    <div class="ut-table-wrapper">
      <!-- Element Plus adapter -->
      <template v-if="adapter === 'element-plus'">
        <el-table
          v-loading="loading"
          :data="data as any[]"
          :row-key="rowKey as string"
          :default-sort="{ prop: sortKey, order: sortOrder ? `${sortOrder}ending` : undefined }"
          style="width: 100%"
          @selection-change="(rows: any[]) => handleSelectionChange(rows)"
          @row-click="(row: any, _col: any, e: MouseEvent) => handleRowClick(row, e)"
          @row-dblclick="(row: any, _col: any, e: MouseEvent) => handleRowDblClick(row, e)"
          @sort-change="handleSortChange"
        >
          <!-- Multi-select column -->
          <el-table-column v-if="features.batchToolbar" type="selection" fixed="left" width="48" />

          <!-- Data columns -->
          <el-table-column
            v-for="col in (columns as UniversalColumn<T>[])"
            :key="col.key"
            :prop="col.key"
            :label="col.title"
            :width="savedColWidths[col.key] ?? col.width ?? undefined"
            :min-width="col.minWidth ?? (col.width ? undefined : 120)"
            :fixed="col.fixed === false ? undefined : col.fixed"
            :align="col.align ?? 'left'"
            :sortable="col.sortable === 'custom' ? 'custom' : !!col.sortable"
            :resizable="col.resizable ?? features.resize ?? true"
            :show-overflow-tooltip="col.ellipsis ?? true"
            @header-dragend="(w: number, _o: any, col2: any) => handleColumnResize({ key: col.key, width: w })"
          >
            <!-- Default cell slot -->
            <template v-if="col.slot" #[col.slot]="scope">
              <slot :name="col.slot" v-bind="scope" />
            </template>
            <!-- Generic fallback: col-{key} -->
            <template v-else #[`col-${col.key}`]="scope">
              <slot :name="`col-${col.key}`" v-bind="scope" />
            </template>
          </el-table-column>

          <!-- Row actions slot -->
          <slot name="row-actions" />

          <!-- Slot: append rows (e.g. summary row) -->
          <slot name="append" />
        </el-table>
      </template>

      <!-- Naive UI adapter -->
      <template v-else>
        <!-- n-data-table integration — uses useListTable composable underneath -->
        <slot name="n-data-table" v-bind="{ loading, data, total, page, pageSize, checkedRowKeys, reload: load, sortKey, sortOrder }" />
      </template>

      <!-- Hover preview card (teleported, follows cursor) -->
      <HoverPreviewCard
        v-if="features.hoverCard && hoverCard"
        :config="hoverCard"
        :columns="columns as UniversalColumn<Record<string, unknown>>[]"
      />
    </div>

    <!-- ======================== ERROR STATE ======================== -->
    <ErrorState v-if="hasError" :error="error" @retry="load" />

    <!-- ======================== EMPTY STATE ======================== -->
    <EmptyState v-if="isEmpty" />

    <!-- ======================== PAGINATION ======================== -->
    <PaginationBar
      v-if="hasData"
      :page="page"
      :page-size="pageSize"
      :total="total"
      @page-change="handlePageChange"
      @page-size-change="handlePageSizeChange"
    />

    <!-- ======================== BATCH PROGRESS ======================== -->
    <slot name="batch-progress" />
  </div>
</template>

<style scoped>
.universal-table {
  display: flex;
  flex-direction: column;
  gap: var(--space-4, 8px);
  width: 100%;
}

.ut-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4, 8px);
  flex-wrap: wrap;
}

.ut-toolbar__start,
.ut-toolbar__end {
  display: flex;
  align-items: center;
  gap: var(--space-3, 6px);
  flex-wrap: wrap;
}

.ut-table-wrapper {
  position: relative;
  width: 100%;
  overflow: hidden;
}

/* 7-state table skeleton hints */
.ut-table-wrapper :deep(.el-table--loading) {
  opacity: 0.7;
}
</style>
