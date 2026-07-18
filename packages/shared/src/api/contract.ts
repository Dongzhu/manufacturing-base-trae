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
  { key: '', label: '全部' },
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
  return request.get<unknown, { data: PageResult<Contract> }>('/contracts', { params })
}

export function getContractSummary(params?: {
  view?: string
  status?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
}) {
  return request.get<unknown, { data: ContractSummary }>('/contracts/summary', { params })
}

export function getContract(id: string) {
  return request.get<unknown, { data: Contract }>(`/contracts/${id}`)
}

export function createContract(data: Partial<Contract> & { title: string; contract_type: string; correlation_id: string }) {
  return request.post<unknown, { data: Contract }>('/contracts', data)
}

export function updateContract(id: string, data: Partial<Contract>) {
  return request.put<unknown, { data: Contract }>(`/contracts/${id}`, data)
}

export function deleteContract(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/contracts/${id}`)
}

export function contractAction(id: string, action: 'submit' | 'sign' | 'execute' | 'complete' | 'terminate') {
  return request.post<unknown, { data: Contract }>(`/contracts/${id}/${action}`)
}
