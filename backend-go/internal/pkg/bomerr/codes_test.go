package bomerr

import "testing"

// TestMessage_KnownCodes 验证所有已声明的错误码都有非空默认消息。
func TestMessage_KnownCodes(t *testing.T) {
	codes := []ValidationCode{
		CodeBOMNoEmpty,
		CodeBOMVersionEmpty,
		CodeBOMProductEmpty,
		CodeBOMNoDuplicate,
		CodeBOMVersionFmt,
		CodeItemMaterialIDMissing,
		CodeItemQuantityInvalid,
		CodeItemUnitEmpty,
		CodeItemKeyPartZeroPrice,
		CodeItemNoDuplicate,
		CodeItemCycleDependency,
		CodeItemJSONInvalid,
		CodeBOMNoItems,
		CodeBOMMaterialDup,
		CodeCrossQtyAbnormal,
		CodeCrossUnitDiff,
		CodeCrossPriceDiff,
		CodeCrossPosNoDiff,
	}
	for _, c := range codes {
		msg := Message(c)
		if msg == "" {
			t.Errorf("Message(%q) 返回空字符串", c)
		}
		if msg == string(c) {
			t.Errorf("Message(%q) 未注册（返回了 code 本身）", c)
		}
	}
}

// TestMessage_UnknownCode 验证未注册的 code 返回自身字符串作为回退。
func TestMessage_UnknownCode(t *testing.T) {
	unknown := ValidationCode("UNKNOWN_CODE_XYZ")
	msg := Message(unknown)
	if msg != string(unknown) {
		t.Errorf("Message(%q) = %q, want 回退到自身字符串 %q", unknown, msg, string(unknown))
	}
}

// TestMessagesMap_AllCodesRegistered 验证 Messages map 包含所有导出的 code 常量。
func TestMessagesMap_AllCodesRegistered(t *testing.T) {
	required := []ValidationCode{
		CodeBOMNoEmpty, CodeBOMVersionEmpty, CodeBOMProductEmpty,
		CodeBOMNoDuplicate, CodeBOMVersionFmt,
		CodeItemMaterialIDMissing, CodeItemQuantityInvalid, CodeItemUnitEmpty,
		CodeItemKeyPartZeroPrice, CodeItemNoDuplicate, CodeItemCycleDependency,
		CodeItemJSONInvalid,
		CodeBOMNoItems, CodeBOMMaterialDup,
		CodeCrossQtyAbnormal, CodeCrossUnitDiff, CodeCrossPriceDiff, CodeCrossPosNoDiff,
	}
	for _, code := range required {
		if _, ok := Messages[code]; !ok {
			t.Errorf("Messages 缺少 code %q 的注册", code)
		}
	}
}

// TestMessagesMap_NoEmptyValues 验证 Messages map 中没有空值。
func TestMessagesMap_NoEmptyValues(t *testing.T) {
	for code, msg := range Messages {
		if msg == "" {
			t.Errorf("Messages[%q] 是空字符串", code)
		}
	}
}

// TestCodes_Unique 验证所有 code 常量唯一。
func TestCodes_Unique(t *testing.T) {
	codes := []ValidationCode{
		CodeBOMNoEmpty, CodeBOMVersionEmpty, CodeBOMProductEmpty,
		CodeBOMNoDuplicate, CodeBOMVersionFmt,
		CodeItemMaterialIDMissing, CodeItemQuantityInvalid, CodeItemUnitEmpty,
		CodeItemKeyPartZeroPrice, CodeItemNoDuplicate, CodeItemCycleDependency,
		CodeItemJSONInvalid,
		CodeBOMNoItems, CodeBOMMaterialDup,
		CodeCrossQtyAbnormal, CodeCrossUnitDiff, CodeCrossPriceDiff, CodeCrossPosNoDiff,
	}
	seen := make(map[ValidationCode]bool)
	for _, c := range codes {
		if seen[c] {
			t.Errorf("错误码 %q 重复定义", c)
		}
		seen[c] = true
	}
}

// TestMessagesMap_NoExtraEntries 验证 Messages map 中没有未导出的多余条目。
func TestMessagesMap_NoExtraEntries(t *testing.T) {
	declared := map[ValidationCode]bool{
		CodeBOMNoEmpty: true, CodeBOMVersionEmpty: true, CodeBOMProductEmpty: true,
		CodeBOMNoDuplicate: true, CodeBOMVersionFmt: true,
		CodeItemMaterialIDMissing: true, CodeItemQuantityInvalid: true,
		CodeItemUnitEmpty: true, CodeItemKeyPartZeroPrice: true,
		CodeItemNoDuplicate: true, CodeItemCycleDependency: true,
		CodeItemJSONInvalid: true,
		CodeBOMNoItems: true, CodeBOMMaterialDup: true,
		CodeCrossQtyAbnormal: true, CodeCrossUnitDiff: true,
		CodeCrossPriceDiff: true, CodeCrossPosNoDiff: true,
	}
	for code := range Messages {
		if !declared[code] {
			t.Errorf("Messages 包含未导出的 code %q", code)
		}
	}
}