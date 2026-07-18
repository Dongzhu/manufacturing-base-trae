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
import { listDataEntities, exportEntity, importEntity } from './dataio'

// node 环境没有 localStorage，注入内存版
const localStorageMock = (() => {
  let store: Record<string, string> = {}
  return {
    getItem: vi.fn((k: string) => store[k] ?? null),
    setItem: vi.fn((k: string, v: string) => { store[k] = v }),
    removeItem: vi.fn((k: string) => { delete store[k] }),
    clear: vi.fn(() => { store = {} }),
    reset: () => { store = {} },
  }
})()
vi.stubGlobal('localStorage', localStorageMock)

describe('api/dataio', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock.reset()
  })

  it('listDataEntities 调用 GET /data/entities', async () => {
    const mockResponse = { data: [{ key: 'project', label: '项目', exportable: true, importable: true, columns: [] }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listDataEntities()

    expect(request.get).toHaveBeenCalledWith('/data/entities')
    expect(result).toBe(mockResponse)
  })

  it('exportEntity 默认 csv 调用 fetch /data/export/:entity?format=csv', async () => {
    const mockFetchResponse = { ok: true } as any
    const fetchSpy = vi.fn().mockResolvedValue(mockFetchResponse)
    vi.stubGlobal('fetch', fetchSpy)

    const result = await exportEntity('project')

    expect(fetchSpy).toHaveBeenCalledTimes(1)
    const [url, init] = fetchSpy.mock.calls[0]
    expect(url).toContain('/data/export/project')
    expect(url).toContain('format=csv')
    expect(init).toEqual({ headers: {} })
    expect(result).toBe(mockFetchResponse)
  })

  it('exportEntity 传递 format 与附加 params', async () => {
    const mockFetchResponse = { ok: true } as any
    const fetchSpy = vi.fn().mockResolvedValue(mockFetchResponse)
    vi.stubGlobal('fetch', fetchSpy)

    await exportEntity('contract', 'xlsx', { status: 'active' })

    const [url] = fetchSpy.mock.calls[0]
    expect(url).toContain('/data/export/contract')
    expect(url).toContain('format=xlsx')
    expect(url).toContain('status=active')
  })

  it('exportEntity 携带 token 时设置 Authorization 头', async () => {
    const mockFetchResponse = { ok: true } as any
    const fetchSpy = vi.fn().mockResolvedValue(mockFetchResponse)
    vi.stubGlobal('fetch', fetchSpy)

    // localStorage 在 setup.ts 中已注入内存版
    localStorage.setItem('access_token', 'tok-123')

    await exportEntity('project', 'json')

    const [, init] = fetchSpy.mock.calls[0]
    expect(init.headers).toEqual({ Authorization: 'Bearer tok-123' })
  })

  it('importEntity 调用 POST /data/import/:entity 并传递 FormData', async () => {
    const mockResponse = { data: { operation_id: 'op1', total_rows: 10, success_rows: 9, failed_rows: 1, errors: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const file = new File(['content'], 'test.csv', { type: 'text/csv' })
    const result = await importEntity('project', file)

    expect(request.post).toHaveBeenCalledTimes(1)
    const [url, body, config] = vi.mocked(request.post).mock.calls[0]
    expect(url).toBe('/data/import/project')
    expect(body).toBeInstanceOf(FormData)
    expect((body as FormData).get('file')).toBe(file)
    expect(config).toEqual({ headers: { 'Content-Type': 'multipart/form-data' } })
    expect(result).toBe(mockResponse)
  })
})
