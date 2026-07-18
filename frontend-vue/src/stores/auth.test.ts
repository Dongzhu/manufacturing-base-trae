import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from './auth'

/**
 * auth.ts 测试：认证状态管理
 *
 * 测试范围：
 * - loadToken / loadUser：localStorage 解析与容错
 * - login：登录流程与会话持久化
 * - bootstrap：会话验证与恢复
 * - logout：会话清理
 * - isLoggedIn：登录状态计算
 */

const mockLocalStorage = () => {
  let store: Record<string, string> = {}
  return {
    getItem: vi.fn((key: string) => store[key] ?? null),
    setItem: vi.fn((key: string, value: string) => { store[key] = value }),
    removeItem: vi.fn((key: string) => { delete store[key] }),
    clear: () => { store = {} },
    getStore: () => store,
  }
}

let localStorageMock: ReturnType<typeof mockLocalStorage>

vi.mock('@/api/auth', () => ({
  login: vi.fn(),
  getMe: vi.fn(),
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: vi.fn(() => ({
    isScoped: false,
    scopeParams: {},
  })),
}))

describe('useAuthStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock = mockLocalStorage()
    vi.stubGlobal('localStorage', localStorageMock)
    setActivePinia(createPinia())
  })

  describe('loadToken', () => {
    it('返回有效 token', () => {
      localStorageMock.getStore()['access_token'] = 'valid-token-123'
      const store = useAuthStore()
      expect(store.token).toBe('valid-token-123')
    })

    it('无 token 时返回 null', () => {
      const store = useAuthStore()
      expect(store.token).toBeNull()
    })

    it('处理 "undefined" 字符串返回 null', () => {
      localStorageMock.getStore()['access_token'] = 'undefined'
      const store = useAuthStore()
      expect(store.token).toBeNull()
    })

    it('处理 "null" 字符串返回 null', () => {
      localStorageMock.getStore()['access_token'] = 'null'
      const store = useAuthStore()
      expect(store.token).toBeNull()
    })

    it('空字符串返回 null', () => {
      localStorageMock.getStore()['access_token'] = ''
      const store = useAuthStore()
      expect(store.token).toBeNull()
    })
  })

  describe('loadUser', () => {
    it('返回有效用户信息', () => {
      localStorageMock.getStore()['user'] = JSON.stringify({
        id: 'user-1',
        username: 'testuser',
        display_name: '测试用户',
        roles: ['admin'],
      })
      const store = useAuthStore()
      expect(store.user).toEqual({
        id: 'user-1',
        username: 'testuser',
        display_name: '测试用户',
        roles: ['admin'],
      })
    })

    it('无用户信息返回 null', () => {
      const store = useAuthStore()
      expect(store.user).toBeNull()
    })

    it('无效 JSON 返回 null', () => {
      localStorageMock.getStore()['user'] = 'not-valid-json'
      const store = useAuthStore()
      expect(store.user).toBeNull()
    })

    it('处理 "undefined" 字符串返回 null', () => {
      localStorageMock.getStore()['user'] = 'undefined'
      const store = useAuthStore()
      expect(store.user).toBeNull()
    })
  })

  describe('isLoggedIn', () => {
    it('有 token 时返回 true', () => {
      localStorageMock.getStore()['access_token'] = 'valid-token'
      const store = useAuthStore()
      expect(store.isLoggedIn).toBe(true)
    })

    it('无 token 时返回 false', () => {
      const store = useAuthStore()
      expect(store.isLoggedIn).toBe(false)
    })
  })

  describe('login', () => {
    it('登录成功保存会话', async () => {
      const { login: loginApi } = await import('@/api/auth')
      vi.mocked(loginApi).mockResolvedValue({ data: {
        access_token: 'login-token',
        refresh_token: 'refresh-token',
        expires_in: 3600,
        user: {
          id: 'user-1',
          username: 'testuser',
          display_name: '测试用户',
          roles: ['admin'],
        },
      } } as any)

      const store = useAuthStore()
      await store.login('testuser', 'password123')

      expect(store.token).toBe('login-token')
      expect(store.user).toEqual({
        id: 'user-1',
        username: 'testuser',
        display_name: '测试用户',
        roles: ['admin'],
      })
    })

    it('登录响应无 token 抛出错误', async () => {
      const { login: loginApi } = await import('@/api/auth')
      vi.mocked(loginApi).mockResolvedValue({ data: {
        access_token: '',
        refresh_token: 'refresh',
        expires_in: 3600,
        user: null,
      } } as any)

      const store = useAuthStore()
      await expect(store.login('testuser', 'password')).rejects.toThrow('登录响应无效')
    })

    it('登录成功会持久化 token', async () => {
      const { login: loginApi } = await import('@/api/auth')
      vi.mocked(loginApi).mockResolvedValue({ data: {
        access_token: 'login-token',
        refresh_token: 'refresh-token',
        expires_in: 3600,
        user: { id: '1', username: 'u', display_name: 'U', roles: [] },
      } } as any)

      const store = useAuthStore()
      await store.login('testuser', 'password')

      expect(localStorageMock.setItem).toHaveBeenCalledWith('access_token', 'login-token')
      expect(localStorageMock.setItem).toHaveBeenCalledWith('user', expect.any(String))
    })
  })

  describe('logout', () => {
    it('清除所有会话状态', () => {
      localStorageMock.getStore()['access_token'] = 'some-token'
      localStorageMock.getStore()['user'] = JSON.stringify({ id: '1', username: 'u', display_name: 'U', roles: [] })

      const store = useAuthStore()
      expect(store.token).toBe('some-token')

      store.logout()

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(localStorageMock.removeItem).toHaveBeenCalledWith('access_token')
      expect(localStorageMock.removeItem).toHaveBeenCalledWith('user')
    })
  })

  describe('bootstrap', () => {
    it('无 token 时直接标记 ready', async () => {
      const { getMe } = await import('@/api/auth')
      vi.mocked(getMe).mockResolvedValue({ data: { id: '1', username: 'u', display_name: 'U', roles: [] } } as any)

      const store = useAuthStore()
      expect(store.ready).toBe(false)

      await store.bootstrap()

      expect(store.ready).toBe(true)
      expect(getMe).not.toHaveBeenCalled()
    })

    it('有 token 时验证会话', async () => {
      localStorageMock.getStore()['access_token'] = 'valid-token'
      const { getMe } = await import('@/api/auth')
      vi.mocked(getMe).mockResolvedValue({ data: {
        id: 'user-1',
        username: 'testuser',
        display_name: '测试用户',
        roles: ['admin'],
      } } as any)

      const store = useAuthStore()
      await store.bootstrap()

      expect(getMe).toHaveBeenCalled()
      expect(store.user).toEqual({
        id: 'user-1',
        username: 'testuser',
        display_name: '测试用户',
        roles: ['admin'],
      })
      expect(store.ready).toBe(true)
    })

    it('会话验证失败清除 token', async () => {
      localStorageMock.getStore()['access_token'] = 'expired-token'
      const { getMe } = await import('@/api/auth')
      vi.mocked(getMe).mockRejectedValue(new Error('Unauthorized'))

      const store = useAuthStore()
      await store.bootstrap()

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(localStorageMock.removeItem).toHaveBeenCalledWith('access_token')
      expect(localStorageMock.removeItem).toHaveBeenCalledWith('user')
      expect(store.ready).toBe(true)
    })

    it('重复调用跳过验证', async () => {
      localStorageMock.getStore()['access_token'] = 'token'
      const { getMe } = await import('@/api/auth')
      vi.mocked(getMe).mockResolvedValue({ data: { id: '1', username: 'u', display_name: 'U', roles: [] } } as any)

      const store = useAuthStore()
      await store.bootstrap()
      await store.bootstrap()

      expect(getMe).toHaveBeenCalledTimes(1)
    })

    it('会话验证成功会更新用户信息', async () => {
      localStorageMock.getStore()['access_token'] = 'valid-token'
      const { getMe } = await import('@/api/auth')
      vi.mocked(getMe).mockResolvedValue({ data: {
        id: 'updated-user',
        username: 'updated',
        display_name: '已更新用户',
        roles: ['manager'],
      } } as any)

      const store = useAuthStore()
      await store.bootstrap()

      expect(store.user).toEqual({
        id: 'updated-user',
        username: 'updated',
        display_name: '已更新用户',
        roles: ['manager'],
      })
      expect(localStorageMock.setItem).toHaveBeenCalledWith('user', expect.any(String))
    })
  })
})
