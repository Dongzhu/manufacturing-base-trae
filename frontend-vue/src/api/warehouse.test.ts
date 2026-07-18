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
  listWarehouses,
  listInventory,
  listTransactions,
  receipt,
  issue,
  listOutboundOrders,
  getOutboundOrder,
  createOutboundOrder,
  updateOutboundOrder,
  deleteOutboundOrder,
  confirmOutboundOrder,
  reviseOutboundOrder,
} from './warehouse'

describe('api/warehouse', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listWarehouses 调用 GET /warehouse/warehouses', async () => {
    const mockResponse = { data: [{ id: 'w1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listWarehouses()
    expect(request.get).toHaveBeenCalledWith('/warehouse/warehouses')
    expect(result).toBe(mockResponse)
  })

  it('listInventory 调用 GET /warehouse/inventory', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k' }
    const result = await listInventory(params)
    expect(request.get).toHaveBeenCalledWith('/warehouse/inventory', { params })
    expect(result).toBe(mockResponse)
  })

  it('listTransactions 调用 GET /warehouse/transactions', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, transaction_type: 'receipt' }
    const result = await listTransactions(params)
    expect(request.get).toHaveBeenCalledWith('/warehouse/transactions', { params })
    expect(result).toBe(mockResponse)
  })

  it('receipt 调用 POST /warehouse/receipt 携带 body', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { material_id: 'm1', warehouse_id: 'w1', quantity: 10, lot_no: 'L1', reference_no: 'R1', correlation_id: 'c1', project_id: 'p1', batch_id: 'b1' }
    const result = await receipt(data)
    expect(request.post).toHaveBeenCalledWith('/warehouse/receipt', data)
    expect(result).toBe(mockResponse)
  })

  it('issue 调用 POST /warehouse/issue 携带 body', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { material_id: 'm1', warehouse_id: 'w1', quantity: 5, lot_no: 'L1', reference_no: 'R2', correlation_id: 'c1', project_id: 'p1', batch_id: 'b1' }
    const result = await issue(data)
    expect(request.post).toHaveBeenCalledWith('/warehouse/issue', data)
    expect(result).toBe(mockResponse)
  })

  it('listOutboundOrders 调用 GET /warehouse/outbound', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, project_id: 'p1', batch_id: 'b1' }
    const result = await listOutboundOrders(params)
    expect(request.get).toHaveBeenCalledWith('/warehouse/outbound', { params })
    expect(result).toBe(mockResponse)
  })

  it('getOutboundOrder 调用 GET /warehouse/outbound/:id', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getOutboundOrder('o1')
    expect(request.get).toHaveBeenCalledWith('/warehouse/outbound/o1')
    expect(result).toBe(mockResponse)
  })

  it('createOutboundOrder 调用 POST /warehouse/outbound 携带 body', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { material_id: 'm1', warehouse_id: 'w1', quantity: 3, lot_no: 'L1' }
    const result = await createOutboundOrder(data)
    expect(request.post).toHaveBeenCalledWith('/warehouse/outbound', data)
    expect(result).toBe(mockResponse)
  })

  it('updateOutboundOrder 调用 PUT /warehouse/outbound/:id', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { quantity: 5, remark: 'r' }
    const result = await updateOutboundOrder('o1', data)
    expect(request.put).toHaveBeenCalledWith('/warehouse/outbound/o1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteOutboundOrder 调用 DELETE /warehouse/outbound/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteOutboundOrder('o1')
    expect(request.delete).toHaveBeenCalledWith('/warehouse/outbound/o1')
    expect(result).toBe(mockResponse)
  })

  it('confirmOutboundOrder 调用 POST /warehouse/outbound/:id/confirm', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await confirmOutboundOrder('o1')
    expect(request.post).toHaveBeenCalledWith('/warehouse/outbound/o1/confirm')
    expect(result).toBe(mockResponse)
  })

  it('reviseOutboundOrder 调用 POST /warehouse/outbound/:id/revise 携带 reason', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await reviseOutboundOrder('o1', '错误')
    expect(request.post).toHaveBeenCalledWith('/warehouse/outbound/o1/revise', { reason: '错误' })
    expect(result).toBe(mockResponse)
  })
})
