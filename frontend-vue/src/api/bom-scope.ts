import { request, isNetworkError, isBackendUnavailable } from '@/api/request'

export interface ApiError extends Error {
  status?: number
  isNetworkError?: boolean
  isBackendUnavailable?: boolean
  code?: string
}

function withOpPwd(operationPassword?: string) {
  if (!operationPassword) return {}
  return { headers: { 'X-Operation-Password': operationPassword } }
}

async function requestWithRetry<T>(fn: () => Promise<T>, maxRetries: number = 2, delay: number = 1000): Promise<T> {
  let lastError: any = null
  for (let i = 0; i <= maxRetries; i++) {
    try {
      return await fn()
    } catch (e: any) {
      lastError = e
      const status = e?.status
      if (status === 400 || status === 401 || status === 403) {
        throw e
      }
      if (isNetworkError(e) && i < maxRetries) {
        const waitTime = delay * Math.pow(2, i) + Math.random() * 200
        await new Promise(r => setTimeout(r, waitTime))
      } else if (i < maxRetries) {
        await new Promise(r => setTimeout(r, delay * Math.pow(2, i)))
      }
    }
  }
  throw lastError
}

function formatApiError(error: any): ApiError {
  const err = new Error(error?.message || '请求失败') as ApiError
  err.status = error?.status || (error as { response?: { status?: number } })?.response?.status
  err.code = error?.code
  err.isNetworkError = isNetworkError(error)
  err.isBackendUnavailable = isBackendUnavailable(error)
  return err
}

export const bomScopeAPI = {
  listProjectBOMs: (projectId: string, params?: { page?: number; page_size?: number }) =>
    requestWithRetry(() => request.get(`/bom-scope/project/${projectId}`, { params })),
  createProjectBOM: (projectId: string, data: any, op?: string) =>
    request.post(`/bom-scope/project/${projectId}`, data, withOpPwd(op)),
  getProjectBOM: (projectId: string, bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/project/${projectId}/${bomId}`)),
  updateProjectBOM: (projectId: string, bomId: string, data: any, op?: string) =>
    request.put(`/bom-scope/project/${projectId}/${bomId}`, data, withOpPwd(op)),
  deleteProjectBOM: (projectId: string, bomId: string, op?: string) =>
    request.delete(`/bom-scope/project/${projectId}/${bomId}`, withOpPwd(op)),

  listBatchBOMs: (batchId: string, params?: { page?: number; page_size?: number }) =>
    requestWithRetry(() => request.get(`/bom-scope/batch/${batchId}`, { params })),
  createBatchBOM: (batchId: string, data: any, op?: string) =>
    request.post(`/bom-scope/batch/${batchId}`, data, withOpPwd(op)),
  getBatchBOM: (batchId: string, bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/batch/${batchId}/${bomId}`)),
  updateBatchBOM: (batchId: string, bomId: string, data: any, op?: string) =>
    request.put(`/bom-scope/batch/${batchId}/${bomId}`, data, withOpPwd(op)),
  deleteBatchBOM: (batchId: string, bomId: string, op?: string) =>
    request.delete(`/bom-scope/batch/${batchId}/${bomId}`, withOpPwd(op)),

  listProductBOMs: (productId: string, params?: { page?: number; page_size?: number }) =>
    requestWithRetry(() => request.get(`/bom-scope/product/${productId}`, { params })),
  createProductBOM: (productId: string, data: any, op?: string) =>
    request.post(`/bom-scope/product/${productId}`, data, withOpPwd(op)),
  getProductBOM: (productId: string, bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/product/${productId}/${bomId}`)),
  updateProductBOM: (productId: string, bomId: string, data: any, op?: string) =>
    request.put(`/bom-scope/product/${productId}/${bomId}`, data, withOpPwd(op)),
  deleteProductBOM: (productId: string, bomId: string, op?: string) =>
    request.delete(`/bom-scope/product/${productId}/${bomId}`, withOpPwd(op)),

  createInheritance: (data: any, op?: string) =>
    request.post('/bom-scope/inherit', data, withOpPwd(op)),
  deleteInheritance: (id: string, op?: string) =>
    request.delete(`/bom-scope/inherit/${id}`, withOpPwd(op)),
  listChildBOMs: (parentBomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/inherit/children/${parentBomId}`)),
  getParentBOM: (childBomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/inherit/parent/${childBomId}`)),

  createAssembly: (data: any, op?: string) =>
    request.post('/bom-scope/assemble', data, withOpPwd(op)),
  deleteAssembly: (id: string, op?: string) =>
    request.delete(`/bom-scope/assemble/${id}`, withOpPwd(op)),
  listComponentBOMs: (assemblyBomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/assemble/components/${assemblyBomId}`)),

  createOverride: (data: any, op?: string) =>
    request.post('/bom-scope/override', data, withOpPwd(op)),
  updateOverride: (id: string, data: any, op?: string) =>
    request.put(`/bom-scope/override/${id}`, data, withOpPwd(op)),
  deleteOverride: (id: string, op?: string) =>
    request.delete(`/bom-scope/override/${id}`, withOpPwd(op)),
  listOverrides: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/override/${bomId}`)),

  expandBOM: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/expand/${bomId}`)),

  batchCreateItems: (data: any, op?: string) =>
    request.post('/bom-scope/items/batch-create', data, withOpPwd(op)),
  batchUpdateItems: (data: any, op?: string) =>
    request.post('/bom-scope/items/batch-update', data, withOpPwd(op)),
  batchDeleteItems: (data: any, op?: string) =>
    request.post('/bom-scope/items/batch-delete', data, withOpPwd(op)),

  validateBOM: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/validate/${bomId}`)),
  crossLevelConsistency: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/consistency/${bomId}`)),

  createSyncRule: (data: any, op?: string) =>
    request.post('/bom-scope/sync-rules', data, withOpPwd(op)),
  listSyncRules: () =>
    requestWithRetry(() => request.get('/bom-scope/sync-rules')),
  executeSyncRule: (id: string, op?: string) =>
    request.post(`/bom-scope/sync-rules/${id}/execute`, {}, withOpPwd(op)),

  listNotifications: () =>
    requestWithRetry(() => request.get('/bom-scope/notifications')),
  ackNotification: (id: string, op?: string) =>
    request.post(`/bom-scope/notifications/${id}/ack`, {}, withOpPwd(op)),

  listConfigTemplates: () =>
    requestWithRetry(() => request.get('/bom-scope/config-templates')),
  createConfigTemplate: (data: any, op?: string) =>
    request.post('/bom-scope/config-templates', data, withOpPwd(op)),
  getConfigTemplate: (id: string) =>
    requestWithRetry(() => request.get(`/bom-scope/config-templates/${id}`)),
  previewConfigTemplate: (data: any) =>
    request.post('/bom-scope/config-templates/preview', data),
  applyConfigTemplate: (id: string, op?: string) =>
    request.post(`/bom-scope/config-templates/${id}/apply`, {}, withOpPwd(op)),

  suggestOptimizations: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/optimize/${bomId}`)),

  listProjects: () =>
    requestWithRetry(() => request.get('/projects')),
  listBatches: () =>
    requestWithRetry(() => request.get('/projects/batches')),
  listProducts: () =>
    requestWithRetry(() => request.get('/production/products')),
  listMaterials: () =>
    requestWithRetry(() => request.get('/purchase/materials')),

  listAuditLogs: (params: any) =>
    requestWithRetry(() => request.get('/bom-scope/audit-logs', { params })),
  restoreFromAudit: (data: any, op?: string) =>
    request.post('/bom-scope/audit-logs/restore', data, withOpPwd(op)),

  traceLineage: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/lineage/${bomId}`)),
  getBOMContext: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/lineage/${bomId}/context`)),

  globalSearch: (keyword: string, scope?: string) =>
    requestWithRetry(() => request.get('/bom-scope/search', { params: { keyword, scope } })),

  exportBOM: (bomId: string, format: 'csv' | 'json' = 'csv') => {
    const baseURL = import.meta.env.VITE_API_BASE || import.meta.env.VITE_API_BASE_URL || ''
    const token = localStorage.getItem('access_token') || ''
    return `${baseURL}/api/v1/bom-scope/export/${bomId}?format=${format}&token=${encodeURIComponent(token)}`
  },

  importBOM: (bomId: string, format: 'csv' | 'json' = 'csv') =>
    `${import.meta.env.VITE_API_BASE || import.meta.env.VITE_API_BASE_URL || ''}/api/v1/bom-scope/import/${bomId}?format=${format}`,

  batchUpdateStatus: (data: { ids: string[]; status: string; scope: string }, op?: string) =>
    request.post('/bom-scope/batch/status', data, withOpPwd(op)),
  batchDelete: (data: { ids: string[]; scope: string }, op?: string) =>
    request.post('/bom-scope/batch/delete', data, withOpPwd(op)),
  batchClone: (data: { ids: string[]; scope: string }, op?: string) =>
    request.post('/bom-scope/batch/clone', data, withOpPwd(op)),

  getBOMLock: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/lock`)),
  checkBOMConflict: (bomId: string, payload: { expected_version: number; expected_items?: any[] }) =>
    request.post(`/bom-scope/${bomId}/conflict/check`, payload),

  getUndoStack: (bomId: string, params?: { include_ops?: boolean; limit?: number }) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/undo-stack`, { params })),
  undoBOMEdit: (bomId: string, op?: string) =>
    request.post(`/bom-scope/${bomId}/undo`, {}, withOpPwd(op)),
  redoBOMEdit: (bomId: string, op?: string) =>
    request.post(`/bom-scope/${bomId}/redo`, {}, withOpPwd(op)),

  saveAsTemplate: (scope: 'project' | 'batch' | 'product', parentId: string, bomId: string, data: any, op?: string) =>
    request.post(`/bom-scope/${scope}/${parentId}/${bomId}/save-as-template`, data, withOpPwd(op)),

  getProjectBOMsTree: (projectId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/project/${projectId}/tree`)),
  listProjectOptions: () =>
    requestWithRetry(() => request.get('/bom-scope/projects/options')),
  decomposeToBatch: (data: { project_bom_id: string; batch_id: string; bom_no: string; version: string; remark?: string }, op?: string) =>
    request.post(`/bom-scope/batch/${data.batch_id}`, {
      parent_bom_id: data.project_bom_id,
      bom_no: data.bom_no,
      version: data.version,
      remark: data.remark,
    }, withOpPwd(op)),
  decomposeToProduct: (data: { batch_bom_id: string; product_id: string; bom_no: string; version: string; remark?: string }, op?: string) =>
    request.post(`/bom-scope/product/${data.product_id}`, {
      parent_bom_id: data.batch_bom_id,
      bom_no: data.bom_no,
      version: data.version,
      remark: data.remark,
    }, withOpPwd(op)),

  getProjectRelationshipGraph: (projectId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/projects/${projectId}/relationship-graph`)),
  getCanvasGraph: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/canvas-graph/${bomId}`)),
  getExplodedParts: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/exploded-parts/${bomId}`)),

  getBOMItemTree: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/item-tree`)),

  getRelationGraph: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/relation-graph/${bomId}`)),
  getProcessRoute: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/process-route/${bomId}`)),

  // v4.7: per-BOM 工艺步骤 CRUD
  listProcessSteps: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/process-steps/${bomId}`)),
  createProcessStep: (bomId: string, data: any) =>
    request.post(`/bom-scope/process-steps/${bomId}`, data),
  updateProcessStep: (bomId: string, stepId: string, data: any) =>
    request.put(`/bom-scope/process-steps/${bomId}/${stepId}`, data),
  deleteProcessStep: (bomId: string, stepId: string) =>
    request.delete(`/bom-scope/process-steps/${bomId}/${stepId}`),
  reorderProcessSteps: (bomId: string, ids: string[]) =>
    request.post(`/bom-scope/process-steps/${bomId}/reorder`, { ids }),

  // v4.7: 3D 编辑器场景状态持久化
  get3DEditorState: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/3d-editor-state/${bomId}`)),
  save3DEditorState: (bomId: string, sceneState: any) =>
    request.put(`/bom-scope/3d-editor-state/${bomId}`, { scene_state: sceneState }),

  getBOMStatistics: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/statistics`)),
  getBOMCostBreakdown: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/cost-breakdown`)),
  getBOMMaterialUsage: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/material-usage`)),
  getBOMLeadTime: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/lead-time`)),

  listProjectsWithStats: () =>
    requestWithRetry(() => request.get('/bom-scope/projects/stats')),
  listBatchesWithStats: (projectId?: string) =>
    requestWithRetry(() => request.get('/bom-scope/batches/stats', { params: { project_id: projectId } })),
  listProductsWithStats: (batchId?: string) =>
    requestWithRetry(() => request.get('/bom-scope/products/stats', { params: { batch_id: batchId } })),

  getBOMComparison: (bomIds: string[]) =>
    requestWithRetry(() => request.get('/bom-scope/compare', { params: { bom_ids: bomIds.join(',') } })),
  getBOMDiff: (sourceBomId: string, targetBomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${sourceBomId}/diff/${targetBomId}`)),

  getBOMRevisionHistory: (bomId: string, params?: { page?: number; page_size?: number }) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/revisions`, { params })),
  getBOMRevision: (bomId: string, revisionId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/revisions/${revisionId}`)),

  getBOMValidationRules: () =>
    requestWithRetry(() => request.get('/bom-scope/validation-rules')),
  validateBOMStructure: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/validate/structure`)),
  validateBOMCost: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/validate/cost`)),
  validateBOMLeadTime: (bomId: string) =>
    requestWithRetry(() => request.get(`/bom-scope/${bomId}/validate/lead-time`)),

  getSystemStatus: () =>
    requestWithRetry(() => request.get('/bom-scope/system-status')),
  getHealthCheck: () =>
    requestWithRetry(() => request.get('/health')),
}

export { formatApiError, isNetworkError, isBackendUnavailable }