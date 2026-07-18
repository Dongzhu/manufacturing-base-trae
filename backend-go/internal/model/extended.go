package model

import (
	"time"
)

type Product struct {
	ID       ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code     string `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name     string `gorm:"size:200;not null" json:"name"`
	Spec     string `gorm:"size:200" json:"spec"`
	Unit     string `gorm:"size:20;default:pcs" json:"unit"`
	Category string `gorm:"size:50" json:"category"`
	Base
}

func (Product) TableName() string { return "products" }

type BOM struct {
	ID                 ID                     `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProductID          *ID                    `gorm:"type:varchar(36);index" json:"product_id,omitempty"` // v4.3: nullable for project/batch-level BOM
	Product            *Product               `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	BomNo              string                 `gorm:"size:50;uniqueIndex" json:"bom_no"`
	BomType            string                 `gorm:"size:20;not null;default:mbom" json:"bom_type"`
	BomScope           string                 `gorm:"size:20;not null;default:product;index" json:"bom_scope"` // project/batch/product
	IndustryType       string                 `gorm:"size:20;not null;default:manufacturing" json:"industry_type"`
	ProjectID          *ID                    `gorm:"type:varchar(36);index" json:"project_id,omitempty"`
	Project            *Project               `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	BatchID            *ID                    `gorm:"type:varchar(36);index" json:"batch_id,omitempty"`
	Batch              *GoodsBatch            `gorm:"foreignKey:BatchID" json:"batch,omitempty"`
	CorrelationID      *ID                    `gorm:"type:varchar(36);index" json:"correlation_id,omitempty"`
	Version            string                 `gorm:"size:20;not null;default:1.0" json:"version"`
	IsActive           bool                   `gorm:"default:false" json:"is_active"`
	Status             string                 `gorm:"size:20;default:draft" json:"status"`
	EffectiveDate      *time.Time             `json:"effective_date"`
	ExpiryDate         *time.Time             `json:"expiry_date"`
	ChangeReason       string                 `json:"change_reason"`
	ParentBOMID        *ID                    `gorm:"type:varchar(36)" json:"parent_bom_id,omitempty"`
	SourceBOMID        *ID                    `gorm:"type:varchar(36)" json:"source_bom_id,omitempty"`
	BOMLevel           string                 `gorm:"size:20;default:production" json:"bom_level"`
	CreatedBy          *ID                    `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	ApprovedBy         *ID                    `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt         *time.Time             `json:"approved_at,omitempty"`
	MaterialCost       float64                `gorm:"type:decimal(15,2);default:0" json:"material_cost"`
	LaborCost          float64                `gorm:"type:decimal(15,2);default:0" json:"labor_cost"`
	OverheadCost       float64                `gorm:"type:decimal(15,2);default:0" json:"overhead_cost"`
	TotalCost          float64                `gorm:"type:decimal(15,2);default:0" json:"total_cost"`
	Currency           string                 `gorm:"size:3;default:CNY" json:"currency"`
	IsReference        bool                   `gorm:"default:false" json:"is_reference"`
	Remark             string                 `json:"remark"`
	Items              []BOMItem              `gorm:"foreignKey:BOMID" json:"items,omitempty"`
	Subsystems         []BOMSubsystem         `gorm:"foreignKey:BOMID" json:"subsystems,omitempty"`
	Routes             []BOMRoute             `gorm:"foreignKey:BOMID" json:"routes,omitempty"`
	InstallationPoints []BOMInstallationPoint `gorm:"foreignKey:BOMID" json:"installation_points,omitempty"`
	CostBreakdown      []BOMCostBreakdown     `gorm:"foreignKey:BOMID" json:"cost_breakdown,omitempty"`
	Changes            []BOMChange            `gorm:"foreignKey:BOMID" json:"changes,omitempty"`
	// 乐观锁版本号（用于并发编辑冲突检测；每次成功 UPDATE 自增 1）
	LockVersion int       `gorm:"default:0" json:"lock_version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOM) TableName() string { return "boms" }

type BOMItem struct {
	ID           ID            `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID        ID            `gorm:"type:varchar(36);not null" json:"bom_id"`
	BOM          *BOM          `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	SubsystemID  *ID           `gorm:"type:varchar(36)" json:"subsystem_id"`
	Subsystem    *BOMSubsystem `gorm:"foreignKey:SubsystemID" json:"subsystem,omitempty"`
	MaterialID   ID            `gorm:"type:varchar(36);not null" json:"material_id"`
	Material     *Material     `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	ParentItemID *ID           `gorm:"type:varchar(36)" json:"parent_item_id,omitempty"`
	Level        int           `gorm:"not null;default:4" json:"level"`
	// v4.2 BOM Studio 深化：行级规格覆盖
	Spec string `gorm:"size:200" json:"spec,omitempty"`
	// 基础属性增强
	ItemType        string `gorm:"size:30;default:part" json:"item_type"`
	ItemNo          string `gorm:"size:30" json:"item_no"`
	DrawingNo       string `gorm:"size:50" json:"drawing_no"`
	MaterialVersion string `gorm:"size:20" json:"material_version"`
	MakeOrBuy       string `gorm:"size:20;default:buy" json:"make_or_buy"`
	IsVirtual       bool   `gorm:"default:false" json:"is_virtual"`
	IsAuxiliary     bool   `gorm:"default:false" json:"is_auxiliary"`
	IsCritical      bool   `gorm:"default:false" json:"is_critical"`
	IsKeyPart       bool   `gorm:"default:false" json:"is_key_part"`
	LeadTimeDays    int    `gorm:"default:0" json:"lead_time_days"`
	// 工序相关
	ProcessStage string  `gorm:"size:30" json:"process_stage"`
	SubProcess   string  `gorm:"size:30" json:"sub_process"`
	Workstation  string  `gorm:"size:50" json:"workstation"`
	OperationSeq int     `gorm:"default:0" json:"operation_seq"`
	SetupMinutes float64 `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
	RunMinutes   float64 `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
	LaborMinutes float64 `gorm:"type:decimal(8,2);default:0" json:"labor_minutes"`
	ToolingCode  string  `gorm:"size:50" json:"tooling_code"`
	// 位置与排序
	PositionNo string `gorm:"size:30" json:"position_no"`
	SortOrder  int    `gorm:"default:0" json:"sort_order"`
	// 数量与损耗
	Quantity              float64 `gorm:"type:decimal(12,3);not null" json:"quantity"`
	Unit                  string  `gorm:"size:20;default:pcs" json:"unit"`
	ScrapRate             float64 `gorm:"type:decimal(5,2);default:0" json:"scrap_rate"`
	ConstructionScrapRate float64 `gorm:"type:decimal(5,2);default:0" json:"construction_scrap_rate"`
	// 成本
	UnitPrice       float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price"`
	TotalPrice      float64 `gorm:"type:decimal(15,2);default:0" json:"total_price"`
	UnitPriceQuoted float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price_quoted"`
	// 供应
	SupplierID *ID `gorm:"type:varchar(36)" json:"supplier_id,omitempty"`
	// 工程BOM专用字段
	InstallationPoint string  `gorm:"size:100" json:"installation_point"`
	PointCode         string  `gorm:"size:50" json:"point_code"`
	CableLength       float64 `gorm:"type:decimal(10,2);default:0" json:"cable_length"`
	CableSpec         string  `gorm:"size:100" json:"cable_spec"`
	// 扩展字段（v4.2 BOM Studio 深化）
	CustomFields *string `gorm:"type:json" json:"custom_fields,omitempty"`
	Model3D      *string `gorm:"column:model_3d;type:json" json:"model_3d,omitempty"`
	MaterialType string  `gorm:"size:30" json:"material_type,omitempty"`
	Remark       string  `gorm:"type:text" json:"remark,omitempty"`
	// 关联
	Substitutes        []BOMItemSubstitute    `gorm:"foreignKey:BOMItemID" json:"substitutes,omitempty"`
	Processes          []BOMItemProcess       `gorm:"foreignKey:BOMItemID" json:"processes,omitempty"`
	OperationMaterials []BOMOperationMaterial `gorm:"foreignKey:BOMItemID" json:"operation_materials,omitempty"`
	Children           []BOMItem              `gorm:"foreignKey:ParentItemID" json:"children,omitempty"`
	SubstituteCount    int                    `gorm:"default:0" json:"substitute_count"`
	// 乐观锁版本号（用于并发编辑冲突检测；每次成功 UPDATE 自增 1）
	LockVersion int       `gorm:"default:0" json:"lock_version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOMItem) TableName() string { return "bom_items" }

type ProductionOrder struct {
	ID                ID           `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProductionOrderNo string       `gorm:"column:production_order_no;size:50;uniqueIndex;not null" json:"order_no"`
	ProductID         ID           `gorm:"type:varchar(36);not null" json:"product_id"`
	Product           *Product     `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	BOMID             *ID          `gorm:"type:varchar(36)" json:"bom_id"`
	BOM               *BOM         `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	CorrelationID     ID           `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ProjectID         *ID          `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	ProjectName       string       `gorm:"-" json:"project_name,omitempty"`
	BatchID           *ID          `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	Status            string       `gorm:"size:20;not null;default:planned" json:"status"`
	PlannedQty        int          `gorm:"not null;default:1" json:"planned_qty"`
	ActualQty         int          `gorm:"default:0" json:"actual_qty"`
	StartDate         *time.Time   `json:"start_date"`
	EndDate           *time.Time   `json:"end_date"`
	Remark            string       `json:"remark"`
	WorkReports       []WorkReport `gorm:"foreignKey:OrderID" json:"work_reports,omitempty"`
	CreatedBy         *ID          `gorm:"type:varchar(36)" json:"created_by"`
	Base
}

func (ProductionOrder) TableName() string { return "production_orders" }

type WorkReport struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	OrderID      ID        `gorm:"type:varchar(36);not null" json:"order_id"`
	OperationSeq int       `gorm:"default:1" json:"operation_seq"`
	Qty          int       `gorm:"not null" json:"qty"`
	Remark       string    `json:"remark"`
	ReportedBy   *ID       `gorm:"type:varchar(36)" json:"reported_by"`
	ReportedAt   time.Time `json:"reported_at"`
}

func (WorkReport) TableName() string { return "work_reports" }

type QualityTemplate struct {
	ID               ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateCode     string `gorm:"size:50;uniqueIndex;not null" json:"template_code"`
	TemplateName     string `gorm:"size:100;not null" json:"template_name"`
	TemplateType     string `gorm:"size:20;not null" json:"template_type"`
	Description      string `gorm:"type:text" json:"description"`
	Category         string `gorm:"size:50;not null;default:custom;index" json:"category"`
	SchemaDefinition []byte `gorm:"type:json;not null" json:"schema_definition"`
	LayoutConfig     []byte `gorm:"type:json" json:"layout_config"`
	HTMLTemplate     string `gorm:"type:longtext" json:"html_template"`
	// 新增：主题与品牌元数据字段（渲染时使用；迁移未同步时为空字符串即可）
	ThemeColor  string    `gorm:"-" json:"theme_color"`
	BrandName   string    `gorm:"-" json:"brand_name"`
	LogoDataURL string    `gorm:"-" json:"logo_data_url"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	IsPreset    bool      `gorm:"not null;default:false;index" json:"is_preset"`
	IsActive    bool      `gorm:"not null;default:true;index" json:"is_active"`
	Tags        string    `gorm:"size:255" json:"tags"`
	Version     int       `gorm:"default:1" json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (QualityTemplate) TableName() string { return "quality_templates" }

type QualityInspection struct {
	ID                ID               `gorm:"type:varchar(36);primaryKey" json:"id"`
	InspectionNo      string           `gorm:"size:50;uniqueIndex;not null" json:"inspection_no"`
	TemplateID        *ID              `gorm:"type:varchar(36)" json:"template_id"`
	Template          *QualityTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	InspectionType    string           `gorm:"size:20;not null" json:"inspection_type"`
	SourceType        string           `gorm:"size:30;not null" json:"source_type"`
	SourceID          ID               `gorm:"type:varchar(36);not null" json:"source_id"`
	CorrelationID     *ID              `gorm:"type:varchar(36)" json:"correlation_id"`
	ProjectID         *ID              `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID           *ID              `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	Result            string           `gorm:"size:20;default:pending" json:"result"`
	Measurements      []byte           `gorm:"type:json" json:"measurements"`
	DefectCount       int              `gorm:"default:0" json:"defect_count"`
	InspectorID       *ID              `gorm:"type:varchar(36)" json:"inspector_id"`
	InspectionDate    time.Time        `json:"inspection_date"`
	IsReportGenerated bool             `gorm:"type:tinyint(1);default:0" json:"is_report_generated"`
	ReportURL         string           `json:"report_url"`
	PDFReportURL      string           `json:"pdf_report_url"`
	Remark            string           `json:"remark"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

func (QualityInspection) TableName() string { return "quality_inspections" }

type Warehouse struct {
	ID        ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code      string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Type      string    `gorm:"size:20;not null;default:raw" json:"type"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Warehouse) TableName() string { return "warehouses" }

type Inventory struct {
	ID          ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	MaterialID  ID         `gorm:"type:varchar(36);not null" json:"material_id"`
	Material    *Material  `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	WarehouseID ID         `gorm:"type:varchar(36);not null" json:"warehouse_id"`
	Warehouse   *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	LotNo       string     `gorm:"size:50;not null;default:''" json:"lot_no"`
	Quantity    float64    `gorm:"type:decimal(12,3);not null;default:0" json:"quantity"`
	ReservedQty float64    `gorm:"type:decimal(12,3);not null;default:0" json:"reserved_qty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Inventory) TableName() string { return "inventory" }

type InventoryTransaction struct {
	ID              ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	TransactionNo   string     `gorm:"size:50;uniqueIndex;not null" json:"transaction_no"`
	MaterialID      ID         `gorm:"type:varchar(36);not null" json:"material_id"`
	Material        *Material  `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	WarehouseID     ID         `gorm:"type:varchar(36);not null" json:"warehouse_id"`
	Warehouse       *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	LotNo           string     `gorm:"size:50;not null;default:''" json:"lot_no"`
	TransactionType string     `gorm:"size:20;not null" json:"transaction_type"`
	Quantity        float64    `gorm:"type:decimal(12,3);not null" json:"quantity"`
	BeforeQty       float64    `gorm:"type:decimal(12,3)" json:"before_qty"`
	AfterQty        float64    `gorm:"type:decimal(12,3)" json:"after_qty"`
	SourceType      string     `gorm:"size:30" json:"source_type"`
	SourceID        *ID        `gorm:"type:varchar(36)" json:"source_id"`
	ReferenceNo     string     `gorm:"size:50" json:"reference_no"`
	ProjectID       *ID        `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	CorrelationID   *ID        `gorm:"type:varchar(36)" json:"correlation_id,omitempty"`
	BatchID         *ID        `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CreatedBy       *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
}

func (InventoryTransaction) TableName() string { return "inventory_transactions" }

type TransferOrder struct {
	ID            ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	TransferNo    string     `gorm:"size:50;uniqueIndex;not null" json:"transfer_no"`
	FromProjectID ID         `gorm:"type:varchar(36);not null" json:"from_project_id"`
	ToProjectID   ID         `gorm:"type:varchar(36);not null" json:"to_project_id"`
	MaterialID    ID         `gorm:"type:varchar(36);not null" json:"material_id"`
	Material      *Material  `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	WarehouseID   ID         `gorm:"type:varchar(36);not null" json:"warehouse_id"`
	Warehouse     *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	Quantity      float64    `gorm:"type:decimal(12,3);not null" json:"quantity"`
	LotNo         string     `gorm:"size:50;not null;default:''" json:"lot_no"`
	Status        string     `gorm:"size:20;not null;default:completed" json:"status"`
	Remark        string     `json:"remark,omitempty"`
	CreatedBy     *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (TransferOrder) TableName() string { return "transfer_orders" }

type SchemaMigration struct {
	Version   string    `gorm:"primaryKey;size:50" json:"version"`
	AppliedAt time.Time `json:"applied_at"`
}

func (SchemaMigration) TableName() string { return "schema_migrations" }

type BOMSubsystem struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID       ID        `gorm:"type:varchar(36);not null" json:"bom_id"`
	BOM         *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	Code        string    `gorm:"size:30;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	Remark      string    `json:"remark"`
	LockVersion int       `gorm:"default:0" json:"lock_version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOMSubsystem) TableName() string { return "bom_subsystems" }

// BOMProcessRoute v4.3 工序/子工序（独立 CRUD，不绑定 BOM）
// 用于属性面板 process_stage / sub_process 联动下拉
type BOMProcessRoute struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code         string    `gorm:"size:30;not null;uniqueIndex" json:"code"` // OP-010
	Name         string    `gorm:"size:100;not null" json:"name"`            // SMT贴片
	ParentCode   string    `gorm:"size:30;index" json:"parent_code"`         // 上级工序 code，空=顶级
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	Workstation  string    `gorm:"size:50" json:"workstation"`
	SetupMinutes float64   `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
	RunMinutes   float64   `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
	Description  string    `gorm:"type:text" json:"description"`
	LockVersion  int       `gorm:"default:0" json:"lock_version"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (BOMProcessRoute) TableName() string { return "bom_process_routes" }

type BOMItemSubstitute struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMItemID   ID        `gorm:"type:varchar(36);not null" json:"bom_item_id"`
	BOMItem     *BOMItem  `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	MaterialID  ID        `gorm:"type:varchar(36);not null" json:"material_id"`
	Material    *Material `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	Priority    int       `gorm:"default:1" json:"priority"`
	Remark      string    `json:"remark"`
	LockVersion int       `gorm:"default:0" json:"lock_version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (BOMItemSubstitute) TableName() string { return "bom_item_substitutes" }

type BOMItemProcess struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMItemID    ID        `gorm:"type:varchar(36);not null" json:"bom_item_id"`
	BOMItem      *BOMItem  `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	ProcessCode  string    `gorm:"size:30;not null" json:"process_code"`
	Sequence     int       `gorm:"default:1" json:"sequence"`
	LaborMinutes float64   `gorm:"type:decimal(8,2);default:0" json:"labor_minutes"`
	Workstation  string    `gorm:"size:50" json:"workstation"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}

func (BOMItemProcess) TableName() string { return "bom_item_processes" }

type BOMVersion struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID         ID        `gorm:"type:varchar(36);not null" json:"bom_id"`
	BOM           *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	Version       string    `gorm:"size:20;not null" json:"version"`
	Snapshot      []byte    `gorm:"type:json;not null" json:"snapshot"`
	ChangeSummary []byte    `gorm:"type:json" json:"change_summary,omitempty"`
	DiffStats     []byte    `gorm:"type:json" json:"diff_stats,omitempty"`
	ChangeNote    string    `json:"change_note"`
	ChangedBy     *ID       `gorm:"type:varchar(36)" json:"changed_by"`
	ChangedByName string    `gorm:"size:100" json:"changed_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

func (BOMVersion) TableName() string { return "bom_versions" }
