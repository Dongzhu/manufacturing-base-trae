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
  fetchPreview: vi.fn(),
}))

import request from './request'
import { fetchPreview } from './preview'
import {
  listFieldRecords,
  getFieldRecord,
  createFieldRecord,
  updateFieldRecord,
  deleteFieldRecord,
  confirmFieldRecord,
  reviseFieldRecord,
  listFieldDocuments,
  getFieldDocument,
  createFieldDocument,
  confirmFieldDocument,
  previewAcceptanceReport,
  generateAcceptanceReport,
} from './field'

describe('api/field', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listFieldRecords 调用 GET /field/:module 并传递 params', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { page: 1, page_size: 10, status: 'draft' }
    const result = await listFieldRecords('acceptances', params)

    expect(request.get).toHaveBeenCalledWith('/field/acceptances', { params })
    expect(result).toBe(mockResponse)
  })

  it('listFieldRecords 不传 params 时 params=undefined', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await listFieldRecords('acceptances')

    expect(request.get).toHaveBeenCalledWith('/field/acceptances', { params: undefined })
  })

  it('getFieldRecord 调用 GET /field/:module/:id', async () => {
    const mockResponse = { data: { id: 'r1', doc_no: 'D1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getFieldRecord('acceptances', 'r1')

    expect(request.get).toHaveBeenCalledWith('/field/acceptances/r1')
    expect(result).toBe(mockResponse)
  })

  it('createFieldRecord 调用 POST /field/:module 并传递 body', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const body = { doc_no: 'D1', remark: 'r' }
    const result = await createFieldRecord('acceptances', body)

    expect(request.post).toHaveBeenCalledWith('/field/acceptances', body)
    expect(result).toBe(mockResponse)
  })

  it('updateFieldRecord 调用 PUT /field/:module/:id 并传递 body', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)

    const body = { status: 'confirmed' }
    const result = await updateFieldRecord('acceptances', 'r1', body)

    expect(request.put).toHaveBeenCalledWith('/field/acceptances/r1', body)
    expect(result).toBe(mockResponse)
  })

  it('deleteFieldRecord 调用 DELETE /field/:module/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)

    const result = await deleteFieldRecord('acceptances', 'r1')

    expect(request.delete).toHaveBeenCalledWith('/field/acceptances/r1')
    expect(result).toBe(mockResponse)
  })

  it('confirmFieldRecord 调用 POST /field/:module/:id/confirm（无 body）', async () => {
    const mockResponse = { data: { id: 'r1', status: 'confirmed' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const result = await confirmFieldRecord('acceptances', 'r1')

    expect(request.post).toHaveBeenCalledWith('/field/acceptances/r1/confirm')
    expect(result).toBe(mockResponse)
  })

  it('reviseFieldRecord 调用 POST /field/:module/:id/revise 并传递 reason 包装', async () => {
    const mockResponse = { data: { id: 'r1', status: 'draft' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const result = await reviseFieldRecord('acceptances', 'r1', '错误录入')

    expect(request.post).toHaveBeenCalledWith('/field/acceptances/r1/revise', { reason: '错误录入' })
    expect(result).toBe(mockResponse)
  })

  it('reviseFieldRecord 不传 reason 时传递 { reason: undefined }', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    await reviseFieldRecord('acceptances', 'r1')

    expect(request.post).toHaveBeenCalledWith('/field/acceptances/r1/revise', { reason: undefined })
  })

  it('listFieldDocuments 是 listFieldRecords 的别名', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await listFieldDocuments('acceptances')

    expect(request.get).toHaveBeenCalledWith('/field/acceptances', { params: undefined })
  })

  it('getFieldDocument 是 getFieldRecord 的别名', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await getFieldDocument('acceptances', 'r1')

    expect(request.get).toHaveBeenCalledWith('/field/acceptances/r1')
  })

  it('createFieldDocument 是 createFieldRecord 的别名', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    await createFieldDocument('acceptances', { doc_no: 'D1' })

    expect(request.post).toHaveBeenCalledWith('/field/acceptances', { doc_no: 'D1' })
  })

  it('confirmFieldDocument 是 confirmFieldRecord 的别名', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    await confirmFieldDocument('acceptances', 'r1')

    expect(request.post).toHaveBeenCalledWith('/field/acceptances/r1/confirm')
  })

  it('previewAcceptanceReport 调用 fetchPreview(/field/acceptances/:id/preview-report)', async () => {
    vi.mocked(fetchPreview).mockResolvedValue('<html>preview</html>')

    const result = await previewAcceptanceReport('r1')

    expect(fetchPreview).toHaveBeenCalledWith('/field/acceptances/r1/preview-report')
    expect(result).toBe('<html>preview</html>')
  })

  it('generateAcceptanceReport 调用 POST /field/acceptances/:id/generate-report', async () => {
    const mockResponse = { data: { report_url: '/r.pdf', file_id: 'f1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const result = await generateAcceptanceReport('r1')

    expect(request.post).toHaveBeenCalledWith('/field/acceptances/r1/generate-report')
    expect(result).toBe(mockResponse)
  })
})
