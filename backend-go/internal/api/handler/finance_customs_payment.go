package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
)

// ========== 外币发票 ==========

type foreignInvoiceReq struct {
	InvoiceNo        string  `json:"invoice_no" binding:"required"`
	InvoiceKind      string  `json:"invoice_kind"`
	SellerName       string  `json:"seller_name" binding:"required"`
	SellerCountry    string  `json:"seller_country"`
	BuyerName        string  `json:"buyer_name"`
	OriginalAmount   float64 `json:"original_amount"`
	OriginalCurrency string  `json:"original_currency" binding:"required"`
	ExchangeRate     float64 `json:"exchange_rate" binding:"required"`
	IssueDate        string  `json:"issue_date"`
	Remark           string  `json:"remark"`
}

func (h *FinanceHandler) CreateForeignInvoice(c *gin.Context) {
	var req foreignInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	var issueDate *time.Time
	if req.IssueDate != "" {
		if t, err := time.Parse("2006-01-02", req.IssueDate); err == nil {
			issueDate = &t
		}
	}

	inv, err := h.svc.CreateForeignInvoice(c.Request.Context(), finsvc.ForeignInvoiceInput{
		InvoiceNo:        req.InvoiceNo,
		InvoiceKind:      req.InvoiceKind,
		SellerName:       req.SellerName,
		SellerCountry:    req.SellerCountry,
		BuyerName:        req.BuyerName,
		OriginalAmount:   req.OriginalAmount,
		OriginalCurrency: req.OriginalCurrency,
		ExchangeRate:     req.ExchangeRate,
		IssueDate:        issueDate,
		UserID:           model.ID(userID),
		Remark:           req.Remark,
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

// ========== 海关缴款书 ==========

type customsPaymentReq struct {
	PaymentNo            string  `json:"payment_no" binding:"required"`
	CustomsDeclarationNo string  `json:"customs_declaration_no"`
	IssueDate            string  `json:"issue_date"`
	ImportPort           string  `json:"import_port"`
	CustomsCode          string  `json:"customs_code"`
	GoodsName            string  `json:"goods_name"`
	GoodsCode            string  `json:"goods_code"`
	OriginCountry        string  `json:"origin_country"`
	DutiableValue        float64 `json:"dutiable_value"`
	OriginalCurrency     string  `json:"original_currency"`
	OriginalAmount       float64 `json:"original_amount"`
	ExchangeRate         float64 `json:"exchange_rate"`
	CustomsDuty          float64 `json:"customs_duty"`
	ImportVAT            float64 `json:"import_vat" binding:"required"`
	ImportConsumptionTax float64 `json:"import_consumption_tax"`
}

func (h *FinanceHandler) CreateCustomsPayment(c *gin.Context) {
	var req customsPaymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	var issueDate *time.Time
	if req.IssueDate != "" {
		if t, err := time.Parse("2006-01-02", req.IssueDate); err == nil {
			issueDate = &t
		}
	}

	cert, err := h.svc.CreateCustomsPayment(c.Request.Context(), finsvc.CustomsPaymentInput{
		PaymentNo:            req.PaymentNo,
		CustomsDeclarationNo: req.CustomsDeclarationNo,
		IssueDate:            issueDate,
		ImportPort:           req.ImportPort,
		CustomsCode:          req.CustomsCode,
		GoodsName:            req.GoodsName,
		GoodsCode:            req.GoodsCode,
		OriginCountry:        req.OriginCountry,
		DutiableValue:        req.DutiableValue,
		OriginalCurrency:     req.OriginalCurrency,
		OriginalAmount:       req.OriginalAmount,
		ExchangeRate:         req.ExchangeRate,
		CustomsDuty:          req.CustomsDuty,
		ImportVAT:            req.ImportVAT,
		ImportConsumptionTax: req.ImportConsumptionTax,
		UserID:               model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

func (h *FinanceHandler) ListCustomsPayments(c *gin.Context) {
	status := c.Query("status")
	scope := query.ScopeFromQuery(c.Query("project_id"), c.Query("batch_id"), c.Query("correlation_id"))
	items, err := h.svc.ListCustomsPayments(c.Request.Context(), status, scope)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *FinanceHandler) GetCustomsPayment(c *gin.Context) {
	id := paramModelID(c)
	cert, err := h.svc.GetCustomsPayment(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

type certifyCustomsReq struct {
	Period string `json:"period" binding:"required"`
}

func (h *FinanceHandler) CertifyCustomsPayment(c *gin.Context) {
	id := paramModelID(c)
	var req certifyCustomsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	cert, err := h.svc.CertifyCustomsPayment(c.Request.Context(), id, req.Period, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

func (h *FinanceHandler) RevokeCustomsPayment(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	cert, err := h.svc.RevokeCustomsPayment(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

func (h *FinanceHandler) GetCustomsPaymentStats(c *gin.Context) {
	stats, err := h.svc.GetCustomsPaymentStats(c.Request.Context())
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, stats)
}
