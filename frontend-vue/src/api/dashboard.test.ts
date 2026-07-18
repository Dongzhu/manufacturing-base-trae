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
import { getDashboardSummary } from './dashboard'

describe('api/dashboard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getDashboardSummary 调用 GET /dashboard/summary 并传递 params', async () => {
    const mockResponse = { data: { projects: 5, contracts: 3 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { project_id: 'p1', range: '30d' }
    const result = await getDashboardSummary(params)

    expect(request.get).toHaveBeenCalledWith('/dashboard/summary', { params })
    expect(result).toBe(mockResponse)
  })

  it('getDashboardSummary 不传参数时 params=undefined', async () => {
    const mockResponse = { data: { projects: 0 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getDashboardSummary()

    expect(request.get).toHaveBeenCalledWith('/dashboard/summary', { params: undefined })
    expect(result).toBe(mockResponse)
  })
})
