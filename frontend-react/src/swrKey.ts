/**
 * SWR 稳定 key 工具：
 * - 用 string key + JSON.stringify params 避免数组/对象引用差异导致重复请求
 * - key 第一段是 namespace，便于按模块失效
 *
 * 用法：
 *   useSWR(swrKeyString('orders', { status, page }), fetcher)
 */
export function swrKeyString(ns: string, params?: Record<string, unknown>): string | null {
  if (params === undefined || params === null) return ns
  // 仅保留有意义的字段（去空值/未定义），保持 key 稳定
  const clean: Record<string, string> = {}
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    clean[k] = String(v)
  }
  const keys = Object.keys(clean).sort()
  if (keys.length === 0) return ns
  return `${ns}?${keys.map((k) => `${k}=${clean[k]}`).join('&')}`
}
