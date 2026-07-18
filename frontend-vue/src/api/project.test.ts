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
  listProjects,
  getProjectTree,
  searchProjectScope,
  getProject,
  createProject,
  updateProject,
  listProjectRelations,
  addProjectRelation,
  deleteProjectRelation,
  listBatches,
  getBatch,
  createBatch,
  updateBatch,
  splitBatch,
  mergeBatches,
  advanceBatchStage,
  deleteProject,
  deleteBatch,
} from './project'

describe('api/project', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listProjects 调用 GET /projects 并传递分页参数', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { page: 1, page_size: 20, status: 'active', search: 'kw' }
    const result = await listProjects(params)

    expect(request.get).toHaveBeenCalledWith('/projects', { params })
    expect(result).toBe(mockResponse)
  })

  it('listProjects 不传参数时调用 GET /projects with params=undefined', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listProjects()

    expect(request.get).toHaveBeenCalledWith('/projects', { params: undefined })
    expect(result).toBe(mockResponse)
  })

  it('getProjectTree 调用 GET /projects/tree 并传递查询参数', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { q: 'keyword', status: 'active', limit: 50 }
    const result = await getProjectTree(params)

    expect(request.get).toHaveBeenCalledWith('/projects/tree', { params })
    expect(result).toBe(mockResponse)
  })

  it('getProjectTree 不传参数时 params=undefined', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await getProjectTree()

    expect(request.get).toHaveBeenCalledWith('/projects/tree', { params: undefined })
  })

  it('searchProjectScope 调用 GET /projects/search 并传递 q 参数', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { q: 'hello', limit: 10 }
    const result = await searchProjectScope(params)

    expect(request.get).toHaveBeenCalledWith('/projects/search', { params })
    expect(result).toBe(mockResponse)
  })

  it('getProject 调用 GET /projects/:id 并替换路径参数', async () => {
    const mockResponse = { data: { id: 'abc' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getProject('abc')

    expect(request.get).toHaveBeenCalledWith('/projects/abc')
    expect(result).toBe(mockResponse)
  })

  it('createProject 调用 POST /projects 并传递 body', async () => {
    const mockResponse = { data: { id: '1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const body = {
      code: 'P001',
      name: 'Project',
      customer: 'Cust',
      flow_line_id: 'fl-1' as any,
      remark: 'r',
      parent_project_id: null,
    }
    const result = await createProject(body)

    expect(request.post).toHaveBeenCalledWith('/projects', body)
    expect(result).toBe(mockResponse)
  })

  it('updateProject 调用 PUT /projects/:id 并传递 body', async () => {
    const mockResponse = { data: { id: 'p1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)

    const body = { name: 'updated', clear_parent: true }
    const result = await updateProject('p1', body)

    expect(request.put).toHaveBeenCalledWith('/projects/p1', body)
    expect(result).toBe(mockResponse)
  })

  it('listProjectRelations 调用 GET /projects/:id/relations', async () => {
    const mockResponse = { data: [] } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await listProjectRelations('p1')

    expect(request.get).toHaveBeenCalledWith('/projects/p1/relations')
    expect(result).toBe(mockResponse)
  })

  it('addProjectRelation 调用 POST /projects/:id/relations 并传递 body', async () => {
    const mockResponse = { data: { id: 'r1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const body = { target_project_id: 'p2', relation_type: 'depends_on' as any, remark: 'r' }
    const result = await addProjectRelation('p1', body)

    expect(request.post).toHaveBeenCalledWith('/projects/p1/relations', body)
    expect(result).toBe(mockResponse)
  })

  it('deleteProjectRelation 调用 DELETE /projects/:id/relations/:relId', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)

    const result = await deleteProjectRelation('p1', 'r1')

    expect(request.delete).toHaveBeenCalledWith('/projects/p1/relations/r1')
    expect(result).toBe(mockResponse)
  })

  it('listBatches 调用 GET /projects/batches 并传递过滤参数', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const params = { page: 2, page_size: 10, project_id: 'p1', lifecycle: 'active' }
    const result = await listBatches(params)

    expect(request.get).toHaveBeenCalledWith('/projects/batches', { params })
    expect(result).toBe(mockResponse)
  })

  it('listBatches 不传参数时 params=undefined', async () => {
    const mockResponse = { data: { items: [], total: 0, page: 1, page_size: 20 } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    await listBatches()

    expect(request.get).toHaveBeenCalledWith('/projects/batches', { params: undefined })
  })

  it('getBatch 调用 GET /projects/batches/:id', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.get).mockResolvedValue(mockResponse)

    const result = await getBatch('b1')

    expect(request.get).toHaveBeenCalledWith('/projects/batches/b1')
    expect(result).toBe(mockResponse)
  })

  it('createBatch 调用 POST /projects/batches 并传递 body', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const body = {
      project_id: 'p1',
      lot_no: 'L001',
      material_name: 'M',
      quantity: 100,
      unit: 'kg',
    }
    const result = await createBatch(body)

    expect(request.post).toHaveBeenCalledWith('/projects/batches', body)
    expect(result).toBe(mockResponse)
  })

  it('updateBatch 调用 PUT /projects/batches/:id 并传递 body', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.put).mockResolvedValue(mockResponse)

    const body = { quantity: 50 }
    const result = await updateBatch('b1', body)

    expect(request.put).toHaveBeenCalledWith('/projects/batches/b1', body)
    expect(result).toBe(mockResponse)
  })

  it('splitBatch 调用 POST /projects/batches/:id/split 并传递 splits 包装', async () => {
    const mockResponse = { data: { parent: {}, children: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const splits = [{ quantity: 30, lot_no: 'L1' }, { quantity: 70, lot_no: 'L2' }]
    const result = await splitBatch('b1', splits)

    expect(request.post).toHaveBeenCalledWith('/projects/batches/b1/split', { splits })
    expect(result).toBe(mockResponse)
  })

  it('mergeBatches 调用 POST /projects/batches/merge 并传递 body', async () => {
    const mockResponse = { data: { merged: {}, sources: [] } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const body = {
      source_batch_ids: ['b1', 'b2'],
      target_project_id: 'p1',
      lot_no: 'L-new',
      material_name: 'M',
    }
    const result = await mergeBatches(body)

    expect(request.post).toHaveBeenCalledWith('/projects/batches/merge', body)
    expect(result).toBe(mockResponse)
  })

  it('advanceBatchStage 调用 POST /projects/batches/:id/advance 并传递 stage 包装', async () => {
    const mockResponse = { data: { id: 'b1' } } as any
    vi.mocked(request.post).mockResolvedValue(mockResponse)

    const result = await advanceBatchStage('b1', 'producing' as any)

    expect(request.post).toHaveBeenCalledWith('/projects/batches/b1/advance', { stage: 'producing' })
    expect(result).toBe(mockResponse)
  })

  it('deleteProject 调用 DELETE /projects/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)

    const result = await deleteProject('p1')

    expect(request.delete).toHaveBeenCalledWith('/projects/p1')
    expect(result).toBe(mockResponse)
  })

  it('deleteBatch 调用 DELETE /projects/batches/:id', async () => {
    const mockResponse = { data: { ok: true } } as any
    vi.mocked(request.delete).mockResolvedValue(mockResponse)

    const result = await deleteBatch('b1')

    expect(request.delete).toHaveBeenCalledWith('/projects/batches/b1')
    expect(result).toBe(mockResponse)
  })
})
