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
  [key: string]: unknown
}

export interface Payment {
  id: string
  payment_no: string
  invoice_id: string
  invoice?: { invoice_no?: string; correlation_id?: string }
  amount: number
  payment_method: string
  paid_at: string
  [key: string]: unknown
}

export const INVOICE_STATUS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' }> = {
  draft: { label: '草稿', type: 'default' },
  sent: { label: '已发送', type: 'info' },
  paid: { label: '已付款', type: 'success' },
  overdue: { label: '逾期', type: 'warning' },
}

export function listInvoices(params?: { page?: number; page_size?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string; keyword?: string }) {
  return request.get<unknown, PageResult<Invoice>>('/finance/invoices', { params })
}

export function getInvoice(id: string) {
  return request.get<unknown, Invoice>(`/finance/invoices/${id}`)
}

export function sendInvoice(id: string) {
  return request.post<unknown, Invoice>(`/finance/invoices/${id}/send`)
}

export function recordPayment(id: string, data: { amount: number; payment_method?: string; remark?: string }) {
  return request.post<unknown, Payment>(`/finance/invoices/${id}/pay`, data)
}

export function createInvoice(data: {
  customer_id?: string
  total_amount?: number
  correlation_id?: string
  project_id?: string
  batch_id?: string
}) {
  return request.post<unknown, Invoice>('/finance/invoices', data)
}

export function updateInvoice(id: string, data: { total_amount?: number; remark?: string }) {
  return request.put<unknown, Invoice>(`/finance/invoices/${id}`, data)
}

export function deleteInvoice(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/invoices/${id}`)
}

export function listPayments(params?: { page?: number; page_size?: number; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, PageResult<Payment>>('/finance/payments', { params })
}

// ===== 收付款单（Cash Receipt） =====

export type CashReceiptDirection = 'payable' | 'receivable'
export type CashReceiptFundType = 'imprest' | 'guarantee' | 'goods'
export type CashReceiptStatus = 'draft' | 'submitted' | 'approved' | 'rejected' | 'posted' | 'reconciled' | 'cancelled' | 'void'

export interface CashReceipt {
  id: string
  receipt_no: string
  direction: CashReceiptDirection
  fund_type: CashReceiptFundType
  amount: number
  payment_method?: string
  receipt_date?: string
  status: CashReceiptStatus
  counterparty_name?: string
  remark?: string
  created_at?: string
  updated_at?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  [key: string]: unknown
}

export interface CashReceiptStats {
  total_amount: number
  pending_amount: number
  count: number
  amount?: number
  fund_type?: CashReceiptFundType
  by_fund_type: Array<{ fund_type: CashReceiptFundType; amount: number; count: number }>
  [key: string]: unknown
}

export const CASH_RECEIPT_FUND_LABELS: Record<CashReceiptFundType, string> = {
  imprest: '备付金',
  guarantee: '保证金',
  goods: '货款',
}

export const CASH_RECEIPT_STATUS_LABELS: Record<CashReceiptStatus, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  draft: { label: '草稿', type: 'default' },
  submitted: { label: '待审核', type: 'warning' },
  approved: { label: '已审核', type: 'info' },
  rejected: { label: '已退回', type: 'error' },
  posted: { label: '已记账', type: 'success' },
  reconciled: { label: '已核销', type: 'success' },
  cancelled: { label: '已作废', type: 'default' },
  void: { label: '已撤销', type: 'error' },
}

export function listCashReceipts(params?: {
  page?: number
  page_size?: number
  direction?: CashReceiptDirection
  fund_type?: CashReceiptFundType
  status?: CashReceiptStatus | string
  keyword?: string
  project_id?: string
  batch_id?: string
}) {
  return request.get<unknown, PageResult<CashReceipt>>('/finance/cash-receipts', { params })
}

export function getCashReceipt(id: string) {
  return request.get<unknown, CashReceipt>(`/finance/cash-receipts/${id}`)
}

export function createCashReceipt(data: Partial<CashReceipt>) {
  return request.post<unknown, CashReceipt>('/finance/cash-receipts', data)
}

export function updateCashReceipt(id: string, data: Partial<CashReceipt>) {
  return request.put<unknown, CashReceipt>(`/finance/cash-receipts/${id}`, data)
}

export function deleteCashReceipt(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/cash-receipts/${id}`)
}

export function getCashReceiptStats(direction?: CashReceiptDirection, params?: Record<string, unknown>) {
  const queryParams: Record<string, unknown> = {}
  if (direction) queryParams.direction = direction
  if (params) Object.assign(queryParams, params)
  return request.get<unknown, CashReceiptStats[]>('/finance/cash-receipts/stats/summary', { params: Object.keys(queryParams).length ? queryParams : undefined })
}

export function submitCashReceipt(id: string) {
  return request.post<unknown, CashReceipt>(`/finance/cash-receipts/${id}/submit`)
}

export function approveCashReceipt(id: string) {
  return request.post<unknown, CashReceipt>(`/finance/cash-receipts/${id}/approve`)
}

export function rejectCashReceipt(id: string) {
  return request.post<unknown, CashReceipt>(`/finance/cash-receipts/${id}/reject`)
}

export function postCashReceipt(id: string) {
  return request.post<unknown, CashReceipt>(`/finance/cash-receipts/${id}/post`)
}

export function cancelCashReceipt(id: string) {
  return request.post<unknown, CashReceipt>(`/finance/cash-receipts/${id}/void`)
}

// ===== 关税缴纳（Customs Payment） =====

export interface CustomsPayment {
  id: string
  declaration_no: string
  payment_date?: string
  amount: number
  status: string
  remark?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
}

export interface CustomsPaymentStats {
  total_count: number
  pending_count: number
  paid_count: number
  total_amount: number
  pending_amount: number
}

export function listCustomsPayments(params?: { page?: number; page_size?: number; keyword?: string; status?: string; project_id?: string; batch_id?: string }) {
  return request.get<unknown, PageResult<CustomsPayment>>('/finance/customs-payments', { params })
}

export function getCustomsPayment(id: string) {
  return request.get<unknown, CustomsPayment>(`/finance/customs-payments/${id}`)
}

export function createCustomsPayment(data: Partial<CustomsPayment>) {
  return request.post<unknown, CustomsPayment>('/finance/customs-payments', data)
}

export function updateCustomsPayment(id: string, data: Partial<CustomsPayment>) {
  return request.put<unknown, CustomsPayment>(`/finance/customs-payments/${id}`, data)
}

export function deleteCustomsPayment(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/customs-payments/${id}`)
}

export function certifyCustomsPayment(id: string) {
  return request.post<unknown, CustomsPayment>(`/finance/customs-payments/${id}/certify`)
}

export function revokeCustomsPayment(id: string) {
  return request.post<unknown, CustomsPayment>(`/finance/customs-payments/${id}/revoke`)
}

// TODO: 后端暂无 /pay 接口，暂时复用 certify 完成缴税确认
export function payCustomsPayment(id: string) {
  return request.post<unknown, CustomsPayment>(`/finance/customs-payments/${id}/certify`)
}

export function getCustomsPaymentStats() {
  return request.get<unknown, CustomsPaymentStats>('/finance/customs-payments/stats')
}

// ===== 货品结算（Goods Settlement） =====

export interface GoodsSettlement {
  id: string
  settlement_no: string
  goods_name: string
  amount: number
  status: string
  settlement_date?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  remark?: string
}

export function listGoodsSettlements(params?: { page?: number; page_size?: number; keyword?: string; status?: string; project_id?: string; batch_id?: string }) {
  return request.get<unknown, PageResult<GoodsSettlement>>('/finance/goods-settlements', { params })
}

export function getGoodsSettlement(id: string) {
  return request.get<unknown, GoodsSettlement>(`/finance/goods-settlements/${id}`)
}

export function createGoodsSettlement(data: Partial<GoodsSettlement>) {
  return request.post<unknown, GoodsSettlement>('/finance/goods-settlements', data)
}

export function updateGoodsSettlement(id: string, data: Partial<GoodsSettlement>) {
  return request.put<unknown, GoodsSettlement>(`/finance/goods-settlements/${id}`, data)
}

export function deleteGoodsSettlement(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/goods-settlements/${id}`)
}

export function settleGoodsSettlement(id: string) {
  return request.post<unknown, GoodsSettlement>(`/finance/goods-settlements/${id}/settle`)
}

// ===== 项目结算（Project Settlement） =====

export interface ProjectSettlement {
  id: string
  project_name: string
  amount: number
  status: string
  settlement_date?: string
  project_id?: string
  correlation_id?: string
  remark?: string
}

export function listProjectSettlements(params?: { page?: number; page_size?: number; keyword?: string; status?: string; project_id?: string }) {
  return request.get<unknown, PageResult<ProjectSettlement>>('/finance/project-settlements', { params })
}

export function getProjectSettlement(id: string) {
  return request.get<unknown, ProjectSettlement>(`/finance/project-settlements/${id}`)
}

export function createProjectSettlement(data: Partial<ProjectSettlement>) {
  return request.post<unknown, ProjectSettlement>('/finance/project-settlements', data)
}

export function updateProjectSettlement(id: string, data: Partial<ProjectSettlement>) {
  return request.put<unknown, ProjectSettlement>(`/finance/project-settlements/${id}`, data)
}

export function deleteProjectSettlement(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/project-settlements/${id}`)
}

export function settleProjectSettlement(id: string) {
  return request.post<unknown, ProjectSettlement>(`/finance/project-settlements/${id}/settle`)
}

// ===== 采购发票（Purchase Invoice） =====

export interface PurchaseInvoice {
  id: string
  invoice_no: string
  supplier_name: string
  amount: number
  tax_amount: number
  status: string
  invoice_date?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
}

export function listPurchaseInvoices(params?: { page?: number; page_size?: number; keyword?: string; status?: string; project_id?: string; batch_id?: string }) {
  return request.get<unknown, PageResult<PurchaseInvoice>>('/finance/purchase-invoices', { params })
}

export function getPurchaseInvoice(id: string) {
  return request.get<unknown, PurchaseInvoice>(`/finance/purchase-invoices/${id}`)
}

export function createPurchaseInvoice(data: Partial<PurchaseInvoice>) {
  return request.post<unknown, PurchaseInvoice>('/finance/purchase-invoices', data)
}

export function updatePurchaseInvoice(id: string, data: Partial<PurchaseInvoice>) {
  return request.put<unknown, PurchaseInvoice>(`/finance/purchase-invoices/${id}`, data)
}

export function deletePurchaseInvoice(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/finance/purchase-invoices/${id}`)
}

export function certifyPurchaseInvoice(id: string) {
  return request.post<unknown, PurchaseInvoice>(`/finance/invoices/${id}/certify`)
}

export function revokeCertPurchaseInvoice(id: string) {
  return request.post<unknown, PurchaseInvoice>(`/finance/invoices/${id}/revoke-cert`)
}

// ===== 发票设计（Invoice Design）=====

export interface InvoiceDesign {
  id: string
  name: string
  template_type: string
  status: string
  updated_at: string
  design_data?: string
  remark?: string
}

export function listInvoiceDesigns(params?: { page?: number; page_size?: number }) {
  return request.get<unknown, PageResult<InvoiceDesign>>('/invoice-designs', { params })
}

export function getInvoiceDesign(id: string) {
  return request.get<unknown, InvoiceDesign>(`/invoice-designs/${id}`)
}

export function createInvoiceDesign(data: Partial<InvoiceDesign>) {
  return request.post<unknown, InvoiceDesign>('/invoice-designs', data)
}

export function updateInvoiceDesign(id: string, data: Partial<InvoiceDesign>) {
  return request.put<unknown, InvoiceDesign>(`/invoice-designs/${id}`, data)
}

export function deleteInvoiceDesign(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/invoice-designs/${id}`)
}

export function approveInvoiceDesign(id: string) {
  return request.post<unknown, InvoiceDesign>(`/invoice-designs/${id}/approve`)
}

export function archiveInvoiceDesign(id: string) {
  return request.post<unknown, InvoiceDesign>(`/invoice-designs/${id}/archive`)
}

// ===== 现场交付仪表盘 =====

export interface FieldDashboardStats {
  installation_count: number
  acceptance_count: number
  delivery_count: number
  asset_count: number
  in_progress: number
  completed: number
  pending: number
  stage_progress: Array<{ name: string; value: number; status: string }>
  recent_deliveries: Array<{ id: string; type: string; title: string; project: string; time: string; status: string }>
  todo_tasks: Array<{ id: string; title: string; type: string; priority: string; deadline: string }>
}

export function getFieldDashboardStats(params?: Record<string, unknown>) {
  return request.get<unknown, FieldDashboardStats>('/field/dashboard', { params })
}
