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
  listContractTemplates,
  getContractTemplate,
  createContractTemplate,
  updateContractTemplate,
  approveContractTemplate,
  deleteContractTemplate,
  generateContractFromTemplate,
  listContractVersions,
  getCurrentVersion,
  createContractVersion,
  listContractClauses,
  getContractClause,
  createContractClause,
  updateContractClause,
  approveContractClause,
  listContractOriginals,
  getContractOriginal,
  createContractOriginal,
  archiveContractOriginal,
  createContractApprovalFlow,
  processApprovalStep,
} from './contractExtension'

describe('api/contractExtension', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ===== 合同模板 API =====
  it('listContractTemplates 调用 GET /contract-templates', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k', status: 'active' }
    const result = await listContractTemplates(params)
    expect(request.get).toHaveBeenCalledWith('/contract-templates', { params })
    expect(result).toBe(mockResponse)
  })

  it('getContractTemplate 调用 GET /contract-templates/:id', async () => {
    const mockResponse = { id: 't1', template_code: 'c' } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContractTemplate('t1')
    expect(request.get).toHaveBeenCalledWith('/contract-templates/t1')
    expect(result).toBe(mockResponse)
  })

  it('createContractTemplate 调用 POST /contract-templates 携带 body', async () => {
    const mockResponse = { data: { id: 't1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { template_code: 'c', template_name: 'n', contract_type: 'purchase', template_content: 'tc' }
    const result = await createContractTemplate(data)
    expect(request.post).toHaveBeenCalledWith('/contract-templates', data)
    expect(result).toBe(mockResponse)
  })

  it('updateContractTemplate 调用 PUT /contract-templates/:id', async () => {
    const mockResponse = { data: { id: 't1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { template_name: 'n2' }
    const result = await updateContractTemplate('t1', data)
    expect(request.put).toHaveBeenCalledWith('/contract-templates/t1', data)
    expect(result).toBe(mockResponse)
  })

  it('approveContractTemplate 调用 POST /contract-templates/:id/approve 携带 data', async () => {
    const mockResponse = { data: { id: 't1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { status: 'approved' }
    const result = await approveContractTemplate('t1', data)
    expect(request.post).toHaveBeenCalledWith('/contract-templates/t1/approve', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteContractTemplate 调用 DELETE /contract-templates/:id', async () => {
    const mockResponse = { data: { deleted: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteContractTemplate('t1')
    expect(request.delete).toHaveBeenCalledWith('/contract-templates/t1')
    expect(result).toBe(mockResponse)
  })

  it('generateContractFromTemplate 调用 POST /contract-templates/:id/generate 携带 body', async () => {
    const mockResponse = { data: { id: 'c1', contract_no: 'CN1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { title: 't', correlation_id: 'cor1', variables: { a: 'b' } }
    const result = await generateContractFromTemplate('t1', data)
    expect(request.post).toHaveBeenCalledWith('/contract-templates/t1/generate', data)
    expect(result).toBe(mockResponse)
  })

  // ===== 合同版本 API =====
  it('listContractVersions 调用 GET /contract-versions', async () => {
    const mockResponse = { data: [{ id: 'v1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { contract_id: 'c1' }
    const result = await listContractVersions(params)
    expect(request.get).toHaveBeenCalledWith('/contract-versions', { params })
    expect(result).toBe(mockResponse)
  })

  it('getCurrentVersion 调用 GET /contract-versions/:id/current', async () => {
    const mockResponse = { data: { id: 'v1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getCurrentVersion('c1')
    expect(request.get).toHaveBeenCalledWith('/contract-versions/c1/current')
    expect(result).toBe(mockResponse)
  })

  it('createContractVersion 调用 POST /contract-versions 携带 body', async () => {
    const mockResponse = { data: { id: 'v1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { contract_id: 'c1', version_content: 'vc', change_summary: 'cs', changes: [{ field_name: 'f', old_value: 'a', new_value: 'b' }] }
    const result = await createContractVersion(data)
    expect(request.post).toHaveBeenCalledWith('/contract-versions', data)
    expect(result).toBe(mockResponse)
  })

  // ===== 合同条款库 API =====
  it('listContractClauses 调用 GET /contract-clauses', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, search: 'k', clause_category: 'payment', is_active: true }
    const result = await listContractClauses(params)
    expect(request.get).toHaveBeenCalledWith('/contract-clauses', { params })
    expect(result).toBe(mockResponse)
  })

  it('getContractClause 调用 GET /contract-clauses/:id', async () => {
    const mockResponse = { data: { id: 'cl1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContractClause('cl1')
    expect(request.get).toHaveBeenCalledWith('/contract-clauses/cl1')
    expect(result).toBe(mockResponse)
  })

  it('createContractClause 调用 POST /contract-clauses 携带 body', async () => {
    const mockResponse = { data: { id: 'cl1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { clause_code: 'cc', clause_name: 'n', clause_category: 'payment', clause_content: 'c' }
    const result = await createContractClause(data)
    expect(request.post).toHaveBeenCalledWith('/contract-clauses', data)
    expect(result).toBe(mockResponse)
  })

  it('updateContractClause 调用 PUT /contract-clauses/:id', async () => {
    const mockResponse = { data: { id: 'cl1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { clause_name: 'n2' }
    const result = await updateContractClause('cl1', data)
    expect(request.put).toHaveBeenCalledWith('/contract-clauses/cl1', data)
    expect(result).toBe(mockResponse)
  })

  it('approveContractClause 调用 POST /contract-clauses/:id/approve', async () => {
    const mockResponse = { data: { id: 'cl1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await approveContractClause('cl1')
    expect(request.post).toHaveBeenCalledWith('/contract-clauses/cl1/approve')
    expect(result).toBe(mockResponse)
  })

  // ===== 合同原件 API =====
  it('listContractOriginals 调用 GET /contract-originals', async () => {
    const mockResponse = { data: [{ id: 'o1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { contract_id: 'c1' }
    const result = await listContractOriginals(params)
    expect(request.get).toHaveBeenCalledWith('/contract-originals', { params })
    expect(result).toBe(mockResponse)
  })

  it('getContractOriginal 调用 GET /contract-originals/:id', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getContractOriginal('o1')
    expect(request.get).toHaveBeenCalledWith('/contract-originals/o1')
    expect(result).toBe(mockResponse)
  })

  it('createContractOriginal 调用 POST /contract-originals 携带 body', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { contract_id: 'c1', scan_quality: 'high', is_signed: false }
    const result = await createContractOriginal(data)
    expect(request.post).toHaveBeenCalledWith('/contract-originals', data)
    expect(result).toBe(mockResponse)
  })

  it('archiveContractOriginal 调用 POST /contract-originals/:id/archive 携带 body', async () => {
    const mockResponse = { data: { id: 'o1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { archived_by: 'u1', archive_location: 'loc' }
    const result = await archiveContractOriginal('o1', data)
    expect(request.post).toHaveBeenCalledWith('/contract-originals/o1/archive', data)
    expect(result).toBe(mockResponse)
  })

  // ===== 合同审批流 API =====
  it('createContractApprovalFlow 调用 POST /contract-flows 携带 body', async () => {
    const mockResponse = { data: { id: 'f1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { contract_id: 'c1', flow_type: 'internal', total_steps: 2, steps: [{ step_name: 's1', approver_type: 'user' }] }
    const result = await createContractApprovalFlow(data)
    expect(request.post).toHaveBeenCalledWith('/contract-flows', data)
    expect(result).toBe(mockResponse)
  })

  it('processApprovalStep 调用 POST /contract-flows/:id/process-step 携带 body', async () => {
    const mockResponse = { data: { id: 'f1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { action: 'approve', comment: 'ok' }
    const result = await processApprovalStep('f1', data)
    expect(request.post).toHaveBeenCalledWith('/contract-flows/f1/process-step', data)
    expect(result).toBe(mockResponse)
  })
})
