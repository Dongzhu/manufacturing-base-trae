import request from './request'
import type { PageResult } from './purchase'

export interface Product {
  id: string
  code: string
  name: string
  spec?: string
  unit: string
  category?: string
}

export interface BOM {
  id: string
  product_id: string
  version: string
  is_active: boolean
  items?: { material_id: string; material?: { name: string; code: string }; quantity: number }[]
}

export interface ProductionOrder {
  id: string
  order_no: string
  product_id: string
  product?: Product
  bom_id?: string
  correlation_id: string
  status: string
  planned_qty: number
  actual_qty: number
  remark?: string
  work_reports?: { qty: number; reported_at: string; remark?: string }[]
  created_at: string
}

export const PRODUCTION_STATUS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  planned: { label: '计划中', type: 'default' },
  released: { label: '已下达', type: 'info' },
  in_progress: { label: '生产中', type: 'info' },
  paused: { label: '已暂停', type: 'warning' },
  quality_check: { label: '待质检', type: 'warning' },
  completed: { label: '已完工', type: 'success' },
  closed: { label: '已关闭', type: 'default' },
  cancelled: { label: '已取消', type: 'error' },
}

export function listProducts(params?: { page?: number; page_size?: number; search?: string }) {
  return request.get<unknown, { data: PageResult<Product> }>('/production/products', { params })
}

export function listBOMs(productId: string) {
  return request.get<unknown, { data: BOM[] }>(`/production/products/${productId}/boms`)
}

export function getBOM(id: string) {
  return request.get<unknown, { data: BOM }>(`/production/boms/${id}`)
}

export function createBOM(data: {
  product_id: string
  version?: string
  remark?: string
  is_active?: boolean
  items: Array<{ material_id: string; quantity: number; unit?: string }>
}) {
  return request.post<unknown, { data: BOM }>('/production/boms', data)
}

export function updateBOM(id: string, data: {
  product_id: string
  version?: string
  remark?: string
  is_active?: boolean
  items: Array<{ material_id: string; quantity: number; unit?: string }>
}) {
  return request.put<unknown, { data: BOM }>(`/production/boms/${id}`, data)
}

export function activateBOM(id: string) {
  return request.post<unknown, { data: BOM }>(`/production/boms/${id}/activate`)
}

export function listProductionOrders(params?: { page?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string }) {
  return request.get<unknown, { data: PageResult<ProductionOrder> }>('/production/orders', { params })
}

export function getProductionOrder(id: string) {
  return request.get<unknown, { data: ProductionOrder }>(`/production/orders/${id}`)
}

export function createProductionOrder(data: {
  product_id: string
  bom_id?: string
  project_id?: string
  batch_id?: string
  planned_qty: number
  remark?: string
}) {
  return request.post<unknown, { data: ProductionOrder }>('/production/orders', data)
}

export function productionAction(id: string, action: string) {
  return request.post<unknown, { data: ProductionOrder }>(`/production/orders/${id}/${action}`)
}

export function reportWork(id: string, data: { qty: number; operation_seq?: number; remark?: string }) {
  return request.post<unknown, { data: unknown }>(`/production/orders/${id}/report`, data)
}

export function updateProductionOrder(id: string, data: { remark?: string; planned_qty?: number }) {
  return request.put<unknown, { data: ProductionOrder }>(`/production/orders/${id}`, data)
}

export function deleteProductionOrder(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/production/orders/${id}`)
}

export function reviseProductionOrder(id: string, reason?: string) {
  return request.post<unknown, { data: ProductionOrder }>(`/production/orders/${id}/revise`, { reason })
}

export function deleteBOM(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/production/boms/${id}`)
}
