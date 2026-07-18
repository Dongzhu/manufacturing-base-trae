import request from './request'
import type { PageResult } from './purchase'

export interface Product {
  id: string
  code: string
  name: string
  spec?: string
  unit: string
  category?: string
  [key: string]: unknown
}

export interface BOMItem {
  id?: string
  bom_id?: string
  material_id: string
  material?: { name: string; code: string; spec?: string; unit?: string }
  quantity: number
  unit?: string
  remark?: string
  sort_order?: number
  scrap_rate?: number
  position_no?: string
  is_key_part?: boolean
  subsystem_id?: string
  level?: number
  process_stage?: string
  sub_process?: string
  subsystem?: string
}

export interface BomTreeNode {
  id: string
  label: string
  material_id?: string
  material_name?: string
  material_code?: string
  quantity: number
  unit?: string
  children?: BomTreeNode[]
  is_leaf?: boolean
  remark?: string
  name?: string
  code?: string
  level?: number
  spec?: string
  is_key_part?: boolean
  process_stage?: string
  sub_process?: string
}

export interface BOM {
  id: string
  product_id: string
  version: string
  is_active: boolean
  remark?: string
  items?: BOMItem[]
  [key: string]: unknown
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
  [key: string]: unknown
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

export interface BOMItemInput {
  material_id: string
  material_code?: string
  material_name?: string
  quantity: number
  unit?: string
  spec?: string
  unit_price?: number
  level?: number
  position_no?: string
  is_key_part?: number | boolean
  process_stage?: string
  sub_process?: string
  sort_order?: number
  scrap_rate?: number
  make_or_buy?: string
  material_type?: string
  custom_fields?: Record<string, unknown>
  model_3d?: Record<string, unknown> | null
  remark?: string
  subsystem_id?: string
  parent_item_id?: string
}

export function listProducts(params?: { page?: number; page_size?: number; search?: string }) {
  return request.get<unknown, PageResult<Product>>('/production/products', { params })
}

export function getProduct(id: string) {
  return request.get<unknown, Product>(`/production/products/${id}`)
}

export function createProduct(data: Omit<Product, 'id'>) {
  return request.post<unknown, Product>('/production/products', data)
}

export function updateProduct(id: string, data: Partial<Omit<Product, 'id'>>) {
  return request.put<unknown, Product>(`/production/products/${id}`, data)
}

export function deleteProduct(id: string) {
  return request.delete<unknown, { deleted: boolean }>(`/production/products/${id}`)
}

export function listBOMs(productId: string, params?: Record<string, unknown>) {
  return request.get<unknown, BOM[]>(`/production/products/${productId}/boms`, { params })
}

export function getBOM(id: string) {
  return request.get<unknown, BOM>(`/production/boms/${id}`)
}

export function createBOM(data: {
  product_id: string
  version?: string
  remark?: string
  is_active?: boolean
  project_id?: string
  batch_id?: string
  correlation_id?: string
  items: BOMItemInput[]
  subsystems?: Array<{ code: string; name: string; sort_order?: number; remark?: string }>
}) {
  return request.post<unknown, BOM>('/production/boms', data)
}

export function updateBOM(id: string, data: {
  product_id: string
  version?: string
  remark?: string
  is_active?: boolean
  project_id?: string
  batch_id?: string
  correlation_id?: string
  items: BOMItemInput[]
  subsystems?: Array<{ code: string; name: string; sort_order?: number; remark?: string }>
}) {
  return request.put<unknown, BOM>(`/production/boms/${id}`, data)
}

export function activateBOM(id: string) {
  return request.post<unknown, BOM>(`/production/boms/${id}/activate`)
}

export function listProductionOrders(params?: { page?: number; page_size?: number; status?: string; project_id?: string; batch_id?: string; correlation_id?: string; keyword?: string }) {
  return request.get<unknown, PageResult<ProductionOrder>>('/production/orders', { params })
}

export function getProductionOrder(id: string) {
  return request.get<unknown, ProductionOrder>(`/production/orders/${id}`)
}

export function createProductionOrder(data: {
  product_id: string
  bom_id?: string
  project_id?: string
  batch_id?: string
  planned_qty: number
  remark?: string
}) {
  return request.post<unknown, ProductionOrder>('/production/orders', data)
}

export function productionAction(id: string, action: string) {
  return request.post<unknown, ProductionOrder>(`/production/orders/${id}/${action}`)
}

export function reportWork(id: string, data: { qty: number; operation_seq?: number; remark?: string }) {
  return request.post<unknown, unknown>(`/production/orders/${id}/report`, data)
}

export function updateProductionOrder(id: string, data: { remark?: string; planned_qty?: number }) {
  return request.put<unknown, ProductionOrder>(`/production/orders/${id}`, data)
}

export function deleteProductionOrder(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/production/orders/${id}`)
}

export function reviseProductionOrder(id: string, reason?: string) {
  return request.post<unknown, ProductionOrder>(`/production/orders/${id}/revise`, { reason })
}

export function deleteBOM(id: string) {
  return request.delete<unknown, { ok: boolean }>(`/production/boms/${id}`)
}
