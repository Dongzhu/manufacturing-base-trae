package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// CreateProjectBOMInput 创建项目级BOM输入
type CreateProjectBOMInput struct {
	ProjectID model.ID
	BomNo     string
	Version   string
	Remark    string
	UserID    model.ID
}

// CreateBatchBOMInput 创建批次级BOM输入
type CreateBatchBOMInput struct {
	BatchID     model.ID
	ParentBOMID model.ID
	BomNo       string
	Version     string
	Remark      string
	UserID      model.ID
}

// CreateProductBOMInput 创建产品级BOM输入
type CreateProductBOMInput struct {
	ProductID   model.ID
	ParentBOMID *model.ID
	BomNo       string
	Version     string
	Remark      string
	UserID      model.ID
}

// CreateBOMInheritanceInput 创建BOM继承关系输入
type CreateBOMInheritanceInput struct {
	ParentBOMID     model.ID
	ChildBOMID      model.ID
	InheritanceType string
	OverrideRules   []byte
	UserID          model.ID
}

// CreateBOMAssemblyInput 创建BOM组装关系输入
type CreateBOMAssemblyInput struct {
	AssemblyBOMID  model.ID
	ComponentBOMID model.ID
	Quantity       float64
	SortOrder      int
	Remark         string
	UserID         model.ID
}

// CreateBOMOverrideInput 创建BOM覆盖项输入
type CreateBOMOverrideInput struct {
	ChildBOMID    model.ID
	ParentItemID  model.ID
	OverrideType  string
	NewMaterialID *model.ID
	NewQuantity   *float64
	NewUnitPrice  *float64
	NewRemark     string
	Reason        string
	UserID        model.ID
}

// UpdateBOMOverrideInput 更新BOM覆盖项输入
type UpdateBOMOverrideInput struct {
	NewMaterialID *model.ID
	NewQuantity   *float64
	NewUnitPrice  *float64
	NewRemark     string
	Reason        string
}

// ExpandedBOM 展开后的BOM
type ExpandedBOM struct {
	BOM   *model.BOM       `json:"bom"`
	Items []*model.BOMItem `json:"items"`
}

// CreateProjectBOM 创建项目级BOM
func (s *Service) CreateProjectBOM(ctx context.Context, in CreateProjectBOMInput) (*model.BOM, error) {
	// 验证项目存在
	var project model.Project
	if err := s.db.WithContext(ctx).First(&project, "id = ?", in.ProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("项目不存在")
		}
		return nil, err
	}

	bomID := model.NewUUID()
	bom := model.BOM{
		ID:           bomID,
		BomNo:        in.BomNo,
		BomScope:     model.BOMScopeProject,
		ProjectID:    &project.ID,
		Version:      in.Version,
		Status:       "draft",
		Remark:       in.Remark,
		IsActive:     false,
		IndustryType: "manufacturing",
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&bom).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PROJECT_BOM_CREATED",
				AggregateType: "bom",
				AggregateID:   bomID,
				UserID:        &in.UserID,
				EventData:     bom,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		if s.audit != nil {
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom",
				EntityID:   bomID,
				Action:     "create",
				ChangedBy:  in.UserID,
				BomScope:   model.BOMScopeProject,
				ProjectID:  &project.ID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return &bom, nil
}

// CreateBatchBOM 创建批次级BOM（继承项目BOM）
func (s *Service) CreateBatchBOM(ctx context.Context, in CreateBatchBOMInput) (*model.BOM, error) {
	// 验证批次存在
	var batch model.GoodsBatch
	if err := s.db.WithContext(ctx).First(&batch, "id = ?", in.BatchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("批次不存在")
		}
		return nil, err
	}

	// 验证父BOM存在且为项目级
	var parentBOM model.BOM
	if err := s.db.WithContext(ctx).First(&parentBOM, "id = ?", in.ParentBOMID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("父BOM不存在")
		}
		return nil, err
	}
	if parentBOM.BomScope != model.BOMScopeProject {
		return nil, fmt.Errorf("父BOM必须是项目级BOM")
	}

	bomID := model.NewUUID()
	bom := model.BOM{
		ID:           bomID,
		BomNo:        in.BomNo,
		BomScope:     model.BOMScopeBatch,
		ProjectID:    &batch.ProjectID,
		BatchID:      &batch.ID,
		Version:      in.Version,
		Status:       "draft",
		Remark:       in.Remark,
		IsActive:     false,
		IndustryType: "manufacturing",
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&bom).Error; err != nil {
			return err
		}

		// 创建继承关系
		inheritance := model.BOMInheritance{
			ID:              model.NewUUID(),
			ParentBOMID:     parentBOM.ID,
			ChildBOMID:      bomID,
			InheritanceType: "full",
		}
		if err := tx.Create(&inheritance).Error; err != nil {
			return err
		}

		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BATCH_BOM_CREATED",
				AggregateType: "bom",
				AggregateID:   bomID,
				UserID:        &in.UserID,
				EventData:     map[string]interface{}{"bom": bom, "parent_bom_id": parentBOM.ID},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		if s.audit != nil {
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom",
				EntityID:   bomID,
				Action:     "create",
				ChangedBy:  in.UserID,
				BomScope:   model.BOMScopeBatch,
				ProjectID:  &batch.ProjectID,
				BatchID:    &batch.ID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return &bom, nil
}

// CreateProductBOM 创建产品级BOM（继承批次BOM）
func (s *Service) CreateProductBOM(ctx context.Context, in CreateProductBOMInput) (*model.BOM, error) {
	// 验证产品存在
	var product model.Product
	if err := s.db.WithContext(ctx).First(&product, "id = ?", in.ProductID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("产品不存在")
		}
		return nil, err
	}

	bomID := model.NewUUID()
	productID := product.ID
	bom := model.BOM{
		ID:           bomID,
		ProductID:    &productID,
		BomNo:        in.BomNo,
		BomScope:     model.BOMScopeProduct,
		Version:      in.Version,
		Status:       "draft",
		Remark:       in.Remark,
		IsActive:     false,
		IndustryType: "manufacturing",
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&bom).Error; err != nil {
			return err
		}

		// 如果有父BOM，创建继承关系并继承上下文
		if in.ParentBOMID != nil {
			var parentBOM model.BOM
			if err := tx.First(&parentBOM, "id = ?", *in.ParentBOMID).Error; err != nil {
				return fmt.Errorf("父BOM不存在")
			}
			if parentBOM.BomScope != model.BOMScopeBatch {
				return fmt.Errorf("父BOM必须是批次级BOM")
			}

			inheritance := model.BOMInheritance{
				ID:              model.NewUUID(),
				ParentBOMID:     parentBOM.ID,
				ChildBOMID:      bomID,
				InheritanceType: "full",
			}
			if err := tx.Create(&inheritance).Error; err != nil {
				return err
			}

			// 继承上下文：将 project_id 和 batch_id 回填到产品级BOM
			if parentBOM.ProjectID != nil {
				bom.ProjectID = parentBOM.ProjectID
				tx.Model(&bom).Update("project_id", parentBOM.ProjectID)
			}
			if parentBOM.BatchID != nil {
				bom.BatchID = parentBOM.BatchID
				tx.Model(&bom).Update("batch_id", parentBOM.BatchID)
			}
		}

		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCT_BOM_CREATED",
				AggregateType: "bom",
				AggregateID:   bomID,
				UserID:        &in.UserID,
				EventData:     bom,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		if s.audit != nil {
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom",
				EntityID:   bomID,
				Action:     "create",
				ChangedBy:  in.UserID,
				BomScope:   model.BOMScopeProduct,
				ProjectID:  bom.ProjectID,
				BatchID:    bom.BatchID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return &bom, nil
}

// CreateBOMInheritance 创建BOM继承关系
func (s *Service) CreateBOMInheritance(ctx context.Context, in CreateBOMInheritanceInput) (*model.BOMInheritance, error) {
	// 验证父BOM存在
	var parentBOM model.BOM
	if err := s.db.WithContext(ctx).First(&parentBOM, "id = ?", in.ParentBOMID).Error; err != nil {
		return nil, fmt.Errorf("父BOM不存在")
	}

	// 验证子BOM存在
	var childBOM model.BOM
	if err := s.db.WithContext(ctx).First(&childBOM, "id = ?", in.ChildBOMID).Error; err != nil {
		return nil, fmt.Errorf("子BOM不存在")
	}

	inheritanceType := in.InheritanceType
	if inheritanceType == "" {
		inheritanceType = "full"
	}

	inheritance := model.BOMInheritance{
		ID:              model.NewUUID(),
		ParentBOMID:     in.ParentBOMID,
		ChildBOMID:      in.ChildBOMID,
		InheritanceType: inheritanceType,
		OverrideRules:   in.OverrideRules,
	}

	if err := s.db.WithContext(ctx).Create(&inheritance).Error; err != nil {
		return nil, err
	}

	if s.trace != nil {
		if err := s.trace.Record(ctx, trace.RecordInput{
			EventType:     "BOM_INHERITANCE_CREATED",
			AggregateType: "bom",
			AggregateID:   in.ChildBOMID,
			UserID:        &in.UserID,
			EventData:     inheritance,
		}); err != nil {
			return nil, fmt.Errorf("记录追溯事件失败: %w", err)
		}
	}

	s.invalidateProductionCache(ctx)
	return &inheritance, nil
}

// CreateBOMAssembly 创建BOM组装关系
func (s *Service) CreateBOMAssembly(ctx context.Context, in CreateBOMAssemblyInput) (*model.BOMAssembly, error) {
	// 验证组装BOM存在
	var assemblyBOM model.BOM
	if err := s.db.WithContext(ctx).First(&assemblyBOM, "id = ?", in.AssemblyBOMID).Error; err != nil {
		return nil, fmt.Errorf("组装BOM不存在")
	}

	// 验证组件BOM存在
	var componentBOM model.BOM
	if err := s.db.WithContext(ctx).First(&componentBOM, "id = ?", in.ComponentBOMID).Error; err != nil {
		return nil, fmt.Errorf("组件BOM不存在")
	}

	quantity := in.Quantity
	if quantity <= 0 {
		quantity = 1
	}

	assembly := model.BOMAssembly{
		ID:             model.NewUUID(),
		AssemblyBOMID:  in.AssemblyBOMID,
		ComponentBOMID: in.ComponentBOMID,
		Quantity:       quantity,
		SortOrder:      in.SortOrder,
		Remark:         in.Remark,
	}

	if err := s.db.WithContext(ctx).Create(&assembly).Error; err != nil {
		return nil, err
	}

	if s.trace != nil {
		if err := s.trace.Record(ctx, trace.RecordInput{
			EventType:     "BOM_ASSEMBLY_CREATED",
			AggregateType: "bom",
			AggregateID:   in.AssemblyBOMID,
			UserID:        &in.UserID,
			EventData:     assembly,
		}); err != nil {
			return nil, fmt.Errorf("记录追溯事件失败: %w", err)
		}
	}

	s.invalidateProductionCache(ctx)
	return &assembly, nil
}

// CreateBOMOverride 创建BOM覆盖项
func (s *Service) CreateBOMOverride(ctx context.Context, in CreateBOMOverrideInput) (*model.BOMOverride, error) {
	// 验证子BOM存在
	var childBOM model.BOM
	if err := s.db.WithContext(ctx).First(&childBOM, "id = ?", in.ChildBOMID).Error; err != nil {
		return nil, fmt.Errorf("子BOM不存在")
	}

	// 验证父BOM物料行存在
	var parentItem model.BOMItem
	if err := s.db.WithContext(ctx).First(&parentItem, "id = ?", in.ParentItemID).Error; err != nil {
		return nil, fmt.Errorf("父BOM物料行不存在")
	}

	override := model.BOMOverride{
		ID:            model.NewUUID(),
		ChildBOMID:    in.ChildBOMID,
		ParentItemID:  in.ParentItemID,
		OverrideType:  in.OverrideType,
		NewMaterialID: in.NewMaterialID,
		NewQuantity:   in.NewQuantity,
		NewUnitPrice:  in.NewUnitPrice,
		NewRemark:     in.NewRemark,
		Reason:        in.Reason,
	}

	if err := s.db.WithContext(ctx).Create(&override).Error; err != nil {
		return nil, err
	}

	if s.trace != nil {
		if err := s.trace.Record(ctx, trace.RecordInput{
			EventType:     "BOM_OVERRIDE_CREATED",
			AggregateType: "bom",
			AggregateID:   in.ChildBOMID,
			UserID:        &in.UserID,
			EventData:     override,
		}); err != nil {
			return nil, fmt.Errorf("记录追溯事件失败: %w", err)
		}
	}

	s.invalidateProductionCache(ctx)
	return &override, nil
}

// ExpandBOM 展开BOM（合并继承+覆盖）
func (s *Service) ExpandBOM(ctx context.Context, bomID model.ID) (*ExpandedBOM, error) {
	// 获取BOM
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("BOM不存在")
		}
		return nil, err
	}

	// 递归获取所有父BOM的物料行
	allItems := make(map[string]*model.BOMItem)
	currentBOM := &bom

	for {
		// 获取当前BOM的物料行
		var items []model.BOMItem
		if err := s.db.WithContext(ctx).
			Preload("Material").
			Where("bom_id = ?", currentBOM.ID).
			Find(&items).Error; err != nil {
			return nil, err
		}

		// 合并物料行（子BOM覆盖父BOM）
		for i := range items {
			item := &items[i]
			key := string(item.MaterialID)
			if _, exists := allItems[key]; !exists {
				allItems[key] = item
			}
		}

		// 查找父BOM
		var inheritance model.BOMInheritance
		if err := s.db.WithContext(ctx).
			Where("child_bom_id = ?", currentBOM.ID).
			First(&inheritance).Error; err != nil {
			break // 没有父BOM，退出循环
		}

		var parentBOM model.BOM
		if err := s.db.WithContext(ctx).First(&parentBOM, "id = ?", inheritance.ParentBOMID).Error; err != nil {
			break
		}
		currentBOM = &parentBOM
	}

	// 应用覆盖规则
	var overrides []model.BOMOverride
	if err := s.db.WithContext(ctx).
		Preload("ParentItem").
		Where("child_bom_id = ?", bomID).
		Find(&overrides).Error; err != nil {
		return nil, err
	}

	for _, override := range overrides {
		if override.ParentItem == nil {
			continue
		}
		key := string(override.ParentItem.MaterialID)
		item, exists := allItems[key]
		if !exists {
			continue
		}

		switch override.OverrideType {
		case "replace":
			if override.NewMaterialID != nil {
				item.MaterialID = *override.NewMaterialID
			}
		case "modify":
			if override.NewQuantity != nil {
				item.Quantity = *override.NewQuantity
			}
			if override.NewUnitPrice != nil {
				item.UnitPrice = *override.NewUnitPrice
			}
		case "delete":
			delete(allItems, key)
		}
	}

	// 返回展开后的BOM
	result := &ExpandedBOM{
		BOM:   &bom,
		Items: make([]*model.BOMItem, 0, len(allItems)),
	}
	for _, item := range allItems {
		result.Items = append(result.Items, item)
	}

	return result, nil
}

// ListProjectBOMs 列出项目级BOM
func (s *Service) ListProjectBOMs(ctx context.Context, projectID model.ID, scope query.Scope) ([]model.BOM, error) {
	var boms []model.BOM
	dbq := s.db.WithContext(ctx).
		Where("bom_scope = ?", model.BOMScopeProject)

	// 如果传入了具体的projectID，则过滤
	if projectID != "" && projectID != "all" {
		dbq = dbq.Where("project_id = ?", projectID)
	}

	dbq = query.ApplyScope(dbq, scope)
	if err := dbq.Order("created_at DESC").Find(&boms).Error; err != nil {
		return nil, err
	}
	return boms, nil
}

// ListBatchBOMs 列出批次级BOM
func (s *Service) ListBatchBOMs(ctx context.Context, batchID model.ID, scope query.Scope) ([]model.BOM, error) {
	var boms []model.BOM
	dbq := s.db.WithContext(ctx).
		Where("bom_scope = ?", model.BOMScopeBatch)

	// 如果传入了具体的batchID，则过滤
	if batchID != "" && batchID != "all" {
		dbq = dbq.Where("batch_id = ?", batchID)
	}

	dbq = query.ApplyScope(dbq, scope)
	if err := dbq.Order("created_at DESC").Find(&boms).Error; err != nil {
		return nil, err
	}
	return boms, nil
}

// ListProductBOMs 列出产品级BOM
func (s *Service) ListProductBOMs(ctx context.Context, productID model.ID, scope query.Scope) ([]model.BOM, error) {
	var boms []model.BOM
	dbq := s.db.WithContext(ctx).
		Where("bom_scope = ?", model.BOMScopeProduct)

	// 如果传入了具体的productID，则过滤
	if productID != "" && productID != "all" {
		dbq = dbq.Where("product_id = ?", productID)
	}

	dbq = query.ApplyScope(dbq, scope)
	if err := dbq.Order("created_at DESC").Find(&boms).Error; err != nil {
		return nil, err
	}
	return boms, nil
}

// BOMPageResult 分页结果
type BOMPageResult struct {
	List     []model.BOM `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// ListProjectBOMsPaged 项目级BOM分页查询
func (s *Service) ListProjectBOMsPaged(ctx context.Context, projectID model.ID, scope query.Scope, page, pageSize int) (*BOMPageResult, error) {
	dbq := s.db.WithContext(ctx).Model(&model.BOM{}).Where("bom_scope = ?", model.BOMScopeProject)
	if projectID != "" && projectID != "all" {
		dbq = dbq.Where("project_id = ?", projectID)
	}
	dbq = query.ApplyScope(dbq, scope)

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var boms []model.BOM
	if err := dbq.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&boms).Error; err != nil {
		return nil, err
	}
	return &BOMPageResult{List: boms, Total: total, Page: page, PageSize: pageSize}, nil
}

// ListBatchBOMsPaged 批次级BOM分页查询
func (s *Service) ListBatchBOMsPaged(ctx context.Context, batchID model.ID, scope query.Scope, page, pageSize int) (*BOMPageResult, error) {
	dbq := s.db.WithContext(ctx).Model(&model.BOM{}).Where("bom_scope = ?", model.BOMScopeBatch)
	if batchID != "" && batchID != "all" {
		dbq = dbq.Where("batch_id = ?", batchID)
	}
	dbq = query.ApplyScope(dbq, scope)

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var boms []model.BOM
	if err := dbq.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&boms).Error; err != nil {
		return nil, err
	}
	return &BOMPageResult{List: boms, Total: total, Page: page, PageSize: pageSize}, nil
}

// ListProductBOMsPaged 产品级BOM分页查询
func (s *Service) ListProductBOMsPaged(ctx context.Context, productID model.ID, scope query.Scope, page, pageSize int) (*BOMPageResult, error) {
	dbq := s.db.WithContext(ctx).Model(&model.BOM{}).Where("bom_scope = ?", model.BOMScopeProduct)
	if productID != "" && productID != "all" {
		dbq = dbq.Where("product_id = ?", productID)
	}
	dbq = query.ApplyScope(dbq, scope)

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var boms []model.BOM
	if err := dbq.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&boms).Error; err != nil {
		return nil, err
	}
	return &BOMPageResult{List: boms, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetParentBOM 获取父BOM
func (s *Service) GetParentBOM(ctx context.Context, childBOMID model.ID) (*model.BOM, error) {
	var inheritance model.BOMInheritance
	if err := s.db.WithContext(ctx).
		Where("child_bom_id = ?", childBOMID).
		First(&inheritance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 没有父BOM
		}
		return nil, err
	}

	var parentBOM model.BOM
	if err := s.db.WithContext(ctx).First(&parentBOM, "id = ?", inheritance.ParentBOMID).Error; err != nil {
		return nil, err
	}
	return &parentBOM, nil
}

// ListChildBOMs 列出子BOM
func (s *Service) ListChildBOMs(ctx context.Context, parentBOMID model.ID) ([]model.BOM, error) {
	var inheritances []model.BOMInheritance
	if err := s.db.WithContext(ctx).
		Where("parent_bom_id = ?", parentBOMID).
		Find(&inheritances).Error; err != nil {
		return nil, err
	}

	var childBOMs []model.BOM
	for _, inh := range inheritances {
		var bom model.BOM
		if err := s.db.WithContext(ctx).First(&bom, "id = ?", inh.ChildBOMID).Error; err == nil {
			childBOMs = append(childBOMs, bom)
		}
	}
	return childBOMs, nil
}

// ListBOMOverrides 列出BOM覆盖项
func (s *Service) ListBOMOverrides(ctx context.Context, bomID model.ID) ([]model.BOMOverride, error) {
	var overrides []model.BOMOverride
	if err := s.db.WithContext(ctx).
		Preload("ParentItem").
		Where("child_bom_id = ?", bomID).
		Find(&overrides).Error; err != nil {
		return nil, err
	}
	return overrides, nil
}

// DeleteBOMInheritance 删除BOM继承关系
func (s *Service) DeleteBOMInheritance(ctx context.Context, id model.ID) error {
	var inheritance model.BOMInheritance
	if err := s.db.WithContext(ctx).First(&inheritance, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("继承关系不存在")
		}
		return err
	}

	if err := s.db.WithContext(ctx).Delete(&inheritance).Error; err != nil {
		return err
	}

	if s.audit != nil {
		_ = s.audit.RecordAudit(ctx, AuditLogInput{
			EntityType: "bom_inheritance",
			EntityID:   id,
			Action:     "delete",
			BomScope:   model.BOMScopeBatch,
		})
	}

	s.invalidateProductionCache(ctx)
	return nil
}

// DeleteBOMAssembly 删除BOM组装关系
func (s *Service) DeleteBOMAssembly(ctx context.Context, id model.ID) error {
	var assembly model.BOMAssembly
	if err := s.db.WithContext(ctx).First(&assembly, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("组装关系不存在")
		}
		return err
	}

	if err := s.db.WithContext(ctx).Delete(&assembly).Error; err != nil {
		return err
	}

	if s.audit != nil {
		_ = s.audit.RecordAudit(ctx, AuditLogInput{
			EntityType: "bom_assembly",
			EntityID:   id,
			Action:     "delete",
			BomScope:   model.BOMScopeBatch,
		})
	}

	s.invalidateProductionCache(ctx)
	return nil
}

// ListComponentBOMs 列出组件BOM
func (s *Service) ListComponentBOMs(ctx context.Context, assemblyBomID model.ID) ([]model.BOM, error) {
	var assemblies []model.BOMAssembly
	if err := s.db.WithContext(ctx).
		Where("assembly_bom_id = ?", assemblyBomID).
		Find(&assemblies).Error; err != nil {
		return nil, err
	}

	var componentBOMs []model.BOM
	for _, asm := range assemblies {
		var bom model.BOM
		if err := s.db.WithContext(ctx).First(&bom, "id = ?", asm.ComponentBOMID).Error; err == nil {
			componentBOMs = append(componentBOMs, bom)
		}
	}
	return componentBOMs, nil
}

// UpdateBOMOverride 更新BOM覆盖项
func (s *Service) UpdateBOMOverride(ctx context.Context, id model.ID, in UpdateBOMOverrideInput) (*model.BOMOverride, error) {
	var override model.BOMOverride
	if err := s.db.WithContext(ctx).First(&override, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("覆盖项不存在")
		}
		return nil, err
	}

	updates := map[string]interface{}{}
	if in.NewMaterialID != nil {
		updates["new_material_id"] = *in.NewMaterialID
	}
	if in.NewQuantity != nil {
		updates["new_quantity"] = *in.NewQuantity
	}
	if in.NewUnitPrice != nil {
		updates["new_unit_price"] = *in.NewUnitPrice
	}
	if in.NewRemark != "" {
		updates["new_remark"] = in.NewRemark
	}
	if in.Reason != "" {
		updates["reason"] = in.Reason
	}

	if len(updates) > 0 {
		if err := s.db.WithContext(ctx).Model(&override).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	if s.audit != nil {
		_ = s.audit.RecordAudit(ctx, AuditLogInput{
			EntityType: "bom_override",
			EntityID:   id,
			Action:     "update",
			BomScope:   model.BOMScopeProduct,
		})
	}

	s.invalidateProductionCache(ctx)
	return &override, nil
}

// DeleteBOMOverride 删除BOM覆盖项
func (s *Service) DeleteBOMOverride(ctx context.Context, id model.ID) error {
	var override model.BOMOverride
	if err := s.db.WithContext(ctx).First(&override, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("覆盖项不存在")
		}
		return err
	}

	if err := s.db.WithContext(ctx).Delete(&override).Error; err != nil {
		return err
	}

	if s.audit != nil {
		_ = s.audit.RecordAudit(ctx, AuditLogInput{
			EntityType: "bom_override",
			EntityID:   id,
			Action:     "delete",
			BomScope:   model.BOMScopeProduct,
		})
	}

	s.invalidateProductionCache(ctx)
	return nil
}

// =========================
// v2.1: 乐观锁 + 撤销/重做
// =========================

// LockInfo BOM 锁信息
type LockInfo struct {
	BOMID       string    `json:"bom_id"`
	LockVersion int       `json:"lock_version"`
	ServerTime  time.Time `json:"server_time"`
}

// ConflictDiff 冲突差异
type ConflictDiff struct {
	CurrentVersion int         `json:"current_version"`
	YourVersion    int         `json:"your_version"`
	Fields         []FieldDiff `json:"fields"`
	Items          []ItemDiff  `json:"items,omitempty"`
}

// FieldDiff 单字段差异
type FieldDiff struct {
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

// ItemDiff BOM 物料项差异
type ItemDiff struct {
	ItemID string      `json:"item_id"`
	Fields []FieldDiff `json:"fields"`
}

// ErrConcurrentModify 并发修改错误
var ErrConcurrentModify = errors.New("数据已被他人修改")

// GetLock 获取 BOM 当前锁版本
func (s *Service) GetLock(ctx context.Context, bomID model.ID) (*LockInfo, error) {
	var bom model.BOM
	if err := s.db.WithContext(ctx).Select("id", "lock_version").First(&bom, "id = ?", bomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &LockInfo{
		BOMID:       bom.ID.String(),
		LockVersion: bom.LockVersion,
		ServerTime:  time.Now(),
	}, nil
}

// ConflictResult 冲突检测结果
type ConflictResult struct {
	*ConflictDiff
	Conflict bool `json:"conflict"`
}

// CheckConflict 检测 BOM 是否发生并发修改
// expectedVersion 是客户端基于的版本号；expectedItems 是客户端最后一次拉取的物料项快照（可选）
func (s *Service) CheckConflict(ctx context.Context, bomID model.ID, expectedVersion int, expectedItems []model.BOMItem) (*ConflictResult, error) {
	lock, err := s.GetLock(ctx, bomID)
	if err != nil {
		return nil, err
	}
	result := &ConflictResult{Conflict: false}
	if lock.LockVersion != expectedVersion {
		result.Conflict = true
		result.ConflictDiff = &ConflictDiff{
			CurrentVersion: lock.LockVersion,
			YourVersion:    expectedVersion,
			Fields:         []FieldDiff{},
			Items:          []ItemDiff{},
		}
		if len(expectedItems) > 0 {
			expMap := make(map[string]model.BOMItem, len(expectedItems))
			for _, it := range expectedItems {
				expMap[it.ID.String()] = it
			}
			var current []model.BOMItem
			if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&current).Error; err != nil {
				return nil, err
			}
			curMap := make(map[string]model.BOMItem, len(current))
			for _, it := range current {
				curMap[it.ID.String()] = it
			}
			cmp := func(label string, exp, cur interface{}) (FieldDiff, bool) {
				if fmt.Sprintf("%v", exp) != fmt.Sprintf("%v", cur) {
					return FieldDiff{Field: label, Old: fmt.Sprintf("%v", exp), New: fmt.Sprintf("%v", cur)}, true
				}
				return FieldDiff{}, false
			}
			for id, exp := range expMap {
				cur, ok := curMap[id]
				if !ok {
					result.Items = append(result.Items, ItemDiff{
						ItemID: id,
						Fields: []FieldDiff{{Field: "_deleted", Old: "exists", New: "missing"}},
					})
					continue
				}
				var diffs []FieldDiff
				if d, ok := cmp("quantity", exp.Quantity, cur.Quantity); ok {
					diffs = append(diffs, d)
				}
				if d, ok := cmp("unit_price", exp.UnitPrice, cur.UnitPrice); ok {
					diffs = append(diffs, d)
				}
				if d, ok := cmp("position_no", exp.PositionNo, cur.PositionNo); ok {
					diffs = append(diffs, d)
				}
				if d, ok := cmp("lock_version", exp.LockVersion, cur.LockVersion); ok {
					diffs = append(diffs, d)
				}
				if len(diffs) > 0 {
					result.Items = append(result.Items, ItemDiff{ItemID: id, Fields: diffs})
				}
			}
			for id := range curMap {
				if _, ok := expMap[id]; !ok {
					result.Items = append(result.Items, ItemDiff{
						ItemID: id,
						Fields: []FieldDiff{{Field: "_created", Old: "missing", New: "exists"}},
					})
				}
			}
		}
	}
	return result, nil
}

// IncrementBOMLockVersion 增加 BOM 头 lock_version（用于 undo/redo 内部）
func (s *Service) IncrementBOMLockVersion(ctx context.Context, bomID model.ID) error {
	return s.db.WithContext(ctx).Model(&model.BOM{}).
		Where("id = ?", bomID).
		Update("lock_version", gorm.Expr("lock_version + 1")).Error
}

// UndoBOMEdit 撤销 BOM 上一次编辑
func (s *Service) UndoBOMEdit(ctx context.Context, bomID, userID model.ID) (*UndoOp, error) {
	undoSvc := s.GetUndo()
	op, ok := undoSvc.PopUndo(bomID.String(), userID.String())
	if !ok {
		return nil, fmt.Errorf("无可撤销的操作")
	}
	if err := s.applyUndoOpDB(ctx, op, "undo", userID); err != nil {
		undoSvc.Push(op)
		return nil, err
	}
	_ = s.IncrementBOMLockVersion(ctx, bomID)
	s.invalidateProductionCache(ctx)
	return &op, nil
}

// RedoBOMEdit 重做 BOM 上一次被撤销的编辑
func (s *Service) RedoBOMEdit(ctx context.Context, bomID, userID model.ID) (*UndoOp, error) {
	undoSvc := s.GetUndo()
	op, ok := undoSvc.PopRedo(bomID.String(), userID.String())
	if !ok {
		return nil, fmt.Errorf("无可重做的操作")
	}
	if err := s.applyUndoOpDB(ctx, op, "redo", userID); err != nil {
		undoSvc.Push(op)
		return nil, err
	}
	_ = s.IncrementBOMLockVersion(ctx, bomID)
	s.invalidateProductionCache(ctx)
	return &op, nil
}

// applyUndoOpDB 将 op 反向应用到 DB；direction = "undo" 表示撤销，="redo" 表示重做
func (s *Service) applyUndoOpDB(ctx context.Context, op UndoOp, direction string, userID model.ID) error {
	var toApply string
	if direction == "undo" {
		toApply = op.OldValue
	} else {
		toApply = op.NewValue
	}

	switch op.EntityType {
	case UndoEntityBOMItem:
		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if direction == "undo" && op.Action == UndoOpCreate {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMItem{}).Error
			}
			if direction == "redo" && op.Action == UndoOpDelete {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMItem{}).Error
			}
			if direction == "undo" && op.Action == UndoOpDelete {
				return s.restoreBOMItemFromJSON(ctx, tx, op.EntityID, op.OldValue)
			}
			if direction == "redo" && op.Action == UndoOpCreate {
				return s.restoreBOMItemFromJSON(ctx, tx, op.EntityID, op.NewValue)
			}
			if toApply == "" {
				return fmt.Errorf("op %s 缺少目标值", direction)
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(toApply), &payload); err != nil {
				return fmt.Errorf("op JSON 解析失败: %w", err)
			}
			payload["updated_at"] = time.Now()
			if err := tx.Model(&model.BOMItem{}).Where("id = ?", op.EntityID).Updates(payload).Error; err != nil {
				return err
			}
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: string(op.EntityType),
				EntityID:   model.ID(op.EntityID),
				Action:     direction,
				ChangedBy:  userID,
			})
			return nil
		})
	case UndoEntityBOM:
		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if direction == "undo" && op.Action == UndoOpDelete {
				return fmt.Errorf("BOM 头删除操作不可撤销")
			}
			if toApply == "" {
				return fmt.Errorf("op %s 缺少目标值", direction)
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(toApply), &payload); err != nil {
				return fmt.Errorf("op JSON 解析失败: %w", err)
			}
			payload["lock_version"] = gorm.Expr("lock_version + 1")
			payload["updated_at"] = time.Now()
			if err := tx.Model(&model.BOM{}).Where("id = ?", op.EntityID).Updates(payload).Error; err != nil {
				return err
			}
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom",
				EntityID:   model.ID(op.EntityID),
				Action:     direction,
				ChangedBy:  userID,
			})
			return nil
		})
	case UndoEntityBOMSub:
		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if direction == "undo" && op.Action == UndoOpCreate {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMSubsystem{}).Error
			}
			if direction == "redo" && op.Action == UndoOpDelete {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMSubsystem{}).Error
			}
			if direction == "undo" && op.Action == UndoOpDelete {
				return s.restoreBOMSubsystemFromJSON(ctx, tx, op.EntityID, op.OldValue)
			}
			if direction == "redo" && op.Action == UndoOpCreate {
				return s.restoreBOMSubsystemFromJSON(ctx, tx, op.EntityID, op.NewValue)
			}
			if toApply == "" {
				return fmt.Errorf("op %s 缺少目标值", direction)
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(toApply), &payload); err != nil {
				return fmt.Errorf("op JSON 解析失败: %w", err)
			}
			payload["lock_version"] = gorm.Expr("lock_version + 1")
			payload["updated_at"] = time.Now()
			if err := tx.Model(&model.BOMSubsystem{}).Where("id = ?", op.EntityID).Updates(payload).Error; err != nil {
				return err
			}
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom_subsystem",
				EntityID:   model.ID(op.EntityID),
				Action:     direction,
				ChangedBy:  userID,
			})
			return nil
		})
	case UndoEntityBOMSubst:
		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if direction == "undo" && op.Action == UndoOpCreate {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMItemSubstitute{}).Error
			}
			if direction == "redo" && op.Action == UndoOpDelete {
				return tx.Where("id = ?", op.EntityID).Delete(&model.BOMItemSubstitute{}).Error
			}
			if direction == "undo" && op.Action == UndoOpDelete {
				return s.restoreBOMSubstituteFromJSON(ctx, tx, op.EntityID, op.OldValue)
			}
			if direction == "redo" && op.Action == UndoOpCreate {
				return s.restoreBOMSubstituteFromJSON(ctx, tx, op.EntityID, op.NewValue)
			}
			if toApply == "" {
				return fmt.Errorf("op %s 缺少目标值", direction)
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(toApply), &payload); err != nil {
				return fmt.Errorf("op JSON 解析失败: %w", err)
			}
			payload["lock_version"] = gorm.Expr("lock_version + 1")
			payload["updated_at"] = time.Now()
			if err := tx.Model(&model.BOMItemSubstitute{}).Where("id = ?", op.EntityID).Updates(payload).Error; err != nil {
				return err
			}
			_ = s.audit.RecordAudit(ctx, AuditLogInput{
				EntityType: "bom_item_substitute",
				EntityID:   model.ID(op.EntityID),
				Action:     direction,
				ChangedBy:  userID,
			})
			return nil
		})
	default:
		return fmt.Errorf("暂不支持撤销实体类型: %s", op.EntityType)
	}
}

// restoreBOMSubsystemFromJSON 从 JSON 字符串恢复 BOM 子系统
func (s *Service) restoreBOMSubsystemFromJSON(ctx context.Context, tx *gorm.DB, id, jsonVal string) error {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(jsonVal), &payload); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}
	ss := model.BOMSubsystem{ID: model.ID(id)}
	if v, ok := payload["bom_id"]; ok {
		ss.BOMID = model.NewID(fmt.Sprintf("%v", v))
	}
	if v, ok := payload["code"]; ok {
		ss.Code = fmt.Sprintf("%v", v)
	}
	if v, ok := payload["name"]; ok {
		ss.Name = fmt.Sprintf("%v", v)
	}
	if v, ok := payload["sort_order"]; ok {
		if i, err := strconv.Atoi(fmt.Sprintf("%v", v)); err == nil {
			ss.SortOrder = i
		}
	}
	if v, ok := payload["remark"]; ok {
		ss.Remark = fmt.Sprintf("%v", v)
	}
	ss.CreatedAt = time.Now()
	ss.UpdatedAt = time.Now()
	return tx.Create(&ss).Error
}

// restoreBOMSubstituteFromJSON 从 JSON 字符串恢复 BOM 替代料
func (s *Service) restoreBOMSubstituteFromJSON(ctx context.Context, tx *gorm.DB, id, jsonVal string) error {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(jsonVal), &payload); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}
	sub := model.BOMItemSubstitute{ID: model.ID(id)}
	if v, ok := payload["bom_item_id"]; ok {
		sub.BOMItemID = model.NewID(fmt.Sprintf("%v", v))
	}
	if v, ok := payload["material_id"]; ok {
		sub.MaterialID = model.NewID(fmt.Sprintf("%v", v))
	}
	if v, ok := payload["priority"]; ok {
		if i, err := strconv.Atoi(fmt.Sprintf("%v", v)); err == nil {
			sub.Priority = i
		}
	}
	if v, ok := payload["remark"]; ok {
		sub.Remark = fmt.Sprintf("%v", v)
	}
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = time.Now()
	return tx.Create(&sub).Error
}

// restoreBOMItemFromJSON 从 JSON 字符串恢复 BOM 物料项
func (s *Service) restoreBOMItemFromJSON(ctx context.Context, tx *gorm.DB, id, jsonVal string) error {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(jsonVal), &payload); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}
	item := model.BOMItem{ID: model.ID(id)}
	// 恢复 bom_id：undo/redo 都必须保留原始 BOM 归属，否则 NOT NULL 约束失败
	if v, ok := payload["bom_id"]; ok && fmt.Sprintf("%v", v) != "" {
		item.BOMID = model.NewID(fmt.Sprintf("%v", v))
	}
	if v, ok := payload["material_id"]; ok {
		item.MaterialID = model.NewID(fmt.Sprintf("%v", v))
	}
	if v, ok := payload["quantity"]; ok {
		if f, err := strconv.ParseFloat(fmt.Sprintf("%v", v), 64); err == nil {
			item.Quantity = round2(f)
		}
	}
	if v, ok := payload["unit_price"]; ok {
		if f, err := strconv.ParseFloat(fmt.Sprintf("%v", v), 64); err == nil {
			item.UnitPrice = round2(f)
		}
	}
	if v, ok := payload["position_no"]; ok {
		item.PositionNo = fmt.Sprintf("%v", v)
	}
	if v, ok := payload["unit"]; ok {
		item.Unit = fmt.Sprintf("%v", v)
	}
	if v, ok := payload["level"]; ok {
		if n, err := strconv.Atoi(fmt.Sprintf("%v", v)); err == nil {
			item.Level = n
		}
	}
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	return tx.Create(&item).Error
}

// round2 保留两位小数（项目硬约束）
func round2(f float64) float64 {
	return math.Round(f*100) / 100
}

// =========================
// v2.1: BOM 另存为模板
// =========================

// SaveAsTemplateInput 另存为模板输入
type SaveAsTemplateInput struct {
	BOMID        model.ID
	Name         string
	Code         string
	Description  string
	IndustryType string
	Tags         string
	UserID       model.ID
}

// SaveAsTemplate 把当前 BOM（含物料项+子系统）另存为模板
func (s *Service) SaveAsTemplate(ctx context.Context, in SaveAsTemplateInput) (*model.BOMConfigTemplate, error) {
	if in.Name == "" || in.Code == "" {
		return nil, fmt.Errorf("模板名称与编码不能为空")
	}
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", in.BOMID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("BOM 不存在")
		}
		return nil, err
	}
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", in.BOMID).Find(&items).Error; err != nil {
		return nil, err
	}
	var subsystems []model.BOMSubsystem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", in.BOMID).Find(&subsystems).Error; err != nil {
		return nil, err
	}
	type ItemSnapshot struct {
		MaterialID string  `json:"material_id"`
		ItemNo     string  `json:"item_no"`
		Quantity   float64 `json:"quantity"`
		Unit       string  `json:"unit"`
		UnitPrice  float64 `json:"unit_price"`
		PositionNo string  `json:"position_no"`
		IsKeyPart  bool    `json:"is_key_part"`
		SortOrder  int     `json:"sort_order"`
	}
	type SubsystemSnapshot struct {
		Code      string `json:"code"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
		Remark    string `json:"remark"`
	}
	type TemplatePayload struct {
		Items      []ItemSnapshot       `json:"items"`
		Subsystems []SubsystemSnapshot  `json:"subsystems"`
		Version    string               `json:"version"`
		Remark     string               `json:"remark"`
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SortOrder != items[j].SortOrder {
			return items[i].SortOrder < items[j].SortOrder
		}
		return items[i].ItemNo < items[j].ItemNo
	})
	itemSnaps := make([]ItemSnapshot, 0, len(items))
	for _, it := range items {
		itemSnaps = append(itemSnaps, ItemSnapshot{
			MaterialID: string(it.MaterialID),
			ItemNo:     it.ItemNo,
			Quantity:   round2(it.Quantity),
			Unit:       it.Unit,
			UnitPrice:  round2(it.UnitPrice),
			PositionNo: it.PositionNo,
			IsKeyPart:  it.IsKeyPart,
			SortOrder:  it.SortOrder,
		})
	}
	subSnaps := make([]SubsystemSnapshot, 0, len(subsystems))
	for _, ss := range subsystems {
		subSnaps = append(subSnaps, SubsystemSnapshot{
			Code: ss.Code, Name: ss.Name, SortOrder: ss.SortOrder, Remark: ss.Remark,
		})
	}
	payload := TemplatePayload{
		Items: itemSnaps, Subsystems: subSnaps,
		Version: bom.Version, Remark: bom.Remark,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化模板数据失败: %w", err)
	}
	tpl := model.BOMConfigTemplate{
		ID:           model.NewUUID(),
		Name:         in.Name,
		Code:         in.Code,
		Description:  in.Description,
		IndustryType: in.IndustryType,
		Scope:        bom.BomScope,
		TemplateData: payloadBytes,
		IsActive:     true,
		UsageCount:   0,
		Tags:         in.Tags,
		Version:      "1.0",
		CreatedBy:    &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&tpl).Error; err != nil {
		return nil, fmt.Errorf("创建模板失败: %w", err)
	}
	_ = s.audit.RecordAudit(ctx, AuditLogInput{
		EntityType: "config_template",
		EntityID:   tpl.ID,
		Action:     "create",
		ChangedBy:  in.UserID,
		BomScope:   bom.BomScope,
	})
	return &tpl, nil
}
