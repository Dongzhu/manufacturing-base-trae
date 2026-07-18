import type { FlowLineId, ProcessStageKey } from '@/config/processFlow'
import { STAGE_MAP } from '@/config/processFlow'

export type ProjectRelationType = 'related' | 'child' | 'cross' | 'split_from'

export interface ProjectRelation {
  id: string
  source_project_id: string
  target_project_id: string
  relation_type: ProjectRelationType
  remark?: string
  created_at?: string
  target_project?: Project
}
export type BatchLifecycle = 'active' | 'split' | 'merged' | 'closed'

export type ProjectStatus = 'planning' | 'executing' | 'delivering' | 'completed'

export interface Project {
  id: string
  code: string
  name: string
  customer: string
  customer_id?: string
  customer_name?: string
  flow_line_id: FlowLineId
  status: ProjectStatus
  current_stage: ProcessStageKey
  root_correlation_id: string
  parent_project_id?: string | null
  remark?: string
  created_at?: string
  updated_at?: string
  [key: string]: unknown
}

export type ProjectTreeNodeType = 'project' | 'batch' | 'related_project' | 'group'

export interface ProjectTreeNode {
  key: string
  type: ProjectTreeNodeType
  id: string
  label: string
  code?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  relation_type?: string
  flow_line_id?: string
  current_stage?: string
  status?: string
  is_leaf: boolean
  disabled?: boolean
  children?: ProjectTreeNode[]
}

export type ScopeSearchHitKind =
  | 'project'
  | 'batch'
  | 'purchase_order'
  | 'production_order'
  | 'shipment'
  | 'invoice'

export interface ScopeSearchHit {
  kind: ScopeSearchHitKind
  id: string
  label: string
  subtitle?: string
  project_id?: string
  batch_id?: string
  correlation_id?: string
  match_field?: string
}

export interface GoodsBatch {
  id: string
  lot_no: string
  project_id: string
  project_name?: string
  material_id?: string
  material_name: string
  quantity: number
  unit: string
  flow_line_id: FlowLineId
  lifecycle: BatchLifecycle
  current_stage: ProcessStageKey
  correlation_id: string
  parent_batch_id?: string | null
  merged_from?: string[]
  remark?: string
  created_at?: string
  updated_at?: string
}

export interface BatchLineageEvent {
  id: string
  event_type: 'split' | 'merge'
  source_batch_ids: string[]
  target_batch_id?: string
  project_id: string
  quantity?: number
  remark?: string
  created_at: string
}

export interface ScopedEntity {
  project_id?: string
  batch_id?: string
  correlation_id?: string
}

export function computeProjectStage(batches: GoodsBatch[]): ProcessStageKey {
  const active = batches.filter((b) => b.lifecycle === 'active')
  if (active.length === 0) return 'procurement'
  let maxOrder = 0
  let stage: ProcessStageKey = 'procurement'
  for (const b of active) {
    const order = STAGE_MAP[b.current_stage]?.order ?? 0
    if (order >= maxOrder) {
      maxOrder = order
      stage = b.current_stage
    }
  }
  return stage
}

export function deriveProjectStatus(stage: ProcessStageKey): ProjectStatus {
  const order = STAGE_MAP[stage]?.order ?? 1
  if (order >= STAGE_MAP.assets.order) return 'completed'
  if (order >= STAGE_MAP.shipping.order) return 'delivering'
  if (order > STAGE_MAP.procurement.order) return 'executing'
  return 'planning'
}
