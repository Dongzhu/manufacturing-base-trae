package bomguard

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// makeApprovalSvcDB 构造一个全新 db + services,返回 db 以便 seed
func makeApprovalSvcDB(t *testing.T) (*ApprovalService, *gorm.DB) {
	t.Helper()
	db, cleanup := testDB(t)
	t.Cleanup(cleanup)
	audit := NewAuditLogService(db)
	risk := NewRiskService(db)
	svc := NewApprovalService(db, audit, risk, testConfig())
	return svc, db
}

// seedApprovalRequest 直接插入一条已带密码的审批请求
func seedApprovalRequest(t *testing.T, db *gorm.DB, reqID, sessionID, bomID, scope, action string, levels int, passwords []string) {
	t.Helper()
	hashes := make([]string, len(passwords))
	for i, p := range passwords {
		h, _ := bcrypt.GenerateFromPassword([]byte(p), 4)
		hashes[i] = string(h)
	}
	rawHashes, _ := json.Marshal(hashes)

	req := model.BOMGuardApprovalRequest{
		ID:                 reqID,
		SessionID:          sessionID,
		BOMID:              bomID,
		BOMScope:           scope,
		Action:             action,
		RiskLevel:          "low",
		Status:             model.BOMGuardApprovalPending,
		RequesterID:        "requester-1",
		LevelPasswordHashes: rawHashes,
		CurrentLevel:       1,
		RequiredLevels:     levels,
	}
	if err := db.Create(&req).Error; err != nil {
		t.Fatalf("seed req: %v", err)
	}

	roles := []string{model.BOMGuardRoleReviewer, model.BOMGuardRoleApprover, model.BOMGuardRoleAdmin}
	for i := 1; i <= levels; i++ {
		step := model.BOMGuardApprovalStep{
			ID:               reqID + "-step-" + intToStr(i),
			RequestID:        reqID,
			Level:            i,
			RoleRequired:     roles[i-1],
			PasswordRequired: true,
			Status:           model.BOMGuardStepPending,
		}
		if err := db.Create(&step).Error; err != nil {
			t.Fatalf("seed step %d: %v", i, err)
		}
	}
}

func TestApprovalService_SubmitStep_Approve_OneLevel(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "update", 1, []string{"pass1"})

	result, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID:  "req-1",
		Level:      1,
		ReviewerID: "reviewer-1",
		Password:   "pass1",
		Comment:    "OK",
		Approve:    true,
	})
	if err != nil {
		t.Fatalf("SubmitStep: %v", err)
	}
	if !result.AllApproved {
		t.Errorf("expected AllApproved=true")
	}
	if result.NewStatus != model.BOMGuardApprovalApproved {
		t.Errorf("expected status approved, got %s", result.NewStatus)
	}
}

func TestApprovalService_SubmitStep_Reject(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "delete", 3, []string{"p1", "p2", "p3"})

	result, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID:  "req-1",
		Level:      1,
		ReviewerID: "rev-1",
		Password:   "p1",
		Comment:    "reject",
		Approve:    false,
	})
	if err != nil {
		t.Fatalf("SubmitStep: %v", err)
	}
	if result.NewStatus != model.BOMGuardApprovalRejected {
		t.Errorf("expected rejected, got %s", result.NewStatus)
	}
	if result.AllApproved {
		t.Errorf("expected AllApproved=false on reject")
	}
}

func TestApprovalService_SubmitStep_WrongPassword(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "update", 1, []string{"correct"})

	_, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID:  "req-1",
		Level:      1,
		ReviewerID: "rev-1",
		Password:   "WRONG",
		Approve:    true,
	})
	if err == nil {
		t.Errorf("expected error for wrong password")
	}
}

func TestApprovalService_SubmitStep_WrongLevel(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "delete", 3, []string{"p1", "p2", "p3"})

	_, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID:  "req-1",
		Level:      2, // 应当先通过 level=1
		ReviewerID: "rev-1",
		Password:   "p2",
		Approve:    true,
	})
	if err == nil {
		t.Errorf("expected error for wrong level")
	}
}

func TestApprovalService_SubmitStep_ThreeLevels(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "delete", 3, []string{"p1", "p2", "p3"})

	r1, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID: "req-1", Level: 1, ReviewerID: "rev-1", Password: "p1", Approve: true,
	})
	if err != nil {
		t.Fatalf("level 1: %v", err)
	}
	if r1.AllApproved {
		t.Errorf("should not be AllApproved at level 1")
	}

	r2, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID: "req-1", Level: 2, ReviewerID: "rev-2", Password: "p2", Approve: true,
	})
	if err != nil {
		t.Fatalf("level 2: %v", err)
	}
	if r2.AllApproved {
		t.Errorf("should not be AllApproved at level 2")
	}

	r3, err := svc.SubmitStep(context.Background(), SubmitStepInput{
		RequestID: "req-1", Level: 3, ReviewerID: "rev-3", Password: "p3", Approve: true,
	})
	if err != nil {
		t.Fatalf("level 3: %v", err)
	}
	if !r3.AllApproved {
		t.Errorf("should be AllApproved at level 3")
	}
}

func TestApprovalService_GetStatus(t *testing.T) {
	svc, db := makeApprovalSvcDB(t)
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "update", 1, []string{"p1"})

	req, steps, err := svc.GetStatus(context.Background(), "req-1")
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if req.ID != "req-1" {
		t.Errorf("expected req-1, got %s", req.ID)
	}
	if len(steps) != 1 {
		t.Errorf("expected 1 step, got %d", len(steps))
	}
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []rune{}
	for n > 0 {
		digits = append([]rune{rune('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
