package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	"gorm.io/gorm"
)

// CreateProjectBOM 创建项目级BOM
func (h *ProductionHandler) CreateProjectBOM(c *gin.Context) {
	projectID := paramModelIDNamed(c, "projectId")
	var input struct {
		BomNo   string `json:"bom_no" binding:"required"`
		Version string `json:"version" binding:"required"`
		Remark  string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	bom, err := h.svc.CreateProjectBOM(c.Request.Context(), prodsvc.CreateProjectBOMInput{
		ProjectID: projectID,
		BomNo:     input.BomNo,
		Version:   input.Version,
		Remark:    input.Remark,
		UserID:    model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// CreateBatchBOM 创建批次级BOM
func (h *ProductionHandler) CreateBatchBOM(c *gin.Context) {
	batchID := paramModelIDNamed(c, "batchId")
	var input struct {
		ParentBOMID string `json:"parent_bom_id" binding:"required"`
		BomNo       string `json:"bom_no" binding:"required"`
		Version     string `json:"version" binding:"required"`
		Remark      string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	bom, err := h.svc.CreateBatchBOM(c.Request.Context(), prodsvc.CreateBatchBOMInput{
		BatchID:     batchID,
		ParentBOMID: model.ID(input.ParentBOMID),
		BomNo:       input.BomNo,
		Version:     input.Version,
		Remark:      input.Remark,
		UserID:      model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// CreateProductBOM 创建产品级BOM
func (h *ProductionHandler) CreateProductBOM(c *gin.Context) {
	productID := paramModelIDNamed(c, "productId")
	var input struct {
		ParentBOMID *string `json:"parent_bom_id"`
		BomNo       string  `json:"bom_no" binding:"required"`
		Version     string  `json:"version" binding:"required"`
		Remark      string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	var parentBOMID *model.ID
	if input.ParentBOMID != nil {
		id := model.ID(*input.ParentBOMID)
		parentBOMID = &id
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	bom, err := h.svc.CreateProductBOM(c.Request.Context(), prodsvc.CreateProductBOMInput{
		ProductID:   productID,
		ParentBOMID: parentBOMID,
		BomNo:       input.BomNo,
		Version:     input.Version,
		Remark:      input.Remark,
		UserID:      model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// ListProjectBOMs 列出项目级BOM
func (h *ProductionHandler) ListProjectBOMs(c *gin.Context) {
	projectID := paramModelIDNamed(c, "projectId")
	scope := query.ScopeFromQuery(
		c.Query("project_id"),
		c.Query("batch_id"),
		c.Query("correlation_id"),
	)
	page, pageSize := parsePagination(c)
	result, err := h.svc.ListProjectBOMsPaged(c.Request.Context(), projectID, scope, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// ListBatchBOMs 列出批次级BOM
func (h *ProductionHandler) ListBatchBOMs(c *gin.Context) {
	batchID := paramModelIDNamed(c, "batchId")
	scope := query.ScopeFromQuery(
		c.Query("project_id"),
		c.Query("batch_id"),
		c.Query("correlation_id"),
	)
	page, pageSize := parsePagination(c)
	result, err := h.svc.ListBatchBOMsPaged(c.Request.Context(), batchID, scope, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// ListProductBOMs 列出产品级BOM
func (h *ProductionHandler) ListProductBOMs(c *gin.Context) {
	productID := paramModelIDNamed(c, "productId")
	scope := query.ScopeFromQuery(
		c.Query("project_id"),
		c.Query("batch_id"),
		c.Query("correlation_id"),
	)
	page, pageSize := parsePagination(c)
	result, err := h.svc.ListProductBOMsPaged(c.Request.Context(), productID, scope, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

// CreateBOMInheritance 创建BOM继承关系
func (h *ProductionHandler) CreateBOMInheritance(c *gin.Context) {
	var input struct {
		ParentBOMID     string `json:"parent_bom_id" binding:"required"`
		ChildBOMID      string `json:"child_bom_id" binding:"required"`
		InheritanceType string `json:"inheritance_type"`
		OverrideRules   []byte `json:"override_rules"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	inheritance, err := h.svc.CreateBOMInheritance(c.Request.Context(), prodsvc.CreateBOMInheritanceInput{
		ParentBOMID:     model.ID(input.ParentBOMID),
		ChildBOMID:      model.ID(input.ChildBOMID),
		InheritanceType: input.InheritanceType,
		OverrideRules:   input.OverrideRules,
		UserID:          model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, inheritance)
}

// CreateBOMAssembly 创建BOM组装关系
func (h *ProductionHandler) CreateBOMAssembly(c *gin.Context) {
	var input struct {
		AssemblyBOMID  string  `json:"assembly_bom_id" binding:"required"`
		ComponentBOMID string  `json:"component_bom_id" binding:"required"`
		Quantity       float64 `json:"quantity"`
		SortOrder      int     `json:"sort_order"`
		Remark         string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	assembly, err := h.svc.CreateBOMAssembly(c.Request.Context(), prodsvc.CreateBOMAssemblyInput{
		AssemblyBOMID:  model.ID(input.AssemblyBOMID),
		ComponentBOMID: model.ID(input.ComponentBOMID),
		Quantity:       input.Quantity,
		SortOrder:      input.SortOrder,
		Remark:         input.Remark,
		UserID:         model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, assembly)
}

// CreateBOMOverride 创建BOM覆盖项
func (h *ProductionHandler) CreateBOMOverride(c *gin.Context) {
	var input struct {
		ChildBOMID    string   `json:"child_bom_id" binding:"required"`
		ParentItemID  string   `json:"parent_item_id" binding:"required"`
		OverrideType  string   `json:"override_type" binding:"required"`
		NewMaterialID *string  `json:"new_material_id"`
		NewQuantity   *float64 `json:"new_quantity"`
		NewUnitPrice  *float64 `json:"new_unit_price"`
		NewRemark     string   `json:"new_remark"`
		Reason        string   `json:"reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	var newMaterialID *model.ID
	if input.NewMaterialID != nil {
		id := model.ID(*input.NewMaterialID)
		newMaterialID = &id
	}

	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	override, err := h.svc.CreateBOMOverride(c.Request.Context(), prodsvc.CreateBOMOverrideInput{
		ChildBOMID:    model.ID(input.ChildBOMID),
		ParentItemID:  model.ID(input.ParentItemID),
		OverrideType:  input.OverrideType,
		NewMaterialID: newMaterialID,
		NewQuantity:   input.NewQuantity,
		NewUnitPrice:  input.NewUnitPrice,
		NewRemark:     input.NewRemark,
		Reason:        input.Reason,
		UserID:        model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, override)
}

// ExpandBOM 展开BOM
func (h *ProductionHandler) ExpandBOM(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	expanded, err := h.svc.ExpandBOM(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, expanded)
}

// GetParentBOM 获取父BOM
func (h *ProductionHandler) GetParentBOM(c *gin.Context) {
	childBOMID := paramModelIDNamed(c, "childBomId")
	parentBOM, err := h.svc.GetParentBOM(c.Request.Context(), childBOMID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if parentBOM == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, parentBOM)
}

// ListChildBOMs 列出子BOM
func (h *ProductionHandler) ListChildBOMs(c *gin.Context) {
	parentBOMID := paramModelIDNamed(c, "parentBomId")
	childBOMs, err := h.svc.ListChildBOMs(c.Request.Context(), parentBOMID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, childBOMs)
}

// ListBOMOverrides 列出BOM覆盖项
func (h *ProductionHandler) ListBOMOverrides(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	overrides, err := h.svc.ListBOMOverrides(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, overrides)
}

// GetProjectBOM 获取项目级BOM详情
func (h *ProductionHandler) GetProjectBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	bom, err := h.svc.GetBOM(c.Request.Context(), model.ID(bomID))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, bom)
}

// UpdateProjectBOM 更新项目级BOM
func (h *ProductionHandler) UpdateProjectBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	bom, err := h.svc.UpdateBOM(c.Request.Context(), model.ID(bomID), prodsvc.CreateBOMInput{
		Remark: getStringFromMap(updates, "remark"),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// DeleteProjectBOM 删除项目级BOM
func (h *ProductionHandler) DeleteProjectBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	if err := h.svc.DeleteBOM(c.Request.Context(), model.ID(bomID)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// GetBatchBOM 获取批次级BOM详情
func (h *ProductionHandler) GetBatchBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	bom, err := h.svc.GetBOM(c.Request.Context(), model.ID(bomID))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, bom)
}

// UpdateBatchBOM 更新批次级BOM
func (h *ProductionHandler) UpdateBatchBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	bom, err := h.svc.UpdateBOM(c.Request.Context(), model.ID(bomID), prodsvc.CreateBOMInput{
		Remark: getStringFromMap(updates, "remark"),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// DeleteBatchBOM 删除批次级BOM
func (h *ProductionHandler) DeleteBatchBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	if err := h.svc.DeleteBOM(c.Request.Context(), model.ID(bomID)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// GetProductBOM 获取产品级BOM详情
func (h *ProductionHandler) GetProductBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	bom, err := h.svc.GetBOM(c.Request.Context(), model.ID(bomID))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, bom)
}

// UpdateProductBOM 更新产品级BOM
func (h *ProductionHandler) UpdateProductBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	bom, err := h.svc.UpdateBOM(c.Request.Context(), model.ID(bomID), prodsvc.CreateBOMInput{
		Remark: getStringFromMap(updates, "remark"),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, bom)
}

// DeleteProductBOM 删除产品级BOM
func (h *ProductionHandler) DeleteProductBOM(c *gin.Context) {
	bomID := c.Param("bomId")
	if err := h.svc.DeleteBOM(c.Request.Context(), model.ID(bomID)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// DeleteBOMInheritance 删除BOM继承关系
func (h *ProductionHandler) DeleteBOMInheritance(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteBOMInheritance(c.Request.Context(), model.ID(id)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// DeleteBOMAssembly 删除BOM组装关系
func (h *ProductionHandler) DeleteBOMAssembly(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteBOMAssembly(c.Request.Context(), model.ID(id)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ListComponentBOMs 列出组件BOM
func (h *ProductionHandler) ListComponentBOMs(c *gin.Context) {
	assemblyBomID := c.Param("assemblyBomId")
	components, err := h.svc.ListComponentBOMs(c.Request.Context(), model.ID(assemblyBomID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, components)
}

// UpdateBOMOverride 更新BOM覆盖项
func (h *ProductionHandler) UpdateBOMOverride(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		NewMaterialID *string  `json:"new_material_id"`
		NewQuantity   *float64 `json:"new_quantity"`
		NewUnitPrice  *float64 `json:"new_unit_price"`
		NewRemark     string   `json:"new_remark"`
		Reason        string   `json:"reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	var newMaterialID *model.ID
	if input.NewMaterialID != nil {
		id := model.ID(*input.NewMaterialID)
		newMaterialID = &id
	}

	override, err := h.svc.UpdateBOMOverride(c.Request.Context(), model.ID(id), prodsvc.UpdateBOMOverrideInput{
		NewMaterialID: newMaterialID,
		NewQuantity:   input.NewQuantity,
		NewUnitPrice:  input.NewUnitPrice,
		NewRemark:     input.NewRemark,
		Reason:        input.Reason,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, override)
}

// DeleteBOMOverride 删除BOM覆盖项
func (h *ProductionHandler) DeleteBOMOverride(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteBOMOverride(c.Request.Context(), model.ID(id)); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// getStringFromMap 从map中安全获取字符串
func getStringFromMap(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// TraceBOMLineage 追溯BOM完整继承链
// GET /api/v1/bom-scope/lineage/:bomId
func (h *ProductionHandler) TraceBOMLineage(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	lineage, err := h.svc.TraceLineage(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, lineage)
}

// GetBOMContext 获取BOM的完整上下文
// GET /api/v1/bom-scope/lineage/:bomId/context
func (h *ProductionHandler) GetBOMContext(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	ctx, err := h.svc.GetContextualBOM(c.Request.Context(), bomID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, ctx)
}

// GlobalSearch 全局搜索：跨BOM、物料、项目
func (h *ProductionHandler) GlobalSearch(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.OK(c, gin.H{"boms": []any{}, "materials": []any{}, "total": 0})
		return
	}
	scope := c.Query("scope")
	limit := 20

	var boms []model.BOM
	bomQuery := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("bom_no LIKE ? OR version LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	if scope != "" && scope != "all" {
		bomQuery = bomQuery.Where("bom_scope = ?", scope)
	}
	bomQuery.Order("updated_at DESC").Limit(limit).Find(&boms)

	var materials []model.Material
	h.svc.GetDB().WithContext(c.Request.Context()).
		Where("code LIKE ? OR name LIKE ?", "%"+keyword+"%", "%"+keyword+"%").
		Order("updated_at DESC").Limit(limit).Find(&materials)

	response.OK(c, gin.H{
		"boms":      boms,
		"materials": materials,
		"total":     len(boms) + len(materials),
		"keyword":   keyword,
	})
}

// ExportBOMToExcel 导出BOM物料到Excel/CSV
func (h *ProductionHandler) ExportBOMToExcel(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少bomId")
		return
	}
	var items []model.BOMItem
	if err := h.svc.GetDB().WithContext(c.Request.Context()).
		Preload("Material").
		Where("bom_id = ?", bomID).
		Order("sort_order, item_no").
		Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	format := c.DefaultQuery("format", "csv")
	var content string
	var filename string
	var contentType string

	if format == "json" {
		type Item struct {
			ItemNo     string  `json:"item_no"`
			MaterialID string  `json:"material_id"`
			Code       string  `json:"material_code"`
			Name       string  `json:"material_name"`
			Quantity   float64 `json:"quantity"`
			Unit       string  `json:"unit"`
			UnitPrice  float64 `json:"unit_price"`
			Position   string  `json:"position_code"`
		}
		out := make([]Item, 0, len(items))
		for _, it := range items {
			entry := Item{
				ItemNo: it.ItemNo, MaterialID: string(it.MaterialID),
				Quantity: it.Quantity, Unit: it.Unit, UnitPrice: it.UnitPrice,
				Position: it.PositionNo,
			}
			if it.Material != nil {
				entry.Code = it.Material.Code
				entry.Name = it.Material.Name
			}
			out = append(out, entry)
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		content = string(b)
		filename = "bom_" + string(bomID) + ".json"
		contentType = "application/json"
	} else {
		// CSV format
		var sb strings.Builder
		sb.WriteString("序号,物料编码,物料名称,数量,单位,单价,位号\n")
		for i, it := range items {
			code, name := "", ""
			if it.Material != nil {
				code = it.Material.Code
				name = it.Material.Name
			}
			fmt.Fprintf(&sb, "%d,%s,%s,%.2f,%s,%.2f,%s\n",
				i+1, csvEscape(code), csvEscape(name),
				it.Quantity, csvEscape(it.Unit), it.UnitPrice, csvEscape(it.PositionNo))
		}
		content = sb.String()
		filename = "bom_" + string(bomID) + ".csv"
		contentType = "text/csv; charset=utf-8"
	}

	c.Header("Content-Disposition", contentDisposition("attachment", filename))
	c.Data(http.StatusOK, contentType, []byte(content))
}

func csvEscape(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

// ImportBOMFromFile 解析上传的 BOM 文件（CSV/JSON），写入物料项
func (h *ProductionHandler) ImportBOMFromFile(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少bomId")
		return
	}
	format := c.DefaultQuery("format", "csv")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "未接收到上传文件: "+err.Error())
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "打开文件失败: "+err.Error())
		return
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "读取文件失败: "+err.Error())
		return
	}

	type ParsedItem struct {
		ItemNo       string
		MaterialCode string
		Quantity     float64
		Unit         string
		UnitPrice    float64
		PositionNo   string
	}
	var items []ParsedItem

	if format == "json" {
		var arr []struct {
			ItemNo    string  `json:"item_no"`
			Code      string  `json:"material_code"`
			Quantity  float64 `json:"quantity"`
			Unit      string  `json:"unit"`
			UnitPrice float64 `json:"unit_price"`
			Position  string  `json:"position_code"`
		}
		if err := json.Unmarshal(data, &arr); err != nil {
			response.Error(c, http.StatusBadRequest, 400, "JSON 解析失败: "+err.Error())
			return
		}
		for _, it := range arr {
			items = append(items, ParsedItem{
				ItemNo: it.ItemNo, MaterialCode: it.Code,
				Quantity: it.Quantity, Unit: it.Unit, UnitPrice: it.UnitPrice, PositionNo: it.Position,
			})
		}
	} else {
		reader := csv.NewReader(strings.NewReader(string(data)))
		reader.TrimLeadingSpace = true
		records, err := reader.ReadAll()
		if err != nil {
			response.Error(c, http.StatusBadRequest, 400, "CSV 解析失败: "+err.Error())
			return
		}
		if len(records) < 2 {
			response.Error(c, http.StatusBadRequest, 400, "CSV 内容为空")
			return
		}
		header := records[0]
		idx := func(name string) int {
			for i, h := range header {
				if strings.EqualFold(strings.TrimSpace(h), name) {
					return i
				}
			}
			return -1
		}
		iItemNo := idx("序号")
		iItemNo2 := idx("item_no")
		iCode := idx("物料编码")
		iCode2 := idx("material_code")
		iQty := idx("数量")
		iQty2 := idx("quantity")
		iUnit := idx("单位")
		iUnit2 := idx("unit")
		iPrice := idx("单价")
		iPrice2 := idx("unit_price")
		iPos := idx("位号")
		iPos2 := idx("position_code")

		getStr := func(row []string, i int) string {
			if i < 0 || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		getF := func(row []string, i int) float64 {
			s := getStr(row, i)
			if s == "" {
				return 0
			}
			v, _ := strconv.ParseFloat(s, 64)
			return v
		}

		for _, row := range records[1:] {
			if len(row) == 0 {
				continue
			}
			p := ParsedItem{
				ItemNo:       getStr(row, iItemNo),
				MaterialCode: getStr(row, iCode),
				Quantity:     getF(row, iQty),
				Unit:         getStr(row, iUnit),
				UnitPrice:    getF(row, iPrice),
				PositionNo:   getStr(row, iPos),
			}
			if p.ItemNo == "" {
				p.ItemNo = getStr(row, iItemNo2)
			}
			if p.MaterialCode == "" {
				p.MaterialCode = getStr(row, iCode2)
			}
			if p.Quantity == 0 {
				p.Quantity = getF(row, iQty2)
			}
			if p.Unit == "" {
				p.Unit = getStr(row, iUnit2)
			}
			if p.UnitPrice == 0 {
				p.UnitPrice = getF(row, iPrice2)
			}
			if p.PositionNo == "" {
				p.PositionNo = getStr(row, iPos2)
			}
			items = append(items, p)
		}
	}

	db := h.svc.GetDB().WithContext(c.Request.Context())
	codeMap := make(map[string]model.ID)
	if len(items) > 0 {
		codes := make([]string, 0, len(items))
		seen := make(map[string]struct{})
		for _, it := range items {
			if it.MaterialCode == "" {
				continue
			}
			if _, ok := seen[it.MaterialCode]; ok {
				continue
			}
			seen[it.MaterialCode] = struct{}{}
			codes = append(codes, it.MaterialCode)
		}
		if len(codes) > 0 {
			var mats []model.Material
			if err := db.Where("code IN ?", codes).Find(&mats).Error; err == nil {
				for _, m := range mats {
					codeMap[m.Code] = m.ID
				}
			}
		}
	}

	successCount := 0
	failedRows := []string{}
	sortOrder := 1
	fmt.Fprintf(os.Stderr, "[BOM Import] bomID=%s format=%s total=%d codeMapSize=%d\n", bomID, format, len(items), len(codeMap))
	txErr := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("bom_id = ?", bomID).Delete(&model.BOMItem{}).Error; err != nil {
			return err
		}
		for i, it := range items {
			mid, ok := codeMap[it.MaterialCode]
			if !ok {
				failedRows = append(failedRows, fmt.Sprintf("第%d行: 未找到物料编码 %s", i+2, it.MaterialCode))
				continue
			}
			unit := it.Unit
			if unit == "" {
				unit = "pcs"
			}
			bomItem := model.BOMItem{
				ID:         model.NewUUID(),
				BOMID:      bomID,
				MaterialID: mid,
				ItemNo:     it.ItemNo,
				Quantity:   it.Quantity,
				Unit:       unit,
				UnitPrice:  it.UnitPrice,
				PositionNo: it.PositionNo,
				SortOrder:  sortOrder,
			}
			if err := tx.Create(&bomItem).Error; err != nil {
				fmt.Fprintf(os.Stderr, "[BOM Import] insert err row=%d: %v\n", i+2, err)
				failedRows = append(failedRows, fmt.Sprintf("第%d行: %s", i+2, err.Error()))
				continue
			}
			fmt.Fprintf(os.Stderr, "[BOM Import] inserted item %d/%d id=%s\n", i+2, len(items), bomItem.ID)
			successCount++
			sortOrder++
		}
		return nil
	})
	fmt.Fprintf(os.Stderr, "[BOM Import] done success=%d failed=%d txErr=%v\n", successCount, len(failedRows), txErr)
	if txErr != nil {
		response.Error(c, http.StatusInternalServerError, 500, "导入事务失败: "+txErr.Error())
		return
	}

	response.OK(c, gin.H{
		"success_rows": successCount,
		"failed_rows":  len(failedRows),
		"errors":       failedRows,
		"total":        len(items),
	})
}

// BatchUpdateBOMStatus 批量更新BOM状态
func (h *ProductionHandler) BatchUpdateBOMStatus(c *gin.Context) {
	var input struct {
		IDs    []string `json:"ids" binding:"required"`
		Scope  string   `json:"scope"`
		Status string   `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if len(input.IDs) == 0 {
		response.OK(c, gin.H{"updated": 0})
		return
	}
	db := h.svc.GetDB().WithContext(c.Request.Context())
	res := db.Model(&model.BOM{}).Where("id IN ?", input.IDs).Update("status", input.Status)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, res.Error.Error())
		return
	}
	response.OK(c, gin.H{"updated": res.RowsAffected})
}

// BatchDeleteBOMs 批量删除BOM
func (h *ProductionHandler) BatchDeleteBOMs(c *gin.Context) {
	var input struct {
		IDs   []string `json:"ids" binding:"required"`
		Scope string   `json:"scope"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if len(input.IDs) == 0 {
		response.OK(c, gin.H{"deleted": 0})
		return
	}
	db := h.svc.GetDB().WithContext(c.Request.Context())
	deleted := int64(0)
	txErr := db.Transaction(func(tx *gorm.DB) error {
		// 清理关联子表
		if err := tx.Where("bom_id IN ?", input.IDs).Delete(&model.BOMItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bom_id IN ?", input.IDs).Delete(&model.BOMSubsystem{}).Error; err != nil {
			return err
		}
		res := tx.Where("id IN ?", input.IDs).Delete(&model.BOM{})
		if res.Error != nil {
			return res.Error
		}
		deleted = res.RowsAffected
		return nil
	})
	if txErr != nil {
		response.Error(c, http.StatusInternalServerError, 500, txErr.Error())
		return
	}
	response.OK(c, gin.H{"deleted": deleted})
}

// BatchCloneBOMs 批量克隆BOM（深拷贝物料项+子系统）
func (h *ProductionHandler) BatchCloneBOMs(c *gin.Context) {
	var input struct {
		IDs   []string `json:"ids" binding:"required"`
		Scope string   `json:"scope"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if len(input.IDs) == 0 {
		response.OK(c, gin.H{"cloned": 0, "boms": []any{}})
		return
	}
	db := h.svc.GetDB().WithContext(c.Request.Context())
	cloned := []model.BOM{}
	txErr := db.Transaction(func(tx *gorm.DB) error {
		for _, srcID := range input.IDs {
			var src model.BOM
			if err := tx.First(&src, "id = ?", srcID).Error; err != nil {
				continue
			}
			var items []model.BOMItem
			tx.Where("bom_id = ?", srcID).Find(&items)
			var subs []model.BOMSubsystem
			tx.Where("bom_id = ?", srcID).Find(&subs)

			newBOM := model.BOM{
				ID:        model.NewUUID(),
				ProductID: src.ProductID,
				Version:   src.Version + "-copy",
				IsActive:  false,
				Remark:    src.Remark + " (克隆自 " + srcID + ")",
				BomNo:     src.BomNo + "-copy",
				Status:    "draft",
				ProjectID: src.ProjectID,
				BatchID:   src.BatchID,
			}
			if err := tx.Create(&newBOM).Error; err != nil {
				return err
			}
			subMap := make(map[string]model.ID)
			for _, s := range subs {
				newID := model.NewUUID()
				subMap[string(s.ID)] = newID
				if err := tx.Create(&model.BOMSubsystem{
					ID:        newID,
					BOMID:     newBOM.ID,
					Code:      s.Code,
					Name:      s.Name,
					SortOrder: s.SortOrder,
					Remark:    s.Remark,
				}).Error; err != nil {
					return err
				}
			}
			for _, it := range items {
				var subID *model.ID
				if it.SubsystemID != nil {
					if mapped, ok := subMap[string(*it.SubsystemID)]; ok {
						sid := mapped
						subID = &sid
					}
				}
				newItem := model.BOMItem{
					ID:           model.NewUUID(),
					BOMID:        newBOM.ID,
					MaterialID:   it.MaterialID,
					Quantity:     it.Quantity,
					Unit:         it.Unit,
					Level:        it.Level,
					PositionNo:   it.PositionNo,
					IsKeyPart:    it.IsKeyPart,
					ProcessStage: it.ProcessStage,
					SubProcess:   it.SubProcess,
					SubsystemID:  subID,
					ScrapRate:    it.ScrapRate,
					LaborMinutes: it.LaborMinutes,
					SortOrder:    it.SortOrder,
				}
				if err := tx.Create(&newItem).Error; err != nil {
					return err
				}
			}
			cloned = append(cloned, newBOM)
		}
		return nil
	})
	if txErr != nil {
		response.Error(c, http.StatusInternalServerError, 500, txErr.Error())
		return
	}
	response.OK(c, gin.H{"cloned": len(cloned), "boms": cloned})
}

// =========================
// v2.1: 乐观锁 + 撤销/重做 + 模板
// =========================

// GetBOMLock 获取 BOM 当前锁版本（GET /api/v1/bom-scope/:bomId/lock）
func (h *ProductionHandler) GetBOMLock(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	lock, err := h.svc.GetLock(c.Request.Context(), bomID)
	if err != nil {
		if errors.Is(err, prodsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, "BOM 不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, lock)
}

// CheckBOMConflict 检测 BOM 冲突（POST /api/v1/bom-scope/:bomId/conflict/check）
func (h *ProductionHandler) CheckBOMConflict(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var input struct {
		ExpectedVersion int             `json:"expected_version"`
		ExpectedItems   []model.BOMItem `json:"expected_items"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.svc.CheckConflict(c.Request.Context(), bomID, input.ExpectedVersion, input.ExpectedItems)
	if err != nil {
		if errors.Is(err, prodsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, "BOM 不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if result.Conflict {
		response.ErrorWithData(c, http.StatusConflict, 40901, "BOM已被他人修改", result.ConflictDiff)
		return
	}
	response.OK(c, gin.H{"conflict": false})
}

// GetUndoStack 获取 BOM 撤销/重做栈（GET /api/v1/bom-scope/:bomId/undo-stack）
func (h *ProductionHandler) GetUndoStack(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	includeOps := c.DefaultQuery("include_ops", "false") == "true"
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	snap := h.svc.GetUndo().Snapshot(bomID.String(), userID, includeOps, limit)
	response.OK(c, snap)
}

// UndoBOMEdit 撤销 BOM 上一次编辑（POST /api/v1/bom-scope/:bomId/undo）
func (h *ProductionHandler) UndoBOMEdit(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	op, err := h.svc.UndoBOMEdit(c.Request.Context(), bomID, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{
		"reverted": true,
		"op":       op,
	})
}

// RedoBOMEdit 重做 BOM 上一次被撤销的编辑（POST /api/v1/bom-scope/:bomId/redo）
func (h *ProductionHandler) RedoBOMEdit(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	op, err := h.svc.RedoBOMEdit(c.Request.Context(), bomID, model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, gin.H{
		"replayed": true,
		"op":       op,
	})
}

// SaveProjectBOMAsTemplate 项目级 BOM 另存为模板（POST /api/v1/bom-scope/project/:projectId/:bomId/save-as-template）
func (h *ProductionHandler) SaveProjectBOMAsTemplate(c *gin.Context) {
	h.saveBOMAsTemplate(c, paramModelIDNamed(c, "bomId"))
}

// SaveBatchBOMAsTemplate 批次级 BOM 另存为模板（POST /api/v1/bom-scope/batch/:batchId/:bomId/save-as-template）
func (h *ProductionHandler) SaveBatchBOMAsTemplate(c *gin.Context) {
	h.saveBOMAsTemplate(c, paramModelIDNamed(c, "bomId"))
}

// SaveProductBOMAsTemplate 产品级 BOM 另存为模板（POST /api/v1/bom-scope/product/:productId/:bomId/save-as-template）
func (h *ProductionHandler) SaveProductBOMAsTemplate(c *gin.Context) {
	h.saveBOMAsTemplate(c, paramModelIDNamed(c, "bomId"))
}

// saveBOMAsTemplate 公共另存为模板逻辑
func (h *ProductionHandler) saveBOMAsTemplate(c *gin.Context, bomID model.ID) {
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未授权")
		return
	}
	var input struct {
		Name         string `json:"name" binding:"required"`
		Code         string `json:"code" binding:"required"`
		Description  string `json:"description"`
		IndustryType string `json:"industry_type"`
		Tags         string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	tpl, err := h.svc.SaveAsTemplate(c.Request.Context(), prodsvc.SaveAsTemplateInput{
		BOMID:        bomID,
		Name:         input.Name,
		Code:         input.Code,
		Description:  input.Description,
		IndustryType: input.IndustryType,
		Tags:         input.Tags,
		UserID:       model.ID(userID),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, tpl)
}

// =========================
// v4.3: 项目 BOM 树形结构（项目级动态切换 + 向下拆解）
// =========================

// GetProjectBOMsTree 获取项目下完整 BOM 树
// GET /api/v1/bom-scope/project/:projectId/tree
// 返回项目下项目级 → 批次级 → 产品级 完整树形结构
func (h *ProductionHandler) GetProjectBOMsTree(c *gin.Context) {
	projectID := paramModelIDNamed(c, "projectId")
	if projectID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 projectId")
		return
	}
	tree, err := h.svc.ListProjectBOMsTree(c.Request.Context(), projectID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if tree == nil {
		response.Error(c, http.StatusNotFound, 404, "项目不存在")
		return
	}
	response.OK(c, tree)
}

// GetBOMItemTree 获取BOM完整物料项递归树（子系统→组件→零配件）
// GET /api/v1/bom-scope/:bomId/item-tree
// 返回单BOM下完整的物料层级结构，支持子系统、组件、零件多层递归
func (h *ProductionHandler) GetBOMItemTree(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	tree, err := h.svc.GetBOMItemTree(c.Request.Context(), bomID)
	if err != nil {
		if err == prodsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "BOM不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, tree)
}

// ListProjectOptions 列出可选项目（供前端下拉使用）
// GET /api/v1/bom-scope/projects/options
// 轻量级：仅返回 id/code/name/status
func (h *ProductionHandler) ListProjectOptions(c *gin.Context) {
	type ProjectOption struct {
		ID     string `json:"id"`
		Code   string `json:"code"`
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	var rows []ProjectOption
	h.svc.GetDB().WithContext(c.Request.Context()).
		Table("projects").
		Select("id, code, name, status").
		Order("created_at DESC").
		Limit(500).
		Scan(&rows)
	response.OK(c, gin.H{"items": rows, "total": len(rows)})
}

type ProcessStep struct {
	StepNo       int     `json:"step_no"`
	Name         string  `json:"name"`
	DurationMin  float64 `json:"duration_min"`
	Equipment    string  `json:"equipment"`
	Operator     string  `json:"operator"`
	Description  string  `json:"description"`
	IsCritical   bool    `json:"is_critical"`
	Code         string  `json:"code"`
	Workstation  string  `json:"workstation"`
	SetupMinutes float64 `json:"setup_minutes"`
	RunMinutes   float64 `json:"run_minutes"`
	ItemCount    int     `json:"item_count"`
}

func (h *ProductionHandler) GetBOMProcessRoute(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}

	type stageInfo struct {
		ProcessStage string
		ItemCount    int
		IsCritical   bool
	}
	var stages []stageInfo
	h.svc.GetDB().WithContext(c.Request.Context()).
		Table("bom_items").
		Select("process_stage, COUNT(*) as item_count, MAX(is_critical) as is_critical").
		Where("bom_id = ? AND process_stage != '' AND process_stage IS NOT NULL", bomID).
		Group("process_stage").
		Order("MIN(operation_seq) ASC, MIN(sort_order) ASC").
		Scan(&stages)

	// 如果当前BOM没有直接的工序数据，递归聚合所有子级BOM的工序
	if len(stages) == 0 {
		childBomIDs := h.collectChildBOMIDs(c.Request.Context(), string(bomID), 0)
		if len(childBomIDs) > 0 {
			h.svc.GetDB().WithContext(c.Request.Context()).
				Table("bom_items").
				Select("process_stage, COUNT(*) as item_count, MAX(is_critical) as is_critical").
				Where("bom_id IN ? AND process_stage != '' AND process_stage IS NOT NULL", childBomIDs).
				Group("process_stage").
				Order("MIN(operation_seq) ASC, MIN(sort_order) ASC").
				Scan(&stages)
		}
	}

	var processRoutes []model.BOMProcessRoute
	h.svc.GetDB().WithContext(c.Request.Context()).
		Order("sort_order ASC, code ASC").
		Find(&processRoutes)
	routeMap := make(map[string]*model.BOMProcessRoute)
	for i := range processRoutes {
		routeMap[processRoutes[i].Code] = &processRoutes[i]
	}

	steps := make([]ProcessStep, 0, len(stages))
	for i, s := range stages {
		step := ProcessStep{
			StepNo:     i + 1,
			Name:       s.ProcessStage,
			Code:       s.ProcessStage,
			IsCritical: s.IsCritical,
			ItemCount:  s.ItemCount,
		}
		if pr, ok := routeMap[s.ProcessStage]; ok {
			step.Name = pr.Name
			step.Workstation = pr.Workstation
			step.SetupMinutes = pr.SetupMinutes
			step.RunMinutes = pr.RunMinutes
			step.DurationMin = pr.SetupMinutes + pr.RunMinutes
			step.Equipment = pr.Workstation
			step.Description = pr.Description
		} else {
			step.DurationMin = 30
			step.Equipment = "—"
		}
		step.Operator = "—"
		steps = append(steps, step)
	}

	if len(steps) == 0 {
		steps = []ProcessStep{}
	}

	response.OK(c, steps)
}

// =============================================================================
// v4.7: per-BOM 工艺步骤 CRUD（每个 BOM 独立维护可编辑的工艺路线）
// =============================================================================

// ListBOMProcessSteps 列出指定 BOM 的全部工艺步骤
// GET /api/v1/bom-scope/process-steps/:bomId
// 按 sort_order 升序
func (h *ProductionHandler) ListBOMProcessSteps(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var steps []model.BOMProcessStep
	if err := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, step_no ASC").
		Find(&steps).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if steps == nil {
		steps = []model.BOMProcessStep{}
	}
	response.OK(c, steps)
}

type processStepReq struct {
	Code         string  `json:"code"`
	Name         string  `json:"name" binding:"required"`
	Description  string  `json:"description"`
	Workstation  string  `json:"workstation"`
	Equipment    string  `json:"equipment"`
	Operator     string  `json:"operator"`
	SetupMinutes float64 `json:"setup_minutes"`
	RunMinutes   float64 `json:"run_minutes"`
	DurationMin  float64 `json:"duration_min"`
	IsCritical   bool    `json:"is_critical"`
}

// CreateBOMProcessStep 在指定 BOM 新增一个工艺步骤
// POST /api/v1/bom-scope/process-steps/:bomId
func (h *ProductionHandler) CreateBOMProcessStep(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var req processStepReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}

	var maxSort, maxStep int
	h.svc.GetDB().WithContext(c.Request.Context()).
		Model(&model.BOMProcessStep{}).
		Where("bom_id = ?", bomID).
		Select("COALESCE(MAX(sort_order),0), COALESCE(MAX(step_no),0)").
		Row().Scan(&maxSort, &maxStep)

	dur := req.DurationMin
	if dur == 0 {
		dur = req.SetupMinutes + req.RunMinutes
	}

	step := model.BOMProcessStep{
		ID:           model.ID(uuid.NewString()),
		BOMID:        model.ID(bomID),
		StepNo:       maxStep + 1,
		Code:         strings.TrimSpace(req.Code),
		Name:         req.Name,
		Description:  req.Description,
		Workstation:  req.Workstation,
		Equipment:    req.Equipment,
		Operator:     req.Operator,
		SetupMinutes: req.SetupMinutes,
		RunMinutes:   req.RunMinutes,
		DurationMin:  dur,
		IsCritical:   req.IsCritical,
		SortOrder:    maxSort + 10,
	}
	if err := h.svc.GetDB().WithContext(c.Request.Context()).Create(&step).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, step)
}

// UpdateBOMProcessStep 更新指定 BOM 的某个工艺步骤
// PUT /api/v1/bom-scope/process-steps/:bomId/:stepId
func (h *ProductionHandler) UpdateBOMProcessStep(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	stepID := c.Param("stepId")
	if bomID == "" || stepID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId 或 stepId")
		return
	}
	var req processStepReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	var step model.BOMProcessStep
	if err := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("id = ? AND bom_id = ?", stepID, bomID).
		First(&step).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, 404, "工艺步骤不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	step.Name = req.Name
	step.Code = strings.TrimSpace(req.Code)
	step.Description = req.Description
	step.Workstation = req.Workstation
	step.Equipment = req.Equipment
	step.Operator = req.Operator
	step.SetupMinutes = req.SetupMinutes
	step.RunMinutes = req.RunMinutes
	step.IsCritical = req.IsCritical
	if req.DurationMin > 0 {
		step.DurationMin = req.DurationMin
	} else {
		step.DurationMin = req.SetupMinutes + req.RunMinutes
	}
	step.LockVersion++
	if err := h.svc.GetDB().WithContext(c.Request.Context()).Save(&step).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, step)
}

// DeleteBOMProcessStep 删除指定 BOM 的某个工艺步骤
// DELETE /api/v1/bom-scope/process-steps/:bomId/:stepId
func (h *ProductionHandler) DeleteBOMProcessStep(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	stepID := c.Param("stepId")
	if bomID == "" || stepID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId 或 stepId")
		return
	}
	res := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("id = ? AND bom_id = ?", stepID, bomID).
		Delete(&model.BOMProcessStep{})
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "工艺步骤不存在")
		return
	}
	response.OK(c, gin.H{"deleted": true, "id": stepID})
}

// ReorderBOMProcessSteps 整体重排指定 BOM 的工艺步骤（按入参顺序）
// POST /api/v1/bom-scope/process-steps/:bomId/reorder
// 请求体: { "ids": ["id1", "id2", ...] }
func (h *ProductionHandler) ReorderBOMProcessSteps(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	if len(req.IDs) == 0 {
		response.Error(c, http.StatusBadRequest, 400, "ids 不能为空")
		return
	}
	err := h.svc.GetDB().WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		for i, id := range req.IDs {
			res := tx.Model(&model.BOMProcessStep{}).
				Where("id = ? AND bom_id = ?", id, bomID).
				Updates(map[string]any{
					"sort_order":   (i + 1) * 10,
					"step_no":      i + 1,
					"lock_version": gorm.Expr("lock_version + 1"),
				})
			if res.Error != nil {
				return res.Error
			}
		}
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var steps []model.BOMProcessStep
	h.svc.GetDB().WithContext(c.Request.Context()).
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, step_no ASC").
		Find(&steps)
	if steps == nil {
		steps = []model.BOMProcessStep{}
	}
	response.OK(c, steps)
}

// =============================================================================
// v4.7: 3D 编辑器场景状态持久化（每个 BOM 独立保存 3D 场景）
// =============================================================================

// GetBOM3DEditorState 获取指定 BOM 的 3D 编辑器场景状态
// GET /api/v1/bom-scope/3d-editor-state/:bomId
func (h *ProductionHandler) GetBOM3DEditorState(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var state model.BOM3DEditorState
	err := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("bom_id = ?", bomID).
		First(&state).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.OK(c, gin.H{"bom_id": bomID, "scene_state": nil})
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, state)
}

// SaveBOM3DEditorState 保存指定 BOM 的 3D 编辑器场景状态（upsert）
// PUT /api/v1/bom-scope/3d-editor-state/:bomId
// 请求体: { "scene_state": <任意 JSON 对象> }
func (h *ProductionHandler) SaveBOM3DEditorState(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	if bomID == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 bomId")
		return
	}
	var req struct {
		SceneState json.RawMessage `json:"scene_state" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	sceneJSON := string(req.SceneState)
	if sceneJSON == "" || sceneJSON == "null" {
		response.Error(c, http.StatusBadRequest, 400, "scene_state 不能为空")
		return
	}

	var existing model.BOM3DEditorState
	err := h.svc.GetDB().WithContext(c.Request.Context()).
		Where("bom_id = ?", bomID).
		First(&existing).Error

	if err == nil {
		existing.SceneState = sceneJSON
		existing.LockVersion++
		if err := h.svc.GetDB().WithContext(c.Request.Context()).Save(&existing).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		response.OK(c, existing)
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	state := model.BOM3DEditorState{
		ID:          model.ID(uuid.NewString()),
		BOMID:       model.ID(bomID),
		SceneState:  sceneJSON,
		LockVersion: 0,
	}
	if err := h.svc.GetDB().WithContext(c.Request.Context()).Create(&state).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, state)
}

// collectChildBOMIDs 递归收集指定BOM的所有子级BOM ID（通过bom_inheritances表）
// 最大递归深度3层，防止无限循环
func (h *ProductionHandler) collectChildBOMIDs(ctx context.Context, parentBOMID string, depth int) []string {
	if depth > 3 {
		return nil
	}
	var childIDs []string
	h.svc.GetDB().WithContext(ctx).
		Table("bom_inheritances").
		Where("parent_bom_id = ?", parentBOMID).
		Pluck("child_bom_id", &childIDs)
	if len(childIDs) == 0 {
		return nil
	}
	result := make([]string, 0, len(childIDs)*2)
	result = append(result, childIDs...)
	for _, cid := range childIDs {
		grandChildren := h.collectChildBOMIDs(ctx, cid, depth+1)
		if len(grandChildren) > 0 {
			result = append(result, grandChildren...)
		}
	}
	return result
}
