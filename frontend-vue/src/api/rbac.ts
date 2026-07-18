/**
 * RBAC – Role-Based Access Control API stubs.
 * Replace with real backend calls when the RBAC endpoints are available.
 */

import { request } from './request'
import type { UserListItem } from './auth'

export interface RoleItem {
  id: string
  name: string
  description: string
  code?: string
}

export function listRoles(): Promise<RoleItem[]> {
  return request.get<unknown, RoleItem[]>('/auth/roles')
}

export function updateUserRoles(userId: string, roleIds: string[]): Promise<{ user: UserListItem; session_refresh_needed: boolean }> {
  return request.put<unknown, { user: UserListItem; session_refresh_needed: boolean }>(`/auth/users/${userId}`, { role_ids: roleIds })
}
