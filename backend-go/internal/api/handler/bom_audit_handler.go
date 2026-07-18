package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
)

// ListBOMAuditLogs 列出BOM审计日志
// GET /api/v1/bom-scope/audit-logs
func (h *ProductionHandler) ListBOMAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := prodsvc.AuditLogFilter{
		EntityType: c.Query("entity_type"),
		EntityID:   c.Query("entity_id"),
		Action:     c.Query("action"),
		ChangedBy:  c.Query("changed_by"),
		BomScope:   c.Query("bom_scope"),
		Page:       page,
		PageSize:   pageSize,
	}

	if startStr := c.Query("start_time"); startStr != "" {
		t, err := time.Parse(time.RFC3339, startStr)
		if err == nil {
			filter.StartTime = &t
		}
	}
	if endStr := c.Query("end_time"); endStr != "" {
		t, err := time.Parse(time.RFC3339, endStr)
		if err == nil {
			filter.EndTime = &t
		}
	}

	logs, total, err := h.svc.ListAuditLogs(c.Request.Context(), filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"list":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// RestoreFromAudit 从审计日志恢复数据
// POST /api/v1/bom-scope/audit-logs/restore
func (h *ProductionHandler) RestoreFromAudit(c *gin.Context) {
	var input struct {
		EntityType      string `json:"entity_type" binding:"required"`
		EntityID        string `json:"entity_id" binding:"required"`
		TargetTimestamp string `json:"target_timestamp" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	targetTime, err := time.Parse(time.RFC3339, input.TargetTimestamp)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "时间格式无效，请使用 RFC3339 格式")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}

	if err := h.svc.RestoreFromAudit(c.Request.Context(), input.EntityType, model.ID(input.EntityID), targetTime); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 记录恢复操作本身的审计日志
	_ = h.svc.RecordAudit(c.Request.Context(), prodsvc.AuditLogInput{
		EntityType:   input.EntityType,
		EntityID:     model.ID(input.EntityID),
		Action:       "restore",
		ChangedBy:    model.ID(userID),
		ChangeReason: "从审计日志恢复到 " + input.TargetTimestamp,
	})

	response.OK(c, gin.H{
		"entity_type":      input.EntityType,
		"entity_id":        input.EntityID,
		"target_timestamp": input.TargetTimestamp,
		"restored":         true,
	})
}