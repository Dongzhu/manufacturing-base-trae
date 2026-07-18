import request from './request'

export interface DocumentFile {
  id: string
  file_no: string
  original_name: string
  mime_type: string
  file_size: number
  entity_type: string
  entity_id: string
  file_category: string
  is_backup: boolean
  created_at: string
}

export interface OCRExtractResult {
  confidence: number
  raw_text: string
  measurements: Record<string, unknown>
  layout_hints: Array<{ label: string; value: string; row: number; col: number }>
  source_format: string
}

export function uploadFile(data: {
  file: File
  entity_type: string
  entity_id: string
  category?: string
}) {
  const form = new FormData()
  form.append('file', data.file)
  form.append('entity_type', data.entity_type)
  form.append('entity_id', data.entity_id)
  if (data.category) form.append('category', data.category)
  return request.post<unknown, { data: DocumentFile }>('/files/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function listFiles(entityType: string, entityId: string) {
  return request.get<unknown, { data: DocumentFile[] }>('/files', {
    params: { entity_type: entityType, entity_id: entityId },
  })
}

export function getFileDownloadUrl(fileId: string) {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  return `${base}/files/${fileId}/download`
}

export function extractOCR(file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post<unknown, { data: OCRExtractResult }>('/ocr/extract', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}
