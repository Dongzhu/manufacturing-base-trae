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
  listTemplateBindings,
  getTemplateBinding,
  createTemplateBinding,
  updateTemplateBinding,
  deleteTemplateBinding,
  resolveTemplateBinding,
  previewByBinding,
  generateByBinding,
  listBusinessReports,
} from './template-bindings'

describe('api/template-bindings', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listTemplateBindings 调用 GET /template-bindings 并传递 params', async () => {
    const mockResponse = [{ id: '1', binding_name: 'b1', entity_type: 'quality_report', template_id: 't1', priority: 1, enabled: true }]
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)
    const params = { entity_type: 'quality_report', page: 1, page_size: 20 }

    const result = await listTemplateBindings(params)

    expect(request.get).toHaveBeenCalledWith('/template-bindings', { params })
    expect(result).toBe(mockResponse)
  })

  it('listTemplateBindings 无参数时 params 为 undefined', async () => {
    const mockResponse = []
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listTemplateBindings()

    expect(request.get).toHaveBeenCalledWith('/template-bindings', {
      params: undefined,
    })
    expect(result).toBe(mockResponse)
  })

  it('getTemplateBinding 调用 GET /template-bindings/:id', async () => {
    const mockResponse = { id: '1', binding_name: 'b1' }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await getTemplateBinding('1')

    expect(request.get).toHaveBeenCalledWith('/template-bindings/1')
    expect(result).toBe(mockResponse)
  })

  it('createTemplateBinding 调用 POST /template-bindings 并传递 body', async () => {
    const mockResponse = { id: '1', binding_name: 'b1' }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const data = {
      binding_name: 'b1',
      entity_type: 'quality_report',
      template_id: 't1',
    }

    const result = await createTemplateBinding(data)

    expect(request.post).toHaveBeenCalledWith('/template-bindings', data)
    expect(result).toBe(mockResponse)
  })

  it('updateTemplateBinding 调用 PUT /template-bindings/:id 并传递 body', async () => {
    const mockResponse = { id: '1', binding_name: 'b2' }
    vi.mocked(request.put).mockResolvedValue(mockResponse as any)
    const data = { binding_name: 'b2' }

    const result = await updateTemplateBinding('1', data)

    expect(request.put).toHaveBeenCalledWith('/template-bindings/1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteTemplateBinding 调用 DELETE /template-bindings/:id', async () => {
    const mockResponse = { data: { ok: true } }
    vi.mocked(request.delete).mockResolvedValue(mockResponse as any)

    const result = await deleteTemplateBinding('1')

    expect(request.delete).toHaveBeenCalledWith('/template-bindings/1')
    expect(result).toBe(mockResponse)
  })

  it('resolveTemplateBinding 调用 POST /template-bindings/resolve 并传递 body', async () => {
    const mockResponse = {
      entity_type: 'quality_report',
      entity_id: 'r1',
      match_source: 'binding',
    }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const ctx = { project_id: 'p1' }

    const result = await resolveTemplateBinding('quality_report', 'r1', ctx)

    expect(request.post).toHaveBeenCalledWith('/template-bindings/resolve', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: ctx,
    })
    expect(result).toBe(mockResponse)
  })

  it('resolveTemplateBinding 无 ctx 时 context 为空对象', async () => {
    const mockResponse = { match_source: 'none' }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)

    await resolveTemplateBinding('quality_report', 'r1')

    expect(request.post).toHaveBeenCalledWith('/template-bindings/resolve', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: {},
    })
  })

  it('previewByBinding 调用 POST /template-bindings/preview 并传递 body', async () => {
    const mockResponse = { html: '<html></html>', template_name: 't1' }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const ctx = { project_id: 'p1' }

    const result = await previewByBinding('quality_report', 'r1', ctx, 'b1')

    expect(request.post).toHaveBeenCalledWith('/template-bindings/preview', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: ctx,
      binding_id: 'b1',
    })
    expect(result).toBe(mockResponse)
  })

  it('previewByBinding 无 ctx 与 bindingId 时使用默认空值', async () => {
    const mockResponse = { html: '' }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)

    await previewByBinding('quality_report', 'r1')

    expect(request.post).toHaveBeenCalledWith('/template-bindings/preview', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: {},
      binding_id: undefined,
    })
  })

  it('generateByBinding 调用 POST /template-bindings/generate 并传递 body', async () => {
    const mockResponse = {
      entity_type: 'quality_report',
      entity_id: 'r1',
      html: '<html></html>',
      match_source: 'binding',
      rendered_at: '2026-01-01',
    }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const ctx = { project_id: 'p1' }

    const result = await generateByBinding('quality_report', 'r1', ctx, 'b1')

    expect(request.post).toHaveBeenCalledWith('/template-bindings/generate', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: ctx,
      binding_id: 'b1',
    })
    expect(result).toBe(mockResponse)
  })

  it('generateByBinding 无 ctx 与 bindingId 时使用默认空值', async () => {
    const mockResponse = { html: '' }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)

    await generateByBinding('quality_report', 'r1')

    expect(request.post).toHaveBeenCalledWith('/template-bindings/generate', {
      entity_type: 'quality_report',
      entity_id: 'r1',
      context: {},
      binding_id: undefined,
    })
  })

  it('listBusinessReports 调用 GET /template-bindings/reports 并传递 params', async () => {
    const mockResponse = [
      {
        id: '1',
        entity_type: 'quality_report',
        entity_id: 'r1',
        template_id: 't1',
        file_format: 'html',
        rendered_at: '2026-01-01',
        status: 'rendered',
      },
    ]
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)
    const params = { entity_type: 'quality_report', entity_id: 'r1', page: 1 }

    const result = await listBusinessReports(params)

    expect(request.get).toHaveBeenCalledWith('/template-bindings/reports', { params })
    expect(result).toBe(mockResponse)
  })
})
