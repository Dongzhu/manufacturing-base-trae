package model

import "time"

// BOMSyncRule 三级 BOM 同步规则
// 用于在三级 BOM 之间定义自动同步策略：项目→批次→产品 单向/双向同步。
type BOMSyncRule struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SourceBOMID   ID        `gorm:"type:varchar(36);not null;index" json:"source_bom_id"`
	SourceScope   string    `gorm:"size:20;not null" json:"source_scope"`
	TargetBOMID   ID        `gorm:"type:varchar(36);not null;index" json:"target_bom_id"`
	TargetScope   string    `gorm:"size:20;not null" json:"target_scope"`
	SyncDirection string    `gorm:"size:20;not null;default:downward" json:"sync_direction"` // upward/downward/bidirectional
	SyncStrategy  string    `gorm:"size:30;not null;default:incremental" json:"sync_strategy"` // full/incremental/manual
	ConflictRule  string    `gorm:"size:30;default:source_wins" json:"conflict_rule"`         // source_wins/target_wins/manual
	AutoNotify    bool      `gorm:"default:true" json:"auto_notify"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	LastSyncAt      *time.Time `json:"last_sync_at,omitempty"`
	SyncRetryCount  int        `gorm:"default:0" json:"sync_retry_count"`
	SyncLastError   string     `gorm:"type:text" json:"sync_last_error,omitempty"`
	SyncNextRetryAt *time.Time `json:"sync_next_retry_at,omitempty"`
	Remark          string     `json:"remark"`
	CreatedBy       *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (BOMSyncRule) TableName() string { return "bom_sync_rules" }

// BOMChangeNotification 变更通知记录
type BOMChangeNotification struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID         ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOMScope      string    `gorm:"size:20;not null" json:"bom_scope"`
	ChangeType    string    `gorm:"size:30;not null" json:"change_type"`     // create/update/delete/quantity/structure
	AffectedItems []byte    `gorm:"type:json" json:"affected_items,omitempty"`
	RelatedBOMs   []byte    `gorm:"type:json" json:"related_boms,omitempty"` // 关联到的其他BOM
	OldValue      []byte    `gorm:"type:json" json:"old_value,omitempty"`
	NewValue      []byte    `gorm:"type:json" json:"new_value,omitempty"`
	Severity      string    `gorm:"size:20;default:info" json:"severity"`     // info/warning/critical
	Status        string    `gorm:"size:20;default:pending" json:"status"`    // pending/acknowledged/resolved/ignored
	NotifiedAt    *time.Time `json:"notified_at,omitempty"`
	AcknowledgedBy *ID      `gorm:"type:varchar(36)" json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	Remark        string    `json:"remark"`
	ChangedBy     *ID       `gorm:"type:varchar(36)" json:"changed_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func (BOMChangeNotification) TableName() string { return "bom_change_notifications" }

// BOMConfigTemplate 组态配置模板
// 支持定义条件逻辑、计算公式、自定义引用规则
type BOMConfigTemplate struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	Name            string    `gorm:"size:100;not null" json:"name"`
	Code            string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Description     string    `gorm:"type:text" json:"description"`
	IndustryType    string    `gorm:"size:30;not null;default:manufacturing" json:"industry_type"`
	Scope           string    `gorm:"size:20;not null;default:product" json:"scope"`
	TemplateData    []byte    `gorm:"type:json;not null" json:"template_data"`     // 物料项、规则、公式
	Formulas        []byte    `gorm:"type:json" json:"formulas,omitempty"`         // 计算公式集合
	ReferenceRules  []byte    `gorm:"type:json" json:"reference_rules,omitempty"` // 引用规则
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	UsageCount      int       `gorm:"default:0" json:"usage_count"`
	Tags            string    `gorm:"size:255" json:"tags"`
	Version         string    `gorm:"size:20;default:1.0" json:"version"`
	CreatedBy       *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (BOMConfigTemplate) TableName() string { return "bom_config_templates" }

// BOMConfigRule 组态规则
// 支持基于条件逻辑动态生成 BOM 结构
type BOMConfigRule struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateID  ID        `gorm:"type:varchar(36);not null;index" json:"template_id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	RuleType    string    `gorm:"size:30;not null" json:"rule_type"`   // condition/formula/reference/calculation
	Priority    int       `gorm:"default:0" json:"priority"`
	Condition   []byte    `gorm:"type:json" json:"condition,omitempty"`    // 条件表达式 {"field":"qty","op":">","value":10}
	Action      []byte    `gorm:"type:json" json:"action,omitempty"`      // 执行动作 {"type":"add_item","material":"MAT-001","qty":1}
	Formula     string    `gorm:"type:text" json:"formula,omitempty"`      // 计算公式 "qty * 1.2 + 0.5"
	TargetField string    `gorm:"size:50" json:"target_field,omitempty"`   // 公式作用字段
	Description string    `gorm:"type:text" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOMConfigRule) TableName() string { return "bom_config_rules" }

// BOMBatchOperation 批量操作记录
type BOMBatchOperation struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	OperationType string  `gorm:"size:30;not null" json:"operation_type"` // batch_create/batch_update/batch_delete/batch_import
	TargetType  string    `gorm:"size:30;not null" json:"target_type"`   // bom/bom_item/material
	TotalCount  int       `gorm:"not null" json:"total_count"`
	SuccessCount int      `gorm:"default:0" json:"success_count"`
	FailedCount int       `gorm:"default:0" json:"failed_count"`
	Payload     []byte    `gorm:"type:json" json:"payload,omitempty"`
	Result      []byte    `gorm:"type:json" json:"result,omitempty"`
	Status      string    `gorm:"size:20;default:processing" json:"status"` // processing/success/partial/failed
	ErrorLog    string    `gorm:"type:text" json:"error_log,omitempty"`
	DurationMs  int64     `gorm:"default:0" json:"duration_ms"`
	CreatedBy   *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func (BOMBatchOperation) TableName() string { return "bom_batch_operations" }
