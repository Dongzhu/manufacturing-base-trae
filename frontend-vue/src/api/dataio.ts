import request from './request'

export interface DataEntityDef {
  key: string
  label: string
  exportable: boolean
  importable: boolean
  columns: Array<{ key: string; label: string; required?: boolean }>
}

export interface ImportResult {
  operation_id: string
  total_rows: number
  success_rows: number
  failed_rows: number
  errors: string[]
}

export function listDataEntities() {
  return request.get<unknown, DataEntityDef[]>('/data/entities')
}

export async function exportEntity(
  entity: string,
  format: 'csv' | 'json' | 'xlsx' = 'csv',
  params?: Record<string, string>,
): Promise<Response> {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const token = localStorage.getItem('access_token')
  const qs = new URLSearchParams({ format, ...params })
  return fetch(`${base}/data/export/${entity}?${qs}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
}

export async function importEntity(entity: string, file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post<unknown, ImportResult>(`/data/import/${entity}`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}
