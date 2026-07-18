import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { withComposableHostSync } from '@/test-utils'
import { useBreakpoints } from './useBreakpoints'

/**
 * useBreakpoints 测试：响应式断点检测
 *
 * 测试范围：
 * - 初始 width 来自 window.innerWidth
 * - isMobile/isTablet/isDesktop 基于 matchMedia
 * - is(key) 函数返回各断点计算属性
 * - columns 基于宽度的列数计算
 * - resize 事件监听 + cleanup
 */

describe('useBreakpoints', () => {
  let originalInnerWidth: number
  let matchMediaMock: ReturnType<typeof vi.fn>

  beforeEach(() => {
    vi.clearAllMocks()
    originalInnerWidth = window.innerWidth

    // 默认 matchMedia 返回 matches: false
    matchMediaMock = vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    vi.stubGlobal('matchMedia', matchMediaMock)
  })

  afterEach(() => {
    Object.defineProperty(window, 'innerWidth', {
      value: originalInnerWidth,
      writable: true,
      configurable: true,
    })
  })

  function setInnerWidth(width: number) {
    Object.defineProperty(window, 'innerWidth', {
      value: width,
      writable: true,
      configurable: true,
    })
  }

  function setMatches(query: string, matches: boolean) {
    matchMediaMock.mockImplementation((q: string) => ({
      matches: q === query,
      media: q,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
  }

  describe('初始状态', () => {
    it('width 来自 window.innerWidth', () => {
      setInnerWidth(1280)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.width.value).toBe(1280)
      unmount()
    })
  })

  describe('isMobile / isTablet / isDesktop', () => {
    it('isMobile 检测 (max-width: 1023px)', () => {
      setMatches('(max-width: 1023px)', true)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.isMobile.value).toBe(true)
      expect(result.isTablet.value).toBe(false)
      unmount()
    })

    it('isTablet 检测 (min-width: 768px) and (max-width: 1023px)', () => {
      setMatches('(min-width: 768px) and (max-width: 1023px)', true)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.isTablet.value).toBe(true)
      unmount()
    })

    it('isDesktop 检测 (min-width: 1024px)', () => {
      setMatches('(min-width: 1024px)', true)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.isDesktop.value).toBe(true)
      unmount()
    })

    it('都不匹配时全为 false', () => {
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.isMobile.value).toBe(false)
      expect(result.isTablet.value).toBe(false)
      expect(result.isDesktop.value).toBe(false)
      unmount()
    })
  })

  describe('is(key) 函数', () => {
    it('返回指定断点的计算属性', () => {
      setMatches('(min-width: 1920px)', true)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      const is2xl = result.is('2xl')
      expect(is2xl.value).toBe(true)
      unmount()
    })

    it('未匹配的断点返回 false', () => {
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.is('xs').value).toBe(false)
      expect(result.is('xl').value).toBe(false)
      unmount()
    })

    it('支持所有预定义的断点 key', () => {
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      // 不抛错即可
      for (const key of ['xs', 'sm', 'md', 'lg', 'xl', '2xl', 'mobile', 'tablet', 'desktop'] as const) {
        expect(() => result.is(key).value).not.toThrow()
      }
      unmount()
    })
  })

  describe('columns 计算属性', () => {
    it('width < 576 返回 1 列', () => {
      setInnerWidth(400)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.columns.value).toBe(1)
      unmount()
    })

    it('576 ≤ width < 768 返回 2 列', () => {
      setInnerWidth(600)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.columns.value).toBe(2)
      unmount()
    })

    it('768 ≤ width < 1024 返回 2 列', () => {
      setInnerWidth(900)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.columns.value).toBe(2)
      unmount()
    })

    it('1024 ≤ width < 1440 返回 3 列', () => {
      setInnerWidth(1200)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.columns.value).toBe(3)
      unmount()
    })

    it('width ≥ 1440 返回 4 列', () => {
      setInnerWidth(1920)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.columns.value).toBe(4)
      unmount()
    })
  })

  describe('生命周期', () => {
    it('挂载时监听 resize 事件', () => {
      const addSpy = vi.spyOn(window, 'addEventListener')
      const { unmount } = withComposableHostSync(() => useBreakpoints())
      expect(addSpy).toHaveBeenCalledWith('resize', expect.any(Function), { passive: true })
      unmount()
    })

    it('卸载时移除 resize 监听', () => {
      const removeSpy = vi.spyOn(window, 'removeEventListener')
      const { unmount } = withComposableHostSync(() => useBreakpoints())
      removeSpy.mockClear()
      unmount()
      expect(removeSpy).toHaveBeenCalledWith('resize', expect.any(Function))
    })

    it('resize 事件触发时更新 width', () => {
      setInnerWidth(800)
      const { result, unmount } = withComposableHostSync(() => useBreakpoints())
      expect(result.width.value).toBe(800)

      setInnerWidth(1200)
      // 手动触发 resize 事件
      window.dispatchEvent(new Event('resize'))
      expect(result.width.value).toBe(1200)
      unmount()
    })
  })
})
