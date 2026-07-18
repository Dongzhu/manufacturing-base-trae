package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BindingService 模板绑定规则服务
// 设计目标: 一次解析 → 返回最佳模板 (template_id + template_source + rule snapshot)
type BindingService struct {
	db *gorm.DB
}

func NewBindingService(db *gorm.DB) *BindingService {
	return &BindingService{db: db}
}

type BindingInput struct {
	EntityType     string `json:"entity_type" binding:"required"`
	BindingScope   string `json:"binding_scope"` // default / status / category / project / custom
	ScopeValue     string `json:"scope_value"`
	TemplateID     string `json:"template_id" binding:"required"`
	TemplateSource string `json:"template_source"` // custom/quality, 默认 custom
	Priority       int    `json:"priority"`
	IsActive       *bool  `json:"is_active"`
	Remark         string `json:"remark"`
}

// ListBindings 按 entity_type/active 过滤
func (s *BindingService) ListBindings(ctx context.Context, entityType string, onlyActive bool) ([]model.TemplateBinding, error) {
	q := s.db.WithContext(ctx).Model(&model.TemplateBinding{})
	if entityType != "" {
		q = q.Where("entity_type = ?", entityType)
	}
	if onlyActive {
		q = q.Where("is_active = ?", true)
	}
	var out []model.TemplateBinding
	if err := q.Order("priority DESC, created_at DESC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (s *BindingService) GetBinding(ctx context.Context, id model.ID) (*model.TemplateBinding, error) {
	var b model.TemplateBinding
	if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (s *BindingService) CreateBinding(ctx context.Context, in BindingInput, operator *model.ID) (*model.TemplateBinding, error) {
	if in.TemplateSource == "" {
		in.TemplateSource = SourceCustom
	}
	if in.BindingScope == "" {
		in.BindingScope = "default"
	}
	if in.Priority == 0 {
		in.Priority = 100
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	b := &model.TemplateBinding{
		ID:             model.NewUUID(),
		EntityType:     in.EntityType,
		BindingScope:   in.BindingScope,
		ScopeValue:     in.ScopeValue,
		TemplateID:     model.NewID(in.TemplateID),
		TemplateSource: in.TemplateSource,
		Priority:       in.Priority,
		IsActive:       active,
		Remark:         in.Remark,
		CreatedBy:      operator,
	}
	if err := s.db.WithContext(ctx).Create(b).Error; err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BindingService) UpdateBinding(ctx context.Context, id model.ID, in BindingInput) (*model.TemplateBinding, error) {
	b, err := s.GetBinding(ctx, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.BindingScope != "" {
		updates["binding_scope"] = in.BindingScope
	}
	updates["scope_value"] = in.ScopeValue
	if in.TemplateID != "" {
		updates["template_id"] = in.TemplateID
	}
	if in.TemplateSource != "" {
		updates["template_source"] = in.TemplateSource
	}
	if in.Priority != 0 {
		updates["priority"] = in.Priority
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if err := s.db.WithContext(ctx).Model(b).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetBinding(ctx, id)
}

func (s *BindingService) DeleteBinding(ctx context.Context, id model.ID) error {
	res := s.db.WithContext(ctx).Delete(&model.TemplateBinding{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return res.Error
}

// ResolveResult 解析结果
type ResolveResult struct {
	TemplateID     model.ID `json:"template_id"`
	TemplateSource string   `json:"template_source"`
	BindingID      *model.ID `json:"binding_id"`
	BindingScope   string   `json:"binding_scope"`
	ScopeValue     string   `json:"scope_value"`
	RuleSnapshot   string   `json:"rule_snapshot"` // 调试用: 描述本次匹配命中的规则
	FromFallback   bool     `json:"from_fallback"` // 是否从 is_default 兜底
}

// ResolveBinding 多条件匹配: entity_type + (status / category / project / custom) → 命中唯一最佳 binding
// 优先级: custom > project > category > status > default
// 同 scope 内按 priority DESC 取首条
// 全部不命中时回退到 custom_templates.is_default=true
func (s *BindingService) ResolveBinding(ctx context.Context, entityType string, bizCtx map[string]interface{}) (*ResolveResult, error) {
	if entityType == "" {
		return nil, errors.New("entity_type 必填")
	}
	// 先规范化 entityType (支持 legacy keys)
	canonical, _ := s.ResolveEntityKey(ctx, entityType)
	if canonical != "" {
		entityType = canonical
	}

	var bindings []model.TemplateBinding
	if err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_active = ?", entityType, true).
		Order("priority DESC").
		Find(&bindings).Error; err != nil {
		return nil, err
	}

	// 尝试多 scope 匹配
	scopeOrder := []string{"custom", "project", "category", "status", "default"}
	for _, scope := range scopeOrder {
		matched := filterByScope(bindings, scope, bizCtx)
		if len(matched) > 0 {
			// 已是 priority DESC 排序
			b := matched[0]
			snap := fmt.Sprintf("scope=%s, value=%s, priority=%d", b.BindingScope, b.ScopeValue, b.Priority)
			return &ResolveResult{
				TemplateID:     b.TemplateID,
				TemplateSource: b.TemplateSource,
				BindingID:      &b.ID,
				BindingScope:   b.BindingScope,
				ScopeValue:     b.ScopeValue,
				RuleSnapshot:   snap,
				FromFallback:   false,
			}, nil
		}
	}

	// 回退: custom_templates.is_default=true AND status=active AND entity_type=?
	var tpl model.CustomTemplate
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_default = ? AND status = ?", entityType, true, StatusActive).
		Order("version DESC").
		First(&tpl).Error
	if err == nil {
		return &ResolveResult{
			TemplateID:     tpl.ID,
			TemplateSource: SourceCustom,
			BindingScope:   "default",
			RuleSnapshot:   "is_default fallback",
			FromFallback:   true,
		}, nil
	}
	// 再次降级: 任意 is_default
	if err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_default = ?", entityType, true).
		Order("version DESC").
		First(&tpl).Error; err == nil {
		return &ResolveResult{
			TemplateID:     tpl.ID,
			TemplateSource: SourceCustom,
			BindingScope:   "default",
			RuleSnapshot:   "is_default legacy fallback",
			FromFallback:   true,
		}, nil
	}
	return nil, ErrNotFound
}

// filterByScope 按 scope + bizCtx 过滤
func filterByScope(bindings []model.TemplateBinding, scope string, bizCtx map[string]interface{}) []model.TemplateBinding {
	var matched []model.TemplateBinding
	for _, b := range bindings {
		if b.BindingScope != scope {
			continue
		}
		if scope == "default" {
			// default 永远命中
			matched = append(matched, b)
			continue
		}
		// 其他 scope: 比对 scope_value 与 bizCtx
		if matchScopeValue(b.ScopeValue, bizCtx) {
			matched = append(matched, b)
		}
	}
	// 稳定排序: priority DESC
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].Priority > matched[j].Priority
	})
	return matched
}

// matchScopeValue scope_value 格式: "key1=val1,key2=val2" 或 JSON {"key1":"val1"}
// 全部 key 都与 bizCtx 一致才命中
func matchScopeValue(scopeValue string, bizCtx map[string]interface{}) bool {
	if scopeValue == "" {
		return false
	}
	scopeValue = strings.TrimSpace(scopeValue)
	rules := map[string]string{}
	// 尝试 JSON
	if strings.HasPrefix(scopeValue, "{") {
		if err := json.Unmarshal([]byte(scopeValue), &rules); err == nil {
			return allRulesMatch(rules, bizCtx)
		}
	}
	// 尝试 k=v,k=v
	for _, pair := range strings.Split(scopeValue, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}
		rules[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	return allRulesMatch(rules, bizCtx)
}

func allRulesMatch(rules map[string]string, bizCtx map[string]interface{}) bool {
	if len(rules) == 0 {
		return false
	}
	for k, expected := range rules {
		actual := fmt.Sprintf("%v", bizCtx[k])
		if actual != expected {
			return false
		}
	}
	return true
}
