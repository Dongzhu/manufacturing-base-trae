package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/service/bomguard"
)

// BOMGuardDirectHandler BOM 直接审批路由处理器
// 5 个端点,位于 /api/v1/bom-guard/direct-approvals/*
// 提供轻量级审批通路,无需沙箱会话,审批通过后前端携带 guard 头发起实际写请求
type BOMGuardDirectHandler struct {
	svc *bomguard.DirectApprovalService
}

// NewBOMGuardDirectHandler
func NewBOMGuardDirectHandler(svc *bomguard.DirectApprovalService) *BOMGuardDirectHandler {
	return &BOMGuardDirectHandler{svc: svc}
}

// CreateDirectApproval POST /bom-guard/direct-approvals
// 请求体: { bom_id, bom_scope, action, request_reason, level_passwords[] }
// 响应: { session_id, request_id, risk_level, required_levels, step_ids[] }
func (h *BOMGuardDirectHandler) CreateDirectApproval(c *gin.Context) {
	var in struct {
		BOMID          string   `json:"bom_id" binding:"required"`
		BOMScope       string   `json:"bom_scope" binding:"required"`
		Action         string   `json:"action" binding:"required"`
		RequestReason  string   `json:"request_reason"`
		LevelPasswords []string `json:"level_passwords"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	uid, _ := middleware.GetUserID(c)
	result, err := h.svc.CreateDirect(c.Request.Context(), bomguard.CreateDirectInput{
		BOMID:          in.BOMID,
		BOMScope:       in.BOMScope,
		Action:         in.Action,
		RequesterID:    uid,
		RequestReason:  in.RequestReason,
		LevelPasswords: in.LevelPasswords,
		IP:             c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}

// SubmitStep POST /bom-guard/direct-approvals/:id/steps/:level
// 请求体: { password, approve, comment }
// 响应: { request, step, all_approved, new_status, remaining_steps }
func (h *BOMGuardDirectHandler) SubmitStep(c *gin.Context) {
	requestID := c.Param("id")
	level, err := strconv.Atoi(c.Param("level"))
	if err != nil || level < 1 {
		response.Error(c, http.StatusBadRequest, 400, "level 参数无效")
		return
	}
	var in struct {
		Password string `json:"password" binding:"required"`
		Approve  bool   `json:"approve"`
		Comment  string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	uid, _ := middleware.GetUserID(c)
	result, err := h.svc.SubmitStep(c.Request.Context(), bomguard.SubmitStepInput{
		RequestID:  requestID,
		Level:      level,
		ReviewerID: uid,
		Password:   in.Password,
		Comment:    in.Comment,
		Approve:    in.Approve,
		IP:         c.ClientIP(),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}

// GetStatus GET /bom-guard/direct-approvals/:id
// 响应: { request, steps[] }
func (h *BOMGuardDirectHandler) GetStatus(c *gin.Context) {
	requestID := c.Param("id")
	result, err := h.svc.GetStatus(c.Request.Context(), requestID)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, result)
}

// ListDirectApprovals GET /bom-guard/direct-approvals?level=1&page=1&size=20&mode=pending|mine
// mode=pending: 列出待审批请求(需指定 level)
// mode=mine: 列出当前用户发起的请求
// 响应: { items[], total, page, size }
func (h *BOMGuardDirectHandler) ListDirectApprovals(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	mode := c.DefaultQuery("mode", "pending")

	uid, _ := middleware.GetUserID(c)

	if mode == "mine" {
		items, total, err := h.svc.ListByRequester(c.Request.Context(), uid, page, size)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "查询失败: "+err.Error())
			return
		}
		response.OK(c, gin.H{"items": items, "total": total, "page": page, "size": size})
		return
	}

	// mode=pending
	level, _ := strconv.Atoi(c.DefaultQuery("level", "1"))
	if level < 1 {
		level = 1
	}
	items, total, err := h.svc.ListDirectPending(c.Request.Context(), level, page, size)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "查询失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "page": page, "size": size})
}

// CancelDirectApproval POST /bom-guard/direct-approvals/:id/cancel
// 响应: { canceled: true }
func (h *BOMGuardDirectHandler) CancelDirectApproval(c *gin.Context) {
	requestID := c.Param("id")
	uid, _ := middleware.GetUserID(c)
	if err := h.svc.Cancel(c.Request.Context(), requestID, uid, c.ClientIP()); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"canceled": true})
}
