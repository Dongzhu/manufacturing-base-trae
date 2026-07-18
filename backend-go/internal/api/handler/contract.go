package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
)

type ContractHandler struct {
	svc *contractsvc.Service
}

func NewContractHandler(svc *contractsvc.Service) *ContractHandler {
	return &ContractHandler{svc: svc}
}

func contractQueryFromCtx(c *gin.Context) contractsvc.ListQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	// 搜索关键字兼容 search / keyword / q
	search := c.Query("search")
	if search == "" {
		search = c.Query("keyword")
	}
	if search == "" {
		search = c.Query("q")
	}
	exact := c.Query("exact") == "1" || c.Query("exact") == "true" || c.Query("match") == "exact"
	return contractsvc.ListQuery{
		Page: query.Page{
			Page: page, PageSize: pageSize,
			Search: search, Status: c.Query("status"),
			ProjectID: c.Query("project_id"), BatchID: c.Query("batch_id"),
			CorrelationID: c.Query("correlation_id"),
			Exact:         exact,
			SearchField:   c.Query("search_field"),
		},
		ContractType:  c.Query("contract_type"),
		Stage:         c.Query("stage"),
		ReferenceType: c.Query("reference_type"),
		ReferenceID:   c.Query("reference_id"),
		View:          c.Query("view"),
	}
}

func (h *ContractHandler) List(c *gin.Context) {
	result, err := h.svc.List(c.Request.Context(), contractQueryFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ContractHandler) Summary(c *gin.Context) {
	result, err := h.svc.Summary(c.Request.Context(), contractQueryFromCtx(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ContractHandler) Get(c *gin.Context) {
	id := paramModelID(c)
	ct, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

func (h *ContractHandler) Create(c *gin.Context) {
	var req struct {
		Title         string     `json:"title" binding:"required"`
		ContractType  string     `json:"contract_type" binding:"required"`
		Stage         string     `json:"stage"`
		ReferenceType string     `json:"reference_type"`
		ReferenceID   *model.ID  `json:"reference_id"`
		PartyType     string     `json:"party_type"`
		PartyID       *model.ID  `json:"party_id"`
		PartyName     string     `json:"party_name"`
		MaterialID    *model.ID  `json:"material_id"`
		MaterialName  string     `json:"material_name"`
		CorrelationID model.ID   `json:"correlation_id" binding:"required"`
		ProjectID     *model.ID  `json:"project_id"`
		BatchID       *model.ID  `json:"batch_id"`
		TotalAmount   float64    `json:"total_amount"`
		Currency      string     `json:"currency"`
		EffectiveDate *time.Time `json:"effective_date"`
		ExpiryDate    *time.Time `json:"expiry_date"`
		Remark        string     `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ct, err := h.svc.Create(c.Request.Context(), contractsvc.CreateInput{
		Title: req.Title, ContractType: req.ContractType, Stage: req.Stage,
		ReferenceType: req.ReferenceType, ReferenceID: req.ReferenceID,
		PartyType: req.PartyType, PartyID: req.PartyID,
		MaterialID:    req.MaterialID,
		CorrelationID: req.CorrelationID, ProjectID: req.ProjectID, BatchID: req.BatchID,
		TotalAmount: req.TotalAmount, Currency: req.Currency,
		EffectiveDate: req.EffectiveDate, ExpiryDate: req.ExpiryDate,
		Remark: req.Remark, UserID: model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ct)
}

func (h *ContractHandler) Update(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Title         *string    `json:"title"`
		TotalAmount   *float64   `json:"total_amount"`
		PartyName     *string    `json:"party_name"`
		MaterialName  *string    `json:"material_name"`
		EffectiveDate *time.Time `json:"effective_date"`
		ExpiryDate    *time.Time `json:"expiry_date"`
		Remark        *string    `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	ct, err := h.svc.Update(c.Request.Context(), id, contractsvc.UpdateInput{
		Title: req.Title, TotalAmount: req.TotalAmount,
		EffectiveDate: req.EffectiveDate,
		ExpiryDate:    req.ExpiryDate, Remark: req.Remark,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ct)
}

func (h *ContractHandler) Delete(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ContractHandler) Action(c *gin.Context) {
	id := paramModelID(c)
	action := c.Param("action")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ct, err := h.svc.Transition(c.Request.Context(), id, action, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, ct)
}

func writeContractErr(c *gin.Context, err error) {
	if errors.Is(err, contractsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
