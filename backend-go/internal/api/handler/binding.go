package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
)

type BindingHandler struct {
	binding *tmplsvc.BindingService
	entity  *tmplsvc.EntityTypeService
	render  *tmplsvc.BindingRender
}

func NewBindingHandler(b *tmplsvc.BindingService, e *tmplsvc.EntityTypeService, r *tmplsvc.BindingRender) *BindingHandler {
	return &BindingHandler{binding: b, entity: e, render: r}
}

// ─── EntityType 端点 ─────────────────────────────

func (h *BindingHandler) ListEntityTypes(c *gin.Context) {
	items, err := h.entity.List(c.Request.Context(), c.Query("category"), c.Query("active") == "true")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *BindingHandler) GetEntityType(c *gin.Context) {
	key := c.Param("key")
	et, err := h.entity.Get(c.Request.Context(), key)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, et)
}

func (h *BindingHandler) CreateEntityType(c *gin.Context) {
	var req tmplsvc.EntityTypeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	et, err := h.entity.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, et)
}

func (h *BindingHandler) UpdateEntityType(c *gin.Context) {
	key := c.Param("key")
	var req tmplsvc.EntityTypeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	et, err := h.entity.Update(c.Request.Context(), key, req)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, et)
}

func (h *BindingHandler) DeleteEntityType(c *gin.Context) {
	key := c.Param("key")
	if err := h.entity.Delete(c.Request.Context(), key); err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// ─── TemplateBinding 端点 ─────────────────────────────

func (h *BindingHandler) ListBindings(c *gin.Context) {
	items, err := h.binding.ListBindings(c.Request.Context(), c.Query("entity_type"), c.Query("active") == "true")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *BindingHandler) GetBinding(c *gin.Context) {
	id := paramModelID(c)
	b, err := h.binding.GetBinding(c.Request.Context(), id)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, b)
}

func (h *BindingHandler) CreateBinding(c *gin.Context) {
	var req tmplsvc.BindingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	var op *model.ID
	if uid != "" {
		oid := model.NewID(uid)
		op = &oid
	}
	b, err := h.binding.CreateBinding(c.Request.Context(), req, op)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, b)
}

func (h *BindingHandler) UpdateBinding(c *gin.Context) {
	id := paramModelID(c)
	var req tmplsvc.BindingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	b, err := h.binding.UpdateBinding(c.Request.Context(), id, req)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, b)
}

func (h *BindingHandler) DeleteBinding(c *gin.Context) {
	id := paramModelID(c)
	if err := h.binding.DeleteBinding(c.Request.Context(), id); err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// ResolveBinding 解析: 输入 entity_type + context, 返回命中 binding
func (h *BindingHandler) ResolveBinding(c *gin.Context) {
	var req struct {
		EntityType string                 `json:"entity_type" binding:"required"`
		Context    map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	res, err := h.binding.ResolveBinding(c.Request.Context(), req.EntityType, req.Context)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, res)
}

// PreviewByBinding 走 binding 旁路预览业务对象报告
func (h *BindingHandler) PreviewByBinding(c *gin.Context) {
	var req struct {
		EntityType string                 `json:"entity_type" binding:"required"`
		EntityID   string                 `json:"entity_id" binding:"required"`
		Context    map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	res, err := h.render.PreviewByBinding(c.Request.Context(), req.EntityType, req.EntityID, req.Context)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	// 直接返回 HTML 文本(text/html)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(res.HTML))
}

// GenerateByBinding 走 binding 旁路生成业务对象报告
func (h *BindingHandler) GenerateByBinding(c *gin.Context) {
	var req struct {
		EntityType string                 `json:"entity_type" binding:"required"`
		EntityID   string                 `json:"entity_id" binding:"required"`
		Context    map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	uid, _ := middleware.GetUserID(c)
	var op *model.ID
	if uid != "" {
		oid := model.NewID(uid)
		op = &oid
	}
	res, err := h.render.GenerateByBinding(c.Request.Context(), req.EntityType, req.EntityID, req.Context, op)
	if err != nil {
		writeTemplateErr(c, err)
		return
	}
	response.OK(c, res)
}

// ListReports 列出业务对象报告历史
func (h *BindingHandler) ListReports(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityID := c.Query("entity_id")
	if entityType == "" || entityID == "" {
		response.Error(c, http.StatusBadRequest, 400, "entity_type 与 entity_id 必填")
		return
	}
	limit := 0
	if l := c.Query("limit"); l != "" {
		_, _ = parseInt(l, &limit)
	}
	items, err := h.render.ListReports(c.Request.Context(), entityType, entityID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func parseInt(s string, out *int) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, nil
		}
		n = n*10 + int(c-'0')
	}
	*out = n
	return n, nil
}
