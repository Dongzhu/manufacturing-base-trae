import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('./request', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

import request from './request'
import {
  listProducts,
  getProduct,
  createProduct,
  updateProduct,
  deleteProduct,
  listBOMs,
  getBOM,
  createBOM,
  updateBOM,
  activateBOM,
  deleteBOM,
  listProductionOrders,
  getProductionOrder,
  createProductionOrder,
  productionAction,
  reportWork,
  updateProductionOrder,
  deleteProductionOrder,
  reviseProductionOrder,
} from './production'

describe('api/production', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== Product =====
  it('listProducts 调用 GET /production/products', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k' }
    const result = await listProducts(params)
    expect(request.get).toHaveBeenCalledWith('/production/products', { params })
    expect(result).toBe(mockResponse)
  })

  it('getProduct 调用 GET /production/products/:id', async () => {
    const mockResponse = { data: { id: 'p1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getProduct('p1')
    expect(request.get).toHaveBeenCalledWith('/production/products/p1')
    expect(result).toBe(mockResponse)
  })

  it('createProduct 调用 POST /production/products 携带 body', async () => {
    const mockResponse = { data: { id: 'p1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { code: 'P1', name: 'n', unit: 'kg' }
    const result = await createProduct(data)
    expect(request.post).toHaveBeenCalledWith('/production/products', data)
    expect(result).toBe(mockResponse)
  })

  it('updateProduct 调用 PUT /production/products/:id', async () => {
    const mockResponse = { data: { id: 'p1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { name: 'n2' }
    const result = await updateProduct('p1', data)
    expect(request.put).toHaveBeenCalledWith('/production/products/p1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteProduct 调用 DELETE /production/products/:id', async () => {
    const mockResponse = { data: { deleted: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteProduct('p1')
    expect(request.delete).toHaveBeenCalledWith('/production/products/p1')
    expect(result).toBe(mockResponse)
  })

  // ===== BOM =====
  it('listBOMs 调用 GET /production/products/:id/boms', async () => {
    const mockResponse = { data: [{ id: 'b1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { include_inactive: true }
    const result = await listBOMs('p1', params)
    expect(request.get).toHaveBeenCalledWith('/production/products/p1/boms', { params })
    expect(result).toBe(mockResponse)
  })

  it('getBOM 调用 GET /production/boms/:id', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getBOM('b1')
    expect(request.get).toHaveBeenCalledWith('/production/boms/b1')
    expect(result).toBe(mockResponse)
  })

  it('createBOM 调用 POST /production/boms 携带 body', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { product_id: 'p1', items: [{ material_id: 'm1', quantity: 2 }] }
    const result = await createBOM(data)
    expect(request.post).toHaveBeenCalledWith('/production/boms', data)
    expect(result).toBe(mockResponse)
  })

  it('updateBOM 调用 PUT /production/boms/:id', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { product_id: 'p1', items: [{ material_id: 'm1', quantity: 3 }] }
    const result = await updateBOM('b1', data)
    expect(request.put).toHaveBeenCalledWith('/production/boms/b1', data)
    expect(result).toBe(mockResponse)
  })

  it('activateBOM 调用 POST /production/boms/:id/activate', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await activateBOM('b1')
    expect(request.post).toHaveBeenCalledWith('/production/boms/b1/activate')
    expect(result).toBe(mockResponse)
  })

  it('deleteBOM 调用 DELETE /production/boms/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteBOM('b1')
    expect(request.delete).toHaveBeenCalledWith('/production/boms/b1')
    expect(result).toBe(mockResponse)
  })

  // ===== Production Order =====
  it('listProductionOrders 调用 GET /production/orders', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, status: 'released', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1', keyword: 'k' }
    const result = await listProductionOrders(params)
    expect(request.get).toHaveBeenCalledWith('/production/orders', { params })
    expect(result).toBe(mockResponse)
  })

  it('getProductionOrder 调用 GET /production/orders/:id', async () => {
    const mockResponse = { data: { id: 'po1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getProductionOrder('po1')
    expect(request.get).toHaveBeenCalledWith('/production/orders/po1')
    expect(result).toBe(mockResponse)
  })

  it('createProductionOrder 调用 POST /production/orders 携带 body', async () => {
    const mockResponse = { data: { id: 'po1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { product_id: 'p1', planned_qty: 100 }
    const result = await createProductionOrder(data)
    expect(request.post).toHaveBeenCalledWith('/production/orders', data)
    expect(result).toBe(mockResponse)
  })

  it('productionAction 调用 POST /production/orders/:id/:action', async () => {
    const mockResponse = { data: { id: 'po1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await productionAction('po1', 'release')
    expect(request.post).toHaveBeenCalledWith('/production/orders/po1/release')
    expect(result).toBe(mockResponse)
  })

  it('reportWork 调用 POST /production/orders/:id/report 携带 body', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { qty: 10, operation_seq: 1, remark: 'r' }
    const result = await reportWork('po1', data)
    expect(request.post).toHaveBeenCalledWith('/production/orders/po1/report', data)
    expect(result).toBe(mockResponse)
  })

  it('updateProductionOrder 调用 PUT /production/orders/:id', async () => {
    const mockResponse = { data: { id: 'po1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { remark: 'r', planned_qty: 200 }
    const result = await updateProductionOrder('po1', data)
    expect(request.put).toHaveBeenCalledWith('/production/orders/po1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteProductionOrder 调用 DELETE /production/orders/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteProductionOrder('po1')
    expect(request.delete).toHaveBeenCalledWith('/production/orders/po1')
    expect(result).toBe(mockResponse)
  })

  it('reviseProductionOrder 调用 POST /production/orders/:id/revise 携带 reason', async () => {
    const mockResponse = { data: { id: 'po1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await reviseProductionOrder('po1', '调整数量')
    expect(request.post).toHaveBeenCalledWith('/production/orders/po1/revise', { reason: '调整数量' })
    expect(result).toBe(mockResponse)
  })
})
