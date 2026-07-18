package model

import "time"

type BOMAuditLog struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID     ID        `gorm:"type:varchar(36);not null" json:"entity_id"`
	Action       string    `gorm:"size:20;not null" json:"action"`
	FieldName    string    `gorm:"size:100" json:"field_name,omitempty"`
	OldValue     string    `gorm:"type:text" json:"old_value,omitempty"`
	NewValue     string    `gorm:"type:text" json:"new_value,omitempty"`
	ChangedBy    *ID       `gorm:"type:varchar(36)" json:"changed_by,omitempty"`
	ChangedAt    time.Time `json:"changed_at"`
	ChangeReason string    `gorm:"size:255" json:"change_reason,omitempty"`
	BomScope     string    `gorm:"size:20" json:"bom_scope,omitempty"`
	ProjectID    *ID       `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID      *ID       `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
}

func (BOMAuditLog) TableName() string { return "bom_audit_logs" }