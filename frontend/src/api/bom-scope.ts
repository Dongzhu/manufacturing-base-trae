import { request } from '@/utils/http'

// 三级BOM管理 API
export const bomScopeAPI = {
  // 项目下拉选项（轻量级列表）
  listProjectOptions: () => request.get('/bom-scope/projects/options'),

  // 项目级BOM
  listProjectBOMs: (projectId: string) => request.get(`/bom-scope/project/${projectId}`),
  getProjectBOMsTree: (projectId: string) => request.get(`/bom-scope/project/${projectId}/tree`),
  createProjectBOM: (projectId: string, data: any) => request.post(`/bom-scope/project/${projectId}`, data),
  getProjectBOM: (projectId: string, bomId: string) => request.get(`/bom-scope/project/${projectId}/${bomId}`),
  updateProjectBOM: (projectId: string, bomId: string, data: any) => request.put(`/bom-scope/project/${projectId}/${bomId}`, data),
  deleteProjectBOM: (projectId: string, bomId: string) => request.delete(`/bom-scope/project/${projectId}/${bomId}`),

  // 批次级BOM
  listBatchBOMs: (batchId: string) => request.get(`/bom-scope/batch/${batchId}`),
  createBatchBOM: (batchId: string, data: any) => request.post(`/bom-scope/batch/${batchId}`, data),
  getBatchBOM: (batchId: string, bomId: string) => request.get(`/bom-scope/batch/${batchId}/${bomId}`),
  updateBatchBOM: (batchId: string, bomId: string, data: any) => request.put(`/bom-scope/batch/${batchId}/${bomId}`, data),
  deleteBatchBOM: (batchId: string, bomId: string) => request.delete(`/bom-scope/batch/${batchId}/${bomId}`),

  // 产品级BOM
  listProductBOMs: (productId: string) => request.get(`/bom-scope/product/${productId}`),
  createProductBOM: (productId: string, data: any) => request.post(`/bom-scope/product/${productId}`, data),
  getProductBOM: (productId: string, bomId: string) => request.get(`/bom-scope/product/${productId}/${bomId}`),
  updateProductBOM: (productId: string, bomId: string, data: any) => request.put(`/bom-scope/product/${productId}/${bomId}`, data),
  deleteProductBOM: (productId: string, bomId: string) => request.delete(`/bom-scope/product/${productId}/${bomId}`),

  // BOM物料项递归树
  getBOMItemTree: (bomId: string) => request.get(`/bom-scope/${bomId}/item-tree`),

  // 关系图/画布数据
  getRelationshipGraph: (projectId: string) => request.get(`/bom-scope/projects/${projectId}/relationship-graph`),
  getCanvasGraph: (bomId: string) => request.get(`/bom-scope/canvas-graph/${bomId}`),

  // BOM继承关系
  createInheritance: (data: any) => request.post('/bom-scope/inherit', data),
  deleteInheritance: (id: string) => request.delete(`/bom-scope/inherit/${id}`),
  listChildBOMs: (parentBomId: string) => request.get(`/bom-scope/inherit/children/${parentBomId}`),
  getParentBOM: (childBomId: string) => request.get(`/bom-scope/inherit/parent/${childBomId}`),

  // BOM组装关系
  createAssembly: (data: any) => request.post('/bom-scope/assemble', data),
  deleteAssembly: (id: string) => request.delete(`/bom-scope/assemble/${id}`),
  listComponentBOMs: (assemblyBomId: string) => request.get(`/bom-scope/assemble/components/${assemblyBomId}`),

  // BOM覆盖管理
  createOverride: (data: any) => request.post('/bom-scope/override', data),
  updateOverride: (id: string, data: any) => request.put(`/bom-scope/override/${id}`, data),
  deleteOverride: (id: string) => request.delete(`/bom-scope/override/${id}`),
  listOverrides: (bomId: string) => request.get(`/bom-scope/override/${bomId}`),

  // BOM展开（合并继承+覆盖后的完整BOM）
  expandBOM: (bomId: string) => request.get(`/bom-scope/expand/${bomId}`),

  // 批量操作
  batchCreateItems: (data: any) => request.post('/bom-scope/items/batch-create', data),
  batchUpdateItems: (data: any) => request.post('/bom-scope/items/batch-update', data),
  batchDeleteItems: (data: any) => request.post('/bom-scope/items/batch-delete', data),

  // 校验
  validateBOM: (bomId: string) => request.get(`/bom-scope/validate/${bomId}`),
  crossLevelConsistency: (bomId: string) => request.get(`/bom-scope/consistency/${bomId}`),

  // 同步规则
  createSyncRule: (data: any) => request.post('/bom-scope/sync-rules', data),
  listSyncRules: () => request.get('/bom-scope/sync-rules'),
  executeSyncRule: (id: string) => request.post(`/bom-scope/sync-rules/${id}/execute`),

  // 变更通知
  listNotifications: () => request.get('/bom-scope/notifications'),
  ackNotification: (id: string) => request.post(`/bom-scope/notifications/${id}/ack`),

  // 配置模板
  listConfigTemplates: () => request.get('/bom-scope/config-templates'),
  createConfigTemplate: (data: any) => request.post('/bom-scope/config-templates', data),
  getConfigTemplate: (id: string) => request.get(`/bom-scope/config-templates/${id}`),
  previewConfigTemplate: (data: any) => request.post('/bom-scope/config-templates/preview', data),

  // BOM优化建议
  suggestOptimizations: (bomId: string) => request.get(`/bom-scope/optimize/${bomId}`),
}
