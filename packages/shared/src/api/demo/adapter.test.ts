import { describe, it, expect, vi, beforeEach } from 'vitest'

/**
 * adapter.ts 测试：演示模式 HTTP 适配器
 *
 * 测试范围：
 * - shouldUseDemoAdapter：组合 isDemoMode 和 isDemoToken 检测
 * - demoAdapter：GET/POST/PUT/DELETE 请求分发
 * - wrapBody：模拟响应包装
 * - 错误处理与未知方法抛出
 */

vi.mock('./mode', () => ({
  isDemoMode: vi.fn(() => false),
  isDemoToken: vi.fn(() => false),
  DEMO_TOKEN_PREFIX: 'demo-token-',
}))

vi.mock('./seed', () => ({
  handleDemoGet: vi.fn(),
  handleDemoPost: vi.fn(),
  handleDemoPut: vi.fn(),
  handleDemoDelete: vi.fn(),
}))

const cryptoMock = {
  randomUUID: vi.fn(() => 'test-uuid-123'),
}
vi.stubGlobal('crypto', cryptoMock)

describe('shouldUseDemoAdapter', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('isDemoMode 为 true 时返回 true', async () => {
    const { isDemoMode } = await import('./mode')
    vi.mocked(isDemoMode).mockReturnValue(true)
    const { shouldUseDemoAdapter } = await import('./adapter')
    expect(shouldUseDemoAdapter()).toBe(true)
  })

  it('isDemoToken 为 true 时返回 true', async () => {
    const { isDemoToken } = await import('./mode')
    vi.mocked(isDemoToken).mockReturnValue(true)
    const { shouldUseDemoAdapter } = await import('./adapter')
    expect(shouldUseDemoAdapter()).toBe(true)
  })

  it('两者都为 false 时返回 false', async () => {
    const { isDemoMode, isDemoToken } = await import('./mode')
    vi.mocked(isDemoMode).mockReturnValue(false)
    vi.mocked(isDemoToken).mockReturnValue(false)
    const { shouldUseDemoAdapter } = await import('./adapter')
    expect(shouldUseDemoAdapter()).toBe(false)
  })
})

describe('wrapBody', () => {
  it('默认成功响应包装', async () => {
    const { wrapBody } = await import('./adapter')
    const config = { url: '/test', method: 'get' } as never
    const result = wrapBody(config, { id: '123' })
    expect(result.data.code).toBe(0)
    expect(result.data.message).toBe('success')
    expect(result.data.data).toEqual({ id: '123' })
    expect(result.data.trace_id).toBe('test-uuid-123')
    expect(result.status).toBe(200)
  })

  it('自定义 code 和 message', async () => {
    const { wrapBody } = await import('./adapter')
    const config = { url: '/test', method: 'post' } as never
    const result = wrapBody(config, null, 500, 'Custom Error')
    expect(result.data.code).toBe(500)
    expect(result.data.message).toBe('Custom Error')
    expect(result.data.data).toBe(null)
  })
})

describe('demoAdapter HTTP 方法分发', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('GET 请求调用 handleDemoGet', async () => {
    const { handleDemoGet } = await import('./seed')
    vi.mocked(handleDemoGet).mockReturnValue({ items: [] })
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/purchase/orders', method: 'get', params: {} } as never
    await demoAdapter(config)
    expect(handleDemoGet).toHaveBeenCalledWith('purchase/orders', {})
  })

  it('POST 请求调用 handleDemoPost', async () => {
    const { handleDemoPost } = await import('./seed')
    vi.mocked(handleDemoPost).mockReturnValue({ id: 'new-id' })
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/purchase/orders', method: 'post', data: { items: [] } } as never
    await demoAdapter(config)
    expect(handleDemoPost).toHaveBeenCalledWith('purchase/orders', { items: [] })
  })

  it('PUT 请求调用 handleDemoPut', async () => {
    const { handleDemoPut } = await import('./seed')
    vi.mocked(handleDemoPut).mockReturnValue({ updated: true })
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/purchase/orders/123', method: 'put', data: { status: 'approved' } } as never
    await demoAdapter(config)
    expect(handleDemoPut).toHaveBeenCalledWith('purchase/orders/123', { status: 'approved' })
  })

  it('DELETE 请求调用 handleDemoDelete', async () => {
    const { handleDemoDelete } = await import('./seed')
    vi.mocked(handleDemoDelete).mockReturnValue({ deleted: true })
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/purchase/orders/123', method: 'delete' } as never
    await demoAdapter(config)
    expect(handleDemoDelete).toHaveBeenCalledWith('purchase/orders/123')
  })

  it('未知方法抛出错误', async () => {
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/test', method: 'patch' } as never
    await expect(demoAdapter(config)).rejects.toThrow('演示模式暂不支持: PATCH /test')
  })

  it('handleDemoGet 抛出错误时返回 500 响应', async () => {
    const { handleDemoGet } = await import('./seed')
    vi.mocked(handleDemoGet).mockImplementation(() => {
      throw new Error('Not found')
    })
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/invalid', method: 'get', params: {} } as never
    const result = await demoAdapter(config)
    expect(result.data.code).toBe(500)
    expect(result.data.message).toBe('Not found')
  })
})

describe('URL 规范化', () => {
  it('去除前导斜杠', async () => {
    const { handleDemoGet } = await import('./seed')
    vi.mocked(handleDemoGet).mockReturnValue({})
    const { demoAdapter } = await import('./adapter')
    const config = { url: '/purchase/orders', method: 'get', params: {} } as never
    await demoAdapter(config)
    expect(handleDemoGet).toHaveBeenCalledWith('purchase/orders', {})
  })

  it('无斜杠 URL 保持不变', async () => {
    const { handleDemoGet } = await import('./seed')
    vi.mocked(handleDemoGet).mockReturnValue({})
    const { demoAdapter } = await import('./adapter')
    const config = { url: 'purchase/orders', method: 'get', params: {} } as never
    await demoAdapter(config)
    expect(handleDemoGet).toHaveBeenCalledWith('purchase/orders', {})
  })
})
