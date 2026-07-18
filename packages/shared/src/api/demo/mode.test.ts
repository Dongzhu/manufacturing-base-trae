import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

/**
 * mode.ts 测试：演示模式检测与 Token 管理
 *
 * 测试范围：
 * - isDemoMode：localStorage.demo_mode === 'true' 检测
 * - isDemoToken：token 前缀 'demo-token-' 检测
 * - enableDemoMode / disableDemoMode：模式开关
 * - createDemoToken：生成带前缀的演示 token
 */

const localStorageMock = {
  getItem: vi.fn(),
  setItem: vi.fn(),
  removeItem: vi.fn(),
  clear: vi.fn(),
}
vi.stubGlobal('localStorage', localStorageMock)

describe('isDemoMode', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock.getItem.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('demo_mode 为 "true" 时返回 true', () => {
    localStorageMock.getItem.mockReturnValue('true')
    vi.isDemoModeModule = true
    const { isDemoMode } = require('./mode')
    expect(isDemoMode()).toBe(true)
  })

  it('demo_mode 为 "false" 时返回 false', () => {
    localStorageMock.getItem.mockReturnValue('false')
    const { isDemoMode } = require('./mode')
    expect(isDemoMode()).toBe(false)
  })

  it('demo_mode 不存在时返回 false', () => {
    localStorageMock.getItem.mockReturnValue(null)
    const { isDemoMode } = require('./mode')
    expect(isDemoMode()).toBe(false)
  })
})

describe('isDemoToken', () => {
  it('以 "demo-token-" 开头的 token 返回 true', () => {
    const { isDemoToken } = require('./mode')
    expect(isDemoToken('demo-token-12345678')).toBe(true)
    expect(isDemoToken('demo-token-abc')).toBe(true)
  })

  it('普通 token 返回 false', () => {
    const { isDemoToken } = require('./mode')
    expect(isDemoToken('eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9')).toBe(false)
    expect(isDemoToken('Bearer token123')).toBe(false)
  })

  it('null / undefined / 空字符串返回 false', () => {
    const { isDemoToken } = require('./mode')
    expect(isDemoToken(null)).toBe(false)
    expect(isDemoToken(undefined)).toBe(false)
    expect(isDemoToken('')).toBe(false)
  })

  it('仅前缀无后续字符返回 false（startsWith 但非空）', () => {
    const { isDemoToken } = require('./mode')
    expect(isDemoToken('demo-token-')).toBe(false)
  })
})

describe('enableDemoMode / disableDemoMode', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('enableDemoMode 设置 localStorage', () => {
    const { enableDemoMode } = require('./mode')
    enableDemoMode()
    expect(localStorageMock.setItem).toHaveBeenCalledWith('demo_mode', 'true')
  })

  it('disableDemoMode 移除 localStorage', () => {
    const { disableDemoMode } = require('./mode')
    disableDemoMode()
    expect(localStorageMock.removeItem).toHaveBeenCalledWith('demo_mode')
  })
})

describe('createDemoToken', () => {
  it('生成以 demo-token- 为前缀的 token', () => {
    const { createDemoToken } = require('./mode')
    const token = createDemoToken()
    expect(token.startsWith('demo-token-')).toBe(true)
  })

  it('每次调用生成不同的 token', () => {
    const { createDemoToken } = require('./mode')
    const token1 = createDemoToken()
    const token2 = createDemoToken()
    expect(token1).not.toBe(token2)
  })

  it('生成的 token 符合 UUID 格式长度', () => {
    const { createDemoToken } = require('./mode')
    const token = createDemoToken()
    const suffix = token.replace('demo-token-', '')
    expect(suffix.length).toBe(36) // UUID format
  })
})
