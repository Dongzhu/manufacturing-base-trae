package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	contractextsvc "github.com/manufacturing-base/backend-go/internal/service/contractextension"
)

type ContractExtensionHandler struct {
	templateSvc *contractextsvc.TemplateService
	versionSvc  *contractextsvc.VersionService
	clauseSvc   *contractextsvc.ClauseService
	originalSvc *contractextsvc.OriginalService
	flowSvc     *contractextsvc.ApprovalFlowService
}

func NewContractExtensionHandler(
	templateSvc *contractextsvc.TemplateService,
	versionSvc *contractextsvc.VersionService,
	clauseSvc *contractextsvc.ClauseService,
	originalSvc *contractextsvc.OriginalService,
	flowSvc *contractextsvc.ApprovalFlowService,
) *ContractExtensionHandler {
	return &ContractExtensionHandler{
		templateSvc: templateSvc,
		versionSvc:  versionSvc,
		clauseSvc:   clauseSvc,
		originalSvc: originalSvc,
		flowSvc:     flowSvc,
	}
}

// Template handlers

// ListTemplates 获取合同模板列表
func (h *ContractExtensionHandler) ListTemplates(c *gin.Context) {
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

// GetTemplate 获取单个合同模板
func (h *ContractExtensionHandler) GetTemplate(c *gin.Context) {
	id := paramModelID(c)
	template, err := h.templateSvc.GetTemplate(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, template)
}

// CreateTemplate 创建合同模板
func (h *ContractExtensionHandler) CreateTemplate(c *gin.Context) {
	var req struct {
		TemplateCode    string `json:"template_code" binding:"required"`
		TemplateName    string `json:"template_name" binding:"required"`
		ContractType    string `json:"contract_type" binding:"required"`
		TemplateContent string `json:"template_content" binding:"required"`
		TemplateVars    string `json:"template_vars"`
		ClauseLibrary   string `json:"clause_library"`
		IsDefault       bool   `json:"is_default"`
		Remark          string `json:"remark"`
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

	templateVars := []byte(req.TemplateVars)
	clauseLibrary := []byte(req.ClauseLibrary)

	createdBy := model.ID(userID)

	template, err := h.templateSvc.CreateTemplate(c.Request.Context(), contractextsvc.CreateTemplateInput{
		TemplateCode:    req.TemplateCode,
		TemplateName:    req.TemplateName,
		ContractType:    req.ContractType,
		TemplateContent: req.TemplateContent,
		TemplateVars:    templateVars,
		ClauseLibrary:   clauseLibrary,
		IsDefault:       req.IsDefault,
		CreatedBy:       &createdBy,
		Remark:          req.Remark,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, template)
}

// UpdateTemplate 更新合同模板
func (h *ContractExtensionHandler) UpdateTemplate(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		TemplateName    *string `json:"template_name"`
		TemplateContent *string `json:"template_content"`
		TemplateVars    string  `json:"template_vars"`
		ClauseLibrary   string  `json:"clause_library"`
		IsActive        *bool   `json:"is_active"`
		IsDefault       *bool   `json:"is_default"`
		Remark          *string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	templateVars := []byte(req.TemplateVars)
	clauseLibrary := []byte(req.ClauseLibrary)

	template, err := h.templateSvc.UpdateTemplate(c.Request.Context(), id, contractextsvc.UpdateTemplateInput{
		TemplateName:    req.TemplateName,
		TemplateContent: req.TemplateContent,
		TemplateVars:    templateVars,
		ClauseLibrary:   clauseLibrary,
		IsActive:        req.IsActive,
		IsDefault:       req.IsDefault,
		Remark:          req.Remark,
	})

	if err != nil {
		if errors.Is(err, contractextsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, template)
}

// ApproveTemplate 审批合同模板
func (h *ContractExtensionHandler) ApproveTemplate(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Status string `json:"status" binding:"required"`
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

	template, err := h.templateSvc.ApproveTemplate(c.Request.Context(), id, model.ID(userID), req.Status)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, template)
}

// DeleteTemplate 删除合同模板
func (h *ContractExtensionHandler) DeleteTemplate(c *gin.Context) {
	id := paramModelID(c)
	if err := h.templateSvc.DeleteTemplate(c.Request.Context(), id); err != nil {
		if errors.Is(err, contractextsvc.ErrTemplateNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"deleted": true})
}

// GenerateContractFromTemplate 从模板生成合同
func (h *ContractExtensionHandler) GenerateContractFromTemplate(c *gin.Context) {
	templateID := paramModelID(c)
	var req struct {
		Title         string     `json:"title" binding:"required"`
		Stage         string     `json:"stage"`
		ReferenceType string     `json:"reference_type"`
		ReferenceID   *model.ID  `json:"reference_id"`
		PartyType     string     `json:"party_type"`
		PartyID       *model.ID  `json:"party_id"`
		MaterialID    *model.ID  `json:"material_id"`
		CorrelationID model.ID   `json:"correlation_id" binding:"required"`
		ProjectID     *model.ID  `json:"project_id"`
		BatchID       *model.ID  `json:"batch_id"`
		TotalAmount   float64    `json:"total_amount"`
		Currency      string     `json:"currency"`
		EffectiveDate *time.Time `json:"effective_date"`
		ExpiryDate    *time.Time `json:"expiry_date"`
		Remark        string     `json:"remark"`
		Variables     string     `json:"variables"`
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

	var variables map[string]string
	if req.Variables != "" {
		// 解析变量映射 JSON（前端传入 {"var.key": "value", ...} 格式）
		if err := json.Unmarshal([]byte(req.Variables), &variables); err != nil {
			response.Error(c, http.StatusBadRequest, 400, "variables 字段不是合法的 JSON 对象")
			return
		}
	}

	contract, err := h.templateSvc.GenerateContractFromTemplate(c.Request.Context(), templateID, contractextsvc.GenerateContractInput{
		Title:         req.Title,
		Stage:         req.Stage,
		ReferenceType: req.ReferenceType,
		ReferenceID:   req.ReferenceID,
		PartyType:     req.PartyType,
		PartyID:       req.PartyID,
		MaterialID:    req.MaterialID,
		CorrelationID: req.CorrelationID,
		ProjectID:     req.ProjectID,
		BatchID:       req.BatchID,
		TotalAmount:   req.TotalAmount,
		Currency:      req.Currency,
		EffectiveDate: req.EffectiveDate,
		ExpiryDate:    req.ExpiryDate,
		Remark:        req.Remark,
		Variables:     variables,
		CreatedBy:     model.ID(userID),
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, contract)
}

// Version handlers

// ListVersions 获取合同版本历史
func (h *ContractExtensionHandler) ListVersions(c *gin.Context) {
	contractID := paramModelID(c)
	versions, err := h.versionSvc.ListVersions(c.Request.Context(), contractID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, versions)
}

// GetCurrentVersion 获取当前版本
func (h *ContractExtensionHandler) GetCurrentVersion(c *gin.Context) {
	contractID := paramModelID(c)
	version, err := h.versionSvc.GetCurrentVersion(c.Request.Context(), contractID)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrVersionNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, version)
}

// CreateVersion 创建新版本
func (h *ContractExtensionHandler) CreateVersion(c *gin.Context) {
	contractID := paramModelID(c)
	var req struct {
		VersionContent string `json:"version_content" binding:"required"`
		ChangeSummary  string `json:"change_summary"`
		Metadata       string `json:"metadata"`
		Changes        string `json:"changes"`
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

	metadata := []byte(req.Metadata)

	version, err := h.versionSvc.CreateVersion(c.Request.Context(), contractID, contractextsvc.CreateVersionInput{
		VersionContent: req.VersionContent,
		ChangeSummary:  req.ChangeSummary,
		ChangedBy:      model.ID(userID),
		Metadata:       metadata,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, version)
}

// Clause handlers

// ListClauses 获取条款列表
func (h *ContractExtensionHandler) ListClauses(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var isActive *bool
	if c.Query("is_active") != "" {
		val := c.Query("is_active") == "true"
		isActive = &val
	}

	q := contractextsvc.ListClauseQuery{
		Page: query.Page{
			Page:     page,
			PageSize: pageSize,
			Search:   c.Query("search"),
		},
		ClauseCategory: c.Query("clause_category"),
		IsActive:       isActive,
	}

	result, err := h.clauseSvc.ListClauses(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// GetClause 获取单个条款
func (h *ContractExtensionHandler) GetClause(c *gin.Context) {
	id := paramModelID(c)
	clause, err := h.clauseSvc.GetClause(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrClauseNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, clause)
}

// CreateClause 创建条款
func (h *ContractExtensionHandler) CreateClause(c *gin.Context) {
	var req struct {
		ClauseCode     string `json:"clause_code" binding:"required"`
		ClauseName     string `json:"clause_name" binding:"required"`
		ClauseCategory string `json:"clause_category" binding:"required"`
		ClauseContent  string `json:"clause_content" binding:"required"`
		ClauseVars     string `json:"clause_vars"`
		IsMandatory    bool   `json:"is_mandatory"`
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

	clauseVars := []byte(req.ClauseVars)

	createdBy := model.ID(userID)

	clause, err := h.clauseSvc.CreateClause(c.Request.Context(), contractextsvc.CreateClauseInput{
		ClauseCode:     req.ClauseCode,
		ClauseName:     req.ClauseName,
		ClauseCategory: req.ClauseCategory,
		ClauseContent:  req.ClauseContent,
		ClauseVars:     clauseVars,
		IsMandatory:    req.IsMandatory,
		CreatedBy:      &createdBy,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, clause)
}

// UpdateClause 更新条款
func (h *ContractExtensionHandler) UpdateClause(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		ClauseName    *string `json:"clause_name"`
		ClauseContent *string `json:"clause_content"`
		ClauseVars    string  `json:"clause_vars"`
		IsMandatory   *bool   `json:"is_mandatory"`
		IsActive      *bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	clauseVars := []byte(req.ClauseVars)

	clause, err := h.clauseSvc.UpdateClause(c.Request.Context(), id, contractextsvc.UpdateClauseInput{
		ClauseName:    req.ClauseName,
		ClauseContent: req.ClauseContent,
		ClauseVars:    clauseVars,
		IsMandatory:   req.IsMandatory,
		IsActive:      req.IsActive,
	})

	if err != nil {
		if errors.Is(err, contractextsvc.ErrClauseNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, clause)
}

// ApproveClause 审批条款
func (h *ContractExtensionHandler) ApproveClause(c *gin.Context) {
	id := paramModelID(c)

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	clause, err := h.clauseSvc.ApproveClause(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		if errors.Is(err, contractextsvc.ErrClauseNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, clause)
}

// Original handlers

// ListOriginals 获取原件列表
func (h *ContractExtensionHandler) ListOriginals(c *gin.Context) {
	contractID := paramModelID(c)
	originals, err := h.originalSvc.ListOriginals(c.Request.Context(), contractID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, originals)
}

// GetOriginal 获取单个原件
func (h *ContractExtensionHandler) GetOriginal(c *gin.Context) {
	id := paramModelID(c)
	original, err := h.originalSvc.GetOriginal(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrOriginalNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, original)
}

// CreateOriginal 创建原件记录
func (h *ContractExtensionHandler) CreateOriginal(c *gin.Context) {
	contractID := paramModelID(c)
	var req struct {
		OriginalFileID  string `json:"original_file_id"`
		ScanQuality     string `json:"scan_quality"`
		IsSigned        bool   `json:"is_signed"`
		SignStatus      string `json:"sign_status"`
		ArchiveLocation string `json:"archive_location"`
		RetentionPeriod int    `json:"retention_period"`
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

	var originalFileID *model.ID
	if req.OriginalFileID != "" {
		fileID := model.ID(req.OriginalFileID)
		originalFileID = &fileID
	}

	createdBy := model.ID(userID)

	original, err := h.originalSvc.CreateOriginal(c.Request.Context(), contractextsvc.CreateOriginalInput{
		ContractID:      contractID,
		OriginalFileID:  originalFileID,
		ScanQuality:     req.ScanQuality,
		IsSigned:        req.IsSigned,
		SignStatus:      req.SignStatus,
		ArchiveLocation: req.ArchiveLocation,
		RetentionPeriod: req.RetentionPeriod,
		CreatedBy:       &createdBy,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, original)
}

// ArchiveOriginal 归档原件
func (h *ContractExtensionHandler) ArchiveOriginal(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		ArchiveLocation string `json:"archive_location" binding:"required"`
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

	original, err := h.originalSvc.ArchiveOriginal(c.Request.Context(), id, model.ID(userID), req.ArchiveLocation)
	if err != nil {
		if errors.Is(err, contractextsvc.ErrOriginalNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, original)
}

// Approval Flow handlers

// CreateFlow 创建审批流程
func (h *ContractExtensionHandler) CreateFlow(c *gin.Context) {
	contractID := paramModelID(c)
	var req struct {
		FlowType   string `json:"flow_type" binding:"required"`
		TotalSteps int    `json:"total_steps" binding:"required"`
		FlowConfig string `json:"flow_config"`
		Steps      string `json:"steps"` // JSON 数组，元素结构同 CreateStepInput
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

	flowConfig := []byte(req.FlowConfig)
	createdBy := model.ID(userID)

	// 解析审批步骤 JSON
	var steps []contractextsvc.CreateStepInput
	if req.Steps != "" {
		if err := json.Unmarshal([]byte(req.Steps), &steps); err != nil {
			response.Error(c, http.StatusBadRequest, 400, "steps 字段不是合法的 JSON 数组")
			return
		}
	}

	flow, err := h.flowSvc.CreateFlow(c.Request.Context(), contractextsvc.CreateFlowInput{
		ContractID: contractID,
		FlowType:   req.FlowType,
		TotalSteps: req.TotalSteps,
		FlowConfig: flowConfig,
		CreatedBy:  &createdBy,
		Steps:      steps,
	})

	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, flow)
}

// ProcessStep 处理审批步骤
func (h *ContractExtensionHandler) ProcessStep(c *gin.Context) {
	flowID := paramModelID(c)
	stepNumber, _ := strconv.Atoi(c.Param("step_number"))

	var req struct {
		Action  string `json:"action" binding:"required"`
		Comment string `json:"comment"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	flow, err := h.flowSvc.ProcessStep(c.Request.Context(), flowID, stepNumber, contractextsvc.ProcessStepInput{
		Action:  req.Action,
		Comment: req.Comment,
	})

	if err != nil {
		if errors.Is(err, contractextsvc.ErrFlowNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.OK(c, flow)
}
