package model

// 注意:本文件(bom_safety.go,v2)与 bom_guard.go(v3.2)并存:
//   - v2 表:bom_sandbox_sessions / bom_approval_requests / bom_operation_backups / bom_scope_passwords
//   - v3.2 表:bom_guard_sandbox_sessions / bom_guard_approval_requests / bom_guard_pre_snapshots /
//            bom_guard_operation_logs / bom_guard_approval_steps / bom_guard_risk_rules
// 两者职责不同,v2 是作用域密码+早期审核队列,v3.2 是独立 MySQL 沙箱+多级审批+全表快照;
// 后续统一迁到 v3.2 后再删除 v2,目前保留兼容(便于旧 service 仍可用)。

import "time"

// BOMSandboxSession 沙箱编辑会话
// 生命周期：active（编辑中）→ committed（已提交）/ discarded（已丢弃）/ expired（已过期）
// 沙箱镜像表（bom_sandbox_boms/bom_sandbox_bom_items 等）通过 session_id 关联，
// 服务层使用 db.Table("bom_sandbox_boms") 等方式操作镜像表，复用 BOM/BOMItem 模型，
// 避免嵌入主模型导致的关系字段数据隔离风险。
type BOMSandboxSession struct {
	ID                string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID             string     `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	Scope             string     `gorm:"size:20;not null" json:"scope"` // project/batch/product
	UserID            string     `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Status            string     `gorm:"size:20;not null;default:active;index" json:"status"` // active/committed/discarded/expired
	SourceBOMVersion  string     `gorm:"size:20" json:"source_bom_version,omitempty"`
	SourceLockVersion int        `gorm:"default:0" json:"source_lock_version"`
	CreatedAt         time.Time  `json:"created_at"`
	ExpiresAt         time.Time  `gorm:"not null;index" json:"expires_at"`
	CommittedAt       *time.Time `json:"committed_at,omitempty"`
	CommittedBy       *string    `gorm:"type:varchar(36)" json:"committed_by,omitempty"`
	CommitOperationID *string    `gorm:"type:varchar(36)" json:"commit_operation_id,omitempty"`
	ApprovalRequestID *string    `gorm:"type:varchar(36)" json:"approval_request_id,omitempty"`
	DiscardedAt       *time.Time `json:"discarded_at,omitempty"`
	Remark            string     `json:"remark,omitempty"`
}

func (BOMSandboxSession) TableName() string { return "bom_sandbox_sessions" }

// BOMScopePassword 作用域操作密码（二次防篡改）
// 按 BOM 作用域（project/batch/product）+ 实体ID 设置独立密码，
// 与用户级 OperationPasswordHash 形成双层校验。
type BOMScopePassword struct {
	ID              string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	Scope           string     `gorm:"size:20;not null;uniqueIndex:uk_scope_ref" json:"scope"`       // project/batch/product
	ScopeRefID      string     `gorm:"type:varchar(36);not null;default:global;uniqueIndex:uk_scope_ref" json:"scope_ref_id"` // 实体ID 或 global
	PasswordHash    string     `gorm:"size:255;not null" json:"-"`
	SetBy           string     `gorm:"type:varchar(36);not null" json:"set_by"`
	SetAt           time.Time  `json:"set_at"`
	UpdatedBy       *string    `gorm:"type:varchar(36)" json:"updated_by,omitempty"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
	LastVerifiedAt  *time.Time `json:"last_verified_at,omitempty"`
	LastVerifiedBy  *string    `gorm:"type:varchar(36)" json:"last_verified_by,omitempty"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
}

func (BOMScopePassword) TableName() string { return "bom_scope_passwords" }

// BOMOperationBackup 操作前备份（自动快照 + 回滚兜底）
// 一次逻辑操作（operation_id）可能影响多行，每行一条备份记录。
// 状态机：active（已备份）→ consumed（正常提交后消费）/ rolled_back（已回滚）
type BOMOperationBackup struct {
	ID            string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	OperationID   string     `gorm:"type:varchar(36);not null;index" json:"operation_id"`
	BOMID         string     `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	Scope         string     `gorm:"size:20;not null" json:"scope"`
	OpType        string     `gorm:"size:30;not null" json:"op_type"` // edit_item/delete_bom/delete_item/inheritance/rollback/restore
	Table         string     `gorm:"column:table_name;size:50;not null" json:"table_name"`
	RowID         string     `gorm:"type:varchar(36);not null" json:"row_id"`
	Action        string     `gorm:"size:20;not null" json:"action"` // insert/update/delete
	SnapshotJSON  *string    `gorm:"type:json" json:"snapshot_json,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	CreatedBy     string     `gorm:"type:varchar(36);not null" json:"created_by"`
	Status        string     `gorm:"size:20;default:active;index" json:"status"` // active/consumed/rolled_back
	RolledBackAt  *time.Time `json:"rolled_back_at,omitempty"`
	RolledBackBy  *string    `gorm:"type:varchar(36)" json:"rolled_back_by,omitempty"`
}

func (BOMOperationBackup) TableName() string { return "bom_operation_backups" }

// BOMApprovalRequest 高危操作审核请求
// 高危操作（delete_bom/delete_items/version_rollback/audit_restore/decompose/apply_template）
// 必须提交审核，批准后才写主库。
// 状态：pending（待审）→ approved（已批准）/ rejected（已拒绝）/ cancelled（已撤销）
type BOMApprovalRequest struct {
	ID                string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	OpType            string     `gorm:"size:30;not null" json:"op_type"` // delete_bom/delete_items/version_rollback/audit_restore/decompose/apply_template
	Scope             string     `gorm:"size:20;not null;index" json:"scope"`
	TargetBOMID       string     `gorm:"type:varchar(36);not null;index" json:"target_bom_id"`
	SandboxSessionID  *string    `gorm:"type:varchar(36)" json:"sandbox_session_id,omitempty"`
	Payload           string     `gorm:"type:json;not null" json:"payload"`
	BeforeSnapshotRef *string    `gorm:"type:varchar(36)" json:"before_snapshot_ref,omitempty"`
	RequesterID       string     `gorm:"type:varchar(36);not null;index" json:"requester_id"`
	RequesterName     string     `gorm:"size:100" json:"requester_name,omitempty"`
	Status            string     `gorm:"size:20;default:pending;index" json:"status"` // pending/approved/rejected/cancelled
	ApproverID        *string    `gorm:"type:varchar(36)" json:"approver_id,omitempty"`
	ApproverName      string     `gorm:"size:100" json:"approver_name,omitempty"`
	ApproverComment   string     `gorm:"type:text" json:"approver_comment,omitempty"`
	CreatedAt         time.Time  `gorm:"index" json:"created_at"`
	ApprovedAt        *time.Time `json:"approved_at,omitempty"`
	ResolvedAt        *time.Time `json:"resolved_at,omitempty"`
}

func (BOMApprovalRequest) TableName() string { return "bom_approval_requests" }

// 沙箱会话状态常量
const (
	SandboxStatusActive    = "active"
	SandboxStatusCommitted = "committed"
	SandboxStatusDiscarded = "discarded"
	SandboxStatusExpired   = "expired"
)

// 审核请求状态常量
const (
	ApprovalStatusPending   = "pending"
	ApprovalStatusApproved  = "approved"
	ApprovalStatusRejected  = "rejected"
	ApprovalStatusCancelled = "cancelled"
)

// 操作前备份状态常量
const (
	BackupStatusActive     = "active"
	BackupStatusConsumed   = "consumed"
	BackupStatusRolledBack = "rolled_back"
)

// 高危操作类型常量（需提交审核）
const (
	ApprovalOpDeleteBOM       = "delete_bom"
	ApprovalOpDeleteItems     = "delete_items"
	ApprovalOpVersionRollback = "version_rollback"
	ApprovalOpAuditRestore    = "audit_restore"
	ApprovalOpDecompose       = "decompose"
	ApprovalOpApplyTemplate   = "apply_template"
)
