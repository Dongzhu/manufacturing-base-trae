package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	"gorm.io/gorm"
)

// BOMSafetyHandler BOM 安全管线 HTTP handler
// 沙箱编辑 / 作用域密码 / 操作前备份 / 高危审核
type BOMSafetyHandler struct {
	sandbox       *prodsvc.BOMSandboxService
	backup        *prodsvc.BOMBackupService
	approvalQueue *prodsvc.BOMApprovalService
	scopePassword *prodsvc.BOMScopePasswordService
}

func NewBOMSafetyHandler(
	sandbox *prodsvc.BOMSandboxService,
	backup *prodsvc.BOMBackupService,
	approvalQueue *prodsvc.BOMApprovalService,
	scopePassword *prodsvc.BOMScopePasswordService,
) *BOMSafetyHandler {
	return &BOMSafetyHandler{
		sandbox:       sandbox,
		backup:        backup,
		approvalQueue: approvalQueue,
		scopePassword: scopePassword,
	}
}

// ─── 沙箱会话 ───────────────────────────────────────────────

// CreateSandboxSession POST /bom-scope/sandbox/session/:bomId
func (h *BOMSafetyHandler) CreateSandboxSession(c *gin.Context) {
	bomID := c.Param("bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "bomId 必填")
		return
	}
	var input struct {
		Scope string `json:"scope" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效：scope 必填")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	session, err := h.sandbox.CreateSession(c.Request.Context(), bomID, input.Scope, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, 404, "BOM 不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, session)
}

// GetSandboxData GET /bom-scope/sandbox/:sessionId
func (h *BOMSafetyHandler) GetSandboxData(c *gin.Context) {
	sessionID := c.Param("sessionId")
	data, err := h.sandbox.GetSandboxData(c.Request.Context(), sessionID)
	if err != nil {
		if errors.Is(err, prodsvc.ErrSandboxNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, data)
}

// UpdateSandboxItem PUT /bom-scope/sandbox/:sessionId/items/:itemId
func (h *BOMSafetyHandler) UpdateSandboxItem(c *gin.Context) {
	sessionID := c.Param("sessionId")
	itemID := c.Param("itemId")
	var patch map[string]interface{}
	if err := c.ShouldBindJSON(&patch); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求体无效")
		return
	}
	err := h.sandbox.UpdateSandboxItem(c.Request.Context(), sessionID, itemID, patch)
	if err != nil {
		writeSandboxErr(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteSandboxItem DELETE /bom-scope/sandbox/:sessionId/items/:itemId
func (h *BOMSafetyHandler) DeleteSandboxItem(c *gin.Context) {
	sessionID := c.Param("sessionId")
	itemID := c.Param("itemId")
	err := h.sandbox.DeleteSandboxItem(c.Request.Context(), sessionID, itemID)
	if err != nil {
		writeSandboxErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// CommitSandbox POST /bom-scope/sandbox/:sessionId/commit （敏感：用户级+作用域级密码）
func (h *BOMSafetyHandler) CommitSandbox(c *gin.Context) {
	sessionID := c.Param("sessionId")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	scopePassword := middleware.GetScopePassword(c)
	if scopePassword == "" {
		response.Error(c, http.StatusForbidden, 403, "提交沙箱需要作用域操作密码（X-Scope-Password 头）")
		return
	}
	err := h.sandbox.CommitSession(c.Request.Context(), sessionID, userID, scopePassword)
	if err != nil {
		if errors.Is(err, prodsvc.ErrScopePasswordNotSet) {
			response.Error(c, http.StatusForbidden, 403, "作用域密码未设置，请先配置")
			return
		}
		writeSandboxErr(c, err)
		return
	}
	response.OK(c, gin.H{"committed": true})
}

// DiscardSandbox POST /bom-scope/sandbox/:sessionId/discard
func (h *BOMSafetyHandler) DiscardSandbox(c *gin.Context) {
	sessionID := c.Param("sessionId")
	err := h.sandbox.DiscardSession(c.Request.Context(), sessionID)
	if err != nil {
		writeSandboxErr(c, err)
		return
	}
	response.OK(c, gin.H{"discarded": true})
}

// ─── 作用域密码 ─────────────────────────────────────────────

// SetScopePassword POST /bom-scope/scope-passwords （敏感：用户级密码）
func (h *BOMSafetyHandler) SetScopePassword(c *gin.Context) {
	var input struct {
		Scope      string `json:"scope" binding:"required"`
		ScopeRefID string `json:"scope_ref_id" binding:"required"`
		Password   string `json:"password" binding:"required,min=4"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效：scope/scope_ref_id/password 必填，密码至少 4 位")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	err := h.scopePassword.SetScopePassword(c.Request.Context(), input.Scope, input.ScopeRefID, input.Password, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"set": true})
}

// VerifyScopePassword POST /bom-scope/scope-passwords/verify
func (h *BOMSafetyHandler) VerifyScopePassword(c *gin.Context) {
	var input struct {
		Scope      string `json:"scope" binding:"required"`
		ScopeRefID string `json:"scope_ref_id" binding:"required"`
		Password   string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	err := h.scopePassword.VerifyScopePassword(c.Request.Context(), input.Scope, input.ScopeRefID, input.Password)
	if err != nil {
		if errors.Is(err, prodsvc.ErrScopePasswordNotSet) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusForbidden, 403, err.Error())
		return
	}
	response.OK(c, gin.H{"valid": true})
}

// GetScopePasswordStatus GET /bom-scope/scope-passwords/status
func (h *BOMSafetyHandler) GetScopePasswordStatus(c *gin.Context) {
	scope := c.Query("scope")
	refID := c.Query("scope_ref_id")
	if scope == "" || refID == "" {
		response.Error(c, http.StatusBadRequest, 400, "scope 和 scope_ref_id 查询参数必填")
		return
	}
	has, err := h.scopePassword.HasScopePassword(c.Request.Context(), scope, refID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"has_password": has})
}

// ─── 操作前备份 ─────────────────────────────────────────────

// ListBackups GET /bom-scope/backups/:bomId
func (h *BOMSafetyHandler) ListBackups(c *gin.Context) {
	bomID := c.Param("bomId")
	page, pageSize := parsePagination(c)
	backups, total, err := h.backup.ListBackups(c.Request.Context(), bomID, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": backups, "total": total, "page": page, "page_size": pageSize})
}

// RollbackOperation POST /bom-scope/backups/rollback/:operationId （敏感：用户级+作用域级密码）
func (h *BOMSafetyHandler) RollbackOperation(c *gin.Context) {
	operationID := c.Param("operationId")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	scopePassword := middleware.GetScopePassword(c)
	if scopePassword == "" {
		response.Error(c, http.StatusForbidden, 403, "回滚操作需要作用域操作密码（X-Scope-Password 头）")
		return
	}
	err := h.backup.Rollback(c.Request.Context(), operationID, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"rolled_back": true})
}

// ─── 高危操作审核 ───────────────────────────────────────────

// ListApprovals GET /bom-scope/approvals
func (h *BOMSafetyHandler) ListApprovals(c *gin.Context) {
	status := c.Query("status")
	scope := c.Query("scope")
	page, pageSize := parsePagination(c)
	reqs, total, err := h.approvalQueue.ListApprovals(c.Request.Context(), status, scope, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": reqs, "total": total, "page": page, "page_size": pageSize})
}

// SubmitApproval POST /bom-scope/approvals/submit
func (h *BOMSafetyHandler) SubmitApproval(c *gin.Context) {
	var input struct {
		OpType           string `json:"op_type" binding:"required"`
		Scope            string `json:"scope" binding:"required"`
		TargetBOMID      string `json:"target_bom_id" binding:"required"`
		SandboxSessionID string `json:"sandbox_session_id"`
		Payload          string `json:"payload"`
		BeforeSnapshotRef string `json:"before_snapshot_ref"`
		RequesterName    string `json:"requester_name"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	var sandboxSessionID *string
	if input.SandboxSessionID != "" {
		sandboxSessionID = &input.SandboxSessionID
	}
	var beforeSnapRef *string
	if input.BeforeSnapshotRef != "" {
		beforeSnapRef = &input.BeforeSnapshotRef
	}
	req, err := h.approvalQueue.SubmitApproval(c.Request.Context(), prodsvc.SubmitInput{
		OpType:            input.OpType,
		Scope:             input.Scope,
		TargetBOMID:       input.TargetBOMID,
		SandboxSessionID:  sandboxSessionID,
		Payload:           input.Payload,
		BeforeSnapshotRef: beforeSnapRef,
		RequesterID:       userID,
		RequesterName:     input.RequesterName,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, req)
}

// ApproveRequest POST /bom-scope/approvals/:id/approve （敏感：用户级+作用域级密码）
func (h *BOMSafetyHandler) ApproveRequest(c *gin.Context) {
	requestID := c.Param("id")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	scopePassword := middleware.GetScopePassword(c)
	var input struct {
		Comment string `json:"comment"`
	}
	_ = c.ShouldBindJSON(&input)
	err := h.approvalQueue.Approve(c.Request.Context(), requestID, userID, "", input.Comment, scopePassword)
	if err != nil {
		if errors.Is(err, prodsvc.ErrApprovalNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		if errors.Is(err, prodsvc.ErrApprovalNotPending) {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"approved": true})
}

// RejectRequest POST /bom-scope/approvals/:id/reject （敏感：用户级密码）
func (h *BOMSafetyHandler) RejectRequest(c *gin.Context) {
	requestID := c.Param("id")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	var input struct {
		Comment string `json:"comment" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "拒绝原因（comment）必填")
		return
	}
	err := h.approvalQueue.Reject(c.Request.Context(), requestID, userID, "", input.Comment)
	if err != nil {
		if errors.Is(err, prodsvc.ErrApprovalNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		if errors.Is(err, prodsvc.ErrApprovalNotPending) {
			response.Error(c, http.StatusConflict, 409, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"rejected": true})
}

// ─── 错误辅助 ───────────────────────────────────────────────

func writeSandboxErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, prodsvc.ErrSandboxNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, prodsvc.ErrSandboxNotActive):
		response.Error(c, http.StatusConflict, 409, err.Error())
	case errors.Is(err, prodsvc.ErrSandboxLockConflict):
		response.Error(c, http.StatusConflict, 409, err.Error())
	case errors.Is(err, prodsvc.ErrSandboxItemNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}

// 确保 strconv 被引用（parsePagination 内部已用，但显式声明避免未使用 import 在某些构建模式下报错）
var _ = strconv.Atoi
