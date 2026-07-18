import request from './request'
import type { PageResult } from './purchase'
import type { Material } from './purchase'

export interface Warehouse {
  id: string
  code: string
  name: string
  type: string
}

export interface InventoryRow {
  id: string
  material_id: string
  material?: Material
  warehouse_id: string
  warehouse?: Warehouse
  lot_no: string
  quantity: number
  reserved_qty: number
  [key: string]: unknown
}

export interface InventoryTransaction {
  id: string
  transaction_no: string
  material?: Material
  warehouse?: Warehouse
  lot_no: string
  transaction_type: string
  quantity: number
  before_qty: number
  after_qty: number
  created_at: string
  [key: string]: unknown
}

export function listWarehouses() {
  return request.get<unknown, Warehouse[]>('/warehouse/warehouses')
}

export function listInventory(params?: { page?: number; page_size?: number; search?: string }) {
  return request.get<unknown, PageResult<InventoryRow>>('/warehouse/inventory', { params })
}

export function listTransactions(params?: { page?: number; page_size?: number; [key: string]: unknown }) {
  return request.get<unknown, PageResult<InventoryTransaction>>('/warehouse/transactions', { params })
}

export function receipt(data: {
  material_id: string
  warehouse_id: string
  quantity: number
  lot_no?: string
  reference_no?: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
}) {
  return request.post('/warehouse/receipt', data)
}

export function issue(data: {
  material_id: string
  warehouse_id: string
  quantity: number
  lot_no?: string
  reference_no?: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
}) {
  return request.post('/warehouse/issue', data)
}

export interface OutboundOrder {
  id: string
  doc_no: string
  project_id?: string
  batch_id?: string
  correlation_id: string
  material_id: string
  material?: Material
  material_name?: string
  material_spec?: string
  warehouse_id: string
  warehouse?: Warehouse
  quantity: number
  lot_no: string
  status: string
  remark?: string
  shipment_id?: string
  created_at: string
  updated_at?: string
  [key: string]: unknown
}

export const OUTBOUND_STATUS: Record<string, string> = {
  draft: '草稿',
  confirmed: '已确认',
  shipped: '已发货',
}

export function listOutboundOrders(params?: {
  page?: number
  page_size?: number
  project_id?: string
  batch_id?: string
}) {
  return request.get<unknown, PageResult<OutboundOrder>>('/warehouse/outbound', { params })
}

export function getOutboundOrder(id: string) {
  return request.get<unknown, OutboundOrder>(`/warehouse/outbound/${id}`)
}

export function createOutboundOrder(data: {
  material_id: string
  warehouse_id: string
  quantity: number
  lot_no?: string
  material_name?: string
  correlation_id?: string
  project_id?: string
  batch_id?: string
  remark?: string
}) {
  return request.post<unknown, OutboundOrder>('/warehouse/outbound', data)
}

export function updateOutboundOrder(id: string, data: Partial<Pick<OutboundOrder, 'quantity' | 'lot_no' | 'remark'>>) {
  return request.put<unknown, OutboundOrder>(`/warehouse/outbound/${id}`, data)
}

export function deleteOutboundOrder(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/warehouse/outbound/${id}`)
}

export function confirmOutboundOrder(id: string) {
  return request.post<unknown, OutboundOrder>(`/warehouse/outbound/${id}/confirm`)
}

export function reviseOutboundOrder(id: string, reason?: string) {
  return request.post<unknown, OutboundOrder>(`/warehouse/outbound/${id}/revise`, { reason })
}
