package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BOMItemModelHandler BOM 物料 <-> 模型资产 绑定
type BOMItemModelHandler struct {
	db *gorm.DB
}

// NewBOMItemModelHandler 构造
func NewBOMItemModelHandler(db *gorm.DB) *BOMItemModelHandler {
	return &BOMItemModelHandler{db: db}
}

// Get 获取当前 BOM 物料的激活绑定
func (h *BOMItemModelHandler) Get(c *gin.Context) {
	itemID := paramModelIDNamed(c, "itemId")
	var binding model.BOMItemModel
	if err := h.db.WithContext(c.Request.Context()).Where("bom_item_id = ? AND is_active = TRUE", itemID).First(&binding).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.OK(c, nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var asset model.ModelAsset
	if err := h.db.WithContext(c.Request.Context()).First(&asset, "id = ?", binding.ModelAssetID).Error; err == nil {
		response.OK(c, gin.H{"binding": binding, "asset": asset})
		return
	}
	response.OK(c, gin.H{"binding": binding})
}

// Bind 绑定/替换 BOM 物料的模型资产
func (h *BOMItemModelHandler) Bind(c *gin.Context) {
	itemID := paramModelIDNamed(c, "itemId")
	userIDStr, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	userID := model.ID(userIDStr)
	var input struct {
		ModelAssetID      string      `json:"model_asset_id" binding:"required"`
		Version           int         `json:"version"`
		Position          []float64   `json:"position"`
		Rotation          []float64   `json:"rotation"`
		Scale             []float64   `json:"scale"`
		MaterialOverrides *string     `json:"material_overrides"`
		ColorOverride     *string     `json:"color_override"`
		BindNote          *string     `json:"bind_note"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	if input.Version <= 0 {
		input.Version = 1
	}
	var asset model.ModelAsset
	if err := h.db.WithContext(c.Request.Context()).First(&asset, "id = ?", input.ModelAssetID).Error; err != nil {
		response.Error(c, http.StatusBadRequest, 400, "模型资产不存在")
		return
	}
	if input.MaterialOverrides != nil && *input.MaterialOverrides != "" {
		if !json.Valid([]byte(*input.MaterialOverrides)) {
			response.Error(c, http.StatusBadRequest, 400, "material_overrides 不是合法 JSON")
			return
		}
	}
	var saved model.BOMItemModel
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.BOMItemModel{}).
			Where("bom_item_id = ? AND is_active = TRUE", itemID).
			Updates(map[string]any{"is_active": false, "lock_version": gorm.Expr("lock_version + 1")}).Error; err != nil {
			return err
		}
		var posBytes, rotBytes, scaleBytes, matBytes []byte
		if len(input.Position) > 0 {
			b, _ := json.Marshal(input.Position)
			posBytes = b
		}
		if len(input.Rotation) > 0 {
			b, _ := json.Marshal(input.Rotation)
			rotBytes = b
		}
		if len(input.Scale) > 0 {
			b, _ := json.Marshal(input.Scale)
			scaleBytes = b
		}
		if input.MaterialOverrides != nil && *input.MaterialOverrides != "" {
			matBytes = []byte(*input.MaterialOverrides)
		}
		uid := userID
		binding := model.BOMItemModel{
			ID:                model.NewUUID(),
			BOMItemID:         itemID,
			ModelAssetID:      model.ID(input.ModelAssetID),
			Version:           input.Version,
			Position:          posBytes,
			Rotation:          rotBytes,
			Scale:             scaleBytes,
			MaterialOverrides: matBytes,
			IsActive:          true,
			BoundBy:           &uid,
		}
		if input.ColorOverride != nil {
			binding.ColorOverride = *input.ColorOverride
		}
		if input.BindNote != nil {
			binding.BindNote = *input.BindNote
		}
		if err := tx.Create(&binding).Error; err != nil {
			return err
		}
		saved = binding
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, saved)
}

// Unbind 解绑
func (h *BOMItemModelHandler) Unbind(c *gin.Context) {
	itemID := paramModelIDNamed(c, "itemId")
	if err := h.db.WithContext(c.Request.Context()).Model(&model.BOMItemModel{}).
		Where("bom_item_id = ? AND is_active = TRUE", itemID).
		Updates(map[string]any{"is_active": false, "lock_version": gorm.Expr("lock_version + 1")}).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"unbound": true})
}

// UpdateTransform 更新当前激活绑定的位置/旋转/缩放/颜色覆盖（不创建新绑定）
// 用于 3D 编辑器中通过 Gizmo 拖拽后回写变换参数
func (h *BOMItemModelHandler) UpdateTransform(c *gin.Context) {
	itemID := paramModelIDNamed(c, "itemId")
	var input struct {
		Position      *[]float64 `json:"position"`
		Rotation      *[]float64 `json:"rotation"`
		Scale         *[]float64 `json:"scale"`
		ColorOverride *string    `json:"color_override"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	updates := map[string]any{
		"lock_version": gorm.Expr("lock_version + 1"),
	}
	if input.Position != nil {
		if len(*input.Position) == 3 {
			b, _ := json.Marshal(*input.Position)
			updates["position"] = b
		} else {
			response.Error(c, http.StatusBadRequest, 400, "position 必须是长度为 3 的数组")
			return
		}
	}
	if input.Rotation != nil {
		if len(*input.Rotation) == 3 {
			b, _ := json.Marshal(*input.Rotation)
			updates["rotation"] = b
		} else {
			response.Error(c, http.StatusBadRequest, 400, "rotation 必须是长度为 3 的数组")
			return
		}
	}
	if input.Scale != nil {
		if len(*input.Scale) == 3 {
			b, _ := json.Marshal(*input.Scale)
			updates["scale"] = b
		} else {
			response.Error(c, http.StatusBadRequest, 400, "scale 必须是长度为 3 的数组")
			return
		}
	}
	if input.ColorOverride != nil {
		updates["color_override"] = *input.ColorOverride
	}
	result := h.db.WithContext(c.Request.Context()).Model(&model.BOMItemModel{}).
		Where("bom_item_id = ? AND is_active = TRUE", itemID).
		Updates(updates)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, result.Error.Error())
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "未找到激活的模型绑定")
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// ListByBOM 批量获取一个 BOM 下所有物料的当前激活绑定
func (h *BOMItemModelHandler) ListByBOM(c *gin.Context) {
	bomID := paramModelIDNamed(c, "bomId")
	var bindings []model.BOMItemModel
	if err := h.db.WithContext(c.Request.Context()).
		Where("bom_item_id IN (SELECT id FROM bom_items WHERE bom_id = ?) AND is_active = TRUE", bomID).
		Find(&bindings).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"list": bindings, "total": len(bindings)})
}
