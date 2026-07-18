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
import { getTraceGraph, getTraceLinks, getTraceTimeline } from './traceability'

describe('api/traceability', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getTraceGraph 调用 GET /traceability/graph 并传递 correlation_id 参数', async () => {
    const mockResponse = { data: { correlation_id: 'c1', nodes: [], edges: [] } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getTraceGraph('c1')

    expect(request.get).toHaveBeenCalledWith('/traceability/graph', {
      params: { correlation_id: 'c1' },
    })
    expect(result).toBe(mockResponse)
  })

  it('getTraceLinks 调用 GET /traceability/links 并传递 correlation_id 参数', async () => {
    const mockResponse = { data: { correlation_id: 'c1', links: [] } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getTraceLinks('c1')

    expect(request.get).toHaveBeenCalledWith('/traceability/links', {
      params: { correlation_id: 'c1' },
    })
    expect(result).toBe(mockResponse)
  })

  it('getTraceTimeline 调用 GET /traceability/timeline 并传递 correlation_id 参数', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getTraceTimeline('c1')

    expect(request.get).toHaveBeenCalledWith('/traceability/timeline', {
      params: { correlation_id: 'c1' },
    })
    expect(result).toBe(mockResponse)
  })
})
