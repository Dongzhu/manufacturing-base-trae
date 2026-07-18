package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
)

type SampleHandler struct {
	svc *tmplsvc.SampleService
}

func NewSampleHandler(svc *tmplsvc.SampleService) *SampleHandler {
	return &SampleHandler{svc: svc}
}

func (h *SampleHandler) List(c *gin.Context) {
	f := tmplsvc.SampleListFilter{
		TemplateID: c.Query("template_id"),
		BindingID:  c.Query("binding_id"),
		Status:     c.Query("status"),
		Source:     c.Query("source"),
		Search:     c.Query("search"),
		Page:       atoi(c.Query("page"), 1),
		PageSize:   atoi(c.Query("page_size"), 20),
	}
	rows, total, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"items": rows, "total": total, "page": f.Page, "page_size": f.PageSize})
}

func (h *SampleHandler) Get(c *gin.Context) {
	row, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) Create(c *gin.Context) {
	var in tmplsvc.SampleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.Create(c.Request.Context(), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) Update(c *gin.Context) {
	var in tmplsvc.SampleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.Update(c.Request.Context(), c.Param("id"), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) MicroAdjust(c *gin.Context) {
	var in tmplsvc.MicroAdjustInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.MicroAdjust(c.Request.Context(), c.Param("id"), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) Delete(c *gin.Context) {
	op, _ := middleware.GetUserID(c)
	if err := h.svc.Delete(c.Request.Context(), c.Param("id"), op); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *SampleHandler) Clone(c *gin.Context) {
	var body struct {
		NewCode string `json:"new_code" binding:"required"`
		NewName string `json:"new_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.Clone(c.Request.Context(), c.Param("id"), body.NewCode, body.NewName, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) Publish(c *gin.Context) {
	op, _ := middleware.GetUserID(c)
	if err := h.svc.Publish(c.Request.Context(), c.Param("id"), op); err != nil {
		response.Error(c, http.StatusConflict, 409, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *SampleHandler) Archive(c *gin.Context) {
	op, _ := middleware.GetUserID(c)
	if err := h.svc.Archive(c.Request.Context(), c.Param("id"), op); err != nil {
		response.Error(c, http.StatusConflict, 409, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// 字段管理
func (h *SampleHandler) ListFields(c *gin.Context) {
	rows, err := h.svc.ListFieldsBySample(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, rows)
}

func (h *SampleHandler) AddField(c *gin.Context) {
	var in tmplsvc.AddFieldInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.AddField(c.Request.Context(), c.Param("id"), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) UpdateField(c *gin.Context) {
	var in tmplsvc.AddFieldInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.UpdateField(c.Request.Context(), c.Param("field_id"), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) DeleteField(c *gin.Context) {
	if err := h.svc.DeleteField(c.Request.Context(), c.Param("field_id")); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// 数据源
func (h *SampleHandler) ListDataSources(c *gin.Context) {
	var enabled *bool
	if v := c.Query("enabled"); v != "" {
		b := v == "true"
		enabled = &b
	}
	rows, err := h.svc.ListDataSources(c.Request.Context(), c.Query("source_type"), enabled)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, rows)
}

func (h *SampleHandler) CreateDataSource(c *gin.Context) {
	var in tmplsvc.DataSourceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.CreateDataSource(c.Request.Context(), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) UpdateDataSource(c *gin.Context) {
	var in tmplsvc.DataSourceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.UpdateDataSource(c.Request.Context(), c.Param("id"), in, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) DeleteDataSource(c *gin.Context) {
	if err := h.svc.DeleteDataSource(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, http.StatusConflict, 409, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *SampleHandler) PreviewDataSource(c *gin.Context) {
	var body map[string]any
	_ = c.ShouldBindJSON(&body)
	v, err := h.svc.PreviewDataSource(c.Request.Context(), c.Param("id"), body)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, v)
}

// 绑定
func (h *SampleHandler) ListBindings(c *gin.Context) {
	rows, err := h.svc.ListBindingsBySample(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, rows)
}

func (h *SampleHandler) ResolveBindings(c *gin.Context) {
	var body map[string]any
	_ = c.ShouldBindJSON(&body)
	v, err := h.svc.ResolveBindings(c.Request.Context(), c.Param("id"), body)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, v)
}

func (h *SampleHandler) Preview(c *gin.Context) {
	var body map[string]any
	_ = c.ShouldBindJSON(&body)
	html, err := h.svc.Preview(c.Request.Context(), c.Param("id"), body)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// 历史
func (h *SampleHandler) ListRevisions(c *gin.Context) {
	rows, err := h.svc.ListRevisions(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, rows)
}

func (h *SampleHandler) GetRevision(c *gin.Context) {
	rev, err := strconv.Atoi(c.Param("revision"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "invalid revision")
		return
	}
	row, err := h.svc.GetRevision(c.Request.Context(), c.Param("id"), rev)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, row)
}

func (h *SampleHandler) Rollback(c *gin.Context) {
	rev, err := strconv.Atoi(c.Param("revision"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "invalid revision")
		return
	}
	op, _ := middleware.GetUserID(c)
	row, err := h.svc.Rollback(c.Request.Context(), c.Param("id"), rev, op)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, row)
}

func atoi(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}
