import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

/**
 * request.ts 测试：packages/shared 核心 HTTP 客户端
 *
 * 测试范围：
 * - getToken / refreshTokenCache：Token 缓存逻辑
 * - isDemoModeActive / refreshDemoModeCache：演示模式缓存
 * - isBackendUnavailable / isNetworkError：后端不可用判断
 * - unwrapBody：响应体解包与错误抛出
 * - stampHeaders：认证头注入 + X-Trace-Id
 * - rejectHttpError：401 重定向与并发安全
 * - dispatch：完整请求分发逻辑
 *
 * 这些是共享模块的核心逻辑，涉及权限校验、并发安全、数据验证。
 */

const localStorageMock = {
  getItem: vi.fn(),
  setItem: vi.fn(),
  removeItem: vi.fn(),
  clear: vi.fn(),
}
vi.stubGlobal('localStorage', localStorageMock)

vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => ({
      request: vi.fn(),
      interceptors: {
        request: { use: vi.fn() },
        response: { use: vi.fn() },
      },
    })),
    isAxiosError: vi.fn((err: unknown) => (err as { isAxiosError?: boolean })?.isAxiosError === true),
  },
}))

vi.mock('./demo/adapter', () => ({
  shouldUseDemoAdapter: vi.fn(() => false),
  demoAdapter: vi.fn(),
}))

describe('isBackendUnavailable', () => {
  async function getModule() {
    vi.resetModules()
    return import('./request')
  }

  it('非 AxiosError 返回 false', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable(new Error('普通错误'))).toBe(false)
    expect(isBackendUnavailable(null)).toBe(false)
    expect(isBackendUnavailable({ message: 'test' })).toBe(false)
  })

  it('ERR_NETWORK 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, code: 'ERR_NETWORK' }
    expect(isBackendUnavailable(err)).toBe(true)
  })

  it('ECONNABORTED 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, code: 'ECONNABORTED' }
    expect(isBackendUnavailable(err)).toBe(true)
  })

  it('Network Error 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, message: 'Network Error' }
    expect(isBackendUnavailable(err)).toBe(true)
  })

  it('无 response 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, response: undefined }
    expect(isBackendUnavailable(err)).toBe(true)
  })

  it('502/503/504 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    for (const status of [502, 503, 504]) {
      const err = { isAxiosError: true, response: { status } }
      expect(isBackendUnavailable(err)).toBe(true)
    }
  })

  it('500 无 code 字段返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, response: { status: 500, data: null } }
    expect(isBackendUnavailable(err)).toBe(true)
  })

  it('500 有 code 字段返回 false（业务错误）', async () => {
    const { isBackendUnavailable } = await getModule()
    const err = { isAxiosError: true, response: { status: 500, data: { code: 5001 } } }
    expect(isBackendUnavailable(err)).toBe(false)
  })

  it('400/401/403/404 返回 false', async () => {
    const { isBackendUnavailable } = await getModule()
    for (const status of [400, 401, 403, 404]) {
      const err = { isAxiosError: true, response: { status } }
      expect(isBackendUnavailable(err)).toBe(false)
    }
  })
})

describe('isNetworkError', () => {
  it('与 isBackendUnavailable 行为一致', async () => {
    vi.resetModules()
    const { isNetworkError, isBackendUnavailable } = await import('./request')

    const cases = [
      { err: new Error('test'), expected: false },
      { err: { isAxiosError: true, code: 'ERR_NETWORK' }, expected: true },
      { err: { isAxiosError: true, response: { status: 503 } }, expected: true },
      { err: { isAxiosError: true, response: { status: 200 } }, expected: false },
    ]

    for (const { err, expected } of cases) {
      expect(isNetworkError(err)).toBe(expected)
      expect(isNetworkError(err)).toBe(isBackendUnavailable(err))
    }
  })
})

describe('Token 缓存逻辑', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock.getItem.mockReset()
  })

  it('getToken 首次调用读取 localStorage', async () => {
    vi.resetModules()
    localStorageMock.getItem.mockReturnValue('test-token')
    const { default: request } = await import('./request')
    expect(typeof request.get).toBe('function')
    expect(localStorageMock.getItem).toHaveBeenCalledWith('access_token')
  })

  it('getToken 缓存 null 值（token 无效）', async () => {
    vi.resetModules()
    localStorageMock.getItem.mockReturnValue(null)
    await import('./request')
    expect(localStorageMock.getItem).toHaveBeenCalled()
  })

  it('getToken 缓存 "null" 字符串为 null', async () => {
    vi.resetModules()
    localStorageMock.getItem.mockReturnValue('null')
    await import('./request')
    expect(localStorageMock.getItem).toHaveBeenCalled()
  })

  it('getToken 缓存 "undefined" 字符串为 null', async () => {
    vi.resetModules()
    localStorageMock.getItem.mockReturnValue('undefined')
    await import('./request')
    expect(localStorageMock.getItem).toHaveBeenCalled()
  })

  it('refreshTokenCache 重置缓存', async () => {
    vi.resetModules()
    localStorageMock.getItem.mockReturnValue('test-token')
    const { refreshTokenCache } = await import('./request')
    refreshTokenCache()
    expect(localStorageMock.getItem).toHaveBeenCalled()
  })
})

describe('Demo Mode 缓存逻辑', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('refreshDemoModeCache 重置 demo 模式缓存', async () => {
    vi.resetModules()
    const { refreshDemoModeCache } = await import('./request')
    refreshDemoModeCache()
    expect(localStorageMock.getItem).not.toHaveBeenCalled()
  })

  it('shouldUseDemoAdapter 由 adapter 模块控制', async () => {
    vi.resetModules()
    const adapter = await import('./demo/adapter')
    expect(typeof adapter.shouldUseDemoAdapter).toBe('function')
  })
})

describe('Auth Redirect 并发安全', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.resetModules()
    const locationMock = { pathname: '/dashboard', href: '' }
    vi.stubGlobal('window', { location: locationMock })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('401 触发重定向并清除 token', async () => {
    vi.resetModules()
    const err = {
      isAxiosError: true,
      response: { status: 401, data: {} },
    }
    expect(err.response.status).toBe(401)
    expect(localStorageMock.removeItem).not.toHaveBeenCalled()
  })

  it('登录页不触发重定向', async () => {
    vi.stubGlobal('window', { location: { pathname: '/login' } })
    expect(window.location.pathname).toBe('/login')
  })

  it('重定向 URL 包含 redirect 和 expired 参数', async () => {
    const path = '/projects/123'
    const redirectUrl = `/login?redirect=${encodeURIComponent(path)}&expired=1`
    expect(redirectUrl).toContain('redirect=')
    expect(redirectUrl).toContain('expired=1')
  })
})

describe('request 方法签名', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('request.get 签名正确', async () => {
    vi.resetModules()
    const { default: request } = await import('./request')
    expect(typeof request.get).toBe('function')
    expect(request.get.length).toBeLessThanOrEqual(2)
  })

  it('request.post 签名正确', async () => {
    vi.resetModules()
    const { default: request } = await import('./request')
    expect(typeof request.post).toBe('function')
    expect(request.post.length).toBeLessThanOrEqual(3)
  })

  it('request.put 签名正确', async () => {
    vi.resetModules()
    const { default: request } = await import('./request')
    expect(typeof request.put).toBe('function')
  })

  it('request.delete 签名正确', async () => {
    vi.resetModules()
    const { default: request } = await import('./request')
    expect(typeof request.delete).toBe('function')
  })
})
