import request from './request'

// =============================================================================
// 报告模板样例工作台 API
// ----------------------------------------------------------------
// 用于支撑"模板样例应支持编辑/微调 + 自定义字段 + 数据源绑定 + 字段绑定"功能。
// 与后端 contracts/openapi.yaml 路径一致。
// =============================================================================

// ---------- 通用 ----------

export interface PageResult<T> {
  items?: T[]
  list?: T[]
  total: number
  page?: number
  page_size?: number
}

// ---------- 字段类型 ----------

export type FieldType =
  | 'string'
  | 'number'
  | 'date'
  | 'datetime'
  | 'bool'
  | 'enum'
  | 'formula'
  | 'aggregate'
export const FIELD_TYPES : { label: string; value: FieldType }[] = [
  { label: '文本', value: 'string' },
  { label: '数值', value: 'number' },
  { label: '日期', value: 'date' },
  { label: '日期时间', value: 'datetime' },
  { label: '布尔', value: 'bool' },
  { label: '枚举', value: 'enum' },
  { label: '公式', value: 'formula' },
  { label: '聚合', value: 'aggregate' },
]

// ---------- 样例（Sample） ----------

export type SampleStatus = 'draft' | 'active' | 'archived'

export interface TemplateSample {
  id: string
  template_id: string
  binding_id?: string | null
  sample_code: string
  sample_name: string
  description?: string
  content_override?: string
  css_override?: string
  style_override?: Record<string, unknown>
  variable_override?: Record<string, unknown>
  status: SampleStatus
  source: 'preset' | 'custom' | 'imported'
  source_ref?: string | null
  version: number
  from_preset_id?: string | null
  created_by?: string
  created_at?: string
  updated_at?: string
  published_at?: string
  fields?: TemplateField[]
  bindings?: TemplateFieldBinding[]
}

export interface SampleListFilter {
  template_id?: string
  binding_id?: string
  status?: SampleStatus
  source?: string
  search?: string
  page?: number
  page_size?: number
}

export interface SampleInput {
  template_id: string
  binding_id?: string | null
  sample_code: string
  sample_name: string
  description?: string
  content_override?: string
  css_override?: string
  style_override?: Record<string, unknown>
  variable_override?: Record<string, unknown>
  status?: SampleStatus
  source?: 'preset' | 'custom' | 'imported'
  source_ref?: string | null
  fields?: FieldInput[]
  bindings?: BindingInput[]
  from_preset_id?: string | null
}

export interface MicroAdjustInput {
  content_override?: string
  css_override?: string
  style_override?: Record<string, unknown>
  variable_override?: Record<string, unknown>
  reason?: string
}

export interface CloneInput {
  sample_code: string
  sample_name: string
}

// ---------- 字段（Field） ----------

export interface TemplateField {
  id: string
  sample_id: string
  field_key: string
  field_label: string
  field_type: FieldType
  field_group?: string
  required?: boolean
  default_value?: unknown
  options?: Array<{ label: string; value: unknown }>
  formula?: string
  aggregate_source?: string
  sort_order?: number
  description?: string
  created_at?: string
  updated_at?: string
}

export interface FieldInput {
  field_key: string
  field_label: string
  field_type: FieldType
  field_group?: string
  required?: boolean
  default_value?: unknown
  options?: Array<{ label: string; value: unknown }>
  formula?: string
  aggregate_source?: string
  sort_order?: number
  description?: string
}

// ---------- 数据源（DataSource） ----------

export type DataSourceType = 'constant' | 'db_table' | 'db_query' | 'aggregate' | 'api'
export const DATA_SOURCE_TYPES : { label: string; value: DataSourceType; description: string }[] = [
  { label: '常量', value: 'constant', description: '固定值、当前时间、当前用户等'},
  { label: '数据库表', value: 'db_table', description: '从指定数据表读取'},
  { label: '数据库查询', value: 'db_query', description: '执行自定义 SQL 查询'},
  { label: '聚合', value: 'aggregate', description: '对其他数据源做聚合（sum/count/avg）'},
  { label: 'API', value: 'api', description: '调用外部 HTTP 接口'},
]

export interface TemplateDataSource {
  id: string
  source_code: string
  source_name: string
  source_type: DataSourceType
  description?: string
  config: Record<string, unknown>
  output_schema?: Array<{ name: string; type: string; description?: string }>
  enabled: boolean
  is_builtin?: boolean
  created_by?: string
  created_at?: string
  updated_at?: string
}

export interface DataSourceInput {
  source_code: string
  source_name: string
  source_type: DataSourceType
  description?: string
  config: Record<string, unknown>
  output_schema?: Array<{ name: string; type: string; description?: string }>
  enabled?: boolean
}

export interface DataSourcePreviewResult {
  data: unknown
  rows_count: number
  duration_ms: number
}

// ---------- 绑定（Binding） ----------

export interface TemplateFieldBinding {
  id: string
  sample_id: string
  field_key: string
  data_source_id: string
  data_source_code?: string
  source_path?: string
  parameters?: Record<string, unknown>
  transform?: string
  fallback_value?: unknown
  sort_order?: number
  created_at?: string
  updated_at?: string
}

export interface BindingInput {
  field_key: string
  data_source_id: string
  source_path?: string
  parameters?: Record<string, unknown>
  transform?: string
  fallback_value?: unknown
  sort_order?: number
}

export interface ResolveBindingParams {
  params?: Record<string, unknown>
}

export interface ResolveBindingResult {
  values: Record<string, unknown>
  duration_ms: number
}

export interface PreviewSampleParams {
  params?: Record<string, unknown>
}

export interface PreviewSampleResult {
  html: string
  resolved: Record<string, unknown>
  duration_ms: number
}

// ---------- 修订（Revision） ----------

export interface SampleRevision {
  id: string
  sample_id: string
  revision: number
  change_type: 'create' | 'update' | 'micro_adjust' | 'publish' | 'archive' | 'rollback' | 'clone'
  change_summary?: string
  diff?: Array<Record<string, unknown>>
  snapshot?: Record<string, unknown>
  operator?: string
  created_at: string
}

// =============================================================================
// 样例接口
// =============================================================================

export async function listTemplateSamples(
  filter: SampleListFilter = {},
): Promise<{ items: TemplateSample[]; total: number }> {
  const data = await request.get<unknown>(`/template-samples`, { params: filter })
  const payload = data as any
  const items: TemplateSample[] = payload.items ?? payload.list ?? []
  const total = payload.total ?? (Array.isArray(items) ? items.length : 0)
  return { items, total }
}

export function getTemplateSample(id: string) {
  return request.get<unknown, TemplateSample>(`/template-samples/${id}`)
}

export function createTemplateSample(payload: SampleInput) {
  return request.post<unknown, TemplateSample>('/template-samples', payload)
}

export function updateTemplateSample(id: string, payload: SampleInput) {
  return request.put<unknown, TemplateSample>(`/template-samples/${id}`, payload)
}

export function microAdjustTemplateSample(id: string, payload: MicroAdjustInput) {
  return request.post<unknown, TemplateSample>(`/template-samples/${id}/micro-adjust`, payload)
}

export function deleteTemplateSample(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/template-samples/${id}`)
}

export function cloneTemplateSample(id: string, payload: CloneInput) {
  return request.post<unknown, TemplateSample>(`/template-samples/${id}/clone`, payload)
}

export function publishTemplateSample(id: string) {
  return request.post<unknown, TemplateSample>(`/template-samples/${id}/publish`)
}

export function archiveTemplateSample(id: string) {
  return request.post<unknown, TemplateSample>(`/template-samples/${id}/archive`)
}

// =============================================================================
// 字段接口
// =============================================================================

export function listSampleFields(sampleId: string) {
  return request.get<unknown, TemplateField[]>(`/template-samples/${sampleId}/fields`)
}

export function addSampleField(sampleId: string, payload: FieldInput) {
  return request.post<unknown, TemplateField>(`/template-samples/${sampleId}/fields`, payload)
}

export function updateSampleField(sampleId: string, fieldId: string, payload: FieldInput) {
  return request.put<unknown, TemplateField>(
    `/template-samples/${sampleId}/fields/${fieldId}`,
    payload,
  )
}

export function deleteSampleField(sampleId: string, fieldId: string) {
  return request.delete<unknown, { ok: boolean }>(
    `/template-samples/${sampleId}/fields/${fieldId}`,
  )
}

// =============================================================================
// 数据源接口
// =============================================================================

export async function listTemplateDataSources(params: {
  source_type?: DataSourceType
  enabled?: boolean
} = {}): Promise<TemplateDataSource[]> {
  const data = await request.get<unknown, TemplateDataSource[] | { items: TemplateDataSource[] }>(
    '/template-data-sources',
    { params },
  )
  return Array.isArray(data) ? data : (data.items ?? [])
}

export function getTemplateDataSource(id: string) {
  return request.get<unknown, TemplateDataSource>(`/template-data-sources/${id}`)
}

export function createTemplateDataSource(payload: DataSourceInput) {
  return request.post<unknown, TemplateDataSource>('/template-data-sources', payload)
}

export function updateTemplateDataSource(id: string, payload: DataSourceInput) {
  return request.put<unknown, TemplateDataSource>(`/template-data-sources/${id}`, payload)
}

export function deleteTemplateDataSource(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/template-data-sources/${id}`)
}

export function previewTemplateDataSource(id: string, params: Record<string, unknown> = {}) {
  return request.post<unknown, DataSourcePreviewResult>(
    `/template-data-sources/${id}/preview`,
    { params },
  )
}

// =============================================================================
// 绑定接口
// =============================================================================

export function listSampleBindings(sampleId: string) {
  return request.get<unknown, TemplateFieldBinding[]>(`/template-samples/${sampleId}/bindings`)
}

export function resolveSampleBindings(sampleId: string, params: Record<string, unknown> = {}) {
  return request.post<unknown, ResolveBindingResult>(
    `/template-samples/${sampleId}/resolve`,
    params,
  )
}

export function previewSample(sampleId: string, params: Record<string, unknown> = {}) {
  return request.post<unknown, string>(`/template-samples/${sampleId}/preview`, params)
}

// =============================================================================
// 修订接口
// =============================================================================

export function listSampleRevisions(sampleId: string) {
  return request.get<unknown, SampleRevision[]>(`/template-samples/${sampleId}/revisions`)
}

export function getSampleRevision(sampleId: string, revision: number) {
  return request.get<unknown, SampleRevision>(
    `/template-samples/${sampleId}/revisions/${revision}`,
  )
}

export function rollbackSample(sampleId: string, revision: number) {
  return request.post<unknown, TemplateSample>(
    `/template-samples/${sampleId}/revisions/${revision}/rollback`,
  )
}
