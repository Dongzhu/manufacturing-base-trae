import request from './request'
import type { BatchLineageEvent, GoodsBatch, Project, ProjectRelation, ProjectTreeNode, ScopeSearchHit } from '../domain/project-batch'
import type { FlowLineId, ProcessStageKey } from '../config/processFlow'

export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface ProjectDetail extends Project {
  batches: GoodsBatch[]
  parent_project?: Project
  child_projects?: Project[]
  relations?: ProjectRelation[]
}

export interface BatchDetail extends GoodsBatch {
  project?: Project
  children: GoodsBatch[]
  lineage: BatchLineageEvent[]
}

export function listProjects(params?: { page?: number; page_size?: number; status?: string; search?: string }) {
  return request.get<{ data: PageResult<Project> }>('/projects', { params })
}

export function getProjectTree(params?: { q?: string; status?: string; limit?: number }) {
  return request.get<{ data: ProjectTreeNode[] }>('/projects/tree', { params })
}

export function searchProjectScope(params: { q: string; limit?: number }) {
  return request.get<{ data: ScopeSearchHit[] }>('/projects/search', { params })
}

export function getProject(id: string) {
  return request.get<{ data: ProjectDetail }>(`/projects/${id}`)
}

export function createProject(body: {
  code: string
  name: string
  customer: string
  flow_line_id: FlowLineId
  remark?: string
  parent_project_id?: string | null
}) {
  return request.post<{ data: Project }>('/projects', body)
}

export function updateProject(
  id: string,
  body: Partial<Pick<Project, 'name' | 'customer' | 'flow_line_id' | 'remark' | 'current_stage' | 'parent_project_id'>> & { clear_parent?: boolean },
) {
  return request.put<{ data: Project }>(`/projects/${id}`, body)
}

export function listProjectRelations(projectId: string) {
  return request.get<{ data: ProjectRelation[] }>(`/projects/${projectId}/relations`)
}

export function addProjectRelation(projectId: string, body: {
  target_project_id: string
  relation_type?: ProjectRelation['relation_type']
  remark?: string
}) {
  return request.post<{ data: ProjectRelation }>(`/projects/${projectId}/relations`, body)
}

export function deleteProjectRelation(projectId: string, relId: string) {
  return request.delete<{ data: { ok: boolean } }>(`/projects/${projectId}/relations/${relId}`)
}

export function listBatches(params?: { page?: number; page_size?: number; project_id?: string; lifecycle?: string }) {
  return request.get<{ data: PageResult<GoodsBatch> }>('/projects/batches', { params })
}

export function getBatch(id: string) {
  return request.get<{ data: BatchDetail }>(`/projects/batches/${id}`)
}

export function createBatch(body: {
  project_id: string
  lot_no: string
  material_name: string
  material_id?: string
  quantity: number
  unit?: string
  flow_line_id?: FlowLineId
  current_stage?: ProcessStageKey
  remark?: string
}) {
  return request.post<{ data: GoodsBatch }>('/projects/batches', body)
}

export function updateBatch(id: string, body: Partial<Pick<GoodsBatch, 'lot_no' | 'material_name' | 'quantity' | 'flow_line_id' | 'current_stage' | 'remark'>>) {
  return request.put<{ data: GoodsBatch }>(`/projects/batches/${id}`, body)
}

export function splitBatch(id: string, splits: Array<{ quantity: number; lot_no?: string; flow_line_id?: FlowLineId; current_stage?: ProcessStageKey }>) {
  return request.post<{ data: { parent: GoodsBatch; children: GoodsBatch[] } }>(`/projects/batches/${id}/split`, { splits })
}

export function mergeBatches(body: {
  source_batch_ids: string[]
  target_project_id: string
  lot_no: string
  material_name?: string
  flow_line_id?: FlowLineId
  current_stage?: ProcessStageKey
  remark?: string
}) {
  return request.post<{ data: { merged: GoodsBatch; sources: GoodsBatch[] } }>('/projects/batches/merge', body)
}

export function advanceBatchStage(id: string, stage: ProcessStageKey) {
  return request.post<{ data: GoodsBatch }>(`/projects/batches/${id}/advance`, { stage })
}

export function deleteProject(id: string) {
  return request.delete<{ data: { ok: boolean } }>(`/projects/${id}`)
}

export function deleteBatch(id: string) {
  return request.delete<{ data: { ok: boolean } }>(`/projects/batches/${id}`)
}
