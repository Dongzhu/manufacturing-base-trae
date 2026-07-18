import request from './request'

export interface LoginParams {
  username: string
  password: string
}

export interface UserInfo {
  id: string
  username: string
  display_name: string
  email?: string
  roles: string[]
  permissions?: string[]
  permissions_stale?: boolean
}

export interface UserListItem {
  id: string
  username: string
  display_name: string
  email?: string
  is_active: boolean
  roles: string[]
  last_login_at?: string
  [key: string]: unknown
}

export interface LoginResult {
  access_token: string
  refresh_token: string
  expires_in: number
  user: UserInfo
}

export function login(data: LoginParams) {
  return request.post<unknown, LoginResult>('/auth/login', data)
}

export function getMe() {
  return request.get<unknown, UserInfo>('/auth/me')
}

export function listUsers() {
  return request.get<unknown, UserListItem[]>('/auth/users')
}

export function checkHealth() {
  return request.get<unknown, { status: string; version: string }>('/health')
}

// ─── 二层防篡改操作密码 ──────────────────────────────────────────

export function setOperationPassword(data: {
  new_operation_password: string
  login_password: string
  old_password?: string
}) {
  return request.put('/auth/operation-password', data)
}

export function verifyOperationPassword(operation_password: string) {
  return request.post('/auth/operation-password/verify', { operation_password })
}

export function getOperationPasswordStatus() {
  return request.get<unknown, { has_operation_password: boolean }>('/auth/operation-password/status')
}
