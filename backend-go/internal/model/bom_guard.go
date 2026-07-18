// Package model — BOM 数据安全编辑与数据保护机制 v3.2 相关模型
// 对应 migration 032_bom_guard_schema.sql
//
// 注意:本文件中的表名使用 bom_guard_ 前缀,与 bom_safety.go 中的
// bom_sandbox_sessions / bom_approval_requests 区分(v2 与 v3 并存)。
package model

import "time"

// =============================================================================
// 1) BOMGuardPreSnapshot 操作前全表 JSON 快照
// =============================================================================

type BOMGuardPreSnapshot struct {
	ID          string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	SessionID   string     `gorm:"type:varchar(36);not null;index" json:"session_id"`
	BOMID       string     `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOMScope    string     `gorm:"type:varchar(36);not null" json:"bom_scope"`
	Table       string     `gorm:"column:table_name;type:varchar(64);not null" json:"table_name"`
	RowCount    int        `gorm:"not null" json:"row_count"`
	PayloadJSON string     `gorm:"type:longtext;not null" json:"payload_json"`
	PayloadHash string     `gorm:"type:char(64);not null" json:"payload_hash"`
	CreatedBy   string     `gorm:"type:varchar(36);not null" json:"created_by"`
	CreatedAt   time.Time  `gorm:"not null" json:"created_at"`
	ExpireAt    time.Time  `gorm:"not null;index" json:"expire_at"`
	ConsumedAt  *time.Time `json:"consumed_at,omitempty"`
}

func (BOMGuardPreSnapshot) TableName() string { return "bom_guard_pre_snapshots" }

// =============================================================================
// 2) BOMGuardOperationLog 操作日志
// =============================================================================

// 操作类型常量(v3.2)
const (
	BOMGuardOpRead             = "read"
	BOMGuardOpSandboxEdit      = "sandbox_edit"
	BOMGuardOpValidate         = "validate"
	BOMGuardOpBackup           = "backup"
	BOMGuardOpPermCheck        = "perm_check"
	BOMGuardOpApprovalRequest  = "approval_request"
	BOMGuardOpApprovalReview   = "approval_review"
	BOMGuardOpApprovalApprove  = "approval_approve"
	BOMGuardOpApprovalReject   = "approval_reject"
	BOMGuardOpStaging          = "staging"
	BOMGuardOpStagingVerify    = "staging_verify"
	BOMGuardOpCommit           = "commit"
	BOMGuardOpRollback         = "rollback"
	BOMGuardOpRestore          = "restore"
	BOMGuardOpSessionOpen      = "session_open"
	BOMGuardOpSessionClose     = "session_close"
	BOMGuardOpRebuild          = "sandbox_rebuild"
)

// 操作结果
const (
	BOMGuardResultSuccess = "success"
	BOMGuardResultFail    = "fail"
	BOMGuardResultDenied  = "denied"
	BOMGuardResultPending = "pending"
)

type BOMGuardOperationLog struct {
	ID         string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	SessionID  *string   `gorm:"type:varchar(36);index" json:"session_id,omitempty"`
	ActorID    string    `gorm:"type:varchar(36);not null" json:"actor_id"`
	Action     string    `gorm:"type:varchar(40);not null" json:"action"`
	EntityType string    `gorm:"type:varchar(40);not null" json:"entity_type"`
	EntityID   *string   `gorm:"type:varchar(36)" json:"entity_id,omitempty"`
	BOMID      *string   `gorm:"type:varchar(36);index" json:"bom_id,omitempty"`
	BOMScope   *string   `gorm:"type:varchar(36)" json:"bom_scope,omitempty"`
	Result     string    `gorm:"type:varchar(36);not null" json:"result"`
	ErrorMsg   string    `gorm:"type:text" json:"error_msg,omitempty"`
	Payload    []byte    `gorm:"type:json" json:"payload,omitempty"`
	IP         string    `gorm:"type:varchar(64)" json:"ip,omitempty"`
	UserAgent  string    `gorm:"type:varchar(255)" json:"user_agent,omitempty"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`
}

func (BOMGuardOperationLog) TableName() string { return "bom_guard_operation_logs" }

// =============================================================================
// 3) BOMGuardApprovalRequest 多级审批请求(v3.2)
// =============================================================================

const (
	BOMGuardRiskLow  = "low"
	BOMGuardRiskMid  = "mid"
	BOMGuardRiskHigh = "high"
)

const (
	BOMGuardApprovalPending   = "pending"
	BOMGuardApprovalReviewing = "reviewing"
	BOMGuardApprovalApproved  = "approved"
	BOMGuardApprovalRejected  = "rejected"
	BOMGuardApprovalCanceled  = "canceled"
)

type BOMGuardApprovalRequest struct {
	ID                  string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	SessionID           string     `gorm:"type:varchar(36);not null" json:"session_id"`
	BOMID               string     `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOMScope            string     `gorm:"type:varchar(36);not null" json:"bom_scope"`
	Action              string     `gorm:"type:varchar(30);not null" json:"action"`
	RiskLevel           string     `gorm:"type:varchar(10);not null" json:"risk_level"`
	Status              string     `gorm:"type:varchar(36);not null;default:pending" json:"status"`
	RequesterID         string     `gorm:"type:varchar(36);not null" json:"requester_id"`
	RequestReason       string     `gorm:"type:text" json:"request_reason,omitempty"`
	LevelPasswordHashes []byte     `gorm:"type:json" json:"level_password_hashes,omitempty"`
	CurrentLevel        int        `gorm:"not null;default:1" json:"current_level"`
	RequiredLevels      int        `gorm:"not null" json:"required_levels"`
	CreatedAt           time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"not null" json:"updated_at"`
	CompletedAt         *time.Time `json:"completed_at,omitempty"`
}

func (BOMGuardApprovalRequest) TableName() string { return "bom_guard_approval_requests" }

// =============================================================================
// 4) BOMGuardApprovalStep 多级审批步骤
// =============================================================================

const (
	BOMGuardRoleReviewer = "bom_reviewer"
	BOMGuardRoleApprover = "bom_approver"
	BOMGuardRoleAdmin    = "bom_admin"
)

const (
	BOMGuardStepPending  = "pending"
	BOMGuardStepApproved = "approved"
	BOMGuardStepRejected = "rejected"
)

type BOMGuardApprovalStep struct {
	ID               string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	RequestID        string     `gorm:"type:varchar(36);not null;index" json:"request_id"`
	Level            int        `gorm:"not null" json:"level"`
	RoleRequired     string     `gorm:"type:varchar(40);not null" json:"role_required"`
	PasswordRequired bool       `gorm:"not null" json:"password_required"`
	Status           string     `gorm:"type:varchar(36);not null;default:pending" json:"status"`
	ReviewerID       *string    `gorm:"type:varchar(36)" json:"reviewer_id,omitempty"`
	ReviewComment    string     `gorm:"type:text" json:"review_comment,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
}

func (BOMGuardApprovalStep) TableName() string { return "bom_guard_approval_steps" }

// =============================================================================
// 5) BOMGuardSandboxSession 沙箱编辑会话(v3.2)
// =============================================================================

const (
	BOMGuardSessionEditing      = "editing"
	BOMGuardSessionValidating   = "validating"
	BOMGuardSessionBackedUp     = "backed_up"
	BOMGuardSessionAwaitingAppr = "awaiting_approval"
	BOMGuardSessionStaging      = "staging"
	BOMGuardSessionStaged       = "staged"
	BOMGuardSessionCommitting   = "committing"
	BOMGuardSessionCommitted    = "committed"
	BOMGuardSessionRolledBack   = "rolled_back"
	BOMGuardSessionExpired      = "expired"
	BOMGuardSessionFailed       = "failed"
)

type BOMGuardSandboxSession struct {
	ID             string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID         string     `gorm:"type:varchar(36);not null;index" json:"user_id"`
	BOMID          string     `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOMScope       string     `gorm:"type:varchar(36);not null" json:"bom_scope"`
	Status         string     `gorm:"type:varchar(36);not null;default:editing" json:"status"`
	EditsJSON      string     `gorm:"type:longtext;not null" json:"edits_json"`
	BaseSnapshotID *string    `gorm:"type:varchar(36)" json:"base_snapshot_id,omitempty"`
	CreatedAt      time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"not null" json:"updated_at"`
	ExpireAt       time.Time  `gorm:"not null;index" json:"expire_at"`
}

func (BOMGuardSandboxSession) TableName() string { return "bom_guard_sandbox_sessions" }

// =============================================================================
// 6) BOMGuardRiskRule 风险等级规则
// =============================================================================

type BOMGuardRiskRule struct {
	ID             string `gorm:"type:varchar(36);primaryKey" json:"id"`
	Action         string `gorm:"type:varchar(30);not null" json:"action"`
	BOMScope       string `gorm:"type:varchar(36);not null" json:"bom_scope"`
	RiskLevel      string `gorm:"type:varchar(10);not null" json:"risk_level"`
	RequiredLevels int    `gorm:"not null" json:"required_levels"`
	Description    string `gorm:"type:varchar(255)" json:"description,omitempty"`
}

func (BOMGuardRiskRule) TableName() string { return "bom_guard_risk_rules" }

// =============================================================================
// 7) BOMGuardEditOp 单条编辑操作
// =============================================================================

type BOMGuardEditOp struct {
	Op         string                 `json:"op"`
	EntityType string                 `json:"entity_type"`
	EntityID   string                 `json:"entity_id,omitempty"`
	OldValue   map[string]interface{} `json:"old_value,omitempty"`
	NewValue   map[string]interface{} `json:"new_value,omitempty"`
	Reason     string                 `json:"reason,omitempty"`
}
