package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	procsvc "github.com/manufacturing-base/backend-go/internal/service/process"
)

type ProcessHandler struct {
	svc *procsvc.Service
}

func NewProcessHandler(svc *procsvc.Service) *ProcessHandler {
	return &ProcessHandler{svc: svc}
}

// =============== Process 主数据 ===============

func (h *ProcessHandler) ListProcesses(c *gin.Context) {
	result, err := h.svc.ListProcesses(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ProcessHandler) GetProcess(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	p, err := h.svc.GetProcess(c.Request.Context(), id)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProcessHandler) CreateProcess(c *gin.Context) {
	var req model.Process
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if uid, ok := middleware.GetUserID(c); ok {
		uidModel := model.ID(uid)
		req.CreatedBy = &uidModel
	}
	if err := h.svc.CreateProcess(c.Request.Context(), &req); err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *ProcessHandler) UpdateProcess(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req model.Process
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	p, err := h.svc.UpdateProcess(c.Request.Context(), id, &req)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProcessHandler) DeleteProcess(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteProcess(c.Request.Context(), id); err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProcessHandler) CloneProcess(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req struct {
		ProcessCode string `json:"process_code"`
	}
	_ = c.ShouldBindJSON(&req)
	p, err := h.svc.CloneProcess(c.Request.Context(), id, req.ProcessCode)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProcessHandler) Stats(c *gin.Context) {
	stats, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}

// =============== ProcessStep 工序步骤 ===============

func (h *ProcessHandler) ListSteps(c *gin.Context) {
	refType := c.Query("ref_type")
	refID := paramModelIDNamed(c, "refId")
	steps, err := h.svc.ListSteps(c.Request.Context(), refType, refID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, steps)
}

func (h *ProcessHandler) GetStep(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	step, err := h.svc.GetStep(c.Request.Context(), id)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, step)
}

func (h *ProcessHandler) CreateStep(c *gin.Context) {
	var req model.ProcessStep
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateStep(c.Request.Context(), &req); err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *ProcessHandler) UpdateStep(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req model.ProcessStep
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	step, err := h.svc.UpdateStep(c.Request.Context(), id, &req)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, step)
}

type updateStepStatusReq struct {
	Status string `json:"status" binding:"required"`
}

func (h *ProcessHandler) UpdateStepStatus(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req updateStepStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	step, err := h.svc.UpdateStepStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, step)
}

type reorderReq struct {
	OrderedIDs []model.ID `json:"ordered_ids" binding:"required"`
}

func (h *ProcessHandler) ReorderSteps(c *gin.Context) {
	refType := c.Query("ref_type")
	refID := paramModelIDNamed(c, "refId")
	if refType == "" || refID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "必须指定 ref_type 与 ref_id")
		return
	}
	var req reorderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.ReorderSteps(c.Request.Context(), refType, refID, req.OrderedIDs); err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProcessHandler) DeleteStep(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteStep(c.Request.Context(), id); err != nil {
		writeProcessErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// =============== Helpers ===============

func writeProcessErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, procsvc.ErrNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, procsvc.ErrConflict):
		response.Error(c, http.StatusConflict, 409, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}