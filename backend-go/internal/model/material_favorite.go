package model

import "time"

// MaterialFavorite 物料收藏（用户级）
type MaterialFavorite struct {
	ID         ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID     ID        `gorm:"type:varchar(36);not null;index:idx_uf_user_material,priority:1" json:"user_id"`
	MaterialID ID        `gorm:"type:varchar(36);not null;index:idx_uf_user_material,priority:2" json:"material_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (MaterialFavorite) TableName() string { return "material_favorites" }

// MaterialRecent 最近使用（用户级，最多 100 条；通过触发器/服务淘汰）
type MaterialRecent struct {
	ID         ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID     ID        `gorm:"type:varchar(36);not null;index:idx_mr_user_used,priority:1" json:"user_id"`
	MaterialID ID        `gorm:"type:varchar(36);not null;index:idx_mr_user_used,priority:2" json:"material_id"`
	UsedAt     time.Time `gorm:"index" json:"used_at"`
}

func (MaterialRecent) TableName() string { return "material_recents" }
