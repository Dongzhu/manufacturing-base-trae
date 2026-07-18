import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('./request', () => {
  const fns = {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  }
  return { default: fns, request: fns }
})

import { request } from './request'
import { listRoles, updateUserRoles } from './rbac'

describe('api/rbac', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listRoles 调用 GET /auth/roles', async () => {
    const mockResponse = { data: [{ id: 'r1', name: 'Admin', description: '管理员' }] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listRoles()

    expect(request.get).toHaveBeenCalledWith('/auth/roles')
    expect(result).toBe(mockResponse)
  })

  it('updateUserRoles 调用 PUT /auth/users/:userId 并传递 role_ids body', async () => {
    const mockResponse = {
      data: {
        user: { id: 'u1', username: 'alice', display_name: 'Alice', is_active: true, roles: ['r1'] },
        session_refresh_needed: true,
      },
    } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)

    const result = await updateUserRoles('u1', ['r1', 'r2'])

    expect(request.put).toHaveBeenCalledWith('/auth/users/u1', { role_ids: ['r1', 'r2'] })
    expect(result).toBe(mockResponse)
  })
})
