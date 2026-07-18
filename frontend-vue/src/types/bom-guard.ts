// BOM 数据安全编辑与数据保护机制 v3.2 — TypeScript 类型定义
// 对应后端 model.BOMGuard* 与 service/bomguard/* 端点

export type BomScope = 'project' | 'batch' | 'product'

export type RiskLevel = 'low' | 'mid' | 'high'

export type SessionStatus =
  | 'editing'
  | 'validating'
  | 'backed_up'
  | 'awaiting_approval'
  | 'staging'
  | 'staged'
  | 'committing'
  | 'committed'
  | 'rolled_back'
  | 'expired'
  | 'failed'

export type ApprovalStatus = 'pending' | 'reviewing' | 'approved' | 'rejected' | 'canceled'

export type StepStatus = 'pending' | 'approved' | 'rejected'

export type GuardResult = 'success' | 'fail' | 'denied' | 'pending'

// 沙箱内单条编辑操作
export interface BOMEditOp {
  op: 'create' | 'update' | 'delete'
  entity_type: string
  entity_id?: string
  old_value?: Record<string, unknown>
  new_value?: Record<string, unknown>
  reason?: string
}

// 沙箱会话
export interface BOMGuardSession {
  id: string
  user_id: string
  bom_id: string
  bom_scope: BomScope
  status: SessionStatus
  edits_json?: string
  base_snapshot_id?: string
  created_at: string
  updated_at: string
  expire_at: string
}

// 审批步骤
export interface BOMGuardApprovalStep {
  id: string
  request_id: string
  level: number
  role_required: string
  password_required: boolean
  status: StepStatus
  reviewer_id?: string
  review_comment?: string
  reviewed_at?: string
}

// 审批请求
export interface BOMGuardApprovalRequest {
  id: string
  session_id: string
  bom_id: string
  bom_scope: BomScope
  action: string
  risk_level: RiskLevel
  status: ApprovalStatus
  requester_id: string
  request_reason?: string
  level_password_hashes?: string
  current_level: number
  required_levels: number
  steps?: BOMGuardApprovalStep[]
  created_at: string
  updated_at: string
  completed_at?: string
}

// 预快照
export interface BOMGuardSnapshot {
  id: string
  session_id: string
  bom_id: string
  bom_scope: BomScope
  table_name: string
  row_count: number
  payload_hash: string
  created_by: string
  created_at: string
  expire_at: string
  consumed_at?: string
}

// 操作日志
export interface BOMGuardOperationLog {
  id: string
  session_id?: string
  actor_id: string
  action: string
  entity_type: string
  entity_id?: string
  bom_id?: string
  bom_scope?: BomScope
  result: GuardResult
  error_msg?: string
  payload?: Record<string, unknown>
  ip?: string
  user_agent?: string
  created_at: string
}

// 风险规则
export interface BOMGuardRiskRule {
  id: string
  action: string
  bom_scope: BomScope | '*'
  risk_level: RiskLevel
  required_levels: number
  description?: string
}

// 测试库校验报告
export interface StagingTableDiff {
  table: string
  inserted: number
  updated: number
  deleted: number
  errors: string[]
}

export interface StagingReport {
  session_id: string
  table_diffs: StagingTableDiff[]
  fk_check: { passed: boolean; violations: string[] }
  integrity_check: { passed: boolean; issues: string[] }
  overall: 'pass' | 'fail'
  generated_at: string
}

// 备份结果
export interface BOMGuardBackupResult {
  session_id: string
  snapshot_ids: Record<string, string>
  table_row_count: Record<string, number>
  payload_hashes: Record<string, string>
  created_at: string
}

// 提交结果
export interface BOMGuardCommitResult {
  session_id: string
  request_id: string
  applied: number
  table_counts: Record<string, number>
}

// 回滚结果
export interface BOMGuardRollbackResult {
  session_id: string
  restored_table_rows: Record<string, number>
  snapshot_ids: string[]
}
