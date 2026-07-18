package template

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"gorm.io/gorm"
)

// BindingRender 业务对象 → 模板的完整渲染链路
// 流程: ResolveBinding → LoadData → Get template → RenderAdvanced → 写历史
type BindingRender struct {
	db       *gorm.DB
	binding  *BindingService
	loader   *DataLoader
	template *Service
}

func NewBindingRender(db *gorm.DB, b *BindingService, l *DataLoader, t *Service) *BindingRender {
	return &BindingRender{db: db, binding: b, loader: l, template: t}
}

// RenderResult 渲染结果
type RenderResult struct {
	HTML           string    `json:"html"`
	EntityType     string    `json:"entity_type"`
	EntityID       string    `json:"entity_id"`
	TemplateID     string    `json:"template_id"`
	TemplateName   string    `json:"template_name"`
	TemplateSource string    `json:"template_source"`
	BindingID      string    `json:"binding_id"`
	RuleSnapshot   string    `json:"rule_snapshot"`
	FromFallback   bool      `json:"from_fallback"`
	GeneratedAt    time.Time `json:"generated_at"`
}

// PreviewByBinding 预览(不写历史)
func (br *BindingRender) PreviewByBinding(ctx context.Context, entityType, entityID string, bizCtx map[string]interface{}) (*RenderResult, error) {
	return br.render(ctx, entityType, entityID, bizCtx, false, nil)
}

// GenerateByBinding 生成(写历史, 可选 PDF)
func (br *BindingRender) GenerateByBinding(ctx context.Context, entityType, entityID string, bizCtx map[string]interface{}, operatorUser *model.ID) (*RenderResult, error) {
	return br.render(ctx, entityType, entityID, bizCtx, true, operatorUser)
}

func (br *BindingRender) render(ctx context.Context, entityType, entityID string, bizCtx map[string]interface{}, persist bool, operatorUser *model.ID) (*RenderResult, error) {
	// 1) 解析 binding
	resolved, err := br.binding.ResolveBinding(ctx, entityType, bizCtx)
	if err != nil {
		return nil, fmt.Errorf("解析模板绑定失败: %w", err)
	}

	// 2) 加载业务数据
	data, err := br.loader.Load(ctx, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("加载业务数据失败: %w", err)
	}
	// 把 bizCtx 注入到 data (供模板使用)
	for k, v := range bizCtx {
		if _, exists := data[k]; !exists {
			data[k] = v
		}
	}

	// 3) 取模板内容
	var html string
	var templateName string
	if resolved.TemplateSource == SourceQuality {
		// 质检模板走 HTMLTemplate 字段
		var qt model.QualityTemplate
		if err := br.db.WithContext(ctx).First(&qt, "id = ?", resolved.TemplateID).Error; err != nil {
			return nil, fmt.Errorf("质检模板不存在: %w", err)
		}
		templateName = qt.TemplateName
		html, err = RenderContent(qt.HTMLTemplate, data)
		if err != nil {
			return nil, err
		}
	} else {
		// 自定义模板
		ct, err := br.template.Get(ctx, resolved.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("自定义模板不存在: %w", err)
		}
		templateName = ct.TemplateName
		html, err = RenderContent(ct.Content, data)
		if err != nil {
			return nil, err
		}
	}

	now := time.Now()
	result := &RenderResult{
		HTML:           html,
		EntityType:     entityType,
		EntityID:       entityID,
		TemplateID:     string(resolved.TemplateID),
		TemplateName:   templateName,
		TemplateSource: resolved.TemplateSource,
		BindingID:      stringOrEmpty(resolved.BindingID),
		RuleSnapshot:   resolved.RuleSnapshot,
		FromFallback:   resolved.FromFallback,
		GeneratedAt:    now,
	}

	if persist {
		// 写 business_object_reports 历史
		rec := &model.BusinessObjectReport{
			ID:             model.NewUUID(),
			EntityType:     entityType,
			EntityID:       model.NewID(entityID),
			TemplateID:     &resolved.TemplateID,
			TemplateSource: resolved.TemplateSource,
			Format:         "html",
			GeneratedBy:    operatorUser,
			GeneratedAt:    now,
		}
		if resolved.BindingID != nil {
			rec.BindingID = resolved.BindingID
		}
		rec.BindingRule = resolved.RuleSnapshot
		rec.GeneratedBy = operatorUser
		dberr.LogWarn("template binding_render create report record",
			br.db.WithContext(ctx).Create(rec).Error)
	}
	return result, nil
}

// ListReports 列出某业务对象的报告历史
func (br *BindingRender) ListReports(ctx context.Context, entityType, entityID string, limit int) ([]model.BusinessObjectReport, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var out []model.BusinessObjectReport
	if err := br.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("generated_at DESC").
		Limit(limit).
		Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func stringOrEmpty(id *model.ID) string {
	if id == nil {
		return ""
	}
	return string(*id)
}

// 防止 errors 引用未使用
var _ = errors.New
