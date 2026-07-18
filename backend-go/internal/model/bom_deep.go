package model

import (
	"time"
)

// =============================================================================
// BOM深化设计模型 V4.0
// 支持多类型BOM: DBOM/EBOM/PBOM/MBOM/SBOM/工程BOM
// 双行业场景: 生产制造业 + 工程行业
// =============================================================================

// 常量已迁移至 bom_const.go，本文件保留模型定义。

// =============================================================================
// Material扩展：物料属性增强
// =============================================================================

// MaterialEx 物料扩展属性（通过gorm的embedded或单独扩展）
type MaterialEx struct {
	MaterialType      string  `gorm:"size:30;default:purchased_part" json:"material_type"`       // 物料类型
	MakeOrBuy         string  `gorm:"size:20;default:buy" json:"make_or_buy"`                    // 制造/采购
	DrawingNo         string  `gorm:"size:50" json:"drawing_no"`                                // 图号
	MaterialVersion   string  `gorm:"size:20;default:1.0" json:"material_version"`              // 物料版本
	UnitPrice         float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price"`            // 单价
	LeadTimeDays      int     `gorm:"default:7" json:"lead_time_days"`                          // 采购提前期(天)
	PreferredSupplierID *ID   `gorm:"type:varchar(36)" json:"preferred_supplier_id"`            // 优选供应商
	IsVirtual         bool    `gorm:"default:false" json:"is_virtual"`                          // 是否虚拟件
	IsAuxiliary       bool    `gorm:"default:false" json:"is_auxiliary"`                        // 是否辅料
	IsKeyMaterial     bool    `gorm:"default:false" json:"is_key_material"`                     // 是否关键物料
}

// =============================================================================
// BOM扩展：多类型BOM主表
// =============================================================================

// BOMEx BOM扩展属性
type BOMEx struct {
	BomType       string     `gorm:"size:20;not null;default:mbom" json:"bom_type"`              // BOM类型
	IndustryType  string     `gorm:"size:20;not null;default:manufacturing" json:"industry_type"` // 行业类型
	ProjectID     *ID        `gorm:"type:varchar(36)" json:"project_id,omitempty"`               // 关联项目(工程BOM用)
	SourceBOMID   *ID        `gorm:"type:varchar(36)" json:"source_bom_id,omitempty"`            // 来源BOM(EBOM->PBOM->MBOM链路)
	BOMLevel      string     `gorm:"size:20;default:production" json:"bom_level"`                // BOM层级
	CreatedBy     *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`               // 创建人
	ApprovedBy    *ID        `gorm:"type:varchar(36)" json:"approved_by,omitempty"`              // 审批人
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`                                      // 审批时间
	MaterialCost  float64    `gorm:"type:decimal(15,2);default:0" json:"material_cost"`          // 物料成本
	LaborCost     float64    `gorm:"type:decimal(15,2);default:0" json:"labor_cost"`             // 人工成本
	OverheadCost  float64    `gorm:"type:decimal(15,2);default:0" json:"overhead_cost"`          // 制造费用
	TotalCost     float64    `gorm:"type:decimal(15,2);default:0" json:"total_cost"`             // 总成本
	Currency      string     `gorm:"size:3;default:CNY" json:"currency"`                         // 币种
	IsReference   bool       `gorm:"default:false" json:"is_reference"`                          // 是否参考BOM
}

// =============================================================================
// BOMItem扩展：物料行全面增强
// =============================================================================

// BOMItemEx BOM物料行扩展属性
type BOMItemEx struct {
	// 基础属性增强
	ItemType        string  `gorm:"size:30;default:part" json:"item_type"`              // 行项目类型
	ItemNo          string  `gorm:"size:30" json:"item_no"`                             // 行项目编号
	DrawingNo       string  `gorm:"size:50" json:"drawing_no"`                          // 图号
	MaterialVersion string  `gorm:"size:20" json:"material_version"`                    // 物料版本
	UnitPrice       float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price"`     // 单价
	TotalPrice      float64 `gorm:"type:decimal(15,2);default:0" json:"total_price"`    // 总价
	SupplierID      *ID     `gorm:"type:varchar(36)" json:"supplier_id,omitempty"`      // 指定供应商
	MakeOrBuy       string  `gorm:"size:20;default:buy" json:"make_or_buy"`             // 制造/采购
	IsVirtual       bool    `gorm:"default:false" json:"is_virtual"`                    // 是否虚拟件
	IsAuxiliary     bool    `gorm:"default:false" json:"is_auxiliary"`                  // 是否辅料
	IsCritical      bool    `gorm:"default:false" json:"is_critical"`                   // 是否关键件
	LeadTimeDays    int     `gorm:"default:0" json:"lead_time_days"`                    // 提前期

	// 工程BOM专用字段
	InstallationPoint    string  `gorm:"size:100" json:"installation_point"`              // 安装点位名称
	PointCode            string  `gorm:"size:50" json:"point_code"`                        // 点位编码
	CableLength          float64 `gorm:"type:decimal(10,2);default:0" json:"cable_length"` // 线缆长度(米)
	CableSpec            string  `gorm:"size:100" json:"cable_spec"`                       // 线缆规格
	ConstructionScrapRate float64 `gorm:"type:decimal(5,2);default:0" json:"construction_scrap_rate"` // 施工损耗率(%)
	UnitPriceQuoted      float64 `gorm:"type:decimal(12,2);default:0" json:"unit_price_quoted"`       // 报价单价

	// 制造BOM专用字段
	Workstation   string  `gorm:"size:50" json:"workstation"`                    // 工位
	OperationSeq  int     `gorm:"default:0" json:"operation_seq"`                // 工序顺序
	SetupMinutes  float64 `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`  // 准备工时(分钟)
	RunMinutes    float64 `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`    // 加工工时(分钟)
	ToolingCode   string  `gorm:"size:50" json:"tooling_code"`                   // 工装代码
}

// =============================================================================
// 新增表1：bom_routes 工艺路线主表（PBOM核心）
// =============================================================================

type BOMRoute struct {
	ID                  ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID               ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM                 *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	RouteCode           string    `gorm:"size:50;not null" json:"route_code"`
	RouteName           string    `gorm:"size:100;not null" json:"route_name"`
	RouteVersion        string    `gorm:"size:20;default:1.0" json:"route_version"`
	Status              string    `gorm:"size:20;default:draft;index" json:"status"`
	DefaultWorkstation  string    `gorm:"size:50" json:"default_workstation"`
	TotalLaborMinutes   float64   `gorm:"type:decimal(10,2);default:0" json:"total_labor_minutes"`
	TotalSetupMinutes   float64   `gorm:"type:decimal(10,2);default:0" json:"total_setup_minutes"`
	Remark              string    `json:"remark"`
	CreatedBy           *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	ApprovedBy          *ID       `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt          *time.Time `json:"approved_at,omitempty"`
	Operations          []BOMRouteOperation `gorm:"foreignKey:RouteID" json:"operations,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (BOMRoute) TableName() string { return "bom_routes" }

// =============================================================================
// 新增表2：bom_route_operations 工序明细表（PBOM核心）
// =============================================================================

type BOMRouteOperation struct {
	ID                 ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	RouteID            ID        `gorm:"type:varchar(36);not null;index" json:"route_id"`
	Route              *BOMRoute `gorm:"foreignKey:RouteID" json:"route,omitempty"`
	BOMID              ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM                *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	OperationSeq       int       `gorm:"not null" json:"operation_seq"`
	OperationCode      string    `gorm:"size:30;not null" json:"operation_code"`
	OperationName      string    `gorm:"size:100;not null" json:"operation_name"`
	OperationType      string    `gorm:"size:30;default:assembly" json:"operation_type"`
	Workstation        string    `gorm:"size:50;index" json:"workstation"`
	Workcenter         string    `gorm:"size:50" json:"workcenter"`
	SetupMinutes       float64   `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
	RunMinutes         float64   `gorm:"type:decimal(8,2);default:0" json:"run_minutes"`
	TotalLaborMinutes  float64   `gorm:"type:decimal(8,2);default:0" json:"total_labor_minutes"`
	RequiredSkill      string    `gorm:"size:50" json:"required_skill"`
	ToolingCodes       string    `gorm:"type:text" json:"tooling_codes"` // 工装夹具代码列表，逗号分隔
	InspectionRequired bool      `gorm:"default:false" json:"inspection_required"`
	InspectionCriteria string    `gorm:"type:text" json:"inspection_criteria"`
	OutputItemID       *ID       `gorm:"type:varchar(36)" json:"output_item_id,omitempty"` // 本工序产出的子装配件
	Remark             string    `gorm:"size:200" json:"remark"`
	Materials          []BOMOperationMaterial `gorm:"foreignKey:OperationID" json:"materials,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (BOMRouteOperation) TableName() string { return "bom_route_operations" }

// =============================================================================
// 新增表3：bom_operation_materials 工序-物料关联表（MBOM核心）
// =============================================================================

type BOMOperationMaterial struct {
	ID           ID                `gorm:"type:varchar(36);primaryKey" json:"id"`
	OperationID  ID                `gorm:"type:varchar(36);not null;index" json:"operation_id"`
	Operation    *BOMRouteOperation `gorm:"foreignKey:OperationID" json:"operation,omitempty"`
	BOMItemID    ID                `gorm:"type:varchar(36);not null;index" json:"bom_item_id"`
	BOMItem      *BOMItem          `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	BOMID        ID                `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM          *BOM              `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	QuantityPer  float64           `gorm:"type:decimal(12,3);not null;default:1" json:"quantity_per"`
	MaterialRole string            `gorm:"size:30;default:input" json:"material_role"` // input/output/consumable/tooling
	FeedType     string            `gorm:"size:20;default:backflush" json:"feed_type"` // backflush/manual/kanban
	WarehouseCode string           `gorm:"size:20" json:"warehouse_code"`
	Remark       string            `gorm:"size:200" json:"remark"`
	CreatedAt    time.Time         `json:"created_at"`
}

func (BOMOperationMaterial) TableName() string { return "bom_operation_materials" }

// =============================================================================
// 新增表4：bom_changes 工程变更单主表（ECR/ECO）
// =============================================================================

type BOMChange struct {
	ID                   ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ChangeNo             string    `gorm:"size:50;not null;uniqueIndex" json:"change_no"`
	BOMID                ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM                  *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	ChangeType           string    `gorm:"size:20;not null;default:eco;index" json:"change_type"`
	Title                string    `gorm:"size:200;not null" json:"title"`
	Description          string    `gorm:"type:text" json:"description"`
	Reason               string    `gorm:"type:text" json:"reason"`
	Status               string    `gorm:"size:20;default:draft;index" json:"status"`
	Priority             string    `gorm:"size:20;default:normal" json:"priority"`
	RequestedBy          *ID       `gorm:"type:varchar(36)" json:"requested_by,omitempty"`
	RequestedAt          *time.Time `json:"requested_at,omitempty"`
	ReviewedBy           *ID       `gorm:"type:varchar(36)" json:"reviewed_by,omitempty"`
	ReviewedAt           *time.Time `json:"reviewed_at,omitempty"`
	ApprovedBy           *ID       `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt           *time.Time `json:"approved_at,omitempty"`
	EffectiveDate        *time.Time `json:"effective_date,omitempty"`
	FromVersion          string    `gorm:"size:20" json:"from_version"`
	ToVersion            string    `gorm:"size:20" json:"to_version"`
	ImpactAnalysis       string    `gorm:"type:text" json:"impact_analysis"`
	DispositionInventory string    `gorm:"size:30;default:use_up" json:"disposition_inventory"`
	ChangeItems          []BOMChangeItem `gorm:"foreignKey:ChangeID" json:"change_items,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (BOMChange) TableName() string { return "bom_changes" }

// =============================================================================
// 新增表5：bom_change_items 变更影响明细表
// =============================================================================

type BOMChangeItem struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ChangeID        ID        `gorm:"type:varchar(36);not null;index" json:"change_id"`
	Change          *BOMChange `gorm:"foreignKey:ChangeID" json:"change,omitempty"`
	ChangeAction    string    `gorm:"size:20;not null" json:"change_action"` // add/modify/delete/replace
	BOMItemID       *ID       `gorm:"type:varchar(36)" json:"bom_item_id,omitempty"`
	BOMItem         *BOMItem  `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	OldMaterialID   *ID       `gorm:"type:varchar(36)" json:"old_material_id,omitempty"`
	NewMaterialID   *ID       `gorm:"type:varchar(36)" json:"new_material_id,omitempty"`
	OldQuantity     *float64  `gorm:"type:decimal(12,3)" json:"old_quantity,omitempty"`
	NewQuantity     *float64  `gorm:"type:decimal(12,3)" json:"new_quantity,omitempty"`
	OldSubsystemID  *ID       `gorm:"type:varchar(36)" json:"old_subsystem_id,omitempty"`
	NewSubsystemID  *ID       `gorm:"type:varchar(36)" json:"new_subsystem_id,omitempty"`
	Reason          string    `gorm:"type:text" json:"reason"`
	CreatedAt       time.Time `json:"created_at"`
}

func (BOMChangeItem) TableName() string { return "bom_change_items" }

// =============================================================================
// 新增表6：bom_installation_points 工程BOM安装点位表
// =============================================================================

type BOMInstallationPoint struct {
	ID                   ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID                ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM                  *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	PointCode            string    `gorm:"size:50;not null" json:"point_code"`
	PointName            string    `gorm:"size:100;not null" json:"point_name"`
	PointType            string    `gorm:"size:30;default:camera;index" json:"point_type"`
	LocationDescription  string    `gorm:"type:text" json:"location_description"`
	Zone                 string    `gorm:"size:50;index" json:"zone"`
	Building             string    `gorm:"size:50" json:"building"`
	Floor                string    `gorm:"size:20" json:"floor"`
	GPSLat               *float64  `gorm:"type:decimal(10,7)" json:"gps_lat,omitempty"`
	GPSLng               *float64  `gorm:"type:decimal(10,7)" json:"gps_lng,omitempty"`
	Elevation            float64   `gorm:"type:decimal(8,2)" json:"elevation"`
	PoleHeight           float64   `gorm:"type:decimal(8,2)" json:"pole_height"`
	PowerSource          string    `gorm:"size:50" json:"power_source"`
	NetworkType          string    `gorm:"size:30;default:wired" json:"network_type"`
	ConnectedToPoint     string    `gorm:"size:50" json:"connected_to_point"`
	SwitchPort           string    `gorm:"size:20" json:"switch_port"`
	CableLengthToSwitch  float64   `gorm:"type:decimal(10,2);default:0" json:"cable_length_to_switch"`
	Devices              []BOMPointDevice `gorm:"foreignKey:PointID" json:"devices,omitempty"`
	Remark               string    `gorm:"type:text" json:"remark"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (BOMInstallationPoint) TableName() string { return "bom_installation_points" }

// =============================================================================
// 新增表7：bom_point_devices 点位-设备关联表
// =============================================================================

type BOMPointDevice struct {
	ID                ID                    `gorm:"type:varchar(36);primaryKey" json:"id"`
	PointID           ID                    `gorm:"type:varchar(36);not null;index" json:"point_id"`
	Point             *BOMInstallationPoint `gorm:"foreignKey:PointID" json:"point,omitempty"`
	BOMItemID         ID                    `gorm:"type:varchar(36);not null;index" json:"bom_item_id"`
	BOMItem           *BOMItem              `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	BOMID             ID                    `gorm:"type:varchar(36);not null" json:"bom_id"`
	BOM               *BOM                  `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	DeviceRole        string                `gorm:"size:30;default:main" json:"device_role"` // main/auxiliary/accessory
	Quantity          int                   `gorm:"default:1" json:"quantity"`
	InstallationNotes string                `gorm:"type:text" json:"installation_notes"`
	CreatedAt         time.Time             `json:"created_at"`
}

func (BOMPointDevice) TableName() string { return "bom_point_devices" }

// =============================================================================
// 新增表8：bom_where_used 物料反查表
// =============================================================================

type BOMWhereUsed struct {
	ID         ID      `gorm:"type:varchar(36);primaryKey" json:"id"`
	MaterialID ID      `gorm:"type:varchar(36);not null;index" json:"material_id"`
	Material   *Material `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	BOMID      ID      `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM        *BOM    `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	BOMItemID  ID      `gorm:"type:varchar(36);not null" json:"bom_item_id"`
	BOMItem    *BOMItem `gorm:"foreignKey:BOMItemID" json:"bom_item,omitempty"`
	BOMType    string  `gorm:"size:20;not null;index" json:"bom_type"`
	Quantity   float64 `gorm:"type:decimal(12,3);not null" json:"quantity"`
	Level      int     `gorm:"not null;default:1" json:"level"`
	IsDirect   bool    `gorm:"default:true" json:"is_direct"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (BOMWhereUsed) TableName() string { return "bom_where_used" }

// =============================================================================
// 新增表9：bom_cost_breakdown BOM成本分解表
// =============================================================================

type BOMCostBreakdown struct {
	ID               ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	BOMID            ID        `gorm:"type:varchar(36);not null;index" json:"bom_id"`
	BOM              *BOM      `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	CostType         string    `gorm:"size:30;not null;index" json:"cost_type"` // material/labor/overhead/tooling/scrap
	CostCategory     string    `gorm:"size:50" json:"cost_category"`
	Amount           float64   `gorm:"type:decimal(15,2);not null;default:0" json:"amount"`
	Percentage       float64   `gorm:"type:decimal(5,2);default:0" json:"percentage"`
	CalculationBasis string    `gorm:"size:200" json:"calculation_basis"`
	CalculatedAt     time.Time `json:"calculated_at"`
}

func (BOMCostBreakdown) TableName() string { return "bom_cost_breakdown" }

// =============================================================================
// DTO结构体：API请求/响应
// =============================================================================

// BOMConversionInput BOM转换输入(EBOM->PBOM->MBOM)
type BOMConversionInput struct {
	SourceBOMID   ID     `json:"source_bom_id" binding:"required"`
	TargetType    string `json:"target_type" binding:"required"` // pbom/mbom/sbom
	NewVersion    string `json:"new_version" binding:"required"`
	AddAuxiliary  bool   `json:"add_auxiliary"`  // 是否添加辅料
	AddPackaging  bool   `json:"add_packaging"`  // 是否添加包装材料
	AddTooling    bool   `json:"add_tooling"`    // 是否添加工装
	AddProcesses  bool   `json:"add_processes"`  // 是否添加工序
	CopyStructure bool   `json:"copy_structure"` // 是否复制原有结构
	Remark        string `json:"remark"`
}

// BOMCostCalculationResult BOM成本计算结果
type BOMCostCalculationResult struct {
	BOMID          ID                     `json:"bom_id"`
	BOMNo          string                 `json:"bom_no"`
	ProductName    string                 `json:"product_name"`
	MaterialCost   float64                `json:"material_cost"`
	LaborCost      float64                `json:"labor_cost"`
	OverheadCost   float64                `json:"overhead_cost"`
	ToolingCost    float64                `json:"tooling_cost"`
	ScrapCost      float64                `json:"scrap_cost"`
	TotalCost      float64                `json:"total_cost"`
	Currency       string                 `json:"currency"`
	Breakdown      []BOMCostBreakdown     `json:"breakdown"`
	ItemCosts      []BOMItemCostDetail    `json:"item_costs"`
}

// BOMItemCostDetail BOM行成本明细
type BOMItemCostDetail struct {
	BOMItemID      ID      `json:"bom_item_id"`
	MaterialCode   string  `json:"material_code"`
	MaterialName   string  `json:"material_name"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unit_price"`
	ScrapRate      float64 `json:"scrap_rate"`
	EffectiveQty   float64 `json:"effective_qty"` // 含损耗
	MaterialCost   float64 `json:"material_cost"`
	SetupMinutes   float64 `json:"setup_minutes"`
	RunMinutes     float64 `json:"run_minutes"`
	LaborCost      float64 `json:"labor_cost"`
	TotalCost      float64 `json:"total_cost"`
}

// BOMWhereUsedRequest 物料反查请求
type BOMWhereUsedRequest struct {
	MaterialID  ID     `form:"material_id" binding:"required"`
	BOMType     string `form:"bom_type"`
	Indirect    bool   `form:"indirect"` // 是否包含间接使用
}

// ProjectBOMGenerateInput 工程BOM生成输入
type ProjectBOMGenerateInput struct {
	ProjectID     ID                       `json:"project_id" binding:"required"`
	BOMName       string                   `json:"bom_name" binding:"required"`
	Version       string                   `json:"version" binding:"required"`
	Points        []InstallationPointInput `json:"points"`
	IncludeCable  bool                     `json:"include_cable"` // 自动计算线缆
	IncludeAux    bool                     `json:"include_aux"`   // 自动添加辅料
	ScrapRate     float64                  `json:"scrap_rate"`    // 默认施工损耗率
	Remark        string                   `json:"remark"`
}

// InstallationPointInput 安装点位输入
type InstallationPointInput struct {
	PointCode           string  `json:"point_code" binding:"required"`
	PointName           string  `json:"point_name" binding:"required"`
	PointType           string  `json:"point_type"`
	Zone                string  `json:"zone"`
	LocationDescription string  `json:"location_description"`
	Elevation           float64 `json:"elevation"`
	PoleHeight          float64 `json:"pole_height"`
	PowerSource         string  `json:"power_source"`
	NetworkType         string  `json:"network_type"`
	ConnectedToPoint    string  `json:"connected_to_point"`
	CableLength         float64 `json:"cable_length"`
	Devices             []PointDeviceInput `json:"devices"`
}

// PointDeviceInput 点位设备输入
type PointDeviceInput struct {
	MaterialCode string `json:"material_code" binding:"required"`
	Quantity     int    `json:"quantity"`
	DeviceRole   string `json:"device_role"`
}
