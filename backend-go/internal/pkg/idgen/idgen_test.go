package idgen

import (
	"strings"
	"testing"
)

func TestValidateID_Valid(t *testing.T) {
	validIDs := []string{
		"SUP2601010123456789a",
		"MAT260101abcdef01234",
		"PRJ26010100000000000",
		"BAT260101fffffffffff",
		"PO260101010203040506",
		"SO26010101020304abcd",
		"DR260101aabbccddeeff",
		"INS2601010123456789a",
		"ACC260101abcdef01234",
		"FD260101010203040506",
		"OO260101abcdefabcdef",
		"EQ2601010123456789ab",
		"USR2601010000000000a",
		"LE260101abcdefabcdef",
		"REL2601010123456789a",
		"PUO260101012345abcde",
		"INV260101fedcba98765",
		"SH2601010123456789ab",
		"CR260101abcdef012345",
		"CP2601010123456789ab",
		"QI260101abcdefabcdef",
		"WH260101abcdef012345",
		"CT2601010123456789ab",
	}

	for _, id := range validIDs {
		result := ValidateID(id)
		if !result.Valid {
			t.Errorf("ValidateID(%q) expected valid, got invalid: %s", id, result.Message)
		}
		if result.ModuleType == "" {
			t.Errorf("ValidateID(%q) ModuleType is empty", id)
		}
		if len(result.Date) != 6 {
			t.Errorf("ValidateID(%q) Date len=%d, want 6", id, len(result.Date))
		}
		if len(result.Random) < 2 || len(result.Random) > 12 {
			t.Errorf("ValidateID(%q) Random len=%d, want 2-12", id, len(result.Random))
		}
	}
}

func TestValidateID_InvalidFormat(t *testing.T) {
	cases := []string{
		"",                    // 空
		"   ",                 // 空格
		"SUP",                 // 无日期和随机码
		"SUP2601",             // 日期不完整
		"SUP260101",           // 无随机码
		"sup2601010123456789ab", // 小写前缀
		"SUP260101a",          // 随机码仅1位（边界）
		"SUP2601010123456789abcdef", // 随机码超过12位
		"1232601010123456789", // 数字前缀
		"SUP260101!",          // 特殊字符
		"SUP-260101-abcd",     // 连字符分隔
	}

	for _, id := range cases {
		result := ValidateID(id)
		if result.Valid {
			t.Errorf("ValidateID(%q) expected invalid, got valid", id)
		}
		if !strings.Contains(result.Message, "格式不符") {
			t.Errorf("ValidateID(%q) message=%q, want contain '格式不符'", id, result.Message)
		}
	}
}

func TestValidateID_InvalidMonth(t *testing.T) {
	cases := []struct {
		id  string
		msg string
	}{
		{"SUP2600010123456789", "月份无效"},
		{"SUP261301abcdef0123", "月份无效"},
	}

	for _, c := range cases {
		result := ValidateID(c.id)
		if result.Valid {
			t.Errorf("ValidateID(%q) expected invalid, got valid", c.id)
		}
		if !strings.Contains(result.Message, c.msg) {
			t.Errorf("ValidateID(%q) message=%q, want contain %q", c.id, result.Message, c.msg)
		}
	}
}

func TestValidateID_InvalidDay(t *testing.T) {
	cases := []struct {
		id  string
		msg string
	}{
		{"SUP260100abcdef0123", "日期无效"},
		{"SUP2601320123456789", "日期无效"},
	}

	for _, c := range cases {
		result := ValidateID(c.id)
		if result.Valid {
			t.Errorf("ValidateID(%q) expected invalid, got valid", c.id)
		}
		if !strings.Contains(result.Message, c.msg) {
			t.Errorf("ValidateID(%q) message=%q, want contain %q", c.id, result.Message, c.msg)
		}
	}
}

func TestValidateID_UnknownPrefix(t *testing.T) {
	result := ValidateID("XXX2601010123456789ab")
	if !result.Valid {
		t.Errorf("ValidateID expected valid (unknown prefix allowed), got invalid: %s", result.Message)
	}
	if result.ModuleType != "unknown" {
		t.Errorf("ValidateID module=%q, want 'unknown'", result.ModuleType)
	}
}

func TestValidateID_TrimsWhitespace(t *testing.T) {
	result := ValidateID("  SUP2601010123456789ab  ")
	if !result.Valid {
		t.Errorf("ValidateID with whitespace expected valid, got invalid: %s", result.Message)
	}
}

func TestGenerateByModule(t *testing.T) {
	modules := []string{
		"project",
		"batch",
		"goods_batch",
		"field_document",
		"field_doc",
		"production_order",
		"outbound_order",
		"material",
		"product",
		"supplier",
		"customer",
		"warehouse",
		"purchase_order",
		"sales_order",
		"quality_inspection",
		"quality",
		"contract",
		"invoice",
		"shipment",
		"cash_receipt",
		"customs_payment",
		"delivery_receipt",
		"equipment",
		"user",
		"batch_lineage_event",
		"lineage_event",
		"project_relation",
		"relation",
		"unknown_module",
	}

	for _, module := range modules {
		id := GenerateByModule(module)
		if id == "" {
			t.Errorf("GenerateByModule(%q) returned empty", module)
		}
		if module == "unknown_module" {
			if len(id) != 36 {
				t.Errorf("GenerateByModule(%q) len=%d, want 36 (UUID)", module, len(id))
			}
		} else {
			if len(id) != 20 {
				t.Errorf("GenerateByModule(%q) len=%d, want 20", module, len(id))
			}
			result := ValidateID(id)
			if !result.Valid {
				t.Errorf("GenerateByModule(%q) id=%q invalid: %s", module, id, result.Message)
			}
		}
	}
}

func TestGenerateByModule_PrefixConsistency(t *testing.T) {
	expectedPrefixes := map[string]string{
		"project":         "PRJ",
		"supplier":        "SUP",
		"material":        "MAT",
		"product":         "PRD",
		"purchase_order":  "PUO",
		"sales_order":     "SO",
		"shipment":        "SH",
		"invoice":         "INV",
		"cash_receipt":    "CR",
		"customs_payment": "CP",
		"quality":         "QI",
		"customer":        "CUS",
	}
	for module, prefix := range expectedPrefixes {
		for i := 0; i < 5; i++ {
			id := GenerateByModule(module)
			if !strings.HasPrefix(id, prefix) {
				t.Errorf("GenerateByModule(%q) id=%q, want prefix %q", module, id, prefix)
			}
		}
	}
}

func TestShortUUID(t *testing.T) {
	uuid := ShortUUID()
	if uuid == "" {
		t.Error("ShortUUID returned empty")
	}
	if len(uuid) != 36 {
		t.Errorf("ShortUUID len=%d, want 36", len(uuid))
	}
	parts := strings.Split(uuid, "-")
	if len(parts) != 5 {
		t.Errorf("ShortUUID parts=%d, want 5", len(parts))
	}
	for i, p := range parts {
		expectedLen := []int{8, 4, 4, 4, 12}[i]
		if len(p) != expectedLen {
			t.Errorf("ShortUUID part[%d] len=%d, want %d", i, len(p), expectedLen)
		}
	}
}

func TestShortUUID_Unique(t *testing.T) {
	set := make(map[string]bool)
	for i := 0; i < 100; i++ {
		uuid := ShortUUID()
		if set[uuid] {
			t.Errorf("ShortUUID duplicate: %q", uuid)
		}
		set[uuid] = true
	}
}

func TestMustGenerate(t *testing.T) {
	for _, module := range []string{"project", "batch", "material", "supplier"} {
		id := MustGenerate(module)
		if id == "" {
			t.Errorf("MustGenerate(%q) returned empty", module)
		}
	}
}

func TestMustGenerate_PanicOnEmpty(t *testing.T) {
	id := MustGenerate("")
	if id == "" {
		t.Error("MustGenerate('') returned empty, expected non-empty default ID")
	}
	if len(id) != 36 {
		t.Errorf("MustGenerate('') id=%q len=%d, want 36 (UUID for unknown)", id, len(id))
	}
}

func TestGetModulePrefixes(t *testing.T) {
	prefixes := GetModulePrefixes()
	if len(prefixes) == 0 {
		t.Error("GetModulePrefixes returned empty map")
	}
	expected := map[string]string{
		"project":        "PRJ",
		"goods_batch":    "BAT",
		"supplier":       "SUP",
		"material":       "MAT",
		"purchase_order": "PUO",
		"invoice":        "INV",
		"shipment":       "SH",
		"quality":        "QI",
		"cash_receipt":   "CR",
	}
	for module, prefix := range expected {
		if prefixes[module] != prefix {
			t.Errorf("GetModulePrefixes[%q]=%q, want %q", module, prefixes[module], prefix)
		}
	}
	copy := GetModulePrefixes()
	copy["test"] = "TEST"
	original := GetModulePrefixes()
	if original["test"] != "" {
		t.Error("GetModulePrefixes should return copy, not reference")
	}
}

func TestGenerateShortID_Format(t *testing.T) {
	id := SupplierID()
	if len(id) != 20 {
		t.Errorf("SupplierID len=%d, want 20", len(id))
	}
	prefix := id[:3]
	if prefix != "SUP" {
		t.Errorf("SupplierID prefix=%q, want SUP", prefix)
	}
	date := id[3:9]
	if len(date) != 6 {
		t.Errorf("date len=%d, want 6", len(date))
	}
	random := id[9:]
	if len(random) < 2 || len(random) > 12 {
		t.Errorf("random len=%d, want 2-12", len(random))
	}
}

func TestGenerateShortID_Uniqueness(t *testing.T) {
	set := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := SupplierID()
		if set[id] {
			t.Errorf("Duplicate ID generated: %q", id)
		}
		set[id] = true
		if len(id) != 20 {
			t.Errorf("ID len=%d, want 20", len(id))
		}
	}
}

func TestValidateID_EdgeCases(t *testing.T) {
	validCases := []string{
		"SUP2601010123456789", // 2字符前缀总长度=2+6+12=20
		"MAT260101abcdef0123", // 3字符前缀总长度=3+6+11=20
		"SUP260131abcdef0123", // 月份01，日期31
		"SUP2612010123456789", // 月份12，日期01
	}
	for _, id := range validCases {
		result := ValidateID(id)
		if !result.Valid {
			t.Errorf("ValidateID(%q) expected valid, got invalid: %s", id, result.Message)
		}
	}
}

func TestAllGeneratorsProduceValidIDs(t *testing.T) {
	generators := []func() string{
		ProjectID, BatchID, FieldDocID, ProductionOrderID, OutboundOrderID,
		MaterialID, ProductID, SupplierID, CustomerID, WarehouseID,
		PurchaseOrderID, SalesOrderID, QualityInspectionID, ContractID,
		InvoiceID, ShipmentID, CashReceiptID, CustomsPaymentID,
		DeliveryReceiptID, EquipmentID, UserID, LineageEventID, RelationID,
	}
	for i, gen := range generators {
		id := gen()
		if len(id) != 20 {
			t.Errorf("generator #%d produced id len=%d, want 20: %s", i, len(id), id)
		}
		result := ValidateID(id)
		if !result.Valid {
			t.Errorf("generator #%d produced invalid id %q: %s", i, id, result.Message)
		}
	}
}
