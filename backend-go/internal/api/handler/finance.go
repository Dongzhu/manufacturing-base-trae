package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
)

type FinanceHandler struct {
	svc *finsvc.Service
}

func NewFinanceHandler(svc *finsvc.Service) *FinanceHandler {
	return &FinanceHandler{svc: svc}
}

func (h *FinanceHandler) ListInvoices(c *gin.Context) {
	result, err := h.svc.ListInvoices(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FinanceHandler) GetInvoice(c *gin.Context) {
	id := paramModelID(c)
	inv, err := h.svc.GetInvoice(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) UpdateInvoice(c *gin.Context) {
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

func (h *FinanceHandler) DeleteInvoice(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteInvoice(c.Request.Context(), id); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

type createInvoiceReq struct {
	CustomerID    *model.ID `json:"customer_id"`
	TotalAmount   float64   `json:"total_amount" binding:"required"`
	CorrelationID *model.ID `json:"correlation_id"`
	ProjectID     *model.ID `json:"project_id"`
	BatchID       *model.ID `json:"batch_id"`
}

func (h *FinanceHandler) CreateInvoice(c *gin.Context) {
	var req createInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	inv, err := h.svc.CreateInvoice(c.Request.Context(), finsvc.CreateInvoiceInput{
		CustomerID:    req.CustomerID,
		TotalAmount:   req.TotalAmount,
		CorrelationID: req.CorrelationID,
		ProjectID:     req.ProjectID,
		BatchID:       req.BatchID,
		UserID:        model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) SendInvoice(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	inv, err := h.svc.SendInvoice(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

type paymentReq struct {
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	PaymentMethod string  `json:"method" binding:"required"`
	Remark        string  `json:"remark"`
}

func (h *FinanceHandler) RecordPayment(c *gin.Context) {
	invoiceID := paramModelID(c)
	var req paymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	inv, err := h.svc.RecordPayment(c.Request.Context(), finsvc.PaymentInput{
		InvoiceID:     invoiceID,
		Amount:        req.Amount,
		PaymentMethod: req.PaymentMethod,
		Remark:        req.Remark,
		UserID:        model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) ListPayments(c *gin.Context) {
	result, err := h.svc.ListPayments(c.Request.Context(), pageFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func writeFinErr(c *gin.Context, err error) {
	if errors.Is(err, finsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
