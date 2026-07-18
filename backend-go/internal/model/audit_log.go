// Package model — 通用审计日志模型
// 对应数据库表 audit_logs,记录所有业务实体的增删改操作
package model

import "time"

// AuditLog 通用审计日志
// 用于追踪所有关键业务实体(项目/合同/生产/采购/发票/发货/库存/BOM等)的变更历史
type AuditLog struct {
	ID           string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID       string    `gorm:"type:char(36);index" json:"user_id,omitempty"`
	Action       string    `gorm:"type:varchar(50);not null" json:"action"`
	ResourceType string    `gorm:"type:varchar(50);not null;index" json:"resource_type"`
	ResourceID   string    `gorm:"type:char(36);index" json:"resource_id,omitempty"`
	BeforeData   []byte    `gorm:"type:json" json:"before_data,omitempty"`
	AfterData    []byte    `gorm:"type:json" json:"after_data,omitempty"`
	IP           string    `gorm:"type:varchar(45)" json:"ip,omitempty"`
	UserAgent    string    `gorm:"type:text" json:"user_agent,omitempty"`
	Method       string    `gorm:"type:varchar(10)" json:"method,omitempty"`
	Path         string    `gorm:"type:varchar(500)" json:"path,omitempty"`
	HTTPStatus   int       `gorm:"type:int" json:"http_status,omitempty"`
	Result       string    `gorm:"type:varchar(20)" json:"result,omitempty"`
	CreatedAt    time.Time `gorm:"not null;index" json:"created_at"`

	// 业务上下文(便于快速过滤/查询,冗余字段)
	ProjectID string `gorm:"type:varchar(36);index" json:"project_id,omitempty"`
	RequestID string `gorm:"type:varchar(64);index" json:"request_id,omitempty"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// 操作类型常量
const (
	AuditActionCreate   = "create"
	AuditActionUpdate   = "update"
	AuditActionDelete   = "delete"
	AuditActionRead     = "read"
	AuditActionImport   = "import"
	AuditActionExport   = "export"
	AuditActionCommit   = "commit"
	AuditActionRollback = "rollback"
)

// 受保护的关键资源类型
const (
	AuditResourceProject         = "project"
	AuditResourceBatch           = "batch"
	AuditResourceProduct         = "product"
	AuditResourceMaterial        = "material"
	AuditResourceContract        = "contract"
	AuditResourcePurchaseOrder   = "purchase_order"
	AuditResourceSalesOrder      = "sales_order"
	AuditResourceProductionOrder = "production_order"
	AuditResourceBOM             = "bom"
	AuditResourceBOMItem         = "bom_item"
	AuditResourceInvoice         = "invoice"
	AuditResourcePayment         = "payment"
	AuditResourceShipment        = "shipment"
	AuditResourceInventory       = "inventory"
	AuditResourceQuality         = "quality_inspection"
	AuditResourceCustomer        = "customer"
	AuditResourceSupplier        = "supplier"
	AuditResourceUser            = "user"
	AuditResourceRole            = "role"
	AuditResourceTemplate        = "template"
	AuditResourceSignature       = "signature"
)
