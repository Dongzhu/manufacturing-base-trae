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
import { listApprovalRecords } from './approval'

describe('api/approval', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listApprovalRecords 调用 GET /approvals 并传递 entity_type 与 entity_id', async () => {
    const mockResponse = {
      data: [
        {
          id: '1',
          entity_type: 'quality_report',
          entity_id: 'r1',
          action: 'approve',
          from_status: 'draft',
          to_status: 'approved',
          actor_id: 'u1',
          created_at: '2026-01-01',
        },
      ],
    }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listApprovalRecords('quality_report', 'r1')

    expect(request.get).toHaveBeenCalledWith('/approvals', {
      params: { entity_type: 'quality_report', entity_id: 'r1' },
    })
    expect(result).toBe(mockResponse)
  })
})
