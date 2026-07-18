import request from './request'

export interface CustomTemplate {
  id: string
  template_code: string
  template_name: string
  entity_type: string
  template_type: string
  content: string
  data_mapping?: string | object
  is_default: boolean
  version: number
}

export function listCustomTemplates(entityType?: string) {
  return request.get<unknown, { data: CustomTemplate[] }>('/templates', { params: { entity_type: entityType } })
}

export function createCustomTemplate(data: {
  template_code: string
  template_name: string
  entity_type: string
  template_type: string
  content: string
  data_mapping?: Record<string, unknown>
  is_default?: boolean
}) {
  return request.post<unknown, { data: CustomTemplate }>('/templates', data)
}

export function updateCustomTemplate(id: string, data: {
  template_code: string
  template_name: string
  entity_type: string
  template_type: string
  content: string
  data_mapping?: Record<string, unknown>
  is_default?: boolean
}) {
  return request.put<unknown, { data: CustomTemplate }>(`/templates/${id}`, data)
}

export function deleteCustomTemplate(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/templates/${id}`)
}

export function renderTemplate(entityType: string, data: Record<string, unknown>, content?: string) {
  return request.post<unknown, { data: { html: string } }>('/templates/render', {
    entity_type: entityType,
    data,
    content: content || undefined,
  })
}
