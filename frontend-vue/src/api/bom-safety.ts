import { request } from '@/api/request'

// 作用域级二层防篡改密码：commit/rollback/approve 时通过 X-Scope-Password 请求头发送
function withScopePwd(scopePassword?: string) {
  if (!scopePassword) return {}
  return { headers: { 'X-Scope-Password': scopePassword } }
}

// 用户级操作密码：setScopePassword 时通过 X-Operation-Password 请求头发送
function withOpPwd(operationPassword?: string) {
  if (!operationPassword) return {}
  return { headers: { 'X-Operation-Password': operationPassword } }
}

// BOM 安全管线 API（沙箱编辑 / 作用域密码 / 操作前备份 / 高危审核）
export const bomSafetyApi = {
  // ─── 沙箱会话 ───────────────────────────────────────────────
  createSandbox: (bomId: string, scope: string) =>
    request.post(`/bom-scope/sandbox/session/${bomId}`, { scope }),
  getSandbox: (sessionId: string) =>
    request.get(`/bom-scope/sandbox/${sessionId}`),
  updateSandboxItem: (sessionId: string, itemId: string, patch: Record<string, any>) =>
    request.put(`/bom-scope/sandbox/${sessionId}/items/${itemId}`, patch),
  deleteSandboxItem: (sessionId: string, itemId: string) =>
    request.delete(`/bom-scope/sandbox/${sessionId}/items/${itemId}`),
  commitSandbox: (sessionId: string, scopePassword: string) =>
    request.post(`/bom-scope/sandbox/${sessionId}/commit`, {}, withScopePwd(scopePassword)),
  discardSandbox: (sessionId: string) =>
    request.post(`/bom-scope/sandbox/${sessionId}/discard`),

  // ─── 作用域密码 ─────────────────────────────────────────────
  setScopePassword: (scope: string, refId: string, password: string, op?: string) =>
    request.post('/bom-scope/scope-passwords', {
      scope,
      scope_ref_id: refId,
      password,
    }, withOpPwd(op)),
  verifyScopePassword: (scope: string, refId: string, password: string) =>
    request.post('/bom-scope/scope-passwords/verify', { scope, scope_ref_id: refId, password }),
  getScopePasswordStatus: (scope: string, refId: string) =>
    request.get('/bom-scope/scope-passwords/status', { params: { scope, scope_ref_id: refId } }),

  // ─── 操作前备份 ─────────────────────────────────────────────
  listBackups: (bomId: string, page = 1, pageSize = 20) =>
    request.get(`/bom-scope/backups/${bomId}`, { params: { page, page_size: pageSize } }),
  rollback: (operationId: string, scopePassword: string) =>
    request.post(`/bom-scope/backups/rollback/${operationId}`, {}, withScopePwd(scopePassword)),

  // ─── 高危审核 ───────────────────────────────────────────────
  listApprovals: (params?: { status?: string; scope?: string; page?: number; page_size?: number }) =>
    request.get('/bom-scope/approvals', { params }),
  submitApproval: (payload: Record<string, any>) =>
    request.post('/bom-scope/approvals/submit', payload),
  approveRequest: (id: string, comment: string, scopePassword: string) =>
    request.post(`/bom-scope/approvals/${id}/approve`, { comment }, withScopePwd(scopePassword)),
  rejectRequest: (id: string, comment: string) =>
    request.post(`/bom-scope/approvals/${id}/reject`, { comment }),
}
