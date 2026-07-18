import { ref, reactive, shallowRef } from 'vue'
import { bomGuardAPI } from '@/api/bom-guard'
import type { BomScope, RiskLevel } from '@/types/bom-guard'

/**
 * useBomWriteGuard — BOM 写操作保护 composable
 *
 * 拦截 BOM 写操作,当后端 RequireBOMGuardApproval 中间件返回 403 时:
 * 1. 弹出直接审批对话框
 * 2. 用户输入分级密码,创建直接审批请求
 * 3. 低风险(1级): 用户自审通过 → 自动重试写请求
 * 4. 中/高风险(2-3级): 等待其他审批人审批 → 轮询状态 → 通过后重试
 * 5. 审批通过后,携带 X-BOM-Guard-Session-ID + X-BOM-Guard-Request-ID 头重试写请求
 */

export interface GuardedWriteOptions<T = unknown> {
  /** 实际的写请求函数(返回 Promise) */
  apiCall: () => Promise<T>
  /** 目标 BOM ID */
  bomId: string
  /** BOM 作用域 */
  scope: BomScope
  /** 操作类型(create/update/delete/sync/rollback 等) */
  action: string
  /** 用户级操作密码(可选,用于 RequireOperationPassword 中间件) */
  operationPassword?: string
  /** 请求理由(可选) */
  reason?: string
}

export interface DirectApprovalState {
  sessionId: string
  requestId: string
  riskLevel: RiskLevel
  requiredLevels: number
  currentLevel: number
  status: string
  stepIds: string[]
}

// ─── 模块级单例状态(所有 useBomWriteGuard 调用共享同一份状态) ───
const dialogVisible = ref(false)
const creating = ref(false)
const submitting = ref(false)
const polling = ref(false)
const errorMsg = ref('')
// 并发写保护:同一时间只允许一个写操作处于审批流程中
const writeInProgress = ref(false)
const approval = reactive<DirectApprovalState>({
  sessionId: '',
  requestId: '',
  riskLevel: 'high' as RiskLevel,
  requiredLevels: 3,
  currentLevel: 1,
  status: 'pending',
  stepIds: [],
})
const pendingWrite = shallowRef<GuardedWriteOptions | null>(null)
// 各层级审批步骤的详细状态(供对话框可视化展示)
const stepStatuses = ref<Array<{ level: number; status: string; reviewerId?: string; comment?: string; reviewedAt?: string }>>([])
let pollTimer: ReturnType<typeof setInterval> | null = null
let writeResolve: ((value: unknown) => void) | null = null
let writeReject: ((reason: unknown) => void) | null = null

export function useBomWriteGuard() {

  /**
   * guardedWrite — 拦截 BOM 写操作
   * 尝试执行写请求,若后端返回 BOM_GUARD_APPROVAL_REQUIRED 则发起直接审批流程
   *
   * 判断逻辑:
   * 1. 优先检查结构化 error_code === 'BOM_GUARD_APPROVAL_REQUIRED'(精确)
   * 2. 兼容旧逻辑:status===403 且 message 含特征关键词(降级)
   */
  async function guardedWrite<T = unknown>(options: GuardedWriteOptions<T>): Promise<T> {
    // 并发写保护:已有写操作在审批中时,拒绝新的写操作
    if (writeInProgress.value) {
      throw new Error('已有 BOM 写操作正在审批流程中,请等待当前审批完成或取消后再试')
    }
    try {
      // 第一次尝试直接写入
      return await options.apiCall()
    } catch (err: unknown) {
      const error = err as { status?: number; message?: string; errorCode?: string }
      // 精确判断:后端返回的 error_code 字段
      const isGuardRequired = error?.errorCode === 'BOM_GUARD_APPROVAL_REQUIRED'
      // 降级判断:无 error_code 时用 status + message 特征词(兼容旧后端)
      const isLegacyGuard = !isGuardRequired &&
        error?.status === 403 &&
        typeof error.message === 'string' &&
        (error.message.includes('BOM_GUARD') || error.message.includes('审批流程'))

      if (isGuardRequired || isLegacyGuard) {
        writeInProgress.value = true
        pendingWrite.value = options
        dialogVisible.value = true
        errorMsg.value = ''
        stepStatuses.value = []
        // 返回一个等待审批完成后 resolve 的 Promise
        return new Promise<T>((resolve, reject) => {
          writeResolve = resolve as (value: unknown) => void
          writeReject = reject
        })
      }
      throw err
    }
  }

  /**
   * createApproval — 创建直接审批请求
   * 用户输入分级密码后调用
   */
  async function createApproval(levelPasswords: string[]): Promise<void> {
    if (!pendingWrite.value) return
    creating.value = true
    errorMsg.value = ''
    try {
      const result = await bomGuardAPI.createDirectApproval({
        bom_id: pendingWrite.value.bomId,
        bom_scope: pendingWrite.value.scope,
        action: pendingWrite.value.action,
        request_reason: pendingWrite.value.reason || '',
        level_passwords: levelPasswords,
      })
      approval.sessionId = result.session_id
      approval.requestId = result.request_id
      approval.riskLevel = result.risk_level
      approval.requiredLevels = result.required_levels
      approval.currentLevel = 1
      approval.status = 'pending'
      approval.stepIds = result.step_ids

      // 低风险(1级): 用户可以立即自审
      if (result.required_levels === 1 && levelPasswords.length >= 1) {
        await submitApproval(1, levelPasswords[0], true, '自审通过')
      }
    } catch (err: unknown) {
      const error = err as { message?: string }
      errorMsg.value = error.message || '创建审批请求失败'
      throw err
    } finally {
      creating.value = false
    }
  }

  /**
   * submitApproval — 提交审批步骤
   * 审批人输入密码后调用
   */
  async function submitApproval(
    level: number,
    password: string,
    approve: boolean,
    comment?: string,
  ): Promise<void> {
    if (!approval.requestId) return
    submitting.value = true
    errorMsg.value = ''
    try {
      const result = await bomGuardAPI.submitDirectStep(approval.requestId, level, {
        password,
        approve,
        comment: comment || '',
      })
      approval.status = result.new_status
      approval.currentLevel = result.request.current_level || approval.currentLevel

      // submitDirectStep 只返回单个 step,不包含全部 steps
      // stepStatuses 将在 startPolling 调用 getDirectApprovalStatus 时更新
      // 这里仅更新当前提交的 step 状态
      const submittedStep = result.step
      if (submittedStep) {
        const existing = stepStatuses.value.find(s => s.level === submittedStep.level)
        if (existing) {
          existing.status = submittedStep.status
        } else {
          stepStatuses.value.push({
            level: submittedStep.level,
            status: submittedStep.status,
          })
        }
      }

      if (result.all_approved) {
        // 审批全部通过,重试写请求
        await retryWriteWithGuard()
      } else if (result.remaining_steps > 0) {
        // 还有待审批步骤,开始轮询
        startPolling()
      }
    } catch (err: unknown) {
      const error = err as { message?: string }
      errorMsg.value = error.message || '审批提交失败'
      throw err
    } finally {
      submitting.value = false
    }
  }

  /**
   * retryWriteWithGuard — 携带 guard 头重试写请求
   */
  async function retryWriteWithGuard(): Promise<void> {
    if (!pendingWrite.value || !approval.sessionId || !approval.requestId) return

    const options = pendingWrite.value
    const guardHeaders: Record<string, string> = {
      'X-BOM-Guard-Session-ID': approval.sessionId,
      'X-BOM-Guard-Request-ID': approval.requestId,
    }
    if (options.operationPassword) {
      guardHeaders['X-Operation-Password'] = options.operationPassword
    }

    try {
      // 重新执行原始写请求,但注入 guard 头
      // 通过临时修改 apiCall 的请求配置来实现
      // 注意: apiCall 是一个闭包,我们需要另一种方式注入头
      // 解决方案: 使用全局请求拦截,通过 sessionStorage 临时存储 guard 头
      const guardConfig = JSON.stringify(guardHeaders)
      sessionStorage.setItem('bom_guard_headers', guardConfig)

      const result = await options.apiCall()
      sessionStorage.removeItem('bom_guard_headers')
      writeInProgress.value = false
      closeDialog()
      writeResolve?.(result)
      writeResolve = null
      writeReject = null
    } catch (err: unknown) {
      sessionStorage.removeItem('bom_guard_headers')
      const error = err as { message?: string }
      errorMsg.value = error.message || '重试写请求失败'
      writeInProgress.value = false
      writeReject?.(err)
      writeReject = null
      writeResolve = null
    }
  }

  /**
   * startPolling — 轮询审批状态(多级审批时等待其他审批人)
   */
  function startPolling(intervalMs = 5000): void {
    stopPolling()
    polling.value = true
    pollTimer = setInterval(async () => {
      if (!approval.requestId) {
        stopPolling()
        return
      }
      try {
        const result = await bomGuardAPI.getDirectApprovalStatus(approval.requestId)
        const req = result.request
        approval.status = req.status
        approval.currentLevel = req.current_level

        // 更新各层级步骤状态(getDirectApprovalStatus 返回 steps 为独立字段)
        if (result.steps && Array.isArray(result.steps)) {
          stepStatuses.value = (result.steps as Array<{ level: number; status: string; reviewer_id?: string; review_comment?: string; reviewed_at?: string }>).map(s => ({
            level: s.level,
            status: s.status,
            reviewerId: s.reviewer_id,
            comment: s.review_comment,
            reviewedAt: s.reviewed_at,
          }))
        }

        if (req.status === 'approved') {
          stopPolling()
          await retryWriteWithGuard()
        } else if (req.status === 'rejected' || req.status === 'canceled') {
          stopPolling()
          errorMsg.value = `审批已${req.status === 'rejected' ? '拒绝' : '取消'}`
          writeInProgress.value = false
          writeReject?.(new Error(errorMsg.value))
          writeReject = null
          writeResolve = null
        }
      } catch {
        // 轮询错误忽略,继续重试
      }
    }, intervalMs)
  }

  /**
   * stopPolling — 停止轮询
   */
  function stopPolling(): void {
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
    polling.value = false
  }

  /**
   * cancelApproval — 取消审批
   */
  async function cancelApproval(): Promise<void> {
    if (!approval.requestId) return
    try {
      await bomGuardAPI.cancelDirectApproval(approval.requestId)
      stopPolling()
      writeInProgress.value = false
      closeDialog()
      writeReject?.(new Error('审批已取消'))
      writeReject = null
      writeResolve = null
    } catch (err: unknown) {
      const error = err as { message?: string }
      errorMsg.value = error.message || '取消审批失败'
    }
  }

  /**
   * closeDialog — 关闭对话框
   */
  function closeDialog(): void {
    dialogVisible.value = false
    stopPolling()
    errorMsg.value = ''
    writeInProgress.value = false
    pendingWrite.value = null
    stepStatuses.value = []
    approval.sessionId = ''
    approval.requestId = ''
    approval.status = 'pending'
    approval.currentLevel = 1
    approval.stepIds = []
  }

  return {
    // 状态
    dialogVisible,
    creating,
    submitting,
    polling,
    errorMsg,
    writeInProgress,
    approval,
    pendingWrite,
    stepStatuses,
    // 方法
    guardedWrite,
    createApproval,
    submitApproval,
    cancelApproval,
    closeDialog,
    stopPolling,
  }
}

/**
 * getGuardHeaders — 从 sessionStorage 读取 guard 头(供请求拦截器使用)
 * 在 request.ts 的 stampHeaders 中调用,将 guard 头注入到所有 BOM 写请求中
 */
export function getGuardHeaders(): Record<string, string> | null {
  const raw = sessionStorage.getItem('bom_guard_headers')
  if (!raw) return null
  try {
    return JSON.parse(raw) as Record<string, string>
  } catch {
    return null
  }
}

/**
 * clearGuardHeaders — 清除 guard 头
 */
export function clearGuardHeaders(): void {
  sessionStorage.removeItem('bom_guard_headers')
}
