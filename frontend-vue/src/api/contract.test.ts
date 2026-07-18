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
  listContracts,
  getContractSummary,
  getContract,
  createContract,
  updateContract,
  deleteContract,
  contractAction,
  previewContractReport,
  generateContractReport,
  scanUploadContract,
  listContractOCRResults,
  applyContractOCRResult,
  listTemplateVars,
  renderTemplate,
  createContractFromTemplate,
  listActiveTemplates,
  getContractDetail,
  getContractSignStatus,
  listContractSignatures,
  startContractSign,
  finishContractSign,
  listArchives,
  getArchiveStats,
  destroyArchive,
} from './contract'

describe('api/contract', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== Basic CRUD =====
  it('listContracts 调用 GET /contracts 并传递参数', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, status: 'signed', contract_type: 'purchase', stage: 's1', view: 'all', search: 'k', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1', reference_type: 'rt', reference_id: 'ri' }
    const result = await listContracts(params)
    expect(request.get).toHaveBeenCalledWith('/contracts', { params })
    expect(result).toBe(mockResponse)
  })

  it('getContractSummary 调用 GET /contracts/summary', async () => {
    const mockResponse = { data: { total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { view: 'project', status: 'signed', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1' }
    const result = await getContractSummary(params)
    expect(request.get).toHaveBeenCalledWith('/contracts/summary', { params })
    expect(result).toBe(mockResponse)
  })

  it('getContract 调用 GET /contracts/:id', async () => {
    const mockResponse = { data: { id: 'c1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContract('c1')
    expect(request.get).toHaveBeenCalledWith('/contracts/c1')
    expect(result).toBe(mockResponse)
  })

  it('createContract 调用 POST /contracts 携带 body', async () => {
    const mockResponse = { data: { id: 'c1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { title: 't', contract_type: 'purchase', correlation_id: 'cor1' }
    const result = await createContract(data)
    expect(request.post).toHaveBeenCalledWith('/contracts', data)
    expect(result).toBe(mockResponse)
  })

  it('updateContract 调用 PUT /contracts/:id', async () => {
    const mockResponse = { data: { id: 'c1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { title: 'updated' }
    const result = await updateContract('c1', data)
    expect(request.put).toHaveBeenCalledWith('/contracts/c1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteContract 调用 DELETE /contracts/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteContract('c1')
    expect(request.delete).toHaveBeenCalledWith('/contracts/c1')
    expect(result).toBe(mockResponse)
  })

  // ===== contractAction（带 .then 数据转换） =====
  it('contractAction 调用 POST /contracts/:id/:action 并返回转换后的 payload', async () => {
    const contract = { id: 'c1', contract_no: 'CN1', title: 't', contract_type: 'purchase', correlation_id: 'cor1', total_amount: 0, currency: 'CNY', status: 'signed', created_at: '' }
    const mockResponse = { data: contract } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await contractAction('c1', 'sign')
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/sign')
    expect(result.data).toEqual({ contract })
  })

  it('contractAction 处理带 report_url 的扁平响应', async () => {
    const contract = { id: 'c1', contract_no: 'CN1', title: 't', contract_type: 'purchase', correlation_id: 'cor1', total_amount: 0, currency: 'CNY', status: 'signed', created_at: '' }
    const flatResponse = { ...contract, report_url: 'http://r', file_id: 'f1', pdf_file_id: 'pf', pdf_report_url: 'http://p' }
    vi.mocked(request.post).mockResolvedValue({ data: flatResponse } as any)
    const result = await contractAction('c1', 'sign')
    expect(result.data.contract).toMatchObject({ id: 'c1', title: 't' })
    expect(result.data.report).toEqual({ report_url: 'http://r', file_id: 'f1', pdf_file_id: 'pf', pdf_report_url: 'http://p' })
  })

  it('contractAction 处理嵌套 { contract, report } 响应', async () => {
    const contract = { id: 'c1', contract_no: 'CN1', title: 't', contract_type: 'purchase', correlation_id: 'cor1', total_amount: 0, currency: 'CNY', status: 'signed', created_at: '' }
    const nested = { contract, report: { report_url: 'http://r', file_id: 'f1' } }
    vi.mocked(request.post).mockResolvedValue({ data: nested } as any)
    const result = await contractAction('c1', 'sign')
    expect(result.data.contract).toEqual(contract)
    expect(result.data.report).toEqual({ report_url: 'http://r', file_id: 'f1' })
  })

  // ===== OCR 扫描相关 =====
  it('scanUploadContract 调用 POST /contracts/:id/scan-upload 携带 FormData', async () => {
    const mockResponse = { data: { id: 'ocr1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const file = new File(['content'], 'test.pdf', { type: 'application/pdf' })
    const result = await scanUploadContract('c1', file)
    expect(request.post).toHaveBeenCalledWith(
      '/contracts/c1/scan-upload',
      expect.any(FormData),
      { headers: { 'Content-Type': 'multipart/form-data' } },
    )
    expect(result).toBe(mockResponse)
  })

  it('listContractOCRResults 调用 GET /contracts/:id/ocr-results 并解包 data', async () => {
    const ocrList = [{ id: 'o1', contract_id: 'c1', file_name: 'f', status: 'completed', created_at: '' }]
    const mockResponse = { data: ocrList } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listContractOCRResults('c1')
    expect(request.get).toHaveBeenCalledWith('/contracts/c1/ocr-results')
    expect(result).toBe(ocrList)
  })

  it('listContractOCRResults 返回裸数组时直接透传', async () => {
    const ocrList = [{ id: 'o1', contract_id: 'c1', file_name: 'f', status: 'completed', created_at: '' }]
    vi.mocked(request.get).mockResolvedValue(ocrList as any)
    const result = await listContractOCRResults('c1')
    expect(result).toBe(ocrList)
  })

  it('applyContractOCRResult 调用 POST /contracts/:id/ocr-results/:rid/apply', async () => {
    const mockResponse = { data: { id: 'c1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await applyContractOCRResult('c1', 'o1')
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/ocr-results/o1/apply')
    expect(result).toBe(mockResponse)
  })

  // ===== 模板渲染 =====
  it('createContractFromTemplate 调用 POST /contract-templates/:id/create-contract 携带 variables', async () => {
    const mockResponse = { data: { id: 'c1', contract_no: 'CN1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const vars = { party_a: 'A' }
    const result = await createContractFromTemplate('t1', vars)
    expect(request.post).toHaveBeenCalledWith('/contract-templates/t1/create-contract', { variables: vars })
    expect(result).toBe(mockResponse)
  })

  it('listActiveTemplates 调用 GET /contract-templates/active 并解包', async () => {
    const templates = [{ id: 't1', name: 'T1' }]
    const mockResponse = { data: templates } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listActiveTemplates()
    expect(request.get).toHaveBeenCalledWith('/contract-templates/active')
    expect(result).toBe(templates)
  })

  it('listActiveTemplates 返回裸数组时透传', async () => {
    const templates = [{ id: 't1', name: 'T1' }]
    vi.mocked(request.get).mockResolvedValue(templates as any)
    const result = await listActiveTemplates()
    expect(result).toBe(templates)
  })

  // ===== 签署相关 =====
  it('getContractDetail 调用 GET /contracts/:id/detail 并返回 res.data', async () => {
    const contract = { id: 'c1' }
    const mockResponse = { data: contract } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContractDetail('c1')
    expect(request.get).toHaveBeenCalledWith('/contracts/c1/detail')
    expect(result).toBe(contract)
  })

  it('getContractDetail 在 detail 失败时降级调用 getContract', async () => {
    const contract = { id: 'c1' }
    vi.mocked(request.get)
      .mockRejectedValueOnce(new Error('not found'))
      .mockResolvedValueOnce({ data: contract } as any)
    const result = await getContractDetail('c1')
    expect(request.get).toHaveBeenNthCalledWith(1, '/contracts/c1/detail')
    expect(request.get).toHaveBeenNthCalledWith(2, '/contracts/c1')
    expect(result).toBe(contract)
  })

  it('getContractSignStatus 调用 GET /contracts/:id/sign/status', async () => {
    const signStatus = { contract_id: 'c1', status: 'signing', parties: [] }
    const mockResponse = { data: signStatus } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContractSignStatus('c1')
    expect(request.get).toHaveBeenCalledWith('/contracts/c1/sign/status')
    expect(result).toBe(signStatus)
  })

  it('listContractSignatures 调用 GET /contracts/:id/signatures 并解包 data', async () => {
    const sigs = [{ id: 's1', contract_id: 'c1', signatory_id: 'u1', signatory_name: 'n', signatory_role: 'r', sign_method: 'offline', status: 'signed', created_at: '' }]
    const mockResponse = { data: sigs } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listContractSignatures('c1')
    expect(request.get).toHaveBeenCalledWith('/contracts/c1/signatures')
    expect(result).toBe(sigs)
  })

  it('listContractSignatures 返回裸数组时透传', async () => {
    const sigs = [{ id: 's1', contract_id: 'c1', signatory_id: 'u1', signatory_name: 'n', signatory_role: 'r', sign_method: 'offline', status: 'signed', created_at: '' }]
    vi.mocked(request.get).mockResolvedValue(sigs as any)
    const result = await listContractSignatures('c1')
    expect(result).toBe(sigs)
  })

  it('startContractSign 调用 POST /contracts/:id/sign/start 携带 data', async () => {
    const mockResponse = { data: { contract_id: 'c1', status: 'signing', parties: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { sign_method: 'esign', sign_service: 'esign', parties: [{ signatory_id: 'u1', signatory_name: 'n', role: 'party_a' }] }
    const result = await startContractSign('c1', data)
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/sign/start', data)
    expect(result).toBe(mockResponse)
  })

  it('startContractSign 无 data 时传 {}', async () => {
    const mockResponse = { data: { contract_id: 'c1', status: 'signing', parties: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    await startContractSign('c1')
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/sign/start', {})
  })

  it('finishContractSign 调用 POST /contracts/:id/sign/finish 不传 signatureId 时 {}', async () => {
    const mockResponse = { data: { contract_id: 'c1', status: 'completed', parties: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await finishContractSign('c1')
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/sign/finish', {})
    expect(result).toBe(mockResponse)
  })

  it('finishContractSign 携带 signatureId 时传 { signature_id }', async () => {
    const mockResponse = { data: { contract_id: 'c1', status: 'completed', parties: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    await finishContractSign('c1', 's1')
    expect(request.post).toHaveBeenCalledWith('/contracts/c1/sign/finish', { signature_id: 's1' })
  })

  // ===== 归档相关 =====
  it('listArchives 调用 GET /contract-archives', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, status: 'active', keyword: 'k', contract_id: 'c1', year: 2026, fond_code: 'fc' }
    const result = await listArchives(params)
    expect(request.get).toHaveBeenCalledWith('/contract-archives', { params })
    expect(result).toBe(mockResponse)
  })

  it('getArchiveStats 调用 GET /contract-archives/stats 并返回 res.data', async () => {
    const stats = { total: 0, active: 0, destroyed: 0, by_format: {}, by_file_type: {} }
    const mockResponse = { data: stats } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getArchiveStats()
    expect(request.get).toHaveBeenCalledWith('/contract-archives/stats')
    expect(result).toBe(stats)
  })

  it('destroyArchive 调用 POST /contract-archives/:id/destroy 携带 reason', async () => {
    const mockResponse = { data: { id: 'a1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await destroyArchive('a1', '过期销毁')
    expect(request.post).toHaveBeenCalledWith('/contract-archives/a1/destroy', { reason: '过期销毁' })
    expect(result).toBe(mockResponse)
  })

  // ===== Stub/TODO 函数（不调用 request，返回固定值） =====
  it('previewContractReport 后端暂无端点，返回空字符串', async () => {
    const result = await previewContractReport('c1')
    expect(result).toBe('')
    expect(request.get).not.toHaveBeenCalled()
    expect(request.post).not.toHaveBeenCalled()
  })

  it('generateContractReport 后端暂无端点，返回空报告对象', async () => {
    const result = await generateContractReport('c1')
    expect(result).toEqual({
      data: {
        report_url: '',
        file_id: '',
        pdf_file_id: undefined,
        pdf_report_url: undefined,
      },
    })
    expect(request.get).not.toHaveBeenCalled()
    expect(request.post).not.toHaveBeenCalled()
  })

  it('listTemplateVars 返回空数组（stub）', async () => {
    const result = await listTemplateVars('t1')
    expect(result).toEqual([])
  })

  it('renderTemplate 返回空 html（stub）', async () => {
    const result = await renderTemplate('t1', { a: 'b' })
    expect(result).toEqual({ html: '', replaced: 0, unresolved: [] })
  })
})
