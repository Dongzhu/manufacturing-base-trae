/**
 * Preview – report preview helper.
 * Fetches an HTML preview from the backend for the given API path.
 */

import axios from 'axios'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

let authRedirecting = false

/**
 * Fetch an HTML preview from the backend.
 * The backend returns rendered HTML directly as text/html (not wrapped in JSON).
 */
export async function fetchPreview(path: string): Promise<string> {
  const token = localStorage.getItem('access_token')
  try {
    const res = await axios.get(`${BASE_URL}${path}`, {
      responseType: 'text',
      timeout: 30000,
      headers: token ? { Authorization: `Bearer ${token}`, 'X-Trace-Id': crypto.randomUUID() } : {},
    })
    const data = res.data
    if (typeof data === 'string') {
      return data
    }
    if (data && typeof data === 'object') {
      // Handle JSON-wrapped responses (error or legacy format)
      if (typeof data.code === 'number' && data.code !== 0) {
        throw new Error(data.message || '预览失败')
      }
      return data.html ?? data.data ?? ''
    }
    return ''
  } catch (error) {
    if (axios.isAxiosError(error)) {
      if (error.response?.status === 401 && !authRedirecting) {
        authRedirecting = true
        localStorage.removeItem('access_token')
        localStorage.removeItem('user')
        const currentPath = window.location.pathname
        if (currentPath !== '/login') {
          window.location.href = `/login?redirect=${encodeURIComponent(currentPath)}&expired=1`
        }
        setTimeout(() => { authRedirecting = false }, 3000)
      }
      const message = (error.response?.data as { message?: string } | undefined)?.message || error.message || '预览失败'
      throw new Error(message)
    }
    throw error instanceof Error ? error : new Error('预览失败')
  }
}
