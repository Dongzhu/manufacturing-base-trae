import request from './request'
// 业务上下文 : 用于 binding 解析
export interface BusinessContext {
  project_id?: string
  project_no?: string
  project_name?: string
  category?: string
  sub_category?: string
  status?: string
  customer_id?: string
  custom_attrs?: Record<string, unknown>
}

// 模板绑定规则
export interface TemplateBinding {
  id: string
  binding_name: string
    entity_type: string
  template_id: string
  template_code?: string
  template_name?: string
  // 业务上下文
  project_id?: string
  project_no?: string
  category?: string
  sub_category?: string
  status?: string
  customer_id?: string
  custom_attrs?: Record<string, unknown>
  // 业务表的快捷回写字段(用于回显)
  report_template_id?: string
  // 命中规则所需字段
  required_fields?: TemplateRequiredField[]
  // 优先级与状态
  priority: number
  enabled: boolean
  description?: string
  created_by?: string
  created_at?: string
  updated_at?: string
}

export interface TemplateBindingInput {
  binding_name: string
    entity_type: string
  template_id: string
  project_id?: string
  project_no?: string
  category?: string
  sub_category?: string
  status?: string
  customer_id?: string
  custom_attrs?: Record<string, unknown>
  priority?: number
  enabled?: boolean
  description?: string
  required_fields?: { field_key: string; field_label: string; field_type?: string; required?: boolean; default_value?: string }[]
}

export interface TemplateRequiredField {
  id: string
  binding_id: string
  field_key: string
  field_label: string
  field_type: string
  required: boolean
  default_value?: string
  sort_order: number
}

// 解析结果
export interface ResolveResult {
    entity_type: string
  entity_id: string
  binding?: TemplateBinding
  template_id?: string
  template_code?: string
  template_name?: string
  match_source: 'binding' | 'default' | 'report_template_id' | 'none'
  rule_snapshot?: Record<string, unknown>
}

// 渲染结果(由 binding 直接渲染)
export interface RenderResult {
    entity_type: string
  entity_id: string
  template_id?: string
  template_name?: string
  binding_id?: string
  match_source: string
  html: string
  data: Record<string, unknown>
  report_id?: string
  rendered_at: string
}

// 业务对象报告历史
export interface BusinessObjectReport {
  id: string
    entity_type: string
  entity_id: string
  template_id: string
  template_name?: string
  binding_id?: string
  report_no?: string
  title?: string
  file_format: 'html' | 'pdf' | 'docx' | 'xlsx'
  file_id?: string
  file_url?: string
  file_size?: number
  operator_user?: string
  status: 'rendered' | 'archived' | 'failed'
  error_message?: string
  rendered_at: string
}

export interface ListBindingsParams {
  entity_type?: string
  project_id?: string
  category?: string
  status?: string
  enabled?: boolean
  page?: number
  page_size?: number
}

export function listTemplateBindings(params?: ListBindingsParams) {
  return request.get<unknown, TemplateBinding[]>(`/template-bindings`, { params })
}

export function getTemplateBinding(id: string) {
  return request.get<unknown, TemplateBinding>(`/template-bindings/${id}`)
}

export function createTemplateBinding(data: TemplateBindingInput) {
  return request.post<unknown, TemplateBinding>('/template-bindings', data)
}

export function updateTemplateBinding(id: string, data: Partial<TemplateBindingInput>) {
  return request.put<unknown, TemplateBinding>(`/template-bindings/${id}`, data)
}

export function deleteTemplateBinding(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/template-bindings/${id}`)
}

// 根据业务上下文解析最佳匹配 binding
export function resolveTemplateBinding(entityType: string, entityId: string, ctx?: BusinessContext) {
  return request.post<unknown, ResolveResult>('/template-bindings/resolve', {
    entity_type: entityType,
    entity_id: entityId,
    context: ctx || {},
  })
}

// 通过 binding 预览(返回 HTML 字符串)
export function previewByBinding(entityType: string, entityId: string, ctx?: BusinessContext, bindingId?: string) {
  return request.post<unknown, { html: string; template_name?: string; binding_id?: string; match_source?: string }>(
    '/template-bindings/preview',
    { entity_type: entityType, entity_id: entityId, context: ctx || {}, binding_id: bindingId },
  )
}

// 通过 binding 生成并落库
export function generateByBinding(entityType: string, entityId: string, ctx?: BusinessContext, bindingId?: string) {
  return request.post<unknown, RenderResult>(
    '/template-bindings/generate',
    { entity_type: entityType, entity_id: entityId, context: ctx || {}, binding_id: bindingId },
  )
}

// 历史报告
export function listBusinessReports(params: { entity_type: string; entity_id: string; page?: number; page_size?: number }) {
  return request.get<unknown, BusinessObjectReport[]>('/template-bindings/reports', { params })
}
