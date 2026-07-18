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

// ========== 收付款单据（资金核算） ==========

func cashReceiptQueryFromCtx(c *gin.Context) finsvc.CashReceiptQuery {
	page := parseIntQuery(c, "page", 1)
	pageSize := parseIntQuery(c, "page_size", 20)
	return finsvc.CashReceiptQuery{
		Page:             page,
		PageSize:         pageSize,
		Search:           c.Query("search"),
		Status:           c.Query("status"),
		Direction:        c.Query("direction"),
		FundType:         c.Query("fund_type"),
		CounterpartyName: c.Query("counterparty_name"),
		PeriodFrom:       c.Query("period_from"),
		PeriodTo:         c.Query("period_to"),
		ProjectID:        c.Query("project_id"),
		BatchID:          c.Query("batch_id"),
		CorrelationID:    c.Query("correlation_id"),
	}
}

func (h *FinanceHandler) ListCashReceipts(c *gin.Context) {
	result, err := h.svc.ListCashReceipts(c.Request.Context(), cashReceiptQueryFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *FinanceHandler) GetCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	r, err := h.svc.GetCashReceipt(c.Request.Context(), id)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

type createCashReceiptReq struct {
	Direction         string  `json:"direction" binding:"required,oneof=receivable payable"`
	FundType          string  `json:"fund_type" binding:"required,oneof=imprest guarantee goods"`
	CounterpartyID    *string `json:"counterparty_id"`
	CounterpartyName  string  `json:"counterparty_name" binding:"required"`
	CounterpartyType  string  `json:"counterparty_type"`
	Amount            float64 `json:"amount" binding:"required,gt=0"`
	Currency          string  `json:"currency"`
	ExchangeRate      *float64 `json:"exchange_rate"`
	PaymentMethod     string  `json:"payment_method"`
	BankAccount       string  `json:"bank_account"`
	CounterBankAccount string `json:"counter_bank_account"`
	TransactionNo     string  `json:"transaction_no"`
	ReceiptDate       string  `json:"receipt_date"`
	DebitAccount      string  `json:"debit_account"`
	CreditAccount     string  `json:"credit_account"`
	ProjectID         *string `json:"project_id"`
	BatchID           *string `json:"batch_id"`
	CorrelationID     *string `json:"correlation_id"`
	ReferenceType     string  `json:"reference_type"`
	ReferenceID       *string `json:"reference_id"`
	Summary           string  `json:"summary"`
	Remark            string  `json:"remark"`
	AttachmentURL     string  `json:"attachment_url"`
}

func (h *FinanceHandler) CreateCashReceipt(c *gin.Context) {
	var req createCashReceiptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	in := finsvc.CreateCashReceiptInput{
		Direction:          model.CashReceiptDirection(req.Direction),
		FundType:           model.CashReceiptFundType(req.FundType),
		CounterpartyName:   req.CounterpartyName,
		CounterpartyType:   req.CounterpartyType,
		Amount:             req.Amount,
		Currency:           req.Currency,
		ExchangeRate:       req.ExchangeRate,
		PaymentMethod:      req.PaymentMethod,
		BankAccount:        req.BankAccount,
		CounterBankAccount: req.CounterBankAccount,
		TransactionNo:      req.TransactionNo,
		ReceiptDate:        req.ReceiptDate,
		DebitAccount:       req.DebitAccount,
		CreditAccount:      req.CreditAccount,
		ReferenceType:      req.ReferenceType,
		Summary:            req.Summary,
		Remark:             req.Remark,
		AttachmentURL:      req.AttachmentURL,
		UserID:             model.ID(userID),
	}
	if req.CounterpartyID != nil {
		id := model.ID(*req.CounterpartyID)
		in.CounterpartyID = &id
	}
	if req.ProjectID != nil {
		id := model.ID(*req.ProjectID)
		in.ProjectID = &id
	}
	if req.BatchID != nil {
		id := model.ID(*req.BatchID)
		in.BatchID = &id
	}
	if req.CorrelationID != nil {
		id := model.ID(*req.CorrelationID)
		in.CorrelationID = &id
	}
	if req.ReferenceID != nil {
		id := model.ID(*req.ReferenceID)
		in.ReferenceID = &id
	}

	r, err := h.svc.CreateCashReceipt(c.Request.Context(), in)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, r)
}

type updateCashReceiptReq struct {
	CounterpartyID    *string  `json:"counterparty_id"`
	CounterpartyName  *string  `json:"counterparty_name"`
	Amount            *float64 `json:"amount"`
	Currency          *string  `json:"currency"`
	PaymentMethod     *string  `json:"payment_method"`
	BankAccount       *string  `json:"bank_account"`
	CounterBankAccount *string `json:"counter_bank_account"`
	TransactionNo     *string  `json:"transaction_no"`
	ReceiptDate       *string  `json:"receipt_date"`
	DebitAccount      *string  `json:"debit_account"`
	CreditAccount     *string  `json:"credit_account"`
	ProjectID         *string  `json:"project_id"`
	BatchID           *string  `json:"batch_id"`
	CorrelationID     *string  `json:"correlation_id"`
	Summary           *string  `json:"summary"`
	Remark            *string  `json:"remark"`
	AttachmentURL     *string  `json:"attachment_url"`
}

func (h *FinanceHandler) UpdateCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	var req updateCashReceiptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	in := finsvc.UpdateCashReceiptInput{
		CounterpartyName:   req.CounterpartyName,
		Amount:             req.Amount,
		Currency:           req.Currency,
		PaymentMethod:      req.PaymentMethod,
		BankAccount:        req.BankAccount,
		CounterBankAccount: req.CounterBankAccount,
		TransactionNo:      req.TransactionNo,
		ReceiptDate:        req.ReceiptDate,
		DebitAccount:       req.DebitAccount,
		CreditAccount:      req.CreditAccount,
		Summary:            req.Summary,
		Remark:             req.Remark,
		AttachmentURL:      req.AttachmentURL,
	}
	if req.CounterpartyID != nil {
		idv := model.ID(*req.CounterpartyID)
		in.CounterpartyID = &idv
	}
	if req.ProjectID != nil {
		idv := model.ID(*req.ProjectID)
		in.ProjectID = &idv
	}
	if req.BatchID != nil {
		idv := model.ID(*req.BatchID)
		in.BatchID = &idv
	}
	if req.CorrelationID != nil {
		idv := model.ID(*req.CorrelationID)
		in.CorrelationID = &idv
	}
	r, err := h.svc.UpdateCashReceipt(c.Request.Context(), id, in)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

func (h *FinanceHandler) SubmitCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	r, err := h.svc.SubmitCashReceipt(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

type approveCashReceiptReq struct {
	Remark string `json:"remark"`
}

func (h *FinanceHandler) ApproveCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var req approveCashReceiptReq
	_ = c.ShouldBindJSON(&req)
	r, err := h.svc.ApproveCashReceipt(c.Request.Context(), id, model.ID(userID), req.Remark)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

type rejectCashReceiptReq struct {
	Remark string `json:"remark"`
}

func (h *FinanceHandler) RejectCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var req rejectCashReceiptReq
	_ = c.ShouldBindJSON(&req)
	r, err := h.svc.RejectCashReceipt(c.Request.Context(), id, model.ID(userID), req.Remark)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

type postCashReceiptReq struct {
	VoucherNo string `json:"voucher_no" binding:"required"`
}

func (h *FinanceHandler) PostCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var req postCashReceiptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "凭证号不能为空")
		return
	}
	r, err := h.svc.PostCashReceipt(c.Request.Context(), id, model.ID(userID), req.VoucherNo)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

type voidCashReceiptReq struct {
	Remark string `json:"remark"`
}

func (h *FinanceHandler) VoidCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var req voidCashReceiptReq
	_ = c.ShouldBindJSON(&req)
	r, err := h.svc.VoidCashReceipt(c.Request.Context(), id, model.ID(userID), req.Remark)
	if err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, r)
}

func (h *FinanceHandler) DeleteCashReceipt(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteCashReceipt(c.Request.Context(), id); err != nil {
		writeFinErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *FinanceHandler) GetCashReceiptStats(c *gin.Context) {
	direction := c.Query("direction")
	if direction == "" {
		direction = "receivable"
	}
	projectID := c.Query("project_id")
	batchID := c.Query("batch_id")
	correlationID := c.Query("correlation_id")
	stats, err := h.svc.GetCashReceiptStats(c.Request.Context(), model.CashReceiptDirection(direction), projectID, batchID, correlationID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}

// ========== 核销 API ==========

type createWriteOffReq struct {
	InvoiceID       *string  `json:"invoice_id"`
	ReferenceType   string   `json:"reference_type"`
	ReferenceID     *string  `json:"reference_id"`
	WriteOffAmount  float64  `json:"write_off_amount" binding:"required,gt=0"`
	WriteOffDate    string   `json:"write_off_date"`
	Remark          string   `json:"remark"`
}

func (h *FinanceHandler) CreateCashReceiptWriteOff(c *gin.Context) {
	receiptID := paramModelID(c)
	var req createWriteOffReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	in := finsvc.CreateCashReceiptWriteOffInput{
		ReceiptID:       receiptID,
		WriteOffAmount:  req.WriteOffAmount,
		WriteOffDate:    req.WriteOffDate,
		Remark:          req.Remark,
		ReferenceType:   req.ReferenceType,
		UserID:          model.ID(userID),
	}
	if req.InvoiceID != nil {
		id := model.ID(*req.InvoiceID)
		in.InvoiceID = &id
	}
	if req.ReferenceID != nil {
		id := model.ID(*req.ReferenceID)
		in.ReferenceID = &id
	}

	writeOff, err := h.svc.CreateCashReceiptWriteOff(c.Request.Context(), in)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, writeOff)
}

func (h *FinanceHandler) ListCashReceiptWriteOffs(c *gin.Context) {
	receiptID := paramModelID(c)
	writeOffs, err := h.svc.ListCashReceiptWriteOffs(c.Request.Context(), receiptID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, writeOffs)
}

// parseIntQuery 解析 int 类型查询参数
func parseIntQuery(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n := 0
	for _, ch := range v {
		if ch >= '0' && ch <= '9' {
			n = n*10 + int(ch-'0')
		} else {
			return def
		}
	}
	return n
}

// 确保使用 time 包（避免未使用告警）
var _ = time.Now
