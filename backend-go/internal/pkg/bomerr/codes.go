package bomerr

// ValidationCode 校验错误码常量
// 规则：BOM 主表错误以 BOM0xx 编号；物料项错误以 BOM1xx 编号；
// 跨层级一致性错误以 CROSSxxx 编号；其他以对应前缀编号。
type ValidationCode string

const (
	// BOM 主表校验
	CodeBOMNoEmpty      ValidationCode = "BOM001"
	CodeBOMVersionEmpty ValidationCode = "BOM002"
	CodeBOMProductEmpty ValidationCode = "BOM003"
	CodeBOMNoDuplicate  ValidationCode = "BOM004"
	CodeBOMVersionFmt   ValidationCode = "BOM005"

	// 物料项校验
	CodeItemMaterialIDMissing ValidationCode = "BOM010"
	CodeItemQuantityInvalid   ValidationCode = "BOM011"
	CodeItemUnitEmpty         ValidationCode = "BOM012"
	CodeItemKeyPartZeroPrice  ValidationCode = "BOM013"
	CodeItemNoDuplicate       ValidationCode = "BOM014"
	CodeItemCycleDependency   ValidationCode = "BOM015"
	CodeItemJSONInvalid       ValidationCode = "BOM016"

	// BOM 整体校验
	CodeBOMNoItems      ValidationCode = "BOM101"
	CodeBOMMaterialDup  ValidationCode = "BOM020"

	// 跨层级一致性
	CodeCrossQtyAbnormal ValidationCode = "CROSS001"
	CodeCrossUnitDiff    ValidationCode = "CROSS002"
	CodeCrossPriceDiff   ValidationCode = "CROSS003"
	CodeCrossPosNoDiff   ValidationCode = "CROSS004"
)

// Messages 错误码默认消息
var Messages = map[ValidationCode]string{
	CodeBOMNoEmpty:            "BOM编号不能为空",
	CodeBOMVersionEmpty:       "BOM版本不能为空",
	CodeBOMProductEmpty:       "BOM必须关联产品",
	CodeBOMNoDuplicate:        "BOM编号已存在",
	CodeBOMVersionFmt:         "BOM版本格式应为 x.y",
	CodeItemMaterialIDMissing: "物料项缺少物料ID",
	CodeItemQuantityInvalid:   "物料数量必须大于0",
	CodeItemUnitEmpty:         "物料单位为空",
	CodeItemKeyPartZeroPrice:  "关键部件单价为0",
	CodeItemNoDuplicate:       "物料行编号重复",
	CodeItemCycleDependency:   "物料项存在父子层级循环",
	CodeItemJSONInvalid:       "自定义字段或3D模型JSON格式不合法",
	CodeBOMNoItems:            "BOM没有任何物料项",
	CodeBOMMaterialDup:        "物料在BOM中重复出现，建议合并",
	CodeCrossQtyAbnormal:      "子BOM数量超过父BOM数量的2倍",
	CodeCrossUnitDiff:         "子BOM与父BOM单位不一致",
	CodeCrossPriceDiff:        "子BOM与父BOM单价差异超过阈值",
	CodeCrossPosNoDiff:        "子BOM与父BOM位号不一致",
}

// Message 获取错误码默认消息
func Message(code ValidationCode) string {
	if msg, ok := Messages[code]; ok {
		return msg
	}
	return string(code)
}
