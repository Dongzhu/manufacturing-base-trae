import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('./request', () => {
  const fns = {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  }
  return { default: fns, request: fns }
})

import { request } from './request'
import { login, getMe, listUsers, checkHealth } from './auth'

describe('api/auth', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('login 调用 POST /auth/login 并传递凭据', async () => {
    const mockResponse = {
      data: {
        access_token: 'token-xyz',
        refresh_token: 'refresh-xyz',
        expires_in: 3600,
        user: {
          id: 'u1',
          username: 'alice',
          display_name: 'Alice',
          roles: ['admin'],
        },
      },
    } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const result = await login({ username: 'alice', password: 'secret' })

    expect(request.post).toHaveBeenCalledWith('/auth/login', {
      username: 'alice',
      password: 'secret',
    })
    expect(result).toBe(mockResponse)
  })

  it('getMe 调用 GET /auth/me', async () => {
    const mockResponse = {
      data: {
        id: 'u1',
        username: 'alice',
        display_name: 'Alice',
        roles: ['admin'],
        permissions: ['quality:read'],
      },
    } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getMe()

    expect(request.get).toHaveBeenCalledWith('/auth/me')
    expect(result).toBe(mockResponse)
  })

  it('listUsers 调用 GET /auth/users', async () => {
    const mockResponse = {
      data: [
        {
          id: 'u1',
          username: 'alice',
          display_name: 'Alice',
          is_active: true,
          roles: ['admin'],
        },
      ],
    } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listUsers()

    expect(request.get).toHaveBeenCalledWith('/auth/users')
    expect(result).toBe(mockResponse)
  })

  it('checkHealth 调用 GET /health', async () => {
    const mockResponse = { data: { status: 'ok', version: '1.0.0' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await checkHealth()

    expect(request.get).toHaveBeenCalledWith('/health')
    expect(result).toBe(mockResponse)
  })

  it('login 失败时抛出错误', async () => {
    vi.mocked(request.post).mockRejectedValue(new Error('Invalid credentials'))

    await expect(login({ username: 'x', password: 'y' })).rejects.toThrow('Invalid credentials')
  })
})
