package model

import (
	"time"
)

// CustomTemplate 通用报告模板(支持文档/报告/合同/标签等多种类型)
// 模板状态机: draft(草稿) → active(已发布) → deprecated(已弃用) → archived(已归档)
// 每次 Update 自动创建一条 template_versions 快照,支持任意版本回滚。
type CustomTemplate struct {
	ID              ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateCode    string     `gorm:"size:50;uniqueIndex;not null" json:"template_code"`
	TemplateName    string     `gorm:"size:100;not null" json:"template_name"`
	Description     string     `gorm:"type:text" json:"description"`
	EntityType      string     `gorm:"size:50;not null" json:"entity_type"`
	Category        string     `gorm:"size:50;not null;default:custom" json:"category"`
	Tags            string     `gorm:"size:255" json:"tags"`
	TemplateType    string     `gorm:"size:20;not null" json:"template_type"`
	Content         string     `gorm:"type:text;not null" json:"content"`
	DataMapping     []byte     `gorm:"type:json" json:"data_mapping"`
	Version         int        `gorm:"default:1" json:"version"`
	IsDefault       bool       `gorm:"default:false" json:"is_default"`
	Status          string     `gorm:"size:20;not null;default:draft" json:"status"`
	LastPublishedAt *time.Time `json:"last_published_at"`
	LastPublishedBy *ID        `gorm:"type:varchar(36)" json:"last_published_by"`
	CreatedBy       *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (CustomTemplate) TableName() string { return "custom_templates" }

// TemplateVersion 模板版本快照(支持 custom_templates / quality_templates 共用)
// 通过 TemplateSource 区分模板类型,Snapshot 用 JSON 序列化整条模板主表记录。
type TemplateVersion struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateSource string    `gorm:"size:20;not null" json:"template_source"`
	TemplateID     ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	VersionNumber  int       `gorm:"not null" json:"version_number"`
	Snapshot       string    `gorm:"type:mediumtext;not null" json:"snapshot"`
	ChangeSummary  string    `gorm:"size:500" json:"change_summary"`
	ChangeType     string    `gorm:"size:30;not null;default:update" json:"change_type"`
	ChangedBy      *ID       `gorm:"type:varchar(36)" json:"changed_by"`
	ChangedAt      time.Time `gorm:"autoCreateTime" json:"changed_at"`
	IsCurrent      bool      `gorm:"default:false" json:"is_current"`
}

func (TemplateVersion) TableName() string { return "template_versions" }

type DocumentFile struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	DocumentFileNo  string    `gorm:"size:50;uniqueIndex;not null" json:"document_file_no"`
	OriginalName    string    `gorm:"size:255;not null" json:"original_name"`
	StoragePath     string    `gorm:"size:500;not null" json:"storage_path"`
	MimeType        string    `gorm:"size:100;not null" json:"mime_type"`
	FileSize        int64     `gorm:"not null;default:0" json:"file_size"`
	Checksum        string    `gorm:"size:64" json:"checksum"`
	EntityType      string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID        ID        `gorm:"type:varchar(36);not null" json:"entity_id"`
	FileCategory    string    `gorm:"size:30;not null;default:attachment" json:"file_category"`
	IsBackup        bool      `gorm:"default:true" json:"is_backup"`
	UploadedBy      *ID       `gorm:"type:varchar(36)" json:"uploaded_by"`
	Metadata        []byte    `gorm:"type:json" json:"metadata"`
	CreatedAt       time.Time `json:"created_at"`
}

func (DocumentFile) TableName() string { return "document_files" }

type DataOperation struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	OperationNo   string    `gorm:"size:50;uniqueIndex;not null" json:"operation_no"`
	OperationType string    `gorm:"size:20;not null" json:"operation_type"`
	EntityType    string    `gorm:"size:50;not null" json:"entity_type"`
	FileName      string    `gorm:"size:255" json:"file_name"`
	TotalRows     int       `gorm:"default:0" json:"total_rows"`
	SuccessRows   int       `gorm:"default:0" json:"success_rows"`
	FailedRows    int       `gorm:"default:0" json:"failed_rows"`
	Status        string    `gorm:"size:20;not null;default:pending" json:"status"`
	ErrorLog      []byte    `gorm:"type:json" json:"error_log"`
	ResultFileID  *ID       `gorm:"type:varchar(36)" json:"result_file_id"`
	CreatedBy     *ID       `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at"`
}

func (DataOperation) TableName() string { return "data_operations" }

type TemplateFieldMapping struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType    string    `gorm:"size:50;not null" json:"entity_type"`
	SourceField   string    `gorm:"size:100;not null" json:"source_field"`
	TargetField   string    `gorm:"size:100;not null" json:"target_field"`
	TransformRule string    `gorm:"size:50" json:"transform_rule"`
	IsRequired    bool      `gorm:"default:false" json:"is_required"`
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
}

func (TemplateFieldMapping) TableName() string { return "template_field_mappings" }

// EntityType 实体类型字典表(前后端 entity_type 单一真相源)
type EntityType struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityKey    string    `gorm:"size:60;not null;uniqueIndex" json:"entity_key"`
	LegacyKeys   string    `gorm:"size:500" json:"legacy_keys"` // JSON 数组
	Label        string    `gorm:"size:100;not null" json:"label"`
	Category     string    `gorm:"size:50;not null" json:"category"`
	TableRef     string    `gorm:"size:80" json:"table_name"` // 主表名
	PKColumn     string    `gorm:"size:40" json:"pk_column"`
	HasReport    bool      `gorm:"default:false" json:"has_report"`
	HasTemplate  bool      `gorm:"default:false" json:"has_template"`
	HasProcess   bool      `gorm:"default:false" json:"has_process"`
	Icon         string    `gorm:"size:50" json:"icon"`
	Description  string    `gorm:"size:500" json:"description"`
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (EntityType) TableName() string { return "entity_types" }

// TemplateBinding 模板多维绑定规则表
// 一个 entity_type 可有多条 binding, 按 binding_scope + priority 匹配
type TemplateBinding struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType     string    `gorm:"size:60;not null;index" json:"entity_type"`
	BindingScope   string    `gorm:"size:20;not null;default:default" json:"binding_scope"`
	ScopeValue     string    `gorm:"size:500" json:"scope_value"`
	TemplateID     ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	TemplateSource string    `gorm:"size:20;not null;default:custom" json:"template_source"`
	Priority       int       `gorm:"default:100" json:"priority"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	Remark         string    `gorm:"size:500" json:"remark"`
	CreatedBy      *ID       `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (TemplateBinding) TableName() string { return "template_bindings" }

// TemplateRequiredField 模板必填字段声明
type TemplateRequiredField struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateID     ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	TemplateSource string    `gorm:"size:20;not null;default:custom" json:"template_source"`
	FieldKey       string    `gorm:"size:100;not null" json:"field_key"`
	FieldLabel     string    `gorm:"size:200" json:"field_label"`
	DataSource     string    `gorm:"size:200" json:"data_source"`
	IsRequired     bool      `gorm:"default:true" json:"is_required"`
	FallbackValue  string    `gorm:"type:text" json:"fallback_value"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
}

func (TemplateRequiredField) TableName() string { return "template_required_fields" }

// BusinessObjectReport 业务对象报告历史
type BusinessObjectReport struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType     string    `gorm:"size:60;not null" json:"entity_type"`
	EntityID       ID        `gorm:"type:varchar(36);not null" json:"entity_id"`
	DocID          *ID       `gorm:"type:varchar(36)" json:"doc_id"`
	PDFDocID       *ID       `gorm:"type:varchar(36)" json:"pdf_doc_id"`
	TemplateID     *ID       `gorm:"type:varchar(36)" json:"template_id"`
	TemplateSource string    `gorm:"size:20" json:"template_source"`
	BindingID      *ID       `gorm:"type:varchar(36)" json:"binding_id"`
	BindingRule    string    `gorm:"size:500" json:"binding_rule"`
	Format         string    `gorm:"size:20;not null;default:html" json:"format"`
	ReportURL      string    `gorm:"size:500" json:"report_url"`
	PDFReportURL   string    `gorm:"size:500" json:"pdf_report_url"`
	FileSize       int64     `gorm:"default:0" json:"file_size"`
	GeneratedBy    *ID       `gorm:"type:varchar(36)" json:"generated_by"`
	GeneratedAt    time.Time `gorm:"autoCreateTime" json:"generated_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
}

func (BusinessObjectReport) TableName() string { return "business_object_reports" }
