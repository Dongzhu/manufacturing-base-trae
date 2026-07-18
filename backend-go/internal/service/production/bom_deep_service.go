package production

import (
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"

	"gorm.io/gorm"
)

// BOMDeepService BOM深化设计服务
type BOMDeepService struct {
	db *gorm.DB
}

// NewBOMDeepService 创建BOM深化服务
func NewBOMDeepService(db *gorm.DB) *BOMDeepService {
	return &BOMDeepService{db: db}
}

// ConvertBOM BOM类型转换（简化版）
func (s *BOMDeepService) ConvertBOM(input *model.BOMConversionInput, createdBy *model.ID) (*model.BOM, error) {
	var sourceBOM model.BOM
	if err := s.db.Preload("Items.Material").
		Preload("Subsystems").
		First(&sourceBOM, "id = ?", input.SourceBOMID).Error; err != nil {
		return nil, fmt.Errorf("源BOM不存在: %w", err)
	}

	newBOM := &model.BOM{
		ID:           model.NewUUID(),
		ProductID:    sourceBOM.ProductID,
		BomNo:        fmt.Sprintf("BOM-CONV-%s", input.NewVersion),
		BomType:      input.TargetType,
		IndustryType: sourceBOM.IndustryType,
		ProjectID:    sourceBOM.ProjectID,
		Version:      input.NewVersion,
		Status:       "draft",
		IsActive:     false,
		SourceBOMID:  &sourceBOM.ID,
		CreatedBy:    createdBy,
		Remark:       input.Remark,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.db.Create(newBOM).Error; err != nil {
		return nil, fmt.Errorf("保存转换后BOM失败: %w", err)
	}

	return newBOM, nil
}

// CalculateBOMCost 计算BOM成本（简化版）
func (s *BOMDeepService) CalculateBOMCost(bomID model.ID) (*model.BOMCostCalculationResult, error) {
	var bom model.BOM
	if err := s.db.Preload("Items.Material").First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, fmt.Errorf("BOM不存在: %w", err)
	}

	result := &model.BOMCostCalculationResult{
		BOMID:       bom.ID,
		BOMNo:       bom.BomNo,
		ProductName: bom.Product.Name,
		Currency:    bom.Currency,
	}

	var totalMaterialCost float64
	for _, item := range bom.Items {
		unitPrice := item.UnitPrice
		if unitPrice == 0 && item.Material != nil {
			unitPrice = item.Material.UnitPrice
		}
		totalMaterialCost += item.Quantity * unitPrice
	}

	result.MaterialCost = totalMaterialCost
	result.TotalCost = totalMaterialCost
	return result, nil
}
