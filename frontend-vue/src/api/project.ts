import request from '@/api/request'
import type {
  ApiResponse,
  PageResponse,
  ProjectQueryResponse,
} from '@/types/sales'
import type {
  BatchLifecycle,
  GoodsBatch,
  Project,
  ProjectRelation,
  ProjectRelationType,
} from '@/domain/project-batch'
import type { FlowLineId } from '@/config/processFlow'

const BASE = '/projects'

/* ============ 查询基础接口 ============ */

export const queryByProjectNo = (projectNo: string) =>
  request.get<ApiResponse<ProjectQueryResponse>>(`${BASE}/${projectNo}`)

/* ============ 类型定义 ============ */

export interface ProjectQueryRequest {
  keyword?: string
  page?: number
  page_size?: number
  status?: string
  customer_id?: string
  parent_project_id?: string
}

export interface ProjectVO extends Project {}

export interface ProjectDetail extends Project {
  batches?: GoodsBatch[]
  relations?: ProjectRelation[]
  [key: string]: unknown
}

export interface BatchQueryRequest {
  keyword?: string
  page?: number
  page_size?: number
  lifecycle?: BatchLifecycle | 'all'
  project_id?: string
}

export interface BatchVO extends GoodsBatch {}

export interface BatchDetail extends GoodsBatch {
  children?: GoodsBatch[]
  lineage?: Array<{
    id: string
    event_type: 'split' | 'merge'
    source_batch_ids: string[]
    target_batch_id?: string
    project_id: string
    quantity?: number
    remark?: string
    created_at: string
  }>
  project?: Project
  [key: string]: unknown
}

export interface BatchCreateRequest {
  project_id: string
  lot_no: string
  material_name: string
  material_id?: string
  quantity: number
  unit?: string
  flow_line_id: FlowLineId
  current_stage?: string
  parent_batch_id?: string | null
  remark?: string
}

export interface BatchUpdateRequest {
  lot_no?: string
  material_name?: string
  material_id?: string
  quantity?: number
  unit?: string
  remark?: string
}

export interface SplitBatchRequest {
  items: Array<{ quantity: number; lot_no?: string }>
}

export interface MergeBatchesRequest {
  source_batch_ids: string[]
  target_project_id: string
  lot_no?: string
  material_name?: string
  remark?: string
}

export interface AdvanceBatchStageRequest {
  current_stage: string
  remark?: string
}

export interface ProjectRelationRequest {
  target_project_id: string
  relation_type: ProjectRelationType
  remark?: string
}

/* ============ 项目 CRUD ============ */

export const listProjects = (params?: ProjectQueryRequest) =>
  request.get<ApiResponse<PageResponse<ProjectVO>>>(BASE, { params })

export const getProject = (projectId: string) =>
  request.get<ApiResponse<ProjectDetail>>(`${BASE}/${projectId}`)

export interface ProjectTreeQuery {
  q?: string
  limit?: number
}

export const getProjectTree = (params?: ProjectTreeQuery) =>
  request.get<ApiResponse<ProjectVO[]>>(`${BASE}/tree`, { params })

export const searchProjectScope = (params: ProjectTreeQuery) =>
  request.get<ApiResponse<ProjectVO[]>>(`${BASE}/search`, { params })

export const createProject = (data: Partial<Project> & { code: string; name: string; customer: string }) =>
  request.post<ApiResponse<Project>>(`${BASE}`, data)

export const updateProject = (projectId: string, data: Partial<Project> & { clear_parent?: boolean }) =>
  request.put<ApiResponse<Project>>(`${BASE}/${projectId}`, data)

export const deleteProject = (projectId: string) =>
  request.delete<ApiResponse<void>>(`${BASE}/${projectId}`)

/* ============ 项目关联 ============ */

export const listProjectRelations = (projectId: string) =>
  request.get<ApiResponse<ProjectRelation[]>>(`${BASE}/${projectId}/relations`)

export const addProjectRelation = (projectId: string, data: ProjectRelationRequest) =>
  request.post<ApiResponse<ProjectRelation>>(`${BASE}/${projectId}/relations`, data)

export const deleteProjectRelation = (projectId: string, relationId: string) =>
  request.delete<ApiResponse<void>>(`${BASE}/${projectId}/relations/${relationId}`)

/* ============ 批次 CRUD ============ */

export const listBatches = (params?: BatchQueryRequest) =>
  request.get<ApiResponse<PageResponse<BatchVO>>>(`${BASE}/batches`, { params })

export const getBatch = (batchId: string) =>
  request.get<ApiResponse<BatchDetail>>(`${BASE}/batches/${batchId}`)

export const createBatch = (data: BatchCreateRequest) =>
  request.post<ApiResponse<BatchVO>>(`${BASE}/batches`, data)

export const updateBatch = (batchId: string, data: BatchUpdateRequest) =>
  request.put<ApiResponse<BatchVO>>(`${BASE}/batches/${batchId}`, data)

export const deleteBatch = (batchId: string) =>
  request.delete<ApiResponse<void>>(`${BASE}/batches/${batchId}`)

export const splitBatch = (batchId: string, data: SplitBatchRequest) =>
  request.post<ApiResponse<BatchVO[]>>(`${BASE}/batches/${batchId}/split`, data)

export const mergeBatches = (data: MergeBatchesRequest) =>
  request.post<ApiResponse<BatchVO>>(`${BASE}/batches/merge`, data)

export const advanceBatchStage = (batchId: string, data: AdvanceBatchStageRequest | string) => {
  const body = typeof data === 'string' ? { current_stage: data } : data
  return request.post<ApiResponse<BatchVO>>(`${BASE}/batches/${batchId}/advance`, body)
}