import request from './request'

export interface SystemSetting {
  id: string
  key: string
  value: string
  label: string
  category: string
  value_type: 'string' | 'boolean' | 'number'
  description?: string
  updated_at?: string
}

export const SETTING_CATEGORY_LABELS: Record<string, string> = {
  numbering: '编号规则',
  notification: '通知策略',
  integration: '集成配置',
}

export function listSettings() {
  return request.get<unknown, SystemSetting[]>('/settings')
}

export function updateSettings(settings: Record<string, string>) {
  return request.put<unknown, SystemSetting[]>('/settings', { settings })
}
