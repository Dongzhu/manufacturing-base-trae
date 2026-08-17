package process

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func TestService_CreateAndGetProcess(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	p := &model.Process{
		ProcessCode:     "PRC-001",
		Name:            "机加工",
		Category:        "machining",
		StandardMinutes: 30,
		SetupMinutes:    5,
		IsCritical:      true,
	}
	if err := svc.CreateProcess(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := svc.GetProcess(ctx, p.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "机加工" {
		t.Errorf("unexpected name: %s", got.Name)
	}
}

func TestService_UpdateProcess(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	p := &model.Process{ProcessCode: "PRC-U", Name: "原名"}
	if err := svc.CreateProcess(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}
	p2 := &model.Process{Name: "新名", Category: "assembly", StandardMinutes: 60}
	updated, err := svc.UpdateProcess(ctx, p.ID, p2)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "新名" || updated.StandardMinutes != 60 {
		t.Errorf("update failed: %+v", updated)
	}
}

func TestService_DeleteProcess(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	p := &model.Process{ProcessCode: "PRC-D", Name: "n"}
	if err := svc.CreateProcess(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.DeleteProcess(ctx, p.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	got, _ := svc.GetProcess(ctx, p.ID)
	if got.Status != "deprecated" {
		t.Errorf("expected deprecated, got %s", got.Status)
	}
}

func TestService_CloneProcess(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	p := &model.Process{ProcessCode: "PRC-C", Name: "源"}
	if err := svc.CreateProcess(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}
	clone, err := svc.CloneProcess(ctx, p.ID, "PRC-CLONE")
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if clone.ProcessCode != "PRC-CLONE" {
		t.Errorf("unexpected code: %s", clone.ProcessCode)
	}
}

func TestService_StepStatusFlow(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	p := &model.Process{ProcessCode: "PRC-S", Name: "p"}
	if err := svc.CreateProcess(ctx, p); err != nil {
		t.Fatalf("create process: %v", err)
	}
	refID := model.NewUUID()
	step := &model.ProcessStep{
		ProcessID: p.ID,
		RefType:   "production_order",
		RefID:     refID,
		StepNo:    1,
	}
	if err := svc.CreateStep(ctx, step); err != nil {
		t.Fatalf("create step: %v", err)
	}
	// pending -> in_progress
	step, err := svc.UpdateStepStatus(ctx, step.ID, "in_progress")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if step.Status != "in_progress" {
		t.Errorf("expected in_progress, got %s", step.Status)
	}
	if step.ActualStart.IsZero() {
		t.Error("actual_start should be set")
	}
	// in_progress -> completed
	step, err = svc.UpdateStepStatus(ctx, step.ID, "completed")
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if step.Status != "completed" {
		t.Errorf("expected completed, got %s", step.Status)
	}
	// completed -> in_progress (非法)
	if _, err := svc.UpdateStepStatus(ctx, step.ID, "in_progress"); err == nil {
		t.Error("expected error transitioning from completed")
	}
}

func TestService_ReorderSteps(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	p := &model.Process{ProcessCode: "PRC-R", Name: "p"}
	_ = svc.CreateProcess(ctx, p)
	refID := model.NewUUID()
	ids := []model.ID{}
	for i := 1; i <= 3; i++ {
		s := &model.ProcessStep{
			ProcessID: p.ID, RefType: "production_order", RefID: refID,
			StepNo: i, Status: "pending",
		}
		_ = svc.CreateStep(ctx, s)
		ids = append(ids, s.ID)
	}
	// 倒序
	reversed := []model.ID{ids[2], ids[1], ids[0]}
	if err := svc.ReorderSteps(ctx, "production_order", refID, reversed); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	steps, _ := svc.ListSteps(ctx, "production_order", refID)
	if steps[0].ID != ids[2] || steps[1].ID != ids[1] || steps[2].ID != ids[0] {
		t.Errorf("reorder failed")
	}
}

func TestService_ListProcesses(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = svc.CreateProcess(ctx, &model.Process{ProcessCode: "PRC-L" + string(rune('A'+i)), Name: "n"})
	}
	result, err := svc.ListProcesses(ctx, query.Page{Page: 1, PageSize: 10})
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
	_ = svc.CreateProcess(ctx, &model.Process{ProcessCode: "PRC-S1", Name: "n"})
	stats, err := svc.Stats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats == nil {
		t.Fatal("stats nil")
	}
}