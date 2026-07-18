package model

import (
	"time"
)

type SystemSetting struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SettingKey   string    `gorm:"column:setting_key;size:100;uniqueIndex;not null" json:"key"`
	SettingValue string    `gorm:"column:setting_value;type:text;not null" json:"value"`
	Label        string    `gorm:"size:200;not null" json:"label"`
	Category     string    `gorm:"size:50;not null;default:general" json:"category"`
	ValueType    string    `gorm:"size:20;not null;default:string" json:"value_type"`
	Description  string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SystemSetting) TableName() string { return "system_settings" }
