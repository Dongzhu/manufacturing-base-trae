package bomguard

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestSessionService_Open(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	sess, err := svc.Open(ctx, OpenInput{
		UserID: "u1", BOMID: "bom-1", BOMScope: "project", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if sess.ID == "" {
		t.Errorf("ID should not be empty")
	}
	if sess.Status != model.BOMGuardSessionEditing {
		t.Errorf("expected status editing, got %s", sess.Status)
	}
	if sess.ExpireAt.Before(time.Now()) {
		t.Errorf("ExpireAt should be in the future")
	}
}

func TestSessionService_Open_InvalidScope(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	_, err := svc.Open(ctx, OpenInput{
		UserID: "u1", BOMID: "bom-1", BOMScope: "garbage",
	})
	if err == nil {
		t.Errorf("expected error for invalid scope")
	}
}

func TestSessionService_Open_MissingFields(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	_, err := svc.Open(ctx, OpenInput{UserID: "", BOMID: "b1", BOMScope: "project"})
	if err == nil {
		t.Errorf("expected error for missing user_id")
	}
	_, err = svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "", BOMScope: "project"})
	if err == nil {
		t.Errorf("expected error for missing bom_id")
	}
}

func TestSessionService_Get(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	opened, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	got, err := svc.Get(ctx, opened.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.UserID != "u1" {
		t.Errorf("expected user_id u1, got %s", got.UserID)
	}
}

func TestSessionService_ApplyEdit(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	sess, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	err := svc.ApplyEdit(ctx, ApplyEditInput{
		SessionID: sess.ID,
		ActorID:   "u1",
		Edit: model.BOMGuardEditOp{
			Op:         "create",
			EntityType: "bom_item",
			EntityID:   "item-1",
			NewValue:   map[string]interface{}{"name": "X"},
		},
	})
	if err != nil {
		t.Fatalf("ApplyEdit: %v", err)
	}
	edits, _ := svc.GetEdits(ctx, sess.ID)
	if len(edits) != 1 {
		t.Errorf("expected 1 edit, got %d", len(edits))
	}
}

func TestSessionService_ApplyEdit_WrongActor(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	sess, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	err := svc.ApplyEdit(ctx, ApplyEditInput{
		SessionID: sess.ID,
		ActorID:   "u2", // 不同用户
		Edit:      model.BOMGuardEditOp{Op: "create", EntityType: "bom_item"},
	})
	if err == nil {
		t.Errorf("expected error for wrong actor")
	}
}

func TestSessionService_ApplyEdit_ExpiredSession(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	cfg := testConfig()
	cfg.SandboxSessionTTLHrs = -1 // 立即过期
	svc := NewSessionService(db, audit, cfg)
	ctx := context.Background()

	sess, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	err := svc.ApplyEdit(ctx, ApplyEditInput{
		SessionID: sess.ID,
		ActorID:   "u1",
		Edit:      model.BOMGuardEditOp{Op: "create", EntityType: "bom_item"},
	})
	if err == nil {
		t.Errorf("expected error for expired session")
	}
}

func TestSessionService_Transition(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	sess, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	if err := svc.Transition(ctx, sess.ID, model.BOMGuardSessionBackedUp, "u1", "127.0.0.1"); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	got, _ := svc.Get(ctx, sess.ID)
	if got.Status != model.BOMGuardSessionBackedUp {
		t.Errorf("expected status backed_up, got %s", got.Status)
	}
}

func TestSessionService_ExpireExpired(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewSessionService(db, audit, testConfig())
	ctx := context.Background()

	sess, _ := svc.Open(ctx, OpenInput{UserID: "u1", BOMID: "b1", BOMScope: "project"})

	// 手动把 expire_at 改成过去(用 UTC 以匹配 nowUTC())
	db.Model(sess).Update("expire_at", time.Now().UTC().Add(-time.Hour))

	n, err := svc.ExpireExpired(ctx)
	if err != nil {
		t.Fatalf("ExpireExpired: %v", err)
	}
	if n < 1 {
		t.Errorf("expected at least 1 expired, got %d", n)
	}
}

func stringPtr(s string) *string { return &s }
