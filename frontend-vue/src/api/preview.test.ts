import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('axios', () => ({
  default: {
    get: vi.fn(),
    isAxiosError: vi.fn((err: unknown) => !!(err && typeof err === 'object' && (err as { isAxiosError?: boolean }).isAxiosError === true)),
  },
}))

import axios from 'axios'
import { fetchPreview } from './preview'

describe('api/preview', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.stubGlobal('localStorage', {
      getItem: vi.fn(() => null),
      setItem: vi.fn(),
      removeItem: vi.fn(),
      clear: vi.fn(),
    })
    vi.stubGlobal('crypto', { randomUUID: vi.fn(() => 'trace-id-mock') })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('fetchPreview 调用 GET {BASE_URL}{path} 并返回 HTML 字符串', async () => {
    const html = '<html><body>Preview</body></html>'
    vi.mocked(axios.get).mockResolvedValue({ data: html } as any)

    const result = await fetchPreview('/preview/report/1')

    expect(axios.get).toHaveBeenCalledWith(
      '/api/v1/preview/report/1',
      expect.objectContaining({
        responseType: 'text',
        timeout: 30000,
      }),
    )
    expect(result).toBe(html)
  })

  it('fetchPreview 有 token 时注入 Authorization 与 X-Trace-Id 头', async () => {
    vi.mocked(localStorage.getItem).mockReturnValue('test-token')
    vi.mocked(axios.get).mockResolvedValue({ data: '<html></html>' } as any)

    await fetchPreview('/preview/x')

    expect(axios.get).toHaveBeenCalledWith(
      '/api/v1/preview/x',
      expect.objectContaining({
        headers: {
          Authorization: 'Bearer test-token',
          'X-Trace-Id': 'trace-id-mock',
        },
      }),
    )
  })

  it('fetchPreview 无 token 时 headers 为空对象', async () => {
    vi.mocked(localStorage.getItem).mockReturnValue(null)
    vi.mocked(axios.get).mockResolvedValue({ data: '<html></html>' } as any)

    await fetchPreview('/preview/x')

    expect(axios.get).toHaveBeenCalledWith(
      '/api/v1/preview/x',
      expect.objectContaining({
        headers: {},
      }),
    )
  })

  it('fetchPreview 响应为对象时返回 html 字段', async () => {
    const data = { html: '<html>obj</html>' }
    vi.mocked(axios.get).mockResolvedValue({ data } as any)

    const result = await fetchPreview('/preview/x')

    expect(result).toBe('<html>obj</html>')
  })

  it('fetchPreview 响应 code 非 0 时抛出错误', async () => {
    const data = { code: 5001, message: '预览失败' }
    vi.mocked(axios.get).mockResolvedValue({ data } as any)

    await expect(fetchPreview('/preview/x')).rejects.toThrow('预览失败')
  })

  it('fetchPreview axios 错误时抛出 response.data.message', async () => {
    const error = {
      isAxiosError: true,
      response: { status: 500, data: { message: '服务器错误' } },
      message: 'Request failed',
    }
    vi.mocked(axios.get).mockRejectedValue(error)
    vi.mocked(axios.isAxiosError).mockReturnValue(true)

    await expect(fetchPreview('/preview/x')).rejects.toThrow('服务器错误')
  })

  it('fetchPreview axios 错误无 message 时回退到 error.message', async () => {
    const error = {
      isAxiosError: true,
      response: { status: 500, data: {} },
      message: 'Network fallback',
    }
    vi.mocked(axios.get).mockRejectedValue(error)
    vi.mocked(axios.isAxiosError).mockReturnValue(true)

    await expect(fetchPreview('/preview/x')).rejects.toThrow('Network fallback')
  })

  it('fetchPreview 非 axios 错误时直接抛出原错误', async () => {
    const error = new Error('普通错误')
    vi.mocked(axios.get).mockRejectedValue(error)
    vi.mocked(axios.isAxiosError).mockReturnValue(false)

    await expect(fetchPreview('/preview/x')).rejects.toThrow('普通错误')
  })

  it('fetchPreview 非 Error 类型的非 axios 错误归一化为 预览失败', async () => {
    vi.mocked(axios.get).mockRejectedValue('string error')
    vi.mocked(axios.isAxiosError).mockReturnValue(false)

    await expect(fetchPreview('/preview/x')).rejects.toThrow('预览失败')
  })
})
