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
import { uploadFile, listFiles, getFileDownloadUrl, extractOCR } from './files'

describe('api/files', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('uploadFile 调用 POST /files/upload 并传递 FormData（含 file/entity_type/entity_id）', async () => {
    const mockResponse = { data: { id: 'f1', file_no: 'F1', original_name: 'a.txt' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const file = new File(['content'], 'a.txt', { type: 'text/plain' })
    const result = await uploadFile({ file, entity_type: 'project', entity_id: 'p1' })

    expect(request.post).toHaveBeenCalledTimes(1)
    const [url, body, config] = vi.mocked(request.post).mock.calls[0]
    expect(url).toBe('/files/upload')
    expect(body).toBeInstanceOf(FormData)
    expect((body as FormData).get('file')).toBe(file)
    expect((body as FormData).get('entity_type')).toBe('project')
    expect((body as FormData).get('entity_id')).toBe('p1')
    expect((body as FormData).get('category')).toBeNull()
    expect(config).toEqual({ headers: { 'Content-Type': 'multipart/form-data' } })
    expect(result).toBe(mockResponse)
  })

  it('uploadFile 传递 category 时附加到 FormData', async () => {
    const mockResponse = { data: { id: 'f1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const file = new File(['content'], 'a.txt', { type: 'text/plain' })
    await uploadFile({ file, entity_type: 'project', entity_id: 'p1', category: 'doc' })

    const [, body] = vi.mocked(request.post).mock.calls[0]
    expect((body as FormData).get('category')).toBe('doc')
  })

  it('listFiles 调用 GET /files 并传递 entity_type / entity_id 参数', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listFiles('project', 'p1')

    expect(request.get).toHaveBeenCalledWith('/files', {
      params: { entity_type: 'project', entity_id: 'p1' },
    })
    expect(result).toBe(mockResponse)
  })

  it('getFileDownloadUrl 返回 /files/:id/download 完整 URL（默认 base）', () => {
    const url = getFileDownloadUrl('f1')
    // 默认 base 为 '/api/v1'（VITE_API_BASE_URL 未设置时）
    expect(url).toBe('/api/v1/files/f1/download')
  })

  it('extractOCR 调用 POST /ocr/extract 并传递 FormData（仅 file）', async () => {
    const mockResponse = { data: { confidence: 0.9, raw_text: 'txt' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const file = new File(['content'], 'img.png', { type: 'image/png' })
    const result = await extractOCR(file)

    expect(request.post).toHaveBeenCalledTimes(1)
    const [url, body, config] = vi.mocked(request.post).mock.calls[0]
    expect(url).toBe('/ocr/extract')
    expect(body).toBeInstanceOf(FormData)
    expect((body as FormData).get('file')).toBe(file)
    expect(config).toEqual({ headers: { 'Content-Type': 'multipart/form-data' } })
    expect(result).toBe(mockResponse)
  })
})
