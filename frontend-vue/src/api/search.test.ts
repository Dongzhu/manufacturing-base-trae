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
import { globalSearch, quickSearch } from './search'

describe('api/search', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('globalSearch 空字符串不调用 request.get 并返回空结果', async () => {
    const result = await globalSearch('')

    expect(request.get).not.toHaveBeenCalled()
    expect(result).toEqual({ keyword: '', exact: false, groups: {}, items: [], total: 0 })
  })

  it('globalSearch 空白字符串不调用 request.get 并返回空结果', async () => {
    const result = await globalSearch('   ')

    expect(request.get).not.toHaveBeenCalled()
    expect(result).toEqual({ keyword: '', exact: false, groups: {}, items: [], total: 0 })
  })

  it('globalSearch 调用 GET /search/global 仅带 query 参数（默认 options）', async () => {
    const mockResponse = {
      keyword: 'foo',
      exact: false,
      groups: {},
      items: [],
      total: 0,
    } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await globalSearch('foo')

    expect(request.get).toHaveBeenCalledWith('/search/global', {
      params: { query: 'foo' },
    })
    expect(result).toBe(mockResponse)
  })

  it('globalSearch 传递完整 options 时构造 correct params', async () => {
    const mockResponse = {
      keyword: 'foo',
      exact: true,
      groups: {},
      items: [],
      total: 0,
    } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await globalSearch('foo', {
      exact: true,
      types: ['project', 'contract'],
      field: 'code',
      limit: 5,
    })

    expect(request.get).toHaveBeenCalledWith('/search/global', {
      params: { query: 'foo', exact: '1', types: 'project,contract', field: 'code', limit: '5' },
    })
    expect(result).toBe(mockResponse)
  })

  it('globalSearch trim query 后传递', async () => {
    const mockResponse = { keyword: 'foo', exact: false, groups: {}, items: [], total: 0 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await globalSearch('  foo  ')

    expect(request.get).toHaveBeenCalledWith('/search/global', {
      params: { query: 'foo' },
    })
  })

  it('globalSearch limit=0 不传递 limit 参数', async () => {
    const mockResponse = { keyword: 'foo', exact: false, groups: {}, items: [], total: 0 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await globalSearch('foo', { limit: 0 })

    expect(request.get).toHaveBeenCalledWith('/search/global', {
      params: { query: 'foo' },
    })
  })

  it('globalSearch 空 types 数组不传递 types 参数', async () => {
    const mockResponse = { keyword: 'foo', exact: false, groups: {}, items: [], total: 0 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await globalSearch('foo', { types: [] })

    expect(request.get).toHaveBeenCalledWith('/search/global', {
      params: { query: 'foo' },
    })
  })

  it('quickSearch 空字符串不调用 request.get 并返回空数组', async () => {
    const result = await quickSearch('')

    expect(request.get).not.toHaveBeenCalled()
    expect(result).toEqual([])
  })

  it('quickSearch 空白字符串不调用 request.get 并返回空数组', async () => {
    const result = await quickSearch('   ')

    expect(request.get).not.toHaveBeenCalled()
    expect(result).toEqual([])
  })

  it('quickSearch 调用 GET /search/quick 并返回 data.items', async () => {
    const items = [{ type: 'project', id: '1', title: 'T1' }]
    const mockResponse = { items, total: 1 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await quickSearch('foo')

    expect(request.get).toHaveBeenCalledWith('/search/quick', {
      params: { query: 'foo' },
    })
    expect(result).toBe(items)
  })

  it('quickSearch 当 response 无 items 时返回空数组', async () => {
    const mockResponse = {} as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await quickSearch('foo')

    expect(request.get).toHaveBeenCalledWith('/search/quick', {
      params: { query: 'foo' },
    })
    expect(result).toEqual([])
  })

  it('quickSearch 传递完整 options 构造 correct params', async () => {
    const mockResponse = { items: [], total: 0 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await quickSearch('foo', { exact: true, types: ['batch'], field: 'code', limit: 8 })

    expect(request.get).toHaveBeenCalledWith('/search/quick', {
      params: { query: 'foo', exact: '1', types: 'batch', field: 'code', limit: '8' },
    })
  })

  it('quickSearch trim query 后传递', async () => {
    const mockResponse = { items: [], total: 0 } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await quickSearch('  foo  ')

    expect(request.get).toHaveBeenCalledWith('/search/quick', {
      params: { query: 'foo' },
    })
  })
})
