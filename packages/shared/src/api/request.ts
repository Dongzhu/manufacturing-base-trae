import axios, { type AxiosRequestConfig, type InternalAxiosRequestConfig } from 'axios'
import { demoAdapter, shouldUseDemoAdapter } from './demo/adapter'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'
const TIMEOUT = 30000

const httpClient = axios.create({ baseURL: BASE_URL, timeout: TIMEOUT })

// ---- 模块级缓存：避免每请求一次 localStorage 读取 ----
let cachedToken: string | null | undefined
function getToken(): string | null {
  if (cachedToken === undefined) {
    const raw = localStorage.getItem('access_token')
    cachedToken = !raw || raw === 'undefined' || raw === 'null' ? null : raw
  }
  return cachedToken
}
/** 登录/退出时由外部调用以同步缓存 */
export function refreshTokenCache() {
  cachedToken = undefined
}

// ---- 演示模式：模块级缓存 ----
let demoModeCache: boolean | null = null
function isDemoModeActive(): boolean {
  if (demoModeCache === null) {
    demoModeCache = shouldUseDemoAdapter()
  }
  return demoModeCache
}
export function refreshDemoModeCache() {
  demoModeCache = null
}

// ---- 401 重定向：并发安全 + 可重置 ----
let authRedirecting = false
let authRedirectTimer: ReturnType<typeof setTimeout> | null = null
function scheduleAuthRedirectReset() {
  if (authRedirectTimer) clearTimeout(authRedirectTimer)
  // 8 秒后无论是否跳转都释放锁，避免极端情况下锁死
  authRedirectTimer = setTimeout(() => {
    authRedirecting = false
    authRedirectTimer = null
  }, 8000)
}

export function isBackendUnavailable(error: unknown): boolean {
  if (!axios.isAxiosError(error)) return false
  if (error.code === 'ERR_NETWORK' || error.code === 'ECONNABORTED') return true
  if (error.message === 'Network Error') return true
  if (!error.response) return true
  const status = error.response.status
  if (status === 502 || status === 503 || status === 504) return true
  if (status === 500) {
    const body = error.response.data
    if (!body || typeof body !== 'object' || !('code' in (body as object))) return true
  }
  return false
}

export function isNetworkError(error: unknown): boolean {
  return isBackendUnavailable(error)
}

function unwrapBody(body: unknown): unknown {
  if (body && typeof (body as { code?: number }).code === 'number' && (body as { code: number }).code !== 0) {
    throw new Error((body as { message?: string }).message || '请求失败')
  }
  if (body && (body as { success?: boolean }).success === false) {
    throw new Error((body as { message?: string }).message || '请求失败')
  }
  return body
}

function stampHeaders(config: AxiosRequestConfig): InternalAxiosRequestConfig {
  const token = getToken()
  const headers: Record<string, string> = {
    ...((config.headers as Record<string, string> | undefined) ?? {}),
  }
  if (token) headers.Authorization = `Bearer ${token}`
  headers['X-Trace-Id'] = crypto.randomUUID()
  return {
    ...config,
    headers,
    baseURL: config.baseURL ?? BASE_URL,
    timeout: config.timeout ?? TIMEOUT,
  } as InternalAxiosRequestConfig
}

function rejectHttpError(error: unknown): never {
  if (axios.isAxiosError(error)) {
    const status = error.response?.status
    if (status === 401 && !authRedirecting) {
      authRedirecting = true
      localStorage.removeItem('access_token')
      localStorage.removeItem('user')
      cachedToken = null
      const path = window.location.pathname
      if (path !== '/login') {
        window.location.href = `/login?redirect=${encodeURIComponent(path)}&expired=1`
      }
      scheduleAuthRedirectReset()
    }
    const message =
      (error.response?.data as { message?: string } | undefined)?.message ||
      error.message ||
      '网络错误'
    const err = new Error(message) as Error & { isNetworkError?: boolean; isBackendUnavailable?: boolean }
    if (isBackendUnavailable(error)) {
      err.isNetworkError = true
      err.isBackendUnavailable = true
    }
    throw err
  }
  throw error instanceof Error ? error : new Error('网络错误')
}

async function dispatch<T>(config: AxiosRequestConfig): Promise<T> {
  const internal = stampHeaders(config)
  try {
    if (isDemoModeActive()) {
      const response = await demoAdapter(internal)
      return unwrapBody(response.data) as T
    }
    const response = await httpClient.request(internal)
    return unwrapBody(response.data) as T
  } catch (error) {
    rejectHttpError(error)
  }
}

const request = {
  get<T = unknown, R = T>(url: string, config?: AxiosRequestConfig) {
    return dispatch<R>({ ...config, method: 'get', url })
  },
  post<T = unknown, R = T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return dispatch<R>({ ...config, method: 'post', url, data })
  },
  put<T = unknown, R = T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return dispatch<R>({ ...config, method: 'put', url, data })
  },
  delete<T = unknown, R = T>(url: string, config?: AxiosRequestConfig) {
    return dispatch<R>({ ...config, method: 'delete', url })
  },
}

export default request
