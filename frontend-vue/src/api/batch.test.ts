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
import { batchAction } from './batch'

describe('api/batch', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('batchAction 调用 POST /batch/:entity/:action 并传递 ids', async () => {
    const mockResult = {
      code: 0,
      data: { total: 2, success: 2, failed_details: [] },
      msg: 'ok',
    } as any
    vi.mocked(request.post).mockResolvedValue(mockResult)

    const result = await batchAction('order', 'delete', ['id-1', 'id-2'])

    expect(request.post).toHaveBeenCalledWith('/batch/order/delete', {
      ids: ['id-1', 'id-2'],
      params: undefined,
    })
    expect(result).toBe(mockResult)
  })

  it('batchAction 传递可选 params', async () => {
    const mockResult = {
      code: 0,
      data: { total: 1, success: 1, failed_details: [] },
      msg: 'ok',
    } as any
    vi.mocked(request.post).mockResolvedValue(mockResult)

    await batchAction('order', 'approve', ['id-1'], { remark: '批量审批' })

    expect(request.post).toHaveBeenCalledWith('/batch/order/approve', {
      ids: ['id-1'],
      params: { remark: '批量审批' },
    })
  })

  it('batchAction 失败时抛出错误', async () => {
    vi.mocked(request.post).mockRejectedValue(new Error('Network error'))

    await expect(batchAction('order', 'delete', ['id-1'])).rejects.toThrow('Network error')
  })

  it('batchAction 处理部分失败结果', async () => {
    const mockResult = {
      code: 0,
      data: {
        total: 3,
        success: 2,
        failed_details: [
          { id: 'id-3', reason: '权限不足' },
        ],
      },
      msg: 'partial success',
    } as any
    vi.mocked(request.post).mockResolvedValue(mockResult)

    const result = await batchAction('order', 'approve', ['id-1', 'id-2', 'id-3'])

    expect(result.data.success).toBe(2)
    expect(result.data.failed_details).toHaveLength(1)
    expect(result.data.failed_details[0].reason).toBe('权限不足')
  })

  it('batchAction 空 ids 列表仍正常调用', async () => {
    const mockResult = {
      code: 0,
      data: { total: 0, success: 0, failed_details: [] },
      msg: 'ok',
    } as any
    vi.mocked(request.post).mockResolvedValue(mockResult)

    await batchAction('order', 'delete', [])

    expect(request.post).toHaveBeenCalledWith('/batch/order/delete', {
      ids: [],
      params: undefined,
    })
  })
})
