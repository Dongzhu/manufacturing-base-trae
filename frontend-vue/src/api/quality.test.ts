import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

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
  listTemplates,
  createQualityTemplate,
  updateQualityTemplate,
  deleteQualityTemplate,
  listInspections,
  createInspection,
  getInspection,
  submitInspection,
  deleteInspection,
  updateInspection,
  reviseInspection,
  generateReport,
  batchGenerateReports,
  batchExportReportsZip,
  previewReport,
  parseSchema,
  parseMeasurements,
  renderReport,
} from './quality'

describe('api/quality', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // node 环境（api 测试）下没有 localStorage，给 fetch-based 函数提供默认 mock
    vi.stubGlobal('localStorage', {
      getItem: vi.fn(() => null),
      setItem: vi.fn(),
      removeItem: vi.fn(),
    } as any)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  // ===== Template =====
  it('listTemplates 调用 GET /quality/templates 携带 type 参数', async () => {
    const mockResponse = { data: [{ id: 't1' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await listTemplates('incoming')
    expect(request.get).toHaveBeenCalledWith('/quality/templates', { params: { type: 'incoming' } })
    expect(result).toBe(mockResponse)
  })

  it('listTemplates 无 type 时传 undefined', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    await listTemplates()
    expect(request.get).toHaveBeenCalledWith('/quality/templates', { params: { type: undefined } })
  })

  it('createQualityTemplate 调用 POST /quality/templates 携带 body', async () => {
    const mockResponse = { data: { id: 't1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { template_code: 'c', template_name: 'n', template_type: 'incoming', schema_definition: { fields: [] } }
    const result = await createQualityTemplate(data)
    expect(request.post).toHaveBeenCalledWith('/quality/templates', data)
    expect(result).toBe(mockResponse)
  })

  it('updateQualityTemplate 调用 PUT /quality/templates/:id', async () => {
    const mockResponse = { data: { id: 't1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { template_code: 'c', template_name: 'n', template_type: 'incoming', schema_definition: { fields: [] } }
    const result = await updateQualityTemplate('t1', data)
    expect(request.put).toHaveBeenCalledWith('/quality/templates/t1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteQualityTemplate 调用 DELETE /quality/templates/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteQualityTemplate('t1')
    expect(request.delete).toHaveBeenCalledWith('/quality/templates/t1')
    expect(result).toBe(mockResponse)
  })

  // ===== Inspection =====
  it('listInspections 调用 GET /quality/inspections', async () => {
    const mockResponse = { data: { items: [], total: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const params = { page: 1, page_size: 10, inspection_type: 'incoming', result: 'pass', project_id: 'p1', batch_id: 'b1', correlation_id: 'c1' }
    const result = await listInspections(params)
    expect(request.get).toHaveBeenCalledWith('/quality/inspections', { params })
    expect(result).toBe(mockResponse)
  })

  it('createInspection 调用 POST /quality/inspections 携带 body', async () => {
    const mockResponse = { data: { id: 'i1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { inspection_type: 'incoming', source_type: 'purchase_order', source_id: 'po1' }
    const result = await createInspection(data)
    expect(request.post).toHaveBeenCalledWith('/quality/inspections', data)
    expect(result).toBe(mockResponse)
  })

  it('getInspection 调用 GET /quality/inspections/:id', async () => {
    const mockResponse = { data: { id: 'i1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)
    const result = await getInspection('i1')
    expect(request.get).toHaveBeenCalledWith('/quality/inspections/i1')
    expect(result).toBe(mockResponse)
  })

  it('submitInspection 调用 POST /quality/inspections/:id/submit 携带 body', async () => {
    const mockResponse = { data: { id: 'i1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const data = { measurements: { v: 1 }, remark: 'r' }
    const result = await submitInspection('i1', data)
    expect(request.post).toHaveBeenCalledWith('/quality/inspections/i1/submit', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteInspection 调用 DELETE /quality/inspections/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)
    const result = await deleteInspection('i1')
    expect(request.delete).toHaveBeenCalledWith('/quality/inspections/i1')
    expect(result).toBe(mockResponse)
  })

  it('updateInspection 调用 PUT /quality/inspections/:id', async () => {
    const mockResponse = { data: { id: 'i1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)
    const data = { measurements: { v: 2 }, remark: 'r2' }
    const result = await updateInspection('i1', data)
    expect(request.put).toHaveBeenCalledWith('/quality/inspections/i1', data)
    expect(result).toBe(mockResponse)
  })

  it('reviseInspection 调用 POST /quality/inspections/:id/revise 携带 reason', async () => {
    const mockResponse = { data: { id: 'i1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await reviseInspection('i1', '数据错误')
    expect(request.post).toHaveBeenCalledWith('/quality/inspections/i1/revise', { reason: '数据错误' })
    expect(result).toBe(mockResponse)
  })

  it('generateReport 调用 POST /quality/inspections/:id/generate-report', async () => {
    const mockResponse = { data: { html: '<h></h>', file_id: 'f', file_no: 'FN', report_url: 'u' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const result = await generateReport('i1')
    expect(request.post).toHaveBeenCalledWith('/quality/inspections/i1/generate-report')
    expect(result).toBe(mockResponse)
  })

  it('batchGenerateReports 调用 POST /quality/inspections/batch-generate-reports 携带 ids', async () => {
    const mockResponse = { data: { total: 2, success: 2, failed: 0, items: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)
    const ids = ['i1', 'i2']
    const result = await batchGenerateReports(ids)
    expect(request.post).toHaveBeenCalledWith('/quality/inspections/batch-generate-reports', { ids })
    expect(result).toBe(mockResponse)
  })

  it('previewReport 调用 fetchPreview /quality/inspections/:id/preview-report', async () => {
    const { fetchPreview } = await import('./preview')
    const result = await previewReport('i1')
    expect(fetchPreview).toHaveBeenCalledWith('/quality/inspections/i1/preview-report')
    expect(result).toBe('<html></html>')
  })

  // ===== batchExportReportsZip（使用 fetch 而非 request） =====
  it('batchExportReportsZip 调用 fetch POST /quality/inspections/batch-export-reports 携带 ids', async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200 } as any)
    vi.stubGlobal('fetch', fetchMock)
    const result = await batchExportReportsZip(['i1', 'i2'])
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toContain('/quality/inspections/batch-export-reports')
    expect(init.method).toBe('POST')
    expect(init.body).toBe(JSON.stringify({ ids: ['i1', 'i2'] }))
    expect(result).toEqual({ ok: true, status: 200 })
    vi.unstubAllGlobals()
  })

  it('batchExportReportsZip 携带 token 时注入 Authorization 头', async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true } as any)
    vi.stubGlobal('fetch', fetchMock)
    vi.stubGlobal('localStorage', {
      getItem: vi.fn((k: string) => (k === 'access_token' ? 'tok-1' : null)),
      setItem: vi.fn(),
      removeItem: vi.fn(),
    } as any)
    await batchExportReportsZip(['i1'])
    const init = fetchMock.mock.calls[0][1]
    expect(init.headers.Authorization).toBe('Bearer tok-1')
    vi.unstubAllGlobals()
  })

  // ===== renderReport（使用 fetch 而非 request） =====
  it('renderReport 默认 html 格式调用 fetch POST /quality/inspections/:id/render-report', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      headers: { get: (h: string) => (h === 'content-type' ? 'text/html' : null) },
      text: () => Promise.resolve('<html>report</html>'),
      blob: () => Promise.resolve(new Blob()),
    } as any)
    vi.stubGlobal('fetch', fetchMock)
    const result = await renderReport('i1')
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toContain('/quality/inspections/i1/render-report')
    expect(init.method).toBe('POST')
    expect(init.body).toBe(JSON.stringify({ format: 'html' }))
    expect(result).toBe('<html>report</html>')
    vi.unstubAllGlobals()
  })

  it('renderReport pdf 格式返回 Blob', async () => {
    const blob = new Blob(['pdf'], { type: 'application/pdf' })
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      headers: { get: () => 'application/pdf' },
      text: () => Promise.resolve(''),
      blob: () => Promise.resolve(blob),
    } as any)
    vi.stubGlobal('fetch', fetchMock)
    const result = await renderReport('i1', 'pdf', { theme: 'dark' })
    const init = fetchMock.mock.calls[0][1]
    expect(init.body).toBe(JSON.stringify({ format: 'pdf', theme: 'dark' }))
    expect(result).toBe(blob)
    vi.unstubAllGlobals()
  })

  it('renderReport 非 ok 抛出错误', async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: false, status: 500 } as any)
    vi.stubGlobal('fetch', fetchMock)
    await expect(renderReport('i1')).rejects.toThrow(/报告渲染失败: 500/)
    vi.unstubAllGlobals()
  })

  // ===== parseSchema（纯函数） =====
  it('parseSchema 无 schema_definition 返回 null', () => {
    expect(parseSchema(undefined)).toBe(null)
    expect(parseSchema({} as any)).toBe(null)
  })

  it('parseSchema 对象形式直接返回', () => {
    const tpl = { schema_definition: { fields: [{ key: 'k', type: 'string' }] } } as any
    expect(parseSchema(tpl)).toEqual({ fields: [{ key: 'k', type: 'string' }] })
  })

  it('parseSchema 字符串形式 JSON.parse', () => {
    const tpl = { schema_definition: '{"fields":[{"key":"k","type":"number"}]}' } as any
    expect(parseSchema(tpl)).toEqual({ fields: [{ key: 'k', type: 'number' }] })
  })

  it('parseSchema 无效 JSON 返回 null', () => {
    const tpl = { schema_definition: '{invalid json' } as any
    expect(parseSchema(tpl)).toBe(null)
  })

  // ===== parseMeasurements（纯函数） =====
  it('parseMeasurements 无 measurements 返回 {}', () => {
    expect(parseMeasurements({} as any)).toEqual({})
    expect(parseMeasurements({ measurements: undefined } as any)).toEqual({})
  })

  it('parseMeasurements 对象形式直接返回', () => {
    const insp = { measurements: { v: 1 } } as any
    expect(parseMeasurements(insp)).toEqual({ v: 1 })
  })

  it('parseMeasurements 字符串形式 JSON.parse', () => {
    const insp = { measurements: '{"v":2}' } as any
    expect(parseMeasurements(insp)).toEqual({ v: 2 })
  })

  it('parseMeasurements 无效 JSON 返回 {}', () => {
    const insp = { measurements: '{invalid' } as any
    expect(parseMeasurements(insp)).toEqual({})
  })
})
