package model

// =============================================================================
// BOM 常量统一声明
// 说明：所有与 BOM、物料、工序、变更相关的枚举常量集中在此文件，
// 供 model / service / handler / bomdict 统一引用，避免在多处硬编码。
// =============================================================================

// BOM类型常量
const (
	BOMTypeDBOM       = "dbom"        // 初步设计BOM
	BOMTypeEBOM       = "ebom"        // 工程设计BOM
	BOMTypePBOM       = "pbom"        // 工艺BOM
	BOMTypeMBOM       = "mbom"        // 制造BOM
	BOMTypeSBOM       = "sbom"        // 售后/备件BOM
	BOMTypeProjectBOM = "project_bom" // 工程项目BOM
)

// 行业类型常量
const (
	IndustryManufacturing = "manufacturing" // 生产制造业
	IndustryEngineering   = "engineering"   // 工程行业
)

// BOM层级常量
const (
	BOMLevelDesign     = "design"     // 设计层
	BOMLevelProcess    = "process"    // 工艺层
	BOMLevelProduction = "production" // 生产层
	BOMLevelService    = "service"    // 服务层
)

// 物料类型常量
const (
	MaterialTypeRaw       = "raw_material" // 原材料
	MaterialTypePurchased = "purchased_part" // 外购件
	MaterialTypeSemi      = "semi_finished"  // 半成品
	MaterialTypeFinished  = "finished_good"  // 成品
	MaterialTypeAuxiliary = "auxiliary"      // 辅料
	MaterialTypePackage   = "package"        // 包装材料
	MaterialTypeTooling   = "tooling"        // 工装夹具
	MaterialTypeService   = "service"        // 服务/工时
	MaterialTypeVirtual   = "virtual"        // 虚拟件
)

// 物料行类型常量
const (
	ItemTypeRaw       = "raw"       // 原材料
	ItemTypePart      = "part"      // 零件
	ItemTypeComponent = "component" // 组件/子装配件
	ItemTypeSemi      = "semi"      // 半成品
	ItemTypeProduct   = "product"   // 成品
	ItemTypeAuxiliary = "auxiliary" // 辅料
	ItemTypePackage   = "package"   // 包装材料
	ItemTypeTooling   = "tooling"   // 工装
	ItemTypeService   = "service"   // 服务/工时
	ItemTypeVirtual   = "virtual"   // 虚拟件/工艺合件
	ItemTypeCable     = "cable"     // 线缆
)

// 制造/采购类型常量
const (
	MakeOrBuyMake      = "make"      // 自制
	MakeOrBuyBuy       = "buy"       // 采购
	MakeOrBuyOutsource = "outsource" // 外协
)

// 工序类型常量
const (
	OpTypeMachining = "machining" // 机加工
	OpTypeAssembly  = "assembly"  // 装配
	OpTypeWelding   = "welding"   // 焊接
	OpTypeTesting   = "testing"   // 测试
	OpTypeAging     = "aging"     // 老化
	OpTypePackaging = "packaging" // 包装
	OpTypeInspect   = "inspection"// 检验
	OpTypeSMT       = "smt"       // SMT贴片
	OpTypeDIP       = "dip"       // 插件
	OpTypeCoating   = "coating"   // 涂覆
	OpTypeDebug     = "debug"     // 调试
)

// 工程变更类型常量
const (
	ChangeTypeECR       = "ecr"       // 工程变更请求
	ChangeTypeECO       = "eco"       // 工程变更指令
	ChangeTypeDeviation = "deviation" // 临时偏差
)

// 变更动作常量
const (
	ChangeActionAdd     = "add"     // 新增
	ChangeActionModify  = "modify"  // 修改
	ChangeActionDelete  = "delete"  // 删除
	ChangeActionReplace = "replace" // 替换
)
