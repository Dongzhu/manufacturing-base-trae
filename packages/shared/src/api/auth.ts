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
}

export interface UserListItem {
  id: string
  username: string
  display_name: string
  email?: string
  is_active: boolean
  roles: string[]
  last_login_at?: string
}

export interface LoginResult {
  access_token: string
  refresh_token: string
  expires_in: number
  user: UserInfo
}

export function login(data: LoginParams) {
  return request.post<unknown, { data: LoginResult }>('/auth/login', data)
}

export function getMe() {
  return request.get<unknown, { data: UserInfo }>('/auth/me')
}

export function listUsers() {
  return request.get<unknown, { data: UserListItem[] }>('/auth/users')
}

export function checkHealth() {
  return request.get<unknown, { data: { status: string; version: string } }>('/health')
}
