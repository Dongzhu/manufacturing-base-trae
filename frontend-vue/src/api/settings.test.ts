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
import { listSettings, updateSettings } from './settings'

describe('api/settings', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listSettings 调用 GET /settings', async () => {
    const mockResponse = {
      data: [
        {
          id: '1',
          key: 'report_prefix',
          value: 'RPT',
          label: '报告前缀',
          category: 'numbering',
          value_type: 'string',
        },
      ],
    }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listSettings()

    expect(request.get).toHaveBeenCalledWith('/settings')
    expect(result).toBe(mockResponse)
  })

  it('updateSettings 调用 PUT /settings 并以 { settings } 包裹 body', async () => {
    const mockResponse = {
      data: [
        {
          id: '1',
          key: 'report_prefix',
          value: 'NEW',
          label: '报告前缀',
          category: 'numbering',
          value_type: 'string',
        },
      ],
    }
    vi.mocked(request.put).mockResolvedValue(mockResponse as any)
    const settings = { report_prefix: 'NEW', notify_email: 'on' }

    const result = await updateSettings(settings)

    expect(request.put).toHaveBeenCalledWith('/settings', { settings })
    expect(result).toBe(mockResponse)
  })
})
