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
  getMaterialReferences,
  getSupplierReferences,
  getCustomerReferences,
  getProductReferences,
} from './references'

describe('api/references', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getMaterialReferences 调用 GET /purchase/materials/:id/references', async () => {
    const mockResponse = { data: { material: { id: 'm1', code: 'M1', name: 'Mat', unit: 'kg' } } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getMaterialReferences('m1')

    expect(request.get).toHaveBeenCalledWith('/purchase/materials/m1/references')
    expect(result).toBe(mockResponse)
  })

  it('getSupplierReferences 调用 GET /purchase/suppliers/:id/references', async () => {
    const mockResponse = { data: { supplier: { id: 's1', code: 'S1', name: 'Sup', status: 'active' } } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getSupplierReferences('s1')

    expect(request.get).toHaveBeenCalledWith('/purchase/suppliers/s1/references')
    expect(result).toBe(mockResponse)
  })

  it('getCustomerReferences 调用 GET /logistics/customers/:id/references', async () => {
    const mockResponse = { data: { customer: { id: 'c1', code: 'C1', name: 'Cust', status: 'active' } } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getCustomerReferences('c1')

    expect(request.get).toHaveBeenCalledWith('/logistics/customers/c1/references')
    expect(result).toBe(mockResponse)
  })

  it('getProductReferences 调用 GET /production/products/:id/references', async () => {
    const mockResponse = { data: { product: { id: 'p1', code: 'P1', name: 'Prod', unit: 'ea' } } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getProductReferences('p1')

    expect(request.get).toHaveBeenCalledWith('/production/products/p1/references')
    expect(result).toBe(mockResponse)
  })
})
