import { create } from 'zustand'
import { login as loginApi, getMe, type UserInfo } from '@shared/api/auth'
import { refreshTokenCache } from '@shared/api/request'

function loadToken(): string | null {
  const raw = localStorage.getItem('access_token')
  if (!raw || raw === 'undefined' || raw === 'null') return null
  return raw
}

function loadUser(): UserInfo | null {
  try {
    const raw = localStorage.getItem('user')
    if (!raw || raw === 'undefined' || raw === 'null') return null
    return JSON.parse(raw) as UserInfo
  } catch {
    return null
  }
}

interface AuthState {
  token: string | null
  user: UserInfo | null
  ready: boolean
  isLoggedIn: boolean
  login: (username: string, password: string) => Promise<void>
  logout: () => void
  bootstrap: () => Promise<void>
}

export const useAuthStore = create<AuthState>((set, get) => ({
  token: loadToken(),
  user: loadUser(),
  ready: false,
  isLoggedIn: !!loadToken(),

  async login(username, password) {
    const res = await loginApi({ username, password })
    const accessToken = res.data?.access_token
    if (!accessToken) throw new Error('登录响应无效')
    localStorage.setItem('access_token', accessToken)
    if (res.data.user) localStorage.setItem('user', JSON.stringify(res.data.user))
    refreshTokenCache()
    set({ token: accessToken, user: res.data.user ?? null, isLoggedIn: true })
  },

  async bootstrap() {
    if (get().ready) return
    const token = get().token
    if (!token) {
      set({ ready: true })
      return
    }
    try {
      const res = await getMe()
      localStorage.setItem('user', JSON.stringify(res.data))
      set({ user: res.data, ready: true, isLoggedIn: true })
    } catch {
      localStorage.removeItem('access_token')
      localStorage.removeItem('user')
      refreshTokenCache()
      set({ token: null, user: null, ready: true, isLoggedIn: false })
    }
  },

  logout() {
    localStorage.removeItem('access_token')
    localStorage.removeItem('user')
    refreshTokenCache()
    set({ token: null, user: null, isLoggedIn: false })
  },
}))
