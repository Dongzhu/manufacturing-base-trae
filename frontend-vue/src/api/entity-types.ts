import request from './request'
import type { PageResult } from './purchase'

// 实体类型字典(后端表 entity_types)
export interface EntityType {
  id: string
  type_key: string
  type_name: string
  description?: string
  // 业务表(物理表名),用于数据加载器
  table_ref: string
  category: string
  legacy_keys?: string[]
  icon?: string
  sort_order: number
  enabled: boolean
  created_at?: string
  updated_at?: string
}

export interface EntityTypeInput {
  type_key: string
  type_name: string
  description?: string
  table_ref: string
  category: string
  legacy_keys?: string[]
  icon?: string
  sort_order?: number
  enabled?: boolean
}

export function listEntityTypes(params?: { category?: string; enabled?: boolean }) {
  return request.get<unknown, EntityType[] | PageResult<EntityType>>('/entity-types', { params })
}

export function getEntityType(id: string) {
  return request.get<unknown, EntityType>(`/entity-types/${id}`)
}

export function createEntityType(data: EntityTypeInput) {
  return request.post<unknown, EntityType>('/entity-types', data)
}

export function updateEntityType(id: string, data: Partial<EntityTypeInput>) {
  return request.put<unknown, EntityType>(`/entity-types/${id}`, data)
}

export function deleteEntityType(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/entity-types/${id}`)
}
