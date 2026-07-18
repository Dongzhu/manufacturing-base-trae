package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	"gorm.io/gorm"
)

// =====================
// 批量操作 Handler
// =====================

// BatchCreateBOMItems 批量创建BOM物料项
func (h *ProductionHandler) BatchCreateBOMItems(c *gin.Context) {
	bomID := paramModelID(c)
	// 路由为 /items/batch-create 不带 :id，优先从 URL 读取；
	// 若缺失（兼容老调用），从请求体第一项的 bom_id 字段兜底
	var items []model.BOMItem
	if err := c.ShouldBindJSON(&items); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	if len(items) == 0 {
		response.Error(c, http.StatusBadRequest, 400, "物料项列表不能为空")
		return
	}
	if len(items) > 2000 {
		response.Error(c, http.StatusBadRequest, 400, "单次最多批量创建2000条")
		return
	}
	if bomID == "" {
		bomID = items[0].BOMID
	}
	// 兜底：每条记录的 bom_id 都对齐到 URL/首项的 bom_id
	for i := range items {
		if items[i].BOMID == "" {
			items[i].BOMID = bomID
		}
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	result, err := h.svc.BatchCreateBOMItems(c.Request.Context(), bomID, items, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// BatchUpdateBOMItems 批量更新
func (h *ProductionHandler) BatchUpdateBOMItems(c *gin.Context) {
	var items []model.BOMItem
	if err := c.ShouldBindJSON(&items); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	result, err := h.svc.BatchUpdateBOMItems(c.Request.Context(), items, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// BatchDeleteBOMItems 批量删除
func (h *ProductionHandler) BatchDeleteBOMItems(c *gin.Context) {
	var req struct {
		ItemIDs []string `json:"item_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	result, err := h.svc.BatchDeleteBOMItems(c.Request.Context(), req.ItemIDs, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// =====================
// BOM 校验 Handler
// =====================

// ValidateBOM 综合校验
func (h *ProductionHandler) ValidateBOM(c *gin.Context) {
	bomID := paramModelID(c)
	issues, err := h.svc.ValidateBOM(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	hasError := false
	for _, i := range issues {
		if i.Severity == "error" {
			hasError = true
			break
		}
	}
	response.OK(c, gin.H{
		"bom_id":    bomID,
		"issues":    issues,
		"has_error": hasError,
		"summary": map[string]int{
			"error":   countSeverity(issues, "error"),
			"warning": countSeverity(issues, "warning"),
			"info":    countSeverity(issues, "info"),
		},
	})
}

// CrossLevelConsistency 跨层级一致性校验
func (h *ProductionHandler) CrossLevelConsistency(c *gin.Context) {
	bomID := paramModelID(c)
	issues, err := h.svc.CrossLevelConsistency(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	summary := map[string]int{"total": len(issues), "ok": 0, "warning": 0, "error": 0}
	for _, i := range issues {
		switch i.Severity {
		case "error": summary["error"]++
		case "warning": summary["warning"]++
		default: summary["ok"]++
		}
	}
	response.OK(c, gin.H{
		"bom_id":  bomID,
		"items":   issues,
		"summary": summary,
	})
}

func countSeverity(issues []prodsvc.ValidationIssue, sev string) int {
	n := 0
	for _, i := range issues {
		if i.Severity == sev {
			n++
		}
	}
	return n
}

// =====================
// 三级同步引擎 Handler
// =====================

// CreateSyncRule 创建同步规则
func (h *ProductionHandler) CreateSyncRule(c *gin.Context) {
	var input model.BOMSyncRule
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if input.ID == "" {
		input.ID = model.NewUUID()
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	input.CreatedBy = (*model.ID)(&userID)
	if err := h.svc.GetDB().Create(&input).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, input)
}

// ListSyncRules 列出同步规则
func (h *ProductionHandler) ListSyncRules(c *gin.Context) {
	bomID := c.Query("bom_id")
	var rules []model.BOMSyncRule
	q := h.svc.GetDB().Model(&model.BOMSyncRule{})
	if bomID != "" {
		q = q.Where("source_bom_id = ? OR target_bom_id = ?", bomID, bomID)
	}
	if err := q.Order("created_at DESC").Find(&rules).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, rules)
}

// ExecuteSyncRule 执行同步
func (h *ProductionHandler) ExecuteSyncRule(c *gin.Context) {
	ruleID := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	engine := prodsvc.NewBOMSyncEngine(h.svc.GetDB(), nil)
	result, err := engine.SyncBOMWithRetry(c.Request.Context(), ruleID, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// ListChangeNotifications 列出变更通知
func (h *ProductionHandler) ListChangeNotifications(c *gin.Context) {
	bomID := c.Query("bom_id")
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	q := h.svc.GetDB().Model(&model.BOMChangeNotification{})
	if bomID != "" {
		q = q.Where("bom_id = ?", bomID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var items []model.BOMChangeNotification
	if err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"list": items, "total": total, "page": page, "page_size": pageSize})
}

// AckNotification 确认通知
func (h *ProductionHandler) AckNotification(c *gin.Context) {
	notifID := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	now := gorm.Expr("NOW()")
	if err := h.svc.GetDB().Model(&model.BOMChangeNotification{}).
		Where("id = ?", notifID).
		Updates(map[string]interface{}{
			"status":          "acknowledged",
			"acknowledged_by": userID,
			"acknowledged_at": now,
		}).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"id": notifID, "status": "acknowledged"})
}

// =====================
// 组态配置 Handler
// =====================

// ListConfigTemplates 列出组态模板
func (h *ProductionHandler) ListConfigTemplates(c *gin.Context) {
	scope := c.Query("scope")
	industry := c.Query("industry_type")
	q := h.svc.GetDB().Model(&model.BOMConfigTemplate{}).Where("is_active = ?", true)
	if scope != "" {
		q = q.Where("scope = ?", scope)
	}
	if industry != "" {
		q = q.Where("industry_type = ?", industry)
	}
	var items []model.BOMConfigTemplate
	if err := q.Order("usage_count DESC, created_at DESC").Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

// GetConfigTemplate 获取模板详情（含规则）
func (h *ProductionHandler) GetConfigTemplate(c *gin.Context) {
	id := paramModelID(c)
	var tpl model.BOMConfigTemplate
	if err := h.svc.GetDB().First(&tpl, "id = ?", id).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "模板不存在")
		return
	}
	var rules []model.BOMConfigRule
	if err := h.svc.GetDB().Where("template_id = ?", id).Order("priority DESC, created_at ASC").Find(&rules).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"template": tpl, "rules": rules})
}

// CreateConfigTemplate 创建模板
func (h *ProductionHandler) CreateConfigTemplate(c *gin.Context) {
	var input model.BOMConfigTemplate
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if input.ID == "" {
		input.ID = model.NewUUID()
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	input.CreatedBy = (*model.ID)(&userID)
	if err := h.svc.GetDB().Create(&input).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, input)
}

// PreviewConfigTemplate 预览模板应用到 BOM 的效果
func (h *ProductionHandler) PreviewConfigTemplate(c *gin.Context) {
	var req struct {
		TemplateID string                  `json:"template_id" binding:"required"`
		BaseBOMID  string                  `json:"base_bom_id" binding:"required"`
		Params     map[string]interface{} `json:"params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	var tpl model.BOMConfigTemplate
	if err := h.svc.GetDB().First(&tpl, "id = ?", req.TemplateID).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "模板不存在")
		return
	}
	var rules []model.BOMConfigRule
	h.svc.GetDB().Where("template_id = ? AND is_active = ?", req.TemplateID, true).Find(&rules)

	// 加载基础BOM的物料
	var items []model.BOMItem
	h.svc.GetDB().Where("bom_id = ?", req.BaseBOMID).Find(&items)

	// 应用公式（仅做基础 quantity 调整）
	for i := range items {
		for _, rule := range rules {
			if rule.RuleType == "formula" && rule.TargetField == "quantity" {
				items[i].Quantity = applyFormula(rule.Formula, items[i].Quantity, req.Params)
			}
		}
	}
	preview := gin.H{
		"template":   tpl,
		"rule_count": len(rules),
		"items":      items,
		"params":     req.Params,
	}
	response.OK(c, preview)
}

// applyFormula 简单的公式求值器（支持 * 系数 + 偏移）
func applyFormula(formula string, base float64, params map[string]interface{}) float64 {
	// 公式形如 "base_qty * 1.2" 或 "base_qty * 1.2 + 0.5"
	if formula == "" {
		return base
	}
	result := base
	// 简化解析：匹配 *<number> 和 +<number>
	mult := 1.0
	offset := 0.0
	var m, n float64
	_, err := fmt.Sscanf(formula, "base_qty * %f + %f", &m, &n)
	if err == nil {
		mult = m
		offset = n
	} else {
		_, err = fmt.Sscanf(formula, "base_qty * %f", &m)
		if err == nil {
			mult = m
		}
	}
	result = result*mult + offset
	return result
}

// =====================
// BOM 优化建议
// =====================

// SuggestBOMOptimizations 优化建议（v3.1 增强版）
// 返回结构与 prodsvc.OptimizationSuggestion 一致
func (h *ProductionHandler) SuggestBOMOptimizations(c *gin.Context) {
	bomID := paramModelID(c)
	suggestions, err := h.svc.OptimizeBOM(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"bom_id":      bomID,
		"suggestions": suggestions,
		"total":       len(suggestions),
	})
}

// ApplyConfigTemplate 应用组态模板到指定 BOM
// POST /api/v1/bom-scope/config-templates/:id/apply
// body: {"base_bom_id":"...","params":{...},"remark":"..."}
func (h *ProductionHandler) ApplyConfigTemplate(c *gin.Context) {
	tplID := paramModelID(c)
	var req struct {
		BaseBOMID string                 `json:"base_bom_id" binding:"required"`
		Params    map[string]interface{} `json:"params"`
		Remark    string                 `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	result, err := h.svc.ApplyConfigTemplate(c.Request.Context(), model.ID(tplID), model.ID(req.BaseBOMID), req.Params, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}

// ListItemSubstitutes 列出物料项的替代件
func (h *ProductionHandler) ListItemSubstitutes(c *gin.Context) {
	itemID := paramModelID(c)
	subs, err := h.svc.ListItemSubstitutes(c.Request.Context(), itemID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, subs)
}

// AddItemSubstitute 添加替代件
func (h *ProductionHandler) AddItemSubstitute(c *gin.Context) {
	itemID := paramModelID(c)
	var input struct {
		MaterialID string  `json:"material_id" binding:"required"`
		Priority   int     `json:"priority"`
		Ratio      float64 `json:"ratio"`
		Remark     string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	sub, err := h.svc.AddItemSubstitute(c.Request.Context(), itemID, model.ID(input.MaterialID), input.Priority, input.Ratio, input.Remark)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, sub)
}

// RemoveItemSubstitute 删除替代件
func (h *ProductionHandler) RemoveItemSubstitute(c *gin.Context) {
	subID := paramModelID(c)
	if err := h.svc.RemoveItemSubstitute(c.Request.Context(), subID); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// SuggestSubstitutes 推荐替代件
func (h *ProductionHandler) SuggestSubstitutes(c *gin.Context) {
	materialID := paramModelID(c)
	qtyStr := c.Query("qty")
	requiredQty := 0.0
	if qtyStr != "" {
		fmt.Sscanf(qtyStr, "%f", &requiredQty)
	}
	suggestions, err := h.svc.CachedSubstituteSuggestions(c.Request.Context(), materialID, requiredQty)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, suggestions)
}

// ListBOMRelations 列出 BOM 的所有关系（继承/组装/覆盖）
func (h *ProductionHandler) ListBOMRelations(c *gin.Context) {
	bomID := paramModelID(c)
	relations, err := h.svc.CachedBOMRelations(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, relations)
}

// ListBOMItemsKeyset 基于游标分页查询 BOM 物料（v3.1 性能优化）
// GET /api/v1/bom-scope/items-keyset?bom_id=...&cursor_created_at=...&cursor_id=...&limit=200
func (h *ProductionHandler) ListBOMItemsKeyset(c *gin.Context) {
	bomID := paramModelID(c)
	var cursor *prodsvc.BOMItemCursor
	if cAt := c.Query("cursor_created_at"); cAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, cAt)
		if err == nil {
			cursor = &prodsvc.BOMItemCursor{
				CreatedAt: parsed,
				ID:        c.Query("cursor_id"),
			}
		}
	}
	limit := 200
	if s := c.Query("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}
	result, err := h.svc.ListBOMItemsKeyset(c.Request.Context(), bomID, cursor, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}
