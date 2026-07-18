import request from './request'
import type { PageResult } from './purchase'

export interface Invoice {
  id: string
  invoice_no: string
  invoice_type: string
  reference_type: string
  reference_id: string
  correlation_id?: string
  customer?: { name: string }
  total_amount: number
  tax_amount: number
  status: string
  issue_date?: string
  due_date?: string
  created_at: string
}

export interface Payment {
  id: string
  payment_no: string
  invoice_id: string
  amount: number
  payment_method: string
  paid_at: string
}

export const INVOICE_STATUS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' }> = {
  draft: { label: '草稿', type: 'default' },
  sent: { label: '已发送', type: 'info' },
  paid: { label: '已付款', type: 'success' },
  overdue: { label: '逾期', type: 'warning' },
}

export function listInvoices(params?: { page?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, { data: PageResult<Invoice> }>('/finance/invoices', { params })
}

export function getInvoice(id: string) {
  return request.get<unknown, { data: Invoice }>(`/finance/invoices/${id}`)
}

export function sendInvoice(id: string) {
  return request.post<unknown, { data: Invoice }>(`/finance/invoices/${id}/send`)
}

export function recordPayment(id: string, data: { amount: number; payment_method?: string; remark?: string }) {
  return request.post<unknown, { data: Payment }>(`/finance/invoices/${id}/pay`, data)
}

export function createInvoice(data: {
  customer_id?: string
  total_amount?: number
  correlation_id?: string
  project_id?: string
  batch_id?: string
}) {
  return request.post<unknown, { data: Invoice }>('/finance/invoices', data)
}

export function updateInvoice(id: string, data: { total_amount?: number; remark?: string }) {
  return request.put<unknown, { data: Invoice }>(`/finance/invoices/${id}`, data)
}

export function deleteInvoice(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/finance/invoices/${id}`)
}

export function listPayments(params?: { page?: number }) {
  return request.get<unknown, { data: PageResult<Payment> }>('/finance/payments', { params })
}
