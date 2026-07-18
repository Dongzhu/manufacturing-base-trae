import request from './request'

export interface NavigationMenuItem {
  id: string
  parentId?: string | null
  code: string
  name: string
  path?: string
  icon?: string
  sortOrder: number
  isGroup: boolean
  isActive: boolean
  metaJson?: string
  children?: NavigationMenuItem[]
}

export function getNavigationMenus() {
  return request.get<unknown, NavigationMenuItem[]>('/config/navigation')
}

export interface ProcessFlowConfig {
  id: string
  flow_key: string
  flow_name: string
  flow_type: string
  stages: string
  transitions: string
  is_default: boolean
  is_active: boolean
}

export function getProcessFlows() {
  return request.get<unknown, ProcessFlowConfig[]>('/config/process-flows')
}
