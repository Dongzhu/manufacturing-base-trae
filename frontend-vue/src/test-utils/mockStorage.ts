import { vi } from 'vitest'

/**
 * 内存版 Web Storage mock，提供与 localStorage/sessionStorage 一致的接口。
 *
 * 背景：jsdom 的 localStorage 在某些场景下会抛 SecurityError（特别是 origin 为空时），
 * 且测试需要可观测的 getItem/setItem 调用次数，故统一提供此工厂。
 *
 * 使用方式：
 *   import { stubLocalStorage } from '@/test-utils'
 *   const storage = stubLocalStorage()           // 全局替换
 *   storage.setItem('token', 'abc')
 *   expect(storage.getItem('token')).toBe('abc')
 *   storage.store                                 // 直接读取底层 store（调试用）
 *   storage.reset()                               // 清空
 */
export interface MockStorage {
  getItem: ReturnType<typeof vi.fn>
  setItem: ReturnType<typeof vi.fn>
  removeItem: ReturnType<typeof vi.fn>
  clear: ReturnType<typeof vi.fn>
  key: ReturnType<typeof vi.fn>
  /** 底层 store，便于断言 */
  store: Record<string, string>
  /** 清空 store 但保留 mock 引用 */
  reset: () => void
}

export function createMockStorage(initial: Record<string, string> = {}): MockStorage {
  let store: Record<string, string> = { ...initial }
  const storage: MockStorage = {
    getItem: vi.fn((key: string) => store[key] ?? null),
    setItem: vi.fn((key: string, value: string) => {
      store[key] = String(value)
    }),
    removeItem: vi.fn((key: string) => {
      delete store[key]
    }),
    clear: vi.fn(() => {
      store = {}
    }),
    key: vi.fn((index: number) => Object.keys(store)[index] ?? null),
    get store() {
      return store
    },
    reset: () => {
      store = {}
    },
  }
  return storage
}

/**
 * 把 localStorage / sessionStorage 替换为内存版。
 * 返回 mock 引用，便于测试中读取 store 或重置。
 *
 * 注意：每次调用会替换全局，不会自动恢复。在 beforeEach 中调用即可。
 */
export function stubStorage(
  target: 'localStorage' | 'sessionStorage' = 'localStorage',
  initial: Record<string, string> = {},
): MockStorage {
  const storage = createMockStorage(initial)
  vi.stubGlobal(target, storage)
  return storage
}
