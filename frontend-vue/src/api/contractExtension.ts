import request from './request'
import type { PageResult } from './purchase'

// ===== 类型定义 =====

/** 合同模板类型 */
export type ContractTemplateType = 'purchase' | 'sales' | 'service' | 'other'

/** 法务审核状态 */
export type LegalReviewStatus = 'pending' | 'approved' | 'rejected'

/** 版本变更类型 */
export type VersionChangeType = 'create' | 'edit' | 'approve' | 'sign'

/** OCR 状态 */
export type OCRStatus = 'pending' | 'processing' | 'completed' | 'failed'

/** 签署状态 */
export type SignStatus = 'unsigned' | 'partial' | 'complete'

/** 归档状态 */
export type ArchiveStatus = 'active' | 'archived' | 'destroyed'

/** 审批流状态 */
export type FlowStatus = 'pending' | 'processing' | 'completed' | 'rejected'

/** 条款类别 */
export type ClauseCategory = 'payment' | 'delivery' | 'quality' | 'liability' | 'termination'

export interface ContractTemplate {
  id: string
  template_code: string
  template_name: string
  contract_type: ContractTemplateType
  template_content: string
  template_vars?: string
  clause_library?: string
  is_active: boolean
  is_default: boolean
  version: number
  created_by?: string
  created_at: string
  updated_at: string
  legal_review_status: LegalReviewStatus
  legal_review_by?: string
  legal_review_at?: string
  remark?: string
  [key: string]: unknown
}

export interface ContractVersion {
  id: string
  contract_id: string
  version_number: number
  version_content: string
  change_summary?: string
  change_type: VersionChangeType
  changed_by: string
  changed_at: string
  is_current: boolean
  metadata?: string
}

export interface ContractChangeTrack {
  id: string
  contract_id: string
  version_id?: string
  field_name: string
  old_value?: string
  new_value?: string
  change_reason?: string
  changed_by: string
  changed_at: string
  approval_status: 'pending' | 'approved' | 'rejected'
  approved_by?: string
  approved_at?: string
}

export interface ContractOriginal {
  id: string
  contract_id: string
  original_file_id?: string
  ocr_status: OCRStatus
  ocr_result?: string
  ocr_confidence?: number
  scan_quality?: 'high' | 'medium' | 'low'
  is_signed: boolean
  sign_status?: SignStatus
  archive_status: ArchiveStatus
  archive_location?: string
  retention_period?: number
  created_by?: string
  created_at: string
  updated_at: string
  archived_by?: string
  archived_at?: string
}

export interface ContractClause {
  id: string
  clause_code: string
  clause_name: string
  clause_category: ClauseCategory
  clause_content: string
  clause_vars?: string
  is_mandatory: boolean
  is_active: boolean
  legal_approved: boolean
  approved_by?: string
  approved_at?: string
  created_by?: string
  created_at: string
  updated_at: string
  usage_count: number
}

export interface ContractApprovalFlow {
  id: string
  contract_id: string
  flow_type: 'internal' | 'external' | 'legal'
  current_step: number
  total_steps: number
  flow_status: FlowStatus
  flow_config?: string
  created_by?: string
  created_at: string
  completed_at?: string
}

export interface ContractApprovalStep {
  id: string
  flow_id: string
  step_number: number
  step_name: string
  approver_type: 'user' | 'role' | 'department'
  approver_id?: string
  approval_action?: 'approve' | 'reject' | 'delegate'
  approval_comment?: string
  approved_at?: string
  is_required: boolean
  deadline?: string
  created_at: string
}

// ===== 常量 =====

export const CONTRACT_TEMPLATE_TYPES: Record<ContractTemplateType, string> = {
  purchase: '采购合同',
  sales: '销售合同',
  service: '服务合同',
  other: '其他合同',
}

export const LEGAL_REVIEW_STATUS: Record<LegalReviewStatus, { label: string; type: 'default' | 'success' | 'error' }> = {
  pending: { label: '待审核', type: 'default' },
  approved: { label: '已通过', type: 'success' },
  rejected: { label: '已驳回', type: 'error' },
}

export const OCR_STATUS: Record<OCRStatus, { label: string; type: 'default' | 'info' | 'success' | 'error' }> = {
  pending: { label: '待识别', type: 'default' },
  processing: { label: '识别中', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  failed: { label: '识别失败', type: 'error' },
}

export const ARCHIVE_STATUS: Record<ArchiveStatus, { label: string; type: 'default' | 'info' | 'success' }> = {
  active: { label: '在档', type: 'default' },
  archived: { label: '已归档', type: 'success' },
  destroyed: { label: '已销毁', type: 'info' },
}

export const FLOW_STATUS: Record<FlowStatus, { label: string; type: 'default' | 'info' | 'success' | 'error' }> = {
  pending: { label: '待处理', type: 'default' },
  processing: { label: '处理中', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  rejected: { label: '已驳回', type: 'error' },
}

export const CLAUSE_CATEGORIES: Record<ClauseCategory, string> = {
  payment: '付款条款',
  delivery: '交付条款',
  quality: '质量条款',
  liability: '违约责任',
  termination: '终止条款',
}

// ===== 合同模板 API =====

export function listContractTemplates(params?: {
  page?: number
  page_size?: number
  search?: string
  status?: string
}) {
  return request.get<unknown, PageResult<ContractTemplate>>('/contract-templates', { params })
}

export function getContractTemplate(id: string) {
  return request.get<unknown, ContractTemplate>(`/contract-templates/${id}`)
}

export function createContractTemplate(data: {
  template_code: string
  template_name: string
  contract_type: ContractTemplateType
  template_content: string
  template_vars?: string
  clause_library?: string
  is_default?: boolean
  remark?: string
}) {
  return request.post<unknown, ContractTemplate>('/contract-templates', data)
}

export function updateContractTemplate(id: string, data: {
  template_name?: string
  template_content?: string
  template_vars?: string
  clause_library?: string
  is_active?: boolean
  is_default?: boolean
  remark?: string
}) {
  return request.put<unknown, ContractTemplate>(`/contract-templates/${id}`, data)
}

export function approveContractTemplate(id: string, data: { status: 'approved' | 'rejected' }) {
  return request.post<unknown, ContractTemplate>(`/contract-templates/${id}/approve`, data)
}

export function deleteContractTemplate(id: string) {
  return request.delete<unknown, { deleted: boolean }>(`/contract-templates/${id}`)
}

export function generateContractFromTemplate(id: string, data: {
  title: string
    stage?: string
  reference_type?: string
  reference_id?: string
  party_type?: string
  party_id?: string
  material_id?: string
  correlation_id: string
  project_id?: string
  batch_id?: string
  total_amount?: number
  currency?: string
  effective_date?: string
  expiry_date?: string
  remark?: string
  variables?: Record<string, string>
}) {
  return request.post<unknown, { id: string; contract_no: string }>(`/contract-templates/${id}/generate`, data)
}

// ===== 合同版本 API =====

export function listContractVersions(params: { contract_id: string }) {
  return request.get<unknown, ContractVersion[]>('/contract-versions', { params })
}

export function getCurrentVersion(contractId: string) {
  return request.get<unknown, ContractVersion>(`/contract-versions/${contractId}/current`)
}

export function createContractVersion(data: {
  contract_id: string
  version_content: string
  change_summary?: string
  change_type?: VersionChangeType
  metadata?: string
  changes?: Array<{
    field_name: string
  old_value?: string
  new_value?: string
  change_reason?: string
  }>
}) {
  return request.post<unknown, ContractVersion>('/contract-versions', data)
}

// ===== 合同条款库 API =====

export function listContractClauses(params?: {
  page?: number
  page_size?: number
  search?: string
  clause_category?: ClauseCategory
  is_active?: boolean
}) {
  return request.get<unknown, PageResult<ContractClause>>('/contract-clauses', { params })
}

export function getContractClause(id: string) {
  return request.get<unknown, ContractClause>(`/contract-clauses/${id}`)
}

export function createContractClause(data: {
  clause_code: string
  clause_name: string
  clause_category: ClauseCategory
  clause_content: string
  clause_vars?: string
  is_mandatory?: boolean
}) {
  return request.post<unknown, ContractClause>('/contract-clauses', data)
}

export function updateContractClause(id: string, data: {
  clause_name?: string
  clause_content?: string
  clause_vars?: string
  is_mandatory?: boolean
  is_active?: boolean
}) {
  return request.put<unknown, ContractClause>(`/contract-clauses/${id}`, data)
}

export function approveContractClause(id: string) {
  return request.post<unknown, ContractClause>(`/contract-clauses/${id}/approve`)
}

// ===== 合同原件 API =====

export function listContractOriginals(params: { contract_id: string }) {
  return request.get<unknown, ContractOriginal[]>('/contract-originals', { params })
}

export function getContractOriginal(id: string) {
  return request.get<unknown, ContractOriginal>(`/contract-originals/${id}`)
}

export function createContractOriginal(data: {
  contract_id: string
  original_file_id?: string
  scan_quality?: 'high' | 'medium' | 'low'
  is_signed?: boolean
  sign_status?: SignStatus
  archive_location?: string
  retention_period?: number
}) {
  return request.post<unknown, ContractOriginal>('/contract-originals', data)
}

export function archiveContractOriginal(id: string, data: {
  archived_by: string
  archive_location?: string
}) {
  return request.post<unknown, ContractOriginal>(`/contract-originals/${id}/archive`, data)
}

// ===== 合同审批流 API =====

export function createContractApprovalFlow(data: {
  contract_id: string
  flow_type: 'internal' | 'external' | 'legal'
  total_steps: number
  flow_config?: string
  steps: Array<{
    step_name: string
  approver_type: 'user' | 'role' | 'department'
  approver_id?: string
  is_required?: boolean
  deadline?: string
  }>
}) {
  return request.post<unknown, ContractApprovalFlow>('/contract-flows', data)
}

export function processApprovalStep(flowId: string, data: {
  action: 'approve' | 'reject' | 'delegate'
  comment?: string
}) {
  return request.post<unknown, ContractApprovalFlow>(`/contract-flows/${flowId}/process-step`, data)
}
