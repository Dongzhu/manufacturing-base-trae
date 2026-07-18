package model

import (
	"time"
)

type Contract struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractNo    string    `gorm:"size:50;uniqueIndex;not null" json:"contract_no"`
	Title         string    `gorm:"size:200;not null" json:"title"`
	ContractType  string    `gorm:"size:30;not null" json:"contract_type"`
	Stage         string    `gorm:"size:30" json:"stage"`
	ReferenceType string    `gorm:"size:30" json:"reference_type"`
	ReferenceID   *ID       `gorm:"type:varchar(36)" json:"reference_id,omitempty"`
	PartyType     string    `gorm:"size:20" json:"party_type"`
	PartyID       *ID       `gorm:"type:varchar(36)" json:"party_id,omitempty"`
	MaterialID    *ID       `gorm:"type:varchar(36)" json:"material_id,omitempty"`
	CorrelationID ID        `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ProjectID     *ID       `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID       *ID       `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	TotalAmount   float64   `gorm:"type:decimal(15,2);default:0" json:"total_amount"`
	Currency      string    `gorm:"size:3;default:CNY" json:"currency"`
	Status        string    `gorm:"size:20;not null;default:draft" json:"status"`
	SignDate      *time.Time `json:"sign_date,omitempty"`
	EffectiveDate *time.Time `json:"effective_date,omitempty"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`
	Remark        string    `json:"remark"`
	// M5 扩展字段
	TemplateID       *ID     `gorm:"type:varchar(36)" json:"template_id,omitempty"`
	TemplateVersion  *int    `json:"template_version,omitempty"`
	Subject          string  `gorm:"type:text" json:"subject,omitempty"`
	BodyHTML         string  `gorm:"type:longtext" json:"body_html,omitempty"`
	SigningLocation  string  `gorm:"size:200" json:"signing_location,omitempty"`
	SignMethod       string  `gorm:"size:30;not null;default:electronic_reliable" json:"sign_method"`
	ArchiveStatus    string  `gorm:"size:20;not null;default:active" json:"archive_status"`
	RetentionUntil   *time.Time `json:"retention_until,omitempty"`
	Version          int     `gorm:"not null;default:1" json:"version"`
	ParentContractID *ID     `gorm:"type:varchar(36)" json:"parent_contract_id,omitempty"`
	// 关联
	Parties    []ContractParty    `gorm:"foreignKey:ContractID" json:"parties,omitempty"`
	Items      []ContractItem     `gorm:"foreignKey:ContractID" json:"items,omitempty"`
	Signatures []ContractSignature `gorm:"foreignKey:ContractID" json:"signatures,omitempty"`
	CreatedBy  *ID                `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

func (Contract) TableName() string { return "contracts" }
