package model

import (
	"time"
)

// Seal 电子印章
type Seal struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SealName    string    `gorm:"size:100;not null" json:"seal_name"`
	SealType    string    `gorm:"size:20;not null;default:company" json:"seal_type"` // company/personal/department
	ImageURL    string    `gorm:"size:500" json:"image_url"`
	ImageData   []byte    `gorm:"type:longblob" json:"-"`
	MimeType    string    `gorm:"size:50;not null;default:image/png" json:"mime_type"`
	FileSize    int64     `gorm:"not null;default:0" json:"file_size"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	Width       int       `gorm:"not null;default:100" json:"width"`  // 印章宽度 px
	Height      int       `gorm:"not null;default:100" json:"height"`  // 印章高度 px
	PositionX   int       `gorm:"default:500" json:"position_x"`      // 默认X偏移
	PositionY   int       `gorm:"default:700" json:"position_y"`       // 默认Y偏移
	Rotation    float64   `gorm:"default:0" json:"rotation"`          // 旋转角度
	Opacity     float64   `gorm:"default:1.0" json:"opacity"`         // 透明度 0-1
	CreatedBy   *ID       `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Seal) TableName() string { return "seals" }

// Signature 电子签名
type Signature struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SignatureName  string    `gorm:"size:100;not null" json:"signature_name"`
	SignerName     string    `gorm:"size:50;not null" json:"signer_name"`
	SignerTitle    string    `gorm:"size:50" json:"signer_title"`
	SignerID       string    `gorm:"size:50" json:"signer_id"` // 员工编号或身份证号
	ImageURL       string    `gorm:"size:500" json:"image_url"`
	ImageData      []byte    `gorm:"type:longblob" json:"-"`
	MimeType       string    `gorm:"size:50;not null;default:image/png" json:"mime_type"`
	FileSize       int64     `gorm:"not null;default:0" json:"file_size"`
	IsDefault      bool      `gorm:"default:false" json:"is_default"`
	IsActive       bool      `gorm:"" json:"is_active"`
	Width          int       `gorm:"not null;default:150" json:"width"`  // 签名宽度
	Height         int       `gorm:"not null;default:60" json:"height"` // 签名高度
	PositionX      int       `gorm:"default:50" json:"position_x"`      // 默认X偏移
	PositionY      int       `gorm:"default:700" json:"position_y"`     // 默认Y偏移
	CreatedBy      *ID       `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Signature) TableName() string { return "signatures" }

// SignaturePosition 签章位置配置
type SignaturePosition struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType    string    `gorm:"size:50;not null" json:"entity_type"`    // quality_report/shipment/purchase_order
	DocumentType  string    `gorm:"size:20;not null;default:report" json:"document_type"` // report/certificate
	SealID        *ID       `gorm:"type:varchar(36)" json:"seal_id"`
	SignatureID   *ID       `gorm:"type:varchar(36)" json:"signature_id"`
	PositionX     int       `gorm:"default:500" json:"position_x"`
	PositionY     int       `gorm:"default:700" json:"position_y"`
	PageNumber    int       `gorm:"default:1" json:"page_number"` // 签章页码，0表示最后一页
	Sequence      int       `gorm:"default:0" json:"sequence"`    // 多处签章时的顺序
	IsEnabled     bool      `gorm:"default:true" json:"is_enabled"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (SignaturePosition) TableName() string { return "signature_positions" }
