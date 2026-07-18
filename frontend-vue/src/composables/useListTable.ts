/**
 * useListTable - 列表表格通用逻辑 composable
 * 统一管理分页、行选择、加载状态、搜索筛选、批量操作
 * 消除各列表视图中重复的状态管理和事件处理代码
 */
import { ref, computed } from 'vue'
import { useMessage } from 'naive-ui'

export interface ListTableOptions<T> {
  /** 行数据的唯一标识字段名，默认 'id' */
  rowKey?: keyof T & string
  /** 初始每页条数，默认 20 */
  initialPageSize?: number
}

export interface ListResult<T> {
  items: T[]
  total: number
}

/**
 * 列表表格通用逻辑
 * @param fetchFn 获取数据的函数，接收分页/搜索参数，返回 { items, total }
 * @param options 配置选项
 */
export function useListTable<T extends Record<string, unknown>>(
  fetchFn: (params: Record<string, string | number | undefined>) => Promise<ListResult<T> | null | undefined>,
  options: ListTableOptions<T> = {},
) {
  const message = useMessage()
  const rowKey = options.rowKey ?? 'id'

  // === 分页状态 ===
  const loading = ref(false)
  const data = ref<T[]>([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(options.initialPageSize ?? 20)

  // === 行选择状态 ===
  const checkedRowKeys = ref<(string | number)[]>([])

  // === 搜索筛选状态 ===
  const searchKeyword = ref('')
  const statusFilter = ref<string | null>(null)

  /** 是否有选中行 */
  const hasSelection = computed(() => checkedRowKeys.value.length > 0)

  /** 选中行数 */
  const selectedCount = computed(() => checkedRowKeys.value.length)

  /**
   * 加载数据
   * @param extraParams 额外的查询参数（如 scopeParams、自定义筛选等）
   */
  async function load(extraParams?: Record<string, string | number | undefined>) {
    loading.value = true
    try {
      const params: Record<string, string | number | undefined> = {
        page: page.value,
        page_size: pageSize.value,
      }
      if (searchKeyword.value) params.keyword = searchKeyword.value
      if (statusFilter.value) params.status = statusFilter.value
      if (extraParams) Object.assign(params, extraParams)

      const res = await fetchFn(params)
      if (res && res.items) {
        data.value = res.items
        total.value = res.total
      } else {
        data.value = []
        total.value = 0
      }
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      loading.value = false
    }
  }

  // === 分页事件处理 ===
  function handlePageChange(p: number) {
    page.value = p
  }

  function handlePageSizeChange(s: number) {
    pageSize.value = s
    page.value = 1
  }

  // === 搜索事件处理 ===
  function handleSearch() {
    page.value = 1
  }

  function handleReset() {
    searchKeyword.value = ''
    statusFilter.value = null
    page.value = 1
  }

  // === 行选择事件处理 ===
  function handleCheck(rowKeys: (string | number)[]) {
    checkedRowKeys.value = rowKeys
  }

  /** 清空选择 */
  function clearSelection() {
    checkedRowKeys.value = []
  }

  /** 获取选中行对应的完整数据 */
  function getSelectedRows(): T[] {
    return (data.value as T[]).filter(row => checkedRowKeys.value.includes(row[rowKey] as string | number))
  }

  // === 批量操作 ===
  /**
   * 批量删除（逐条调用删除接口）
   * @param deleteFn 删除单条的函数
   * @param successMsg 成功提示
   */
  async function batchDelete(
    deleteFn: (id: string | number) => Promise<void>,
    successMsg?: string,
  ): Promise<boolean> {
    if (!hasSelection.value) {
      message.warning('请先选择要操作的记录')
      return false
    }
    try {
      let successCount = 0
      let failCount = 0
      for (const id of checkedRowKeys.value) {
        try {
          await deleteFn(id)
          successCount++
        } catch {
          failCount++
        }
      }
      if (failCount === 0) {
        message.success(successMsg ?? `已删除 ${successCount} 条记录`)
      } else {
        message.warning(`成功 ${successCount} 条，失败 ${failCount} 条`)
      }
      clearSelection()
      return true
    } catch (e) {
      message.error(e instanceof Error ? e.message : '批量操作失败')
      return false
    }
  }

  /**
   * 批量执行操作（逐条调用）
   * @param actionFn 操作函数
   * @param successMsg 成功提示
   */
  async function batchAction(
    actionFn: (id: string | number) => Promise<void>,
    successMsg?: string,
  ): Promise<boolean> {
    if (!hasSelection.value) {
      message.warning('请先选择要操作的记录')
      return false
    }
    try {
      let successCount = 0
      let failCount = 0
      for (const id of checkedRowKeys.value) {
        try {
          await actionFn(id)
          successCount++
        } catch {
          failCount++
        }
      }
      if (failCount === 0) {
        message.success(successMsg ?? `已处理 ${successCount} 条记录`)
      } else {
        message.warning(`成功 ${successCount} 条，失败 ${failCount} 条`)
      }
      clearSelection()
      return true
    } catch (e) {
      message.error(e instanceof Error ? e.message : '批量操作失败')
      return false
    }
  }

  /** row-key 函数，供 NDataTable 使用 */
  function getRowKey(row: T): string | number {
    return row[rowKey] as string | number
  }

  return {
    // 状态
    loading,
    data,
    total,
    page,
    pageSize,
    checkedRowKeys,
    searchKeyword,
    statusFilter,
    // 计算属性
    hasSelection,
    selectedCount,
    // 数据加载
    load,
    // 分页
    handlePageChange,
    handlePageSizeChange,
    // 搜索
    handleSearch,
    handleReset,
    // 选择
    handleCheck,
    clearSelection,
    getSelectedRows,
    getRowKey,
    // 批量操作
    batchDelete,
    batchAction,
  }
}
