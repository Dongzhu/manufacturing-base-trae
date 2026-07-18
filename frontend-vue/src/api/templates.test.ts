import { describe, it, expect, vi, beforeEach } from 'vitest'

// templates.ts 使用命名导入 { request }，mock 需同时提供 default 与命名导出
vi.mock('./request', () => {
  const request = {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  }
  return { default: request, request }
})

import { request } from './request'
import {
  listCustomTemplates,
  createCustomTemplate,
  updateCustomTemplate,
  deleteCustomTemplate,
  renderTemplate,
} from './templates'

describe('api/templates', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listCustomTemplates 调用 GET /templates/custom 并传递 params', async () => {
    const mockResponse = {
      data: [
        {
          id: '1',
          name: '模板1',
          entity_type: 'quality_report',
          layout_config: '{}',
          description: '',
          created_at: '2026-01-01',
          updated_at: '2026-01-01',
        },
      ],
    }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)
    const params = { page: 1, page_size: 20, search: 'kw' }

    const result = await listCustomTemplates(params)

    expect(request.get).toHaveBeenCalledWith('/templates/custom', { params })
    expect(result).toBe(mockResponse)
  })

  it('listCustomTemplates 无参数时 params 为 undefined', async () => {
    const mockResponse = { data: [] }
    vi.mocked(request.get).mockResolvedValue(mockResponse as any)

    const result = await listCustomTemplates()

    expect(request.get).toHaveBeenCalledWith('/templates/custom', {
      params: undefined,
    })
    expect(result).toBe(mockResponse)
  })

  it('createCustomTemplate 调用 POST /templates/custom 并传递 body', async () => {
    const mockResponse = {
      id: '1',
      name: '新模板',
      entity_type: 'quality_report',
      layout_config: '{}',
      description: '',
      created_at: '2026-01-01',
      updated_at: '2026-01-01',
    }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const data = { name: '新模板', entity_type: 'quality_report', layout_config: '{}' }

    const result = await createCustomTemplate(data)

    expect(request.post).toHaveBeenCalledWith('/templates/custom', data)
    expect(result).toBe(mockResponse)
  })

  it('updateCustomTemplate 调用 PUT /templates/custom/:id 并传递 body', async () => {
    const mockResponse = {
      id: '1',
      name: '更新后',
      entity_type: 'quality_report',
      layout_config: '{}',
      description: '',
      created_at: '2026-01-01',
      updated_at: '2026-01-02',
    }
    vi.mocked(request.put).mockResolvedValue(mockResponse as any)
    const data = { name: '更新后' }

    const result = await updateCustomTemplate('1', data)

    expect(request.put).toHaveBeenCalledWith('/templates/custom/1', data)
    expect(result).toBe(mockResponse)
  })

  it('deleteCustomTemplate 调用 DELETE /templates/custom/:id', async () => {
    vi.mocked(request.delete).mockResolvedValue(undefined as any)

    const result = await deleteCustomTemplate('1')

    expect(request.delete).toHaveBeenCalledWith('/templates/custom/1')
    expect(result).toBeUndefined()
  })

  it('renderTemplate 调用 POST /templates/custom/:id/render 并传递 context 与 content', async () => {
    const mockResponse = { data: { html: '<html>rendered</html>' } }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const context = { ID: '123', Name: '测试' }
    const content = '<template>{{.ID}}</template>'

    const result = await renderTemplate('1', context, content)

    expect(request.post).toHaveBeenCalledWith('/templates/custom/1/render', {
      context,
      content,
    })
    expect(result).toBe(mockResponse)
  })

  it('renderTemplate 无 content 时 content 为 undefined', async () => {
    const mockResponse = { data: { html: '' } }
    vi.mocked(request.post).mockResolvedValue(mockResponse as any)
    const context = { ID: '123' }

    await renderTemplate('1', context)

    expect(request.post).toHaveBeenCalledWith('/templates/custom/1/render', {
      context,
      content: undefined,
    })
  })
})
