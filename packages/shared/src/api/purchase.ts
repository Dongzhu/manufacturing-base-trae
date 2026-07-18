import request from './request'
export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface Supplier {
  id: string
  code: string
  name: string
  contact_name?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  rating?: number
  status: string
}

export interface Material {
  id: string
  code: string
  name: string
  spec?: string
  unit: string
  category?: string
}

export interface PurchaseOrderItem {
  id: string
  material_id: string
  material?: Material
  quantity: number
  unit_price: number
  amount: number
  lot_no?: string
}

export interface PurchaseOrder {
  id: string
  order_no: string
  supplier_id: string
  supplier?: Supplier
  correlation_id: string
  status: string
  order_date: string
  expected_date?: string
  total_amount: number
  currency: string
  remark?: string
  items?: PurchaseOrderItem[]
  created_at: string
}

export interface TraceEvent {
  id: string
  event_type: string
  aggregate_type: string
  aggregate_id: string
  correlation_id?: string
  event_data: string
  occurred_at: string
}

export function listSuppliers(params: { page?: number; page_size?: number; search?: string }) {
  return request.get<unknown, { data: PageResult<Supplier> }>('/purchase/suppliers', { params })
}

export function createSupplier(data: Partial<Supplier>) {
  return request.post<unknown, { data: Supplier }>('/purchase/suppliers', data)
}

export function getSupplier(id: string) {
  return request.get<unknown, { data: Supplier }>(`/purchase/suppliers/${id}`)
}

export function updateSupplier(id: string, data: Partial<Supplier>) {
  return request.put<unknown, { data: Supplier }>(`/purchase/suppliers/${id}`, data)
}

export function deleteSupplier(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/purchase/suppliers/${id}`)
}

export function listMaterials(params?: { page?: number; page_size?: number; search?: string }) {
  return request.get<unknown, { data: PageResult<Material> }>('/purchase/materials', { params })
}

export function getMaterial(id: string) {
  return request.get<unknown, { data: Material }>(`/purchase/materials/${id}`)
}

export function createMaterial(data: Partial<Material>) {
  return request.post<unknown, { data: Material }>('/purchase/materials', data)
}

export function updateMaterial(id: string, data: Partial<Material>) {
  return request.put<unknown, { data: Material }>(`/purchase/materials/${id}`, data)
}

export function deleteMaterial(id: string) {
  return request.delete<unknown, { data: { deleted: boolean } }>(`/purchase/materials/${id}`)
}

export function listOrders(params: {
  page?: number
  page_size?: number
  search?: string
  status?: string
  project_id?: string
  batch_id?: string
}) {
  return request.get<unknown, { data: PageResult<PurchaseOrder> }>('/purchase/orders', { params })
}

export function getOrder(id: string) {
  return request.get<unknown, { data: PurchaseOrder }>(`/purchase/orders/${id}`)
}

export function createOrder(data: {
  supplier_id: string
  remark?: string
  items: { material_id: string; quantity: number; unit_price: number; lot_no?: string }[]
}) {
  return request.post<unknown, { data: PurchaseOrder }>('/purchase/orders', data)
}

export function orderAction(id: string, action: string) {
  return request.post<unknown, { data: PurchaseOrder }>(`/purchase/orders/${id}/${action}`)
}

export function getOrderTrace(id: string) {
  return request.get<unknown, { data: TraceEvent[] }>(`/purchase/orders/${id}/trace`)
}

export function updateOrder(
  id: string,
  data: {
    remark?: string
    expected_date?: string
    items?: { material_id: string; quantity: number; unit_price: number; lot_no?: string }[]
  },
) {
  return request.put<unknown, { data: PurchaseOrder }>(`/purchase/orders/${id}`, data)
}

export function deleteOrder(id: string) {
  return request.delete<unknown, { data: { ok: boolean } }>(`/purchase/orders/${id}`)
}

export function revisePurchaseOrder(id: string, reason?: string) {
  return request.post<unknown, { data: PurchaseOrder }>(`/purchase/orders/${id}/revise`, { reason })
}

export async function previewPurchaseReport(id: string): Promise<string> {
  const { fetchDemoAwarePreview } = await import('./demo/preview')
  return fetchDemoAwarePreview(`/purchase/orders/${id}/preview-report`, async () => {
    const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
    const token = localStorage.getItem('access_token')
    const res = await fetch(`${base}/purchase/orders/${id}/preview-report`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) throw new Error('预览失败')
    return res.text()
  })
}

export function generatePurchaseReport(id: string) {
  return request.post<unknown, { data: { report_url: string; file_id: string; pdf_file_id?: string } }>(
    `/purchase/orders/${id}/generate-report`,
  )
}

export const ORDER_STATUS: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  draft: { label: '草稿', type: 'default' },
  submitted: { label: '已提交', type: 'info' },
  approved: { label: '已审批', type: 'success' },
  rejected: { label: '已驳回', type: 'error' },
  shipped: { label: '已发货', type: 'info' },
  received: { label: '已收货', type: 'success' },
  closed: { label: '已关闭', type: 'default' },
  cancelled: { label: '已取消', type: 'warning' },
}
