package model

import (
	"time"
)

// BOM Scope 常量
const (
	BOMScopeProject = "project" // 项目级BOM
	BOMScopeBatch   = "batch"   // 批次级BOM
	BOMScopeProduct = "product" // 产品级BOM
)

// BOMInheritance BOM继承关系
type BOMInheritance struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ParentBOMID     ID        `gorm:"type:varchar(36);not null;index" json:"parent_bom_id"`
	ParentBOM       *BOM      `gorm:"foreignKey:ParentBOMID" json:"parent_bom,omitempty"`
	ChildBOMID      ID        `gorm:"type:varchar(36);not null;index" json:"child_bom_id"`
	ChildBOM        *BOM      `gorm:"foreignKey:ChildBOMID" json:"child_bom,omitempty"`
	InheritanceType string    `gorm:"size:20;not null;default:full" json:"inheritance_type"` // full/partial
	OverrideRules   []byte    `gorm:"type:json" json:"override_rules,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

func (BOMInheritance) TableName() string { return "bom_inheritances" }

// BOMAssembly BOM组装关系
type BOMAssembly struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	AssemblyBOMID  ID        `gorm:"type:varchar(36);not null;index" json:"assembly_bom_id"`
	AssemblyBOM    *BOM      `gorm:"foreignKey:AssemblyBOMID" json:"assembly_bom,omitempty"`
	ComponentBOMID ID        `gorm:"type:varchar(36);not null;index" json:"component_bom_id"`
	ComponentBOM   *BOM      `gorm:"foreignKey:ComponentBOMID" json:"component_bom,omitempty"`
	Quantity       float64   `gorm:"type:decimal(12,3);not null;default:1" json:"quantity"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
	Remark         string    `json:"remark"`
	CreatedAt      time.Time `json:"created_at"`
}

func (BOMAssembly) TableName() string { return "bom_assemblies" }

// BOMOverride BOM覆盖项
type BOMOverride struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ChildBOMID    ID        `gorm:"type:varchar(36);not null;index" json:"child_bom_id"`
	ChildBOM      *BOM      `gorm:"foreignKey:ChildBOMID" json:"child_bom,omitempty"`
	ParentItemID  ID        `gorm:"type:varchar(36);not null;index" json:"parent_item_id"`
	ParentItem    *BOMItem  `gorm:"foreignKey:ParentItemID" json:"parent_item,omitempty"`
	OverrideType  string    `gorm:"size:20;not null" json:"override_type"` // replace/modify/delete
	NewMaterialID *ID       `gorm:"type:varchar(36)" json:"new_material_id,omitempty"`
	NewMaterial   *Material `gorm:"foreignKey:NewMaterialID" json:"new_material,omitempty"`
	NewQuantity   *float64  `gorm:"type:decimal(12,3)" json:"new_quantity,omitempty"`
	NewUnitPrice  *float64  `gorm:"type:decimal(12,2)" json:"new_unit_price,omitempty"`
	NewRemark     string    `json:"new_remark"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

func (BOMOverride) TableName() string { return "bom_overrides" }
