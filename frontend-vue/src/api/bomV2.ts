import request from './request'

// ====================
// 三级 BOM V2 增强 API
// ====================

export interface BOMLevelBOM {
  id: string
  bom_no: string
  version: string
  status: string
  is_active: boolean
  project_id?: string
  batch_id?: string
  product_id: string
  bom_scope: 'project' | 'batch' | 'product'
  remark?: string
  created_at: string
  [key: string]: unknown
}

export interface ValidationIssue {
  severity: 'error' | 'warning' | 'info'
  code: string
  message: string
  entity_type: string
  entity_id: string
  field?: string
}

export interface ValidationResult {
  bom_id: string
  has_error: boolean
  issues: ValidationIssue[]
  summary: { error: number; warning: number; info: number }
}

export interface BatchOpResult {
  operation_id: string
  total_count: number
  success_count: number
  failed_count: number
  errors?: string[]
  duration: number
}

export interface BOMSyncRule {
  id: string
  source_bom_id: string
  source_scope: string
  target_bom_id: string
  target_scope: string
  sync_direction: 'upward' | 'downward' | 'bidirectional'
  sync_strategy: 'full' | 'incremental' | 'manual'
  conflict_rule: 'source_wins' | 'target_wins' | 'manual'
  auto_notify: boolean
  is_active: boolean
  last_sync_at?: string
  remark?: string
  [key: string]: unknown
}

export interface SyncResult {
  source_bom_id: string
  target_bom_id: string
  sync_type: string
  added_items: unknown[]
  updated_items: unknown[]
  removed_items: string[]
  notifications: unknown[]
  duration: number
}

export interface BOMChangeNotification {
  id: string
  bom_id: string
  bom_scope: string
  change_type: string
  severity: 'info' | 'warning' | 'critical'
  status: 'pending' | 'acknowledged' | 'resolved' | 'ignored'
  changed_by?: string
  created_at: string
  [key: string]: unknown
}

export interface BOMConfigTemplate {
  id: string
  name: string
  code: string
  description?: string
  industry_type: string
  scope: string
  template_data: unknown
  formulas?: unknown[]
  reference_rules?: unknown[]
  is_active: boolean
  usage_count: number
  tags?: string
  version: string
}

export interface BOMConfigRule {
  id: string
  template_id: string
  name: string
  rule_type: 'condition' | 'formula' | 'reference' | 'calculation'
  priority: number
  condition?: unknown
  action?: unknown
  formula?: string
  target_field?: string
  description?: string
  is_active: boolean
}

export interface OptimizationSuggestion {
  type: string
  severity: 'low' | 'medium' | 'high'
  title: string
  description: string
  impact: string
  est_savings?: number
}

// ---- 三级 BOM CRUD ----

export function listProjectBOMs(projectId: string, params?: { correlation_id?: string }) {
  return request.get<unknown, BOMLevelBOM[]>(`/bom-scope/project/${projectId}`, { params })
}
export function createProjectBOM(projectId: string, data: { bom_no: string; version: string; remark?: string }) {
  return request.post<unknown, BOMLevelBOM>(`/bom-scope/project/${projectId}`, data)
}

export function listBatchBOMs(batchId: string) {
  return request.get<unknown, BOMLevelBOM[]>(`/bom-scope/batch/${batchId}`)
}
export function createBatchBOM(batchId: string, data: { parent_bom_id: string; bom_no: string; version: string; remark?: string }) {
  return request.post<unknown, BOMLevelBOM>(`/bom-scope/batch/${batchId}`, data)
}

export function listProductBOMs(productId: string) {
  return request.get<unknown, BOMLevelBOM[]>(`/bom-scope/product/${productId}`)
}

// ---- 批量操作 ----

export function batchCreateBOMItems(bomId: string, items: Array<{ material_id: string; quantity: number; unit?: string; position_no?: string; is_key_part?: boolean }>) {
  return request.post<unknown, BatchOpResult>(`/bom-scope/items/batch-create`, { bom_id: bomId, items })
}

export function batchUpdateBOMItems(items: Array<{ id: string; quantity?: number; unit?: string; unit_price?: number; position_no?: string; is_key_part?: boolean }>) {
  return request.post<unknown, BatchOpResult>(`/bom-scope/items/batch-update`, { items })
}

export function batchDeleteBOMItems(itemIds: string[]) {
  return request.post<unknown, BatchOpResult>(`/bom-scope/items/batch-delete`, { item_ids: itemIds })
}

// ---- 校验 ----

export function validateBOM(bomId: string) {
  return request.get<unknown, ValidationResult>(`/bom-scope/validate/${bomId}`)
}

export function checkConsistency(bomId: string) {
  return request.get<unknown, { bom_id: string; issues: ValidationIssue[] }>(`/bom-scope/consistency/${bomId}`)
}

// ---- 同步引擎 ----

export function listSyncRules(bomId?: string) {
  return request.get<unknown, BOMSyncRule[]>(`/bom-scope/sync-rules`, { params: { bom_id: bomId } })
}
export function createSyncRule(data: Partial<BOMSyncRule>) {
  return request.post<unknown, BOMSyncRule>(`/bom-scope/sync-rules`, data)
}
export function executeSyncRule(ruleId: string) {
  return request.post<unknown, SyncResult>(`/bom-scope/sync-rules/${ruleId}/execute`)
}

// ---- 变更通知 ----

export function listNotifications(params?: { bom_id?: string; status?: string; page?: number; page_size?: number }) {
  return request.get<unknown, { list: BOMChangeNotification[]; total: number }>(`/bom-scope/notifications`, { params })
}
export function acknowledgeNotification(id: string) {
  return request.post<unknown, { id: string; status: string }>(`/bom-scope/notifications/${id}/ack`)
}

// ---- 组态配置 ----

export function listConfigTemplates(params?: { scope?: string; industry_type?: string }) {
  return request.get<unknown, BOMConfigTemplate[]>(`/bom-scope/config-templates`, { params })
}
export function getConfigTemplate(id: string) {
  return request.get<unknown, { template: BOMConfigTemplate; rules: BOMConfigRule[] }>(`/bom-scope/config-templates/${id}`)
}
export function createConfigTemplate(data: Partial<BOMConfigTemplate>) {
  return request.post<unknown, BOMConfigTemplate>(`/bom-scope/config-templates`, data)
}
export function previewConfigTemplate(templateId: string, baseBOMId: string, params: Record<string, unknown> = {}) {
  return request.post<unknown, { template: BOMConfigTemplate; rule_count: number; items: unknown[]; params: unknown }>(
    `/bom-scope/config-templates/preview`,
    { template_id: templateId, base_bom_id: baseBOMId, params }
  )
}

// ---- 优化建议 ----

export function suggestBOMOptimizations(bomId: string) {
  return request.get<unknown, { bom_id: string; suggestions: OptimizationSuggestion[]; total: number }>(`/bom-scope/optimize/${bomId}`)
}

// ====================
// v3.1 新增：版本控制 / 替代件 / 关系
// ====================

// ---- 版本控制 ----

export interface BOMVersionInfo {
  id: string
  bom_id: string
  version: string
  change_note: string
  changed_by?: string
  changed_by_name?: string
  created_at: string
  change_summary?: { added: number; updated: number; removed: number; total: number }
}

export interface BOMItemSnapshot {
  id: string
  material_id: string
  material_code?: string
  material_name?: string
  quantity: number
  unit: string
  unit_price: number
  position_no: string
  is_key_part: boolean
  level: number
  subsystem_code?: string
  process_stage?: string
}

export interface VersionDiff {
  bom_id: string
  version_a: string
  version_b: string
  added: BOMItemSnapshot[]
  updated: Array<{
    item_id: string
    material_id: string
    before: BOMItemSnapshot
    after: BOMItemSnapshot
    changed_fields: string[]
  }>
  removed: BOMItemSnapshot[]
  unchanged_count: number
  stats: { added: number; updated: number; removed: number; total: number }
}

export function listBOMVersions(bomId: string) {
  return request.get<unknown, BOMVersionInfo[]>(`/bom-scope/versions/${bomId}`)
}
export function createBOMSnapshot(bomId: string, changeNote: string) {
  return request.post<unknown, BOMVersionInfo>(`/bom-scope/versions/${bomId}/snapshot`, { change_note: changeNote })
}
export function compareBOMVersions(bomId: string, versionA: string, versionB: string) {
  return request.post<unknown, VersionDiff>(`/bom-scope/versions/diff`, {
    bom_id: bomId, version_a: versionA, version_b: versionB,
  })
}
export function rollbackBOMVersion(bomId: string, targetVersion: string, reason: string) {
  return request.post<unknown, { bom_id: string; target_version: string; rolled_back: boolean }>(
    `/bom-scope/versions/rollback`, { bom_id: bomId, target_version: targetVersion, reason }
  )
}

// ---- 替代件 ----

export interface BOMItemSubstitute {
  id: string
  bom_item_id: string
  material_id: string
  priority: number
  remark?: string
  created_at: string
  [key: string]: unknown
}

export interface SubstituteSuggestion {
  material_id: string
  material_code: string
  material_name: string
  spec: string
  unit: string
  unit_price: number
  available_stock: number
  match_score: number
  reason: string
  priority: number
}

export function listItemSubstitutes(itemId: string) {
  return request.get<unknown, BOMItemSubstitute[]>(`/bom-scope/items/${itemId}/substitutes`)
}
export function addItemSubstitute(itemId: string, data: { material_id: string; priority?: number; ratio?: number; remark?: string }) {
  return request.post<unknown, BOMItemSubstitute>(`/bom-scope/items/${itemId}/substitutes`, data)
}
export function removeItemSubstitute(subId: string) {
  return request.delete<unknown, { deleted: boolean }>(`/bom-scope/substitutes/${subId}`)
}
export function suggestSubstitutes(materialId: string, requiredQty: number = 0) {
  return request.get<unknown, SubstituteSuggestion[]>(`/bom-scope/substitutes/suggest/${materialId}`, { params: { qty: requiredQty } })
}

// ---- BOM 关系 ----

export interface BOMRelations {
  bom_id: string
  inheritances: unknown[]
  assemblies: unknown[]
  overrides: unknown[]
  parents: unknown[]
  components: unknown[]
}

export function listBOMRelations(bomId: string) {
  return request.get<unknown, BOMRelations>(`/bom-scope/relations/${bomId}`)
}

// ---- 组态应用 ----

export interface ApplyConfigTemplateResult {
  template_id: string
  base_bom_id: string
  applied_rules: number
  updated_items: number
  added_items: number
  removed_items: number
  new_version: string
  change_summary: Record<string, unknown>
}

export function applyConfigTemplate(templateId: string, baseBOMId: string, params: Record<string, unknown> = {}, remark = '') {
  return request.post<unknown, ApplyConfigTemplateResult>(
    `/bom-scope/config-templates/${templateId}/apply`,
    { base_bom_id: baseBOMId, params, remark }
  )
}

// ---- 优化建议（v3.1 增强版）----

export interface OptimizationSuggestionV31 {
  id: string
  type: 'duplicate' | 'qty_abnormal' | 'zero_price' | 'substitute_recommend' | 'stock_short'
  severity: 'high' | 'medium' | 'low' | 'info'
  message: string
  entity_type: 'BOM' | 'BOMItem'
  entity_id: string
  field?: string
  current_value?: unknown
  suggested_value?: unknown
  impact_score: number
  action: 'apply' | 'skip' | 'manual'
  auto_applicable: boolean
}

export function getBOMOptimizations(bomId: string) {
  return request.get<unknown, { bom_id: string; suggestions: OptimizationSuggestionV31[]; total: number }>(`/bom-scope/optimize/${bomId}`)
}

// ---- Excel 导入/导出（前端直连，V3.1）----

export function importBOMExcel(bomId: string, file: File) {
  const formData = new FormData()
  formData.append('bom_id', bomId)
  formData.append('file', file)
  return request.post<unknown, BatchOpResult>(`/bom-scope/items/import`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}
export function exportBOMExcelURL(bomId: string) {
  // 前端拿到 token 后拼 URL 直接下载
  const token = localStorage.getItem('access_token') || ''
  return `/api/v1/bom-scope/items/export?bom_id=${bomId}&token=${encodeURIComponent(token)}`
}
