package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	qualsvc "github.com/manufacturing-base/backend-go/internal/service/quality"
	reportsvc "github.com/manufacturing-base/backend-go/internal/service/report"
)

// report 包中的 BuildReportBytes / ExtensionByFormat / MIMEByFormat 等顶级函数
// 由 reportsvc 别名的包导出，这里直接在 handler 内调用该包的顶级函数。
var _ = reportsvc.BuildReportBytes

type QualityHandler struct {
	svc    *qualsvc.Service
	report *reportsvc.Service
}

func NewQualityHandler(svc *qualsvc.Service, report *reportsvc.Service) *QualityHandler {
	return &QualityHandler{svc: svc, report: report}
}

func (h *QualityHandler) ListTemplates(c *gin.Context) {
	f := qualsvc.TemplateFilter{
		Type:     c.Query("type"),
		Category: c.Query("category"),
		Search:   c.Query("search"),
	}
	if v := c.Query("is_preset"); v != "" {
		b := v == "true" || v == "1"
		f.IsPreset = &b
	}
	if v := c.Query("is_active"); v != "" {
		b := v == "true" || v == "1"
		f.IsActive = &b
	}
	templates, err := h.svc.ListTemplatesWithFilter(c.Request.Context(), f)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, templates)
}

func (h *QualityHandler) GetTemplate(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.GetTemplate(c.Request.Context(), id)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, t)
}

func (h *QualityHandler) ListInspections(c *gin.Context) {
	q := pageFromCtx(c)
	q.Type = c.Query("inspection_type")
	q.Status = c.Query("result")
	q.ProjectID = c.Query("project_id")
	q.BatchID = c.Query("batch_id")
	q.CorrelationID = c.Query("correlation_id")
	result, err := h.svc.ListInspections(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *QualityHandler) GetInspection(c *gin.Context) {
	id := paramModelID(c)
	scope := query.ScopeFromQuery(c.Query("project_id"), c.Query("batch_id"), c.Query("correlation_id"))
	insp, err := h.svc.GetInspection(c.Request.Context(), id, scope)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, insp)
}

func (h *QualityHandler) DeleteInspection(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteInspection(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

type createInspectionReq struct {
	TemplateID     *model.ID             `json:"template_id"`
	InspectionType string                `json:"inspection_type" binding:"required"`
	SourceType     string                `json:"source_type"`
	SourceID       model.ID              `json:"source_id"`
	CorrelationID  *model.ID             `json:"correlation_id"`
	ProjectID      *model.ID             `json:"project_id"`
	BatchID        *model.ID             `json:"batch_id"`
	Measurements   map[string]interface{} `json:"measurements"`
	Remark         string                `json:"remark"`
}

func (h *QualityHandler) CreateInspection(c *gin.Context) {
	var req createInspectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	insp, err := h.svc.CreateInspection(c.Request.Context(), qualsvc.CreateInspectionInput{
		TemplateID:     req.TemplateID,
		InspectionType: req.InspectionType,
		SourceType:     req.SourceType,
		SourceID:       req.SourceID,
		CorrelationID:  req.CorrelationID,
		ProjectID:      req.ProjectID,
		BatchID:        req.BatchID,
		Measurements:   req.Measurements,
		Remark:         req.Remark,
		InspectorID:    model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, insp)
}

type submitInspectionReq struct {
	Measurements map[string]interface{} `json:"measurements" binding:"required"`
	Remark       string                 `json:"remark"`
}

func (h *QualityHandler) SubmitInspection(c *gin.Context) {
	id := paramModelID(c)
	var req submitInspectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	insp, err := h.svc.SubmitInspection(c.Request.Context(), id, req.Measurements, req.Remark, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, insp)
}

func (h *QualityHandler) GenerateReport(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.report.GenerateQualityReport(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *QualityHandler) PreviewReport(c *gin.Context) {
	id := paramModelID(c)
	html, err := h.report.PreviewQualityReport(c.Request.Context(), id)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// RenderReportDownload 高级渲染下载端点：POST /quality/reports/:id/render?format=pdf|docx|xlsx|html
// Body（JSON）可选字段：css_override / js_override / layout_override
// 响应：直接以对应 MIME 返回文件字节
func (h *QualityHandler) RenderReportDownload(c *gin.Context) {
	id := paramModelID(c)
	format := c.Query("format")
	if format == "" {
		format = "html"
	}
	switch strings.ToLower(format) {
	case "pdf", "docx", "xlsx", "html":
	default:
		response.Error(c, http.StatusBadRequest, 400, "不支持的 format 参数")
		return
	}
	var body struct {
		CSSOverride    string                 `json:"css_override"`
		JSOverride     string                 `json:"js_override"`
		LayoutOverride map[string]interface{} `json:"layout_override"`
	}
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		_ = c.ShouldBindJSON(&body)
	}
	overrides := map[string]interface{}{}
	if body.CSSOverride != "" {
		overrides["css_override"] = body.CSSOverride
	}
	if body.JSOverride != "" {
		overrides["js_override"] = body.JSOverride
	}
	if body.LayoutOverride != nil && len(body.LayoutOverride) > 0 {
		overrides["layout_override"] = body.LayoutOverride
	}
	data, mimeType, err := h.report.BuildInspectionFile(c.Request.Context(), id, format, overrides)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	fileName := fmt.Sprintf("quality-report-%s.%s", id, reportsvc.ExtensionByFormat(format))
	if mimeType == "application/pdf" {
		c.Header("Content-Disposition", contentDisposition("inline", fileName))
	} else if mimeType != "text/html; charset=utf-8" {
		c.Header("Content-Disposition", contentDisposition("attachment", fileName))
	}
	c.Data(http.StatusOK, mimeType, data)
}

type batchReportReq struct {
	IDs []model.ID `json:"ids" binding:"required,min=1"`
}

func (h *QualityHandler) BatchGenerateReports(c *gin.Context) {
	var req batchReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请提供检验单 ID 列表")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.report.BatchGenerateQualityReports(c.Request.Context(), req.IDs, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *QualityHandler) BatchExportReports(c *gin.Context) {
	var req batchReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请提供检验单 ID 列表")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	data, fileName, err := h.report.BatchExportQualityReportsZip(c.Request.Context(), req.IDs, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	c.Header("Content-Disposition", contentDisposition("attachment", fileName))
	c.Data(http.StatusOK, "application/zip", data)
}

type upsertQualityTemplateReq struct {
	TemplateCode     string                 `json:"template_code" binding:"required"`
	TemplateName     string                 `json:"template_name" binding:"required"`
	TemplateType     string                 `json:"template_type" binding:"required"`
	Description      string                 `json:"description"`
	Category         string                 `json:"category"`
	SchemaDefinition map[string]interface{} `json:"schema_definition" binding:"required"`
	LayoutConfig     map[string]interface{} `json:"layout_config"`
	HTMLTemplate     string                 `json:"html_template"`
	IsDefault        bool                   `json:"is_default"`
	Tags             string                 `json:"tags"`
}

func (h *QualityHandler) CreateTemplate(c *gin.Context) {
	var req upsertQualityTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	t, err := h.svc.CreateTemplate(c.Request.Context(), qualsvc.UpsertTemplateInput{
		TemplateCode:     req.TemplateCode,
		TemplateName:     req.TemplateName,
		TemplateType:     req.TemplateType,
		Description:      req.Description,
		Category:         req.Category,
		SchemaDefinition: req.SchemaDefinition,
		LayoutConfig:     req.LayoutConfig,
		HTMLTemplate:     req.HTMLTemplate,
		IsDefault:        req.IsDefault,
		Tags:             req.Tags,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, t)
}

func (h *QualityHandler) UpdateTemplate(c *gin.Context) {
	id := paramModelID(c)
	var req upsertQualityTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	t, err := h.svc.UpdateTemplate(c.Request.Context(), id, qualsvc.UpsertTemplateInput{
		TemplateCode:     req.TemplateCode,
		TemplateName:     req.TemplateName,
		TemplateType:     req.TemplateType,
		Description:      req.Description,
		Category:         req.Category,
		SchemaDefinition: req.SchemaDefinition,
		LayoutConfig:     req.LayoutConfig,
		HTMLTemplate:     req.HTMLTemplate,
		IsDefault:        req.IsDefault,
		Tags:             req.Tags,
	})
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, t)
}

// CloneTemplate 克隆模板
func (h *QualityHandler) CloneTemplate(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Name string `json:"name"`
	}
	_ = c.ShouldBindJSON(&body)
	t, err := h.svc.CloneTemplate(c.Request.Context(), id, body.Name)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, t)
}

// ToggleTemplateActive 切换模板启用/停用
func (h *QualityHandler) ToggleTemplateActive(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.ToggleTemplateActive(c.Request.Context(), id)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, t)
}

// BatchUpdateTemplateActive 批量启停质检模板
// body: { ids: [...], is_active: true|false }
func (h *QualityHandler) BatchUpdateTemplateActive(c *gin.Context) {
	var req struct {
		IDs      []string `json:"ids" binding:"required"`
		IsActive bool     `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	ids := make([]model.ID, 0, len(req.IDs))
	for _, s := range req.IDs {
		if s == "" {
			continue
		}
		ids = append(ids, model.NewID(s))
	}
	n, err := h.svc.BatchUpdateTemplateActive(c.Request.Context(), ids, req.IsActive)
	if err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, map[string]interface{}{"updated": n, "is_active": req.IsActive})
}

func (h *QualityHandler) DeleteTemplate(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteTemplate(c.Request.Context(), id); err != nil {
		writeQualErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *QualityHandler) UpdateInspection(c *gin.Context) {
	id := paramModelID(c)
	var req struct {
		Measurements map[string]interface{} `json:"measurements"`
		Remark       string                 `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	insp, err := h.svc.UpdateInspection(c.Request.Context(), id, qualsvc.UpdateInspectionInput{
		Measurements: req.Measurements, Remark: req.Remark,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, insp)
}

func (h *QualityHandler) ReviseInspection(c *gin.Context) {
	id := paramModelID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	insp, err := h.svc.ReviseInspection(c.Request.Context(), id, body.Reason)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, insp)
}

func writeQualErr(c *gin.Context, err error) {
	if errors.Is(err, qualsvc.ErrNotFound) {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
