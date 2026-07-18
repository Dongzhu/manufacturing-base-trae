import axios, { type AxiosRequestConfig, type InternalAxiosRequestConfig } from 'axios'

const DEFAULT_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'
const TIMEOUT = 30000

function getActiveBaseURL(): string {
  try {
    const raw = localStorage.getItem('manufacturing_backend_id')
    if (!raw || raw === 'go' || raw === 'go-proxy') {
      return DEFAULT_BASE_URL
    }
    const backends: Record<string, string> = {
      python: 'http://localhost:8081/api/v1',
      java: 'http://localhost:8082/api/v1',
      rust: 'http://localhost:8083/api/v1',
      cpp: 'http://localhost:8084/api/v1',
      c: 'http://localhost:8085/api/v1',
      ruby: 'http://localhost:8086/api/v1',
    }
    return backends[raw] || DEFAULT_BASE_URL
  } catch {}
  return DEFAULT_BASE_URL
}

const httpClient = axios.create({ baseURL: getActiveBaseURL(), timeout: TIMEOUT })

let authRedirecting = false

async function handleAuthRedirect() {
  if (authRedirecting) return
  authRedirecting = true
  try {
    localStorage.removeItem('access_token')
    localStorage.removeItem('user')
    try {
      const { useAuthStore } = await import('@/stores/auth')
      const authStore = useAuthStore()
      authStore.logout()
    } catch {}
    const router = (await import('@/router')).default
    const currentPath = window.location.pathname
    if (currentPath !== '/login' && !currentPath.startsWith('/login')) {
      router.replace({
        name: 'login',
        query: {
          redirect: currentPath,
          expired: '1',
        },
      })
    }
  } finally {
    setTimeout(() => { authRedirecting = false }, 3000)
  }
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
  if (body && typeof body === 'object') {
    const obj = body as { code?: number; success?: boolean; data?: unknown; message?: string }
    if (typeof obj.code === 'number') {
      if (obj.code !== 0) {
        throw new Error(obj.message || '请求失败')
      }
      return obj.data
    }
    if (typeof obj.success === 'boolean') {
      if (!obj.success) {
        throw new Error(obj.message || '请求失败')
      }
      return obj.data
    }
    if ('data' in obj) {
      return obj.data
    }
  }
  return body
}

function stampHeaders(config: AxiosRequestConfig): InternalAxiosRequestConfig {
  const token = localStorage.getItem('access_token')
  const headers: Record<string, string> = {
    ...((config.headers as Record<string, string> | undefined) ?? {}),
  }
  if (token && token !== 'undefined' && token !== 'null') {
    headers.Authorization = `Bearer ${token}`
  }
  headers['X-Trace-Id'] = crypto.randomUUID()

  const guardRaw = sessionStorage.getItem('bom_guard_headers')
  if (guardRaw) {
    try {
      const guardHeaders = JSON.parse(guardRaw) as Record<string, string>
      for (const [key, value] of Object.entries(guardHeaders)) {
        if (!headers[key]) {
          headers[key] = value
        }
      }
    } catch {
      sessionStorage.removeItem('bom_guard_headers')
    }
  }

  return {
    ...config,
    headers,
    baseURL: config.baseURL ?? getActiveBaseURL(),
    timeout: config.timeout ?? TIMEOUT,
  } as InternalAxiosRequestConfig
}

function rejectHttpError(error: unknown): never {
  if (axios.isAxiosError(error)) {
    const status = error.response?.status
    if (status === 401) {
      handleAuthRedirect()
    }
    const respData = error.response?.data as { message?: string; data?: { error_code?: string } } | undefined
    const message =
      respData?.message ||
      error.message ||
      '网络错误'
    const err = new Error(message) as Error & {
      isNetworkError?: boolean
      isBackendUnavailable?: boolean
      status?: number
      errorCode?: string
    }
    if (status != null) err.status = status
    const errorCode = respData?.data?.error_code
    if (errorCode) err.errorCode = errorCode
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

export { request }
export default request
