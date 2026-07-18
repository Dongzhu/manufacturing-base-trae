/**
 * vitest 全局 setup 文件（在 vitest.config.ts 的 setupFiles 中引用）。
 *
 * 职责：
 *  1. 提供稳定的 jsdom 全局环境（matchMedia / IntersectionObserver / ResizeObserver / scrollTo）
 *  2. 安装默认 localStorage / sessionStorage 内存版（测试可按需覆盖）
 *  3. 抑制已知噪音警告（如 useMessage 缺 provider）
 *
 * 不做的事：
 *  - 不自动创建 Pinia（不同测试对 Pinia 需求不同，强制全局会污染）
 *  - 不重置 mock（已在 beforeEach 由 vi.clearAllMocks 处理）
 *
 * 注意：本文件会在所有测试文件（含 node 环境的 api/utils/domain/config 测试）
 * 执行前运行，因此所有浏览器 API 注入必须用 `typeof window !== 'undefined'` 守卫。
 */

import { vi, beforeEach } from 'vitest'
import { createMockStorage } from './mockStorage'

const isBrowserEnv = typeof window !== 'undefined'

// ─────────────────────────────────────────────────────────────
// 1. Web Storage：默认安装内存版（避免 jsdom 在某些场景抛 SecurityError）
//    node 环境没有 localStorage，需先检测
// ─────────────────────────────────────────────────────────────
const localStorageMock = createMockStorage()
const sessionStorageMock = createMockStorage()

if (isBrowserEnv) {
  vi.stubGlobal('localStorage', localStorageMock)
  vi.stubGlobal('sessionStorage', sessionStorageMock)
}

;(globalThis as any).__localStorageMock = localStorageMock
;(globalThis as any).__sessionStorageMock = sessionStorageMock

// ─────────────────────────────────────────────────────────────
// 2. 浏览器专属 API：仅在 jsdom 环境注入
// ─────────────────────────────────────────────────────────────
if (isBrowserEnv) {
  // matchMedia：jsdom 不实现，naive-ui 等 UI 库会调用
  if (!window.matchMedia) {
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
  }

  // IntersectionObserver / ResizeObserver：jsdom 不实现
  class MockIntersectionObserver {
    observe = vi.fn()
    unobserve = vi.fn()
    disconnect = vi.fn()
    takeRecords = vi.fn(() => [])
  }
  class MockResizeObserver {
    observe = vi.fn()
    unobserve = vi.fn()
    disconnect = vi.fn()
  }
  vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
  vi.stubGlobal('ResizeObserver', MockResizeObserver)

  // window.scrollTo：jsdom 默认抛 "Not implemented"
  window.scrollTo = vi.fn() as any

  // URL.createObjectURL / revokeObjectURL：jsdom 不实现
  if (!URL.createObjectURL) {
    URL.createObjectURL = vi.fn(() => 'blob:mock')
  }
  if (!URL.revokeObjectURL) {
    URL.revokeObjectURL = vi.fn()
  }
}

// ─────────────────────────────────────────────────────────────
// 3. 全局 beforeEach：每个测试前清空 storage（保留 mock 引用）
// ─────────────────────────────────────────────────────────────
beforeEach(() => {
  localStorageMock.reset()
  sessionStorageMock.reset()
})

// ─────────────────────────────────────────────────────────────
// 4. 默认错误抑制：naive-ui 在无 provider 时会 console.error
//    这些是测试环境正常的缺失，不影响断言
// ─────────────────────────────────────────────────────────────
if (isBrowserEnv) {
  const originalConsoleError = console.error
  console.error = (...args: unknown[]) => {
    const msg = args[0]
    if (typeof msg === 'string') {
      if (
        msg.includes('naive-ui') ||
        msg.includes('No provider') ||
        (msg.includes('inject') && msg.includes('api'))
      ) {
        return
      }
    }
    originalConsoleError(...args)
  }
}

export {}
