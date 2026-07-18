/**
 * useResponsiveContainer - 响应式容器 composable 单元测试
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// mock window.innerWidth + matchMedia
function setViewport(width: number) {
  Object.defineProperty(window, 'innerWidth', { value: width, writable: true, configurable: true })
  Object.defineProperty(window, 'matchMedia', {
    value: vi.fn().mockImplementation((q: string) => {
      // 解析查询字符串提取 max-width / min-width
      const maxMatch = q.match(/max-width:\s*(\d+)px/)
      const minMatch = q.match(/min-width:\s*(\d+)px/)
      let matches = true
      if (maxMatch && width > Number(maxMatch[1])) matches = false
      if (minMatch && width < Number(minMatch[1])) matches = false
      return {
        matches,
        media: q,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      }
    }),
    writable: true,
    configurable: true,
  })
  window.dispatchEvent(new Event('resize'))
}

describe('useResponsiveContainer', () => {
  beforeEach(() => {
    setViewport(1280)
  })

  afterEach(() => {
    vi.resetModules()
  })

  it('桌面端 modal 走 standard 宽度', async () => {
    setViewport(1400)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { modalWidth } = useResponsiveContainer()
    expect(modalWidth('standard')).toBe('520px')
    expect(modalWidth('wide')).toBe('720px')
    expect(modalWidth('narrow')).toBe('320px')
  })

  it('移动端 modal 走 96% 宽度（full 模式）', async () => {
    setViewport(480)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { modalWidth } = useResponsiveContainer()
    expect(modalWidth('standard')).toBe('96%')
  })

  it('平板 modal 中等降级', async () => {
    setViewport(900)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { modalWidth } = useResponsiveContainer()
    expect(modalWidth('wide')).toBe('520px')
    expect(modalWidth('standard')).toBe('320px')
  })

  it('drawerWidth 移动端返回 100%', async () => {
    setViewport(480)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { drawerWidth } = useResponsiveContainer()
    expect(drawerWidth('wide')).toBe('100%')
  })

  it('drawerWidth 桌面端返回像素值', async () => {
    setViewport(1400)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { drawerWidth } = useResponsiveContainer()
    expect(drawerWidth('wide')).toBe('720px')
  })

  it('formMaxWidth 在不同屏幕下有合理上限', async () => {
    setViewport(1400)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { formMaxWidth } = useResponsiveContainer()
    expect(formMaxWidth.value).toBe('720px')
  })

  it('forceFull 模式强制返回百分比', async () => {
    setViewport(1400)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { modalWidth } = useResponsiveContainer({ forceFull: true })
    expect(modalWidth('standard')).toBe('96%')
  })

  it('支持自定义 widths 覆盖默认值', async () => {
    setViewport(1400)
    const { useResponsiveContainer } = await import('@/composables/useResponsiveContainer')
    const { modalWidth } = useResponsiveContainer({ widths: { wide: 1000 } })
    expect(modalWidth('wide')).toBe('1000px')
  })
})
