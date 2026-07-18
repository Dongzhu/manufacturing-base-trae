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
  listInvoices,
  getInvoice,
  sendInvoice,
  recordPayment,
  createInvoice,
  updateInvoice,
  deleteInvoice,
  listPayments,
  listCashReceipts,
  getCashReceipt,
  createCashReceipt,
  updateCashReceipt,
  deleteCashReceipt,
  getCashReceiptStats,
  submitCashReceipt,
  approveCashReceipt,
  rejectCashReceipt,
  postCashReceipt,
  cancelCashReceipt,
  listCustomsPayments,
  getCustomsPayment,
  createCustomsPayment,
  updateCustomsPayment,
  deleteCustomsPayment,
  certifyCustomsPayment,
  revokeCustomsPayment,
  payCustomsPayment,
  getCustomsPaymentStats,
  listGoodsSettlements,
  getGoodsSettlement,
  createGoodsSettlement,
  updateGoodsSettlement,
  deleteGoodsSettlement,
  settleGoodsSettlement,
  listProjectSettlements,
  getProjectSettlement,
  createProjectSettlement,
  updateProjectSettlement,
  deleteProjectSettlement,
  settleProjectSettlement,
  listPurchaseInvoices,
  getPurchaseInvoice,
  createPurchaseInvoice,
  updatePurchaseInvoice,
  deletePurchaseInvoice,
  certifyPurchaseInvoice,
  revokeCertPurchaseInvoice,
  listInvoiceDesigns,
  getInvoiceDesign,
  createInvoiceDesign,
  updateInvoiceDesign,
  deleteInvoiceDesign,
  approveInvoiceDesign,
  archiveInvoiceDesign,
  getFieldDashboardStats,
} from './finance'

describe('api/finance', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== Invoice =====
  it('listInvoices 调用 GET /finance/invoices 并传递分页参数', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 20, status: 'draft', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1', keyword: 'kw' }
    const result = await listInvoices(params)
    expect(request.get).toHaveBeenCalledWith('/finance/invoices', { params })
    expect(result).toBe(mockResponse)
  })

  it('listInvoices 无参数时传 undefined', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    await listInvoices()
    expect(request.get).toHaveBeenCalledWith('/finance/invoices', { params: undefined })
  })

  it('getInvoice 调用 GET /finance/invoices/:id', async () => {
    const mockResponse = { data: { id: 'inv1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getInvoice('inv1')
    expect(request.get).toHaveBeenCalledWith('/finance/invoices/inv1')
    expect(result).toBe(mockResponse)
  })

  it('sendInvoice 调用 POST /finance/invoices/:id/send', async () => {
    const mockResponse = { data: { id: 'inv1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await sendInvoice('inv1')
    expect(request.post).toHaveBeenCalledWith('/finance/invoices/inv1/send')
    expect(result).toBe(mockResponse)
  })

  it('recordPayment 调用 POST /finance/invoices/:id/pay 携带 data', async () => {
    const mockResponse = { data: { id: 'pay1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { amount: 100, payment_method: 'cash', remark: 'r' }
    const result = await recordPayment('inv1', data)
    expect(request.post).toHaveBeenCalledWith('/finance/invoices/inv1/pay', data)
    expect(result).toBe(mockResponse)
  })

  it('createInvoice 调用 POST /finance/invoices 携带 body', async () => {
    const mockResponse = { data: { id: 'inv1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { customer_id: 'c1', total_amount: 200, correlation_id: 'cor1', project_id: 'p1', batch_id: 'b1' }
    const result = await createInvoice(data)
    expect(request.post).toHaveBeenCalledWith('/finance/invoices', data)
    expect(result).toBe(mockResponse)
  })

  it('updateInvoice 调用 PUT /finance/invoices/:id 携带 body', async () => {
    const mockResponse = { data: { id: 'inv1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { total_amount: 300, remark: 'updated' }
    const result = await updateInvoice('inv1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/invoices/inv1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteInvoice 调用 DELETE /finance/invoices/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteInvoice('inv1')
    expect(request.delete).toHaveBeenCalledWith('/finance/invoices/inv1')
    expect(result).toBe(mockResponse)
  })

  it('listPayments 调用 GET /finance/payments 并传递参数', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, project_id: 'p1', batch_id: 'b1', correlation_id: 'c1' }
    const result = await listPayments(params)
    expect(request.get).toHaveBeenCalledWith('/finance/payments', { params })
    expect(result).toBe(mockResponse)
  })

  // ===== Cash Receipt =====
  it('listCashReceipts 调用 GET /finance/cash-receipts', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, direction: 'payable', fund_type: 'imprest', status: 'draft', keyword: 'k', project_id: 'p1', batch_id: 'b1' }
    const result = await listCashReceipts(params)
    expect(request.get).toHaveBeenCalledWith('/finance/cash-receipts', { params })
    expect(result).toBe(mockResponse)
  })

  it('getCashReceipt 调用 GET /finance/cash-receipts/:id', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCashReceipt('cr1')
    expect(request.get).toHaveBeenCalledWith('/finance/cash-receipts/cr1')
    expect(result).toBe(mockResponse)
  })

  it('createCashReceipt 调用 POST /finance/cash-receipts 携带 body', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { direction: 'payable', fund_type: 'imprest', amount: 500 }
    const result = await createCashReceipt(data)
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts', data)
    expect(result).toBe(mockResponse)
  })

  it('updateCashReceipt 调用 PUT /finance/cash-receipts/:id', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { amount: 600 }
    const result = await updateCashReceipt('cr1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/cash-receipts/cr1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteCashReceipt 调用 DELETE /finance/cash-receipts/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteCashReceipt('cr1')
    expect(request.delete).toHaveBeenCalledWith('/finance/cash-receipts/cr1')
    expect(result).toBe(mockResponse)
  })

  it('getCashReceiptStats 调用 GET /finance/cash-receipts/stats/summary 携带 direction', async () => {
    const mockResponse = { data: [{ total_amount: 100 }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCashReceiptStats('payable', { project_id: 'p1' })
    expect(request.get).toHaveBeenCalledWith('/finance/cash-receipts/stats/summary', { params: { direction: 'payable', project_id: 'p1' } })
    expect(result).toBe(mockResponse)
  })

  it('getCashReceiptStats 无参数时传 undefined', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    await getCashReceiptStats()
    expect(request.get).toHaveBeenCalledWith('/finance/cash-receipts/stats/summary', { params: undefined })
  })

  it('submitCashReceipt 调用 POST /finance/cash-receipts/:id/submit', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await submitCashReceipt('cr1')
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts/cr1/submit')
    expect(result).toBe(mockResponse)
  })

  it('approveCashReceipt 调用 POST /finance/cash-receipts/:id/approve', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await approveCashReceipt('cr1')
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts/cr1/approve')
    expect(result).toBe(mockResponse)
  })

  it('rejectCashReceipt 调用 POST /finance/cash-receipts/:id/reject', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await rejectCashReceipt('cr1')
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts/cr1/reject')
    expect(result).toBe(mockResponse)
  })

  it('postCashReceipt 调用 POST /finance/cash-receipts/:id/post', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await postCashReceipt('cr1')
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts/cr1/post')
    expect(result).toBe(mockResponse)
  })

  it('cancelCashReceipt 调用 POST /finance/cash-receipts/:id/void', async () => {
    const mockResponse = { data: { id: 'cr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await cancelCashReceipt('cr1')
    expect(request.post).toHaveBeenCalledWith('/finance/cash-receipts/cr1/void')
    expect(result).toBe(mockResponse)
  })

  // ===== Customs Payment =====
  it('listCustomsPayments 调用 GET /finance/customs-payments', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, keyword: 'k', status: 'paid', project_id: 'p1', batch_id: 'b1' }
    const result = await listCustomsPayments(params)
    expect(request.get).toHaveBeenCalledWith('/finance/customs-payments', { params })
    expect(result).toBe(mockResponse)
  })

  it('getCustomsPayment 调用 GET /finance/customs-payments/:id', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCustomsPayment('cp1')
    expect(request.get).toHaveBeenCalledWith('/finance/customs-payments/cp1')
    expect(result).toBe(mockResponse)
  })

  it('createCustomsPayment 调用 POST /finance/customs-payments', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { declaration_no: 'D1', amount: 100 }
    const result = await createCustomsPayment(data)
    expect(request.post).toHaveBeenCalledWith('/finance/customs-payments', data)
    expect(result).toBe(mockResponse)
  })

  it('updateCustomsPayment 调用 PUT /finance/customs-payments/:id', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { amount: 200 }
    const result = await updateCustomsPayment('cp1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/customs-payments/cp1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteCustomsPayment 调用 DELETE /finance/customs-payments/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteCustomsPayment('cp1')
    expect(request.delete).toHaveBeenCalledWith('/finance/customs-payments/cp1')
    expect(result).toBe(mockResponse)
  })

  it('certifyCustomsPayment 调用 POST /finance/customs-payments/:id/certify', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await certifyCustomsPayment('cp1')
    expect(request.post).toHaveBeenCalledWith('/finance/customs-payments/cp1/certify')
    expect(result).toBe(mockResponse)
  })

  it('revokeCustomsPayment 调用 POST /finance/customs-payments/:id/revoke', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await revokeCustomsPayment('cp1')
    expect(request.post).toHaveBeenCalledWith('/finance/customs-payments/cp1/revoke')
    expect(result).toBe(mockResponse)
  })

  it('payCustomsPayment 调用 POST /finance/customs-payments/:id/certify（暂复用 certify）', async () => {
    const mockResponse = { data: { id: 'cp1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await payCustomsPayment('cp1')
    expect(request.post).toHaveBeenCalledWith('/finance/customs-payments/cp1/certify')
    expect(result).toBe(mockResponse)
  })

  it('getCustomsPaymentStats 调用 GET /finance/customs-payments/stats', async () => {
    const mockResponse = { data: { total_count: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCustomsPaymentStats()
    expect(request.get).toHaveBeenCalledWith('/finance/customs-payments/stats')
    expect(result).toBe(mockResponse)
  })

  // ===== Goods Settlement =====
  it('listGoodsSettlements 调用 GET /finance/goods-settlements', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, keyword: 'k', status: 'pending', project_id: 'p1', batch_id: 'b1' }
    const result = await listGoodsSettlements(params)
    expect(request.get).toHaveBeenCalledWith('/finance/goods-settlements', { params })
    expect(result).toBe(mockResponse)
  })

  it('getGoodsSettlement 调用 GET /finance/goods-settlements/:id', async () => {
    const mockResponse = { data: { id: 'gs1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getGoodsSettlement('gs1')
    expect(request.get).toHaveBeenCalledWith('/finance/goods-settlements/gs1')
    expect(result).toBe(mockResponse)
  })

  it('createGoodsSettlement 调用 POST /finance/goods-settlements', async () => {
    const mockResponse = { data: { id: 'gs1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { goods_name: 'g', amount: 100 }
    const result = await createGoodsSettlement(data)
    expect(request.post).toHaveBeenCalledWith('/finance/goods-settlements', data)
    expect(result).toBe(mockResponse)
  })

  it('updateGoodsSettlement 调用 PUT /finance/goods-settlements/:id', async () => {
    const mockResponse = { data: { id: 'gs1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { amount: 200 }
    const result = await updateGoodsSettlement('gs1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/goods-settlements/gs1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteGoodsSettlement 调用 DELETE /finance/goods-settlements/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteGoodsSettlement('gs1')
    expect(request.delete).toHaveBeenCalledWith('/finance/goods-settlements/gs1')
    expect(result).toBe(mockResponse)
  })

  it('settleGoodsSettlement 调用 POST /finance/goods-settlements/:id/settle', async () => {
    const mockResponse = { data: { id: 'gs1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await settleGoodsSettlement('gs1')
    expect(request.post).toHaveBeenCalledWith('/finance/goods-settlements/gs1/settle')
    expect(result).toBe(mockResponse)
  })

  // ===== Project Settlement =====
  it('listProjectSettlements 调用 GET /finance/project-settlements', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, keyword: 'k', status: 'pending', project_id: 'p1' }
    const result = await listProjectSettlements(params)
    expect(request.get).toHaveBeenCalledWith('/finance/project-settlements', { params })
    expect(result).toBe(mockResponse)
  })

  it('getProjectSettlement 调用 GET /finance/project-settlements/:id', async () => {
    const mockResponse = { data: { id: 'ps1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getProjectSettlement('ps1')
    expect(request.get).toHaveBeenCalledWith('/finance/project-settlements/ps1')
    expect(result).toBe(mockResponse)
  })

  it('createProjectSettlement 调用 POST /finance/project-settlements', async () => {
    const mockResponse = { data: { id: 'ps1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { project_name: 'p', amount: 100 }
    const result = await createProjectSettlement(data)
    expect(request.post).toHaveBeenCalledWith('/finance/project-settlements', data)
    expect(result).toBe(mockResponse)
  })

  it('updateProjectSettlement 调用 PUT /finance/project-settlements/:id', async () => {
    const mockResponse = { data: { id: 'ps1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { amount: 200 }
    const result = await updateProjectSettlement('ps1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/project-settlements/ps1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteProjectSettlement 调用 DELETE /finance/project-settlements/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteProjectSettlement('ps1')
    expect(request.delete).toHaveBeenCalledWith('/finance/project-settlements/ps1')
    expect(result).toBe(mockResponse)
  })

  it('settleProjectSettlement 调用 POST /finance/project-settlements/:id/settle', async () => {
    const mockResponse = { data: { id: 'ps1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await settleProjectSettlement('ps1')
    expect(request.post).toHaveBeenCalledWith('/finance/project-settlements/ps1/settle')
    expect(result).toBe(mockResponse)
  })

  // ===== Purchase Invoice =====
  it('listPurchaseInvoices 调用 GET /finance/purchase-invoices', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, keyword: 'k', status: 'draft', project_id: 'p1', batch_id: 'b1' }
    const result = await listPurchaseInvoices(params)
    expect(request.get).toHaveBeenCalledWith('/finance/purchase-invoices', { params })
    expect(result).toBe(mockResponse)
  })

  it('getPurchaseInvoice 调用 GET /finance/purchase-invoices/:id', async () => {
    const mockResponse = { data: { id: 'pi1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getPurchaseInvoice('pi1')
    expect(request.get).toHaveBeenCalledWith('/finance/purchase-invoices/pi1')
    expect(result).toBe(mockResponse)
  })

  it('createPurchaseInvoice 调用 POST /finance/purchase-invoices', async () => {
    const mockResponse = { data: { id: 'pi1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { invoice_no: 'PI1', supplier_name: 's', amount: 100 }
    const result = await createPurchaseInvoice(data)
    expect(request.post).toHaveBeenCalledWith('/finance/purchase-invoices', data)
    expect(result).toBe(mockResponse)
  })

  it('updatePurchaseInvoice 调用 PUT /finance/purchase-invoices/:id', async () => {
    const mockResponse = { data: { id: 'pi1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { amount: 200 }
    const result = await updatePurchaseInvoice('pi1', data)
    expect(request.put).toHaveBeenCalledWith('/finance/purchase-invoices/pi1', data)
    expect(result).toBe(mockResponse)
  })

  it('deletePurchaseInvoice 调用 DELETE /finance/purchase-invoices/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deletePurchaseInvoice('pi1')
    expect(request.delete).toHaveBeenCalledWith('/finance/purchase-invoices/pi1')
    expect(result).toBe(mockResponse)
  })

  it('certifyPurchaseInvoice 调用 POST /finance/invoices/:id/certify', async () => {
    const mockResponse = { data: { id: 'pi1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await certifyPurchaseInvoice('pi1')
    expect(request.post).toHaveBeenCalledWith('/finance/invoices/pi1/certify')
    expect(result).toBe(mockResponse)
  })

  it('revokeCertPurchaseInvoice 调用 POST /finance/invoices/:id/revoke-cert', async () => {
    const mockResponse = { data: { id: 'pi1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await revokeCertPurchaseInvoice('pi1')
    expect(request.post).toHaveBeenCalledWith('/finance/invoices/pi1/revoke-cert')
    expect(result).toBe(mockResponse)
  })

  // ===== Invoice Design (defined in finance.ts) =====
  it('listInvoiceDesigns 调用 GET /invoice-designs', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10 }
    const result = await listInvoiceDesigns(params)
    expect(request.get).toHaveBeenCalledWith('/invoice-designs', { params })
    expect(result).toBe(mockResponse)
  })

  it('getInvoiceDesign 调用 GET /invoice-designs/:id', async () => {
    const mockResponse = { data: { id: 'id1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getInvoiceDesign('id1')
    expect(request.get).toHaveBeenCalledWith('/invoice-designs/id1')
    expect(result).toBe(mockResponse)
  })

  it('createInvoiceDesign 调用 POST /invoice-designs', async () => {
    const mockResponse = { data: { id: 'id1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { name: 'd', template_type: 't' }
    const result = await createInvoiceDesign(data)
    expect(request.post).toHaveBeenCalledWith('/invoice-designs', data)
    expect(result).toBe(mockResponse)
  })

  it('updateInvoiceDesign 调用 PUT /invoice-designs/:id', async () => {
    const mockResponse = { data: { id: 'id1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { name: 'd2' }
    const result = await updateInvoiceDesign('id1', data)
    expect(request.put).toHaveBeenCalledWith('/invoice-designs/id1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteInvoiceDesign 调用 DELETE /invoice-designs/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteInvoiceDesign('id1')
    expect(request.delete).toHaveBeenCalledWith('/invoice-designs/id1')
    expect(result).toBe(mockResponse)
  })

  it('approveInvoiceDesign 调用 POST /invoice-designs/:id/approve', async () => {
    const mockResponse = { data: { id: 'id1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await approveInvoiceDesign('id1')
    expect(request.post).toHaveBeenCalledWith('/invoice-designs/id1/approve')
    expect(result).toBe(mockResponse)
  })

  it('archiveInvoiceDesign 调用 POST /invoice-designs/:id/archive', async () => {
    const mockResponse = { data: { id: 'id1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await archiveInvoiceDesign('id1')
    expect(request.post).toHaveBeenCalledWith('/invoice-designs/id1/archive')
    expect(result).toBe(mockResponse)
  })

  // ===== Field Dashboard =====
  it('getFieldDashboardStats 调用 GET /field/dashboard', async () => {
    const mockResponse = { data: { installation_count: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { project_id: 'p1' }
    const result = await getFieldDashboardStats(params)
    expect(request.get).toHaveBeenCalledWith('/field/dashboard', { params })
    expect(result).toBe(mockResponse)
  })
})
