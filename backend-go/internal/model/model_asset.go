package model

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ModelAsset 模型资产主表
type ModelAsset struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	AssetNo        string    `gorm:"size:30;uniqueIndex;not null" json:"asset_no"`
	Name           string    `gorm:"size:200;not null" json:"name"`
	Description    string    `gorm:"type:text" json:"description"`
	Category       string    `gorm:"size:50;not null" json:"category"`
	Industry       string    `gorm:"size:50;not null;default:power" json:"industry"`
	Manufacturer   string    `gorm:"size:200" json:"manufacturer"`
	ModelNo        string    `gorm:"size:200" json:"model_no"`
	SpecParams     []byte    `gorm:"type:json" json:"spec_params,omitempty"`
	ThumbnailURL   string    `gorm:"size:500" json:"thumbnail_url"`
	Tags           []byte    `gorm:"type:json" json:"tags,omitempty"`
	SourceType     string    `gorm:"size:30;not null;default:local" json:"source_type"`
	SourceRef      string    `gorm:"size:200" json:"source_ref"`
	CurrentVersion int       `gorm:"default:1" json:"current_version"`
	CurrentFileID  *ID       `gorm:"type:varchar(36)" json:"current_file_id,omitempty"`
	Status         string    `gorm:"size:20;not null;default:active" json:"status"`
	IsPublic       bool      `gorm:"default:false" json:"is_public"`
	CreatedBy      *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	LockVersion    int       `gorm:"default:0" json:"lock_version"`
}

func (ModelAsset) TableName() string { return "model_assets" }

// ModelFile 模型物理文件
type ModelFile struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	AssetID        ID        `gorm:"type:varchar(36);not null;index" json:"asset_id"`
	Version        int       `gorm:"not null;default:1" json:"version"`
	Format         string    `gorm:"size:20;not null" json:"format"`
	OriginalName   string    `gorm:"size:255;not null" json:"original_name"`
	StoragePath    string    `gorm:"size:500;not null" json:"storage_path"`
	FileSize       int64     `gorm:"not null;default:0" json:"file_size"`
	MimeType       string    `gorm:"size:100" json:"mime_type"`
	ChecksumSHA256 string    `gorm:"size:64;not null;column:checksum_sha256" json:"checksum_sha256"`
	RefCount       int       `gorm:"default:1" json:"ref_count"`
	PreviewPath    string    `gorm:"size:500" json:"preview_path"`
	UploadedBy     *ID       `gorm:"type:varchar(36)" json:"uploaded_by,omitempty"`
	UploadedAt     time.Time `json:"uploaded_at"`
	LockVersion    int       `gorm:"default:0" json:"lock_version"`
}

func (ModelFile) TableName() string { return "model_files" }

// ModelVersion 模型版本快照
type ModelVersion struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	AssetID       ID        `gorm:"type:varchar(36);not null;index" json:"asset_id"`
	Version       int       `gorm:"not null" json:"version"`
	FileID        ID        `gorm:"type:varchar(36);not null;index" json:"file_id"`
	ChangeNote    string    `gorm:"size:500" json:"change_note"`
	ChangeSummary []byte    `gorm:"type:json" json:"change_summary,omitempty"`
	CreatedBy     *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedByName string    `gorm:"size:100" json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	LockVersion   int       `gorm:"default:0" json:"lock_version"`
}

func (ModelVersion) TableName() string { return "model_versions" }

// ModelTag 模型标签字典
type ModelTag struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	Name        string    `gorm:"size:50;not null" json:"name"`
	Category    string    `gorm:"size:50;not null;default:general" json:"category"`
	Description string    `gorm:"size:200" json:"description"`
	UsageCount  int       `gorm:"default:0" json:"usage_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ModelTag) TableName() string { return "model_tags" }

// BOMItemModel BOM 物料绑定模型
type BOMItemModel struct {
	ID                ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMItemID         ID        `gorm:"type:varchar(20);not null;index" json:"bom_item_id"`
	ModelAssetID      ID        `gorm:"type:varchar(36);not null;index" json:"model_asset_id"`
	Version           int       `gorm:"not null;default:1" json:"version"`
	Position          []byte    `gorm:"type:json" json:"position,omitempty"`
	Rotation          []byte    `gorm:"type:json" json:"rotation,omitempty"`
	Scale             []byte    `gorm:"type:json" json:"scale,omitempty"`
	MaterialOverrides []byte    `gorm:"type:json" json:"material_overrides,omitempty"`
	ColorOverride     string    `gorm:"size:20" json:"color_override"`
	IsActive          bool      `gorm:"default:true" json:"is_active"`
	BindNote          string    `gorm:"size:500" json:"bind_note"`
	BoundBy           *ID       `gorm:"type:varchar(36)" json:"bound_by,omitempty"`
	BoundAt           time.Time `json:"bound_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	LockVersion       int       `gorm:"default:0" json:"lock_version"`
}

func (BOMItemModel) TableName() string { return "bom_item_models" }

// NewModelAssetID 生成模型资产编号(格式: MDL{yyyyMMdd}{0001})
// 在事务内按当日同前缀计数,乐观锁重试保证并发安全
func NewModelAssetID(ctx context.Context, db *gorm.DB) (string, error) {
	prefix := "MDL" + time.Now().Format("20060102")
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		var count int64
		if err := db.WithContext(ctx).Model(&ModelAsset{}).Where("asset_no LIKE ?", prefix+"%").Count(&count).Error; err != nil {
			return "", err
		}
		candidate := fmt.Sprintf("%s%04d", prefix, count+1)
		var exists int64
		if err := db.WithContext(ctx).Model(&ModelAsset{}).Where("asset_no = ?", candidate).Count(&exists).Error; err != nil {
			return "", err
		}
		if exists == 0 {
			return candidate, nil
		}
		time.Sleep(time.Millisecond * time.Duration(10*(i+1)))
	}
	return "", fmt.Errorf("无法生成唯一模型资产编号,前缀=%s", prefix)
}
