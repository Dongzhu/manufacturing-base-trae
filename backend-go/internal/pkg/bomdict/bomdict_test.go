package bomdict

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// TestBOMStatusLabels 验证 BOM 状态字典返回正确的字典项。
func TestBOMStatusLabels(t *testing.T) {
	items := BOMStatusLabels()
	if len(items) == 0 {
		t.Fatal("BOMStatusLabels 返回空字典")
	}
	values := make(map[string]string)
	for _, item := range items {
		values[item.Value] = item.Label
	}
	expected := map[string]string{
		"draft":    "草稿",
		"active":   "启用",
		"inactive": "停用",
		"archived": "归档",
	}
	for v, l := range expected {
		if values[v] != l {
			t.Errorf("BOMStatusLabels[%q]=%q, want %q", v, values[v], l)
		}
	}
}

// TestBOMScopeLabels 验证 BOM 作用域字典。
func TestBOMScopeLabels(t *testing.T) {
	items := BOMScopeLabels()
	if len(items) != 3 {
		t.Errorf("BOMScopeLabels len=%d, want 3", len(items))
	}
	expected := []DictItem{
		{Value: "project", Label: "项目级"},
		{Value: "batch", Label: "批次级"},
		{Value: "product", Label: "产品级"},
	}
	for i, item := range items {
		if item.Value != expected[i].Value || item.Label != expected[i].Label {
			t.Errorf("BOMScopeLabels[%d]=%+v, want %+v", i, item, expected[i])
		}
	}
}

// TestBOMTypeLabels 验证 BOM 类型字典包含所有 model 常量。
func TestBOMTypeLabels(t *testing.T) {
	items := BOMTypeLabels()
	values := make(map[string]bool)
	for _, item := range items {
		values[item.Value] = true
	}
	required := []string{
		model.BOMTypeDBOM,
		model.BOMTypeEBOM,
		model.BOMTypePBOM,
		model.BOMTypeMBOM,
		model.BOMTypeSBOM,
		model.BOMTypeProjectBOM,
	}
	for _, r := range required {
		if !values[r] {
			t.Errorf("BOMTypeLabels 缺少 %q", r)
		}
	}
}

// TestMaterialTypeLabels 验证物料类型字典。
func TestMaterialTypeLabels(t *testing.T) {
	items := MaterialTypeLabels()
	values := make(map[string]bool)
	for _, item := range items {
		values[item.Value] = true
	}
	required := []string{
		model.MaterialTypeRaw,
		model.MaterialTypePurchased,
		model.MaterialTypeSemi,
		model.MaterialTypeFinished,
		model.MaterialTypeAuxiliary,
		model.MaterialTypePackage,
		model.MaterialTypeTooling,
		model.MaterialTypeService,
		model.MaterialTypeVirtual,
	}
	for _, r := range required {
		if !values[r] {
			t.Errorf("MaterialTypeLabels 缺少 %q", r)
		}
	}
	for _, item := range items {
		if item.Label == "" {
			t.Errorf("MaterialTypeLabels 项 %q 缺少 label", item.Value)
		}
	}
}

// TestMakeOrBuyLabels 验证制造/采购类型字典。
func TestMakeOrBuyLabels(t *testing.T) {
	items := MakeOrBuyLabels()
	if len(items) != 3 {
		t.Errorf("MakeOrBuyLabels len=%d, want 3", len(items))
	}
	expected := map[string]string{
		model.MakeOrBuyMake:      "自制",
		model.MakeOrBuyBuy:       "采购",
		model.MakeOrBuyOutsource: "外协",
	}
	got := make(map[string]string)
	for _, item := range items {
		got[item.Value] = item.Label
	}
	for v, l := range expected {
		if got[v] != l {
			t.Errorf("MakeOrBuyLabels[%q]=%q, want %q", v, got[v], l)
		}
	}
}

// TestOpTypeLabels 验证工序类型字典。
func TestOpTypeLabels(t *testing.T) {
	items := OpTypeLabels()
	if len(items) == 0 {
		t.Fatal("OpTypeLabels 返回空字典")
	}
	values := make(map[string]bool)
	for _, item := range items {
		values[item.Value] = true
		if item.Label == "" {
			t.Errorf("OpTypeLabels 项 %q 缺少 label", item.Value)
		}
	}
	required := []string{
		model.OpTypeMachining, model.OpTypeAssembly, model.OpTypeWelding,
		model.OpTypeTesting, model.OpTypeAging, model.OpTypePackaging,
		model.OpTypeInspect, model.OpTypeSMT, model.OpTypeDIP,
		model.OpTypeCoating, model.OpTypeDebug,
	}
	for _, r := range required {
		if !values[r] {
			t.Errorf("OpTypeLabels 缺少 %q", r)
		}
	}
}

// TestItemTypeLabels 验证物料行类型字典。
func TestItemTypeLabels(t *testing.T) {
	items := ItemTypeLabels()
	if len(items) == 0 {
		t.Fatal("ItemTypeLabels 返回空字典")
	}
	values := make(map[string]bool)
	for _, item := range items {
		values[item.Value] = true
		if item.Label == "" {
			t.Errorf("ItemTypeLabels 项 %q 缺少 label", item.Value)
		}
	}
	required := []string{
		model.ItemTypeRaw, model.ItemTypePart, model.ItemTypeComponent,
		model.ItemTypeSemi, model.ItemTypeProduct, model.ItemTypeAuxiliary,
		model.ItemTypePackage, model.ItemTypeTooling, model.ItemTypeService,
		model.ItemTypeVirtual, model.ItemTypeCable,
	}
	for _, r := range required {
		if !values[r] {
			t.Errorf("ItemTypeLabels 缺少 %q", r)
		}
	}
}

// TestChangeTypeLabels 验证工程变更类型字典。
func TestChangeTypeLabels(t *testing.T) {
	items := ChangeTypeLabels()
	expected := map[string]string{
		model.ChangeTypeECR:        "工程变更请求",
		model.ChangeTypeECO:        "工程变更指令",
		model.ChangeTypeDeviation:  "临时偏差",
	}
	got := make(map[string]string)
	for _, item := range items {
		got[item.Value] = item.Label
	}
	for v, l := range expected {
		if got[v] != l {
			t.Errorf("ChangeTypeLabels[%q]=%q, want %q", v, got[v], l)
		}
	}
}

// TestChangeActionLabels 验证变更动作字典。
func TestChangeActionLabels(t *testing.T) {
	items := ChangeActionLabels()
	expected := map[string]string{
		model.ChangeActionAdd:     "新增",
		model.ChangeActionModify:  "修改",
		model.ChangeActionDelete:  "删除",
		model.ChangeActionReplace: "替换",
	}
	got := make(map[string]string)
	for _, item := range items {
		got[item.Value] = item.Label
	}
	for v, l := range expected {
		if got[v] != l {
			t.Errorf("ChangeActionLabels[%q]=%q, want %q", v, got[v], l)
		}
	}
}

// TestIndustryTypeLabels 验证行业类型字典。
func TestIndustryTypeLabels(t *testing.T) {
	items := IndustryTypeLabels()
	expected := map[string]string{
		model.IndustryManufacturing: "生产制造业",
		model.IndustryEngineering:    "工程行业",
	}
	got := make(map[string]string)
	for _, item := range items {
		got[item.Value] = item.Label
	}
	for v, l := range expected {
		if got[v] != l {
			t.Errorf("IndustryTypeLabels[%q]=%q, want %q", v, got[v], l)
		}
	}
}

// TestBOMLevelLabels 验证 BOM 层级字典。
func TestBOMLevelLabels(t *testing.T) {
	items := BOMLevelLabels()
	expected := map[string]string{
		model.BOMLevelDesign:     "设计层",
		model.BOMLevelProcess:    "工艺层",
		model.BOMLevelProduction: "生产层",
		model.BOMLevelService:    "服务层",
	}
	got := make(map[string]string)
	for _, item := range items {
		got[item.Value] = item.Label
	}
	for v, l := range expected {
		if got[v] != l {
			t.Errorf("BOMLevelLabels[%q]=%q, want %q", v, got[v], l)
		}
	}
}

// TestAllDictionariesHaveLabels 验证所有字典项都包含 label。
func TestAllDictionariesHaveLabels(t *testing.T) {
	dicts := []struct {
		name string
		items []DictItem
	}{
		{"BOMStatusLabels", BOMStatusLabels()},
		{"BOMScopeLabels", BOMScopeLabels()},
		{"BOMTypeLabels", BOMTypeLabels()},
		{"MaterialTypeLabels", MaterialTypeLabels()},
		{"MakeOrBuyLabels", MakeOrBuyLabels()},
		{"OpTypeLabels", OpTypeLabels()},
		{"ItemTypeLabels", ItemTypeLabels()},
		{"ChangeTypeLabels", ChangeTypeLabels()},
		{"ChangeActionLabels", ChangeActionLabels()},
		{"IndustryTypeLabels", IndustryTypeLabels()},
		{"BOMLevelLabels", BOMLevelLabels()},
	}
	for _, d := range dicts {
		for _, item := range d.items {
			if item.Value == "" {
				t.Errorf("%s 包含空 value", d.name)
			}
			if item.Label == "" {
				t.Errorf("%s 包含空 label", d.name)
			}
		}
	}
}

// TestNoDuplicateValues 验证字典内 value 不重复。
func TestNoDuplicateValues(t *testing.T) {
	dicts := []struct {
		name string
		items []DictItem
	}{
		{"BOMStatusLabels", BOMStatusLabels()},
		{"BOMScopeLabels", BOMScopeLabels()},
		{"BOMTypeLabels", BOMTypeLabels()},
		{"MaterialTypeLabels", MaterialTypeLabels()},
		{"MakeOrBuyLabels", MakeOrBuyLabels()},
		{"OpTypeLabels", OpTypeLabels()},
		{"ItemTypeLabels", ItemTypeLabels()},
		{"ChangeTypeLabels", ChangeTypeLabels()},
		{"ChangeActionLabels", ChangeActionLabels()},
		{"IndustryTypeLabels", IndustryTypeLabels()},
		{"BOMLevelLabels", BOMLevelLabels()},
	}
	for _, d := range dicts {
		seen := make(map[string]bool)
		for _, item := range d.items {
			if seen[item.Value] {
				t.Errorf("%s 存在重复 value %q", d.name, item.Value)
			}
			seen[item.Value] = true
		}
	}
}