package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	approvalsvc "github.com/manufacturing-base/backend-go/internal/service/approval"
)

type ApprovalHandler struct {
	svc *approvalsvc.Service
}

func NewApprovalHandler(svc *approvalsvc.Service) *ApprovalHandler {
	return &ApprovalHandler{svc: svc}
}

func (h *ApprovalHandler) ListByEntity(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")
	if entityType == "" || entityIDStr == "" {
		response.Error(c, http.StatusBadRequest, 400, "entity_type 与 entity_id 必填")
		return
	}
	entityID := model.ID(entityIDStr)
	records, err := h.svc.ListByEntity(c.Request.Context(), entityType, entityID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, records)
}
