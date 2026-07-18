import request from './request'
import type { PageResult } from './purchase'

export interface SchemaField {
  key: string
  type: string
  label?: string
  required?: boolean
  min?: number
  max?: number
  options?: string[]
  defaultValue?: unknown
  unit?: string
  placeholder?: string
}

// ============ 布局设计器类型 ============

/** 布局组件实例 */
export interface LayoutComponent {
  id: string
  type: string
  props: Record<string, unknown>
  children?: LayoutComponent[]
  /** 布局区域（V2 引擎使用） */
  areaId?: string
  /** 样式预设 */
  stylePresetId?: string
  /** 排序索引 */
  index?: number
  /** 所属区域 */
  area?: string
}

/** 布局断点配置 */
export interface LayoutBreakpoint {
  name: string
  minWidth: number
  columns?: number
  gap?: string
  direction?: 'row' | 'column'
}

/** 布局区域 */
export interface LayoutArea {
  id: string
  name?: string
  /** 区域在网格中的位置 */
  gridColumn?: string
  gridRow?: string
  /** 区域样式 */
  style?: Record<string, string>
}

/** 布局配置（兼容 V1/V2） */
export interface LayoutConfig {
  /** V1: 组件树 */
  components: LayoutComponent[]
  /** V1: 全局样式 */
  style?: string
  /** V2: 布局方向 */
  direction?: 'row' | 'column'
  /** V2: 布局区域列表 */
  areas?: LayoutArea[]
  /** V2: 响应式断点 */
  responsive?: LayoutBreakpoint[]
  /** 版本号 */
  version?: string
}

export interface QualityTemplate {
  id: string
  template_code: string
  template_name: string
  template_type: string
  schema_definition: string | { fields?: SchemaField[] }
  is_default: boolean
}

export interface QualityInspection {
  id: string
  inspection_no: string
  template_id?: string
  template?: QualityTemplate
  inspection_type: string
  source_type: string
  source_id: string
  correlation_id?: string
  result: string
  measurements: string | Record<string, unknown>
  defect_count: number
  inspection_date: string
  report_generated?: boolean
  report_url?: string
  pdf_report_url?: string
  applied_seals?: string | { seals: AppliedSealItem[] }
  remark?: string
  [key: string]: unknown
}

export interface AppliedSealItem {
  seal_id: string
  position?: string
  x_percent?: number
  y_percent?: number
  main_text?: string
  sub_text?: string
  footer_text?: string
}

export interface ReportResult {
  html: string
  file_id: string
  file_no: string
  report_url: string
  pdf_file_id?: string
  pdf_report_url?: string
}

export const INSPECTION_RESULT: Record<string, { label: string; type: 'success' | 'error' | 'warning' | 'default' }> = {
  pass: { label: '合格', type: 'success' },
  fail: { label: '不合格', type: 'error' },
  pending: { label: '待检', type: 'warning' },
}

export function listTemplates(type?: string) {
  return request.get<unknown, QualityTemplate[]>('/quality/templates', { params: { type } })
}

export function createQualityTemplate(data: {
  template_code: string
  template_name: string
  template_type: string
  schema_definition: Record<string, unknown>
  is_default?: boolean
}) {
  return request.post<unknown, QualityTemplate>('/quality/templates', data)
}

export function updateQualityTemplate(id: string, data: {
  template_code: string
  template_name: string
  template_type: string
  schema_definition: Record<string, unknown>
  is_default?: boolean
}) {
  return request.put<unknown, QualityTemplate>(`/quality/templates/${id}`, data)
}

export function deleteQualityTemplate(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/quality/templates/${id}`)
}

export function listInspections(params?: { page?: number; page_size?: number; inspection_type?: string; result?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, PageResult<QualityInspection>>('/quality/inspections', { params })
}

export function createInspection(data: {
  template_id?: string
  inspection_type: string
  source_type: string
  source_id: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
  measurements?: Record<string, unknown>
  remark?: string
}) {
  return request.post<unknown, QualityInspection>('/quality/inspections', data)
}

export function getInspection(id: string) {
  const path = '/quality/inspections/' + id
  return request.get<unknown, QualityInspection>(path)
}

export function submitInspection(id: string, data: { measurements: Record<string, unknown>; remark?: string }) {
  return request.post<unknown, QualityInspection>(`/quality/inspections/${id}/submit`, data)
}

export function deleteInspection(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/quality/inspections/${id}`)
}

export function updateInspection(id: string, data: { measurements?: Record<string, unknown>; remark?: string }) {
  return request.put<unknown, QualityInspection>(`/quality/inspections/${id}`, data)
}

export function reviseInspection(id: string, reason?: string) {
  return request.post<unknown, QualityInspection>(`/quality/inspections/${id}/revise`, { reason })
}

export function generateReport(id: string) {
  return request.post<unknown, ReportResult>(`/quality/inspections/${id}/generate-report`)
}

export interface BatchReportResult {
  total: number
  success: number
  failed: number
  items: Array<{
    id: string
    inspection_no: string
    report_url?: string
    pdf_report_url?: string
    error?: string
  }>
}

export function batchGenerateReports(ids: string[]) {
  return request.post<unknown, BatchReportResult>('/quality/inspections/batch-generate-reports', { ids })
}

export async function batchExportReportsZip(ids: string[]): Promise<Response> {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const token = localStorage.getItem('access_token')
  return fetch(`${base}/quality/inspections/batch-export-reports`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ ids }),
  })
}

export async function previewReport(id: string): Promise<string> {
  const { fetchPreview } = await import('./preview')
  return fetchPreview(`/quality/inspections/${id}/preview-report`)
}

export function parseSchema(tpl?: QualityTemplate): { fields?: SchemaField[] } | null {
  if (!tpl?.schema_definition) return null
  if (typeof tpl.schema_definition === 'object') return tpl.schema_definition
  try {
    return JSON.parse(tpl.schema_definition)
  } catch {
    return null
  }
}

export function parseMeasurements(insp: QualityInspection): Record<string, unknown> {
  if (!insp.measurements) return {}
  if (typeof insp.measurements === 'object') return insp.measurements
  try {
    return JSON.parse(insp.measurements as string)
  } catch {
    return {}
  }
}

// ============ 高级报告渲染 ============

/** 报告渲染格式 */
export type ReportFormat = 'html' | 'pdf' | 'docx' | 'xlsx'

/** 报告渲染选项 */
export interface RenderReportOptions {
  layout_override?: LayoutConfig | null
  theme?: string
  paper_size?: string
}

/**
 * 渲染检验报告（支持布局覆盖）
 * 返回 HTML 字符串或 Blob（二进制格式如 pdf/docx）
 */
export async function renderReport(
  id: string,
  format: ReportFormat = 'html',
  options: RenderReportOptions = {},
): Promise<string | Blob> {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const token = localStorage.getItem('access_token')
  const url = `${base}/quality/inspections/${id}/render-report`
  const res = await fetch(url, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ format, ...options }),
  })
  if (!res.ok) {
    throw new Error(`报告渲染失败: ${res.status}`)
  }
  const contentType = res.headers.get('content-type') || ''
  if (contentType.includes('text/html') || format === 'html') {
    return res.text()
  }
  return res.blob()
}
