import request from './request'
import type { PageResult } from './purchase'
export interface Customer {
  id: string
  code: string
  name: string
  contact_name?: string
  contact_phone?: string
  address?: string
  category?: string
  status?: string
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
  carrier?: string
  tracking_no?: string
  status: string
  tracks?: ShipmentTrack[]
  created_at: string
}

export const SHIPMENT_STATUS: Record<string, string> = {
  created: '已创建',
  shipped: '已发货',
  in_transit: '运输中',
  delivered: '已签收',
  closed: '已关闭',
  exception: '异常',
}

export const SHIPMENT_TRACK_DESC: Record<string, string> = {
  created: '发货单已创建，待揽收',
  shipped: '承运商已揽收',
  in_transit: '货物运输途中',
  delivered: '客户已签收',
  closed: '物流已关闭',
  exception: '运输异常，待处理',
}

export const SHIPMENT_ACTION_LABELS: Record<string, string> = {
  shipped: '标记为已发货',
  in_transit: '标记为运输中',
  exception: '标记异常',
  closed: '关闭发货单',
}

export function listCustomers() {
  return request.get<unknown, { data: Customer[] }>('/logistics/customers')
}

export function getCustomer(id: string) {
  return request.get<unknown, { data: Customer }>(`/logistics/customers/${id}`)
}

export function createCustomer(data: Partial<Customer>) {
  return request.post<unknown, { data: Customer }>('/logistics/customers', data)
}

export function updateCustomer(id: string, data: Partial<Customer>) {
  return request.put<unknown, { data: Customer }>(`/logistics/customers/${id}`, data)
}

export function deleteCustomer(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/logistics/customers/${id}`)
}

export function listSalesOrders(params?: { page?: number; page_size?: number; project_id?: string; batch_id?: string; correlation_id?: string; status?: string }) {
  return request.get<unknown, { data: PageResult<SalesOrder> }>('/logistics/sales-orders', { params })
}

export function createSalesOrder(data: {
  customer_id: string
  items: { product_id: string; quantity: number; unit_price: number }[]
  project_id?: string
  batch_id?: string
  correlation_id?: string
}) {
  return request.post<unknown, { data: SalesOrder }>('/logistics/sales-orders', data)
}

export function getSalesOrder(id: string) {
  return request.get<unknown, { data: SalesOrder }>(`/logistics/sales-orders/${id}`)
}

export function salesOrderAction(id: string, action: string) {
  return request.post<unknown, { data: SalesOrder }>(`/logistics/sales-orders/${id}/${action}`)
}

export function updateSalesOrder(id: string, data: { remark?: string; items?: { product_id: string; quantity: number; unit_price: number }[] }) {
  return request.put<unknown, { data: SalesOrder }>(`/logistics/sales-orders/${id}`, data)
}

export function deleteSalesOrder(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/logistics/sales-orders/${id}`)
}

export function listShipments(params?: { page?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, { data: PageResult<Shipment> }>('/logistics/shipments', { params })
}

export function getShipment(id: string) {
  return request.get<unknown, { data: Shipment }>(`/logistics/shipments/${id}`)
}

export function createShipment(data: {
  sales_order_id?: string
  carrier?: string
  tracking_no?: string
}) {
  return request.post<unknown, { data: Shipment }>('/logistics/shipments', data)
}

export function shipmentAction(id: string, action: string) {
  return request.post<unknown, { data: Shipment }>(`/logistics/shipments/${id}/${action}`)
}

export function confirmDelivery(id: string, signer_name: string) {
  return request.post<unknown, { data: unknown }>(`/logistics/shipments/${id}/confirm`, { signer_name })
}

export function updateShipment(id: string, data: { carrier?: string; tracking_no?: string }) {
  return request.put<unknown, { data: Shipment }>(`/logistics/shipments/${id}`, data)
}

export function deleteShipment(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/logistics/shipments/${id}`)
}

export function reviseShipment(id: string, reason?: string) {
  return request.post<unknown, { data: Shipment }>(`/logistics/shipments/${id}/revise`, { reason })
}

export async function previewShipmentReport(id: string): Promise<string> {
  const { fetchDemoAwarePreview } = await import('./demo/preview')
  return fetchDemoAwarePreview(`/logistics/shipments/${id}/preview-report`, async () => {
    const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
    const token = localStorage.getItem('access_token')
    const res = await fetch(`${base}/logistics/shipments/${id}/preview-report`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) throw new Error('预览失败')
    return res.text()
  })
}

export function generateShipmentReport(id: string) {
  return request.post<unknown, { data: { report_url: string; file_id: string; pdf_file_id?: string } }>(
    `/logistics/shipments/${id}/generate-report`,
  )
}
