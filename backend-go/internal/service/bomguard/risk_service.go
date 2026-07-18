package bomguard

import (
	"context"
	"sync"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// RiskService
type RiskService struct {
	db *gorm.DB

	mu    sync.RWMutex
	cache map[string]model.BOMGuardRiskRule
}

// NewRiskService
func NewRiskService(db *gorm.DB) *RiskService {
	return &RiskService{db: db, cache: make(map[string]model.BOMGuardRiskRule)}
}

// LoadFromDB
func (s *RiskService) LoadFromDB(ctx context.Context) error {
	var rules []model.BOMGuardRiskRule
	if err := s.db.WithContext(ctx).Find(&rules).Error; err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]model.BOMGuardRiskRule, len(rules))
	for _, r := range rules {
		s.cache[ruleKey(r.Action, r.BOMScope)] = r
	}
	return nil
}

// Evaluate
func (s *RiskService) Evaluate(action, scope string) (string, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if r, ok := s.cache[ruleKey(action, scope)]; ok {
		return r.RiskLevel, r.RequiredLevels
	}
	if r, ok := s.cache[ruleKey(action, "*")]; ok {
		return r.RiskLevel, r.RequiredLevels
	}
	return model.BOMGuardRiskHigh, 3
}

// Match
func (s *RiskService) Match(action, scope string) (model.BOMGuardRiskRule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r, ok := s.cache[ruleKey(action, scope)]; ok {
		return r, true
	}
	if r, ok := s.cache[ruleKey(action, "*")]; ok {
		return r, true
	}
	return model.BOMGuardRiskRule{}, false
}

// ListAll
func (s *RiskService) ListAll(ctx context.Context) ([]model.BOMGuardRiskRule, error) {
	var rules []model.BOMGuardRiskRule
	err := s.db.WithContext(ctx).Order("action, bom_scope").Find(&rules).Error
	return rules, err
}

// Upsert
func (s *RiskService) Upsert(ctx context.Context, r model.BOMGuardRiskRule) error {
	if r.ID == "" {
		r.ID = string(model.NewUUID())
	}
	err := s.db.WithContext(ctx).Save(&r).Error
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cache[ruleKey(r.Action, r.BOMScope)] = r
	s.mu.Unlock()
	return nil
}

func ruleKey(action, scope string) string {
	return action + "|" + scope
}
