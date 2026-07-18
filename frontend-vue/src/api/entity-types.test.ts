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
import {
  listEntityTypes,
  getEntityType,
  createEntityType,
  updateEntityType,
  deleteEntityType,
} from './entity-types'
import type { EntityType, EntityTypeInput } from './entity-types'

describe('api/entity-types', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listEntityTypes 调用 GET /entity-types 并传递筛选参数', async () => {
    const mockResponse: EntityType[] = [
      {
        id: '1',
        type_key: 'iqc',
        type_name: 'IQC',
        table_ref: 'iqc_records',
        category: 'quality',
        sort_order: 1,
        enabled: true,
      },
    ]
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listEntityTypes({ category: 'quality', enabled: true })

    expect(request.get).toHaveBeenCalledWith('/entity-types', {
      params: { category: 'quality', enabled: true },
    })
    expect(result).toBe(mockResponse)
  })

  it('listEntityTypes 无参数时 params 为 undefined', async () => {
    const mockResponse: EntityType[] = []
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listEntityTypes()

    expect(request.get).toHaveBeenCalledWith('/entity-types', { params: undefined })
    expect(result).toBe(mockResponse)
  })

  it('getEntityType 调用 GET /entity-types/:id', async () => {
    const mockResponse: EntityType = {
      id: '1',
      type_key: 'iqc',
      type_name: 'IQC',
      table_ref: 'iqc_records',
      category: 'quality',
      sort_order: 1,
      enabled: true,
    }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await getEntityType('1')

    expect(request.get).toHaveBeenCalledWith('/entity-types/1')
    expect(result).toBe(mockResponse)
  })

  it('createEntityType 调用 POST /entity-types 并传递 body', async () => {
    const mockResponse: EntityType = {
      id: '1',
      type_key: 'iqc',
      type_name: 'IQC',
      table_ref: 'iqc_records',
      category: 'quality',
      sort_order: 1,
      enabled: true,
    }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const data: EntityTypeInput = {
      type_key: 'iqc',
      type_name: 'IQC',
      table_ref: 'iqc_records',
      category: 'quality',
    }

    const result = await createEntityType(data)

    expect(request.post).toHaveBeenCalledWith('/entity-types', data)
    expect(result).toBe(mockResponse)
  })

  it('updateEntityType 调用 PUT /entity-types/:id 并传递 body', async () => {
    const mockResponse: EntityType = {
      id: '1',
      type_key: 'iqc',
      type_name: 'IQC2',
      table_ref: 'iqc_records',
      category: 'quality',
      sort_order: 1,
      enabled: true,
    }
    vi.mocked(request.put).mockResolvedValue(mockResponse as any)
    const data = { type_name: 'IQC2' }

    const result = await updateEntityType('1', data)

    expect(request.put).toHaveBeenCalledWith('/entity-types/1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteEntityType 调用 DELETE /entity-types/:id', async () => {
    const mockResponse = { data: { ok: true } }
    vi.mocked(request.delete).mockResolvedValue(mockResponse as any)

    const result = await deleteEntityType('1')

    expect(request.delete).toHaveBeenCalledWith('/entity-types/1')
    expect(result).toBe(mockResponse)
  })
})
