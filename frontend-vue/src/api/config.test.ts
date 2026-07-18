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
import { getNavigationMenus, getProcessFlows } from './config'
import type { NavigationMenuItem, ProcessFlowConfig } from './config'

describe('api/config', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getNavigationMenus 调用 GET /config/navigation', async () => {
    const mockResponse: NavigationMenuItem[] = [
      {
        id: '1',
        code: 'home',
        name: '首页',
        sortOrder: 1,
        isGroup: false,
        isActive: true,
      },
    ]
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await getNavigationMenus()

    expect(request.get).toHaveBeenCalledWith('/config/navigation')
    expect(result).toBe(mockResponse)
  })

  it('getProcessFlows 调用 GET /config/process-flows', async () => {
    const mockResponse: ProcessFlowConfig[] = [
      {
        id: '1',
        flow_key: 'default',
        flow_name: '默认流程',
        flow_type: 'standard',
        stages: '[]',
        transitions: '[]',
        is_default: true,
        is_active: true,
      },
    ]
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await getProcessFlows()

    expect(request.get).toHaveBeenCalledWith('/config/process-flows')
    expect(result).toBe(mockResponse)
  })
})
