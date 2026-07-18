import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useSettingsStore } from './settings'

vi.mock('@/api/settings', () => ({
  listSettings: vi.fn(),
}))

describe('useSettingsStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  describe('fetchSettings', () => {
    it('成功获取并转换设置', async () => {
      const { listSettings } = await import('@/api/settings')
      vi.mocked(listSettings).mockResolvedValue({ data: [
        { key: 'feature.enabled', value: 'true' },
        { key: 'dashboard.refresh_interval', value: '60' },
        { key: 'app.title', value: '制造基地管理系统'},
      ] } as any)

      const store = useSettingsStore()
      await store.fetchSettings()

      expect(store.settings).toEqual({
        'feature.enabled': 'true',
        'dashboard.refresh_interval': '60',
        'app.title': '制造基地管理系统',
      })
      expect(store.loading).toBe(false)
    })

    it('API 异常时 settings 为空', async () => {
      const { listSettings } = await import('@/api/settings')
      vi.mocked(listSettings).mockRejectedValue(new Error('Network Error'))

      const store = useSettingsStore()
      await store.fetchSettings()

      expect(store.settings).toEqual({})
      expect(store.loading).toBe(false)
    })

    it('空响应时 settings 为空', async () => {
      const { listSettings } = await import('@/api/settings')
      vi.mocked(listSettings).mockResolvedValue({ data: [] } as any)

      const store = useSettingsStore()
      await store.fetchSettings()

      expect(store.settings).toEqual({})
    })

    it('null 响应时 settings 为空', async () => {
      const { listSettings } = await import('@/api/settings')
      vi.mocked(listSettings).mockResolvedValue(null as any)

      const store = useSettingsStore()
      await store.fetchSettings()

      expect(store.settings).toEqual({})
    })
  })

  describe('getSetting', () => {
    it('返回存在的设置值', () => {
      const store = useSettingsStore()
      store.settings = { 'test.key': 'test-value' }

      expect(store.getSetting('test.key')).toBe('test-value')
    })

    it('不存在的 key 返回 undefined', () => {
      const store = useSettingsStore()
      store.settings = {}

      expect(store.getSetting('nonexistent')).toBeUndefined()
    })
  })

  describe('getBoolean', () => {
    it('解析 "true" 为 true', () => {
      const store = useSettingsStore()
      store.settings = { 'feature.enabled': 'true' }

      expect(store.getBoolean('feature.enabled', false)).toBe(true)
    })

    it('解析 "false" 为 false', () => {
      const store = useSettingsStore()
      store.settings = { 'feature.enabled': 'false' }

      expect(store.getBoolean('feature.enabled', true)).toBe(false)
    })

    it('解析 "1" 为 true', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': '1' }

      expect(store.getBoolean('enabled', false)).toBe(true)
    })

    it('解析 "0" 为 false', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': '0' }

      expect(store.getBoolean('enabled', true)).toBe(false)
    })

    it('解析 "yes" 为 true', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'yes' }

      expect(store.getBoolean('enabled', false)).toBe(true)
    })

    it('解析 "no" 为 false', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'no' }

      expect(store.getBoolean('enabled', true)).toBe(false)
    })

    it('解析 "on" 为 true', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'on' }

      expect(store.getBoolean('enabled', false)).toBe(true)
    })

    it('解析 "off" 为 false', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'off' }

      expect(store.getBoolean('enabled', true)).toBe(false)
    })

    it('不区分大小写', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'TRUE', 'disabled': 'FALSE', 'active': 'YES' }

      expect(store.getBoolean('enabled', false)).toBe(true)
      expect(store.getBoolean('disabled', true)).toBe(false)
      expect(store.getBoolean('active', false)).toBe(true)
    })

    it('空字符串返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': '' }

      expect(store.getBoolean('enabled', true)).toBe(true)
      expect(store.getBoolean('enabled', false)).toBe(false)
    })

    it('不存在的 key 返回默认值', () => {
      const store = useSettingsStore()
      store.settings = {}

      expect(store.getBoolean('nonexistent', true)).toBe(true)
      expect(store.getBoolean('nonexistent', false)).toBe(false)
    })

    it('无效值返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'enabled': 'invalid-value' }

      expect(store.getBoolean('enabled', true)).toBe(true)
      expect(store.getBoolean('enabled', false)).toBe(false)
    })
  })

  describe('getNumber', () => {
    it('解析整数', () => {
      const store = useSettingsStore()
      store.settings = { 'count': '42' }

      expect(store.getNumber('count', 0)).toBe(42)
    })

    it('解析小数', () => {
      const store = useSettingsStore()
      store.settings = { 'price': '19.99' }

      expect(store.getNumber('price', 0)).toBe(19.99)
    })

    it('解析负数', () => {
      const store = useSettingsStore()
      store.settings = { 'offset': '-10' }

      expect(store.getNumber('offset', 0)).toBe(-10)
    })

    it('空字符串返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'count': '' }

      expect(store.getNumber('count', 100)).toBe(100)
    })

    it('不存在的 key 返回默认值', () => {
      const store = useSettingsStore()
      store.settings = {}

      expect(store.getNumber('nonexistent', 50)).toBe(50)
    })

    it('无效值返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'count': 'not-a-number' }

      expect(store.getNumber('count', 50)).toBe(50)
    })

    it('解析 Infinity 返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'count': 'Infinity' }

      expect(store.getNumber('count', 50)).toBe(50)
    })

    it('解析 NaN 返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'count': 'NaN' }

      expect(store.getNumber('count', 50)).toBe(50)
    })
  })

  describe('getString', () => {
    it('返回存在的字符串值', () => {
      const store = useSettingsStore()
      store.settings = { 'app.name': '制造基地管理系统'}

      expect(store.getString('app.name', '')).toBe('制造基地管理系统')
    })

    it('空字符串返回默认值', () => {
      const store = useSettingsStore()
      store.settings = { 'app.name': '' }

      expect(store.getString('app.name', '默认名称')).toBe('默认名称')
    })

    it('不存在的 key 返回默认值', () => {
      const store = useSettingsStore()
      store.settings = {}

      expect(store.getString('nonexistent', 'default')).toBe('default')
    })
  })

  describe('getRefreshInterval', () => {
    it('返回配置的刷新间隔', () => {
      const store = useSettingsStore()
      store.settings = { 'dashboard.refresh_interval': '45' }

      expect(store.getRefreshInterval()).toBe(45)
    })

    it('无配置时返回默认值 30', () => {
      const store = useSettingsStore()
      store.settings = {}

      expect(store.getRefreshInterval()).toBe(30)
    })

    it('无效值时返回默认值 30', () => {
      const store = useSettingsStore()
      store.settings = { 'dashboard.refresh_interval': 'invalid' }

      expect(store.getRefreshInterval()).toBe(30)
    })
  })
})