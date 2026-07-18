package production

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// =========================
// BOM 替代件管理服务（v3.1）
// =========================

// SubstituteSuggestion 替代件推荐
type SubstituteSuggestion struct {
	MaterialID    string  `json:"material_id"`
	MaterialCode  string  `json:"material_code"`
	MaterialName  string  `json:"material_name"`
	Spec          string  `json:"spec"`
	Unit          string  `json:"unit"`
	UnitPrice     float64 `json:"unit_price"`
	AvailableStock float64 `json:"available_stock"`
	MatchScore    float64 `json:"match_score"`  // 0-100 综合匹配分
	Reason        string  `json:"reason"`
	Priority      int     `json:"priority"`
}

// ListItemSubstitutes 列出某 BOMItem 的所有替代件
func (s *Service) ListItemSubstitutes(ctx context.Context, itemID model.ID) ([]model.BOMItemSubstitute, error) {
	var subs []model.BOMItemSubstitute
	if err := s.db.WithContext(ctx).
		Where("bom_item_id = ?", itemID).
		Order("priority ASC").
		Find(&subs).Error; err != nil {
		return nil, err
	}
	return subs, nil
}

// AddItemSubstitute 添加替代件
func (s *Service) AddItemSubstitute(ctx context.Context, itemID, materialID model.ID, priority int, ratio float64, remark string) (*model.BOMItemSubstitute, error) {
	if itemID == "" || materialID == "" {
		return nil, errors.New("item_id 与 material_id 必填")
	}
	sub := &model.BOMItemSubstitute{
		ID:        model.NewUUID(),
		BOMItemID: itemID,
		MaterialID: materialID,
		Priority:  priority,
		Remark:    remark,
		CreatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(sub).Error; err != nil {
		return nil, err
	}
	// 更新 BOMItem.substitute_count
	_ = s.db.WithContext(ctx).Model(&model.BOMItem{}).
		Where("id = ?", itemID).
		UpdateColumn("substitute_count", gorm.Expr("substitute_count + 1")).
		Error
	return sub, nil
}

// RemoveItemSubstitute 移除替代件
func (s *Service) RemoveItemSubstitute(ctx context.Context, subID model.ID) error {
	var sub model.BOMItemSubstitute
	if err := s.db.WithContext(ctx).First(&sub, "id = ?", subID).Error; err != nil {
		return err
	}
	if err := s.db.WithContext(ctx).Delete(&sub).Error; err != nil {
		return err
	}
	_ = s.db.WithContext(ctx).Model(&model.BOMItem{}).
		Where("id = ?", sub.BOMItemID).
		UpdateColumn("substitute_count", gorm.Expr("GREATEST(substitute_count - 1, 0)")).
		Error
	// 失效替代件推荐缓存（基于物料）
	s.InvalidateBOMExtended(ctx, model.ID(""), sub.MaterialID)
	return nil
}

// SuggestSubstitutes 基于库存+单价启发式推荐替代件
// 规则：
//  1. 同物料分类（category 一致）→ +30 分
//  2. 单位价格 ≤ 原件 1.2 倍 → +20 分
//  3. 库存 ≥ 需求量 → +30 分
//  4. 规格相似（spec 前缀匹配）→ +20 分
func (s *Service) SuggestSubstitutes(ctx context.Context, materialID model.ID, requiredQty float64) ([]SubstituteSuggestion, error) {
	var original model.Material
	if err := s.db.WithContext(ctx).First(&original, "id = ?", materialID).Error; err != nil {
		return nil, fmt.Errorf("物料不存在: %w", err)
	}

	// 找同类候选物料
	var candidates []model.Material
	q := s.db.WithContext(ctx).Where("id <> ?", materialID)
	if original.Category != "" {
		q = q.Where("category = ?", original.Category)
	} else {
		// 无 category 时取所有，最多 200 个
		q = q.Limit(200)
	}
	if err := q.Find(&candidates).Error; err != nil {
		return nil, err
	}

	// 加载库存
	invIdx := make(map[string]float64)
	if len(candidates) > 0 {
		ids := make([]string, 0, len(candidates))
		for _, m := range candidates {
			ids = append(ids, m.ID.String())
		}
		var invs []model.Inventory
		if err := s.db.WithContext(ctx).Where("material_id IN ?", ids).Find(&invs).Error; err == nil {
			for _, inv := range invs {
				invIdx[inv.MaterialID.String()] += inv.Quantity
			}
		}
	}

	suggestions := make([]SubstituteSuggestion, 0, len(candidates))
	for _, c := range candidates {
		score := 0.0
		reasons := []string{}

		// 同分类
		if c.Category == original.Category && c.Category != "" {
			score += 30
			reasons = append(reasons, "同分类")
		}
		// 单价匹配（≤1.2 倍）
		if original.UnitPrice > 0 {
			ratio := c.UnitPrice / original.UnitPrice
			if ratio <= 1.2 && ratio > 0 {
				score += 20
				if ratio < 1.0 {
					score += 5
					reasons = append(reasons, "单价更低")
				}
			} else if ratio > 2.0 {
				score -= 10
			}
		}
		// 库存充足
		stock := invIdx[c.ID.String()]
		if stock >= requiredQty && requiredQty > 0 {
			score += 30
			reasons = append(reasons, fmt.Sprintf("库存%.0f满足需求", stock))
		} else if stock > 0 {
			score += 10
		}
		// 规格相似
		if original.Spec != "" && c.Spec != "" && len(original.Spec) >= 3 && len(c.Spec) >= 3 {
			if original.Spec[:3] == c.Spec[:3] {
				score += 20
				reasons = append(reasons, "规格前缀匹配")
			}
		}
		if score < 20 {
			continue // 过滤低分候选
		}
		if score > 100 {
			score = 100
		}
		reason := "启发式匹配"
		if len(reasons) > 0 {
			reason = ""
			for i, r := range reasons {
				if i > 0 {
					reason += "；"
				}
				reason += r
			}
		}
		suggestions = append(suggestions, SubstituteSuggestion{
			MaterialID:     c.ID.String(),
			MaterialCode:   c.Code,
			MaterialName:   c.Name,
			Spec:           c.Spec,
			Unit:           c.Unit,
			UnitPrice:      c.UnitPrice,
			AvailableStock: stock,
			MatchScore:     score,
			Reason:         reason,
			Priority:       int(100 - score),
		})
	}
	// 按 score 降序
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].MatchScore > suggestions[i].MatchScore {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
	return suggestions, nil
}
