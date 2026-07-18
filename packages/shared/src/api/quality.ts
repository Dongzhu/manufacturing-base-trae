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
  remark?: string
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
  return request.get<unknown, { data: QualityTemplate[] }>('/quality/templates', { params: { type } })
}

export function createQualityTemplate(data: {
  template_code: string
  template_name: string
  template_type: string
  schema_definition: Record<string, unknown>
  is_default?: boolean
}) {
  return request.post<unknown, { data: QualityTemplate }>('/quality/templates', data)
}

export function updateQualityTemplate(id: string, data: {
  template_code: string
  template_name: string
  template_type: string
  schema_definition: Record<string, unknown>
  is_default?: boolean
}) {
  return request.put<unknown, { data: QualityTemplate }>(`/quality/templates/${id}`, data)
}

export function deleteQualityTemplate(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/quality/templates/${id}`)
}

export function listInspections(params?: { page?: number; inspection_type?: string; result?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, { data: PageResult<QualityInspection> }>('/quality/inspections', { params })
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
  return request.post<unknown, { data: QualityInspection }>('/quality/inspections', data)
}

export function getInspection(id: string) {
  const path = '/quality/inspections/' + id
  return request.get<unknown, { data: QualityInspection }>(path)
}

export function submitInspection(id: string, data: { measurements: Record<string, unknown>; remark?: string }) {
  return request.post<unknown, { data: QualityInspection }>(`/quality/inspections/${id}/submit`, data)
}

export function deleteInspection(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/quality/inspections/${id}`)
}

export function updateInspection(id: string, data: { measurements?: Record<string, unknown>; remark?: string }) {
  return request.put<unknown, { data: QualityInspection }>(`/quality/inspections/${id}`, data)
}

export function reviseInspection(id: string, reason?: string) {
  return request.post<unknown, { data: QualityInspection }>(`/quality/inspections/${id}/revise`, { reason })
}

export function generateReport(id: string) {
  return request.post<unknown, { data: ReportResult }>(`/quality/inspections/${id}/generate-report`)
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
  return request.post<unknown, { data: BatchReportResult }>('/quality/inspections/batch-generate-reports', { ids })
}

export async function batchExportReportsZip(ids: string[]): Promise<Response> {
  const { shouldUseDemoAdapter } = await import('./demo/adapter')
  if (shouldUseDemoAdapter()) {
    const { handleDemoPost } = await import('./demo/store')
    const result = handleDemoPost('quality/inspections/batch-export-reports', { ids }) as {
      content?: string
      content_type?: string
    }
    return new Response(result?.content ?? '', {
      status: 200,
      headers: { 'Content-Type': result?.content_type ?? 'text/html' },
    })
  }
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
  const { fetchDemoAwarePreview } = await import('./demo/preview')
  return fetchDemoAwarePreview(`/quality/inspections/${id}/preview-report`, async () => {
    const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
    const token = localStorage.getItem('access_token')
    const res = await fetch(`${base}/quality/inspections/${id}/preview-report`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) throw new Error('预览失败')
    return res.text()
  })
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
