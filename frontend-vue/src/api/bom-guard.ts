import { request } from '@/api/request'
import type {
  BOMGuardSession, BOMEditOp, BOMGuardApprovalRequest, BOMGuardSnapshot,
  BOMGuardOperationLog, BOMGuardRiskRule, StagingReport, BOMGuardBackupResult,
  BOMGuardCommitResult, BOMGuardRollbackResult, RiskLevel, BomScope,
} from '@/types/bom-guard'

export const bomGuardAPI = {
  listRiskRules: () =>
    request.get<unknown, BOMGuardRiskRule[]>('/bom-guard/risk-rules'),

  openSession: (bom_id: string, bom_scope: BomScope) =>
    request.post<unknown, BOMGuardSession>('/bom-guard/operations/session/open', { bom_id, bom_scope }),

  getSession: (id: string) =>
    request.get<unknown, { session: BOMGuardSession; edit_count: number }>(`/bom-guard/operations/session/${id}`),

  applyEdit: (id: string, edit: BOMEditOp) =>
    request.post<unknown, { applied: boolean; edit: BOMEditOp }>(`/bom-guard/operations/session/${id}/edit`, edit),

  validateSession: (id: string) =>
    request.post<unknown, { checks: unknown[]; session_id: string }>(`/bom-guard/operations/session/${id}/validate`),

  createBackup: (id: string) =>
    request.post<unknown, BOMGuardBackupResult>(`/bom-guard/operations/session/${id}/backup`),

  permissionCheck: (id: string, action: string) =>
    request.post<unknown, { risk_level: RiskLevel; required_levels: number }>(
      `/bom-guard/operations/session/${id}/permission-check`,
      { action },
    ),

  approvalRequest: (id: string, payload: { action: string; request_reason: string; level_passwords: string[] }) =>
    request.post<unknown, { request: BOMGuardApprovalRequest; risk_level: RiskLevel; required_levels: number }>(
      `/bom-guard/operations/session/${id}/approval-request`,
      payload,
    ),

  approvalStep: (reqId: string, payload: { level: number; password: string; comment: string; approve: boolean }) =>
    request.post<unknown, {
      request: BOMGuardApprovalRequest
      step: { id: string; level: number; status: string }
      all_approved: boolean
      new_status: string
      remaining_steps: number
    }>(`/bom-guard/operations/approval/${reqId}/step`, payload),

  approvalStatus: (reqId: string) =>
    request.get<unknown, { request: BOMGuardApprovalRequest; steps: unknown[] }>(`/bom-guard/operations/approval/${reqId}`),

  approvalListPending: (level?: number) =>
    request.get<unknown, { items: BOMGuardApprovalRequest[]; total: number }>(
      '/bom-guard/operations/approval/pending',
      { params: { level: level || 0 } },
    ),

  approvalListMine: (page = 1, size = 20) =>
    request.get<unknown, { items: BOMGuardApprovalRequest[]; total: number }>(
      '/bom-guard/operations/approval/mine',
      { params: { page, size } },
    ),

  pushStaging: (id: string) =>
    request.post<unknown, StagingReport>(`/bom-guard/operations/session/${id}/staging`),

  stagingReport: (id: string) =>
    request.get<unknown, StagingReport>(`/bom-guard/operations/session/${id}/staging-report`),

  commit: (id: string, payload: { request_id: string }) =>
    request.post<unknown, BOMGuardCommitResult>(`/bom-guard/operations/session/${id}/commit`, payload),

  rollback: (id: string, reason: string) =>
    request.post<unknown, BOMGuardRollbackResult>(`/bom-guard/operations/session/${id}/rollback`, { reason }),

  rollbackToSnapshot: (snapshotId: string, reason: string) =>
    request.post<unknown, BOMGuardRollbackResult>(`/bom-guard/operations/rollback/snapshot/${snapshotId}`, { reason }),

  listSnapshots: (params: { bom_id?: string; session_id?: string; limit?: number }) =>
    request.get<unknown, BOMGuardSnapshot[]>('/bom-guard/operations/snapshots', { params }),

  listLogs: (params: { bom_id?: string; actor_id?: string; action?: string; page?: number; size?: number }) =>
    request.get<unknown, { items: BOMGuardOperationLog[]; total: number }>('/bom-guard/operations/logs', { params }),

  sandboxStats: () =>
    request.get<unknown, { tables: Record<string, number>; healthy: boolean; dsn_masked: string; sandbox_set: boolean }>(
      '/bom-guard/admin/sandbox-stats',
    ),

  sandboxRebuild: () =>
    request.post<unknown, { rebuilt_at: string }>('/bom-guard/admin/sandbox-rebuild'),

  // ─── 直接审批(轻量级通路,无需沙箱会话) ──────────────────
  createDirectApproval: (payload: {
    bom_id: string
    bom_scope: BomScope
    action: string
    request_reason?: string
    level_passwords: string[]
  }) =>
    request.post<unknown, {
      session_id: string
      request_id: string
      risk_level: RiskLevel
      required_levels: number
      step_ids: string[]
    }>('/bom-guard/direct-approvals', payload),

  submitDirectStep: (requestId: string, level: number, payload: {
    password: string
    approve: boolean
    comment?: string
  }) =>
    request.post<unknown, {
      request: BOMGuardApprovalRequest
      step: { id: string; level: number; status: string }
      all_approved: boolean
      new_status: string
      remaining_steps: number
    }>(`/bom-guard/direct-approvals/${requestId}/steps/${level}`, payload),

  getDirectApprovalStatus: (requestId: string) =>
    request.get<unknown, { request: BOMGuardApprovalRequest; steps: unknown[] }>(
      `/bom-guard/direct-approvals/${requestId}`,
    ),

  listDirectApprovals: (params: { mode?: 'pending' | 'mine'; level?: number; page?: number; size?: number }) =>
    request.get<unknown, {
      items: Array<{
        id: string
        session_id: string
        bom_id: string
        bom_scope: string
        action: string
        risk_level: RiskLevel
        status: string
        requester_id: string
        current_level: number
        required_levels: number
        created_at: string
      }>
      total: number
      page: number
      size: number
    }>('/bom-guard/direct-approvals', { params }),

  cancelDirectApproval: (requestId: string) =>
    request.post<unknown, { canceled: boolean }>(`/bom-guard/direct-approvals/${requestId}/cancel`),

  // ─── BOM 操作日志查询(供审计追踪面板使用) ──────────────────
  listOperationLogs: (params: {
    bom_id?: string
    actor_id?: string
    action?: string
    session_id?: string
    start_time?: number
    end_time?: number
    page?: number
    size?: number
  }) =>
    request.get<unknown, { items: BOMGuardOperationLog[]; total: number }>(
      '/bom-guard/operations/logs',
      { params },
    ),

  listSnapshotsByBOM: (bomId: string, limit = 50) =>
    request.get<unknown, BOMGuardSnapshot[]>('/bom-guard/operations/snapshots', {
      params: { bom_id: bomId, limit },
    }),
}
