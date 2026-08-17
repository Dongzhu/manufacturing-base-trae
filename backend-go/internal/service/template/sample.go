package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// SampleService 报告模板样例工作台
type SampleService struct {
	db *gorm.DB
}

func NewSampleService(db *gorm.DB) *SampleService {
	return &SampleService{db: db}
}

// ====================== 样例 CRUD ======================

type SampleListFilter struct {
	TemplateID string
	BindingID  string
	Status     string
	Source     string
	Search     string
	Page       int
	PageSize   int
}

func (s *SampleService) List(ctx context.Context, f SampleListFilter) ([]model.ReportTemplateSample, int64, error) {
	tx := s.db.WithContext(ctx).Model(&model.ReportTemplateSample{}).Where("deleted_at IS NULL")
	if f.TemplateID != "" {
		tx = tx.Where("template_id = ?", f.TemplateID)
	}
	if f.BindingID != "" {
		tx = tx.Where("binding_id = ?", f.BindingID)
	}
	if f.Status != "" {
		tx = tx.Where("status = ?", f.Status)
	}
	if f.Source != "" {
		tx = tx.Where("source = ?", f.Source)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		tx = tx.Where("sample_name LIKE ? OR sample_code LIKE ? OR description LIKE ?", like, like, like)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	var rows []model.ReportTemplateSample
	if err := tx.Order("updated_at DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *SampleService) Get(ctx context.Context, id string) (*model.ReportTemplateSample, error) {
	var row model.ReportTemplateSample
	if err := s.db.WithContext(ctx).First(&row, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("样例不存在")
		}
		return nil, err
	}
	return &row, nil
}

func (s *SampleService) GetByCode(ctx context.Context, code string) (*model.ReportTemplateSample, error) {
	var row model.ReportTemplateSample
	if err := s.db.WithContext(ctx).First(&row, "sample_code = ? AND deleted_at IS NULL", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("样例不存在")
		}
		return nil, err
	}
	return &row, nil
}

type SampleInput struct {
	TemplateID       string             `json:"template_id" binding:"required"`
	BindingID        *string            `json:"binding_id"`
	SampleCode       string             `json:"sample_code" binding:"required"`
	SampleName       string             `json:"sample_name" binding:"required"`
	Description      string             `json:"description"`
	ContentOverride  string             `json:"content_override"`
	CSSOverride      string             `json:"css_override"`
	StyleOverride    map[string]any     `json:"style_override"`
	VariableOverride map[string]any     `json:"variable_override"`
	Status           string             `json:"status"`
	Source           string             `json:"source"`
	SourceRef        *string            `json:"source_ref"`
	Fields           []SampleFieldInput `json:"fields"`
	Bindings         []SampleBindingInput `json:"bindings"`
	FromPresetID     *string            `json:"from_preset_id"`
}

type SampleFieldInput struct {
	FieldKey     string         `json:"field_key" binding:"required"`
	FieldLabel   string         `json:"field_label" binding:"required"`
	FieldType    string         `json:"field_type"`
	DefaultValue string         `json:"default_value"`
	IsRequired   bool           `json:"is_required"`
	IsCustom     bool           `json:"is_custom"`
	Validation   map[string]any `json:"validation"`
	Placeholder  string         `json:"placeholder"`
	HelpText     string         `json:"help_text"`
	GroupName    string         `json:"group_name"`
	SortOrder    int            `json:"sort_order"`
	Formula      string         `json:"formula"`
}

type SampleBindingInput struct {
	FieldKey     string         `json:"field_key"`
	FieldID      string         `json:"field_id"`
	DataSourceID string         `json:"data_source_id" binding:"required"`
	SourcePath   string         `json:"source_path"`
	TargetPath   string         `json:"target_path"`
	Transform    string         `json:"transform"`
	TriggerField string         `json:"trigger_field"`
	Parameters   map[string]any `json:"parameters"`
	Priority     int            `json:"priority"`
	Overwrite    bool           `json:"overwrite"`
	BindingType  string         `json:"binding_type"`
}

func (s *SampleService) validateTemplateExists(ctx context.Context, id string) error {
	var tpl model.CustomTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("关联模板不存在")
		}
		return err
	}
	return nil
}

func (s *SampleService) existsByCode(ctx context.Context, code string) bool {
	var c int64
	s.db.WithContext(ctx).Model(&model.ReportTemplateSample{}).
		Where("sample_code = ? AND deleted_at IS NULL", code).Count(&c)
	return c > 0
}

func (s *SampleService) fieldExists(ctx context.Context, scope, refID, fieldKey string) bool {
	var c int64
	tx := s.db.WithContext(ctx).Model(&model.ReportTemplateField{}).Where("field_key = ? AND deleted_at IS NULL", fieldKey)
	if scope == "sample" {
		tx = tx.Where("sample_id = ?", refID)
	} else {
		tx = tx.Where("template_id = ?", refID)
	}
	tx.Count(&c)
	return c > 0
}

func (s *SampleService) dataSourceCodeExists(ctx context.Context, code string) bool {
	var c int64
	s.db.WithContext(ctx).Model(&model.ReportFieldDataSource{}).
		Where("source_code = ? AND deleted_at IS NULL", code).Count(&c)
	return c > 0
}

func (s *SampleService) createFieldsTx(tx *gorm.DB, sampleID string, fields []SampleFieldInput) error {
	for _, f := range fields {
		row := &model.ReportTemplateField{
			ID:           uuid.NewString(),
			SampleID:     ptrStr(sampleID),
			FieldKey:     f.FieldKey,
			FieldLabel:   f.FieldLabel,
			FieldType:    sampleDefaultStr(f.FieldType, "string"),
			DefaultValue: f.DefaultValue,
			IsRequired:   f.IsRequired,
			IsCustom:     f.IsCustom,
			Validation:   toJSONMap(f.Validation),
			Placeholder:  f.Placeholder,
			HelpText:     f.HelpText,
			GroupName:    sampleDefaultStr(f.GroupName, "默认"),
			SortOrder:    f.SortOrder,
			Formula:      f.Formula,
		}
		if err := tx.Create(row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *SampleService) createBindingsTx(tx *gorm.DB, sampleID string, bindings []SampleBindingInput) error {
	var frows []model.ReportTemplateField
	if err := tx.Where("sample_id = ? AND deleted_at IS NULL", sampleID).Find(&frows).Error; err != nil {
		return err
	}
	keyToID := map[string]string{}
	for _, f := range frows {
		keyToID[f.FieldKey] = f.ID
	}
	for _, b := range bindings {
		fid := b.FieldID
		if fid == "" {
			fid = keyToID[b.FieldKey]
		}
		if fid == "" {
			continue
		}
		row := &model.ReportFieldBinding{
			ID:           uuid.NewString(),
			FieldID:      fid,
			DataSourceID: b.DataSourceID,
			BindingType:  sampleDefaultStr(b.BindingType, "auto"),
			SourcePath:   b.SourcePath,
			TargetPath:   sampleDefaultStr(b.TargetPath, "$"),
			Transform:    b.Transform,
			TriggerField: b.TriggerField,
			Parameters:   toJSONMap(b.Parameters),
			Priority:     defaultInt(b.Priority, 100),
			Overwrite:    b.Overwrite,
		}
		if err := tx.Create(row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *SampleService) recordRevision(ctx context.Context, sample *model.ReportTemplateSample, changeType, summary, operator string) {
	s.recordRevisionWithDiff(ctx, sample, changeType, summary, nil, operator)
}

func (s *SampleService) recordRevisionWithDiff(ctx context.Context, sample *model.ReportTemplateSample, changeType, summary string, diff []map[string]any, operator string) {
	snap := map[string]any{
		"sample": map[string]any{
			"sample_code":      sample.SampleCode,
			"sample_name":      sample.SampleName,
			"content_override": sample.ContentOverride,
			"css_override":     sample.CSSOverride,
			"style_override":   sample.StyleOverride,
			"revision":         sample.Revision,
			"status":           sample.Status,
		},
	}
	diffJSON := model.JSONMap{}
	if diff != nil {
		diffJSON["operations"] = diff
	}
	rev := &model.ReportSampleRevision{
		ID:            uuid.NewString(),
		SampleID:      sample.ID,
		Revision:      sample.Revision,
		Diff:          diffJSON,
		Snapshot:      snap,
		ChangeSummary: summary,
		ChangeType:    changeType,
		ChangedBy:     ptrStr(operator),
		ChangedAt:     time.Now(),
	}
	s.db.WithContext(ctx).Create(rev)
}

func (s *SampleService) Create(ctx context.Context, in SampleInput, operator string) (*model.ReportTemplateSample, error) {
	if err := s.validateTemplateExists(ctx, in.TemplateID); err != nil {
		return nil, err
	}
	if s.existsByCode(ctx, in.SampleCode) {
		return nil, errors.New("样例编号已存在")
	}
	row := &model.ReportTemplateSample{
		ID:               uuid.NewString(),
		TemplateID:       in.TemplateID,
		BindingID:        in.BindingID,
		SampleCode:       in.SampleCode,
		SampleName:       in.SampleName,
		Description:      in.Description,
		ContentOverride:  in.ContentOverride,
		CSSOverride:      in.CSSOverride,
		StyleOverride:    toJSONMap(in.StyleOverride),
		VariableOverride: toJSONMap(in.VariableOverride),
		Version:          1,
		Revision:         1,
		Status:           sampleDefaultStr(in.Status, "draft"),
		Source:           sampleDefaultStr(in.Source, "user"),
		SourceRef:        in.SourceRef,
		CreatedBy:        ptrStr(operator),
		UpdatedBy:        ptrStr(operator),
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(row).Error; err != nil {
			return err
		}
		if len(in.Fields) > 0 {
			if err := s.createFieldsTx(tx, row.ID, in.Fields); err != nil {
				return err
			}
		}
		if len(in.Bindings) > 0 {
			if err := s.createBindingsTx(tx, row.ID, in.Bindings); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.recordRevision(ctx, row, "create", "创建样例", operator)
	return row, nil
}

func (s *SampleService) Update(ctx context.Context, id string, in SampleInput, operator string) (*model.ReportTemplateSample, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	_, _ = json.Marshal(existing)
	existing.SampleName = or(in.SampleName, existing.SampleName)
	existing.Description = in.Description
	existing.ContentOverride = in.ContentOverride
	existing.CSSOverride = in.CSSOverride
	existing.StyleOverride = toJSONMap(in.StyleOverride)
	existing.VariableOverride = toJSONMap(in.VariableOverride)
	if in.Status != "" {
		existing.Status = in.Status
	}
	existing.UpdatedBy = ptrStr(operator)
	existing.Revision++
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(existing).Error; err != nil {
			return err
		}
		if in.Fields != nil {
			if err := tx.Model(&model.ReportTemplateField{}).
				Where("sample_id = ?", id).
				Update("deleted_at", time.Now()).Error; err != nil {
				return err
			}
			if err := s.createFieldsTx(tx, id, in.Fields); err != nil {
				return err
			}
		}
		if in.Bindings != nil {
			if err := tx.Model(&model.ReportFieldBinding{}).
				Where("field_id IN ?", s.fieldIDsBySample(ctx, tx, id)).
				Update("deleted_at", time.Now()).Error; err != nil {
				return err
			}
			if err := s.createBindingsTx(tx, id, in.Bindings); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.recordRevision(ctx, existing, "edit", "更新样例", operator)
	return existing, nil
}

func (s *SampleService) fieldIDsBySample(ctx context.Context, tx *gorm.DB, sampleID string) []string {
	var fields []model.ReportTemplateField
	tx.Where("sample_id = ? AND deleted_at IS NULL", sampleID).Find(&fields)
	ids := make([]string, 0, len(fields))
	for _, f := range fields {
		ids = append(ids, f.ID)
	}
	if len(ids) == 0 {
		return []string{""}
	}
	return ids
}

// MicroAdjust 微调: 仅修改 content/css/style 任意子集
type MicroAdjustInput struct {
	ContentOverride *string        `json:"content_override"`
	CSSOverride     *string        `json:"css_override"`
	StyleOverride   map[string]any `json:"style_override"`
	ChangeSummary   string         `json:"change_summary"`
}

func (s *SampleService) MicroAdjust(ctx context.Context, id string, in MicroAdjustInput, operator string) (*model.ReportTemplateSample, error) {
	row, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	patch := []map[string]any{}
	if in.ContentOverride != nil && *in.ContentOverride != row.ContentOverride {
		patch = append(patch, map[string]any{"op": "replace", "path": "/content_override", "value": *in.ContentOverride})
		row.ContentOverride = *in.ContentOverride
	}
	if in.CSSOverride != nil && *in.CSSOverride != row.CSSOverride {
		patch = append(patch, map[string]any{"op": "replace", "path": "/css_override", "value": *in.CSSOverride})
		row.CSSOverride = *in.CSSOverride
	}
	if in.StyleOverride != nil {
		row.StyleOverride = toJSONMap(in.StyleOverride)
		patch = append(patch, map[string]any{"op": "replace", "path": "/style_override", "value": in.StyleOverride})
	}
	row.Revision++
	row.UpdatedBy = ptrStr(operator)
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return nil, err
	}
	s.recordRevisionWithDiff(ctx, row, "micro-adjust", in.ChangeSummary, patch, operator)
	return row, nil
}

func (s *SampleService) Delete(ctx context.Context, id string, operator string) error {
	row, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(row).Update("deleted_at", now).Error; err != nil {
		return err
	}
	s.recordRevisionWithDiff(ctx, row, "archive", "删除(软删)", nil, operator)
	return nil
}

func (s *SampleService) Clone(ctx context.Context, id string, newCode string, newName string, operator string) (*model.ReportTemplateSample, error) {
	src, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	clone := &model.ReportTemplateSample{
		ID:               uuid.NewString(),
		TemplateID:       src.TemplateID,
		BindingID:        src.BindingID,
		SampleCode:       newCode,
		SampleName:       newName,
		Description:      src.Description,
		ContentOverride:  src.ContentOverride,
		CSSOverride:      src.CSSOverride,
		StyleOverride:    src.StyleOverride,
		VariableOverride: src.VariableOverride,
		Version:          1,
		Revision:         1,
		Status:           "draft",
		Source:           "clone",
		SourceRef:        ptrStr(src.ID),
		CreatedBy:        ptrStr(operator),
		UpdatedBy:        ptrStr(operator),
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(clone).Error; err != nil {
			return err
		}
		var fields []model.ReportTemplateField
		if err := tx.Where("sample_id = ? AND deleted_at IS NULL", src.ID).Find(&fields).Error; err != nil {
			return err
		}
		old2New := map[string]string{}
		for _, f := range fields {
			newField := f
			newField.ID = uuid.NewString()
			newField.SampleID = &clone.ID
			newField.TemplateID = nil
			old2New[f.ID] = newField.ID
			if err := tx.Create(&newField).Error; err != nil {
				return err
			}
		}
		ids := make([]string, 0, len(fields))
		for _, f := range fields {
			ids = append(ids, f.ID)
		}
		var bindings []model.ReportFieldBinding
		if len(ids) > 0 {
			if err := tx.Where("field_id IN ? AND deleted_at IS NULL", ids).Find(&bindings).Error; err != nil {
				return err
			}
		}
		for _, b := range bindings {
			newB := b
			newB.ID = uuid.NewString()
			if n, ok := old2New[b.FieldID]; ok {
				newB.FieldID = n
			}
			if err := tx.Create(&newB).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.recordRevision(ctx, clone, "create", "克隆自 "+src.SampleCode, operator)
	return clone, nil
}

func (s *SampleService) Publish(ctx context.Context, id string, operator string) error {
	row, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if row.Status == "active" {
		return nil
	}
	if row.Status != "draft" {
		return errors.New("仅 draft 状态可发布")
	}
	row.Status = "active"
	row.UpdatedBy = ptrStr(operator)
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return err
	}
	s.recordRevisionWithDiff(ctx, row, "publish", "发布", nil, operator)
	return nil
}

func (s *SampleService) Archive(ctx context.Context, id string, operator string) error {
	row, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	row.Status = "archived"
	row.UpdatedBy = ptrStr(operator)
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return err
	}
	s.recordRevisionWithDiff(ctx, row, "archive", "归档", nil, operator)
	return nil
}

// ====================== 字段 ======================

func (s *SampleService) ListFieldsBySample(ctx context.Context, sampleID string) ([]model.ReportTemplateField, error) {
	var rows []model.ReportTemplateField
	if err := s.db.WithContext(ctx).
		Where("sample_id = ? AND deleted_at IS NULL", sampleID).
		Order("group_name, sort_order, field_key").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *SampleService) ListFieldsByTemplate(ctx context.Context, templateID string) ([]model.ReportTemplateField, error) {
	var rows []model.ReportTemplateField
	if err := s.db.WithContext(ctx).
		Where("template_id = ? AND deleted_at IS NULL", templateID).
		Order("group_name, sort_order, field_key").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

type AddFieldInput struct {
	FieldKey     string         `json:"field_key" binding:"required"`
	FieldLabel   string         `json:"field_label" binding:"required"`
	FieldType    string         `json:"field_type"`
	DefaultValue string         `json:"default_value"`
	IsRequired   bool           `json:"is_required"`
	IsCustom     bool           `json:"is_custom"`
	Validation   map[string]any `json:"validation"`
	Placeholder  string         `json:"placeholder"`
	HelpText     string         `json:"help_text"`
	GroupName    string         `json:"group_name"`
	SortOrder    int            `json:"sort_order"`
	Formula      string         `json:"formula"`
}

func (s *SampleService) AddField(ctx context.Context, sampleID string, in AddFieldInput, operator string) (*model.ReportTemplateField, error) {
	if _, err := s.Get(ctx, sampleID); err != nil {
		return nil, err
	}
	if s.fieldExists(ctx, "sample", sampleID, in.FieldKey) {
		return nil, errors.New("字段已存在")
	}
	row := &model.ReportTemplateField{
		ID:           uuid.NewString(),
		SampleID:     ptrStr(sampleID),
		FieldKey:     in.FieldKey,
		FieldLabel:   in.FieldLabel,
		FieldType:    sampleDefaultStr(in.FieldType, "string"),
		DefaultValue: in.DefaultValue,
		IsRequired:   in.IsRequired,
		IsCustom:     in.IsCustom,
		Validation:   toJSONMap(in.Validation),
		Placeholder:  in.Placeholder,
		HelpText:     in.HelpText,
		GroupName:    sampleDefaultStr(in.GroupName, "默认"),
		SortOrder:    in.SortOrder,
		Formula:      in.Formula,
	}
	if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func (s *SampleService) UpdateField(ctx context.Context, fieldID string, in AddFieldInput, operator string) (*model.ReportTemplateField, error) {
	var row model.ReportTemplateField
	if err := s.db.WithContext(ctx).First(&row, "id = ? AND deleted_at IS NULL", fieldID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("字段不存在")
		}
		return nil, err
	}
	row.FieldLabel = in.FieldLabel
	row.FieldType = sampleDefaultStr(in.FieldType, row.FieldType)
	row.DefaultValue = in.DefaultValue
	row.IsRequired = in.IsRequired
	row.Validation = toJSONMap(in.Validation)
	row.Placeholder = in.Placeholder
	row.HelpText = in.HelpText
	row.GroupName = sampleDefaultStr(in.GroupName, row.GroupName)
	row.SortOrder = in.SortOrder
	row.Formula = in.Formula
	if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *SampleService) DeleteField(ctx context.Context, fieldID string) error {
	if err := s.db.WithContext(ctx).Model(&model.ReportTemplateField{}).
		Where("id = ?", fieldID).
		Update("deleted_at", time.Now()).Error; err != nil {
		return err
	}
	if err := s.db.WithContext(ctx).Model(&model.ReportFieldBinding{}).
		Where("field_id = ?", fieldID).
		Update("deleted_at", time.Now()).Error; err != nil {
		return err
	}
	return nil
}

// ====================== 数据源 ======================

func (s *SampleService) ListDataSources(ctx context.Context, sourceType string, enabled *bool) ([]model.ReportFieldDataSource, error) {
	tx := s.db.WithContext(ctx).Model(&model.ReportFieldDataSource{}).Where("deleted_at IS NULL")
	if sourceType != "" {
		tx = tx.Where("source_type = ?", sourceType)
	}
	if enabled != nil {
		tx = tx.Where("enabled = ?", *enabled)
	}
	var rows []model.ReportFieldDataSource
	if err := tx.Order("source_type, source_code").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

type DataSourceInput struct {
	SourceCode      string         `json:"source_code" binding:"required"`
	SourceName      string         `json:"source_name" binding:"required"`
	Description     string         `json:"description"`
	SourceType      string         `json:"source_type" binding:"required"`
	Config          map[string]any `json:"config" binding:"required"`
	CacheTTLSeconds int            `json:"cache_ttl_seconds"`
	Enabled         *bool          `json:"enabled"`
}

func validSourceType(t string) bool {
	switch t {
	case "constant", "db_table", "db_query", "aggregate", "api":
		return true
	}
	return false
}

func (s *SampleService) CreateDataSource(ctx context.Context, in DataSourceInput, operator string) (*model.ReportFieldDataSource, error) {
	if !validSourceType(in.SourceType) {
		return nil, errors.New("不支持的数据源类型: " + in.SourceType)
	}
	if s.dataSourceCodeExists(ctx, in.SourceCode) {
		return nil, errors.New("数据源编码已存在")
	}
	en := true
	if in.Enabled != nil {
		en = *in.Enabled
	}
	row := &model.ReportFieldDataSource{
		ID:              uuid.NewString(),
		SourceCode:      in.SourceCode,
		SourceName:      in.SourceName,
		Description:     in.Description,
		SourceType:      in.SourceType,
		Config:          toJSONMap(in.Config),
		CacheTTLSeconds: in.CacheTTLSeconds,
		Enabled:         en,
		CreatedBy:       ptrStr(operator),
	}
	if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func (s *SampleService) UpdateDataSource(ctx context.Context, id string, in DataSourceInput, operator string) (*model.ReportFieldDataSource, error) {
	var row model.ReportFieldDataSource
	if err := s.db.WithContext(ctx).First(&row, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("数据源不存在")
		}
		return nil, err
	}
	row.SourceName = in.SourceName
	row.Description = in.Description
	row.Config = toJSONMap(in.Config)
	row.CacheTTLSeconds = in.CacheTTLSeconds
	if in.Enabled != nil {
		row.Enabled = *in.Enabled
	}
	if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *SampleService) DeleteDataSource(ctx context.Context, id string) error {
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.ReportFieldBinding{}).
		Where("data_source_id = ? AND deleted_at IS NULL", id).
		Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该数据源仍被字段使用,不可删除")
	}
	return s.db.WithContext(ctx).Model(&model.ReportFieldDataSource{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

func (s *SampleService) PreviewDataSource(ctx context.Context, id string, params map[string]any) (any, error) {
	var ds model.ReportFieldDataSource
	if err := s.db.WithContext(ctx).First(&ds, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		return nil, err
	}
	return s.executeDataSource(ctx, &ds, params)
}

// ====================== 绑定 ======================

func (s *SampleService) ListBindingsBySample(ctx context.Context, sampleID string) ([]model.ReportFieldBinding, error) {
	fields, err := s.ListFieldsBySample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return []model.ReportFieldBinding{}, nil
	}
	ids := make([]string, 0, len(fields))
	for _, f := range fields {
		ids = append(ids, f.ID)
	}
	var rows []model.ReportFieldBinding
	if err := s.db.WithContext(ctx).
		Where("field_id IN ? AND deleted_at IS NULL", ids).
		Order("priority DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *SampleService) ResolveBindings(ctx context.Context, sampleID string, params map[string]any) (map[string]any, error) {
	fields, err := s.ListFieldsBySample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	bindings, err := s.ListBindingsBySample(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	byField := map[string][]model.ReportFieldBinding{}
	for _, b := range bindings {
		byField[b.FieldID] = append(byField[b.FieldID], b)
	}
	result := map[string]any{}
	for _, f := range fields {
		if f.DefaultValue != "" {
			result[f.FieldKey] = f.DefaultValue
		}
		if f.FieldType == "formula" && f.Formula != "" {
			result[f.FieldKey] = evaluateFormula(f.Formula, result)
			continue
		}
		if bs, ok := byField[f.ID]; ok {
			for _, b := range bs {
				val, err := s.evaluateBinding(ctx, &b, params, result)
				if err != nil {
					continue
				}
				if b.Overwrite || result[f.FieldKey] == nil {
					result[f.FieldKey] = val
				}
			}
		}
	}
	return result, nil
}

func (s *SampleService) Preview(ctx context.Context, sampleID string, params map[string]any) (string, error) {
	sample, err := s.Get(ctx, sampleID)
	if err != nil {
		return "", err
	}
	var tpl model.CustomTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", sample.TemplateID).Error; err != nil {
		return "", errors.New("关联模板不存在")
	}
	data, err := s.ResolveBindings(ctx, sampleID, params)
	if err != nil {
		return "", err
	}
	merged := map[string]any{}
	for k, v := range data {
		merged[k] = v
	}
	for k, v := range params {
		merged[k] = v
	}
	content := sample.ContentOverride
	if content == "" {
		content = tpl.Content
	}
	return renderHTMLContent(content, merged, sample.CSSOverride)
}

// ====================== 历史 ======================

func (s *SampleService) ListRevisions(ctx context.Context, sampleID string) ([]model.ReportSampleRevision, error) {
	var rows []model.ReportSampleRevision
	if err := s.db.WithContext(ctx).
		Where("sample_id = ?", sampleID).
		Order("revision DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *SampleService) GetRevision(ctx context.Context, sampleID string, revision int) (*model.ReportSampleRevision, error) {
	var row model.ReportSampleRevision
	if err := s.db.WithContext(ctx).
		Where("sample_id = ? AND revision = ?", sampleID, revision).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("历史版本不存在")
		}
		return nil, err
	}
	return &row, nil
}

func (s *SampleService) Rollback(ctx context.Context, sampleID string, revision int, operator string) (*model.ReportTemplateSample, error) {
	rev, err := s.GetRevision(ctx, sampleID, revision)
	if err != nil {
		return nil, err
	}
	row, err := s.Get(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	snap, _ := rev.Snapshot["sample"].(map[string]any)
	if v, ok := snap["content_override"].(string); ok {
		row.ContentOverride = v
	}
	if v, ok := snap["css_override"].(string); ok {
		row.CSSOverride = v
	}
	if v, ok := snap["style_override"]; ok {
		row.StyleOverride = toJSONMap(toMap(v))
	}
	row.Revision++
	row.UpdatedBy = ptrStr(operator)
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return nil, err
	}
	s.recordRevisionWithDiff(ctx, row, "rollback", fmt.Sprintf("回滚到 r%d", revision), nil, operator)
	return row, nil
}

// ====================== 数据源执行器 ======================

func (s *SampleService) executeDataSource(ctx context.Context, ds *model.ReportFieldDataSource, params map[string]any) (any, error) {
	if !ds.Enabled {
		return nil, errors.New("数据源已禁用")
	}
	switch ds.SourceType {
	case "constant":
		values, _ := ds.Config["values"].(map[string]any)
		for k, v := range values {
			switch fmt.Sprint(v) {
			case "$NOW$":
				values[k] = time.Now().Format(time.RFC3339)
			case "$DATE$":
				values[k] = time.Now().Format("2006-01-02")
			case "$DATETIME$":
				values[k] = time.Now().Format("2006-01-02 15:04:05")
			}
		}
		return values, nil
	case "db_table":
		table, _ := ds.Config["table"].(string)
		cols, _ := ds.Config["columns"].([]any)
		where, _ := ds.Config["where"].(string)
		orderBy, _ := ds.Config["order_by"].(string)
		if table == "" {
			return nil, errors.New("db_table 缺少 table")
		}
		colStr := "*"
		if len(cols) > 0 {
			parts := []string{}
			for _, c := range cols {
				parts = append(parts, fmt.Sprint(c))
			}
			colStr = strings.Join(parts, ", ")
		}
		q := fmt.Sprintf("SELECT %s FROM `%s`", colStr, table)
		if where != "" {
			q += " WHERE " + where
		}
		if orderBy != "" {
			q += " ORDER BY " + orderBy
		}
		q += " LIMIT 1000"
		return s.queryRaw(ctx, q)
	case "db_query":
		sqlStr, _ := ds.Config["sql"].(string)
		if sqlStr == "" {
			return nil, errors.New("db_query 缺少 sql")
		}
		return s.queryRaw(ctx, sqlStr)
	case "aggregate":
		table, _ := ds.Config["table"].(string)
		fn, _ := ds.Config["function"].(string)
		col, _ := ds.Config["column"].(string)
		if table == "" || fn == "" {
			return nil, errors.New("aggregate 配置不完整")
		}
		q := fmt.Sprintf("SELECT %s(%s) AS result FROM `%s`", strings.ToUpper(fn), col, table)
		return s.queryRaw(ctx, q)
	case "api":
		return nil, errors.New("api 类型暂未实现")
	}
	return nil, errors.New("未知数据源类型: " + ds.SourceType)
}

func (s *SampleService) queryRaw(ctx context.Context, q string) ([]map[string]any, error) {
	rows, err := s.db.WithContext(ctx).Raw(q).Rows()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := map[string]any{}
		for i, c := range cols {
			row[c] = normalizeValue(vals[i])
		}
		out = append(out, row)
	}
	return out, nil
}

func (s *SampleService) evaluateBinding(ctx context.Context, b *model.ReportFieldBinding, params map[string]any, current map[string]any) (any, error) {
	var ds model.ReportFieldDataSource
	if err := s.db.WithContext(ctx).First(&ds, "id = ? AND deleted_at IS NULL", b.DataSourceID).Error; err != nil {
		return nil, err
	}
	resolved := map[string]any{}
	if b.Parameters != nil {
		if list, ok := b.Parameters["items"].([]any); ok {
			for _, it := range list {
				if m, ok := it.(map[string]any); ok {
					name, _ := m["name"].(string)
					fromField, _ := m["from_field"].(string)
					if name != "" && fromField != "" {
						resolved[name] = current[fromField]
					}
				}
			}
		}
	}
	for k, v := range params {
		resolved[k] = v
	}
	raw, err := s.executeDataSource(ctx, &ds, resolved)
	if err != nil {
		return nil, err
	}
	val := extractPath(raw, b.SourcePath)
	if b.Transform != "" {
		val = applyTransform(b.Transform, val)
	}
	return val, nil
}

// ====================== 辅助 ======================

func sampleDefaultStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func defaultInt(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func ptrStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toJSONMap(m map[string]any) model.JSONMap {
	if m == nil {
		return nil
	}
	return model.JSONMap(m)
}

func toMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func normalizeValue(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339)
	}
	return v
}

func extractPath(raw any, path string) any {
	if path == "" {
		return raw
	}
	parts := strings.Split(path, ".")
	cur := raw
	for _, p := range parts {
		switch c := cur.(type) {
		case map[string]any:
			cur = c[p]
		case []any:
			idx := 0
			fmt.Sscanf(p, "%d", &idx)
			if idx >= 0 && idx < len(c) {
				cur = c[idx]
			} else {
				return nil
			}
		default:
			return nil
		}
	}
	return cur
}

var transformFuncs = map[string]func(any) any{
	"toString": func(v any) any { return fmt.Sprint(v) },
	"toNumber": func(v any) any { f, _ := sampleToFloat(v); return f },
	"toUpper":  func(v any) any { return strings.ToUpper(fmt.Sprint(v)) },
	"toLower":  func(v any) any { return strings.ToLower(fmt.Sprint(v)) },
	"toDate":   func(v any) any { return fmt.Sprint(v) },
}

func applyTransform(expr string, v any) any {
	expr = strings.TrimSpace(expr)
	if !strings.HasSuffix(expr, ")") {
		return v
	}
	open := strings.Index(expr, "(")
	if open < 0 {
		return v
	}
	name := expr[:open]
	inner := expr[open+1 : len(expr)-1]
	args := splitArgs(inner)
	if name == "toFixed" && len(args) >= 2 {
		f, _ := sampleToFloat(args[0])
		dec, _ := sampleToFloat(args[1])
		return fmt.Sprintf("%.*f", int(dec), f)
	}
	if fn, ok := transformFuncs[name]; ok && fn != nil && len(args) >= 1 {
		return fn(args[0])
	}
	return v
}

func splitArgs(s string) []any {
	parts := strings.Split(s, ",")
	out := make([]any, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if f, ok := sampleToFloat(p); ok {
			out = append(out, f)
			continue
		}
		if len(p) >= 2 && (p[0] == '"' || p[0] == '\'') && p[len(p)-1] == p[0] {
			out = append(out, p[1:len(p)-1])
			continue
		}
		out = append(out, p)
	}
	return out
}

func sampleToFloat(s any) (float64, bool) {
	switch v := s.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		var f float64
		_, err := fmt.Sscanf(v, "%f", &f)
		if err == nil {
			return f, true
		}
	}
	return 0, false
}

var exprFieldRegex = regexp.MustCompile(`\{\{\s*\.[A-Za-z_][A-Za-z0-9_]*\s*\}\}`)

func evaluateFormula(expr string, vars map[string]any) any {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	rendered := exprFieldRegex.ReplaceAllStringFunc(expr, func(s string) string {
		key := s[4 : len(s)-2]
		key = strings.TrimSpace(key)
		if v, ok := vars[key]; ok {
			if f, ok := sampleToFloat(v); ok {
				return fmt.Sprintf("%v", f)
			}
			return fmt.Sprint(v)
		}
		return "0"
	})
	return safeEval(rendered, vars)
}

func safeEval(expr string, vars map[string]any) any {
	parser := &exprParser{expr: expr, vars: vars}
	return parser.parse()
}

type exprParser struct {
	expr string
	pos  int
	vars map[string]any
}

func (p *exprParser) parse() any {
	v := p.parseExpr()
	p.skipSpace()
	return v
}

func (p *exprParser) skipSpace() {
	for p.pos < len(p.expr) && (p.expr[p.pos] == ' ' || p.expr[p.pos] == '\t') {
		p.pos++
	}
}

func (p *exprParser) parseExpr() any {
	left := p.parseTerm()
	for {
		p.skipSpace()
		if p.pos >= len(p.expr) {
			return left
		}
		op := p.expr[p.pos]
		if op != '+' && op != '-' {
			return left
		}
		p.pos++
		right := p.parseTerm()
		lf, _ := sampleToFloat(left)
		rf, _ := sampleToFloat(right)
		if op == '+' {
			left = lf + rf
		} else {
			left = lf - rf
		}
	}
}

func (p *exprParser) parseTerm() any {
	left := p.parseFactor()
	for {
		p.skipSpace()
		if p.pos >= len(p.expr) {
			return left
		}
		op := p.expr[p.pos]
		if op != '*' && op != '/' {
			return left
		}
		p.pos++
		right := p.parseFactor()
		lf, _ := sampleToFloat(left)
		rf, _ := sampleToFloat(right)
		if op == '*' {
			left = lf * rf
		} else if rf != 0 {
			left = lf / rf
		} else {
			left = 0.0
		}
	}
}

func (p *exprParser) parseFactor() any {
	p.skipSpace()
	if p.pos >= len(p.expr) {
		return 0.0
	}
	if p.expr[p.pos] == '(' {
		p.pos++
		v := p.parseExpr()
		p.skipSpace()
		if p.pos < len(p.expr) && p.expr[p.pos] == ')' {
			p.pos++
		}
		return v
	}
	if p.expr[p.pos] == '-' {
		p.pos++
		return -sampleToFloatSafe(p.parseFactor())
	}
	start := p.pos
	for p.pos < len(p.expr) && (isDigit(p.expr[p.pos]) || p.expr[p.pos] == '.') {
		p.pos++
	}
	tok := p.expr[start:p.pos]
	if tok == "" {
		p.pos++
		return 0.0
	}
	f, _ := sampleToFloat(tok)
	return f
}

func sampleToFloatSafe(v any) float64 {
	f, _ := sampleToFloat(v)
	return f
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func renderHTMLContent(content string, data map[string]any, css string) (string, error) {
	rendered := exprFieldRegex.ReplaceAllStringFunc(content, func(s string) string {
		key := s[4 : len(s)-2]
		key = strings.TrimSpace(key)
		if v, ok := data[key]; ok {
			return htmlEscape(fmt.Sprint(v))
		}
		return ""
	})
	if css != "" {
		rendered = strings.Replace(rendered, "</head>", "<style>"+css+"</style></head>", 1)
		if !strings.Contains(rendered, "</head>") {
			rendered = "<style>" + css + "</style>" + rendered
		}
	}
	return rendered, nil
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
