import request from './request'
import type { PageResult } from './purchase'
export interface FieldRecord {
  id: string
  doc_no: string
  module_type?: string
  project_id?: string
  batch_id?: string
  correlation_id: string
  status: string
  remark?: string
  ext_data?: Record<string, unknown>
  created_at?: string
  updated_at?: string
  [key: string]: unknown
}

export const FIELD_STATUS: Record<string, string> = {
  draft: '草稿',
  planned: '计划中',
  pending: '待处理',
  in_progress: '进行中',
  confirmed: '已确认',
  received: '已签收',
  completed: '已完成',
  accepted: '已验收',
  active: '已激活',
  cancelled: '已取消',
}

function modulePath(moduleKey: string) {
  return moduleKey
}

export function listFieldRecords(module: string, params?: Record<string, string | number | undefined>) {
  return request.get<{ data: PageResult<FieldRecord> }>(`/field/${modulePath(module)}`, { params })
}

export function getFieldRecord(module: string, id: string) {
  return request.get<{ data: FieldRecord }>(`/field/${modulePath(module)}/${id}`)
}

export function createFieldRecord(module: string, body: Record<string, unknown>) {
  return request.post<{ data: FieldRecord }>(`/field/${modulePath(module)}`, body)
}

export function updateFieldRecord(module: string, id: string, body: Record<string, unknown>) {
  return request.put<{ data: FieldRecord }>(`/field/${modulePath(module)}/${id}`, body)
}

export function deleteFieldRecord(module: string, id: string) {
  return request.delete<{ data: { ok: boolean } }>(`/field/${modulePath(module)}/${id}`)
}

export function confirmFieldRecord(module: string, id: string) {
  return request.post<{ data: FieldRecord }>(`/field/${modulePath(module)}/${id}/confirm`)
}

export function reviseFieldRecord(module: string, id: string, reason?: string) {
  return request.post<{ data: FieldRecord }>(`/field/${modulePath(module)}/${id}/revise`, { reason })
}

export const listFieldDocuments = listFieldRecords
export const getFieldDocument = getFieldRecord
export const createFieldDocument = createFieldRecord
export const confirmFieldDocument = confirmFieldRecord

export async function previewAcceptanceReport(id: string): Promise<string> {
  const { fetchDemoAwarePreview } = await import('./demo/preview')
  return fetchDemoAwarePreview(`/field/acceptances/${id}/preview-report`, async () => {
    const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
    const token = localStorage.getItem('access_token')
    const res = await fetch(`${base}/field/acceptances/${id}/preview-report`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) throw new Error('预览失败')
    return res.text()
  })
}

export function generateAcceptanceReport(id: string) {
  return request.post<{ data: { report_url: string; file_id: string; pdf_file_id?: string } }>(
    `/field/acceptances/${id}/generate-report`,
  )
}
