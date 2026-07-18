/**
 * Templates API – custom report/document templates
 * 完整的模板管理API，支持CRUD、版本管理、状态变更、高级渲染
 */

import { request } from './request'

export type TemplateStatus = 'draft' | 'active' | 'deprecated' | 'archived'
export type TemplateType = 'html' | 'docx' | 'xlsx' | 'pdf'
export type TemplateCategory = 'report' | 'contract' | 'label' | 'import' | 'export' | 'custom'

export interface CustomTemplate {
  id: string
  template_code: string
  template_name: string
  description?: string
  entity_type: string
  category: TemplateCategory
  tags?: string
  template_type: TemplateType
  content: string
  data_mapping?: Record<string, unknown> | string
  layout_config?: string
  is_default: boolean
  status: TemplateStatus
  version: number
  theme_color?: string
  brand_name?: string
  logo_data_url?: string
  last_published_at?: string
  last_published_by?: string
  created_by?: string
  created_at: string
  updated_at: string
  [key: string]: unknown
}

export interface TemplateVersion {
  id: string
  template_source: 'custom' | 'quality'
  template_id: string
  version_number: number
  snapshot: string
  change_summary?: string
  change_type: 'create' | 'update' | 'publish' | 'deprecate' | 'archive' | 'rollback'
  changed_by?: string
  changed_at: string
  is_current: boolean
}

export interface ListTemplatesParams {
  page?: number
  page_size?: number
  search?: string
  entity_type?: string
  category?: TemplateCategory
  status?: TemplateStatus
  tags?: string
  template_type?: TemplateType
}

export interface ListTemplatesResponse {
  items: CustomTemplate[]
  total: number
  page: number
  page_size: number
}

export interface CreateTemplateInput {
  template_code: string
  template_name: string
  description?: string
  entity_type: string
  category?: TemplateCategory
  tags?: string
  template_type?: TemplateType
  content: string
  data_mapping?: Record<string, unknown>
  layout_config?: string
  is_default?: boolean
  status?: TemplateStatus
  theme_color?: string
  brand_name?: string
  logo_data_url?: string
}

export interface UpdateTemplateInput {
  template_name?: string
  description?: string
  category?: TemplateCategory
  tags?: string
  content?: string
  data_mapping?: Record<string, unknown>
  layout_config?: string
  is_default?: boolean
  status?: TemplateStatus
  theme_color?: string
  brand_name?: string
  logo_data_url?: string
}

export interface RenderOptions {
  css_override?: string
  js_override?: string
  html_template?: string
  theme_color?: string
}

export interface RenderResult {
  html: string
}

export function listCustomTemplates(params?: ListTemplatesParams): Promise<ListTemplatesResponse> {
  return request.get<unknown, ListTemplatesResponse>('/templates', { params })
}

export function listAllCustomTemplates(params?: Omit<ListTemplatesParams, 'page' | 'page_size'>): Promise<CustomTemplate[]> {
  return request.get<unknown, CustomTemplate[]>('/templates/custom', { params })
}

export function getCustomTemplate(id: string): Promise<CustomTemplate> {
  return request.get<unknown, CustomTemplate>(`/templates/${id}`)
}

export function createCustomTemplate(data: CreateTemplateInput): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>('/templates', data)
}

export function updateCustomTemplate(id: string, data: UpdateTemplateInput): Promise<CustomTemplate> {
  return request.put<unknown, CustomTemplate>(`/templates/${id}`, data)
}

export function deleteCustomTemplate(id: string): Promise<void> {
  return request.delete(`/templates/${id}`)
}

export function cloneTemplate(id: string, newCode?: string): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>(`/templates/${id}/clone`, { new_code: newCode })
}

export function publishTemplate(id: string): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>(`/templates/${id}/publish`)
}

export function deprecateTemplate(id: string): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>(`/templates/${id}/deprecate`)
}

export function archiveTemplate(id: string): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>(`/templates/${id}/archive`)
}

export function listTemplateVersions(id: string): Promise<TemplateVersion[]> {
  return request.get<unknown, TemplateVersion[]>(`/templates/${id}/versions`)
}

export function getTemplateVersion(id: string, versionNumber: number): Promise<TemplateVersion> {
  return request.get<unknown, TemplateVersion>(`/templates/${id}/versions/${versionNumber}`)
}

export function rollbackTemplateVersion(id: string, versionNumber: number): Promise<CustomTemplate> {
  return request.post<unknown, CustomTemplate>(`/templates/${id}/versions/${versionNumber}/rollback`)
}

export function renderTemplate(
  id: string,
  context: Record<string, unknown>,
  content?: string,
): Promise<RenderResult> {
  return request.post<unknown, RenderResult>(`/templates/${id}/render`, { context, content })
}

export function renderTemplateAdvanced(
  entityType: string,
  context: Record<string, unknown>,
  overrides?: RenderOptions,
): Promise<RenderResult> {
  return request.post<unknown, RenderResult>('/templates/render-advanced', {
    entity_type: entityType,
    context,
    ...overrides,
  })
}

export function getDefaultTemplate(entityType: string): Promise<CustomTemplate | null> {
  return request.get<unknown, CustomTemplate | null>(`/templates/default/${entityType}`)
}
