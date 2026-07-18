package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
)

// =========================
// BOM 版本控制 Handler（v3.1 新增）
// =========================

// ListBOMVersions 列出 BOM 的所有历史版本
// GET /api/v1/bom-scope/versions/:bom_id
func (h *ProductionHandler) ListBOMVersions(c *gin.Context) {
	bomID := paramModelID(c)
	versions, err := h.svc.CachedBOMVersions(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, versions)
}

// CreateBOMSnapshot 手动创建版本快照
// POST /api/v1/bom-scope/versions/:bom_id/snapshot
// body: {"change_note":"string"}
func (h *ProductionHandler) CreateBOMSnapshot(c *gin.Context) {
	bomID := paramModelID(c)
	var input struct {
		ChangeNote string `json:"change_note"`
	}
	_ = c.ShouldBindJSON(&input)

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	version, err := h.svc.CreateBOMSnapshot(c.Request.Context(), bomID, input.ChangeNote, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, version)
}

// CompareBOMVersions 对比两个版本
// POST /api/v1/bom-scope/versions/diff
// body: {"bom_id":"...","version_a":"v1","version_b":"v2"}
func (h *ProductionHandler) CompareBOMVersions(c *gin.Context) {
	var input struct {
		BOMID     string `json:"bom_id" binding:"required"`
		VersionA  string `json:"version_a" binding:"required"`
		VersionB  string `json:"version_b" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	diff, err := h.svc.CompareBOMVersions(c.Request.Context(), model.ID(input.BOMID), input.VersionA, input.VersionB)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, diff)
}

// RollbackBOMVersion 回滚到指定版本
// POST /api/v1/bom-scope/versions/rollback
// body: {"bom_id":"...","target_version":"v1","reason":"..."}
func (h *ProductionHandler) RollbackBOMVersion(c *gin.Context) {
	var input struct {
		BOMID         string `json:"bom_id" binding:"required"`
		TargetVersion string `json:"target_version" binding:"required"`
		Reason        string `json:"reason"`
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
	if err := h.svc.RollbackToVersion(c.Request.Context(), model.ID(input.BOMID), input.TargetVersion, input.Reason, model.ID(userID)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{
		"bom_id":         input.BOMID,
		"target_version": input.TargetVersion,
		"rolled_back":    true,
	})
}
