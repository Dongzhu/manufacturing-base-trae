import { describe, expect, it, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useListTable } from './useListTable'

const mockMessage = {
  success: vi.fn(),
  error: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
}

vi.mock('naive-ui', () => ({
  useMessage: () => mockMessage,
}))

interface TestItem {
  id: string
  name: string
    status: string
}

const mockItems: TestItem[] = [
  { id: '1', name: 'Item 1', status: 'active' },
  { id: '2', name: 'Item 2', status: 'active' },
  { id: '3', name: 'Item 3', status: 'inactive' },
]

describe('useListTable', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      expect(table.loading.value).toBe(false)
      expect(table.data.value).toEqual([])
      expect(table.total.value).toBe(0)
      expect(table.page.value).toBe(1)
      expect(table.pageSize.value).toBe(20)
      expect(table.checkedRowKeys.value).toEqual([])
      expect(table.searchKeyword.value).toBe('')
      expect(table.statusFilter.value).toBeNull()
      expect(table.hasSelection.value).toBe(false)
      expect(table.selectedCount.value).toBe(0)
    })

    it('自定义初始 pageSize', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn, { initialPageSize: 50 })
      expect(table.pageSize.value).toBe(50)
    })

    it('自定义 rowKey', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn, { rowKey: 'name' })
      const row = { id: '1', name: 'Test', status: 'active' }
      expect(table.getRowKey(row)).toBe('Test')
    })
  })

  describe('数据加载', () => {
    it('加载成功后填充数据', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: mockItems, total: 3 })
      const table = useListTable<TestItem>(fetchFn)

      await table.load()

      expect(fetchFn).toHaveBeenCalledTimes(1)
      expect(table.data.value).toEqual(mockItems)
      expect(table.total.value).toBe(3)
      expect(table.loading.value).toBe(false)
    })

    it('加载时设置 loading 状态', async () => {
      let resolveLoad: (value: any) => void
      const fetchFn = vi.fn().mockReturnValue(
        new Promise((resolve) => {
          resolveLoad = resolve
        }),
      )
      const table = useListTable<TestItem>(fetchFn)

      const loadPromise = table.load()
      expect(table.loading.value).toBe(true)

      resolveLoad!({ items: mockItems, total: 3 })
      await loadPromise

      expect(table.loading.value).toBe(false)
    })

    it('加载失败时显示错误并重置数据', async () => {
      const fetchFn = vi.fn().mockRejectedValue(new Error('Network error'))
      const table = useListTable<TestItem>(fetchFn)

      await table.load()

      expect(table.data.value).toEqual([])
      expect(table.total.value).toBe(0)
      expect(table.loading.value).toBe(false)
      expect(mockMessage.error).toHaveBeenCalledWith('Network error')
    })

    it('加载失败 - 非 Error 对象', async () => {
      const fetchFn = vi.fn().mockRejectedValue('string error')
      const table = useListTable<TestItem>(fetchFn)

      await table.load()

      expect(mockMessage.error).toHaveBeenCalledWith('加载失败')
    })

    it('返回 null 时重置数据', async () => {
      const fetchFn = vi.fn().mockResolvedValue(null)
      const table = useListTable<TestItem>(fetchFn)

      table.data.value = mockItems
      table.total.value = 3

      await table.load()

      expect(table.data.value).toEqual([])
      expect(table.total.value).toBe(0)
    })

    it('返回 undefined 时重置数据', async () => {
      const fetchFn = vi.fn().mockResolvedValue(undefined)
      const table = useListTable<TestItem>(fetchFn)

      await table.load()

      expect(table.data.value).toEqual([])
      expect(table.total.value).toBe(0)
    })

    it('传递分页参数', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.page.value = 2
      table.pageSize.value = 10

      await table.load()

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 2,
          page_size: 10,
        }),
      )
    })

    it('搜索关键词非空时传递 keyword', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.searchKeyword.value = 'test'
      await table.load()

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          keyword: 'test',
        }),
      )
    })

    it('状态过滤非空时传递 status', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.statusFilter.value = 'active'
      await table.load()

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          status: 'active',
        }),
      )
    })

    it('额外参数合并到请求中', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      await table.load({ project_id: 'proj-1', custom: 'value' })

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 1,
          page_size: 20,
          project_id: 'proj-1',
          custom: 'value',
        }),
      )
    })

    it('额外参数覆盖默认参数', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      await table.load({ page: 5, page_size: 100 })

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 5,
          page_size: 100,
        }),
      )
    })
  })

  describe('分页操作', () => {
    it('handlePageChange 更新页码', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.handlePageChange(3)
      expect(table.page.value).toBe(3)
    })

    it('handlePageSizeChange 更新每页条数并重置到第一页', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.page.value = 5
      table.handlePageSizeChange(50)

      expect(table.pageSize.value).toBe(50)
      expect(table.page.value).toBe(1)
    })
  })

  describe('搜索操作', () => {
    it('handleSearch 重置到第一页', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.page.value = 10
      table.handleSearch()

      expect(table.page.value).toBe(1)
    })

    it('handleReset 清空搜索和状态并重置页码', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.searchKeyword.value = 'test'
      table.statusFilter.value = 'active'
      table.page.value = 5

      table.handleReset()

      expect(table.searchKeyword.value).toBe('')
      expect(table.statusFilter.value).toBeNull()
      expect(table.page.value).toBe(1)
    })
  })

  describe('行选择', () => {
    it('handleCheck 设置选中行', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.handleCheck(['1', '2'])
      expect(table.checkedRowKeys.value).toEqual(['1', '2'])
      expect(table.hasSelection.value).toBe(true)
      expect(table.selectedCount.value).toBe(2)
    })

    it('clearSelection 清空选择', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.checkedRowKeys.value = ['1', '2']
      table.clearSelection()

      expect(table.checkedRowKeys.value).toEqual([])
      expect(table.hasSelection.value).toBe(false)
      expect(table.selectedCount.value).toBe(0)
    })

    it('getSelectedRows 返回选中的完整行数据', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.data.value = mockItems
      table.checkedRowKeys.value = ['1', '3']

      const selected = table.getSelectedRows()
      expect(selected).toHaveLength(2)
      expect(selected.map((r) => r.id)).toEqual(['1', '3'])
    })

    it('getSelectedRows 空选择返回空数组', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.data.value = mockItems
      const selected = table.getSelectedRows()
      expect(selected).toEqual([])
    })

    it('自定义 rowKey 的 getSelectedRows', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn, { rowKey: 'name' })

      table.data.value = mockItems
      table.checkedRowKeys.value = ['Item 1', 'Item 2']

      const selected = table.getSelectedRows()
      expect(selected).toHaveLength(2)
      expect(selected.map((r) => r.name)).toEqual(['Item 1', 'Item 2'])
    })

    it('getRowKey 返回行的唯一标识', () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      const row = { id: 'abc-123', name: 'Test', status: 'active' }
      expect(table.getRowKey(row)).toBe('abc-123')
    })
  })

  describe('批量删除', () => {
    it('未选择时给出警告并返回 false', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const deleteFn = vi.fn()

      const result = await table.batchDelete(deleteFn, '删除成功')

      expect(result).toBe(false)
      expect(deleteFn).not.toHaveBeenCalled()
      expect(mockMessage.warning).toHaveBeenCalledWith('请先选择要操作的记录')
    })

    it('全部删除成功时显示成功消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const deleteFn = vi.fn().mockResolvedValue(undefined)

      table.checkedRowKeys.value = ['1', '2', '3']

      const result = await table.batchDelete(deleteFn, '删除成功')

      expect(result).toBe(true)
      expect(deleteFn).toHaveBeenCalledTimes(3)
      expect(deleteFn).toHaveBeenCalledWith('1')
      expect(deleteFn).toHaveBeenCalledWith('2')
      expect(deleteFn).toHaveBeenCalledWith('3')
      expect(mockMessage.success).toHaveBeenCalledWith('删除成功')
      expect(table.checkedRowKeys.value).toEqual([])
    })

    it('删除成功但不传 successMsg 时使用默认消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const deleteFn = vi.fn().mockResolvedValue(undefined)

      table.checkedRowKeys.value = ['1', '2']

      await table.batchDelete(deleteFn)

      expect(mockMessage.success).toHaveBeenCalledWith('已删除 2 条记录')
    })

    it('部分失败时显示警告消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const deleteFn = vi
        .fn()
        .mockResolvedValueOnce(undefined)
        .mockRejectedValueOnce(new Error('failed'))
        .mockResolvedValueOnce(undefined)

      table.checkedRowKeys.value = ['1', '2', '3']

      const result = await table.batchDelete(deleteFn)

      expect(result).toBe(true)
      expect(mockMessage.warning).toHaveBeenCalledWith('成功 2 条，失败 1 条')
      expect(table.checkedRowKeys.value).toEqual([])
    })

    it('全部失败时也显示警告消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const deleteFn = vi.fn().mockRejectedValue(new Error('fail'))

      table.checkedRowKeys.value = ['1', '2']

      const result = await table.batchDelete(deleteFn)

      expect(result).toBe(true)
      expect(mockMessage.warning).toHaveBeenCalledWith('成功 0 条，失败 2 条')
    })
  })

  describe('批量操作', () => {
    it('未选择时给出警告并返回 false', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const actionFn = vi.fn()

      const result = await table.batchAction(actionFn)

      expect(result).toBe(false)
      expect(actionFn).not.toHaveBeenCalled()
      expect(mockMessage.warning).toHaveBeenCalledWith('请先选择要操作的记录')
    })

    it('全部操作成功时显示成功消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const actionFn = vi.fn().mockResolvedValue(undefined)

      table.checkedRowKeys.value = ['1', '2']

      const result = await table.batchAction(actionFn, '操作成功')

      expect(result).toBe(true)
      expect(actionFn).toHaveBeenCalledTimes(2)
      expect(mockMessage.success).toHaveBeenCalledWith('操作成功')
      expect(table.checkedRowKeys.value).toEqual([])
    })

    it('操作成功但不传 successMsg 时使用默认消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const actionFn = vi.fn().mockResolvedValue(undefined)

      table.checkedRowKeys.value = ['5']

      await table.batchAction(actionFn)

      expect(mockMessage.success).toHaveBeenCalledWith('已处理 1 条记录')
    })

    it('部分失败时显示警告消息', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)
      const actionFn = vi
        .fn()
        .mockResolvedValueOnce(undefined)
        .mockRejectedValueOnce(new Error('failed'))

      table.checkedRowKeys.value = ['1', '2']

      const result = await table.batchAction(actionFn)

      expect(result).toBe(true)
      expect(mockMessage.warning).toHaveBeenCalledWith('成功 1 条，失败 1 条')
    })
  })

  describe('业务场景', () => {
    it('采购订单列表 - 搜索后翻页', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: mockItems, total: 3 })
      const table = useListTable<TestItem>(fetchFn)

      table.searchKeyword.value = 'PO-2026'
      table.handleSearch()
      await table.load()

      expect(fetchFn).toHaveBeenLastCalledWith(
        expect.objectContaining({
          keyword: 'PO-2026',
          page: 1,
        }),
      )

      table.handlePageChange(2)
      await table.load()

      expect(fetchFn).toHaveBeenLastCalledWith(
        expect.objectContaining({
          keyword: 'PO-2026',
          page: 2,
        }),
      )
    })

    it('库存列表 - 按状态筛选', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.statusFilter.value = 'low_stock'
      await table.load({ warehouse: 'main' })

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          status: 'low_stock',
          warehouse: 'main',
        }),
      )
    })

    it('批量审批 - 选中行后批量操作', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: mockItems, total: 3 })
      const table = useListTable<TestItem>(fetchFn)
      const approveFn = vi.fn().mockResolvedValue(undefined)

      table.data.value = mockItems
      table.checkedRowKeys.value = ['1', '3']

      const result = await table.batchAction(approveFn, '已批量审批')

      expect(result).toBe(true)
      expect(approveFn).toHaveBeenCalledTimes(2)
      expect(table.hasSelection.value).toBe(false)
    })

    it('重置筛选 - 清除所有条件后重新加载', async () => {
      const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
      const table = useListTable<TestItem>(fetchFn)

      table.searchKeyword.value = 'test'
      table.statusFilter.value = 'active'
      table.page.value = 3

      table.handleReset()
      await table.load()

      expect(fetchFn).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 1,
          page_size: 20,
        }),
      )
      expect(fetchFn).not.toHaveBeenCalledWith(
        expect.objectContaining({
          keyword: expect.anything(),
          status: expect.anything(),
        }),
      )
    })
  })
})
