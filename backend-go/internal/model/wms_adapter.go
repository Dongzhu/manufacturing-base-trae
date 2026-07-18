package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONArray 用于存储JSON数组
type JSONArray []interface{}

func (a JSONArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

func (a *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal JSONArray value")
	}
	return json.Unmarshal(bytes, a)
}

// =====================================================
// 适配器核心元数据表
// =====================================================

// IndustryTemplate 行业适配模板
type IndustryTemplate struct {
	ID               string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	TemplateCode     string    `gorm:"column:template_code;type:varchar(50);uniqueIndex;not null" json:"template_code"`
	TemplateName     string    `gorm:"column:template_name;type:varchar(100);not null" json:"template_name"`
	IndustryCategory string    `gorm:"column:industry_category;type:varchar(50);not null" json:"industry_category"`
	Version          string    `gorm:"column:version;type:varchar(20);default:'1.0'" json:"version"`
	Description      string    `gorm:"column:description;type:text" json:"description"`
	IsActive         bool      `gorm:"column:is_active;default:true" json:"is_active"`
	Config           JSONMap   `gorm:"column:config;type:json" json:"config"`
	CreatedAt        time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (IndustryTemplate) TableName() string {
	return "industry_templates"
}

// EnterpriseAdapter 企业适配器配置
type EnterpriseAdapter struct {
	ID                     string     `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	EnterpriseID           string     `gorm:"column:enterprise_id;type:varchar(36);not null" json:"enterprise_id"`
	AdapterCode            string     `gorm:"column:adapter_code;type:varchar(50);uniqueIndex;not null" json:"adapter_code"`
	AdapterName            string     `gorm:"column:adapter_name;type:varchar(100);not null" json:"adapter_name"`
	BasedOnIndustryTemplate string    `gorm:"column:based_on_industry_template;type:varchar(50)" json:"based_on_industry_template"`
	Version                string     `gorm:"column:version;type:varchar(20);default:'1.0'" json:"version"`
	Status                 string     `gorm:"column:status;type:varchar(20);default:'draft'" json:"status"` // draft/active/deprecated
	Description            string     `gorm:"column:description;type:text" json:"description"`
	CreatedAt              time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt              time.Time  `gorm:"column:updated_at" json:"updated_at"`
	ActivatedAt            *time.Time `gorm:"column:activated_at" json:"activated_at,omitempty"`
}

func (EnterpriseAdapter) TableName() string {
	return "enterprise_adapters"
}

// AdapterOperation 适配器-工序定义
type AdapterOperation struct {
	ID                      string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	AdapterID               string    `gorm:"column:adapter_id;type:varchar(36);not null;index:idx_adapter_op,priority:1" json:"adapter_id"`
	AdapterType             string    `gorm:"column:adapter_type;type:varchar(20);not null;index:idx_adapter_op,priority:2" json:"adapter_type"` // industry/enterprise
	OperationCode           string    `gorm:"column:operation_code;type:varchar(30);not null" json:"operation_code"`
	OperationName           string    `gorm:"column:operation_name;type:varchar(100);not null" json:"operation_name"`
	OperationType           string    `gorm:"column:operation_type;type:varchar(30);not null" json:"operation_type"` // process/assembly/test/inspection/packaging/aging/other
	ParentOperationCode     string    `gorm:"column:parent_operation_code;type:varchar(30)" json:"parent_operation_code,omitempty"`
	SequenceNo              int       `gorm:"column:sequence_no;not null;index:idx_sequence" json:"sequence_no"`
	IsParallel              bool      `gorm:"column:is_parallel;default:false" json:"is_parallel"`
	IsRequired              bool      `gorm:"column:is_required;default:true" json:"is_required"`
	IsKeyPoint              bool      `gorm:"column:is_key_point;default:false" json:"is_key_point"`
	StandardCycleTime       float64   `gorm:"column:standard_cycle_time;type:decimal(10,2)" json:"standard_cycle_time,omitempty"`
	WorkstationPattern      string    `gorm:"column:workstation_pattern;type:varchar(100)" json:"workstation_pattern,omitempty"`
	ScanConfig              JSONMap   `gorm:"column:scan_config;type:json" json:"scan_config,omitempty"`
	InputFields             JSONArray `gorm:"column:input_fields;type:json" json:"input_fields,omitempty"`
	OutputConfig            JSONMap   `gorm:"column:output_config;type:json" json:"output_config,omitempty"`
	QualityCheckConfig      JSONMap   `gorm:"column:quality_check_config;type:json" json:"quality_check_config,omitempty"`
	DefectHandling          string    `gorm:"column:defect_handling;type:varchar(30);default:'lock'" json:"defect_handling"` // lock/continue/rework/scrap
	AllowedNextOperations   JSONArray `gorm:"column:allowed_next_operations;type:json" json:"allowed_next_operations,omitempty"`
	RequiredPreviousOps     JSONArray `gorm:"column:required_previous_operations;type:json" json:"required_previous_operations,omitempty"`
	SOPURL                  string    `gorm:"column:sop_url;type:varchar(500)" json:"sop_url,omitempty"`
	IsActive                bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CustomConfig            JSONMap   `gorm:"column:custom_config;type:json" json:"custom_config,omitempty"`
	CreatedAt               time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt               time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (AdapterOperation) TableName() string {
	return "adapter_operations"
}

// =====================================================
// 生产执行核心表 (WMS/MES)
// =====================================================

// ProductionLine 产线主数据
type ProductionLine struct {
	ID             string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	LineCode       string    `gorm:"column:line_code;type:varchar(30);uniqueIndex;not null" json:"line_code"`
	LineName       string    `gorm:"column:line_name;type:varchar(100);not null" json:"line_name"`
	LineType       string    `gorm:"column:line_type;type:varchar(30)" json:"line_type"` // smt/assembly/packing/mixed
	Workshop       string    `gorm:"column:workshop;type:varchar(100)" json:"workshop,omitempty"`
	CapacityPerHour int      `gorm:"column:capacity_per_hour;default:0" json:"capacity_per_hour"`
	ShiftCount     int       `gorm:"column:shift_count;default:1" json:"shift_count"`
	Status         string    `gorm:"column:status;type:varchar(20);default:'active'" json:"status"` // active/maintenance/inactive
	ResponsibleID  string    `gorm:"column:responsible_id;type:varchar(36)" json:"responsible_id,omitempty"`
	Remark         string    `gorm:"column:remark;type:varchar(500)" json:"remark,omitempty"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ProductionLine) TableName() string {
	return "production_lines"
}

// Workstation 工位主数据
type Workstation struct {
	ID             string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	StationCode    string    `gorm:"column:station_code;type:varchar(30);uniqueIndex;not null" json:"station_code"`
	StationName    string    `gorm:"column:station_name;type:varchar(100);not null" json:"station_name"`
	LineID         string    `gorm:"column:line_id;type:varchar(36);not null;index" json:"line_id"`
	LineCode       string    `gorm:"column:line_code;type:varchar(30);index" json:"line_code"`
	OperationCode  string    `gorm:"column:operation_code;type:varchar(30);index" json:"operation_code,omitempty"`
	SequenceNo     int       `gorm:"column:sequence_no" json:"sequence_no"`
	StationType    string    `gorm:"column:station_type;type:varchar(30)" json:"station_type"` // process/test/inspection/packing
	EquipmentID    string    `gorm:"column:equipment_id;type:varchar(50)" json:"equipment_id,omitempty"`
	IPAddress      string    `gorm:"column:ip_address;type:varchar(50)" json:"ip_address,omitempty"`
	Status         string    `gorm:"column:status;type:varchar(20);default:'active'" json:"status"`
	Remark         string    `gorm:"column:remark;type:varchar(500)" json:"remark,omitempty"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (Workstation) TableName() string {
	return "workstations"
}

// SerialNumber SN序列号主表
type SerialNumber struct {
	ID                  string     `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	SNNo                string     `gorm:"column:sn_no;type:varchar(100);uniqueIndex;not null" json:"sn_no"`
	SNRule              string     `gorm:"column:sn_rule;type:varchar(50);not null" json:"sn_rule"`
	ProductID           string     `gorm:"column:product_id;type:varchar(36);not null;index" json:"product_id"`
	ProductCode         string     `gorm:"column:product_code;type:varchar(50);index" json:"product_code"`
	ProductName         string     `gorm:"column:product_name;type:varchar(200)" json:"product_name,omitempty"`
	BOMID               string     `gorm:"column:bom_id;type:varchar(36);index" json:"bom_id,omitempty"`
	ProductionOrderID   string     `gorm:"column:production_order_id;type:varchar(36);index" json:"production_order_id,omitempty"`
	ProductionOrderNo   string     `gorm:"column:production_order_no;type:varchar(50);index" json:"production_order_no,omitempty"`
	BatchID             string     `gorm:"column:batch_id;type:varchar(36);index" json:"batch_id,omitempty"`
	BatchNo             string     `gorm:"column:batch_no;type:varchar(50);index" json:"batch_no,omitempty"`
	ProjectID           string     `gorm:"column:project_id;type:varchar(36);index" json:"project_id,omitempty"`
	ProjectCode         string     `gorm:"column:project_code;type:varchar(50)" json:"project_code,omitempty"`
	CustomerID          string     `gorm:"column:customer_id;type:varchar(36)" json:"customer_id,omitempty"`
	CurrentStatus       string     `gorm:"column:current_status;type:varchar(30);not null;default:'created';index" json:"current_status"`
	CurrentOperationSeq int        `gorm:"column:current_operation_seq;index" json:"current_operation_seq,omitempty"`
	CurrentOperationCode string    `gorm:"column:current_operation_code;type:varchar(30);index" json:"current_operation_code,omitempty"`
	CurrentWorkstation  string     `gorm:"column:current_workstation;type:varchar(50)" json:"current_workstation,omitempty"`
	LineCode            string     `gorm:"column:line_code;type:varchar(30)" json:"line_code,omitempty"`
	ParentSN            string     `gorm:"column:parent_sn;type:varchar(100);index" json:"parent_sn,omitempty"`
	ChildSNs            JSONArray  `gorm:"column:child_sns;type:json" json:"child_sns,omitempty"`
	ShipmentID          string     `gorm:"column:shipment_id;type:varchar(36)" json:"shipment_id,omitempty"`
	ShipmentNo          string     `gorm:"column:shipment_no;type:varchar(50)" json:"shipment_no,omitempty"`
	ManufacturingDate   *time.Time `gorm:"column:manufacturing_date" json:"manufacturing_date,omitempty"`
	FirstPassYield      bool       `gorm:"column:first_pass_yield;default:true" json:"first_pass_yield"`
	ReworkCount         int        `gorm:"column:rework_count;default:0" json:"rework_count"`
	TestData            JSONMap    `gorm:"column:test_data;type:json" json:"test_data,omitempty"`
	CustomFields        JSONMap    `gorm:"column:custom_fields;type:json" json:"custom_fields,omitempty"`
	CreatedAt           time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt           *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (SerialNumber) TableName() string {
	return "serial_numbers"
}

// SN状态常量
const (
	SNStatusCreated      = "created"      // 已生成
	SNStatusInProduction = "in_production" // 生产中
	SNStatusTesting      = "testing"      // 测试中
	SNStatusRework       = "rework"       // 返修中
	SNStatusPackaged     = "packaged"     // 已包装
	SNStatusWarehoused   = "warehoused"   // 已入库
	SNStatusShipped      = "shipped"      // 已发货
	SNStatusDelivered    = "delivered"    // 已签收
	SNStatusScrapped     = "scrapped"     // 已报废
)

// SNPassingRecord SN过站记录
type SNPassingRecord struct {
	ID               string     `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	SNID             string     `gorm:"column:sn_id;type:varchar(36);not null;index:idx_sn_pass_sn" json:"sn_id"`
	SNNo             string     `gorm:"column:sn_no;type:varchar(100);not null;index" json:"sn_no"`
	ProductionOrderID string    `gorm:"column:production_order_id;type:varchar(36);not null;index:idx_sn_pass_order,priority:1" json:"production_order_id"`
	ProductionOrderNo string    `gorm:"column:production_order_no;type:varchar(50)" json:"production_order_no,omitempty"`
	OperationSeq     int        `gorm:"column:operation_seq;not null;index:idx_sn_pass_order,priority:2" json:"operation_seq"`
	OperationCode    string     `gorm:"column:operation_code;type:varchar(30);not null" json:"operation_code"`
	OperationName    string     `gorm:"column:operation_name;type:varchar(100)" json:"operation_name,omitempty"`
	LineCode         string     `gorm:"column:line_code;type:varchar(30);index" json:"line_code,omitempty"`
	Workstation      string     `gorm:"column:workstation;type:varchar(50);not null;index:idx_sn_pass_workstation,priority:1" json:"workstation"`
	EquipmentID      string     `gorm:"column:equipment_id;type:varchar(50)" json:"equipment_id,omitempty"`
	EquipmentName    string     `gorm:"column:equipment_name;type:varchar(100)" json:"equipment_name,omitempty"`
	OperatorID       string     `gorm:"column:operator_id;type:varchar(36)" json:"operator_id,omitempty"`
	OperatorName     string     `gorm:"column:operator_name;type:varchar(100)" json:"operator_name,omitempty"`
	ShiftCode        string     `gorm:"column:shift_code;type:varchar(20)" json:"shift_code,omitempty"`
	PassStatus       string     `gorm:"column:pass_status;type:varchar(20);not null;default:'pass';index" json:"pass_status"` // pass/fail/rework/scrap
	StartTime        *time.Time `gorm:"column:start_time" json:"start_time,omitempty"`
	EndTime          *time.Time `gorm:"column:end_time" json:"end_time,omitempty"`
	DurationSeconds  int        `gorm:"column:duration_seconds" json:"duration_seconds,omitempty"`
	InputQty         int        `gorm:"column:input_qty;default:1" json:"input_qty"`
	OutputQty        int        `gorm:"column:output_qty;default:1" json:"output_qty"`
	DefectQty        int        `gorm:"column:defect_qty;default:0" json:"defect_qty"`
	DefectCodes      JSONArray  `gorm:"column:defect_codes;type:json" json:"defect_codes,omitempty"`
	DefectDescription string    `gorm:"column:defect_description;type:text" json:"defect_description,omitempty"`
	TestData         JSONMap    `gorm:"column:test_data;type:json" json:"test_data,omitempty"`
	EquipmentParams  JSONMap    `gorm:"column:equipment_params;type:json" json:"equipment_params,omitempty"`
	Remark           string     `gorm:"column:remark;type:text" json:"remark,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;index" json:"created_at"`
}

func (SNPassingRecord) TableName() string {
	return "sn_passing_records"
}

// 过站状态常量
const (
	PassStatusPass  = "pass"
	PassStatusFail  = "fail"
	PassStatusRework = "rework"
	PassStatusScrap = "scrap"
)

// BOMFeederConfig BOM料站表配置(Feeder)
type BOMFeederConfig struct {
	ID                string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	BOMID             string    `gorm:"column:bom_id;type:varchar(36);not null;index:uk_bom_station_slot,priority:1" json:"bom_id"`
	ProductionLineID  string    `gorm:"column:production_line_id;type:varchar(30);not null;index:uk_bom_station_slot,priority:2" json:"production_line_id"`
	StationCode       string    `gorm:"column:station_code;type:varchar(30);not null;index:uk_bom_station_slot,priority:3" json:"station_code"`
	FeederSlot        string    `gorm:"column:feeder_slot;type:varchar(20);not null;index:uk_bom_station_slot,priority:4" json:"feeder_slot"`
	FeederID          string    `gorm:"column:feeder_id;type:varchar(50)" json:"feeder_id,omitempty"`
	MaterialID        string    `gorm:"column:material_id;type:varchar(36);not null;index" json:"material_id"`
	MaterialCode      string    `gorm:"column:material_code;type:varchar(50);not null;index" json:"material_code"`
	MaterialName      string    `gorm:"column:material_name;type:varchar(200)" json:"material_name,omitempty"`
	MaterialSpec      string    `gorm:"column:material_spec;type:varchar(200)" json:"material_spec,omitempty"`
	BOMItemID         string    `gorm:"column:bom_item_id;type:varchar(36)" json:"bom_item_id,omitempty"`
	QuantityPerPanel  float64   `gorm:"column:quantity_per_panel;type:decimal(12,4);not null;default:1" json:"quantity_per_panel"`
	PanelSize         int       `gorm:"column:panel_size;default:1" json:"panel_size"`
	AlternativeMaterials JSONArray `gorm:"column:alternative_materials;type:json" json:"alternative_materials,omitempty"`
	FeedType          string    `gorm:"column:feed_type;type:varchar(20);default:'tape'" json:"feed_type"` // tape/tray/stick/bulk
	IsKeyMaterial     bool      `gorm:"column:is_key_material;default:false" json:"is_key_material"`
	ScanRequired      bool      `gorm:"column:scan_required;default:true" json:"scan_required"`
	Remark            string    `gorm:"column:remark;type:varchar(200)" json:"remark,omitempty"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt         *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (BOMFeederConfig) TableName() string {
	return "bom_feeder_configs"
}

// MaterialFeedingRecord 物料上线/换料记录
type MaterialFeedingRecord struct {
	ID                string     `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	FeedNo            string     `gorm:"column:feed_no;type:varchar(50);uniqueIndex;not null" json:"feed_no"`
	ProductionOrderID string     `gorm:"column:production_order_id;type:varchar(36);not null;index" json:"production_order_id"`
	ProductionOrderNo string     `gorm:"column:production_order_no;type:varchar(50);index" json:"production_order_no,omitempty"`
	BOMID             string     `gorm:"column:bom_id;type:varchar(36);not null;index" json:"bom_id"`
	LineCode          string     `gorm:"column:line_code;type:varchar(30);not null;index" json:"line_code"`
	StationCode       string     `gorm:"column:station_code;type:varchar(30);not null;index" json:"station_code"`
	FeederSlot        string     `gorm:"column:feeder_slot;type:varchar(20);not null" json:"feeder_slot"`
	FeederID          string     `gorm:"column:feeder_id;type:varchar(50)" json:"feeder_id,omitempty"`
	MaterialID        string     `gorm:"column:material_id;type:varchar(36);not null;index" json:"material_id"`
	MaterialCode      string     `gorm:"column:material_code;type:varchar(50);not null" json:"material_code"`
	MaterialBatchNo   string     `gorm:"column:material_batch_no;type:varchar(50);not null;index" json:"material_batch_no"`
	MaterialLotNo     string     `gorm:"column:material_lot_no;type:varchar(50)" json:"material_lot_no,omitempty"`
	QuantityLoaded    float64    `gorm:"column:quantity_loaded;type:decimal(12,3)" json:"quantity_loaded,omitempty"`
	QuantityRemaining float64    `gorm:"column:quantity_remaining;type:decimal(12,3)" json:"quantity_remaining,omitempty"`
	OperatorID        string     `gorm:"column:operator_id;type:varchar(36)" json:"operator_id,omitempty"`
	OperatorName      string     `gorm:"column:operator_name;type:varchar(100)" json:"operator_name,omitempty"`
	FeedType          string     `gorm:"column:feed_type;type:varchar(20);not null" json:"feed_type"` // first_load/reload/change/unload
	VerifyResult      string     `gorm:"column:verify_result;type:varchar(20);default:'pending'" json:"verify_result"` // pending/pass/fail
	VerifyMessage     string     `gorm:"column:verify_message;type:varchar(500)" json:"verify_message,omitempty"`
	MaterialSN        string     `gorm:"column:material_sn;type:varchar(100)" json:"material_sn,omitempty"`
	StartTime         *time.Time `gorm:"column:start_time" json:"start_time,omitempty"`
	EndTime           *time.Time `gorm:"column:end_time" json:"end_time,omitempty"`
	Remark            string     `gorm:"column:remark;type:varchar(500)" json:"remark,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (MaterialFeedingRecord) TableName() string {
	return "material_feeding_records"
}

// 物料上线类型
const (
	FeedTypeFirstLoad = "first_load" // 首盘上料
	FeedTypeReload    = "reload"     // 续料
	FeedTypeChange    = "change"     // 换料
	FeedTypeUnload    = "unload"     // 退料
)

// 校验结果
const (
	VerifyPending = "pending"
	VerifyPass    = "pass"
	VerifyFail    = "fail"
)

// TestLog 测试日志主表
type TestLog struct {
	ID                 string     `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	TestNo             string     `gorm:"column:test_no;type:varchar(50);uniqueIndex;not null" json:"test_no"`
	TestType           string     `gorm:"column:test_type;type:varchar(30);not null;index" json:"test_type"` // iqc/aoi/ict/fct/aging/final/oqc
	SNID               string     `gorm:"column:sn_id;type:varchar(36);index" json:"sn_id,omitempty"`
	SNNo               string     `gorm:"column:sn_no;type:varchar(100);index" json:"sn_no,omitempty"`
	ProductionOrderID  string     `gorm:"column:production_order_id;type:varchar(36);index" json:"production_order_id,omitempty"`
	BatchID            string     `gorm:"column:batch_id;type:varchar(36)" json:"batch_id,omitempty"`
	MaterialID         string     `gorm:"column:material_id;type:varchar(36)" json:"material_id,omitempty"`
	MaterialBatchNo    string     `gorm:"column:material_batch_no;type:varchar(50);index" json:"material_batch_no,omitempty"`
	Workstation        string     `gorm:"column:workstation;type:varchar(50);not null;index:idx_test_workstation,priority:1" json:"workstation"`
	EquipmentID        string     `gorm:"column:equipment_id;type:varchar(50)" json:"equipment_id,omitempty"`
	EquipmentName      string     `gorm:"column:equipment_name;type:varchar(100)" json:"equipment_name,omitempty"`
	TestProgram        string     `gorm:"column:test_program;type:varchar(100)" json:"test_program,omitempty"`
	TestProgramVersion string     `gorm:"column:test_program_version;type:varchar(30)" json:"test_program_version,omitempty"`
	OperatorID         string     `gorm:"column:operator_id;type:varchar(36)" json:"operator_id,omitempty"`
	OperatorName       string     `gorm:"column:operator_name;type:varchar(100)" json:"operator_name,omitempty"`
	StartTime          time.Time  `gorm:"column:start_time;not null" json:"start_time"`
	EndTime            *time.Time `gorm:"column:end_time" json:"end_time,omitempty"`
	DurationSeconds    int        `gorm:"column:duration_seconds" json:"duration_seconds,omitempty"`
	TestResult         string     `gorm:"column:test_result;type:varchar(20);not null;default:'running';index" json:"test_result"` // running/pass/fail/abort/error
	TotalItems         int        `gorm:"column:total_items" json:"total_items,omitempty"`
	PassItems          int        `gorm:"column:pass_items" json:"pass_items,omitempty"`
	FailItems          int        `gorm:"column:fail_items" json:"fail_items,omitempty"`
	FirstTest          bool       `gorm:"column:first_test;default:true" json:"first_test"`
	ReworkRound        int        `gorm:"column:rework_round;default:0" json:"rework_round"`
	FailItemDetails    JSONArray  `gorm:"column:fail_item_details;type:json" json:"fail_item_details,omitempty"`
	TestValues         JSONMap    `gorm:"column:test_values;type:json" json:"test_values,omitempty"`
	TestDataFileURL    string     `gorm:"column:test_data_file_url;type:varchar(500)" json:"test_data_file_url,omitempty"`
	TestScreenshotURL  string     `gorm:"column:test_screenshot_url;type:varchar(500)" json:"test_screenshot_url,omitempty"`
	QualityInspectionID string    `gorm:"column:quality_inspection_id;type:varchar(36)" json:"quality_inspection_id,omitempty"`
	DefectCodes        JSONArray  `gorm:"column:defect_codes;type:json" json:"defect_codes,omitempty"`
	Remark             string     `gorm:"column:remark;type:text" json:"remark,omitempty"`
	CreatedAt          time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (TestLog) TableName() string {
	return "test_logs"
}

// 测试类型
const (
	TestTypeIQC   = "iqc"
	TestTypeAOI   = "aoi"
	TestTypeICT   = "ict"
	TestTypeFCT   = "fct"
	TestTypeAging = "aging"
	TestTypeFinal = "final"
	TestTypeOQC   = "oqc"
)

// 测试结果
const (
	TestResultRunning = "running"
	TestResultPass    = "pass"
	TestResultFail    = "fail"
	TestResultAbort   = "abort"
	TestResultError   = "error"
)

// EquipmentRecord 设备状态与数据采集记录
type EquipmentRecord struct {
	ID                  string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	EquipmentID         string    `gorm:"column:equipment_id;type:varchar(50);not null;index:idx_equipment_id_time,priority:1" json:"equipment_id"`
	EquipmentName       string    `gorm:"column:equipment_name;type:varchar(100)" json:"equipment_name,omitempty"`
	EquipmentType       string    `gorm:"column:equipment_type;type:varchar(30)" json:"equipment_type,omitempty"`
	ProductionLineID    string    `gorm:"column:production_line_id;type:varchar(30);index" json:"production_line_id,omitempty"`
	Workstation         string    `gorm:"column:workstation;type:varchar(50)" json:"workstation,omitempty"`
	ProductionOrderID   string    `gorm:"column:production_order_id;type:varchar(36)" json:"production_order_id,omitempty"`
	SNNo                string    `gorm:"column:sn_no;type:varchar(100)" json:"sn_no,omitempty"`
	Status              string    `gorm:"column:status;type:varchar(20);not null;default:'idle';index" json:"status"`
	StatusChangeTime    *time.Time `gorm:"column:status_change_time" json:"status_change_time,omitempty"`
	RunningDurationSec  int       `gorm:"column:running_duration_seconds;default:0" json:"running_duration_seconds"`
	AlarmCode           string    `gorm:"column:alarm_code;type:varchar(30)" json:"alarm_code,omitempty"`
	AlarmMessage        string    `gorm:"column:alarm_message;type:varchar(500)" json:"alarm_message,omitempty"`
	Params              JSONMap   `gorm:"column:params;type:json" json:"params,omitempty"`
	Counters            JSONMap   `gorm:"column:counters;type:json" json:"counters,omitempty"`
	OEEData             JSONMap   `gorm:"column:oee_data;type:json" json:"oee_data,omitempty"`
	CollectedAt         time.Time `gorm:"column:collected_at;not null;index:idx_equipment_id_time,priority:2" json:"collected_at"`
	CreatedAt           time.Time `gorm:"column:created_at" json:"created_at"`
}

func (EquipmentRecord) TableName() string {
	return "equipment_records"
}

// 设备状态
const (
	EquipmentStatusIdle        = "idle"
	EquipmentStatusRunning     = "running"
	EquipmentStatusWaiting     = "waiting"
	EquipmentStatusAlarm       = "alarm"
	EquipmentStatusMaintenance = "maintenance"
	EquipmentStatusSetup       = "setup"
)

// DefectCode 不良代码字典
type DefectCode struct {
	ID           string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	DefectCode   string    `gorm:"column:defect_code;type:varchar(30);uniqueIndex;not null" json:"defect_code"`
	DefectName   string    `gorm:"column:defect_name;type:varchar(200);not null" json:"defect_name"`
	DefectType   string    `gorm:"column:defect_type;type:varchar(30);index" json:"defect_type,omitempty"`
	OperationCode string   `gorm:"column:operation_code;type:varchar(30);index" json:"operation_code,omitempty"`
	Severity     string    `gorm:"column:severity;type:varchar(20);default:'minor'" json:"severity"` // critical/major/minor
	Description  string    `gorm:"column:description;type:text" json:"description,omitempty"`
	Disposition  string    `gorm:"column:disposition;type:varchar(50)" json:"disposition,omitempty"` // rework/scrap/use-as-is
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (DefectCode) TableName() string {
	return "defect_codes"
}
