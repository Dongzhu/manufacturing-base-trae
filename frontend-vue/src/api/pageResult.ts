import type { PageResult } from './purchase'
const EMPTY_PAGE : PageResult<never> = {
  items: [],
  total: 0,
  page: 1,
  page_size: 20,
}

/** 从分页 API 响应中安全提取列表（兼容已解包与遗留双层结构） */
export function pageItems<T>(res: unknown): T[] {
  if (res == null) return []
  const body = res as Record<string, unknown>
  if (Array.isArray(body.items)) return body.items as T[]
  const nested = body.data as Record<string, unknown> | undefined
  if (nested && Array.isArray(nested.items)) return nested.items as T[]
  if (Array.isArray(res)) return res as T[]
  return []
}

/** 从分页 API 响应中安全提取 total */
export function pageTotal(res: unknown, fallback = 0): number {
  if (res == null) return fallback
  const body = res as Record<string, unknown>
  if (typeof body.total === 'number') return body.total
  const nested = body.data as Record<string, unknown> | undefined
  if (nested && typeof nested.total === 'number') return nested.total
  return fallback
}

/** 归一化为 PageResult 结构 */
export function asPageResult<T>(res: unknown): PageResult<T> {
  const items = pageItems<T>(res)
  const total = pageTotal(res, items.length)
  const body = (res ?? {}) as Record<string, unknown>
  return {
    items,
    total,
    page: typeof body.page === 'number' ? body.page : EMPTY_PAGE.page,
    page_size: typeof body.page_size === 'number' ? body.page_size : EMPTY_PAGE.page_size,
  }
}
