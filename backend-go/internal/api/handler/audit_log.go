package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	auditlogsvc "github.com/manufacturing-base/backend-go/internal/service/auditlog"
)

// AuditLogHandler 审计日志查询接口
// 提供对 audit_logs 表的列表查询、详情查询、统计、清理等能力
// 同时集成数据快照服务,支持"操作前全表快照 → 任意时刻回滚"能力
type AuditLogHandler struct {
	svc      *auditlogsvc.Service
	snapshot *auditlogsvc.SnapshotService
}

// NewAuditLogHandler 构造审计日志 handler
func NewAuditLogHandler(svc *auditlogsvc.Service) *AuditLogHandler {
	return &AuditLogHandler{svc: svc}
}

// NewAuditLogHandlerWithSnapshot 构造带快照能力的 handler
func NewAuditLogHandlerWithSnapshot(svc *auditlogsvc.Service, snap *auditlogsvc.SnapshotService) *AuditLogHandler {
	return &AuditLogHandler{svc: svc, snapshot: snap}
}

// RegisterRoutes 注册到 /api/v1/audit-logs
// 调用方需在 router 中按需挂载权限中间件
func (h *AuditLogHandler) RegisterRoutes(r *gin.RouterGroup) {
	grp := r.Group("/audit-logs")
	grp.GET("", h.List)
	grp.GET("/stats", h.Stats)
	grp.GET("/:id", h.Get)
	grp.DELETE("/cleanup", h.Cleanup)

	// 快照相关(仅在启用 snapshot 时挂载)
	if h.snapshot != nil {
		grp.POST("/snapshots", h.CreateSnapshot)
		grp.GET("/snapshots", h.ListSnapshots)
		grp.POST("/snapshots/:id/restore", h.RestoreSnapshot)
	}
}

// List 审计日志列表查询
// 支持的 query 参数:
//   user_id, resource_type, resource_id, project_id, action, keyword
//   start_time(ISO8601), end_time(ISO8601)
//   page(默认1), page_size(默认20, 最大200)
func (h *AuditLogHandler) List(c *gin.Context) {
	f := auditlogsvc.ListFilter{
		UserID:       c.Query("user_id"),
		ResourceType: c.Query("resource_type"),
		ResourceID:   c.Query("resource_id"),
		ProjectID:    c.Query("project_id"),
		Action:       c.Query("action"),
		Keyword:      c.Query("keyword"),
	}
	if v := c.Query("start_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.StartTime = &t
		}
	}
	if v := c.Query("end_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.EndTime = &t
		}
	}
	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.Page = n
		}
	}
	if v := c.Query("page_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.PageSize = n
		}
	}

	res, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "查询审计日志失败: "+err.Error())
		return
	}
	response.OK(c, res)
}

// Get 获取单条审计日志详情
func (h *AuditLogHandler) Get(c *gin.Context) {
	id := c.Param("id")
	log, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "审计日志不存在或已删除")
		return
	}
	response.OK(c, log)
}

// Stats 审计日志统计(按资源类型)
// 用于仪表盘展示
func (h *AuditLogHandler) Stats(c *gin.Context) {
	var startTime, endTime *time.Time
	if v := c.Query("start_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			startTime = &t
		}
	}
	if v := c.Query("end_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			endTime = &t
		}
	}
	stats, err := h.svc.StatsByResource(c.Request.Context(), startTime, endTime)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "统计失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{
		"items": stats,
		"total": len(stats),
	})
}

// Cleanup 清理指定时间之前的审计日志(仅管理员)
func (h *AuditLogHandler) Cleanup(c *gin.Context) {
	// 要求 system:admin 权限 — 已在 router 中挂载 RequirePermission 中间件
	// 这里不重复校验
	v := c.Query("before")
	if v == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少参数 before (RFC3339 时间)")
		return
	}
	before, err := time.Parse(time.RFC3339, v)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "时间格式错误,需 RFC3339")
		return
	}
	deleted, err := h.svc.DeleteBefore(c.Request.Context(), before)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "清理失败: "+err.Error())
		return
	}
	// 清理操作也写入一条审计
	userID, _ := middleware.GetUserID(c)
	h.svc.RecordAsync(auditlogsvc.RecordInput{
		UserID:       userID,
		Action:       "cleanup",
		ResourceType: "audit_log",
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
		Method:       c.Request.Method,
		Path:         c.Request.URL.Path,
		HTTPStatus:   200,
		Result:       "success",
	})
	response.OK(c, gin.H{
		"deleted_rows": deleted,
		"before":       before,
		"actor_id":     userID,
	})
}

// CreateSnapshot 手动触发一次全表快照
// 请求体: { resource_type: "project", resource_id: "...", reason: "...", action: "delete" }
// 用于在关键删除/批量操作前手动创建快照, 避免误操作后无法恢复
func (h *AuditLogHandler) CreateSnapshot(c *gin.Context) {
	if h.snapshot == nil {
		response.Error(c, http.StatusServiceUnavailable, 503, "快照服务未启用")
		return
	}
	var body struct {
		ResourceType string `json:"resource_type" binding:"required"`
		ResourceID   string `json:"resource_id"`
		Action       string `json:"action"`
		Reason       string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求体格式错误: "+err.Error())
		return
	}
	userID, _ := middleware.GetUserID(c)
	res, err := h.snapshot.CreateSnapshot(c.Request.Context(), auditlogsvc.SnapshotInput{
		UserID:       userID,
		ResourceType: body.ResourceType,
		ResourceID:   body.ResourceID,
		Action:       body.Action,
		Reason:       body.Reason,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "创建快照失败: "+err.Error())
		return
	}
	// 写一条审计
	h.svc.RecordAsync(auditlogsvc.RecordInput{
		UserID:       userID,
		Action:       "snapshot",
		ResourceType: body.ResourceType,
		ResourceID:   body.ResourceID,
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
		Method:       c.Request.Method,
		Path:         c.Request.URL.Path,
		HTTPStatus:   200,
		Result:       "success",
	})
	response.OK(c, res)
}

// ListSnapshots 列出某资源的快照记录
func (h *AuditLogHandler) ListSnapshots(c *gin.Context) {
	if h.snapshot == nil {
		response.Error(c, http.StatusServiceUnavailable, 503, "快照服务未启用")
		return
	}
	resourceType := c.Query("resource_type")
	if resourceType == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少参数 resource_type")
		return
	}
	resourceID := c.Query("resource_id")
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	logs, total, err := h.snapshot.ListSnapshots(c.Request.Context(), resourceType, resourceID, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "查询快照失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// RestoreSnapshot 从指定快照恢复数据(高危操作,需 system:admin)
func (h *AuditLogHandler) RestoreSnapshot(c *gin.Context) {
	if h.snapshot == nil {
		response.Error(c, http.StatusServiceUnavailable, 503, "快照服务未启用")
		return
	}
	snapID := c.Param("id")
	if snapID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少快照 ID")
		return
	}
	userID, _ := middleware.GetUserID(c)
	res, err := h.snapshot.RestoreFromSnapshot(c.Request.Context(), snapID, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "恢复失败: "+err.Error())
		return
	}
	// 写一条审计
	h.svc.RecordAsync(auditlogsvc.RecordInput{
		UserID:       userID,
		Action:       "restore",
		ResourceType: "snapshot",
		ResourceID:   snapID,
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
		Method:       c.Request.Method,
		Path:         c.Request.URL.Path,
		HTTPStatus:   200,
		Result:       "success",
	})
	response.OK(c, res)
}
