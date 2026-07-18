package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	dashsvc "github.com/manufacturing-base/backend-go/internal/service/dashboard"
)

type DashboardHandler struct {
	svc *dashsvc.Service
}

func NewDashboardHandler(svc *dashsvc.Service) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) GetSummary(c *gin.Context) {
	scope := query.ScopeFromQuery(c.Query("project_id"), c.Query("batch_id"), c.Query("correlation_id"))
	bypass := c.Query("refresh") == "1"
	summary, err := h.svc.GetSummary(c.Request.Context(), scope, bypass)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, summary)
}
