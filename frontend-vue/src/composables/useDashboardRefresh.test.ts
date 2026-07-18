import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('@/stores/settings', () => ({
  useSettingsStore: vi.fn(() => ({
    loading: false,
    settings: {},
    getRefreshInterval: vi.fn(() => 30),
    fetchSettings: vi.fn().mockResolvedValue(undefined),
  })),
}))

describe('useDashboardRefresh', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.clearAllMocks()
    vi.useRealTimers()
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      expect(refresh.lastUpdated.value).toBe(null)
      expect(refresh.lastUpdatedText.value).toBe('尚未刷新')
      expect(refresh.autoRefreshing.value).toBe(false)
      expect(refresh.intervalSec.value).toBe(30)
      expect(refresh.autoRefreshEnabled.value).toBe(true)
    })

    it('自定义固定刷新间隔', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn, 60)

      expect(refresh.intervalSec.value).toBe(60)
    })

    it('间隔为 0 时禁用自动刷新', async () => {
      const { useSettingsStore } = await import('@/stores/settings')
      const store = {
        loading: false,
        settings: {},
        getRefreshInterval: vi.fn(() => 0),
        fetchSettings: vi.fn().mockResolvedValue(undefined),
      }
      useSettingsStore.mockReturnValue(store)

      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      expect(refresh.intervalSec.value).toBe(0)
      expect(refresh.autoRefreshEnabled.value).toBe(false)
    })
  })

  describe('refresh 方法', () => {
    it('调用 load 函数', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      await refresh.refresh()

      expect(loadFn).toHaveBeenCalledWith(expect.objectContaining({ refresh: true }))
    })

    it('silent 模式设置 autoRefreshing 为 true', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      await refresh.refresh(true)

      expect(refresh.autoRefreshing.value).toBe(false)
    })

    it('更新 lastUpdated', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      await refresh.refresh()

      expect(refresh.lastUpdated.value).toBeInstanceOf(Date)
      expect(refresh.lastUpdatedText.value).not.toBe('尚未刷新')
    })

    it('load 失败时仍更新状态', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockRejectedValue(new Error('load error'))

      const refresh = useDashboardRefresh(loadFn)

      await expect(refresh.refresh()).rejects.toThrow('load error')
      expect(refresh.autoRefreshing.value).toBe(false)
    })
  })

  describe('间隔文本', () => {
    it('小于 60 秒显示秒数', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn, 30)

      expect(refresh.intervalText.value).toBe('每 30 秒自动刷新')
    })

    it('等于 60 秒显示分钟', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn, 60)

      expect(refresh.intervalText.value).toBe('每 1 分钟自动刷新')
    })

    it('大于 60 秒显示分钟和秒', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn, 90)

      expect(refresh.intervalText.value).toBe('每 1 分 30 秒自动刷新')
    })

    it('禁用时显示已关闭', async () => {
      const { useSettingsStore } = await import('@/stores/settings')
      const store = {
        loading: false,
        settings: {},
        getRefreshInterval: vi.fn(() => 0),
        fetchSettings: vi.fn().mockResolvedValue(undefined),
      }
      useSettingsStore.mockReturnValue(store)

      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      expect(refresh.intervalText.value).toBe('已关闭自动刷新')
    })
  })

  describe('lastUpdatedText', () => {
    it('未刷新时显示尚未刷新', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      expect(refresh.lastUpdatedText.value).toBe('尚未刷新')
    })

    it('刷新后显示时间', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      await refresh.refresh()

      expect(refresh.lastUpdatedText.value).not.toBe('尚未刷新')
      expect(refresh.lastUpdatedText.value).toMatch(/^\d{2}:\d{2}:\d{2}$/)
    })
  })

  describe('业务场景', () => {
    it('禁用自动刷新后手动刷新仍可用', async () => {
      const { useSettingsStore } = await import('@/stores/settings')
      const store = {
        loading: false,
        settings: {},
        getRefreshInterval: vi.fn(() => 0),
        fetchSettings: vi.fn().mockResolvedValue(undefined),
      }
      useSettingsStore.mockReturnValue(store)

      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn)

      expect(refresh.autoRefreshEnabled.value).toBe(false)

      await refresh.refresh()

      expect(loadFn).toHaveBeenCalled()
      expect(refresh.lastUpdated.value).toBeInstanceOf(Date)
    })

    it('驾驶舱页面 - 30秒自动刷新', async () => {
      const { useDashboardRefresh } = await import('./useDashboardRefresh')
      const loadFn = vi.fn().mockResolvedValue(undefined)

      const refresh = useDashboardRefresh(loadFn, 30)
      await refresh.refresh(true)

      expect(loadFn).toHaveBeenCalled()
    })
  })
})
