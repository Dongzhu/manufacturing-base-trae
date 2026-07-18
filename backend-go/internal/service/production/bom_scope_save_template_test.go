package production

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// TestSaveAsTemplate_RoundTrip 验证 BOM 另存为模板 → JSON payload 含 items+subsystems
func TestSaveAsTemplate_RoundTrip(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID, func(b *model.BOM) {
		b.Version = "2.5"
		b.Remark = "v2.5 标准模板"
	})
	mat := seedMaterial(t, db)
	seedBOMItem(t, db, bom.ID, mat.ID, func(it *model.BOMItem) {
		it.Quantity = 12.5
		it.UnitPrice = 1.99
	})
	seedBOMItem(t, db, bom.ID, mat.ID, func(it *model.BOMItem) {
		it.Quantity = 3.14159
		it.UnitPrice = 9.99
		it.PositionNo = "P2"
	})
	seedBOMSubsystem(t, db, bom.ID, "SS1", func(s *model.BOMSubsystem) {
		s.Name = "电源子系统"
		s.SortOrder = 1
	})

	tpl, err := svc.SaveAsTemplate(context.Background(), SaveAsTemplateInput{
		BOMID:        bom.ID,
		Name:         "标准BOM-电机",
		Code:         "TPL_MOTOR_001",
		Description:  "标准电机装配模板",
		IndustryType: "manufacturing",
		Tags:         "电机,标准",
		UserID:       model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("SaveAsTemplate err: %v", err)
	}
	if tpl.ID == "" {
		t.Fatal("expected tpl.ID to be set")
	}
	if tpl.Scope != "product" {
		t.Fatalf("expected scope=product, got %s", tpl.Scope)
	}

	// 解析 TemplateData 并断言物料项被 2 位小数舍入后保留
	var payload struct {
		Items []struct {
			Quantity  float64 `json:"quantity"`
			UnitPrice float64 `json:"unit_price"`
		} `json:"items"`
		Subsystems []struct {
			Code string `json:"code"`
		} `json:"subsystems"`
		Version string `json:"version"`
		Remark  string `json:"remark"`
	}
	if err := json.Unmarshal(tpl.TemplateData, &payload); err != nil {
		t.Fatalf("unmarshal tpl data: %v", err)
	}
	if len(payload.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(payload.Items))
	}
	if payload.Version != "2.5" {
		t.Fatalf("expected version=2.5, got %s", payload.Version)
	}
	if len(payload.Subsystems) != 1 || payload.Subsystems[0].Code != "SS1" {
		t.Fatalf("expected subsystems=[SS1], got %+v", payload.Subsystems)
	}
	// 3.14159 → 3.14（按硬约束 round2）
	foundPi := false
	for _, it := range payload.Items {
		if it.Quantity == 3.14 {
			foundPi = true
		}
	}
	if !foundPi {
		t.Fatalf("expected quantity=3.14 (rounded from 3.14159), got %+v", payload.Items)
	}
}

// TestSaveAsTemplate_MissingFields 验证 name/code 缺失返回错误
func TestSaveAsTemplate_MissingFields(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	_, err := svc.SaveAsTemplate(context.Background(), SaveAsTemplateInput{
		BOMID:  bom.ID,
		Name:   "",
		Code:   "",
		UserID: model.NewUUID(),
	})
	if err == nil {
		t.Fatal("expected error for missing name/code")
	}
}

// TestSaveAsTemplate_NotFound 验证不存在 BOM 返回错误
func TestSaveAsTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.SaveAsTemplate(context.Background(), SaveAsTemplateInput{
		BOMID:  "DOES_NOT_EXIST",
		Name:   "x",
		Code:   "y",
		UserID: model.NewUUID(),
	})
	if err == nil {
		t.Fatal("expected error for missing BOM")
	}
}
