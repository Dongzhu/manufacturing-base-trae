import request from './request'
import type { PageResult } from './purchase'

export interface Contract {
  id: string
  contract_no: string
  title: string
  contract_type: string
  stage?: string
  reference_type?: string
  reference_id?: string
  party_type?: string
  party_id?: string
  party_name?: string
  material_id?: string
  material_name?: string
  correlation_id: string
  project_id?: string
  batch_id?: string
  total_amount: number
  currency: string
  status: string
  sign_date?: string
  effective_date?: string
  expiry_date?: string
  remark?: string
  created_at: string
  updated_at?: string
  sign_method?: string
  parties?: Array<{
    party_id?: string
    party_name?: string
    role?: string
    sign_status?: string
    signed?: boolean
    signed_at?: string
  }>
  [key: string]: unknown
}

export interface ContractDimensionItem {
  key: string
  label: string
  count: number
  total_amount: number
  pending_count: number
  signed_count: number
}

export interface ContractSummary {
  total: number
  by_status: Record<string, number>
  by_type: Record<string, number>
  dimensions: Record<string, ContractDimensionItem[]>
}

export const CONTRACT_TYPES: Record<string, string> = {
  purchase: '采购合同',
  sales: '销售合同',
  service: '服务合同',
  installation: '安装合同',
  acceptance: '验收合同',
  framework: '框架合同',
  finance: '财务合同',
}

export const CONTRACT_STATUS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  draft: { label: '草稿', type: 'default' },
  pending: { label: '待签', type: 'warning' },
  signed: { label: '已签', type: 'info' },
  executing: { label: '执行中', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  terminated: { label: '已终止', type: 'error' },
}

export const CONTRACT_VIEWS = [
  { key: 'all', label: '全部' },
  { key: 'project', label: '项目' },
  { key: 'goods', label: '货品' },
  { key: 'stage', label: '工序' },
  { key: 'finance', label: '财务' },
] as const

export type ContractView = typeof CONTRACT_VIEWS[number]['key']

export function listContracts(params?: {
  page?: number
  page_size?: number
  status?: string
  contract_type?: string
  stage?: string
  view?: string
  search?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  reference_type?: string
  reference_id?: string
}) {
  return request.get<unknown, PageResult<Contract>>('/contracts', { params })
}

export function getContractSummary(params?: {
  view?: string
  status?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
}) {
  return request.get<unknown, ContractSummary>('/contracts/summary', { params })
}

export function getContract(id: string) {
  return request.get<unknown, Contract>(`/contracts/${id}`)
}

export function createContract(data: Partial<Contract> & { title: string; contract_type: string; correlation_id: string }) {
  return request.post<unknown, Contract>('/contracts', data)
}

export function updateContract(id: string, data: Partial<Contract>) {
  return request.put<unknown, Contract>(`/contracts/${id}`, data)
}

export function deleteContract(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/contracts/${id}`)
}

export interface ContractActionResult {
  contract: Contract
  report?: { report_url: string; file_id: string; pdf_file_id?: string; pdf_report_url?: string }
}

function parseContractActionPayload(data: Contract | (ContractActionResult & Record<string, unknown>)): ContractActionResult {
  if (data && typeof data === 'object' && 'contract' in data && data.contract) {
    const row = data as ContractActionResult & { report_url?: string; file_id?: string; pdf_file_id?: string; pdf_report_url?: string }
    return {
      contract: row.contract,
      report: row.report ?? (row.report_url ? {
        report_url: row.report_url,
        file_id: String(row.file_id ?? ''),
        pdf_file_id: row.pdf_file_id,
        pdf_report_url: row.pdf_report_url,
      } : undefined),
    }
  }
  const flat = data as Contract & { report_url?: string; file_id?: string; pdf_file_id?: string; pdf_report_url?: string }
  if (flat.report_url) {
    const { report_url, file_id, pdf_file_id, pdf_report_url, ...contract } = flat
    return {
      contract: contract as Contract,
      report: { report_url, file_id: String(file_id ?? ''), pdf_file_id, pdf_report_url },
    }
  }
  return { contract: data as Contract }
}

export function contractAction(id: string, action: 'submit' | 'sign' | 'execute' | 'complete' | 'terminate') {
  return request.post<unknown, Contract | (ContractActionResult & Record<string, unknown>)>(`/contracts/${id}/${action}`)
    .then((res) => parseContractActionPayload(res))
}

export async function previewContractReport(id: string): Promise<string> {
  try {
    const res = await request.get<unknown, { html: string }>(`/contracts/${id}/report/preview`)
    return res.html ?? ''
  } catch {
    return ''
  }
}

export function generateContractReport(id: string) {
  return request.post<unknown, { report_url: string; file_id: string; pdf_file_id?: string; pdf_report_url?: string }>(
    `/contracts/${id}/report/generate`
  )
}

export interface ContractStructuredFields {
  contract_no?: string
  title?: string
  party_a?: string
  party_b?: string
  amount?: number
  total_amount?: number
  contract_type?: string
  currency?: string
  signing_location?: string
  sign_date?: string
  effective_date?: string
  expiry_date?: string
  payment_terms?: string
  breach_clause?: string
  dispute_clause?: string
  parties?: Array<{
    role?: string
    name?: string
    tax_no?: string
    legal_rep?: string
  }>
  items?: Array<{
    name?: string
    spec?: string
    quantity?: number
    unit?: string
    unit_price?: number
    amount?: number
  }>
  [key: string]: unknown
}

export interface ContractOCRResult {
  id: string
  contract_id: string
  file_name: string
  file_url?: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  ocr_status?: 'pending' | 'processing' | 'completed' | 'failed'
  ocr_text?: string
  raw_text?: string
  structured_data?: string
  confidence?: number
  ocr_source?: string
  file_hash?: string
  processed_at?: string
  error_message?: string
  created_at: string
  updated_at?: string
  [key: string]: unknown
}

export const OCR_STATUS_LABELS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  pending: { label: '待处理', type: 'default' },
  processing: { label: '识别中', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  failed: { label: '失败', type: 'error' },
}

export function scanUploadContract(contractId: string, file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<unknown, ContractOCRResult>(
    `/contracts/${contractId}/scan-upload`,
    formData,
    { headers: { 'Content-Type': 'multipart/form-data' } },
  )
}

export function listContractOCRResults(contractId: string) {
  return request.get<unknown, ContractOCRResult[]>(`/contracts/${contractId}/ocr-results`)
    .then(res => Array.isArray(res) ? res : [])
}

export function applyContractOCRResult(contractId: string, resultId: string) {
  return request.post<unknown, Contract>(`/contracts/${contractId}/ocr-results/${resultId}/apply`)
}

export interface ContractTemplateVar {
  id?: string
  key: string
  var_key?: string
  label: string
  var_label?: string
  type: string
  var_type?: string
  group?: string
  var_group?: string
  required?: boolean
  default_value?: string
  [key: string]: unknown
}

export const VAR_TYPE_LABELS: Record<string, string> = {
  string: '文本',
  number: '数字',
  date: '日期',
  select: '选项',
}

export const VAR_GROUP_LABELS: Record<string, string> = {
  basic: '基本信息',
  party: '签约方',
  amount: '金额条款',
  delivery: '交付条款',
  other: '其他',
}

export function listTemplateVars(templateId: string) {
  return request.get<unknown, ContractTemplateVar[]>(`/contract-templates/${templateId}/vars`)
}

export function renderTemplate(templateId: string, vars: Record<string, unknown>): Promise<{ html: string; replaced: number; unresolved: string[] }> {
  return request.post<unknown, { html: string; replaced: number; unresolved: string[] }>(
    `/contract-templates/${templateId}/render`,
    { variables: vars }
  )
}

export function createContractFromTemplate(templateId: string, vars: Record<string, unknown>) {
  return request.post<unknown, Contract>(`/contract-templates/${templateId}/create-contract`, { variables: vars })
}

export function listActiveTemplates() {
  return request.get<unknown, Array<{ id: string; name: string }>>('/contract-templates/active')
    .then(res => Array.isArray(res) ? res : [])
}

export interface ContractSignature {
  id: string
  contract_id: string
  signatory_id: string
  signatory_name: string
  signatory_role: string
  sign_role?: string
  sign_method: string
  sign_service?: string
  status: 'pending' | 'signed' | 'rejected' | 'expired'
  sign_status?: 'pending' | 'signed' | 'rejected' | 'expired'
  signed_at?: string
  verify_status?: 'unverified' | 'valid' | 'invalid'
  verify_result?: string
  seal_image_url?: string
  seal_image_hash?: string
  certificate?: string
  cert_serial?: string
  cert_subject?: string
  tsa_token?: string
  remark?: string
  [key: string]: unknown
}

export interface SignFlowStatus {
  contract_id: string
  flow_id?: string
  status: 'not_started' | 'signing' | 'completed' | 'terminated'
  flow_status?: 'not_started' | 'signing' | 'completed' | 'terminated'
  parties: Array<{
    party_id: string
    party_name: string
    role: string
    sign_status?: 'pending' | 'signing' | 'signed' | 'rejected' | 'expired'
    signed: boolean
    signed_at?: string
  }>
  started_at?: string
  completed_at?: string
  created_at?: string
  [key: string]: unknown
}

export const SIGN_METHOD_LABELS: Record<string, string> = {
  offline: '线下签署',
  esign: '电子签章',
  ca: 'CA 证书签',
  face: '人脸认证签',
}

export const SIGN_STATUS_LABELS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  pending: { label: '待签署', type: 'warning' },
  signed: { label: '已签署', type: 'success' },
  rejected: { label: '已拒签', type: 'error' },
  expired: { label: '已过期', type: 'default' },
}

export const VERIFY_STATUS_LABELS: Record<string, { label: string; type: 'default' | 'success' | 'error' }> = {
  unverified: { label: '未验证', type: 'default' },
  valid: { label: '验证通过', type: 'success' },
  invalid: { label: '验证失败', type: 'error' },
}

export const SIGN_SERVICE_LABELS: Record<string, string> = {
  esign: 'e签宝',
  docusign: 'DocuSign',
  internal: '内部签章',
}

export const PARTY_ROLE_LABELS: Record<string, string> = {
  party_a: '甲方',
  party_b: '乙方',
  guarantor: '担保方',
  witness: '见证方',
}

export function getContractDetail(id: string) {
  return request.get<unknown, Contract>(`/contracts/${id}/detail`)
    .catch(() => getContract(id))
}

export function getContractSignStatus(contractId: string) {
  return request.get<unknown, SignFlowStatus>(`/contracts/${contractId}/sign/status`)
}

export function listContractSignatures(contractId: string) {
  return request.get<unknown, ContractSignature[]>(`/contracts/${contractId}/signatures`)
    .then(res => Array.isArray(res) ? res : [])
}

export function startContractSign(contractId: string, data?: { sign_method?: string; sign_service?: string; parties?: Array<{ signatory_id: string; signatory_name: string; role: string }> }) {
  return request.post<unknown, SignFlowStatus>(`/contracts/${contractId}/sign/start`, data ?? {})
}

export function finishContractSign(contractId: string, signatureId?: string) {
  return request.post<unknown, SignFlowStatus>(`/contracts/${contractId}/sign/finish`, signatureId ? { signature_id: signatureId } : {})
}

export type ArchiveFormat = 'pdf' | 'word' | 'image' | 'original'

export interface ContractArchiveFile {
  id: string | number
  file_name?: string
  file_type?: string
  file_format?: string
  file_size?: number
  file_hash?: string
  file_url?: string
  [key: string]: unknown
}

export interface ContractArchive {
  id: string
  contract_id: string
  contract_no: string
  title: string
  archive_no: string
  status: 'active' | 'destroyed' | 'transferred'
  archive_status?: string
  file_type: string
  format: ArchiveFormat
  archive_format?: ArchiveFormat | string
  file_url?: string
  file_name?: string
  file_size?: number
  archive_location?: string
  retention_years?: number
  retention_period?: number
  retention_until?: string
  archived_at: string
  archive_date?: string
  destroyed_at?: string
  destroy_date?: string
  destroy_reason?: string
  fond_code?: string
  category_code?: string
  year?: number
  sequence_no?: string | number
  authenticity_verified?: boolean
  integrity_verified?: boolean
  usability_verified?: boolean
  security_verified?: boolean
  verify_result?: string
  verify_at?: string
  integrity_hash?: string
  signature_value?: string
  signature_cert?: string
  signed_at?: string
  files?: ContractArchiveFile[]
  archive_metadata?: string
  [key: string]: unknown
}

export interface ArchiveStats {
  total: number
  total_count?: number
  active: number
  archived_count?: number
  destroyed: number
  destroyed_count?: number
  pending_destroy?: number
  by_format: Record<string, number>
  by_file_type: Record<string, number>
  [key: string]: unknown
}

export const ARCHIVE_STATUS_LABELS: Record<string, { label: string; type: 'default' | 'success' | 'error' }> = {
  active: { label: '在库', type: 'success' },
  destroyed: { label: '已销毁', type: 'error' },
  transferred: { label: '已移交', type: 'default' },
}

export const ARCHIVE_FORMAT_LABELS: Record<string, string> = {
  pdf: 'PDF',
  word: 'Word',
  image: '图片',
  original: '原件',
}

export const ARCHIVE_FILE_TYPE_LABELS: Record<string, string> = {
  signed_contract: '签署合同',
  attachment: '附件',
  certificate: '签署证书',
  report: '报告',
}

export function listArchives(params?: { page?: number; page_size?: number; status?: string; keyword?: string; contract_id?: string; year?: number; fond_code?: string }) {
  return request.get<unknown, PageResult<ContractArchive>>('/contract-archives', { params })
}

export function getArchiveStats() {
  return request.get<unknown, ArchiveStats>('/contract-archives/stats')
}

export function destroyArchive(id: string, reason: string) {
  return request.post<unknown, ContractArchive>(`/contract-archives/${id}/destroy`, { reason })
}
