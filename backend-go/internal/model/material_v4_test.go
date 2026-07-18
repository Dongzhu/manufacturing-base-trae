package model

import (
	"encoding/json"
	"testing"
)

func TestMaterialV4Fields(t *testing.T) {
	m := Material{
		ID:     "mat-001",
		Code:   "MAT-001",
		Name:   "测试物料",
		Spec:   "测试规格",
		Unit:   "台",
		Category: "electrical",
		UnitPrice: 100.50,
		IsKeyMaterial: true,
		Icon:    "⚡",
		Color:   "#ff6b35",
		CustomFields: `{"电压":"220V","功率":"5kW"}`,
		Model3D:      `{"type":"box","size":[0.5,0.5,0.5]}`,
	}

	// 验证 JSON 序列化包含新字段
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}
	jsonStr := string(data)

	checks := []string{
		`"icon":"⚡"`,
		`"color":"#ff6b35"`,
		`"custom_fields":"{\"电压\":\"220V\",\"功率\":\"5kW\"}"`,
		`"model_3d":"{\"type\":\"box\",\"size\":[0.5,0.5,0.5]}"`,
		`"unit_price":100.5`,
		`"is_key_material":true`,
		`"category":"electrical"`,
	}
	for _, c := range checks {
		if !contains(jsonStr, c) {
			t.Errorf("expected JSON to contain %q, got: %s", c, jsonStr)
		}
	}
}

func TestMaterialV4Fields_Omitempty(t *testing.T) {
	m := Material{
		ID:   "mat-002",
		Code: "MAT-002",
		Name: "基础物料",
		Unit: "pcs",
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}
	jsonStr := string(data)
	// 未设置的可选字段不应出现
	notExpected := []string{
		`"icon"`,
		`"color"`,
		`"custom_fields"`,
		`"model_3d"`,
	}
	for _, c := range notExpected {
		if contains(jsonStr, c) {
			t.Errorf("expected JSON NOT to contain %q, got: %s", c, jsonStr)
		}
	}
}

func TestMaterialV4CustomFields_Parse(t *testing.T) {
	jsonStr := `{"电压":"220V","功率":"5kW","防护等级":"IP67"}`
	m := Material{
		ID:           "mat-003",
		CustomFields: jsonStr,
	}
	if m.CustomFields != jsonStr {
		t.Errorf("custom_fields string mismatch")
	}
	// 验证能解析为对象
	var parsed map[string]string
	if err := json.Unmarshal([]byte(m.CustomFields), &parsed); err != nil {
		t.Fatalf("parse custom_fields failed: %v", err)
	}
	if parsed["电压"] != "220V" {
		t.Errorf("电压 field mismatch: %v", parsed)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
