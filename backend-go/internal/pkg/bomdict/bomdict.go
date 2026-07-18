package bomdict

import "github.com/manufacturing-base/backend-go/internal/model"

// DictItem 标准字典项
type DictItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// BOMStatusLabels BOM 状态字典
func BOMStatusLabels() []DictItem {
	return []DictItem{
		{Value: "draft", Label: "草稿"},
		{Value: "active", Label: "启用"},
		{Value: "inactive", Label: "停用"},
		{Value: "archived", Label: "归档"},
	}
}

// BOMScopeLabels BOM 作用域（三级）字典
func BOMScopeLabels() []DictItem {
	return []DictItem{
		{Value: "project", Label: "项目级"},
		{Value: "batch", Label: "批次级"},
		{Value: "product", Label: "产品级"},
	}
}

// BOMTypeLabels BOM 类型字典
func BOMTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.BOMTypeDBOM, Label: "设计BOM"},
		{Value: model.BOMTypeEBOM, Label: "工程BOM"},
		{Value: model.BOMTypePBOM, Label: "工艺BOM"},
		{Value: model.BOMTypeMBOM, Label: "制造BOM"},
		{Value: model.BOMTypeSBOM, Label: "售后BOM"},
		{Value: model.BOMTypeProjectBOM, Label: "项目BOM"},
	}
}

// MaterialTypeLabels 物料类型字典
func MaterialTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.MaterialTypeRaw, Label: "原材料"},
		{Value: model.MaterialTypePurchased, Label: "外购件"},
		{Value: model.MaterialTypeSemi, Label: "半成品"},
		{Value: model.MaterialTypeFinished, Label: "成品"},
		{Value: model.MaterialTypeAuxiliary, Label: "辅料"},
		{Value: model.MaterialTypePackage, Label: "包装材料"},
		{Value: model.MaterialTypeTooling, Label: "工装夹具"},
		{Value: model.MaterialTypeService, Label: "服务/工时"},
		{Value: model.MaterialTypeVirtual, Label: "虚拟件"},
	}
}

// MakeOrBuyLabels 制造/采购类型字典
func MakeOrBuyLabels() []DictItem {
	return []DictItem{
		{Value: model.MakeOrBuyMake, Label: "自制"},
		{Value: model.MakeOrBuyBuy, Label: "采购"},
		{Value: model.MakeOrBuyOutsource, Label: "外协"},
	}
}

// OpTypeLabels 工序类型字典
func OpTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.OpTypeMachining, Label: "机加工"},
		{Value: model.OpTypeAssembly, Label: "装配"},
		{Value: model.OpTypeWelding, Label: "焊接"},
		{Value: model.OpTypeTesting, Label: "测试"},
		{Value: model.OpTypeAging, Label: "老化"},
		{Value: model.OpTypePackaging, Label: "包装"},
		{Value: model.OpTypeInspect, Label: "检验"},
		{Value: model.OpTypeSMT, Label: "SMT贴片"},
		{Value: model.OpTypeDIP, Label: "插件"},
		{Value: model.OpTypeCoating, Label: "涂覆"},
		{Value: model.OpTypeDebug, Label: "调试"},
	}
}

// ItemTypeLabels 物料行类型字典
func ItemTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.ItemTypeRaw, Label: "原材料"},
		{Value: model.ItemTypePart, Label: "零件"},
		{Value: model.ItemTypeComponent, Label: "组件"},
		{Value: model.ItemTypeSemi, Label: "半成品"},
		{Value: model.ItemTypeProduct, Label: "成品"},
		{Value: model.ItemTypeAuxiliary, Label: "辅料"},
		{Value: model.ItemTypePackage, Label: "包装材料"},
		{Value: model.ItemTypeTooling, Label: "工装"},
		{Value: model.ItemTypeService, Label: "服务/工时"},
		{Value: model.ItemTypeVirtual, Label: "虚拟件"},
		{Value: model.ItemTypeCable, Label: "线缆"},
	}
}

// ChangeTypeLabels 工程变更类型字典
func ChangeTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.ChangeTypeECR, Label: "工程变更请求"},
		{Value: model.ChangeTypeECO, Label: "工程变更指令"},
		{Value: model.ChangeTypeDeviation, Label: "临时偏差"},
	}
}

// ChangeActionLabels 变更动作字典
func ChangeActionLabels() []DictItem {
	return []DictItem{
		{Value: model.ChangeActionAdd, Label: "新增"},
		{Value: model.ChangeActionModify, Label: "修改"},
		{Value: model.ChangeActionDelete, Label: "删除"},
		{Value: model.ChangeActionReplace, Label: "替换"},
	}
}

// IndustryTypeLabels 行业类型字典
func IndustryTypeLabels() []DictItem {
	return []DictItem{
		{Value: model.IndustryManufacturing, Label: "生产制造业"},
		{Value: model.IndustryEngineering, Label: "工程行业"},
	}
}

// BOMLevelLabels BOM 层级字典
func BOMLevelLabels() []DictItem {
	return []DictItem{
		{Value: model.BOMLevelDesign, Label: "设计层"},
		{Value: model.BOMLevelProcess, Label: "工艺层"},
		{Value: model.BOMLevelProduction, Label: "生产层"},
		{Value: model.BOMLevelService, Label: "服务层"},
	}
}
