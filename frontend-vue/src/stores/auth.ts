import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref, computed } from 'vue'
import { login as loginApi, getMe, type UserInfo } from '@/api/auth'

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

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(loadToken())
  const user = ref<UserInfo | null>(loadUser())
  const ready = ref(false)

  const isLoggedIn = computed(() => !!token.value)
  const permissions = computed(() => user.value?.permissions ?? [])

  function persistSession(accessToken: string, userInfo: UserInfo | null) {
    token.value = accessToken
    user.value = userInfo
    localStorage.setItem('access_token', accessToken)
    if (userInfo) {
      localStorage.setItem('user', JSON.stringify(userInfo))
    } else {
      localStorage.removeItem('user')
    }
  }

  async function login(username: string, password: string) {
    const res = await loginApi({ username, password })
    const accessToken = res?.access_token
    if (!accessToken) {
      throw new Error('登录响应无效')
    }
    persistSession(accessToken, res.user ?? null)
    return res
  }

  async function bootstrap() {
    if (ready.value) return
    if (!token.value) {
      ready.value = true
      return
    }
    try {
      const res = await getMe()
      user.value = res
      localStorage.setItem('user', JSON.stringify(res))
    } catch {
      token.value = null
      user.value = null
      localStorage.removeItem('access_token')
      localStorage.removeItem('user')
    } finally {
      ready.value = true
    }
  }

  async function refreshUser() {
    if (!token.value) return
    const res = await getMe()
    user.value = res
    localStorage.setItem('user', JSON.stringify(res))
    return res
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('access_token')
    localStorage.removeItem('user')
  }

  return { token, user, ready, isLoggedIn, permissions, login, logout, bootstrap, refreshUser }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useAuthStore, import.meta.hot))
}
