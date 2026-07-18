package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	searchsvc "github.com/manufacturing-base/backend-go/internal/service/search"
)

// SearchHandler 全局聚合搜索 handler
type SearchHandler struct {
	svc *searchsvc.Service
}

func NewSearchHandler(svc *searchsvc.Service) *SearchHandler {
	return &SearchHandler{svc: svc}
}

// parseSearchQuery 从请求中解析全局搜索参数
//
//	query / q / keyword 任一存在即可
//	exact=1 / exact=true / match=exact 启用精确匹配
//	types 形如 "project,contract,form"，亦兼容中文/复数别名（见 service/search 包）
//	field 限定搜索字段（如 contract_no、field_doc_no）
//	limit 每个实体类型的最多条数（默认 5）
func parseSearchQuery(c *gin.Context) searchsvc.Query {
	keyword := c.Query("query")
	if keyword == "" {
		keyword = c.Query("q")
	}
	if keyword == "" {
		keyword = c.Query("keyword")
	}
	exact := c.Query("exact") == "1" || c.Query("exact") == "true" || c.Query("match") == "exact"
	limit := 0
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	var types []string
	if raw := c.Query("types"); raw != "" {
		for _, t := range strings.Split(raw, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				types = append(types, t)
			}
		}
	}
	if t := c.Query("type"); t != "" {
		types = append(types, t)
	}
	return searchsvc.Query{
		Keyword: keyword,
		Exact:   exact,
		Types:   types,
		Field:   c.Query("field"),
		Limit:   limit,
	}
}

// Global GET /api/v1/search/global
// 返回 { groups: { project: [...], contract: [...], ... }, items: [...扁平合并...] }
func (h *SearchHandler) Global(c *gin.Context) {
	q := parseSearchQuery(c)
	groups, err := h.svc.Search(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	flat, _ := h.svc.SearchFlat(c.Request.Context(), q)
	response.OK(c, gin.H{
		"keyword": q.Keyword,
		"exact":   q.Exact,
		"groups":  groups,
		"items":   flat,
		"total":   len(flat),
	})
}

// Quick GET /api/v1/search/quick - 仅返回扁平列表（顶栏快搜使用）
func (h *SearchHandler) Quick(c *gin.Context) {
	q := parseSearchQuery(c)
	if q.Limit == 0 {
		q.Limit = 8
	}
	flat, err := h.svc.SearchFlat(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items": flat,
		"total": len(flat),
	})
}
