package production

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
)

// =========================
// BOM V2 缓存键与工具
// =========================

const (
	BOMCacheTTLShort = 30 * time.Second
	BOMCacheTTLLong  = 5 * time.Minute
)

// CachedBOMList 三级 BOM 列表缓存辅助
func (s *Service) ListProjectBOMsCached(ctx context.Context, projectID model.ID) ([]model.BOM, error) {
	key := fmt.Sprintf("bom:list:project:%s", projectID)
	if s.cache == nil {
		return s.listProjectBOMsDB(ctx, projectID)
	}
	var result []model.BOM
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		var list []model.BOM
		if err := s.db.WithContext(ctx).Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, projectID).Order("created_at DESC").Find(&list).Error; err != nil {
			return nil, err
		}
		return json.Marshal(list)
	})
	return result, err
}

func (s *Service) listProjectBOMsDB(ctx context.Context, projectID model.ID) ([]model.BOM, error) {
	var boms []model.BOM
	if err := s.db.WithContext(ctx).Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, projectID).Order("created_at DESC").Find(&boms).Error; err != nil {
		return nil, err
	}
	return boms, nil
}

// CachedBOMTree 缓存 BOM 树
func (s *Service) CachedBOMTree(ctx context.Context, bomID model.ID) ([]BomTreeNode, error) {
	key := fmt.Sprintf("bom:tree:%s", bomID)
	if s.cache == nil {
		return s.GetBOMTree(ctx, bomID)
	}
	var result []BomTreeNode
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		tree, err := s.GetBOMTree(ctx, bomID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(tree)
	})
	return result, err
}

// CachedValidationResult 缓存校验结果
func (s *Service) CachedValidationResult(ctx context.Context, bomID model.ID) (*ValidationResultJSON, error) {
	key := fmt.Sprintf("bom:validate:%s", bomID)
	if s.cache == nil {
		return s.runValidationDB(ctx, bomID)
	}
	var result ValidationResultJSON
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLShort, func() ([]byte, error) {
		r, err := s.runValidationDB(ctx, bomID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	return &result, err
}

type ValidationResultJSON struct {
	BOMID    string             `json:"bom_id"`
	Issues   []ValidationIssue  `json:"issues"`
	Summary  map[string]int     `json:"summary"`
	HasError bool               `json:"has_error"`
}

func (s *Service) runValidationDB(ctx context.Context, bomID model.ID) (*ValidationResultJSON, error) {
	issues, err := s.ValidateBOM(ctx, bomID)
	if err != nil {
		return nil, err
	}
	hasError := false
	errCount, warnCount, infoCount := 0, 0, 0
	for _, i := range issues {
		switch i.Severity {
		case "error":
			errCount++
			hasError = true
		case "warning":
			warnCount++
		case "info":
			infoCount++
		}
	}
	summary := map[string]int{
		"error":   errCount,
		"warning": warnCount,
		"info":    infoCount,
	}
	return &ValidationResultJSON{
		BOMID:    bomID.String(),
		Issues:   issues,
		Summary:  summary,
		HasError: hasError,
	}, nil
}

// InvalidateBOMCache 失效指定 BOM 相关缓存
func (s *Service) InvalidateBOMCache(ctx context.Context, bomID model.ID) {
	if s.cache == nil {
		return
	}
	// 失效通用 production 缓存 + BOM 前缀
	s.cache.InvalidatePrefixes(ctx, cachekeys.ProductionInvalidate()...)
	s.cache.InvalidatePrefixes(ctx,
		fmt.Sprintf("bom:tree:%s", bomID),
		fmt.Sprintf("bom:validate:%s", bomID),
		fmt.Sprintf("bom:list:project:%s", bomID),
		fmt.Sprintf("bom:list:batch:%s", bomID),
		fmt.Sprintf("bom:list:product:%s", bomID),
	)
}

// InvalidateAllBOMCache 批量失效（用于同步引擎执行后）
func (s *Service) InvalidateAllBOMCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, "bom:tree:", "bom:validate:", "bom:list:", cachekeys.Prefix+"list:boms:")
}

// CachedBOMVersions 缓存版本列表（v3.1）
func (s *Service) CachedBOMVersions(ctx context.Context, bomID model.ID) ([]BOMVersionInfo, error) {
	key := fmt.Sprintf("bom:versions:%s", bomID)
	if s.cache == nil {
		return s.ListBOMVersions(ctx, bomID)
	}
	var result []BOMVersionInfo
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		list, err := s.ListBOMVersions(ctx, bomID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(list)
	})
	return result, err
}

// CachedSubstituteSuggestions 缓存替代件推荐（v3.1）
func (s *Service) CachedSubstituteSuggestions(ctx context.Context, materialID model.ID, qty float64) ([]SubstituteSuggestion, error) {
	key := fmt.Sprintf("bom:subs:suggest:%s:%.2f", materialID, qty)
	if s.cache == nil {
		return s.SuggestSubstitutes(ctx, materialID, qty)
	}
	var result []SubstituteSuggestion
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		list, err := s.SuggestSubstitutes(ctx, materialID, qty)
		if err != nil {
			return nil, err
		}
		return json.Marshal(list)
	})
	return result, err
}

// CachedOptimization 缓存 BOM 优化建议（v3.1）
func (s *Service) CachedOptimization(ctx context.Context, bomID model.ID) ([]OptimizationSuggestion, error) {
	key := fmt.Sprintf("bom:optimize:%s", bomID)
	if s.cache == nil {
		return s.OptimizeBOM(ctx, bomID)
	}
	var result []OptimizationSuggestion
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		list, err := s.OptimizeBOM(ctx, bomID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(list)
	})
	return result, err
}

// CachedBOMRelations 缓存 BOM 关系（v3.1）
func (s *Service) CachedBOMRelations(ctx context.Context, bomID model.ID) (*BOMRelations, error) {
	key := fmt.Sprintf("bom:relations:%s", bomID)
	if s.cache == nil {
		return s.ListBOMRelations(ctx, bomID)
	}
	var result BOMRelations
	err := s.cache.GetJSON(ctx, key, &result, BOMCacheTTLLong, func() ([]byte, error) {
		rels, err := s.ListBOMRelations(ctx, bomID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(rels)
	})
	return &result, err
}

// InvalidateBOMExtended 失效 v3.1 缓存（版本/优化/关系/替代件）
func (s *Service) InvalidateBOMExtended(ctx context.Context, bomID model.ID, materialID model.ID) {
	if s.cache == nil {
		return
	}
	prefixes := []string{
		fmt.Sprintf("bom:versions:%s", bomID),
		fmt.Sprintf("bom:optimize:%s", bomID),
		fmt.Sprintf("bom:relations:%s", bomID),
		fmt.Sprintf("bom:tree:%s", bomID),
	}
	if !materialID.IsEmpty() {
		prefixes = append(prefixes, fmt.Sprintf("bom:subs:suggest:%s:", materialID))
	}
	s.cache.InvalidatePrefixes(ctx, prefixes...)
}

// 引入 cache 包以保持依赖清晰
var _ = cache.TTLList
