package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	disvc "github.com/manufacturing-base/backend-go/internal/service/dataintegrity"
)

type DataIntegrityHandler struct {
	service *disvc.Service
}

func NewDataIntegrityHandler(svc *disvc.Service) *DataIntegrityHandler {
	return &DataIntegrityHandler{service: svc}
}

func (h *DataIntegrityHandler) CheckAll(c *gin.Context) {
	ctx := c.Request.Context()
	results, err := h.service.CheckAll(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, results)
}

func (h *DataIntegrityHandler) CheckProjectBatch(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckProjectBatchIntegrity(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckProduction(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckProductionOrderReferences(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckPurchase(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckPurchaseOrderReferences(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckQuality(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckQualityInspectionReferences(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckInventory(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckInventoryConsistency(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckTrace(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckTraceEventConsistency(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *DataIntegrityHandler) CheckOrphans(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := h.service.CheckOrphanRecords(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}
