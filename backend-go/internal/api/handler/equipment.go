package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	eqsvc "github.com/manufacturing-base/backend-go/internal/service/equipment"
)

type EquipmentHandler struct {
	svc *eqsvc.Service
}

func NewEquipmentHandler(svc *eqsvc.Service) *EquipmentHandler {
	return &EquipmentHandler{svc: svc}
}

// =============== Equipment 设备主数据 ===============

func (h *EquipmentHandler) ListEquipment(c *gin.Context) {
	result, err := h.svc.ListEquipment(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *EquipmentHandler) GetEquipment(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	e, err := h.svc.GetEquipment(c.Request.Context(), id)
	if err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, e)
}

func (h *EquipmentHandler) CreateEquipment(c *gin.Context) {
	var req model.Equipment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if uid, ok := middleware.GetUserID(c); ok {
		uidModel := model.ID(uid)
		req.CreatedBy = &uidModel
	}
	if err := h.svc.CreateEquipment(c.Request.Context(), &req); err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *EquipmentHandler) UpdateEquipment(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req model.Equipment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	e, err := h.svc.UpdateEquipment(c.Request.Context(), id, &req)
	if err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, e)
}

type updateEquipmentStatusReq struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

func (h *EquipmentHandler) UpdateEquipmentStatus(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req updateEquipmentStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	var operatorID *model.ID
	if uid, ok := middleware.GetUserID(c); ok {
		uidModel := model.ID(uid)
		operatorID = &uidModel
	}
	e, err := h.svc.UpdateEquipmentStatus(c.Request.Context(), id, req.Status, req.Reason, operatorID)
	if err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, e)
}

func (h *EquipmentHandler) DeleteEquipment(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var operatorID *model.ID
	if uid, ok := middleware.GetUserID(c); ok {
		uidModel := model.ID(uid)
		operatorID = &uidModel
	}
	if err := h.svc.DeleteEquipment(c.Request.Context(), id, operatorID); err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *EquipmentHandler) Stats(c *gin.Context) {
	stats, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}

// =============== Maintenance Logs 维护日志 ===============

func (h *EquipmentHandler) ListMaintenanceLogs(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	logs, err := h.svc.ListMaintenanceLogs(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, logs)
}

func (h *EquipmentHandler) CreateMaintenanceLog(c *gin.Context) {
	var req model.EquipmentMaintenanceLog
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if uid, ok := middleware.GetUserID(c); ok {
		uidModel := model.ID(uid)
		req.OperatorID = &uidModel
	}
	if err := h.svc.CreateMaintenanceLog(c.Request.Context(), &req); err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, req)
}

type completeMaintenanceReq struct {
	Cost      float64 `json:"cost"`
	PartsUsed string  `json:"parts_used"`
	Remark    string  `json:"remark"`
}

func (h *EquipmentHandler) CompleteMaintenanceLog(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req completeMaintenanceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CompleteMaintenanceLog(c.Request.Context(), id, req.Cost, req.PartsUsed, req.Remark); err != nil {
		writeEquipmentErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *EquipmentHandler) GetStatusHistory(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	limit := 50
	if v := c.Query("limit"); v != "" {
		if _, err := parseLimit(v, &limit); err != nil {
			response.Error(c, http.StatusBadRequest, 400, "limit 参数无效")
			return
		}
	}
	hist, err := h.svc.GetStatusHistory(c.Request.Context(), id, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, hist)
}

// =============== Helpers ===============

func writeEquipmentErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, eqsvc.ErrNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, eqsvc.ErrConflict):
		response.Error(c, http.StatusConflict, 409, err.Error())
	case errors.Is(err, eqsvc.ErrInvalidStatus):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}

func parseLimit(s string, dst *int) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, errors.New("invalid number")
		}
		n = n*10 + int(ch-'0')
	}
	*dst = n
	return n, nil
}