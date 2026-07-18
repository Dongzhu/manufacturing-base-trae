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
  listCustomers,
  getCustomer,
  createCustomer,
  updateCustomer,
  deleteCustomer,
  listSalesOrders,
  createSalesOrder,
  getSalesOrder,
  salesOrderAction,
  updateSalesOrder,
  deleteSalesOrder,
  listShipments,
  getShipment,
  createShipment,
  shipmentAction,
  confirmDelivery,
  updateShipment,
  deleteShipment,
  reviseShipment,
  previewShipmentReport,
  generateShipmentReport,
  listDeliveryReceipts,
  getDeliveryReceipt,
  voidDeliveryReceipt,
} from './logistics'

describe('api/logistics', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== Customer =====
  it('listCustomers 调用 GET /logistics/customers', async () => {
    const mockResponse = { data: [{ id: 'cu1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { keyword: 'k' }
    const result = await listCustomers(params)
    expect(request.get).toHaveBeenCalledWith('/logistics/customers', { params })
    expect(result).toBe(mockResponse)
  })

  it('getCustomer 调用 GET /logistics/customers/:id', async () => {
    const mockResponse = { data: { id: 'cu1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCustomer('cu1')
    expect(request.get).toHaveBeenCalledWith('/logistics/customers/cu1')
    expect(result).toBe(mockResponse)
  })

  it('createCustomer 调用 POST /logistics/customers 携带 body', async () => {
    const mockResponse = { data: { id: 'cu1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { code: 'C1', name: 'n' }
    const result = await createCustomer(data)
    expect(request.post).toHaveBeenCalledWith('/logistics/customers', data)
    expect(result).toBe(mockResponse)
  })

  it('updateCustomer 调用 PUT /logistics/customers/:id', async () => {
    const mockResponse = { data: { id: 'cu1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { name: 'n2' }
    const result = await updateCustomer('cu1', data)
    expect(request.put).toHaveBeenCalledWith('/logistics/customers/cu1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteCustomer 调用 DELETE /logistics/customers/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteCustomer('cu1')
    expect(request.delete).toHaveBeenCalledWith('/logistics/customers/cu1')
    expect(result).toBe(mockResponse)
  })

  // ===== Sales Order =====
  it('listSalesOrders 调用 GET /logistics/sales-orders', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, project_id: 'p1', batch_id: 'b1', correlation_id: 'c1', status: 'draft' }
    const result = await listSalesOrders(params)
    expect(request.get).toHaveBeenCalledWith('/logistics/sales-orders', { params })
    expect(result).toBe(mockResponse)
  })

  it('createSalesOrder 调用 POST /logistics/sales-orders 携带 body', async () => {
    const mockResponse = { data: { id: 'so1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { customer_id: 'cu1', items: [{ product_id: 'p1', quantity: 1, unit_price: 10 }] }
    const result = await createSalesOrder(data)
    expect(request.post).toHaveBeenCalledWith('/logistics/sales-orders', data)
    expect(result).toBe(mockResponse)
  })

  it('getSalesOrder 调用 GET /logistics/sales-orders/:id', async () => {
    const mockResponse = { data: { id: 'so1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getSalesOrder('so1')
    expect(request.get).toHaveBeenCalledWith('/logistics/sales-orders/so1')
    expect(result).toBe(mockResponse)
  })

  it('salesOrderAction 调用 POST /logistics/sales-orders/:id/:action', async () => {
    const mockResponse = { data: { id: 'so1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await salesOrderAction('so1', 'confirm')
    expect(request.post).toHaveBeenCalledWith('/logistics/sales-orders/so1/confirm')
    expect(result).toBe(mockResponse)
  })

  it('updateSalesOrder 调用 PUT /logistics/sales-orders/:id', async () => {
    const mockResponse = { data: { id: 'so1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { remark: 'r', items: [{ product_id: 'p1', quantity: 2, unit_price: 5 }] }
    const result = await updateSalesOrder('so1', data)
    expect(request.put).toHaveBeenCalledWith('/logistics/sales-orders/so1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteSalesOrder 调用 DELETE /logistics/sales-orders/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteSalesOrder('so1')
    expect(request.delete).toHaveBeenCalledWith('/logistics/sales-orders/so1')
    expect(result).toBe(mockResponse)
  })

  // ===== Shipment =====
  it('listShipments 调用 GET /logistics/shipments', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, status: 'shipped', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1' }
    const result = await listShipments(params)
    expect(request.get).toHaveBeenCalledWith('/logistics/shipments', { params })
    expect(result).toBe(mockResponse)
  })

  it('getShipment 调用 GET /logistics/shipments/:id', async () => {
    const mockResponse = { data: { id: 'sh1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getShipment('sh1')
    expect(request.get).toHaveBeenCalledWith('/logistics/shipments/sh1')
    expect(result).toBe(mockResponse)
  })

  it('createShipment 调用 POST /logistics/shipments 携带 body', async () => {
    const mockResponse = { data: { id: 'sh1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { sales_order_id: 'so1', carrier: 'SF', tracking_no: 'T1' }
    const result = await createShipment(data)
    expect(request.post).toHaveBeenCalledWith('/logistics/shipments', data)
    expect(result).toBe(mockResponse)
  })

  it('shipmentAction 调用 POST /logistics/shipments/:id/:action', async () => {
    const mockResponse = { data: { id: 'sh1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await shipmentAction('sh1', 'shipped')
    expect(request.post).toHaveBeenCalledWith('/logistics/shipments/sh1/shipped')
    expect(result).toBe(mockResponse)
  })

  it('confirmDelivery 调用 POST /logistics/shipments/:id/confirm 携带 signer_name', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await confirmDelivery('sh1', 'Zhang')
    expect(request.post).toHaveBeenCalledWith('/logistics/shipments/sh1/confirm', { signer_name: 'Zhang' })
    expect(result).toBe(mockResponse)
  })

  it('updateShipment 调用 PUT /logistics/shipments/:id', async () => {
    const mockResponse = { data: { id: 'sh1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { carrier: 'JD', tracking_no: 'T2' }
    const result = await updateShipment('sh1', data)
    expect(request.put).toHaveBeenCalledWith('/logistics/shipments/sh1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteShipment 调用 DELETE /logistics/shipments/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteShipment('sh1')
    expect(request.delete).toHaveBeenCalledWith('/logistics/shipments/sh1')
    expect(result).toBe(mockResponse)
  })

  it('reviseShipment 调用 POST /logistics/shipments/:id/revise 携带 reason', async () => {
    const mockResponse = { data: { id: 'sh1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await reviseShipment('sh1', '损坏')
    expect(request.post).toHaveBeenCalledWith('/logistics/shipments/sh1/revise', { reason: '损坏' })
    expect(result).toBe(mockResponse)
  })

  it('previewShipmentReport 调用 fetchPreview /logistics/shipments/:id/preview-report', async () => {
    const { fetchPreview } = await import('./preview')
    const result = await previewShipmentReport('sh1')
    expect(fetchPreview).toHaveBeenCalledWith('/logistics/shipments/sh1/preview-report')
    expect(result).toBe('<html></html>')
  })

  it('generateShipmentReport 调用 POST /logistics/shipments/:id/generate-report', async () => {
    const mockResponse = { data: { report_url: 'u', file_id: 'f' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await generateShipmentReport('sh1')
    expect(request.post).toHaveBeenCalledWith('/logistics/shipments/sh1/generate-report')
    expect(result).toBe(mockResponse)
  })

  // ===== Delivery Receipt =====
  it('listDeliveryReceipts 调用 GET /logistics/receipts 并返回 { items, total } 结构', async () => {
    const items = [{ id: 'r1' }]
    const mockResponse = { data: { items, total: 1 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, shipment_id: 'sh1', status: 'signed' }
    const result = await listDeliveryReceipts(params)
    expect(request.get).toHaveBeenCalledWith('/logistics/receipts', { params })
    expect(result).toEqual({ items, total: 1 })
  })

  it('listDeliveryReceipts 兼容 list 字段', async () => {
    const items = [{ id: 'r1' }]
    const mockResponse = { data: { list: items, total: 1 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listDeliveryReceipts()
    expect(result).toEqual({ items, total: 1 })
  })

  it('getDeliveryReceipt 调用 GET /logistics/receipts/:id 并返回 res.data', async () => {
    const receipt = { id: 'r1' }
    const mockResponse = { data: receipt } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getDeliveryReceipt('r1')
    expect(request.get).toHaveBeenCalledWith('/logistics/receipts/r1')
    expect(result).toBe(receipt)
  })

  it('voidDeliveryReceipt 调用 POST /logistics/receipts/:id/void 携带 reason', async () => {
    const receipt = { id: 'r1' }
    const mockResponse = { data: receipt } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await voidDeliveryReceipt('r1', '异常')
    expect(request.post).toHaveBeenCalledWith('/logistics/receipts/r1/void', { reason: '异常' })
    expect(result).toBe(receipt)
  })
})
