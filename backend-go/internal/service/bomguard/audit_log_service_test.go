package bomguard

import (
	"context"
	"testing"

	"gorm.io/gorm"
)

func TestAuditLogService_Record(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	bomID := "bom-1"
	scope := "project"
	actor := "user-1"
	err := svc.Record(ctx, RecordInput{
		ActorID:    actor,
		Action:     "test_action",
		EntityType: "bom",
		BOMID:      &bomID,
		BOMScope:   &scope,
		Result:     "success",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
}

func TestAuditLogService_Record_Fail(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	err := svc.Record(ctx, RecordInput{
		ActorID:    "u1",
		Action:     "fail_op",
		EntityType: "bom",
		Result:     "fail",
		ErrorMsg:   "测试失败信息",
	})
	if err != nil {
		t.Fatalf("Record fail: %v", err)
	}
}

func TestAuditLogService_RecordTx(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return svc.RecordTx(ctx, tx, RecordInput{
			ActorID:    "u1",
			Action:     "tx_op",
			EntityType: "bom",
			Result:     "success",
		})
	})
	if err != nil {
		t.Fatalf("RecordTx: %v", err)
	}
}

func TestAuditLogService_List_FilterByActor(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		_ = svc.Record(ctx, RecordInput{
			ActorID:    "alice",
			Action:     "op",
			EntityType: "bom",
			Result:     "success",
		})
	}
	for i := 0; i < 3; i++ {
		_ = svc.Record(ctx, RecordInput{
			ActorID:    "bob",
			Action:     "op",
			EntityType: "bom",
			Result:     "success",
		})
	}

	items, total, err := svc.List(ctx, ListFilter{ActorID: "alice", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 5 {
		t.Errorf("expected 5 for alice, got %d", total)
	}
	if len(items) != 5 {
		t.Errorf("expected 5 items, got %d", len(items))
	}
}

func TestAuditLogService_List_FilterByAction(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	_ = svc.Record(ctx, RecordInput{ActorID: "u1", Action: "create", EntityType: "bom", Result: "success"})
	_ = svc.Record(ctx, RecordInput{ActorID: "u1", Action: "update", EntityType: "bom", Result: "success"})

	items, total, err := svc.List(ctx, ListFilter{Action: "create", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("expected 1 create record, got total=%d items=%d", total, len(items))
	}
}

func TestAuditLogService_List_Pagination(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewAuditLogService(db)
	ctx := context.Background()

	for i := 0; i < 25; i++ {
		_ = svc.Record(ctx, RecordInput{ActorID: "u1", Action: "op", EntityType: "bom", Result: "success"})
	}

	_, total, err := svc.List(ctx, ListFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 25 {
		t.Errorf("expected total 25, got %d", total)
	}

	items, _, _ := svc.List(ctx, ListFilter{Page: 2, PageSize: 10})
	if len(items) != 10 {
		t.Errorf("expected 10 items on page 2, got %d", len(items))
	}
}
