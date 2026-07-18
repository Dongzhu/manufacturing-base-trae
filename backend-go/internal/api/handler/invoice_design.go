package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	invoicedesignsvc "github.com/manufacturing-base/backend-go/internal/service/invoicedesign"
)

type InvoiceDesignHandler struct {
	templateSvc *invoicedesignsvc.TemplateService
	designSvc   *invoicedesignsvc.DesignService
}

func NewInvoiceDesignHandler(templateSvc *invoicedesignsvc.TemplateService, designSvc *invoicedesignsvc.DesignService) *InvoiceDesignHandler {
	return &InvoiceDesignHandler{
		templateSvc: templateSvc,
		designSvc:   designSvc,
	}
}

// Template handlers

// ListTemplates 获取发票模板列表
func (h *InvoiceDesignHandler) ListTemplates(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	q := query.Page{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		Status:   c.Query("status"),
	}

	result, err := h.templateSvc.ListTemplates(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// GetTemplate 获取单个发票模板
func (h *InvoiceDesignHandler) GetTemplate(c *gin.Context) {
	id := paramModelID(c)
	template, err := h.templateSvc.GetTemplate(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, template)
}

// CreateTemplate 创建发票模板
func (h *InvoiceDesignHandler) CreateTemplate(c *gin.Context) {
	var req struct {
		TemplateCode   string `json:"template_code" binding:"required"`
		TemplateName   string `json:"template_name" binding:"required"`
		TemplateType   string `json:"template_type" binding:"required"`
		CountryCode    string `json:"country_code"`
		TemplateSchema string `json:"template_schema" binding:"required"`
		LayoutConfig   string `json:"layout_config"`
		IsDefault      bool   `json:"is_default"`
		Remark         string `json:"remark"`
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

	templateSchema := []byte(req.TemplateSchema)
	layoutConfig := []byte(req.LayoutConfig)

	createdBy := model.ID(userID)

	template, err := h.templateSvc.CreateTemplate(c.Request.Context(), invoicedesignsvc.CreateTemplateInput{
		TemplateCode:   req.TemplateCode,
		TemplateName:   req.TemplateName,
		TemplateType:   req.TemplateType,
		CountryCode:    req.CountryCode,
		TemplateSchema: templateSchema,
		LayoutConfig:   layoutConfig,
		IsDefault:      req.IsDefault,
		CreatedBy:      &createdBy,
		Remark:         req.Remark,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, template)
}

// UpdateTemplate 更新发票模板
func (h *InvoiceDesignHandler) UpdateTemplate(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		TemplateName   *string `json:"template_name"`
		TemplateSchema string  `json:"template_schema"`
		LayoutConfig   string  `json:"layout_config"`
		IsActive       *bool   `json:"is_active"`
		IsDefault      *bool   `json:"is_default"`
		Remark         *string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	templateSchema := []byte(req.TemplateSchema)
	layoutConfig := []byte(req.LayoutConfig)

	template, err := h.templateSvc.UpdateTemplate(c.Request.Context(), id, invoicedesignsvc.UpdateTemplateInput{
		TemplateName:   req.TemplateName,
		TemplateSchema: templateSchema,
		LayoutConfig:   layoutConfig,
		IsActive:       req.IsActive,
		IsDefault:      req.IsDefault,
		Remark:         req.Remark,
	})

	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, template)
}

// DeleteTemplate 删除发票模板
func (h *InvoiceDesignHandler) DeleteTemplate(c *gin.Context) {
	id := paramModelID(c)
	if err := h.templateSvc.DeleteTemplate(c.Request.Context(), id); err != nil {
		if errors.Is(err, invoicedesignsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"deleted": true})
}

// Design handlers

// ListDesigns 获取发票设计列表
func (h *InvoiceDesignHandler) ListDesigns(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	q := invoicedesignsvc.ListDesignQuery{
		Page: query.Page{
			Page:     page,
			PageSize: pageSize,
			Search:   c.Query("search"),
		},
		TemplateID:   c.Query("template_id"),
		InvoiceID:    c.Query("invoice_id"),
		DesignStatus: c.Query("design_status"),
	}

	result, err := h.designSvc.ListDesigns(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// GetDesign 获取单个发票设计
func (h *InvoiceDesignHandler) GetDesign(c *gin.Context) {
	id := paramModelID(c)
	design, err := h.designSvc.GetDesign(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrDesignNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, design)
}

// CreateDesign 创建发票设计
func (h *InvoiceDesignHandler) CreateDesign(c *gin.Context) {
	var req struct {
		TemplateID string `json:"template_id" binding:"required"`
		InvoiceID  string `json:"invoice_id"`
		DesignData string `json:"design_data" binding:"required"`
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

	var invoiceID *model.ID
	if req.InvoiceID != "" {
		id := model.ID(req.InvoiceID)
		invoiceID = &id
	}

	designData := []byte(req.DesignData)

	createdBy := model.ID(userID)

	design, err := h.designSvc.CreateDesign(c.Request.Context(), invoicedesignsvc.CreateDesignInput{
		TemplateID: model.ID(req.TemplateID),
		InvoiceID:  invoiceID,
		DesignData: designData,
		CreatedBy:  &createdBy,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, design)
}

// UpdateDesign 更新发票设计
func (h *InvoiceDesignHandler) UpdateDesign(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		DesignData string `json:"design_data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	designData := []byte(req.DesignData)

	design, err := h.designSvc.UpdateDesign(c.Request.Context(), id, invoicedesignsvc.UpdateDesignInput{
		DesignData: designData,
	})

	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrDesignNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, design)
}

// ApproveDesign 审批发票设计
func (h *InvoiceDesignHandler) ApproveDesign(c *gin.Context) {
	id := paramModelID(c)

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	design, err := h.designSvc.ApproveDesign(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrDesignNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, design)
}

// ArchiveDesign 归档发票设计
func (h *InvoiceDesignHandler) ArchiveDesign(c *gin.Context) {
	id := paramModelID(c)

	design, err := h.designSvc.ArchiveDesign(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, invoicedesignsvc.ErrDesignNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, design)
}

// DeleteDesign 删除发票设计
func (h *InvoiceDesignHandler) DeleteDesign(c *gin.Context) {
	id := paramModelID(c)
	if err := h.designSvc.DeleteDesign(c.Request.Context(), id); err != nil {
		if errors.Is(err, invoicedesignsvc.ErrDesignNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"deleted": true})
}
