import { SWRConfig } from 'swr'
import type { ReactNode } from 'react'
import { isBackendUnavailable } from '@shared/api/request'

/**
 * 全局 SWR Fetcher：直接复用 axios 配置（URL/方法/headers）。
 * SWR 会自动以 URL+params 作为 key 去重（dedupingInterval 默认 2s）。
 */
async function swrFetcher<T = unknown>([url, params]: [string, Record<string, unknown>?]): Promise<T> {
  const query = params
    ? '?' +
      Object.entries(params)
        .filter(([, v]) => v !== undefined && v !== null && v !== '')
        .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
        .join('&')
    : ''
  const res = await fetch(url.startsWith('http') ? url : `/api/v1${url}${query}`, {
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${localStorage.getItem('access_token') ?? ''}`,
      'X-Trace-Id': crypto.randomUUID(),
    },
  })
  if (!res.ok) {
    const err = new Error(`请求失败 ${res.status}`) as Error & { status?: number }
    err.status = res.status
    if (isBackendUnavailable(err)) (err as Error & { isBackendUnavailable?: boolean }).isBackendUnavailable = true
    throw err
  }
  return (await res.json()) as T
}

export function SwrProvider({ children }: { children: ReactNode }) {
  return (
    <SWRConfig
      value={{
        fetcher: swrFetcher,
        // 2s 内的同 key 请求自动去重（解决"详情页+关联面板+时间轴"三处同 correlationId 重复拉取）
        dedupingInterval: 2000,
        // 5min 重新校验，避免用户切回页面时数据陈旧
        focusThrottleInterval: 5 * 60_000,
        revalidateOnFocus: false,
        revalidateIfStale: true,
        shouldRetryOnError: false,
      }}
    >
      {children}
    </SWRConfig>
  )
}
