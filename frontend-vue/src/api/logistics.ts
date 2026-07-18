import request from './request'
import type { PageResult } from './purchase'
export interface Customer {
  id: string
  code: string
  name: string
  contact_name?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  created_at?: string
  updated_at?: string
  [key: string]: unknown
}

export interface SalesOrderItem {
  id: string
  product_id: string
  product?: { id: string; code: string; name: string }
  quantity: number
  unit_price: number
  amount: number
}

export interface SalesOrder {
  id: string
  order_no: string
  customer_id: string
  customer?: Customer
  correlation_id: string
  project_id?: string
  batch_id?: string
  total_amount: number
  status: string
  remark?: string
  items?: SalesOrderItem[]
  created_at: string
  [key: string]: unknown
}

export const SALES_ORDER_STATUS: Record<string, string> = {
  draft: '草稿',
  confirmed: '已确认',
  shipped: '已发货',
  closed: '已关闭',
  cancelled: '已取消',
}

export const SALES_ORDER_ACTION_LABELS: Record<string, string> = {
  confirm: '确认订单',
  ship: '标记已发货',
  close: '关闭订单',
  cancel: '取消订单',
}

export interface ShipmentTrack {
  status: string
  location?: string
  description?: string
  tracked_at: string
}

export interface Shipment {
  id: string
  shipment_no: string
  sales_order_id?: string
  sales_order?: SalesOrder
  correlation_id: string
  project_id?: string
  project_name?: string
  batch_id?: string
  carrier?: string
  tracking_no?: string
  status: string
  shipping_date?: string
  estimated_arrival?: string
  actual_arrival?: string
  delivery_proof_url?: string
  tracks?: ShipmentTrack[]
  receipts?: DeliveryReceipt[]
  created_by?: string
  created_at: string
  updated_at?: string
  [key: string]: unknown
}

export interface DeliveryReceipt {
  id: string
  receipt_no: string
  shipment_id: string
  shipment?: Pick<Shipment, 'id' | 'shipment_no' | 'sales_order'> & { sales_order?: { customer?: Customer } }
  customer?: Customer
  status: string
  signer_name: string
  signer_phone?: string
  signer_role?: string
  sign_method?: string
  signed_at?: string
  received_quantity?: number
  exception_quantity?: number
  package_count?: number
  cargo_condition?: string
  sign_location?: string
  proof_url?: string
  attachment_url?: string
  exception_reason?: string
  remark?: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
  created_at?: string
  updated_at?: string
  [key: string]: unknown
}

export const DELIVERY_RECEIPT_STATUS: Record<string, string> = {
  pending: '待签收',
  signed: '已签收',
  exception: '异常签收',
  voided: '已作废',
}

export const DELIVERY_SIGN_METHOD: Record<string, string> = {
  manual: '手工签收',
  seal: '盖章签收',
  electronic: '电子签收',
  agent: '代签收',
}

export const CARGO_CONDITION: Record<string, string> = {
  intact: '完好',
  damaged: '破损',
  missing: '短少',
  wet: '受潮',
  other: '其他',
}

export const SHIPMENT_STATUS: Record<string, string> = {
  created: '已创建',
  picking: '拣货中',
  shipped: '已发货',
  in_transit: '运输中',
  delivered: '已送达',
  received: '已签收',
  closed: '已关闭',
  exception: '异常',
  cancelled: '已取消',
}

export const SHIPMENT_TRACK_DESC: Record<string, string> = {
  created: '发货单已创建，待揽收',
  picking: '仓库拣货中',
  shipped: '承运商已揽收',
  in_transit: '货物运输途中',
  delivered: '货物已送达',
  received: '客户已签收',
  closed: '物流已关闭',
  exception: '运输异常，待处理',
  cancelled: '发货已取消',
}

export const SHIPMENT_ACTION_LABELS: Record<string, string> = {
  pick: '开始拣货',
  shipped: '标记为已发货',
  track: '标记运输中',
  in_transit: '标记为运输中',
  deliver: '确认送达',
  delivered: '确认送达',
  receive: '确认签收',
  received: '确认签收',
  exception: '标记异常',
  close: '关闭发货单',
  closed: '关闭发货单',
  cancel: '取消发货',
}

export const SHIPMENT_STATUS_TYPE: Record<string, 'default' | 'info' | 'success' | 'warning' | 'error'> = {
  created: 'default',
  picking: 'warning',
  shipped: 'info',
  in_transit: 'info',
  delivered: 'success',
  received: 'success',
  closed: 'default',
  exception: 'error',
  cancelled: 'error',
}

export function listCustomers(params?: { page?: number; page_size?: number; keyword?: string; search?: string }) {
  return request.get<unknown, PageResult<Customer>>('/logistics/customers', { params })
    .then(pageData => {
      return { items: pageData?.items ?? pageData?.list ?? [], total: pageData?.total ?? 0 }
    })
}

export function getCustomer(id: string) {
  return request.get<unknown, Customer>(`/logistics/customers/${id}`)
}

export function createCustomer(data: Partial<Customer>) {
  return request.post<unknown, Customer>('/logistics/customers', data)
}

export function updateCustomer(id: string, data: Partial<Customer>) {
  return request.put<unknown, Customer>(`/logistics/customers/${id}`, data)
}

export function deleteCustomer(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/logistics/customers/${id}`)
}

export function listSalesOrders(params?: { page?: number; page_size?: number; project_id?: string; batch_id?: string; correlation_id?: string; status?: string }) {
  return request.get<unknown, PageResult<SalesOrder>>('/logistics/sales-orders', { params })
}

export function createSalesOrder(data: {
  customer_id: string
  items: { product_id: string; quantity: number; unit_price: number }[]
  project_id?: string
  batch_id?: string
  correlation_id?: string
}) {
  return request.post<unknown, SalesOrder>('/logistics/sales-orders', data)
}

export function getSalesOrder(id: string) {
  return request.get<unknown, SalesOrder>(`/logistics/sales-orders/${id}`)
}

export function salesOrderAction(id: string, action: string) {
  return request.post<unknown, SalesOrder>(`/logistics/sales-orders/${id}/${action}`)
}

export function updateSalesOrder(id: string, data: { remark?: string; items?: { product_id: string; quantity: number; unit_price: number }[] }) {
  return request.put<unknown, SalesOrder>(`/logistics/sales-orders/${id}`, data)
}

export function deleteSalesOrder(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/logistics/sales-orders/${id}`)
}

export function listShipments(params?: { page?: number; page_size?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, PageResult<Shipment>>('/logistics/shipments', { params })
}

export function getShipment(id: string) {
  return request.get<unknown, Shipment>(`/logistics/shipments/${id}`)
}

export function createShipment(data: {
  sales_order_id?: string
  product_model?: string
  carrier?: string
  tracking_no?: string
  quantity?: number
  address?: string
  remark?: string
  [key: string]: unknown
}) {
  return request.post<unknown, Shipment>('/logistics/shipments', data)
}

export function shipmentAction(id: string, action: string) {
  return request.post<unknown, Shipment>(`/logistics/shipments/${id}/${action}`)
}

export function confirmDelivery(id: string, signer_name: string) {
  return request.post<unknown, unknown>(`/logistics/shipments/${id}/confirm`, { signer_name })
}

export function updateShipment(id: string, data: { carrier?: string; tracking_no?: string }) {
  return request.put<unknown, Shipment>(`/logistics/shipments/${id}`, data)
}

export function deleteShipment(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/logistics/shipments/${id}`)
}

export function reviseShipment(id: string, reason?: string) {
  return request.post<unknown, Shipment>(`/logistics/shipments/${id}/revise`, { reason })
}

export async function previewShipmentReport(id: string): Promise<string> {
  const { fetchPreview } = await import('./preview')
  return fetchPreview(`/logistics/shipments/${id}/preview-report`)
}

export function generateShipmentReport(id: string) {
  return request.post<unknown, { report_url: string; file_id: string; pdf_file_id?: string }>(
    `/logistics/shipments/${id}/generate-report`,
  )
}

// ===== 签收回单（Delivery Receipt） =====

export interface DeliveryReceiptListParams {
  page?: number
  page_size?: number
  search?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  shipment_id?: string
  status?: string
}

export function listDeliveryReceipts(params?: DeliveryReceiptListParams) {
  return request.get<unknown, PageResult<DeliveryReceipt>>('/logistics/receipts', { params })
    .then(pageData => {
      return { items: pageData?.list ?? pageData?.items ?? [], total: pageData?.total ?? 0 }
    })
}

export function getDeliveryReceipt(id: string) {
  return request.get<unknown, DeliveryReceipt>(`/logistics/receipts/${id}`)
}

export function voidDeliveryReceipt(id: string, reason: string) {
  return request.post<unknown, DeliveryReceipt>(`/logistics/receipts/${id}/void`, { reason })
}
