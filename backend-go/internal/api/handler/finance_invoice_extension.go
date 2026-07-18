package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
)

// ========== 明细行 ==========

type invoiceItemReq struct {
	GoodsName             string     `json:"goods_name" binding:"required"`
	SpecModel             string     `json:"spec_model"`
	Unit                  string     `json:"unit"`
	Quantity              float64    `json:"quantity" binding:"required"`
	UnitPrice             float64    `json:"unit_price" binding:"required"`
	TaxRate               float64    `json:"tax_rate"`
	TaxClassificationCode string     `json:"tax_classification_code"`
	DiscountFlag          int        `json:"discount_flag"`
	DiscountAmount        float64    `json:"discount_amount"`
	ZeroTaxFlag           string     `json:"zero_tax_flag"`
	MaterialID            *model.ID  `json:"material_id"`
	ProductID             *model.ID  `json:"product_id"`
}

func (h *FinanceHandler) ListInvoiceItems(c *gin.Context) {
	invoiceID := paramModelID(c)
	items, err := h.svc.ListInvoiceItems(c.Request.Context(), invoiceID)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *FinanceHandler) AddInvoiceItem(c *gin.Context) {
	invoiceID := paramModelID(c)
	var req invoiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	item, err := h.svc.AddInvoiceItem(c.Request.Context(), invoiceID, finsvc.InvoiceItemInput{
		GoodsName:             req.GoodsName,
		SpecModel:             req.SpecModel,
		Unit:                  req.Unit,
		Quantity:              req.Quantity,
		UnitPrice:             req.UnitPrice,
		TaxRate:               req.TaxRate,
		TaxClassificationCode: req.TaxClassificationCode,
		DiscountFlag:          req.DiscountFlag,
		DiscountAmount:        req.DiscountAmount,
		ZeroTaxFlag:           req.ZeroTaxFlag,
		MaterialID:            req.MaterialID,
		ProductID:             req.ProductID,
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *FinanceHandler) UpdateInvoiceItem(c *gin.Context) {
	invoiceID := paramModelID(c)
	itemID := paramModelIDNamed(c, "item_id")
	var req invoiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	item, err := h.svc.UpdateInvoiceItem(c.Request.Context(), invoiceID, itemID, finsvc.InvoiceItemInput{
		GoodsName:             req.GoodsName,
		SpecModel:             req.SpecModel,
		Unit:                  req.Unit,
		Quantity:              req.Quantity,
		UnitPrice:             req.UnitPrice,
		TaxRate:               req.TaxRate,
		TaxClassificationCode: req.TaxClassificationCode,
		DiscountFlag:          req.DiscountFlag,
		DiscountAmount:        req.DiscountAmount,
		ZeroTaxFlag:           req.ZeroTaxFlag,
		MaterialID:            req.MaterialID,
		ProductID:             req.ProductID,
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *FinanceHandler) DeleteInvoiceItem(c *gin.Context) {
	invoiceID := paramModelID(c)
	itemID := paramModelIDNamed(c, "item_id")
	if err := h.svc.DeleteInvoiceItem(c.Request.Context(), invoiceID, itemID); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ========== 开票（开具数电票） ==========

type issueInvoiceReq struct {
	InvoiceKind        string `json:"invoice_kind" binding:"required"`
	BuyerName          string `json:"buyer_name" binding:"required"`
	BuyerTaxNo         string `json:"buyer_tax_no"`
	BuyerAddressPhone  string `json:"buyer_address_phone"`
	BuyerBankAccount   string `json:"buyer_bank_account"`
	Payee              string `json:"payee"`
	Reviewer           string `json:"reviewer"`
	Drawer             string `json:"drawer"`
}

func (h *FinanceHandler) IssueInvoice(c *gin.Context) {
	id := paramModelID(c)
	var req issueInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	inv, err := h.svc.IssueInvoice(c.Request.Context(), finsvc.IssueInvoiceInput{
		InvoiceID:         id,
		InvoiceKind:       req.InvoiceKind,
		BuyerName:         req.BuyerName,
		BuyerTaxNo:        req.BuyerTaxNo,
		BuyerAddressPhone: req.BuyerAddressPhone,
		BuyerBankAccount:  req.BuyerBankAccount,
		Payee:             req.Payee,
		Reviewer:          req.Reviewer,
		Drawer:            req.Drawer,
		UserID:            model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *FinanceHandler) GetInvoiceDetail(c *gin.Context) {
	id := paramModelID(c)
	inv, err := h.svc.GetInvoiceDetail(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

// ========== 红字发票 ==========

type redLetterReq struct {
	OriginalInvoiceID model.ID `json:"original_invoice_id" binding:"required"`
	Reason            string   `json:"reason" binding:"required"`
	ApplyType         string   `json:"apply_type" binding:"required"`
	ApplyOrganization string   `json:"apply_organization"`
}

func (h *FinanceHandler) CreateRedLetter(c *gin.Context) {
	var req redLetterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	rl, err := h.svc.CreateRedLetter(c.Request.Context(), finsvc.RedLetterInput{
		OriginalInvoiceID: req.OriginalInvoiceID,
		Reason:            req.Reason,
		ApplyType:         req.ApplyType,
		ApplyOrganization: req.ApplyOrganization,
		UserID:            model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, rl)
}

func (h *FinanceHandler) ListRedLetters(c *gin.Context) {
	var originalID *model.ID
	if v := c.Query("original_invoice_id"); v != "" {
		id := model.ID(v)
		originalID = &id
	}
	items, err := h.svc.ListRedLetters(c.Request.Context(), originalID)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *FinanceHandler) SubmitRedLetter(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	rl, err := h.svc.SubmitRedLetter(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, rl)
}

func (h *FinanceHandler) IssueRedInvoice(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	inv, err := h.svc.IssueRedInvoice(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, inv)
}

// ========== 验真 ==========

type verifyReq struct {
	VerifyChannel string `json:"verify_channel" binding:"required"`
	PlatformData  string `json:"platform_data"`
	VerifyResult  string `json:"verify_result" binding:"required"`
}

func (h *FinanceHandler) VerifyInvoice(c *gin.Context) {
	id := paramModelID(c)
	var req verifyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	v, err := h.svc.VerifyInvoice(c.Request.Context(), finsvc.VerifyInput{
		InvoiceID:     id,
		VerifyChannel: req.VerifyChannel,
		PlatformData:  req.PlatformData,
		VerifyResult:  req.VerifyResult,
		UserID:        model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, v)
}

func (h *FinanceHandler) ListVerifications(c *gin.Context) {
	id := paramModelID(c)
	items, err := h.svc.ListVerifications(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

// ========== 附件 ==========

type attachmentReq struct {
	FileKind        string     `json:"file_kind" binding:"required"`
	FileURL         string     `json:"file_url" binding:"required"`
	FileHash        string     `json:"file_hash" binding:"required"`
	SignatureCertNo string     `json:"signature_cert_no"`
	SignedAt        *time.Time `json:"signed_at"`
}

func (h *FinanceHandler) ListAttachments(c *gin.Context) {
	invoiceID := paramModelID(c)
	items, err := h.svc.ListAttachments(c.Request.Context(), invoiceID)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *FinanceHandler) AddAttachment(c *gin.Context) {
	invoiceID := paramModelID(c)
	var req attachmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	att, err := h.svc.AddAttachment(c.Request.Context(), finsvc.AttachmentInput{
		InvoiceID:       invoiceID,
		FileKind:        req.FileKind,
		FileURL:         req.FileURL,
		FileHash:        req.FileHash,
		SignatureCertNo: req.SignatureCertNo,
		SignedAt:        req.SignedAt,
		UserID:          model.ID(userID),
	})
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, att)
}

func (h *FinanceHandler) DeleteAttachment(c *gin.Context) {
	invoiceID := paramModelID(c)
	attachmentID := paramModelIDNamed(c, "attachment_id")
	if err := h.svc.DeleteAttachment(c.Request.Context(), invoiceID, attachmentID); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *FinanceHandler) ArchiveAttachment(c *gin.Context) {
	attachmentID := paramModelIDNamed(c, "attachment_id")
	if err := h.svc.ArchiveAttachment(c.Request.Context(), attachmentID); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"archived": true})
}
