package model

import (
	"time"
)

// InvoiceTemplate 发票模板
type InvoiceTemplate struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateCode  string    `gorm:"size:50;uniqueIndex;not null" json:"template_code"`
	TemplateName  string    `gorm:"size:100;not null" json:"template_name"`
	TemplateType  string    `gorm:"size:20;not null" json:"template_type"` // china_vat_normal, china_vat_special, foreign
	CountryCode   string    `gorm:"size:10" json:"country_code"`
	TemplateSchema []byte   `gorm:"type:json;not null" json:"template_schema"`
	LayoutConfig  []byte    `gorm:"type:json" json:"layout_config"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	IsDefault     bool      `gorm:"default:false" json:"is_default"`
	Version       int       `gorm:"default:1" json:"version"`
	CreatedBy     *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `json:"remark"`
}

func (InvoiceTemplate) TableName() string { return "invoice_templates" }

// InvoiceDesign 发票设计
type InvoiceDesign struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	DesignNo     string    `gorm:"size:50;uniqueIndex;not null" json:"design_no"`
	TemplateID   ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	Template     *InvoiceTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	InvoiceID    *ID       `gorm:"type:varchar(36)" json:"invoice_id,omitempty"`
	Invoice      *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	DesignData   []byte    `gorm:"type:json;not null" json:"design_data"`
	DesignStatus string    `gorm:"size:20;default:draft" json:"design_status"` // draft, approved, archived
	Version      int       `gorm:"default:1" json:"version"`
	CreatedBy    *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	ApprovedBy   *ID       `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt   *time.Time `json:"approved_at,omitempty"`
}

func (InvoiceDesign) TableName() string { return "invoice_designs" }

// InvoiceFieldMapping 发票字段映射
type InvoiceFieldMapping struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateID     ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	Template       *InvoiceTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	SourceField    string    `gorm:"size:100;not null" json:"source_field"`
	TargetField    string    `gorm:"size:100;not null" json:"target_field"`
	TransformRule  string    `gorm:"size:50" json:"transform_rule"`
	IsRequired     bool      `gorm:"default:false" json:"is_required"`
	ValidationRule string    `gorm:"size:200" json:"validation_rule"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
	CreatedAt      time.Time `json:"created_at"`
}

func (InvoiceFieldMapping) TableName() string { return "invoice_field_mappings" }

// InvoicePrintHistory 发票打印历史
type InvoicePrintHistory struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID    ID        `gorm:"type:varchar(36);not null" json:"invoice_id"`
	Invoice      *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	DesignID     *ID       `gorm:"type:varchar(36)" json:"design_id,omitempty"`
	Design       *InvoiceDesign `gorm:"foreignKey:DesignID" json:"design,omitempty"`
	PrintTime    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"print_time"`
	PrintBy      *ID       `gorm:"type:varchar(36)" json:"print_by,omitempty"`
	PrintCount   int       `gorm:"default:1" json:"print_count"`
	PrintFormat  string    `gorm:"size:20" json:"print_format"` // pdf, paper
	FilePath     string    `gorm:"size:500" json:"file_path"`
	CreatedAt    time.Time `json:"created_at"`
}

func (InvoicePrintHistory) TableName() string { return "invoice_print_history" }

// InvoiceComplianceCheck 发票合规检查记录
type InvoiceComplianceCheck struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID    ID        `gorm:"type:varchar(36);not null" json:"invoice_id"`
	Invoice      *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	CheckType    string    `gorm:"size:30;not null" json:"check_type"` // vat_format, tax_rate, required_fields
	CheckResult  string    `gorm:"size:20;not null" json:"check_result"` // pass, fail, warning
	CheckDetails []byte    `gorm:"type:json" json:"check_details"`
	CheckedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"checked_at"`
	CheckedBy    *ID       `gorm:"type:varchar(36)" json:"checked_by,omitempty"`
}

func (InvoiceComplianceCheck) TableName() string { return "invoice_compliance_checks" }