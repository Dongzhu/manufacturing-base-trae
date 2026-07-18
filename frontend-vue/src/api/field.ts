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
  return request.get<unknown, PageResult<FieldRecord>>(`/field/${modulePath(module)}`, { params })
}

export function getFieldRecord(module: string, id: string) {
  return request.get<unknown, FieldRecord>(`/field/${modulePath(module)}/${id}`)
}

export function createFieldRecord(module: string, body: Record<string, unknown>) {
  return request.post<unknown, FieldRecord>(`/field/${modulePath(module)}`, body)
}

export function updateFieldRecord(module: string, id: string, body: Record<string, unknown>) {
  return request.put<unknown, FieldRecord>(`/field/${modulePath(module)}/${id}`, body)
}

export function deleteFieldRecord(module: string, id: string) {
  return request.delete<unknown, { ok: boolean }>(`/field/${modulePath(module)}/${id}`)
}

export function confirmFieldRecord(module: string, id: string) {
  return request.post<unknown, FieldRecord>(`/field/${modulePath(module)}/${id}/confirm`)
}

export function reviseFieldRecord(module: string, id: string, reason?: string) {
  return request.post<unknown, FieldRecord>(`/field/${modulePath(module)}/${id}/revise`, { reason })
}

export const listFieldDocuments = listFieldRecords
export const getFieldDocument = getFieldRecord
export const createFieldDocument = createFieldRecord
export const confirmFieldDocument = confirmFieldRecord

export async function previewAcceptanceReport(id: string): Promise<string> {
  const { fetchPreview } = await import('./preview')
  return fetchPreview(`/field/acceptances/${id}/preview-report`)
}

export function generateAcceptanceReport(id: string) {
  return request.post<unknown, { report_url: string; file_id: string; pdf_file_id?: string }>(
    `/field/acceptances/${id}/generate-report`,
  )
}
