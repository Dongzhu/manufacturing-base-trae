import type { NavigateFunction } from 'react-router-dom'
import { getDetailPattern, getPathByKey } from '@/config/navManifest'

export function traceUrl(correlationId: string) {
  return `/traceability?id=${encodeURIComponent(correlationId)}`
}

/**
 * 根据后端 route_hint 跳转：
 * 1) hint 是绝对路径：直接 navigate
 * 2) hint 是详情 key：查 detailPattern 拼接 entityId
 * 3) hint 是菜单 key：查 navManifest 拿路径
 */
export function navigateLinkageHint(
  navigate: NavigateFunction,
  routeHint: string,
  entityId: string,
) {
  if (!routeHint) return
  if (routeHint.startsWith('/')) {
    navigate(routeHint)
    return
  }
  const detail = getDetailPattern(routeHint)
  if (detail) {
    navigate(detail.replace(':id', entityId))
    return
  }
  const list = getPathByKey(routeHint)
  if (list) {
    navigate(list)
    return
  }
  navigate(`/${routeHint}`)
}
