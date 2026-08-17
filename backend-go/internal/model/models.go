package model

import (
	"time"

	"gorm.io/gorm"
)

type Base struct {
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Organization struct {
	ID       ID    `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code     string `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name     string `gorm:"size:100;not null" json:"name"`
	IsActive bool   `gorm:"default:true" json:"is_active"`
	Base
}

func (Organization) TableName() string { return "organizations" }

type User struct {
	ID                   ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	OrgID                *ID        `gorm:"type:varchar(36)" json:"org_id"`
	Username             string     `gorm:"size:50;uniqueIndex;not null" json:"username"`
	PasswordHash         string     `gorm:"size:255;not null" json:"-"`
	OperationPasswordHash string    `gorm:"size:255" json:"-"` // 二层防篡改操作密码（BOM写回/删除/拆解等敏感操作验证）
	DisplayName          string     `gorm:"size:100;not null" json:"display_name"`
	Email                string     `gorm:"size:100" json:"email"`
	IsActive             bool       `gorm:"default:true" json:"is_active"`
	LastLoginAt          *time.Time `json:"last_login_at"`
	Roles                []Role     `gorm:"many2many:user_roles" json:"roles,omitempty"`
	Base
}

func (User) TableName() string { return "users" }

type Role struct {
	ID          ID           `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code        string       `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name        string       `gorm:"size:100;not null" json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions" json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	ID     ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code   string `gorm:"size:100;uniqueIndex;not null" json:"code"`
	Name   string `gorm:"size:100;not null" json:"name"`
	Module string `gorm:"size:50;not null" json:"module"`
}

func (Permission) TableName() string { return "permissions" }

type Supplier struct {
	ID           ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code         string `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name         string `gorm:"size:200;not null" json:"name"`
	ContactName  string `gorm:"size:100" json:"contact_name"`
	ContactPhone string `gorm:"size:50" json:"contact_phone"`
	ContactEmail string `gorm:"size:100" json:"contact_email"`
	Address      string `json:"address"`
	Rating       float64 `gorm:"type:decimal(3,1);default:0" json:"rating"`
	Status       string `gorm:"size:20;default:active" json:"status"`
	CreatedBy    *ID    `gorm:"type:varchar(36)" json:"created_by"`
	Base
}

func (Supplier) TableName() string { return "suppliers" }

type Material struct {
	ID                  ID      `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code                string  `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name                string  `gorm:"size:200;not null" json:"name"`
	Spec                string  `gorm:"size:200" json:"spec"`
	Unit                string  `gorm:"size:20;default:pcs" json:"unit"`
	Category            string  `gorm:"size:50" json:"category"`
	// BOM深化：物料属性增强
	MaterialType        string  `gorm:"size:30;default:purchased_part" json:"material_type"`
	MakeOrBuy           string  `gorm:"size:20;default:buy" json:"make_or_buy"`
	DrawingNo           string  `gorm:"size:50" json:"drawing_no"`
	MaterialVersion     string  `gorm:"size:20;default:1.0" json:"material_version"`
	UnitPrice           float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price"`
	LeadTimeDays        int     `gorm:"default:7" json:"lead_time_days"`
	PreferredSupplierID *ID     `gorm:"type:varchar(36)" json:"preferred_supplier_id,omitempty"`
	IsVirtual           bool    `gorm:"default:false" json:"is_virtual"`
	IsAuxiliary         bool    `gorm:"default:false" json:"is_auxiliary"`
	IsKeyMaterial       bool    `gorm:"default:false" json:"is_key_material"`
	SafetyStock         float64 `gorm:"type:decimal(12,3);default:0" json:"safety_stock"`
	// BOM Studio 深化：组件库展示属性（v4.1）
	Icon         string `gorm:"size:50" json:"icon,omitempty"`
	Color        string `gorm:"size:20" json:"color,omitempty"`
	CustomFields string `gorm:"type:json" json:"custom_fields,omitempty"`
	Model3D      string `gorm:"column:model_3d;type:json" json:"model_3d,omitempty"`
	Base
}

func (Material) TableName() string { return "materials" }

type PurchaseOrder struct {
	ID              ID                  `gorm:"type:varchar(36);primaryKey" json:"id"`
	ParentOrderID   *ID                 `gorm:"type:varchar(36)" json:"parent_order_id,omitempty"`
	PurchaseOrderNo string              `gorm:"column:purchase_order_no;size:50;uniqueIndex;not null" json:"order_no"`
	SupplierID      ID                  `gorm:"type:varchar(36);not null" json:"supplier_id"`
	Supplier        *Supplier           `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	CorrelationID   ID                  `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ProjectID       *ID                 `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	ProjectName     string              `gorm:"-" json:"project_name,omitempty"`
	BatchID         *ID                 `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	Status          string              `gorm:"size:20;not null;default:draft" json:"status"`
	OrderDate       time.Time           `json:"order_date"`
	ExpectedDate    *time.Time          `json:"expected_date"`
	TotalAmount     float64             `gorm:"type:decimal(15,2);default:0" json:"total_amount"`
	Currency        string              `gorm:"size:3;default:CNY" json:"currency"`
	Remark          string              `json:"remark"`
	Items           []PurchaseOrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	CreatedBy       *ID                 `gorm:"type:varchar(36)" json:"created_by"`
	ApprovedBy      *ID                 `gorm:"type:varchar(36)" json:"approved_by"`
	ApprovedAt      *time.Time          `json:"approved_at"`
	Base
}

func (PurchaseOrder) TableName() string { return "purchase_orders" }

type PurchaseOrderItem struct {
	ID           ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	OrderID      ID         `gorm:"type:varchar(36);not null" json:"order_id"`
	MaterialID   ID         `gorm:"type:varchar(36);not null" json:"material_id"`
	Material     *Material  `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	Quantity     float64    `gorm:"type:decimal(12,3);not null" json:"quantity"`
	ReceivedQty  float64    `gorm:"type:decimal(12,3);default:0" json:"received_qty"`
	UnitPrice    float64    `gorm:"type:decimal(15,2);not null" json:"unit_price"`
	Amount       float64    `gorm:"type:decimal(15,2);not null" json:"amount"`
	LotNo        string     `gorm:"size:50" json:"lot_no"`
	ExpectedDate *time.Time `json:"expected_date"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (PurchaseOrderItem) TableName() string { return "purchase_order_items" }

type TraceabilityEvent struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EventID       ID        `gorm:"type:varchar(36);not null" json:"event_id"`
	EventType     string    `gorm:"size:80;not null" json:"event_type"`
	AggregateType string    `gorm:"size:50;not null" json:"aggregate_type"`
	AggregateID   string    `gorm:"type:varchar(64);not null" json:"aggregate_id"`
	CorrelationID *ID       `gorm:"type:varchar(36)" json:"correlation_id"`
	CausationID   *ID       `gorm:"type:varchar(36)" json:"causation_id"`
	EventData     []byte    `gorm:"type:json;not null" json:"event_data"`
	Metadata      []byte    `gorm:"type:json" json:"metadata"`
	UserID        *ID       `gorm:"type:varchar(36)" json:"user_id"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func (TraceabilityEvent) TableName() string { return "traceability_events" }
