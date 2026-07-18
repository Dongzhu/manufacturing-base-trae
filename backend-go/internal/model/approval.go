package model

import (
	"time"
)

type ApprovalRecord struct {
	ID         ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID   ID        `gorm:"type:varchar(36);not null" json:"entity_id"`
	Action     string    `gorm:"size:50;not null" json:"action"`
	FromStatus string    `gorm:"size:50;not null" json:"from_status"`
	ToStatus   string    `gorm:"size:50;not null" json:"to_status"`
	ActorID    ID        `gorm:"type:varchar(36);not null" json:"actor_id"`
	Actor      *User     `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
	Comment    string    `json:"comment,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

func (ApprovalRecord) TableName() string { return "approval_records" }
