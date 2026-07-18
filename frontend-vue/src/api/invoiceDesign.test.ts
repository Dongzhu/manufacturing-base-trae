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
  listInvoiceTemplates,
  getInvoiceTemplate,
  createInvoiceTemplate,
  updateInvoiceTemplate,
  deleteInvoiceTemplate,
  listInvoiceDesigns,
  getInvoiceDesign,
  createInvoiceDesign,
  updateInvoiceDesign,
  approveInvoiceDesign,
  archiveInvoiceDesign,
  deleteInvoiceDesign,
} from './invoiceDesign'

describe('api/invoiceDesign', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== 发票模板 API =====
  it('listInvoiceTemplates 调用 GET /invoice-templates', async () => {
    const mockResponse = { items: [], total: 0, page: 1, page_size: 10 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k', status: 'active' }
    const result = await listInvoiceTemplates(params)
    expect(request.get).toHaveBeenCalledWith('/invoice-templates', { params })
    expect(result).toBe(mockResponse)
  })

  it('getInvoiceTemplate 调用 GET /invoice-templates/:id', async () => {
    const mockResponse = { id: 't1', template_code: 'c' } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getInvoiceTemplate('t1')
    expect(request.get).toHaveBeenCalledWith('/invoice-templates/t1')
    expect(result).toBe(mockResponse)
  })

  it('createInvoiceTemplate 调用 POST /invoice-templates 携带 body', async () => {
    const mockResponse = { id: 't1' } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { template_code: 'c', template_name: 'n', template_type: 'china_vat_normal', template_schema: 's' }
    const result = await createInvoiceTemplate(data)
    expect(request.post).toHaveBeenCalledWith('/invoice-templates', data)
    expect(result).toBe(mockResponse)
  })

  it('updateInvoiceTemplate 调用 PUT /invoice-templates/:id', async () => {
    const mockResponse = { id: 't1' } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { template_name: 'n2' }
    const result = await updateInvoiceTemplate('t1', data)
    expect(request.put).toHaveBeenCalledWith('/invoice-templates/t1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteInvoiceTemplate 调用 DELETE /invoice-templates/:id', async () => {
    const mockResponse = { deleted: true } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteInvoiceTemplate('t1')
    expect(request.delete).toHaveBeenCalledWith('/invoice-templates/t1')
    expect(result).toBe(mockResponse)
  })

  // ===== 发票设计 API =====
  it('listInvoiceDesigns 调用 GET /invoice-designs', async () => {
    const mockResponse = { items: [], total: 0, page: 1, page_size: 10 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k', template_id: 't1', invoice_id: 'i1', design_status: 'draft' }
    const result = await listInvoiceDesigns(params)
    expect(request.get).toHaveBeenCalledWith('/invoice-designs', { params })
    expect(result).toBe(mockResponse)
  })

  it('getInvoiceDesign 调用 GET /invoice-designs/:id', async () => {
    const mockResponse = { id: 'd1' } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getInvoiceDesign('d1')
    expect(request.get).toHaveBeenCalledWith('/invoice-designs/d1')
    expect(result).toBe(mockResponse)
  })

  it('createInvoiceDesign 调用 POST /invoice-designs 携带 body', async () => {
    const mockResponse = { id: 'd1' } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { template_id: 't1', design_data: '{}' }
    const result = await createInvoiceDesign(data)
    expect(request.post).toHaveBeenCalledWith('/invoice-designs', data)
    expect(result).toBe(mockResponse)
  })

  it('updateInvoiceDesign 调用 PUT /invoice-designs/:id', async () => {
    const mockResponse = { id: 'd1' } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { design_data: '{ "v": 2 }' }
    const result = await updateInvoiceDesign('d1', data)
    expect(request.put).toHaveBeenCalledWith('/invoice-designs/d1', data)
    expect(result).toBe(mockResponse)
  })

  it('approveInvoiceDesign 调用 POST /invoice-designs/:id/approve', async () => {
    const mockResponse = { id: 'd1' } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await approveInvoiceDesign('d1')
    expect(request.post).toHaveBeenCalledWith('/invoice-designs/d1/approve')
    expect(result).toBe(mockResponse)
  })

  it('archiveInvoiceDesign 调用 POST /invoice-designs/:id/archive', async () => {
    const mockResponse = { id: 'd1' } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await archiveInvoiceDesign('d1')
    expect(request.post).toHaveBeenCalledWith('/invoice-designs/d1/archive')
    expect(result).toBe(mockResponse)
  })

  it('deleteInvoiceDesign 调用 DELETE /invoice-designs/:id', async () => {
    const mockResponse = { deleted: true } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteInvoiceDesign('d1')
    expect(request.delete).toHaveBeenCalledWith('/invoice-designs/d1')
    expect(result).toBe(mockResponse)
  })
})
