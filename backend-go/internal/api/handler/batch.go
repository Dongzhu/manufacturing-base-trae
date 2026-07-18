package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	purchsvc "github.com/manufacturing-base/backend-go/internal/service/purchase"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	qualsvc "github.com/manufacturing-base/backend-go/internal/service/quality"
	logsvc "github.com/manufacturing-base/backend-go/internal/service/logistics"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
	whsvc "github.com/manufacturing-base/backend-go/internal/service/warehouse"
)

type BatchHandler struct {
	purchase   *purchsvc.Service
	production *prodsvc.Service
	quality    *qualsvc.Service
	logistics  *logsvc.Service
	finance    *finsvc.Service
	warehouse  *whsvc.Service
}

func NewBatchHandler(
	purchase *purchsvc.Service,
	production *prodsvc.Service,
	quality *qualsvc.Service,
	logistics *logsvc.Service,
	finance *finsvc.Service,
	warehouse *whsvc.Service,
) *BatchHandler {
	return &BatchHandler{
		purchase: purchase, production: production,
		quality: quality, logistics: logistics,
		finance: finance, warehouse: warehouse,
	}
}

type BatchRequest struct {
	IDs    []string               `json:"ids" binding:"required,min=1"`
	Params map[string]interface{} `json:"params"`
}

type BatchResult struct {
	Total         int                `json:"total"`
	Success       int                `json:"success"`
	FailedDetails []BatchFailedDetail `json:"failed_details"`
}

type BatchFailedDetail struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

func (h *BatchHandler) BatchAction(c *gin.Context) {
	entity := c.Param("entity")
	action := c.Param("action")

	var req BatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	ctx := c.Request.Context()
	var result BatchResult
	var err error

	switch entity {
	case "purchase_orders":
		result, err = h.handlePurchaseOrderBatch(ctx, req.IDs, action, model.ID(userID))
	case "production_orders":
		result, err = h.handleProductionOrderBatch(ctx, req.IDs, action, model.ID(userID))
	case "quality_inspections":
		result, err = h.handleQualityInspectionBatch(ctx, req.IDs, action)
	case "quality_templates":
		result, err = h.handleQualityTemplateBatch(ctx, req.IDs, action)
	case "shipments":
		result, err = h.handleShipmentBatch(ctx, req.IDs, action, model.ID(userID))
	default:
		response.Error(c, http.StatusBadRequest, 400, "不支持的实体类型")
		return
	}

	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.OK(c, result)
}

func (h *BatchHandler) handlePurchaseOrderBatch(ctx context.Context, ids []string, action string, userID model.ID) (BatchResult, error) {
	result := BatchResult{Total: len(ids)}

	for _, id := range ids {
		modelID := model.NewID(id)
		switch action {
		case "approve":
			_, err := h.purchase.Transition(ctx, modelID, "submit", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "reject":
			_, err := h.purchase.Transition(ctx, modelID, "reject", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "delete":
			err := h.purchase.DeleteOrder(ctx, modelID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "revise":
			_, err := h.purchase.ReviseOrder(ctx, modelID, "")
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		default:
			return result, nil
		}
	}

	return result, nil
}

func (h *BatchHandler) handleProductionOrderBatch(ctx context.Context, ids []string, action string, userID model.ID) (BatchResult, error) {
	result := BatchResult{Total: len(ids)}

	for _, id := range ids {
		modelID := model.NewID(id)
		switch action {
		case "release":
			_, err := h.production.Transition(ctx, modelID, "release", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "pause":
			_, err := h.production.Transition(ctx, modelID, "pause", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "resume":
			_, err := h.production.Transition(ctx, modelID, "resume", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "delete":
			err := h.production.DeleteOrder(ctx, modelID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "revise":
			_, err := h.production.ReviseOrder(ctx, modelID, "")
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		default:
			return result, nil
		}
	}

	return result, nil
}

func (h *BatchHandler) handleQualityInspectionBatch(ctx context.Context, ids []string, action string) (BatchResult, error) {
	result := BatchResult{Total: len(ids)}

	for _, id := range ids {
		modelID := model.NewID(id)
		switch action {
		case "delete":
			err := h.quality.DeleteInspection(ctx, modelID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		default:
			return result, nil
		}
	}

	return result, nil
}

func (h *BatchHandler) handleQualityTemplateBatch(ctx context.Context, ids []string, action string) (BatchResult, error) {
	result := BatchResult{Total: len(ids)}

	if action == "activate" || action == "deactivate" {
		for _, id := range ids {
			modelID := model.NewID(id)
			_, err := h.quality.ToggleTemplateActive(ctx, modelID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		}
	}

	return result, nil
}

func (h *BatchHandler) handleShipmentBatch(ctx context.Context, ids []string, action string, userID model.ID) (BatchResult, error) {
	result := BatchResult{Total: len(ids)}

	for _, id := range ids {
		modelID := model.NewID(id)
		switch action {
		case "pick":
			_, err := h.logistics.ShipmentAction(ctx, modelID, "pick", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "ship":
			_, err := h.logistics.ShipmentAction(ctx, modelID, "ship", userID)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		case "delete":
			err := h.logistics.DeleteShipment(ctx, modelID, nil)
			if err != nil {
				result.FailedDetails = append(result.FailedDetails, BatchFailedDetail{ID: id, Reason: err.Error()})
			} else {
				result.Success++
			}
		default:
			return result, nil
		}
	}

	return result, nil
}