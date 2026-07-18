// BOM 数据安全编辑与数据保护机制 v3.2 — Pinia Store
// 组合式 API 风格,管理与 BOM 安全编辑流程相关的所有前端状态
import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref, computed } from 'vue'
import { bomGuardAPI } from '@/api/bom-guard'
import type {
  BOMGuardSession, BOMEditOp, BOMGuardApprovalRequest, BOMGuardSnapshot,
  BOMGuardRiskRule, StagingReport, BOMGuardBackupResult, BOMGuardCommitResult,
  BOMGuardRollbackResult, RiskLevel, BomScope,
} from '@/types/bom-guard'

type WorkflowStep =
  | 'idle' | 'editing' | 'backed_up' | 'awaiting_approval'
  | 'staging' | 'staged' | 'committing' | 'committed' | 'rolled_back'

export const useBomGuardStore = defineStore('bomGuard', () => {
  // ===== state =====
  const currentSession = ref<BOMGuardSession | null>(null)
  const editCount = ref(0)
  const riskLevel = ref<RiskLevel>('low')
  const requiredLevels = ref(1)
  const approvalRequest = ref<BOMGuardApprovalRequest | null>(null)
  const stagingReport = ref<StagingReport | null>(null)
  const snapshots = ref<BOMGuardSnapshot[]>([])
  const riskRules = ref<BOMGuardRiskRule[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const workflowStep = ref<WorkflowStep>('idle')
  const guardEnabled = ref(true) // 顶部开关,默认开

  // ===== computed =====
  const hasActiveSession = computed(() =>
    !!currentSession.value
    && workflowStep.value !== 'committed'
    && workflowStep.value !== 'rolled_back'
    && workflowStep.value !== 'idle',
  )

  const canBackup = computed(() =>
    currentSession.value !== null && editCount.value > 0 && workflowStep.value === 'editing',
  )

  const canSubmitApproval = computed(() =>
    currentSession.value !== null && workflowStep.value === 'backed_up',
  )

  const canPushStaging = computed(() =>
    approvalRequest.value?.status === 'approved' && workflowStep.value === 'awaiting_approval',
  )

  const canCommit = computed(() =>
    workflowStep.value === 'staged' && approvalRequest.value?.status === 'approved',
  )

  const isHighRisk = computed(() => riskLevel.value === 'high')

  // ===== actions =====

  function setGuardEnabled(v: boolean) {
    guardEnabled.value = v
  }

  async function loadRiskRules() {
    try {
      const res = await bomGuardAPI.listRiskRules()
      riskRules.value = res || []
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : '加载风险规则失败'
    }
  }

  async function openSession(bom_id: string, bom_scope: BomScope) {
    loading.value = true
    error.value = null
    try {
      const res = await bomGuardAPI.openSession(bom_id, bom_scope)
      currentSession.value = res
      editCount.value = 0
      workflowStep.value = 'editing'
      approvalRequest.value = null
      stagingReport.value = null
      return res
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : '打开沙箱失败'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function applyEdit(edit: BOMEditOp) {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      await bomGuardAPI.applyEdit(currentSession.value.id, edit)
      editCount.value += 1
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : '提交编辑失败'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function validateCurrent() {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      const res = await bomGuardAPI.validateSession(currentSession.value.id)
      return res
    } finally {
      loading.value = false
    }
  }

  async function createBackup(): Promise<BOMGuardBackupResult> {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      const res = await bomGuardAPI.createBackup(currentSession.value.id)
      workflowStep.value = 'backed_up'
      return res
    } finally {
      loading.value = false
    }
  }

  async function permissionCheck(action: string) {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    const res = await bomGuardAPI.permissionCheck(currentSession.value.id, action)
    riskLevel.value = res.risk_level
    requiredLevels.value = res.required_levels
    return res
  }

  async function submitApproval(payload: { action: string; request_reason: string; level_passwords: string[] }) {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      const res = await bomGuardAPI.approvalRequest(currentSession.value.id, payload)
      approvalRequest.value = res.request
      workflowStep.value = 'awaiting_approval'
      return res
    } finally {
      loading.value = false
    }
  }

  async function submitStep(payload: { level: number; password: string; comment: string; approve: boolean }) {
    if (!approvalRequest.value) throw new Error('无审批请求')
    loading.value = true
    try {
      const res = await bomGuardAPI.approvalStep(approvalRequest.value.id, payload)
      approvalRequest.value = res.request
      if (res.new_status === 'rejected') {
        workflowStep.value = 'rolled_back'
      }
      return res
    } finally {
      loading.value = false
    }
  }

  async function pushStaging(): Promise<StagingReport> {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      const res = await bomGuardAPI.pushStaging(currentSession.value.id)
      stagingReport.value = res
      if (res.overall === 'pass') {
        workflowStep.value = 'staged'
      }
      return res
    } finally {
      loading.value = false
    }
  }

  async function loadStagingReport(): Promise<StagingReport | null> {
    if (!currentSession.value) return null
    const res = await bomGuardAPI.stagingReport(currentSession.value.id)
    stagingReport.value = res
    return res
  }

  async function commit(): Promise<BOMGuardCommitResult> {
    if (!currentSession.value || !approvalRequest.value) throw new Error('无活动沙箱会话或审批未通过')
    loading.value = true
    try {
      workflowStep.value = 'committing'
      const res = await bomGuardAPI.commit(currentSession.value.id, {
        request_id: approvalRequest.value.id,
      })
      workflowStep.value = 'committed'
      return res
    } finally {
      loading.value = false
    }
  }

  async function rollback(reason: string): Promise<BOMGuardRollbackResult> {
    if (!currentSession.value) throw new Error('无活动沙箱会话')
    loading.value = true
    try {
      const res = await bomGuardAPI.rollback(currentSession.value.id, reason)
      workflowStep.value = 'rolled_back'
      return res
    } finally {
      loading.value = false
    }
  }

  async function rollbackToSnapshot(snapshotId: string, reason: string) {
    loading.value = true
    try {
      const res = await bomGuardAPI.rollbackToSnapshot(snapshotId, reason)
      workflowStep.value = 'rolled_back'
      return res
    } finally {
      loading.value = false
    }
  }

  async function loadSnapshots(bom_id: string) {
    const res = await bomGuardAPI.listSnapshots({ bom_id, limit: 50 })
    snapshots.value = res || []
  }

  function reset() {
    currentSession.value = null
    editCount.value = 0
    riskLevel.value = 'low'
    requiredLevels.value = 1
    approvalRequest.value = null
    stagingReport.value = null
    snapshots.value = []
    workflowStep.value = 'idle'
    error.value = null
  }

  return {
    // state
    currentSession, editCount, riskLevel, requiredLevels,
    approvalRequest, stagingReport, snapshots, riskRules,
    loading, error, workflowStep, guardEnabled,
    // computed
    hasActiveSession, canBackup, canSubmitApproval, canPushStaging, canCommit, isHighRisk,
    // actions
    setGuardEnabled, loadRiskRules, openSession, applyEdit, validateCurrent,
    createBackup, permissionCheck, submitApproval, submitStep,
    pushStaging, loadStagingReport, commit, rollback, rollbackToSnapshot,
    loadSnapshots, reset,
  }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useBomGuardStore, import.meta.hot))
}
