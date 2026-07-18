package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
)

type TemplateHandler struct {
	svc *tmplsvc.Service
}

func NewTemplateHandler(svc *tmplsvc.Service) *TemplateHandler {
	return &TemplateHandler{svc: svc}
}

// getOperatorID 从 JWT 中间件上下文获取当前操作人 ID,无则返回 nil
func getOperatorID(c *gin.Context) *model.ID {
	uid, ok := middleware.GetUserID(c)
	if !ok || uid == "" {
		return nil
	}
	id := model.NewID(uid)
	return &id
}

// List 支持多维过滤: entity_type / category / status / search / tags
func (h *TemplateHandler) List(c *gin.Context) {
	filter := tmplsvc.ListFilter{
		EntityType: c.Query("entity_type"),
		Category:   c.Query("category"),
		Status:     c.Query("status"),
		Search:     c.Query("search"),
		Tags:       c.Query("tags"),
	}
	items, err := h.svc.ListWithFilter(c.Request.Context(), filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *TemplateHandler) Get(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

type upsertTemplateReq struct {
	TemplateCode string                 `json:"template_code" binding:"required"`
	TemplateName string                 `json:"template_name" binding:"required"`
	Description  string                 `json:"description"`
	EntityType   string                 `json:"entity_type" binding:"required"`
	Category     string                 `json:"category"`
	Tags         string                 `json:"tags"`
	TemplateType string                 `json:"template_type" binding:"required"`
	Content      string                 `json:"content" binding:"required"`
	DataMapping  map[string]interface{} `json:"data_mapping"`
	IsDefault    bool                   `json:"is_default"`
	Status       string                 `json:"status"`
}

func (h *TemplateHandler) Create(c *gin.Context) {
	var req upsertTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	t, err := h.svc.Create(c.Request.Context(), tmplsvc.UpsertInput{
		TemplateCode: req.TemplateCode,
		TemplateName: req.TemplateName,
		Description:  req.Description,
		EntityType:   req.EntityType,
		Category:     req.Category,
		Tags:         req.Tags,
		TemplateType: req.TemplateType,
		Content:      req.Content,
		DataMapping:  req.DataMapping,
		IsDefault:    req.IsDefault,
		Status:       req.Status,
		CreatedBy:    getOperatorID(c),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, t)
}

func (h *TemplateHandler) Update(c *gin.Context) {
	id := paramModelID(c)
	var req upsertTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	t, err := h.svc.Update(c.Request.Context(), id, tmplsvc.UpsertInput{
		TemplateCode: req.TemplateCode,
		TemplateName: req.TemplateName,
		Description:  req.Description,
		EntityType:   req.EntityType,
		Category:     req.Category,
		Tags:         req.Tags,
		TemplateType: req.TemplateType,
		Content:      req.Content,
		DataMapping:  req.DataMapping,
		IsDefault:    req.IsDefault,
		Status:       req.Status,
		CreatedBy:    getOperatorID(c),
	})
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

func (h *TemplateHandler) Delete(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// Clone 克隆模板,请求体可指定 new_code,空则自动生成
type cloneReq struct {
	NewCode string `json:"new_code"`
}

func (h *TemplateHandler) Clone(c *gin.Context) {
	id := paramModelID(c)
	var req cloneReq
	_ = c.ShouldBindJSON(&req)
	t, err := h.svc.Clone(c.Request.Context(), id, req.NewCode, getOperatorID(c))
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

// Publish 发布模板为正式版
func (h *TemplateHandler) Publish(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.Publish(c.Request.Context(), id, getOperatorID(c))
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

// Deprecate 弃用模板
func (h *TemplateHandler) Deprecate(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.Deprecate(c.Request.Context(), id, getOperatorID(c))
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

// Archive 归档模板
func (h *TemplateHandler) Archive(c *gin.Context) {
	id := paramModelID(c)
	t, err := h.svc.Archive(c.Request.Context(), id, getOperatorID(c))
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

// ListVersions 列出模板全部历史版本
func (h *TemplateHandler) ListVersions(c *gin.Context) {
	id := paramModelID(c)
	versions, err := h.svc.ListVersions(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, versions)
}

// GetVersion 获取指定版本号快照
func (h *TemplateHandler) GetVersion(c *gin.Context) {
	id := paramModelID(c)
	vStr := c.Param("version")
	vNum, err := strconv.Atoi(vStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "version 必须为整数")
		return
	}
	v, err := h.svc.GetVersion(c.Request.Context(), id, vNum)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, v)
}

// Rollback 回滚到指定版本
func (h *TemplateHandler) Rollback(c *gin.Context) {
	id := paramModelID(c)
	vStr := c.Param("version")
	vNum, err := strconv.Atoi(vStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "version 必须为整数")
		return
	}
	t, err := h.svc.RollbackToVersion(c.Request.Context(), id, vNum, getOperatorID(c))
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, t)
}

type renderTemplateReq struct {
	EntityType string                 `json:"entity_type" binding:"required"`
	Content    string                 `json:"content"`
	Data       map[string]interface{} `json:"data" binding:"required"`
}

func (h *TemplateHandler) Render(c *gin.Context) {
	var req renderTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	var html string
	var err error
	if req.Content != "" {
		html, err = tmplsvc.RenderContent(req.Content, req.Data)
	} else {
		html, err = h.svc.Render(c.Request.Context(), req.EntityType, req.Data)
	}
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, map[string]string{"html": html})
}

// RenderAdvanced 高级渲染：支持 css_override / js_override / html_template 注入
// body: { entity_type, data, css_override, js_override, html_template, theme_color }
func (h *TemplateHandler) RenderAdvanced(c *gin.Context) {
	var req struct {
		EntityType   string                 `json:"entity_type" binding:"required"`
		Data         map[string]interface{} `json:"data" binding:"required"`
		CSSOverride  string                 `json:"css_override"`
		JSOverride   string                 `json:"js_override"`
		HTMLTemplate string                 `json:"html_template"`
		ThemeColor   string                 `json:"theme_color"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	overrides := map[string]interface{}{}
	if req.CSSOverride != "" {
		overrides["css_override"] = req.CSSOverride
	}
	if req.JSOverride != "" {
		overrides["js_override"] = req.JSOverride
	}
	if req.HTMLTemplate != "" {
		overrides["html_template"] = req.HTMLTemplate
	}
	if req.ThemeColor != "" {
		overrides["theme_color"] = req.ThemeColor
	}
	html, err := h.svc.RenderAdvanced(c.Request.Context(), req.EntityType, req.Data, overrides)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, map[string]string{"html": html})
}

func writeTemplateErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, tmplsvc.ErrNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	case errors.Is(err, tmplsvc.ErrVersionMissing):
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	case errors.Is(err, tmplsvc.ErrInvalidStatus):
		response.Error(c, http.StatusConflict, 409, err.Error())
		return
	case errors.Is(err, tmplsvc.ErrPresetLocked):
		response.Error(c, http.StatusForbidden, 403, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
