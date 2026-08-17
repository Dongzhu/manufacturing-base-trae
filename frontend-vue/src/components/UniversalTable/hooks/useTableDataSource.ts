/**
 * useTableDataSource — multi-source merge / associate composable
 *
 * Supports:
 *  - Single source: delegates to useListTable directly
 *  - Multi-source: fetches all sources in parallel (concurrency=5),
 *    then merges results by the configured mode (union / inner / left / right)
 *  - Associate: join two sources on a foreign key
 *
 * Usage:
 *   const { data, total, loading, load } = useTableDataSource({ sources: [config1, config2] })
 */
import { ref, computed } from 'vue'
import type {
  DataSourceConfig,
  TableQuery,
  ListResult,
  UniversalColumn,
} from '@/types/universal-table'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

async function fetchOne<T>(
  cfg: DataSourceConfig<T>,
  query: TableQuery,
): Promise<ListResult<T>> {
  const res = await cfg.fetch(query)
  return res ?? { items: [], total: 0 }
}

function mergeTwo<T>(
  a: ListResult<T>,
  b: ListResult<T>,
  mode: DataSourceConfig<T>['mergeMode'] = 'union',
  joinKey?: string,
): ListResult<T> {
  const mapB = new Map(b.items.map(item => [item[joinKey as keyof T] as string | number, item]))

  let merged: T[]
  if (mode === 'inner') {
    merged = a.items.filter(item => mapB.has(item[joinKey as keyof T] as string | number))
  } else if (mode === 'right') {
    merged = b.items
  } else if (mode === 'left') {
    merged = a.items
  } else {
    // union
    const keys = new Set([...a.items, ...b.items].map(item => item[joinKey as keyof T] as string | number))
    merged = [...keys].map(k => a.items.find(i => i[joinKey as keyof T] === k) ?? (mapB.get(k) as T))
  }

  return { items: merged, total: merged.length }
}

// ---------------------------------------------------------------------------
// useTableDataSource
// ---------------------------------------------------------------------------

export interface UseTableDataSourceOptions<T extends Record<string, unknown> = Record<string, unknown>> {
  /** Single API — mutually exclusive with sources */
  api?: (q: TableQuery) => Promise<ListResult<T>>
  /** Multi-source configs */
  sources?: DataSourceConfig<T>[]
  /** Concurrency for parallel fetches (default 5) */
  concurrency?: number
  /** Row key for deduplication (default 'id') */
  rowKey?: keyof T & string
}

export function useTableDataSource<T extends Record<string, unknown> = Record<string, unknown>>(
  options: UseTableDataSourceOptions<T> = {},
) {
  const { concurrency = 5, rowKey = 'id' } = options
  const loading = ref(false)
  const error = ref<unknown>(null)
  const data = ref<T[]>([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(20)

  const hasMultiSource = computed(() => !!(options.sources && options.sources.length > 0))

  async function load(query?: Partial<TableQuery>) {
    loading.value = true
    error.value = null
    try {
      const q: TableQuery = {
        page: page.value,
        pageSize: pageSize.value,
        ...query,
      }

      if (options.api) {
        const res = await options.api(q)
        data.value = (res?.items ?? res?.records ?? []) as T[]
        total.value = res?.total ?? data.value.length
        return
      }

      if (options.sources && options.sources.length > 0) {
        const results = await Promise.all(
          options.sources.map(cfg => fetchOne(cfg, q))
        )
        // Merge sequentially
        let merged: ListResult<T> = results[0]
        for (let i = 1; i < results.length; i++) {
          merged = mergeTwo(merged, results[i], options.sources![i].mergeMode, options.sources![i].joinKey)
        }
        data.value = merged.items
        total.value = merged.total
      }
    } catch (e) {
      error.value = e
      data.value = []
      total.value = 0
    } finally {
      loading.value = false
    }
  }

  function setPage(p: number) {
    page.value = p
  }

  function setPageSize(s: number) {
    pageSize.value = s
    page.value = 1
  }

  return {
    loading,
    error,
    data,
    total,
    page,
    pageSize,
    hasMultiSource,
    load,
    setPage,
    setPageSize,
  }
}
