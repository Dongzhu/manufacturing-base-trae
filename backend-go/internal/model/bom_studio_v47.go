package model

import "time"

// BOMProcessStep per-BOM 工艺步骤（BOM Studio v4.7）
// 与全局工艺库 bom_process_routes 不同，这里每个 BOM 独立维护自己的工艺路线
// 支持前端的添加工序、编辑工序、删除工序、上下移动等操作真实持久化到数据库
type BOMProcessStep struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID        ID        `gorm:"type:varchar(36);not null;uniqueIndex:uk_bom_process_steps_bom_stepno" json:"bom_id"`
	StepNo       int       `gorm:"not null;default:0;uniqueIndex:uk_bom_process_steps_bom_stepno" json:"step_no"`
	Code         string    `gorm:"size:30" json:"code"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Description  string    `gorm:"type:text" json:"description"`
	Workstation  string    `gorm:"size:50" json:"workstation"`
	Equipment    string    `gorm:"size:50" json:"equipment"`
	Operator     string    `gorm:"size:50" json:"operator"`
	SetupMinutes float64   `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
	RunMinutes   float64   `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
	DurationMin  float64   `gorm:"type:decimal(8,2);default:0" json:"duration_min"`
	IsCritical   bool      `gorm:"not null;default:false" json:"is_critical"`
	SortOrder    int       `gorm:"not null;default:0" json:"sort_order"`
	LockVersion  int       `gorm:"not null;default:0" json:"lock_version"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (BOMProcessStep) TableName() string { return "bom_process_steps" }

// BOM3DEditorState 3D 编辑器场景状态（BOM Studio v4.7）
// 每个 BOM 独立保存 3D 场景：相机位置/目标、拆解系数、节点变换、显示颜色等
type BOM3DEditorState struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID       ID        `gorm:"type:varchar(36);not null;uniqueIndex" json:"bom_id"`
	SceneState  string    `gorm:"type:json;not null" json:"scene_state"`
	LockVersion int       `gorm:"not null;default:0" json:"lock_version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOM3DEditorState) TableName() string { return "bom_3d_editor_states" }
