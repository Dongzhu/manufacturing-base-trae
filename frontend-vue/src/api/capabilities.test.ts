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
import { listEntityCapabilities, getEntityCapabilityApi } from './capabilities'

describe('api/capabilities', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listEntityCapabilities 调用 GET /capabilities/entities', async () => {
    const mockResponse = { data: [{ key: 'project', label: '项目' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listEntityCapabilities()

    expect(request.get).toHaveBeenCalledWith('/capabilities/entities')
    expect(result).toBe(mockResponse)
  })

  it('getEntityCapabilityApi 调用 GET /capabilities/entities/:key', async () => {
    const mockResponse = { data: { key: 'project', label: '项目' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getEntityCapabilityApi('project')

    expect(request.get).toHaveBeenCalledWith('/capabilities/entities/project')
    expect(result).toBe(mockResponse)
  })
})
