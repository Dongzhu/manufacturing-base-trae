import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useCapabilitiesStore } from './capabilities'

/**
 * capabilities.ts 测试：能力配置与降级逻辑
 *
 * 测试范围：
 * - bootstrap：远程能力获取与降级
 * - resolve：能力解析（远程优先，回退本地）
 * - all：返回所有能力
 */

vi.mock('@/api/capabilities', () => ({
  listEntityCapabilities: vi.fn(),
}))

vi.mock('@/config/entityCapabilities', () => ({
  ENTITY_CAPABILITIES: [
    { key: 'local_cap_1', create: true, update: true, delete: true, read: true },
    { key: 'local_cap_2', create: false, update: true, delete: false, read: true },
  ],
  getEntityCapability: (key: string) => {
    const map: Record<string, { key: string; create: boolean; update: boolean; delete: boolean; read: boolean }> = {
      local_cap_1: { key: 'local_cap_1', create: true, update: true, delete: true, read: true },
      local_cap_2: { key: 'local_cap_2', create: false, update: true, delete: false, read: true },
    }
    return map[key]
  },
}))

describe('useCapabilitiesStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  describe('初始状态', () => {
    it('ready 初始为 false', () => {
      const store = useCapabilitiesStore()
      expect(store.ready).toBe(false)
    })

    it('remote 初始为空对象', () => {
      const store = useCapabilitiesStore()
      expect(store.remote).toEqual({})
    })
  })

  describe('bootstrap', () => {
    it('成功获取远程能力并标记 ready', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'remote_cap_1', create: true, update: true, delete: false, read: true },
        { key: 'remote_cap_2', create: false, update: true, delete: true, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      expect(store.ready).toBe(false)

      await store.bootstrap()

      expect(store.ready).toBe(true)
      expect(store.remote).toEqual({
        remote_cap_1: { key: 'remote_cap_1', create: true, update: true, delete: false, read: true },
        remote_cap_2: { key: 'remote_cap_2', create: false, update: true, delete: true, read: true },
      })
    })

    it('获取失败降级到空对象并标记 ready', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockRejectedValue(new Error('Network error'))

      const store = useCapabilitiesStore()
      await store.bootstrap()

      expect(store.ready).toBe(true)
      expect(store.remote).toEqual({})
    })

    it('重复调用跳过获取', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'cap', create: true, update: true, delete: true, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()
      await store.bootstrap()

      expect(listEntityCapabilities).toHaveBeenCalledTimes(1)
    })

    it('响应为 null/undefined 时处理为空数组', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue(null as unknown as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      expect(store.remote).toEqual({})
    })
  })

  describe('resolve', () => {
    it('返回远程能力（优先）', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'shared_key', create: false, update: true, delete: false, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      const resolved = store.resolve('shared_key')
      expect(resolved?.create).toBe(false) // 远程值
      expect(resolved?.update).toBe(true)
    })

    it('远程不存在时回退到本地', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'remote_only', create: true, update: true, delete: true, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      const resolved = store.resolve('local_cap_1')
      expect(resolved?.key).toBe('local_cap_1')
      expect(resolved?.create).toBe(true) // 本地值
    })

    it('都不存在时返回 undefined', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      const resolved = store.resolve('nonexistent_capability')
      expect(resolved).toBeUndefined()
    })

    it('未 bootstrap 时回退到本地', () => {
      const store = useCapabilitiesStore()
      const resolved = store.resolve('local_cap_1')
      expect(resolved?.key).toBe('local_cap_1')
    })
  })

  describe('all', () => {
    it('有远程能力时返回远程', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'remote_1', create: true, update: true, delete: true, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      const all = store.all()
      expect(all.length).toBe(1)
      expect(all[0].key).toBe('remote_1')
    })

    it('无远程能力时返回本地', () => {
      const store = useCapabilitiesStore()
      const all = store.all()
      expect(all.length).toBe(2)
      expect(all.map(c => c.key)).toContain('local_cap_1')
      expect(all.map(c => c.key)).toContain('local_cap_2')
    })

    it('返回数组而非对象', async () => {
      const { listEntityCapabilities } = await import('@/api/capabilities')
      vi.mocked(listEntityCapabilities).mockResolvedValue({ data: [
        { key: 'cap', create: true, update: true, delete: true, read: true },
      ] } as any)

      const store = useCapabilitiesStore()
      await store.bootstrap()

      const all = store.all()
      expect(Array.isArray(all)).toBe(true)
    })
  })
})
