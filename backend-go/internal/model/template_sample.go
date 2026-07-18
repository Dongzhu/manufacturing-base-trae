package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// ReportTemplateSample 报告模板样例(可编辑/微调)
type ReportTemplateSample struct {
	ID               string     `gorm:"column:id;primaryKey" json:"id"`
	TemplateID       string     `gorm:"column:template_id;not null" json:"template_id"`
	BindingID        *string    `gorm:"column:binding_id" json:"binding_id,omitempty"`
	SampleCode       string     `gorm:"column:sample_code;uniqueIndex" json:"sample_code"`
	SampleName       string     `gorm:"column:sample_name;not null" json:"sample_name"`
	Description      string     `gorm:"column:description" json:"description"`
	ContentOverride  string     `gorm:"column:content_override;type:longtext" json:"content_override"`
	CSSOverride      string     `gorm:"column:css_override;type:longtext" json:"css_override"`
	StyleOverride    JSONMap    `gorm:"column:style_override;type:json" json:"style_override"`
	VariableOverride JSONMap    `gorm:"column:variable_override;type:json" json:"variable_override"`
	Version          int        `gorm:"column:version" json:"version"`
	Revision         int        `gorm:"column:revision" json:"revision"`
	Status           string     `gorm:"column:status" json:"status"`
	Source           string     `gorm:"column:source" json:"source"`
	SourceRef        *string    `gorm:"column:source_ref" json:"source_ref,omitempty"`
	CreatedBy        *string    `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy        *string    `gorm:"column:updated_by" json:"updated_by,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ReportTemplateSample) TableName() string { return "report_template_samples" }

// ReportTemplateField 自定义字段
type ReportTemplateField struct {
	ID            string     `gorm:"column:id;primaryKey" json:"id"`
	TemplateID    *string    `gorm:"column:template_id" json:"template_id,omitempty"`
	SampleID      *string    `gorm:"column:sample_id" json:"sample_id,omitempty"`
	FieldKey      string     `gorm:"column:field_key;not null" json:"field_key"`
	FieldLabel    string     `gorm:"column:field_label;not null" json:"field_label"`
	FieldType     string     `gorm:"column:field_type" json:"field_type"`
	DefaultValue  string     `gorm:"column:default_value" json:"default_value"`
	IsRequired    bool       `gorm:"column:is_required" json:"is_required"`
	IsCustom      bool       `gorm:"column:is_custom" json:"is_custom"`
	Validation    JSONMap    `gorm:"column:validation;type:json" json:"validation"`
	Placeholder   string     `gorm:"column:placeholder" json:"placeholder"`
	HelpText      string     `gorm:"column:help_text" json:"help_text"`
	GroupName     string     `gorm:"column:group_name" json:"group_name"`
	SortOrder     int        `gorm:"column:sort_order" json:"sort_order"`
	Formula       string     `gorm:"column:formula" json:"formula"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ReportTemplateField) TableName() string { return "report_template_fields" }

// ReportFieldDataSource 字段数据源
type ReportFieldDataSource struct {
	ID              string     `gorm:"column:id;primaryKey" json:"id"`
	SourceCode      string     `gorm:"column:source_code;uniqueIndex" json:"source_code"`
	SourceName      string     `gorm:"column:source_name;not null" json:"source_name"`
	Description     string     `gorm:"column:description" json:"description"`
	SourceType      string     `gorm:"column:source_type" json:"source_type"`
	Config          JSONMap    `gorm:"column:config;type:json" json:"config"`
	CacheTTLSeconds int        `gorm:"column:cache_ttl_seconds" json:"cache_ttl_seconds"`
	Enabled         bool       `gorm:"column:enabled" json:"enabled"`
	CreatedBy       *string    `gorm:"column:created_by" json:"created_by,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ReportFieldDataSource) TableName() string { return "report_field_data_sources" }

// ReportFieldBinding 字段 ↔ 数据源绑定
type ReportFieldBinding struct {
	ID           string     `gorm:"column:id;primaryKey" json:"id"`
	FieldID      string     `gorm:"column:field_id;not null" json:"field_id"`
	DataSourceID string     `gorm:"column:data_source_id;not null" json:"data_source_id"`
	BindingType  string     `gorm:"column:binding_type" json:"binding_type"`
	SourcePath   string     `gorm:"column:source_path" json:"source_path"`
	TargetPath   string     `gorm:"column:target_path" json:"target_path"`
	Transform    string     `gorm:"column:transform" json:"transform"`
	TriggerField string     `gorm:"column:trigger_field" json:"trigger_field"`
	Parameters   JSONMap    `gorm:"column:parameters;type:json" json:"parameters"`
	Priority     int        `gorm:"column:priority" json:"priority"`
	Overwrite    bool       `gorm:"column:overwrite" json:"overwrite"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ReportFieldBinding) TableName() string { return "report_field_bindings" }

// ReportSampleRevision 样例修改历史
type ReportSampleRevision struct {
	ID            string    `gorm:"column:id;primaryKey" json:"id"`
	SampleID      string    `gorm:"column:sample_id;not null" json:"sample_id"`
	Revision      int       `gorm:"column:revision" json:"revision"`
	Diff          JSONMap   `gorm:"column:diff;type:json" json:"diff"`
	Snapshot      JSONMap   `gorm:"column:snapshot;type:json" json:"snapshot"`
	ChangeSummary string    `gorm:"column:change_summary" json:"change_summary"`
	ChangeType    string    `gorm:"column:change_type" json:"change_type"`
	ChangedBy     *string   `gorm:"column:changed_by" json:"changed_by,omitempty"`
	ChangedAt     time.Time `gorm:"column:changed_at" json:"changed_at"`
}

func (ReportSampleRevision) TableName() string { return "report_sample_revisions" }

// JSONMap 通用 JSON 列映射
type JSONMap map[string]any

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONMap) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	var b []byte
	switch v := src.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return errors.New("unsupported scan type for JSONMap")
	}
	if len(b) == 0 {
		*j = nil
		return nil
	}
	return json.Unmarshal(b, j)
}
