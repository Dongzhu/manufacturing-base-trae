package approval

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db), db
}

func TestRecord_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	actorID := model.NewUUID()

	user := model.User{
		ID:          actorID,
		Username:    "approver",
		DisplayName: "Approver",
		IsActive:    true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	err := svc.Record(ctx, RecordInput{
		EntityType: "purchase_order",
		EntityID:   entityID,
		Action:     "approve",
		FromStatus: "draft",
		ToStatus:   "approved",
		ActorID:    actorID,
		Comment:    "同意采购",
	})
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}

	var records []model.ApprovalRecord
	if err := db.Find(&records).Error; err != nil {
		t.Fatalf("query records: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("records count = %d, want 1", len(records))
	}
	r := records[0]
	if r.EntityType != "purchase_order" {
		t.Errorf("EntityType = %q, want %q", r.EntityType, "purchase_order")
	}
	if r.EntityID != entityID {
		t.Errorf("EntityID = %q, want %q", r.EntityID, entityID)
	}
	if r.Action != "approve" {
		t.Errorf("Action = %q, want %q", r.Action, "approve")
	}
	if r.FromStatus != "draft" {
		t.Errorf("FromStatus = %q, want %q", r.FromStatus, "draft")
	}
	if r.ToStatus != "approved" {
		t.Errorf("ToStatus = %q, want %q", r.ToStatus, "approved")
	}
	if r.ActorID != actorID {
		t.Errorf("ActorID = %q, want %q", r.ActorID, actorID)
	}
	if r.Comment != "同意采购" {
		t.Errorf("Comment = %q, want %q", r.Comment, "同意采购")
	}
	if r.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if r.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestRecord_MinimalFields(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.Record(ctx, RecordInput{
		EntityType: "contract",
		EntityID:   model.NewUUID(),
		Action:     "submit",
		FromStatus: "draft",
		ToStatus:   "pending",
		ActorID:    model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("Record with minimal fields error: %v", err)
	}
}

func TestRecord_MultipleForSameEntity(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	actorID := model.NewUUID()

	actions := []struct {
		Action     string
		FromStatus string
		ToStatus   string
	}{
		{"submit", "draft", "pending"},
		{"approve", "pending", "approved"},
		{"reject", "approved", "rejected"},
	}
	for i, a := range actions {
		if err := svc.Record(ctx, RecordInput{
			EntityType: "purchase_order",
			EntityID:   entityID,
			Action:     a.Action,
			FromStatus: a.FromStatus,
			ToStatus:   a.ToStatus,
			ActorID:    actorID,
			Comment:    "step",
		}); err != nil {
			t.Fatalf("Record[%d] error: %v", i, err)
		}
	}

	records, err := svc.ListByEntity(ctx, "purchase_order", entityID)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("records count = %d, want 3", len(records))
	}
	if records[0].Action != "submit" {
		t.Errorf("first action = %q, want %q", records[0].Action, "submit")
	}
	if records[2].Action != "reject" {
		t.Errorf("last action = %q, want %q", records[2].Action, "reject")
	}
}

func TestListByEntity_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	actorID := model.NewUUID()

	user := model.User{ID: actorID, Username: "actor1", DisplayName: "Actor 1", IsActive: true}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	for i := 0; i < 3; i++ {
		if err := svc.Record(ctx, RecordInput{
			EntityType: "invoice",
			EntityID:   entityID,
			Action:     "approve",
			FromStatus: "draft",
			ToStatus:   "approved",
			ActorID:    actorID,
		}); err != nil {
			t.Fatalf("Record[%d] error: %v", i, err)
		}
	}

	records, err := svc.ListByEntity(ctx, "invoice", entityID)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("records count = %d, want 3", len(records))
	}
	if records[0].Actor == nil {
		t.Error("Actor should be preloaded")
	}
	if records[0].Actor.Username != "actor1" {
		t.Errorf("Actor.Username = %q, want %q", records[0].Actor.Username, "actor1")
	}
}

func TestListByEntity_Empty(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	records, err := svc.ListByEntity(ctx, "nonexistent", model.NewUUID())
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(records) != 0 {
		t.Errorf("records count = %d, want 0", len(records))
	}
}

func TestListByEntity_FiltersByEntityType(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	actorID := model.NewUUID()

	svc.Record(ctx, RecordInput{
		EntityType: "purchase_order",
		EntityID:   entityID,
		Action:     "approve",
		FromStatus: "draft",
		ToStatus:   "approved",
		ActorID:    actorID,
	})
	svc.Record(ctx, RecordInput{
		EntityType: "contract",
		EntityID:   entityID,
		Action:     "sign",
		FromStatus: "draft",
		ToStatus:   "signed",
		ActorID:    actorID,
	})

	poRecords, err := svc.ListByEntity(ctx, "purchase_order", entityID)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(poRecords) != 1 {
		t.Fatalf("purchase_order records = %d, want 1", len(poRecords))
	}
	if poRecords[0].Action != "approve" {
		t.Errorf("action = %q, want %q", poRecords[0].Action, "approve")
	}

	contractRecords, err := svc.ListByEntity(ctx, "contract", entityID)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(contractRecords) != 1 {
		t.Fatalf("contract records = %d, want 1", len(contractRecords))
	}
	if contractRecords[0].Action != "sign" {
		t.Errorf("action = %q, want %q", contractRecords[0].Action, "sign")
	}
}

func TestListByEntity_FiltersByEntityID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entity1 := model.NewUUID()
	entity2 := model.NewUUID()
	actorID := model.NewUUID()

	svc.Record(ctx, RecordInput{
		EntityType: "purchase_order",
		EntityID:   entity1,
		Action:     "approve",
		FromStatus: "draft",
		ToStatus:   "approved",
		ActorID:    actorID,
	})
	svc.Record(ctx, RecordInput{
		EntityType: "purchase_order",
		EntityID:   entity2,
		Action:     "reject",
		FromStatus: "draft",
		ToStatus:   "rejected",
		ActorID:    actorID,
	})

	records, err := svc.ListByEntity(ctx, "purchase_order", entity1)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].EntityID != entity1 {
		t.Errorf("EntityID = %q, want %q", records[0].EntityID, entity1)
	}
}

func TestListByEntity_OrderedByCreatedAt(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	actorID := model.NewUUID()

	actions := []string{"first", "second", "third"}
	for _, a := range actions {
		if err := svc.Record(ctx, RecordInput{
			EntityType: "test",
			EntityID:   entityID,
			Action:     a,
			FromStatus: "s1",
			ToStatus:   "s2",
			ActorID:    actorID,
		}); err != nil {
			t.Fatalf("Record error: %v", err)
		}
	}

	records, err := svc.ListByEntity(ctx, "test", entityID)
	if err != nil {
		t.Fatalf("ListByEntity error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("records = %d, want 3", len(records))
	}
	for i, want := range actions {
		if records[i].Action != want {
			t.Errorf("records[%d].Action = %q, want %q", i, records[i].Action, want)
		}
	}
}
