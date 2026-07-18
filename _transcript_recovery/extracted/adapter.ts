import type { AxiosResponse, InternalAxiosRequestConfig } from 'axios'
import { handleDemoGet, handleDemoPost, handleDemoPut, handleDemoDelete } from './seed'
import { isDemoMode, isDemoToken } from './mode'

export function shouldUseDemoAdapter(): boolean {
  return isDemoMode() || isDemoToken(localStorage.getItem('access_token'))
}

function wrapBody(config: InternalAxiosRequestConfig, data: unknown, code = 0, message = 'success'): AxiosResponse {
  return {
    data: {
      code,
      message,
      data,
      trace_id: crypto.randomUUID(),
      timestamp: new Date().toISOString(),
    },
    status: 200,
    statusText: 'OK',
    headers: {},
    config,
  }
}

export async function demoAdapter(config: InternalAxiosRequestConfig): Promise<AxiosResponse> {
  const url = (config.url ?? '').replace(/^\//, '')
  const method = (config.method ?? 'get').toLowerCase()

  try {
    let result: unknown
    if (method === 'get') {
      result = handleDemoGet(url, config.params as Record<string, unknown> | undefined)
    } else if (method === 'post') {
      result = handleDemoPost(url, config.data)
    } else if (method === 'put') {
      result = handleDemoPut(url, config.data)
    } else if (method === 'delete') {
      result = handleDemoDelete(url)
    } else {
      throw new Error(`演示模式暂不支持: ${method.toUpperCase()} ${url}`)
    }
    return wrapBody(config, result)
  } catch (e) {
    const msg = e instanceof Error ? e.message : '演示请求失败'
    return wrapBody(config, null, 500, msg)
  }
}
