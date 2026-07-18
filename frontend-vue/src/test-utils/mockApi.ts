import { vi } from 'vitest'
import type { Mock } from 'vitest'

/**
 * API mock 工具：统一处理项目里反复出现的 Axios 包裹契约。
 *
 * 项目约定：所有 api/*.ts 函数返回 `Promise<AxiosResponse<T>>`，
 * 调用方通过 `res.data` 拿到真实数据。早期测试因直接 mock 裸数据
 * （漏 `.data` 包裹）导致大量失败用例，此工厂统一修复这一模式。
 *
 * 使用方式：
 *   import { mockApiData, mockApiList, mockApiReject } from '@/test-utils'
 *
 *   vi.mocked(getXxx).mockResolvedValue(mockApiData({ id: 1, name: 'foo' }))
 *   vi.mocked(listXxx).mockResolvedValue(mockApiList([{ id: 1 }]))
 *   vi.mocked(failingFn).mockRejectedValue(mockApiReject('网络错误', 500))
 */

/**
 * 包裹单值/对象响应：`{ data: payload }`
 * 等价于 `AxiosResponse<T>` 的最小子集（调用方只用 res.data）。
 */
export function mockApiData<T>(payload: T) {
  return { data: payload } as any
}

/**
 * 包裹列表响应：`{ data: { items, total } }`
 *
 * 用于分页接口约定（如 useListTable.fetchFn 期望 `{ items, total }`）。
 * 当 total 未提供时按 items.length 计算。
 */
export function mockApiList<T>(items: T[], total?: number) {
  return { data: { items, total: total ?? items.length } } as any
}

/**
 * 包裹裸数组响应：`{ data: [...] }`
 *
 * 用于直接返回数组（非分页）的接口，如 getProjectTree、searchProjectScope。
 */
export function mockApiArray<T>(items: T[]) {
  return { data: items } as any
}

/**
 * 构造类 Axios 错误对象，可附加 response.status / code 等字段。
 *
 *   mockApiReject('网络错误', 500, { code: 'ERR_INTERNAL' })
 */
export function mockApiReject(
  message: string,
  status?: number,
  extras: Record<string, unknown> = {},
) {
  const err: any = new Error(message)
  err.isAxiosError = true
  if (status !== undefined) {
    err.response = { status, data: extras.data ?? null }
  }
  for (const [k, v] of Object.entries(extras)) {
    if (k !== 'data') err[k] = v
  }
  return err
}

/**
 * 创建一组预设好 success/error 行为的 mock 函数集合。
 *
 *   const api = mockApiSet({ getUser: { id: 1 }, listOrders: [{ id: 'o1' }] })
 *   api.getUser.mockResolvedValueOnce(mockApiData({ id: 2 }))   // 单次覆盖
 *
 * 适合组件测试里一次性注入多个 API mock。
 */
export function mockApiSet<T extends Record<string, unknown>>(
  defaults: T,
): { [K in keyof T]: Mock } {
  const out = {} as { [K in keyof T]: Mock }
  for (const key of Object.keys(defaults) as (keyof T)[]) {
    const val = defaults[key]
    const resolved = Array.isArray(val) ? mockApiArray(val) : mockApiData(val)
    out[key] = vi.fn().mockResolvedValue(resolved)
  }
  return out
}
