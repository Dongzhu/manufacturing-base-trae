import request from './request'

export interface Seal {
  id: string
  seal_name: string
  seal_type: 'company' | 'personal' | 'department'
  image_url?: string
  mime_type: string
  file_size: number
  is_default: boolean
  is_active: boolean
  width: number
  height: number
  position_x: number
  position_y: number
  rotation: number
  opacity: number
  created_at: string
  updated_at: string
  [key: string]: unknown
}

export interface Signature {
  id: string
  signature_name: string
  signer_name: string
  signer_title: string
  signer_id: string
  image_url?: string
  mime_type: string
  file_size: number
  is_default: boolean
  is_active: boolean
  width: number
  height: number
  position_x: number
  position_y: number
  created_at: string
  updated_at: string
  [key: string]: unknown
}

export interface SignaturePosition {
  id: string
    entity_type: string
  document_type: string
  seal_id?: string
  signature_id?: string
  position_x: number
  position_y: number
  page_number: number
  sequence: number
  is_enabled: boolean
  [key: string]: unknown
}

// Seal APIs
export function listSeals(params?: Record<string, unknown>) {
  return request.get<unknown, Seal[]>('/signatures/seals', { params })
}

export function getSeal(id: string) {
  return request.get<unknown, Seal>(`/signatures/seals/${id}`)
}

export function getDefaultSeal() {
  return request.get<unknown, Seal>('/signatures/seals/default')
}

export function createSeal(formData: FormData) {
  return request.post<unknown, Seal>('/signatures/seals', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function updateSeal(id: string, formData: FormData) {
  return request.put<unknown, Seal>(`/signatures/seals/${id}`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function deleteSeal(id: string) {
  return request.delete<unknown, void>(`/signatures/seals/${id}`)
}

export function setDefaultSeal(id: string) {
  return request.put<unknown, void>(`/signatures/seals/${id}/default`)
}

// Signature APIs
export function listSignatures() {
  return request.get<unknown, Signature[]>('/signatures/signatures')
}

export function getSignature(id: string) {
  return request.get<unknown, Signature>(`/signatures/signatures/${id}`)
}

export function createSignature(formData: FormData) {
  return request.post<unknown, Signature>('/signatures/signatures', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function deleteSignature(id: string) {
  return request.delete<unknown, void>(`/signatures/signatures/${id}`)
}

export function setDefaultSignature(id: string) {
  return request.put<unknown, void>(`/signatures/signatures/${id}/default`)
}

// Position APIs
export function listPositions(entityType?: string) {
  const params = entityType ? `?entity_type=${entityType}` : ''
  return request.get<unknown, SignaturePosition[]>(`/signatures/positions${params}`)
}

export function upsertPosition(data: Partial<SignaturePosition>) {
  return request.post<unknown, SignaturePosition>('/signatures/positions', data)
}

export function deletePosition(id: string) {
  return request.delete<unknown, void>(`/signatures/positions/${id}`)
}

export const ENTITY_TYPE_LABELS: Record<string, string> = {
  quality_report: '质检报告',
  shipment: '发货单',
  purchase_order: '采购单',
  acceptance_report: '验收报告',
}

export const SEAL_TYPE_LABELS: Record<string, string> = {
  company: '公司章',
  personal: '人名章',
  department: '部门章',
}
