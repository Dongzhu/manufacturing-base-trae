import request from './request'
import type { EntityCapability } from '../config/entityCapabilities'

export function listEntityCapabilities() {
  return request.get<unknown, { data: EntityCapability[] }>('/capabilities/entities')
}

export function getEntityCapabilityApi(key: string) {
  return request.get<unknown, { data: EntityCapability }>(`/capabilities/entities/${key}`)
}
