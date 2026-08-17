package equipment

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func TestService_CreateAndGetEquipment(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	e := &model.Equipment{
		EquipmentCode: "EQ-001",
		Name:          "测试设备",
		EquipmentType: "machining",
		Manufacturer:  "Acme",
		Model:         "X-100",
		Status:        "idle",
	}
	if err := svc.CreateEquipment(ctx, e); err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if e.ID.IsEmpty() {
		t.Fatal("ID should be set")
	}

	got, err := svc.GetEquipment(ctx, e.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.EquipmentCode != "EQ-001" {
		t.Errorf("unexpected code: %s", got.EquipmentCode)
	}
}

func TestService_CreateEquipment_DuplicateCode(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	first := &model.Equipment{EquipmentCode: "EQ-DUP", Name: "first"}
	if err := svc.CreateEquipment(ctx, first); err != nil {
		t.Fatalf("first create: %v", err)
	}
	second := &model.Equipment{EquipmentCode: "EQ-DUP", Name: "second"}
	if err := svc.CreateEquipment(ctx, second); err != ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestService_UpdateEquipmentStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	e := &model.Equipment{EquipmentCode: "EQ-STS", Name: "n"}
	if err := svc.CreateEquipment(ctx, e); err != nil {
		t.Fatalf("create: %v", err)
	}

	// idle -> running
	updated, err := svc.UpdateEquipmentStatus(ctx, e.ID, "running", "开始工作", nil)
	if err != nil {
		t.Fatalf("update status: %v", err)
	}
	if updated.Status != "running" {
		t.Errorf("expected running, got %s", updated.Status)
	}

	// running -> scrapped (合法)
	updated, err = svc.UpdateEquipmentStatus(ctx, e.ID, "scrapped", "报废", nil)
	if err != nil {
		t.Fatalf("scrap: %v", err)
	}
	if updated.Status != "scrapped" {
		t.Errorf("expected scrapped, got %s", updated.Status)
	}

	// scrapped -> idle (非法)
	if _, err := svc.UpdateEquipmentStatus(ctx, e.ID, "idle", "尝试", nil); err == nil {
		t.Fatal("expected error transitioning from scrapped")
	}

	// 状态历史应当 >= 2 条
	hist, err := svc.GetStatusHistory(ctx, e.ID, 50)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(hist) < 2 {
		t.Errorf("expected >= 2 history entries, got %d", len(hist))
	}
}

func TestService_MaintenanceLog(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	e := &model.Equipment{EquipmentCode: "EQ-MT", Name: "n"}
	if err := svc.CreateEquipment(ctx, e); err != nil {
		t.Fatalf("create: %v", err)
	}

	log := &model.EquipmentMaintenanceLog{
		EquipmentID:     e.ID,
		MaintenanceType: "preventive",
		Title:           "定期保养",
	}
	if err := svc.CreateMaintenanceLog(ctx, log); err != nil {
		t.Fatalf("create log: %v", err)
	}

	// 设备状态应变为 maintenance
	eq, _ := svc.GetEquipment(ctx, e.ID)
	if eq.Status != "maintenance" {
		t.Errorf("expected maintenance, got %s", eq.Status)
	}

	// 完成维护
	if err := svc.CompleteMaintenanceLog(ctx, log.ID, 100.0, "", "完成"); err != nil {
		t.Fatalf("complete: %v", err)
	}
	eq, _ = svc.GetEquipment(ctx, e.ID)
	if eq.Status != "idle" {
		t.Errorf("expected idle after complete, got %s", eq.Status)
	}
}

func TestService_ListEquipment(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = svc.CreateEquipment(ctx, &model.Equipment{
			EquipmentCode: "EQ-L-" + string(rune('A'+i)),
			Name:          "n",
		})
	}
	result, err := svc.ListEquipment(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if result.Total != 3 {
		t.Errorf("expected 3, got %d", result.Total)
	}
}

func TestService_Stats(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	_ = svc.CreateEquipment(ctx, &model.Equipment{EquipmentCode: "EQ-S1", Name: "a"})
	_ = svc.CreateEquipment(ctx, &model.Equipment{EquipmentCode: "EQ-S2", Name: "b"})
	stats, err := svc.Stats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats == nil {
		t.Fatal("stats nil")
	}
}

func TestService_DeleteEquipment(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	e := &model.Equipment{EquipmentCode: "EQ-DEL", Name: "n"}
	if err := svc.CreateEquipment(ctx, e); err != nil {
		t.Fatalf("create: %v", err)
	}
	// idle 设备走软删除:状态流转到 scrapped
	if err := svc.DeleteEquipment(ctx, e.ID, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
	eq, _ := svc.GetEquipment(ctx, e.ID)
	if eq.Status != "scrapped" {
		t.Errorf("expected scrapped after delete, got %s", eq.Status)
	}
}