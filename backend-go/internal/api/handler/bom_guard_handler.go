// Package handler — BOM 数据安全编辑与数据保护机制 路由处理器
//
// 17 个端点,全部位于 /api/v1/bom-guard/* 之下。
// 所有写操作走完整 8 层防护链;读取走 audit log 记录但不影响业务。
package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/sandbox"
	"github.com/manufacturing-base/backend-go/internal/service/bomguard"
	"gorm.io/gorm"
)

// BOMGuardHandler BOM Guard 路由处理器
type BOMGuardHandler struct {
	db         *gorm.DB
	session    *bomguard.SessionService
	backup     *bomguard.BackupService
	risk       *bomguard.RiskService
	approval   *bomguard.ApprovalService
	staging    *bomguard.StagingService
	commit     *bomguard.CommitService
	rollback   *bomguard.RollbackService
	audit      *bomguard.AuditLogService
	sandboxCli *sandbox.Client
}

// NewBOMGuardHandler
func NewBOMGuardHandler(
	db *gorm.DB,
	session *bomguard.SessionService,
	backup *bomguard.BackupService,
	risk *bomguard.RiskService,
	approval *bomguard.ApprovalService,
	staging *bomguard.StagingService,
	commit *bomguard.CommitService,
	rollback *bomguard.RollbackService,
	audit *bomguard.AuditLogService,
	sandboxCli *sandbox.Client,
) *BOMGuardHandler {
	return &BOMGuardHandler{
		db: db, session: session, backup: backup, risk: risk,
		approval: approval, staging: staging, commit: commit,
		rollback: rollback, audit: audit, sandboxCli: sandboxCli,
	}
}

// ============================================================
// Session
// ============================================================

// OpenSession POST /bom-guard/operations/session/open
func (h *BOMGuardHandler) OpenSession(c *gin.Context) {
	var in struct {
		BOMID    string `json:"bom_id" binding:"required"`
		BOMScope string `json:"bom_scope" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	sess, err := h.session.Open(c.Request.Context(), bomguard.OpenInput{
		UserID: uid, BOMID: in.BOMID, BOMScope: in.BOMScope, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, sess)
}

// GetSession GET /bom-guard/operations/session/:id
func (h *BOMGuardHandler) GetSession(c *gin.Context) {
	id := c.Param("id")
	sess, err := h.session.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "session 不存在")
		return
	}
	edits, _ := h.session.GetEdits(c.Request.Context(), id)
	sess.EditsJSON = "" // 不返回全量 edits(可能很大)
	response.OK(c, gin.H{
		"session":   sess,
		"edit_count": len(edits),
	})
}

// ApplyEdit POST /bom-guard/operations/session/:id/edit
func (h *BOMGuardHandler) ApplyEdit(c *gin.Context) {
	id := c.Param("id")
	var ed model.BOMGuardEditOp
	if err := c.ShouldBindJSON(&ed); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	err := h.session.ApplyEdit(c.Request.Context(), bomguard.ApplyEditInput{
		SessionID: id, Edit: ed, ActorID: uid, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"applied": true, "edit": ed})
}

// ValidateSession POST /bom-guard/operations/session/:id/validate
func (h *BOMGuardHandler) ValidateSession(c *gin.Context) {
	id := c.Param("id")
	uid, _ := middleware.GetUserID(c)
	sess, err := h.session.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "session 不存在")
		return
	}
	edits, _ := h.session.GetEdits(c.Request.Context(), id)

	checks := []gin.H{}
	for _, ed := range edits {
		ok := ed.Op != "" && ed.EntityType != "" && ed.NewValue != nil
		checks = append(checks, gin.H{
			"op":          ed.Op,
			"entity_type": ed.EntityType,
			"passed":      ok,
		})
	}
	_ = h.audit.Record(c.Request.Context(), bomguard.RecordInput{
		SessionID:  &id,
		ActorID:    uid,
		Action:     model.BOMGuardOpValidate,
		EntityType: "session",
		BOMID:      &sess.BOMID,
		BOMScope:   &sess.BOMScope,
		Result:     model.BOMGuardResultSuccess,
		IP:         c.ClientIP(),
		Payload:    map[string]interface{}{"checks": checks},
	})
	_ = h.session.Transition(c.Request.Context(), id, model.BOMGuardSessionValidating, uid, c.ClientIP())
	response.OK(c, gin.H{"checks": checks, "session_id": id})
}

// CreateBackup POST /bom-guard/operations/session/:id/backup
func (h *BOMGuardHandler) CreateBackup(c *gin.Context) {
	id := c.Param("id")
	uid, _ := middleware.GetUserID(c)
	sess, err := h.session.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "session 不存在")
		return
	}
	backup, err := h.backup.CreateBackup(c.Request.Context(), bomguard.CreateBackupInput{
		SessionID: id, BOMID: sess.BOMID, BOMScope: sess.BOMScope, ActorID: uid, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "创建备份失败: "+err.Error())
		return
	}
	_ = h.session.AttachSnapshot(c.Request.Context(), id, backup.SnapshotIDs["boms"])
	_ = h.session.Transition(c.Request.Context(), id, model.BOMGuardSessionBackedUp, uid, c.ClientIP())
	response.OK(c, backup)
}

// PermissionCheck POST /bom-guard/operations/session/:id/permission-check
func (h *BOMGuardHandler) PermissionCheck(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	sess, err := h.session.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "session 不存在")
		return
	}
	riskLevel, levels := h.risk.Evaluate(body.Action, sess.BOMScope)
	_ = h.audit.Record(c.Request.Context(), bomguard.RecordInput{
		SessionID:  &id,
		ActorID:    uid,
		Action:     model.BOMGuardOpPermCheck,
		EntityType: "session",
		BOMID:      &sess.BOMID,
		BOMScope:   &sess.BOMScope,
		Result:     model.BOMGuardResultSuccess,
		IP:         c.ClientIP(),
		Payload: map[string]interface{}{
			"action":          body.Action,
			"risk_level":      riskLevel,
			"required_levels": levels,
		},
	})
	response.OK(c, gin.H{
		"risk_level":      riskLevel,
		"required_levels": levels,
	})
}

// ApprovalRequest POST /bom-guard/operations/session/:id/approval-request
func (h *BOMGuardHandler) ApprovalRequest(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Action         string   `json:"action" binding:"required"`
		RequestReason  string   `json:"request_reason"`
		LevelPasswords []string `json:"level_passwords" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	sess, err := h.session.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "session 不存在")
		return
	}
	result, err := h.approval.CreateRequest(c.Request.Context(), bomguard.CreateRequestInput{
		SessionID:      id,
		BOMID:          sess.BOMID,
		BOMScope:       sess.BOMScope,
		Action:         body.Action,
		RequesterID:    uid,
		RequestReason:  body.RequestReason,
		LevelPasswords: body.LevelPasswords,
		IP:             c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	_ = h.session.Transition(c.Request.Context(), id, model.BOMGuardSessionAwaitingAppr, uid, c.ClientIP())
	response.OK(c, result)
}

// ApprovalStep POST /bom-guard/operations/approval/:reqId/step
func (h *BOMGuardHandler) ApprovalStep(c *gin.Context) {
	reqID := c.Param("reqId")
	var body struct {
		Level   int    `json:"level" binding:"required"`
		Password string `json:"password" binding:"required"`
		Comment string `json:"comment"`
		Approve bool   `json:"approve"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	result, err := h.approval.SubmitStep(c.Request.Context(), bomguard.SubmitStepInput{
		RequestID: reqID, Level: body.Level, ReviewerID: uid,
		Password: body.Password, Comment: body.Comment, Approve: body.Approve, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	// 如果全部通过,session 仍保持 awaiting_approval(由 commit 触发推进)
	// 如果被拒绝,session 直接 rolled_back
	if !result.AllApproved {
		req, _, _ := h.approval.GetStatus(c.Request.Context(), reqID)
		if req != nil && req.Status == model.BOMGuardApprovalRejected {
			_ = h.session.Transition(c.Request.Context(), req.SessionID, model.BOMGuardSessionRolledBack, uid, c.ClientIP())
		}
	}
	response.OK(c, result)
}

// ApprovalStatus GET /bom-guard/operations/approval/:reqId
func (h *BOMGuardHandler) ApprovalStatus(c *gin.Context) {
	reqID := c.Param("reqId")
	req, steps, err := h.approval.GetStatus(c.Request.Context(), reqID)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "request 不存在")
		return
	}
	// 隐藏 password hashes
	req.LevelPasswordHashes = nil
	response.OK(c, gin.H{"request": req, "steps": steps})
}

// ApprovalListPending GET /bom-guard/operations/approval/pending?level=1
func (h *BOMGuardHandler) ApprovalListPending(c *gin.Context) {
	level, _ := strconv.Atoi(c.Query("level"))
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	reqs, total, err := h.approval.ListPending(c.Request.Context(), level, page, size)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": reqs, "total": total})
}

// ApprovalListMine GET /bom-guard/operations/approval/mine
func (h *BOMGuardHandler) ApprovalListMine(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	reqs, total, err := h.approval.ListByRequester(c.Request.Context(), uid, page, size)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": reqs, "total": total})
}

// PushStaging POST /bom-guard/operations/session/:id/staging
func (h *BOMGuardHandler) PushStaging(c *gin.Context) {
	id := c.Param("id")
	uid, _ := middleware.GetUserID(c)
	report, err := h.staging.ApplyToSandbox(c.Request.Context(), bomguard.ApplyToSandboxInput{
		SessionID: id, ActorID: uid, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if report.Passed {
		_ = h.session.Transition(c.Request.Context(), id, model.BOMGuardSessionStaged, uid, c.ClientIP())
	}
	response.OK(c, report)
}

// StagingReport GET /bom-guard/operations/session/:id/staging-report
func (h *BOMGuardHandler) StagingReport(c *gin.Context) {
	id := c.Param("id")
	uid, _ := middleware.GetUserID(c)
	// 复用 ApplyToSandbox(幂等)
	report, err := h.staging.ApplyToSandbox(c.Request.Context(), bomguard.ApplyToSandboxInput{
		SessionID: id, ActorID: uid, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, report)
}

// Commit POST /bom-guard/operations/session/:id/commit
func (h *BOMGuardHandler) Commit(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		RequestID string `json:"request_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	result, err := h.commit.Commit(c.Request.Context(), bomguard.CommitInput{
		SessionID: id, RequestID: body.RequestID, CommitterID: uid, IP: c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// Rollback POST /bom-guard/operations/session/:id/rollback
func (h *BOMGuardHandler) Rollback(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	uid, _ := middleware.GetUserID(c)
	result, err := h.rollback.RollbackBySession(c.Request.Context(), bomguard.RollbackBySessionInput{
		SessionID: id, ActorID: uid, IP: c.ClientIP(), Reason: body.Reason,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// RollbackToSnapshot POST /bom-guard/operations/rollback/snapshot/:id
func (h *BOMGuardHandler) RollbackToSnapshot(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	uid, _ := middleware.GetUserID(c)
	result, err := h.rollback.RollbackToSnapshot(c.Request.Context(), bomguard.RollbackToSnapshotInput{
		SnapshotID: id, ActorID: uid, IP: c.ClientIP(), Reason: body.Reason,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// ListSnapshots GET /bom-guard/operations/snapshots?bom_id=...
func (h *BOMGuardHandler) ListSnapshots(c *gin.Context) {
	bomID := c.Query("bom_id")
	limit, _ := strconv.Atoi(c.Query("limit"))
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "bom_id 必填")
		return
	}
	snaps, err := h.backup.ListByBOM(c.Request.Context(), bomID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": snaps, "count": len(snaps)})
}

// ListLogs GET /bom-guard/operations/logs
func (h *BOMGuardHandler) ListLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	logs, total, err := h.audit.List(c.Request.Context(), bomguard.ListFilter{
		ActorID: c.Query("actor_id"),
		BOMID:   c.Query("bom_id"),
		Action:  c.Query("action"),
		Page:    page,
		PageSize: size,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": logs, "total": total})
}

// ListRiskRules GET /bom-guard/risk-rules
func (h *BOMGuardHandler) ListRiskRules(c *gin.Context) {
	rules, err := h.risk.ListAll(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": rules, "count": len(rules)})
}

// ============================================================
// Admin (system:admin only)
// ============================================================

// SandboxStats GET /bom-guard/admin/sandbox-stats
func (h *BOMGuardHandler) SandboxStats(c *gin.Context) {
	if h.sandboxCli == nil {
		response.Error(c, http.StatusServiceUnavailable, 503, "沙箱 client 未初始化")
		return
	}
	stats, healthy, masked := h.sandboxCli.SandboxStats(c.Request.Context())
	response.OK(c, gin.H{
		"tables":      stats,
		"healthy":     healthy,
		"dsn_masked":  masked,
		"sandbox_set": true,
	})
}

// RebuildSandbox POST /bom-guard/admin/sandbox-rebuild
func (h *BOMGuardHandler) RebuildSandbox(c *gin.Context) {
	if h.sandboxCli == nil {
		response.Error(c, http.StatusServiceUnavailable, 503, "沙箱 client 未初始化")
		return
	}
	uid, _ := middleware.GetUserID(c)
	_ = h.audit.Record(c.Request.Context(), bomguard.RecordInput{
		ActorID:    uid,
		Action:     model.BOMGuardOpRebuild,
		EntityType: "sandbox",
		Result:     model.BOMGuardResultSuccess,
		IP:         c.ClientIP(),
	})
	if err := h.sandboxCli.Rebuild(c.Request.Context()); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "重建失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"rebuilt_at": time.Now().UTC().Format(time.RFC3339)})
}
