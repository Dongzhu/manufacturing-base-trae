package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
)

// userIDFromCtx 从 gin context 获取 userID，若不存在返回空串（不强制鉴权失败）
func userIDFromCtx(c *gin.Context) model.ID {
	if uid, ok := middleware.GetUserID(c); ok {
		return model.ID(uid)
	}
	return ""
}

// ========== 货物结算 (Goods Settlement) ==========

func (h *FinanceHandler) ListGoodsSettlements(c *gin.Context) {
	result, err := h.svc.ListGoodsSettlements(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FinanceHandler) GetGoodsSettlement(c *gin.Context) {
	id := paramModelID(c)
	gs, err := h.svc.GetGoodsSettlement(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gs)
}

type createGoodsSettlementReq struct {
	SettlementNo  string     `json:"settlement_no"`
	GoodsName     string     `json:"goods_name" binding:"required"`
	Amount        float64    `json:"amount"`
	Status        string     `json:"status"`
	ProjectID     *model.ID  `json:"project_id"`
	BatchID       *model.ID  `json:"batch_id"`
	CorrelationID *model.ID  `json:"correlation_id"`
	Remark        string     `json:"remark"`
}

func (h *FinanceHandler) CreateGoodsSettlement(c *gin.Context) {
	var req createGoodsSettlementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	gs, err := h.svc.CreateGoodsSettlement(c.Request.Context(), finsvc.CreateGoodsSettlementInput{
		SettlementNo:  req.SettlementNo,
		GoodsName:     req.GoodsName,
		Amount:        req.Amount,
		Status:        req.Status,
		ProjectID:     req.ProjectID,
		BatchID:       req.BatchID,
		CorrelationID: req.CorrelationID,
		Remark:        req.Remark,
		UserID:        userIDFromCtx(c),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gs)
}

type updateGoodsSettlementReq struct {
	GoodsName     *string    `json:"goods_name"`
	Amount        *float64   `json:"amount"`
	Status        *string    `json:"status"`
	ProjectID     *model.ID  `json:"project_id"`
	BatchID       *model.ID  `json:"batch_id"`
	CorrelationID *model.ID  `json:"correlation_id"`
	Remark        *string    `json:"remark"`
}

func (h *FinanceHandler) UpdateGoodsSettlement(c *gin.Context) {
	id := paramModelID(c)
	var req updateGoodsSettlementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	gs, err := h.svc.UpdateGoodsSettlement(c.Request.Context(), id, finsvc.UpdateGoodsSettlementInput{
		GoodsName:     req.GoodsName,
		Amount:        req.Amount,
		Status:        req.Status,
		ProjectID:     req.ProjectID,
		BatchID:       req.BatchID,
		CorrelationID: req.CorrelationID,
		Remark:        req.Remark,
		UserID:        userIDFromCtx(c),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gs)
}

func (h *FinanceHandler) DeleteGoodsSettlement(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteGoodsSettlement(c.Request.Context(), id); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// SettleGoodsSettlement 结算货品结算单 POST /:id/settle
func (h *FinanceHandler) SettleGoodsSettlement(c *gin.Context) {
	id := paramModelID(c)
	gs, err := h.svc.SettleGoodsSettlement(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gs)
}

// ========== 项目结算 (Project Settlement) ==========

func (h *FinanceHandler) ListProjectSettlements(c *gin.Context) {
	result, err := h.svc.ListProjectSettlements(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FinanceHandler) GetProjectSettlement(c *gin.Context) {
	id := paramModelID(c)
	ps, err := h.svc.GetProjectSettlement(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, ps)
}

type createProjectSettlementReq struct {
	SettlementNo  string     `json:"settlement_no"`
	ProjectName   string     `json:"project_name" binding:"required"`
	ProjectID     *model.ID  `json:"project_id"`
	Amount        float64    `json:"amount"`
	Status        string     `json:"status"`
	CorrelationID *model.ID  `json:"correlation_id"`
	Remark        string     `json:"remark"`
}

func (h *FinanceHandler) CreateProjectSettlement(c *gin.Context) {
	var req createProjectSettlementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	ps, err := h.svc.CreateProjectSettlement(c.Request.Context(), finsvc.CreateProjectSettlementInput{
		SettlementNo:  req.SettlementNo,
		ProjectName:   req.ProjectName,
		ProjectID:     req.ProjectID,
		Amount:        req.Amount,
		Status:        req.Status,
		CorrelationID: req.CorrelationID,
		Remark:        req.Remark,
		UserID:        userIDFromCtx(c),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, ps)
}

type updateProjectSettlementReq struct {
	ProjectName   *string    `json:"project_name"`
	ProjectID     *model.ID  `json:"project_id"`
	Amount        *float64   `json:"amount"`
	Status        *string    `json:"status"`
	CorrelationID *model.ID  `json:"correlation_id"`
	Remark        *string    `json:"remark"`
}

func (h *FinanceHandler) UpdateProjectSettlement(c *gin.Context) {
	id := paramModelID(c)
	var req updateProjectSettlementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	ps, err := h.svc.UpdateProjectSettlement(c.Request.Context(), id, finsvc.UpdateProjectSettlementInput{
		ProjectName:   req.ProjectName,
		ProjectID:     req.ProjectID,
		Amount:        req.Amount,
		Status:        req.Status,
		CorrelationID: req.CorrelationID,
		Remark:        req.Remark,
		UserID:        userIDFromCtx(c),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, ps)
}

func (h *FinanceHandler) DeleteProjectSettlement(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteProjectSettlement(c.Request.Context(), id); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// SettleProjectSettlement 结算项目结算单 POST /:id/settle
func (h *FinanceHandler) SettleProjectSettlement(c *gin.Context) {
	id := paramModelID(c)
	ps, err := h.svc.SettleProjectSettlement(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, ps)
}

// ========== 进项发票单条操作 (Purchase Invoice Get/Update/Delete) ==========

func (h *FinanceHandler) GetPurchaseInvoice(c *gin.Context) {
	id := paramModelID(c)
	inv, err := h.svc.GetInvoice(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

// UpdatePurchaseInvoice 更新进项发票（金额/备注）
func (h *FinanceHandler) UpdatePurchaseInvoice(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		TotalAmount *float64 `json:"total_amount"`
		Remark      string   `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	inv, err := h.svc.UpdateInvoice(c.Request.Context(), id, finsvc.UpdateInvoiceInput{
		TotalAmount: req.TotalAmount,
		Remark:      req.Remark,
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

// DeletePurchaseInvoice 删除进项发票（仅草稿可删）
func (h *FinanceHandler) DeletePurchaseInvoice(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteInvoice(c.Request.Context(), id); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
