package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
)

// ========== 进项收票 ==========

type receivePurchaseInvoiceReq struct {
	InvoiceNo       string  `json:"invoice_no" binding:"required"`
	InvoiceKind     string  `json:"invoice_kind"`
	SellerName      string  `json:"seller_name" binding:"required"`
	SellerTaxNo     string  `json:"seller_tax_no"`
	BuyerName       string  `json:"buyer_name"`
	BuyerTaxNo      string  `json:"buyer_tax_no"`
	TotalAmount     float64 `json:"total_amount"`
	TaxAmount       float64 `json:"tax_amount"`
	AmountExclTax   float64 `json:"amount_excl_tax"`
	IssueDate       string  `json:"issue_date"`
	Currency        string  `json:"currency"`
	PurchaseOrderID string  `json:"purchase_order_id"` // 关联采购订单 ID
}

func (h *FinanceHandler) ReceivePurchaseInvoice(c *gin.Context) {
	var req receivePurchaseInvoiceReq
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

	var purchaseOrderID *model.ID
	if req.PurchaseOrderID != "" {
		poID := model.ID(req.PurchaseOrderID)
		purchaseOrderID = &poID
	}

	inv, err := h.svc.ReceivePurchaseInvoice(c.Request.Context(), finsvc.ReceivePurchaseInvoiceInput{
		InvoiceNo:       req.InvoiceNo,
		InvoiceKind:     req.InvoiceKind,
		SellerName:      req.SellerName,
		SellerTaxNo:     req.SellerTaxNo,
		BuyerName:       req.BuyerName,
		BuyerTaxNo:      req.BuyerTaxNo,
		TotalAmount:     req.TotalAmount,
		TaxAmount:       req.TaxAmount,
		AmountExclTax:   req.AmountExclTax,
		IssueDate:       issueDate,
		Currency:        req.Currency,
		UserID:          model.ID(userID),
		PurchaseOrderID: purchaseOrderID,
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) ListPurchaseInvoices(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	scope := query.ScopeFromQuery(c.Query("project_id"), c.Query("batch_id"), c.Query("correlation_id"))
	q := finsvc.PurchaseInvoiceQuery{
		Page: query.Page{
			Page:     page,
			PageSize: pageSize,
		},
		Status:       c.Query("status"),
		VerifyStatus: c.Query("verify_status"),
		SellerName:   c.Query("seller_name"),
		Period:       c.Query("period"),
		Scope:        scope,
	}
	result, err := h.svc.ListPurchaseInvoices(c.Request.Context(), q)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, result)
}

// ========== OCR 识别 ==========

func (h *FinanceHandler) OCRInvoice(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传文件")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	src, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "文件打开失败")
		return
	}
	defer src.Close()

	result, err := h.svc.OCRInvoice(c.Request.Context(), finsvc.OCRInvoiceInput{
		FileName: file.Filename,
		MimeType: file.Header.Get("Content-Type"),
		Reader:   src,
		UserID:   model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *FinanceHandler) ListOCRResults(c *gin.Context) {
	invoiceID := paramModelID(c)
	items, err := h.svc.ListOCRResults(c.Request.Context(), invoiceID)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

// ========== 勾选认证 ==========

func (h *FinanceHandler) SelectForCertification(c *gin.Context) {
	invoiceID := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	cert, err := h.svc.SelectForCertification(c.Request.Context(), invoiceID, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

type certifyReq struct {
	CertifyPeriod    string `json:"certify_period" binding:"required"`
	PlatformSerial   string `json:"platform_serial"`
	PlatformResponse string `json:"platform_response"`
}

func (h *FinanceHandler) CertifyInvoice(c *gin.Context) {
	invoiceID := paramModelID(c)
	var req certifyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	cert, err := h.svc.CertifyInvoice(c.Request.Context(), finsvc.CertifyInvoiceInput{
		InvoiceID:        invoiceID,
		CertifyPeriod:    req.CertifyPeriod,
		PlatformSerial:   req.PlatformSerial,
		PlatformResponse: req.PlatformResponse,
		UserID:           model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

type revokeCertReq struct {
	Reason string `json:"reason"`
}

func (h *FinanceHandler) RevokeCertification(c *gin.Context) {
	invoiceID := paramModelID(c)
	var req revokeCertReq
	_ = c.ShouldBindJSON(&req)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	cert, err := h.svc.RevokeCertification(c.Request.Context(), invoiceID, model.ID(userID), req.Reason)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

func (h *FinanceHandler) ListCertifications(c *gin.Context) {
	status := c.Query("status")
	period := c.Query("period")
	items, err := h.svc.ListCertifications(c.Request.Context(), status, period)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *FinanceHandler) GetCertification(c *gin.Context) {
	invoiceID := paramModelID(c)
	cert, err := h.svc.GetCertification(c.Request.Context(), invoiceID)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, cert)
}

func (h *FinanceHandler) GetCertificationStats(c *gin.Context) {
	period := c.Query("period")
	stats, err := h.svc.GetCertificationStats(c.Request.Context(), period)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, stats)
}
