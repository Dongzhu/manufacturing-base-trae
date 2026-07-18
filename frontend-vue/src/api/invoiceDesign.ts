import request from './request'
import type { PageResult } from './purchase'

// ===== 类型定义 =====

/** 发票模板类型（依据数电票规范） */
export type InvoiceTemplateType = 'china_vat_normal' | 'china_vat_special' | 'foreign'

/** 发票设计状态 */
export type InvoiceDesignStatus = 'draft' | 'approved' | 'archived'

export interface InvoiceTemplate {
  id: string
  template_code: string
  template_name: string
  template_type: InvoiceTemplateType
  country_code?: string
  template_schema: string
  layout_config?: string
  is_active: boolean
  is_default: boolean
  version: number
  created_by?: string
  created_at: string
  updated_at: string
  remark?: string
}

export interface InvoiceDesign {
  id: string
  design_no: string
  template_id: string
  template?: InvoiceTemplate
  invoice_id?: string
  invoice?: { id: string; invoice_no: string }
  design_data: string
  design_status: InvoiceDesignStatus
  version: number
  created_by?: string
  created_at: string
  updated_at: string
  approved_by?: string
  approved_at?: string
}

export interface InvoiceComplianceCheck {
  id: string
  invoice_id: string
  check_type: string
  check_result: 'pass' | 'fail' | 'warning'
  check_details?: string
  checked_at: string
  checked_by?: string
}

// ===== 常量 =====

export const INVOICE_TEMPLATE_TYPES: Record<InvoiceTemplateType, string> = {
  china_vat_normal: '数电普票',
  china_vat_special: '数电专票',
  foreign: '外国发票',
}

export const INVOICE_DESIGN_STATUS: Record<InvoiceDesignStatus, { label: string; type: 'default' | 'info' | 'success' }> = {
  draft: { label: '草稿', type: 'default' },
  approved: { label: '已审批', type: 'info' },
  archived: { label: '已归档', type: 'success' },
}

// ===== 发票模板 API =====

export function listInvoiceTemplates(params?: {
  page?: number
  page_size?: number
  search?: string
  status?: string
}) {
  return request.get<unknown, PageResult<InvoiceTemplate>>('/invoice-templates', { params })
}

export function getInvoiceTemplate(id: string) {
  return request.get<unknown, InvoiceTemplate>(`/invoice-templates/${id}`)
}

export function createInvoiceTemplate(data: {
  template_code: string
  template_name: string
  template_type: InvoiceTemplateType
  country_code?: string
  template_schema: string
  layout_config?: string
  is_default?: boolean
  remark?: string
}) {
  return request.post<unknown, InvoiceTemplate>('/invoice-templates', data)
}

export function updateInvoiceTemplate(id: string, data: {
  template_name?: string
  template_schema?: string
  layout_config?: string
  is_active?: boolean
  is_default?: boolean
  remark?: string
}) {
  return request.put<unknown, InvoiceTemplate>(`/invoice-templates/${id}`, data)
}

export function deleteInvoiceTemplate(id: string) {
  return request.delete<unknown, { deleted: boolean }>(`/invoice-templates/${id}`)
}

// ===== 发票设计 API =====

export function listInvoiceDesigns(params?: {
  page?: number
  page_size?: number
  search?: string
  template_id?: string
  invoice_id?: string
  design_status?: InvoiceDesignStatus
}) {
  return request.get<unknown, PageResult<InvoiceDesign>>('/invoice-designs', { params })
}

export function getInvoiceDesign(id: string) {
  return request.get<unknown, InvoiceDesign>(`/invoice-designs/${id}`)
}

export function createInvoiceDesign(data: {
  template_id: string
  invoice_id?: string
  design_data: string
}) {
  return request.post<unknown, InvoiceDesign>('/invoice-designs', data)
}

export function updateInvoiceDesign(id: string, data: { design_data: string }) {
  return request.put<unknown, InvoiceDesign>(`/invoice-designs/${id}`, data)
}

export function approveInvoiceDesign(id: string) {
  return request.post<unknown, InvoiceDesign>(`/invoice-designs/${id}/approve`)
}

export function archiveInvoiceDesign(id: string) {
  return request.post<unknown, InvoiceDesign>(`/invoice-designs/${id}/archive`)
}

export function deleteInvoiceDesign(id: string) {
  return request.delete<unknown, { deleted: boolean }>(`/invoice-designs/${id}`)
}
