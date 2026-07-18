import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

/**
 * request.ts 测试：HTTP 客户端核心逻辑
 *
 * 测试范围：
 * - isBackendUnavailable / isNetworkError：后端不可用判断
 * - dispatch：端到端请求流程（成功、业务错误、网络错误、401 重定向）
 * - stampHeaders：认证头注入（通过 dispatch 间接验证）
 * - unwrapBody：响应体解包（通过 dispatch 间接验证）
 * - request.get/post/put/delete 方法签名
 */

// ── 共享 mock 状态（vi.hoisted 保证在 vi.mock 之前初始化）──
const { mockRequest, mockState } = vi.hoisted(() => {
  const mockState: {
    response: { data: unknown } | null
    error: unknown
    demoResponse: { data: unknown } | null
    demoError: unknown
    shouldUseDemo: boolean
    backendAvailable: boolean
    backendCheckResult: boolean
  } = {
    response: { data: { id: 'default' } },
    error: null,
    demoResponse: null,
    demoError: null,
    shouldUseDemo: false,
    backendAvailable: true,
    backendCheckResult: true,
  }
  const mockRequest = vi.fn(async () => {
    if (mockState.error) throw mockState.error
    return mockState.response
  })
  return { mockRequest, mockState }
})

vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => ({
      request: mockRequest,
      interceptors: {
        request: { use: vi.fn() },
        response: { use: vi.fn() },
      },
    })),
    isAxiosError: vi.fn((err: unknown) => {
      const e = err as { isAxiosError?: boolean }
      return e?.isAxiosError === true
    }),
  },
}))

const localStorageMock = {
  getItem: vi.fn(),
  setItem: vi.fn(),
  removeItem: vi.fn(),
  clear: vi.fn(),
}
vi.stubGlobal('localStorage', localStorageMock)

vi.mock('./demo/adapter', () => ({
  shouldUseDemoAdapter: vi.fn(() => mockState.shouldUseDemo),
  demoAdapter: vi.fn(async () => {
    if (mockState.demoError) throw mockState.demoError
    return mockState.demoResponse ?? { data: { demo: true } }
  }),
  checkBackendAvailability: vi.fn(async () => mockState.backendCheckResult),
  isBackendAvailable: vi.fn(() => mockState.backendAvailable),
}))

vi.mock('./demo/mode', () => ({
  isDemoToken: vi.fn(() => false),
  disableDemoMode: vi.fn(),
}))

// ── 测试辅助 ──
async function getModule() {
  vi.resetModules()
  return import('./request')
}

function resetMockState() {
  mockState.response = { data: { id: 'default' } }
  mockState.error = null
  mockState.demoResponse = null
  mockState.demoError = null
  mockState.shouldUseDemo = false
  mockState.backendAvailable = true
  mockState.backendCheckResult = true
}

// ── isBackendUnavailable ──

describe('isBackendUnavailable', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
  })

  it('非 AxiosError 返回 false', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable(new Error('普通错误'))).toBe(false)
    expect(isBackendUnavailable(null)).toBe(false)
    expect(isBackendUnavailable({ message: 'test' })).toBe(false)
  })

  it('ERR_NETWORK 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, code: 'ERR_NETWORK' })).toBe(true)
  })

  it('ECONNABORTED 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, code: 'ECONNABORTED' })).toBe(true)
  })

  it('Network Error 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, message: 'Network Error' })).toBe(true)
  })

  it('无 response 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, response: undefined })).toBe(true)
  })

  it('502/503/504 返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    for (const status of [502, 503, 504]) {
      expect(isBackendUnavailable({ isAxiosError: true, response: { status } })).toBe(true)
    }
  })

  it('500 无 code 字段返回 true', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, response: { status: 500, data: null } })).toBe(true)
  })

  it('500 有 code 字段返回 false（业务错误）', async () => {
    const { isBackendUnavailable } = await getModule()
    expect(isBackendUnavailable({ isAxiosError: true, response: { status: 500, data: { code: 5001 } } })).toBe(false)
  })

  it('其他状态码返回 false', async () => {
    const { isBackendUnavailable } = await getModule()
    for (const status of [200, 400, 401, 403, 404]) {
      expect(isBackendUnavailable({ isAxiosError: true, response: { status } })).toBe(false)
    }
  })
})

// ── isNetworkError ──

describe('isNetworkError', () => {
  it('与 isBackendUnavailable 行为一致', async () => {
    const { isNetworkError, isBackendUnavailable } = await getModule()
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

// ── dispatch：成功路径 ──

describe('dispatch 成功路径', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
    vi.stubGlobal('localStorage', localStorageMock)
    localStorageMock.getItem.mockReturnValue('test-token-123')
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'trace-id-mock') })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('GET 请求返回解包后的数据', async () => {
    mockState.response = { data: { id: '123', name: 'test' } }
    const { default: request } = await getModule()
    const result = await request.get('/test')
    expect(result).toEqual({ id: '123', name: 'test' })
    expect(mockRequest).toHaveBeenCalledOnce()
    const config = mockRequest.mock.calls[0][0]
    expect(config.method).toBe('get')
    expect(config.url).toBe('/test')
  })

  it('POST 请求传递 data 和 method', async () => {
    mockState.response = { data: { success: true } }
    const { default: request } = await getModule()
    const result = await request.post('/items', { name: 'foo' })
    expect(result).toEqual({ success: true })
    const config = mockRequest.mock.calls[0][0]
    expect(config.method).toBe('post')
    expect(config.url).toBe('/items')
    expect(config.data).toEqual({ name: 'foo' })
  })

  it('PUT 请求传递 data 和 method', async () => {
    mockState.response = { data: { updated: true } }
    const { default: request } = await getModule()
    await request.put('/items/1', { name: 'bar' })
    const config = mockRequest.mock.calls[0][0]
    expect(config.method).toBe('put')
    expect(config.data).toEqual({ name: 'bar' })
  })

  it('DELETE 请求正确传递 method', async () => {
    mockState.response = { data: { deleted: true } }
    const { default: request } = await getModule()
    await request.delete('/items/1')
    const config = mockRequest.mock.calls[0][0]
    expect(config.method).toBe('delete')
    expect(config.url).toBe('/items/1')
  })

  it('响应包含 code:0 时不抛错并返回完整 body', async () => {
    mockState.response = { data: { code: 0, data: { id: '1' }, message: 'ok' } }
    const { default: request } = await getModule()
    const result = await request.get('/test')
    expect(result).toEqual({ code: 0, data: { id: '1' }, message: 'ok' })
  })
})

// ── dispatch：stampHeaders 头注入 ──

describe('stampHeaders 头注入', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
    vi.stubGlobal('localStorage', localStorageMock)
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'uuid-trace-123') })
  })

  it('有 token 时注入 Authorization Bearer', async () => {
    localStorageMock.getItem.mockReturnValue('my-jwt-token')
    const { default: request } = await getModule()
    await request.get('/test')
    const config = mockRequest.mock.calls[0][0]
    expect(config.headers.Authorization).toBe('Bearer my-jwt-token')
  })

  it('注入 X-Trace-Id', async () => {
    const { default: request } = await getModule()
    await request.get('/test')
    const config = mockRequest.mock.calls[0][0]
    expect(config.headers['X-Trace-Id']).toBe('uuid-trace-123')
  })

  it('无 token 时不注入 Authorization', async () => {
    localStorageMock.getItem.mockReturnValue(null)
    const { default: request } = await getModule()
    await request.get('/test')
    const config = mockRequest.mock.calls[0][0]
    expect(config.headers.Authorization).toBeUndefined()
  })

  it('自定义 headers 被保留', async () => {
    localStorageMock.getItem.mockReturnValue('tok')
    const { default: request } = await getModule()
    await request.get('/test', { headers: { 'X-Custom': 'custom-val' } })
    const config = mockRequest.mock.calls[0][0]
    expect(config.headers['X-Custom']).toBe('custom-val')
    expect(config.headers.Authorization).toBe('Bearer tok')
  })
})

// ── dispatch：业务错误（unwrapBody 抛错）──

describe('dispatch 业务错误', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
    vi.stubGlobal('localStorage', localStorageMock)
    localStorageMock.getItem.mockReturnValue('tok')
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'trace') })
  })

  it('code 非 0 抛出 Error', async () => {
    mockState.response = { data: { code: 5001, message: '库存不足' } }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('库存不足')
  })

  it('code 非 0 无 message 时抛出"请求失败"', async () => {
    mockState.response = { data: { code: 9999 } }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('请求失败')
  })

  it('success=false 抛出 Error', async () => {
    mockState.response = { data: { success: false, message: '操作失败' } }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('操作失败')
  })

  it('success=false 无 message 时抛出"请求失败"', async () => {
    mockState.response = { data: { success: false } }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('请求失败')
  })
})

// ── dispatch：HTTP 错误与 401 重定向 ──

describe('dispatch HTTP 错误处理', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
    vi.stubGlobal('localStorage', localStorageMock)
    localStorageMock.getItem.mockReturnValue('tok')
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'trace') })
    const locationMock = { pathname: '/dashboard', href: '' }
    vi.stubGlobal('window', { location: locationMock })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('404 错误抛出包含 status 的 Error', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Request failed with status 404',
      response: { status: 404, data: { message: '资源不存在' } },
    }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toMatchObject({
      message: '资源不存在',
      status: 404,
    })
  })

  it('404 无 message 时使用 axios message', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Request failed with status 404',
      response: { status: 404, data: null },
    }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('Request failed with status 404')
  })

  it('401 清除 token 并重定向到登录页', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Unauthorized',
      response: { status: 401, data: {} },
    }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow()
    expect(localStorageMock.removeItem).toHaveBeenCalledWith('access_token')
    expect(localStorageMock.removeItem).toHaveBeenCalledWith('user')
  })

  it('401 在登录页时不重定向', async () => {
    vi.stubGlobal('window', { location: { pathname: '/login', href: '' } })
    mockState.error = {
      isAxiosError: true,
      message: 'Unauthorized',
      response: { status: 401, data: {} },
    }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow()
    // href 不应被修改
    expect(window.location.href).toBe('')
  })

  it('500 有 code 字段抛出业务错误（非网络错误）', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Internal Server Error',
      response: { status: 500, data: { code: 5001, message: '数据库异常' } },
    }
    const { default: request } = await getModule()
    try {
      await request.get('/test')
      expect.fail('应抛出错误')
    } catch (e) {
      expect((e as Error).message).toBe('数据库异常')
      expect((e as { status?: number }).status).toBe(500)
      expect((e as { isNetworkError?: boolean }).isNetworkError).toBeUndefined()
    }
  })

  it('网络错误标记 isNetworkError', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Network Error',
      response: undefined,
    }
    // 后端不可用 → 降级到 demo adapter
    mockState.backendAvailable = false
    mockState.backendCheckResult = false
    mockState.demoResponse = { data: { fallback: true } }

    const { default: request } = await getModule()
    const result = await request.get('/test')
    // 网络错误时降级到 demo adapter
    expect(result).toEqual({ fallback: true })
  })

  it('非 AxiosError 抛出原始错误', async () => {
    mockState.error = new Error('普通错误')
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('普通错误')
  })
})

// ── dispatch：Demo 模式降级 ──

describe('dispatch Demo 模式', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
    vi.stubGlobal('localStorage', localStorageMock)
    localStorageMock.getItem.mockReturnValue('tok')
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'trace') })
  })

  it('shouldUseDemoAdapter=true 时使用 demo adapter', async () => {
    mockState.shouldUseDemo = true
    mockState.demoResponse = { data: { demo: true, source: 'adapter' } }
    const { default: request } = await getModule()
    const result = await request.get('/test')
    expect(result).toEqual({ demo: true, source: 'adapter' })
    // 不应调用 httpClient.request
    expect(mockRequest).not.toHaveBeenCalled()
  })

  it('Demo adapter 返回 code 非 0 时抛出错误', async () => {
    mockState.shouldUseDemo = true
    mockState.demoResponse = { data: { code: 4001, message: 'Demo 模式不支持' } }
    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow('Demo 模式不支持')
  })

  it('网络错误且后端不可用时降级到 demo adapter', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Network Error',
      response: undefined,
    }
    mockState.backendAvailable = false
    mockState.backendCheckResult = false
    mockState.demoResponse = { data: { degraded: true } }

    const { default: request } = await getModule()
    const result = await request.get('/test')
    expect(result).toEqual({ degraded: true })
  })

  it('网络错误但后端可用时不降级（抛出错误）', async () => {
    mockState.error = {
      isAxiosError: true,
      message: 'Network Error',
      response: undefined,
    }
    mockState.backendAvailable = true
    mockState.backendCheckResult = true

    const { default: request } = await getModule()
    await expect(request.get('/test')).rejects.toThrow()
  })
})

// ── request 方法签名 ──

describe('request 方法签名', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetMockState()
  })

  it('request.get 是函数', async () => {
    const { default: request } = await getModule()
    expect(typeof request.get).toBe('function')
  })

  it('request.post 是函数', async () => {
    const { default: request } = await getModule()
    expect(typeof request.post).toBe('function')
  })

  it('request.put 是函数', async () => {
    const { default: request } = await getModule()
    expect(typeof request.put).toBe('function')
  })

  it('request.delete 是函数', async () => {
    const { default: request } = await getModule()
    expect(typeof request.delete).toBe('function')
  })
})
