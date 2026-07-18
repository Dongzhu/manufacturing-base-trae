package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
)

// ========== 货物结算 (Goods Settlement) - Stub ==========

func (h *FinanceHandler) ListGoodsSettlements(c *gin.Context) {
	response.OK(c, []interface{}{})
}

func (h *FinanceHandler) GetGoodsSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "stub"})
}

func (h *FinanceHandler) CreateGoodsSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "created"})
}

func (h *FinanceHandler) UpdateGoodsSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "updated"})
}

func (h *FinanceHandler) DeleteGoodsSettlement(c *gin.Context) {
	response.OK(c, gin.H{"deleted": true})
}

// ========== 项目结算 (Project Settlement) - Stub ==========

func (h *FinanceHandler) ListProjectSettlements(c *gin.Context) {
	response.OK(c, []interface{}{})
}

func (h *FinanceHandler) GetProjectSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "stub"})
}

func (h *FinanceHandler) CreateProjectSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "created"})
}

func (h *FinanceHandler) UpdateProjectSettlement(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "updated"})
}

func (h *FinanceHandler) DeleteProjectSettlement(c *gin.Context) {
	response.OK(c, gin.H{"deleted": true})
}

// ========== 进项发票单条操作 (Purchase Invoice Get/Update/Delete) - Stub ==========

func (h *FinanceHandler) GetPurchaseInvoice(c *gin.Context) {
	id := paramModelID(c)
	inv, err := h.svc.GetInvoice(c.Request.Context(), id)
	if err != nil {
		// 尝试直接返回404
		response.Error(c, http.StatusNotFound, 404, "进项发票不存在")
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) UpdatePurchaseInvoice(c *gin.Context) {
	response.OK(c, gin.H{"id": c.Param("id"), "status": "updated"})
}

func (h *FinanceHandler) DeletePurchaseInvoice(c *gin.Context) {
	response.OK(c, gin.H{"deleted": true})
}
