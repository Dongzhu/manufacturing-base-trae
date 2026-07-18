import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('./request', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

vi.mock('./preview', () => ({
  fetchPreview: vi.fn(() => Promise.resolve('<html></html>')),
}))

import request from './request'
import {
  listSuppliers,
  createSupplier,
  getSupplier,
  updateSupplier,
  deleteSupplier,
  listMaterials,
  getMaterial,
  createMaterial,
  updateMaterial,
  deleteMaterial,
  listOrders,
  getOrder,
  createOrder,
  orderAction,
  getOrderTrace,
  updateOrder,
  deleteOrder,
  revisePurchaseOrder,
  previewPurchaseReport,
  generatePurchaseReport,
} from './purchase'

describe('api/purchase', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== Supplier =====
  it('listSuppliers 调用 GET /purchase/suppliers', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k' }
    const result = await listSuppliers(params)
    expect(request.get).toHaveBeenCalledWith('/purchase/suppliers', { params })
    expect(result).toBe(mockResponse)
  })

  it('createSupplier 调用 POST /purchase/suppliers 携带 body', async () => {
    const mockResponse = { data: { id: 's1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { code: 'S1', name: 'n' }
    const result = await createSupplier(data)
    expect(request.post).toHaveBeenCalledWith('/purchase/suppliers', data)
    expect(result).toBe(mockResponse)
  })

  it('getSupplier 调用 GET /purchase/suppliers/:id', async () => {
    const mockResponse = { data: { id: 's1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getSupplier('s1')
    expect(request.get).toHaveBeenCalledWith('/purchase/suppliers/s1')
    expect(result).toBe(mockResponse)
  })

  it('updateSupplier 调用 PUT /purchase/suppliers/:id', async () => {
    const mockResponse = { data: { id: 's1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { name: 'n2' }
    const result = await updateSupplier('s1', data)
    expect(request.put).toHaveBeenCalledWith('/purchase/suppliers/s1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteSupplier 调用 DELETE /purchase/suppliers/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteSupplier('s1')
    expect(request.delete).toHaveBeenCalledWith('/purchase/suppliers/s1')
    expect(result).toBe(mockResponse)
  })

  // ===== Material =====
  it('listMaterials 调用 GET /purchase/materials', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k' }
    const result = await listMaterials(params)
    expect(request.get).toHaveBeenCalledWith('/purchase/materials', { params })
    expect(result).toBe(mockResponse)
  })

  it('getMaterial 调用 GET /purchase/materials/:id', async () => {
    const mockResponse = { data: { id: 'm1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getMaterial('m1')
    expect(request.get).toHaveBeenCalledWith('/purchase/materials/m1')
    expect(result).toBe(mockResponse)
  })

  it('createMaterial 调用 POST /purchase/materials 携带 body', async () => {
    const mockResponse = { data: { id: 'm1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { code: 'M1', name: 'n', unit: 'kg' }
    const result = await createMaterial(data)
    expect(request.post).toHaveBeenCalledWith('/purchase/materials', data)
    expect(result).toBe(mockResponse)
  })

  it('updateMaterial 调用 PUT /purchase/materials/:id', async () => {
    const mockResponse = { data: { id: 'm1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { name: 'n2' }
    const result = await updateMaterial('m1', data)
    expect(request.put).toHaveBeenCalledWith('/purchase/materials/m1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteMaterial 调用 DELETE /purchase/materials/:id', async () => {
    const mockResponse = { data: { deleted: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteMaterial('m1')
    expect(request.delete).toHaveBeenCalledWith('/purchase/materials/m1')
    expect(result).toBe(mockResponse)
  })

  // ===== Purchase Order =====
  it('listOrders 调用 GET /purchase/orders', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k', status: 'draft', project_id: 'p1', batch_id: 'b1' }
    const result = await listOrders(params)
    expect(request.get).toHaveBeenCalledWith('/purchase/orders', { params })
    expect(result).toBe(mockResponse)
  })

  it('getOrder 调用 GET /purchase/orders/:id', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getOrder('o1')
    expect(request.get).toHaveBeenCalledWith('/purchase/orders/o1')
    expect(result).toBe(mockResponse)
  })

  it('createOrder 调用 POST /purchase/orders 携带 body', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { supplier_id: 's1', items: [{ material_id: 'm1', quantity: 2, unit_price: 5 }] }
    const result = await createOrder(data)
    expect(request.post).toHaveBeenCalledWith('/purchase/orders', data)
    expect(result).toBe(mockResponse)
  })

  it('orderAction 调用 POST /purchase/orders/:id/:action', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await orderAction('o1', 'submit')
    expect(request.post).toHaveBeenCalledWith('/purchase/orders/o1/submit')
    expect(result).toBe(mockResponse)
  })

  it('getOrderTrace 调用 GET /purchase/orders/:id/trace', async () => {
    const mockResponse = { data: [{ id: 't1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getOrderTrace('o1')
    expect(request.get).toHaveBeenCalledWith('/purchase/orders/o1/trace')
    expect(result).toBe(mockResponse)
  })

  it('updateOrder 调用 PUT /purchase/orders/:id', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { remark: 'r', expected_date: '2026-07-01' }
    const result = await updateOrder('o1', data)
    expect(request.put).toHaveBeenCalledWith('/purchase/orders/o1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteOrder 调用 DELETE /purchase/orders/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteOrder('o1')
    expect(request.delete).toHaveBeenCalledWith('/purchase/orders/o1')
    expect(result).toBe(mockResponse)
  })

  it('revisePurchaseOrder 调用 POST /purchase/orders/:id/revise 携带 reason', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await revisePurchaseOrder('o1', '调价')
    expect(request.post).toHaveBeenCalledWith('/purchase/orders/o1/revise', { reason: '调价' })
    expect(result).toBe(mockResponse)
  })

  it('previewPurchaseReport 调用 fetchPreview /purchase/orders/:id/preview-report', async () => {
    const { fetchPreview } = await import('./preview')
    const result = await previewPurchaseReport('o1')
    expect(fetchPreview).toHaveBeenCalledWith('/purchase/orders/o1/preview-report')
    expect(result).toBe('<html></html>')
  })

  it('generatePurchaseReport 调用 POST /purchase/orders/:id/generate-report', async () => {
    const mockResponse = { data: { report_url: 'u', file_id: 'f' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await generatePurchaseReport('o1')
    expect(request.post).toHaveBeenCalledWith('/purchase/orders/o1/generate-report')
    expect(result).toBe(mockResponse)
  })
})
