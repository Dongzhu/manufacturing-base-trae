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
  listSeals,
  getSeal,
  getDefaultSeal,
  createSeal,
  updateSeal,
  deleteSeal,
  setDefaultSeal,
  listSignatures,
  getSignature,
  createSignature,
  deleteSignature,
  setDefaultSignature,
  listPositions,
  upsertPosition,
  deletePosition,
} from './signature'

describe('api/signature', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('Seal APIs', () => {
    it('listSeals 调用 GET /signatures/seals 并传递 params', async () => {
      const mockResponse = [{ id: '1', seal_name: '公章' }]
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await listSeals({ is_active: true })

      expect(request.get).toHaveBeenCalledWith('/signatures/seals', {
        params: { is_active: true },
      })
      expect(result).toBe(mockResponse)
    })

    it('listSeals 无参数时 params 为 undefined', async () => {
      const mockResponse = []
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await listSeals()

      expect(request.get).toHaveBeenCalledWith('/signatures/seals', {
        params: undefined,
      })
      expect(result).toBe(mockResponse)
    })

    it('getSeal 调用 GET /signatures/seals/:id', async () => {
      const mockResponse = { id: '1', seal_name: '公章' }
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await getSeal('1')

      expect(request.get).toHaveBeenCalledWith('/signatures/seals/1')
      expect(result).toBe(mockResponse)
    })

    it('getDefaultSeal 调用 GET /signatures/seals/default', async () => {
      const mockResponse = { id: '1', seal_name: '默认章', is_default: true }
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await getDefaultSeal()

      expect(request.get).toHaveBeenCalledWith('/signatures/seals/default')
      expect(result).toBe(mockResponse)
    })

    it('createSeal 调用 POST /signatures/seals 并传递 formData 与 multipart 头', async () => {
      const mockResponse = { id: '1', seal_name: '公章' }
      vi.mocked(request.post).mockResolvedValue(mockResponse as any)
      const formData = new FormData()

      const result = await createSeal(formData)

      expect(request.post).toHaveBeenCalledWith('/signatures/seals', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      expect(result).toBe(mockResponse)
    })

    it('updateSeal 调用 PUT /signatures/seals/:id 并传递 formData 与 multipart 头', async () => {
      const mockResponse = { id: '1', seal_name: '公章2' }
      vi.mocked(request.put).mockResolvedValue(mockResponse as any)
      const formData = new FormData()

      const result = await updateSeal('1', formData)

      expect(request.put).toHaveBeenCalledWith('/signatures/seals/1', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      expect(result).toBe(mockResponse)
    })

    it('deleteSeal 调用 DELETE /signatures/seals/:id', async () => {
      vi.mocked(request.delete).mockResolvedValue(undefined as any)

      const result = await deleteSeal('1')

      expect(request.delete).toHaveBeenCalledWith('/signatures/seals/1')
      expect(result).toBeUndefined()
    })

    it('setDefaultSeal 调用 PUT /signatures/seals/:id/default', async () => {
      vi.mocked(request.put).mockResolvedValue(undefined as any)

      const result = await setDefaultSeal('1')

      expect(request.put).toHaveBeenCalledWith('/signatures/seals/1/default')
      expect(result).toBeUndefined()
    })
  })

  describe('Signature APIs', () => {
    it('listSignatures 调用 GET /signatures/signatures', async () => {
      const mockResponse = [{ id: '1', signature_name: '签名1' }]
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await listSignatures()

      expect(request.get).toHaveBeenCalledWith('/signatures/signatures')
      expect(result).toBe(mockResponse)
    })

    it('getSignature 调用 GET /signatures/signatures/:id', async () => {
      const mockResponse = { id: '1', signature_name: '签名1' }
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await getSignature('1')

      expect(request.get).toHaveBeenCalledWith('/signatures/signatures/1')
      expect(result).toBe(mockResponse)
    })

    it('createSignature 调用 POST /signatures/signatures 并传递 formData 与 multipart 头', async () => {
      const mockResponse = { id: '1', signature_name: '签名1' }
      vi.mocked(request.post).mockResolvedValue(mockResponse as any)
      const formData = new FormData()

      const result = await createSignature(formData)

      expect(request.post).toHaveBeenCalledWith('/signatures/signatures', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      expect(result).toBe(mockResponse)
    })

    it('deleteSignature 调用 DELETE /signatures/signatures/:id', async () => {
      vi.mocked(request.delete).mockResolvedValue(undefined as any)

      const result = await deleteSignature('1')

      expect(request.delete).toHaveBeenCalledWith('/signatures/signatures/1')
      expect(result).toBeUndefined()
    })

    it('setDefaultSignature 调用 PUT /signatures/signatures/:id/default', async () => {
      vi.mocked(request.put).mockResolvedValue(undefined as any)

      const result = await setDefaultSignature('1')

      expect(request.put).toHaveBeenCalledWith('/signatures/signatures/1/default')
      expect(result).toBeUndefined()
    })
  })

  describe('Position APIs', () => {
    it('listPositions 有 entityType 时拼接到 URL query string', async () => {
      const mockResponse = [{ id: '1', entity_type: 'quality_report' }]
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await listPositions('quality_report')

      expect(request.get).toHaveBeenCalledWith(
        '/signatures/positions?entity_type=quality_report',
      )
      expect(result).toBe(mockResponse)
    })

    it('listPositions 无 entityType 时 URL 不带 query', async () => {
      const mockResponse = []
      vi.mocked(request.get).mockResolvedValue(mockResponse as any)

      const result = await listPositions()

      expect(request.get).toHaveBeenCalledWith('/signatures/positions')
      expect(result).toBe(mockResponse)
    })

    it('upsertPosition 调用 POST /signatures/positions 并传递 body', async () => {
      const mockResponse = { id: '1', entity_type: 'quality_report' }
      vi.mocked(request.post).mockResolvedValue(mockResponse as any)
      const data = {
        entity_type: 'quality_report',
        document_type: 'report',
        position_x: 100,
        position_y: 200,
        page_number: 1,
        sequence: 1,
        is_enabled: true,
      }

      const result = await upsertPosition(data)

      expect(request.post).toHaveBeenCalledWith('/signatures/positions', data)
      expect(result).toBe(mockResponse)
    })

    it('deletePosition 调用 DELETE /signatures/positions/:id', async () => {
      vi.mocked(request.delete).mockResolvedValue(undefined as any)

      const result = await deletePosition('1')

      expect(request.delete).toHaveBeenCalledWith('/signatures/positions/1')
      expect(result).toBeUndefined()
    })
  })
})
