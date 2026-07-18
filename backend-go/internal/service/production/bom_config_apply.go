package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// =========================
// v3.1 组态模板应用 + BOM 关系查询
// =========================

// ApplyConfigTemplateResult 应用结果
type ApplyConfigTemplateResult struct {
	TemplateID    string                 `json:"template_id"`
	BaseBOMID     string                 `json:"base_bom_id"`
	AppliedRules  int                    `json:"applied_rules"`
	UpdatedItems  int                    `json:"updated_items"`
	AddedItems    int                    `json:"added_items"`
	RemovedItems  int                    `json:"removed_items"`
	NewVersion    string                 `json:"new_version"`
	ChangeSummary map[string]interface{} `json:"change_summary"`
}

// ApplyConfigTemplate 应用组态模板到 BOM
// 规则类型：
//  - condition: 基于条件决定是否添加/删除/修改物料
//  - formula: 对现有物料字段应用公式（如 quantity * 1.2）
//  - reference: 引用其他 BOM 的物料行
//  - calculation: 多物料联动计算（如总重量 = 数量 * 单重）
func (s *Service) ApplyConfigTemplate(ctx context.Context, templateID, baseBOMID model.ID, params map[string]interface{}, userID model.ID) (*ApplyConfigTemplateResult, error) {
	var tpl model.BOMConfigTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", templateID).Error; err != nil {
		return nil, fmt.Errorf("模板不存在: %w", err)
	}

	var rules []model.BOMConfigRule
	if err := s.db.WithContext(ctx).Where("template_id = ? AND is_active = ?", templateID, true).Order("priority ASC").Find(&rules).Error; err != nil {
		return nil, err
	}

	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", baseBOMID).Error; err != nil {
		return nil, fmt.Errorf("基础BOM不存在: %w", err)
	}

	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", baseBOMID).Find(&items).Error; err != nil {
		return nil, err
	}

	result := &ApplyConfigTemplateResult{
		TemplateID:   templateID.String(),
		BaseBOMID:    baseBOMID.String(),
		NewVersion:   nextVersion(bom.Version),
		ChangeSummary: map[string]interface{}{},
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 应用 formula 规则
		for i := range items {
			for _, rule := range rules {
				if rule.RuleType == "formula" && rule.TargetField == "quantity" {
					items[i].Quantity = applyFormula(rule.Formula, items[i].Quantity, params)
				}
				if rule.RuleType == "calculation" && rule.TargetField != "" {
					// 简单字段映射：calc 后字段值写入 items[i]
					items[i].UnitPrice = applyFormula(rule.Formula, items[i].UnitPrice, params)
				}
			}
		}
		// 2. 写回
		for i := range items {
			if err := tx.Save(&items[i]).Error; err != nil {
				return err
			}
		}
		result.UpdatedItems = len(items)
		result.AppliedRules = len(rules)

		// 3. 应用 condition/action 规则（添加物料）
		for _, rule := range rules {
			if rule.RuleType != "condition" {
				continue
			}
			var action struct {
				Type     string  `json:"type"`
				Material string  `json:"material"`
				Qty      float64 `json:"qty"`
			}
			if len(rule.Action) > 0 {
				_ = json.Unmarshal(rule.Action, &action)
			}
			if action.Type == "add_item" && action.Material != "" {
				newItem := model.BOMItem{
					ID:         model.NewUUID(),
					BOMID:      baseBOMID,
					MaterialID: model.ID(action.Material),
					Quantity:   action.Qty,
					Unit:       "pcs",
					CreatedAt:  time.Now(),
				}
				if err := tx.Create(&newItem).Error; err != nil {
					return err
				}
				result.AddedItems++
			}
		}

		// 4. 更新 BOM 版本号
		bom.Version = result.NewVersion
		if err := tx.Save(&bom).Error; err != nil {
			return err
		}

		// 5. 写变更通知
		summaryJSON, _ := json.Marshal(map[string]interface{}{
			"applied_rules": result.AppliedRules,
			"updated_items": result.UpdatedItems,
			"added_items":   result.AddedItems,
			"new_version":   result.NewVersion,
		})
		notif := model.BOMChangeNotification{
			ID:         model.NewUUID(),
			BOMID:      baseBOMID,
			BOMScope:   bom.BomScope,
			ChangeType: "config_template_applied",
			Severity:   "info",
			Status:     "pending",
			NewValue:   summaryJSON,
			ChangedBy:  &userID,
		}
		return tx.Create(&notif).Error
	})
	if err != nil {
		return nil, err
	}
	s.InvalidateAllBOMCache(ctx)
	return result, nil
}

// nextVersion 计算下一版本号（1.0 → 1.1）
func nextVersion(current string) string {
	if current == "" {
		return "1.1"
	}
	var major, minor int
	_, err := fmt.Sscanf(current, "%d.%d", &major, &minor)
	if err != nil {
		return current + ".1"
	}
	minor++
	return fmt.Sprintf("%d.%d", major, minor)
}

// applyFormula 简单公式求值：支持 "base_qty * <f>" 与 "base_qty * <f> + <f>"
func applyFormula(formula string, base float64, params map[string]interface{}) float64 {
	if formula == "" {
		return base
	}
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
	return base*mult + offset
}

// BOMRelations BOM 关系（统一返回继承/组装/覆盖）
type BOMRelations struct {
	BomID       string                  `json:"bom_id"`
	Inheritances []model.BOMInheritance  `json:"inheritances"`
	Assemblies  []model.BOMAssembly     `json:"assemblies"`
	Overrides   []model.BOMOverride     `json:"overrides"`
	Parents     []model.BOMInheritance  `json:"parents"`     // 父级 BOM
	Components  []model.BOMAssembly     `json:"components"`  // 组件 BOM
}

// ListBOMRelations 列出 BOM 的全部关系
func (s *Service) ListBOMRelations(ctx context.Context, bomID model.ID) (*BOMRelations, error) {
	rel := &BOMRelations{
		BomID:        bomID.String(),
		Inheritances: []model.BOMInheritance{},
		Assemblies:   []model.BOMAssembly{},
		Overrides:    []model.BOMOverride{},
		Parents:      []model.BOMInheritance{},
		Components:   []model.BOMAssembly{},
	}
	// 作为父
	s.db.WithContext(ctx).Where("parent_bom_id = ?", bomID).Find(&rel.Inheritances)
	// 作为子
	s.db.WithContext(ctx).Where("child_bom_id = ?", bomID).Find(&rel.Parents)
	// 作为组装
	s.db.WithContext(ctx).Where("assembly_bom_id = ?", bomID).Find(&rel.Assemblies)
	// 作为组件
	s.db.WithContext(ctx).Where("component_bom_id = ?", bomID).Find(&rel.Components)
	// 覆盖
	s.db.WithContext(ctx).Where("child_bom_id = ?", bomID).Find(&rel.Overrides)
	return rel, nil
}

// ErrInvalidConfigTemplate 错误：组态模板参数无效
var ErrInvalidConfigTemplate = errors.New("组态模板参数无效")
