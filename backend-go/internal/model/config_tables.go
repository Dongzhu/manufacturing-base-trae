package model

import (
	"time"
)

// NavigationMenu 导航菜单
type NavigationMenu struct {
	ID                 ID                `gorm:"type:varchar(36);primaryKey" json:"id"`
	ParentID           *ID               `gorm:"type:varchar(36);index" json:"parentId"`
	Code               string            `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name               string            `gorm:"size:100;not null" json:"name"`
	Path               string            `gorm:"size:200" json:"path"`
	Icon               string            `gorm:"size:50" json:"icon"`
	SortOrder          int               `gorm:"not null;default:0" json:"sortOrder"`
	IsGroup            bool              `gorm:"default:false" json:"isGroup"`
	IsActive           bool              `gorm:"default:true" json:"isActive"`
	RequiredPermission string            `gorm:"size:100" json:"requiredPermission"`
	MetaJSON           string            `gorm:"type:json" json:"metaJson"`
	CreatedAt          time.Time         `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt          time.Time         `gorm:"autoUpdateTime" json:"updatedAt"`

	// 关联
	Children []NavigationMenu `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// FieldModule 字段模块配置
type FieldModule struct {
	ID               ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ModuleKey        string    `gorm:"size:50;uniqueIndex;not null" json:"moduleKey"`
	ModuleName       string    `gorm:"size:100;not null" json:"moduleName"`
	ModuleType       string    `gorm:"size:30;not null;default:field" json:"moduleType"`
	Icon             string    `gorm:"size:50" json:"icon"`
	SortOrder        int       `gorm:"not null;default:0" json:"sortOrder"`
	IsActive         bool      `gorm:"default:true" json:"isActive"`
	SchemaDefinition string    `gorm:"type:json;not null" json:"schemaDefinition"`
	WorkflowConfig   string    `gorm:"type:json" json:"workflowConfig"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// EntityCapability 实体能力配置
type EntityCapability struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType     string    `gorm:"size:50;not null;index:idx_entity_type" json:"entityType"`
	CapabilityKey  string    `gorm:"size:50;not null" json:"capabilityKey"`
	CapabilityName string    `gorm:"size:100;not null" json:"capabilityName"`
	CapabilityType string    `gorm:"size:30;not null;default:action" json:"capabilityType"`
	Icon           string    `gorm:"size:50" json:"icon"`
	SortOrder      int       `gorm:"not null;default:0" json:"sortOrder"`
	IsActive       bool      `gorm:"default:true" json:"isActive"`
	ConfigJSON     string    `gorm:"type:json" json:"configJson"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// EntityLink 实体链接配置
type EntityLink struct {
	ID               ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SourceEntityType string    `gorm:"size:50;not null;index:idx_source_entity" json:"sourceEntityType"`
	TargetEntityType string    `gorm:"size:50;not null;index:idx_target_entity" json:"targetEntityType"`
	LinkType         string    `gorm:"size:30;not null" json:"linkType"`
	LinkName         string    `gorm:"size:100;not null" json:"linkName"`
	DisplayOrder     int       `gorm:"not null;default:0" json:"displayOrder"`
	IsActive         bool      `gorm:"default:true" json:"isActive"`
	ConfigJSON       string    `gorm:"type:json" json:"configJson"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// ProcessFlow 流程配置
type ProcessFlow struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	FlowKey     string    `gorm:"size:50;uniqueIndex;not null" json:"flowKey"`
	FlowName    string    `gorm:"size:100;not null" json:"flowName"`
	FlowType    string    `gorm:"size:30;not null;default:production" json:"flowType"`
	Stages      string    `gorm:"type:json;not null" json:"stages"`
	Transitions string    `gorm:"type:json" json:"transitions"`
	IsDefault   bool      `gorm:"default:false" json:"isDefault"`
	IsActive    bool      `gorm:"default:true" json:"isActive"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// DisplayLabel 显示标签配置
type DisplayLabel struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType   string    `gorm:"size:50;not null;index:idx_entity_labels" json:"entityType"`
	FieldName    string    `gorm:"size:50;not null" json:"fieldName"`
	LabelText    string    `gorm:"size:100;not null" json:"labelText"`
	LabelType    string    `gorm:"size:20;not null;default:field" json:"labelType"`
	DisplayOrder int       `gorm:"not null;default:0" json:"displayOrder"`
	IsActive     bool      `gorm:"default:true" json:"isActive"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// ImportExportTemplate 导入导出模板配置
type ImportExportTemplate struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateKey     string    `gorm:"size:50;uniqueIndex;not null" json:"templateKey"`
	TemplateName    string    `gorm:"size:100;not null" json:"templateName"`
	EntityType      string    `gorm:"size:50;not null;index" json:"entityType"`
	TemplateType    string    `gorm:"size:20;not null" json:"templateType"`
	ColumnConfig    string    `gorm:"type:json;not null" json:"columnConfig"`
	ValidationRules string    `gorm:"type:json" json:"validationRules"`
	DefaultValues   string    `gorm:"type:json" json:"defaultValues"`
	IsDefault       bool      `gorm:"default:false" json:"isDefault"`
	IsActive        bool      `gorm:"default:true" json:"isActive"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// DashboardWidget 仪表盘组件配置
type DashboardWidget struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	WidgetKey       string    `gorm:"size:50;uniqueIndex;not null" json:"widgetKey"`
	WidgetName      string    `gorm:"size:100;not null" json:"widgetName"`
	WidgetType      string    `gorm:"size:30;not null" json:"widgetType"`
	DataSource      string    `gorm:"size:100;not null" json:"dataSource"`
	ConfigJSON      string    `gorm:"type:json;not null" json:"configJson"`
	RefreshInterval int       `gorm:"default:60" json:"refreshInterval"`
	SortOrder       int       `gorm:"not null;default:0" json:"sortOrder"`
	IsActive        bool      `gorm:"default:true" json:"isActive"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// StateMachineConfig 状态机配置
type StateMachineConfig struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EntityType   string    `gorm:"size:50;uniqueIndex;not null" json:"entityType"`
	States       string    `gorm:"type:json;not null" json:"states"`
	Transitions  string    `gorm:"type:json;not null" json:"transitions"`
	InitialState string    `gorm:"size:30;not null" json:"initialState"`
	IsActive     bool      `gorm:"default:true" json:"isActive"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName 方法
func (NavigationMenu) TableName() string { return "navigation_menus" }
func (FieldModule) TableName() string { return "field_modules" }
func (EntityCapability) TableName() string { return "entity_capabilities" }
func (EntityLink) TableName() string { return "entity_links" }
func (ProcessFlow) TableName() string { return "process_flows" }
func (DisplayLabel) TableName() string { return "display_labels" }
func (ImportExportTemplate) TableName() string { return "import_export_templates" }
func (DashboardWidget) TableName() string { return "dashboard_widgets" }
func (StateMachineConfig) TableName() string { return "state_machine_configs" }
