package bomguard

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// makeCommitSvcDB 构造 commit service 测试环境
func makeCommitSvcDB(t *testing.T) (svc *CommitService, db *gorm.DB, sessSvc *SessionService, backupSvc *BackupService, approvalSvc *ApprovalService) {
	t.Helper()
	db, cleanup := testDB(t)
	t.Cleanup(cleanup)

	// 在测试 db 上建 BOM 表
	schema := `
		CREATE TABLE IF NOT EXISTS boms (id TEXT PRIMARY KEY, name TEXT, project_id TEXT, bom_scope TEXT);
		CREATE TABLE IF NOT EXISTS materials (id TEXT PRIMARY KEY, name TEXT);
		CREATE TABLE IF NOT EXISTS bom_items (
			id TEXT PRIMARY KEY,
			bom_id TEXT,
			material_id TEXT,
			quantity REAL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS bom_subsystems (id TEXT PRIMARY KEY, bom_id TEXT, name TEXT);
		CREATE TABLE IF NOT EXISTS bom_item_substitutes (id TEXT PRIMARY KEY, bom_item_id TEXT, substitute_material_id TEXT);
		CREATE TABLE IF NOT EXISTS bom_inheritances (id TEXT PRIMARY KEY, parent_bom_id TEXT, child_bom_id TEXT);
		CREATE TABLE IF NOT EXISTS bom_assemblies (id TEXT PRIMARY KEY, assembly_bom_id TEXT, component_bom_id TEXT);
	`
	if err := db.Exec(schema).Error; err != nil {
		t.Fatalf("migrate: %v", err)
	}

	audit := NewAuditLogService(db)
	riskSvc := NewRiskService(db)
	sessSvc = NewSessionService(db, audit, testConfig())
	backupSvc = NewBackupService(db, audit, testConfig())
	approvalSvc = NewApprovalService(db, audit, riskSvc, testConfig())
	svc = NewCommitService(db, sessSvc, backupSvc, audit, approvalSvc)
	return svc, db, sessSvc, backupSvc, approvalSvc
}

// seedCommittedSession 创建一个 staged 状态的 session(含 edits)
func seedCommittedSession(t *testing.T, db *gorm.DB, sessSvc *SessionService, sessID, bomID, userID string, edits []model.BOMGuardEditOp) *model.BOMGuardSandboxSession {
	t.Helper()
	editsJSON, _ := json.Marshal(edits)
	sess := &model.BOMGuardSandboxSession{
		ID:        sessID,
		UserID:    userID,
		BOMID:     bomID,
		BOMScope:  "project",
		Status:    model.BOMGuardSessionEditing,
		EditsJSON: string(editsJSON),
	}
	if err := db.Create(sess).Error; err != nil {
		t.Fatalf("seed session: %v", err)
	}
	// 转换到 staged
	if err := sessSvc.Transition(context.Background(), sessID, model.BOMGuardSessionStaged, userID, "127.0.0.1"); err != nil {
		t.Fatalf("transition to staged: %v", err)
	}
	return sess
}

// seedApprovedRequest 创建一个 approved 状态的审批请求
func seedApprovedRequest(t *testing.T, db *gorm.DB, approvalSvc *ApprovalService, reqID, sessID, bomID, action, requester string, levels int) {
	t.Helper()
	passwords := make([]string, levels)
	for i := range passwords {
		passwords[i] = "p" + intToStr(i+1)
	}
	seedApprovalRequest(t, db, reqID, sessID, bomID, "project", action, levels, passwords)
	// 依次通过所有审批级
	for i := 1; i <= levels; i++ {
		_, err := approvalSvc.SubmitStep(context.Background(), SubmitStepInput{
			RequestID: reqID, Level: i, ReviewerID: "rev-" + intToStr(i),
			Password: passwords[i-1], Approve: true,
		})
		if err != nil {
			t.Fatalf("submit step %d: %v", i, err)
		}
	}
}

// =============================================================================
// Commit 校验失败测试
// =============================================================================

func TestCommitService_Rejects_EmptySessionID(t *testing.T) {
	svc, _, _, _, _ := makeCommitSvcDB(t)
	_, err := svc.Commit(context.Background(), CommitInput{
		SessionID: "", RequestID: "r1", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for empty session_id")
	}
}

func TestCommitService_Rejects_EmptyRequestID(t *testing.T) {
	svc, _, _, _, _ := makeCommitSvcDB(t)
	_, err := svc.Commit(context.Background(), CommitInput{
		SessionID: "s1", RequestID: "", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for empty request_id")
	}
}

func TestCommitService_Rejects_RequestNotFound(t *testing.T) {
	svc, _, _, _, _ := makeCommitSvcDB(t)
	_, err := svc.Commit(context.Background(), CommitInput{
		SessionID: "s1", RequestID: "nonexistent", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for nonexistent request")
	}
}

func TestCommitService_Rejects_WhenApprovalNotApproved(t *testing.T) {
	svc, db, _, _, _ := makeCommitSvcDB(t)
	ctx := context.Background()

	// 创建一个 pending 状态的 request
	seedApprovalRequest(t, db, "req-1", "sess-1", "bom-1", "project", "update", 1, []string{"p1"})

	// 还需要 session(为后续避免 record not found 报错)
	db.Create(&model.BOMGuardSandboxSession{
		ID: "sess-1", UserID: "u1", BOMID: "bom-1", BOMScope: "project",
		Status: model.BOMGuardSessionStaged, EditsJSON: "[]",
	})

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for pending approval")
	}
}

func TestCommitService_Rejects_WhenSessionMismatch(t *testing.T) {
	svc, db, _, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	// 审批绑定的 session 是 sess-A,但 commit 传 sess-B
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-A", "bom-1", "update", "u1", 1)

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-B", RequestID: "req-1", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for session mismatch")
	}
}

func TestCommitService_Rejects_WhenSessionNotStaged(t *testing.T) {
	svc, db, sessSvc, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	// 创建一个 session 但不转换到 staged
	sess := &model.BOMGuardSandboxSession{
		ID: "sess-1", UserID: "u1", BOMID: "bom-1", BOMScope: "project",
		Status: model.BOMGuardSessionEditing, EditsJSON: "[]",
	}
	db.Create(sess)
	_ = sessSvc // 触发初始化

	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "bom-1", "update", "u1", 1)

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for non-staged session")
	}
}

// =============================================================================
// Commit 成功路径
// =============================================================================

func TestCommitService_AppliesCreateEditsToMainDB(t *testing.T) {
	svc, db, sessSvc, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	// 准备:materials 表里有 m1
	db.Exec(`INSERT INTO materials VALUES ('m1', 'Mat1')`)
	db.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

	edits := []model.BOMGuardEditOp{{
		Op:         "create",
		EntityType: "bom_item",
		NewValue: map[string]interface{}{
			"id":          "i-new",
			"bom_id":      "b1",
			"material_id": "m1",
			"quantity":    5,
		},
	}}
	seedCommittedSession(t, db, sessSvc, "sess-1", "b1", "u1", edits)
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "b1", "update", "u1", 1)

	result, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if result.Applied != 1 {
		t.Errorf("expected applied=1, got %d", result.Applied)
	}

	// 验证主库确实有这条记录
	var count int64
	db.Raw(`SELECT COUNT(*) FROM bom_items WHERE id = 'i-new'`).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 row inserted into main bom_items, got %d", count)
	}

	// 验证 session 状态变为 committed
	var sess model.BOMGuardSandboxSession
	db.First(&sess, "id = ?", "sess-1")
	if sess.Status != model.BOMGuardSessionCommitted {
		t.Errorf("expected session status=committed, got %s", sess.Status)
	}
}

func TestCommitService_AppliesUpdateEditsToMainDB(t *testing.T) {
	svc, db, sessSvc, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	db.Exec(`INSERT INTO boms VALUES ('b1', 'OldName', 'p1', 'project')`)

	edits := []model.BOMGuardEditOp{{
		Op:         "update",
		EntityType: "bom",
		EntityID:   "b1",
		NewValue: map[string]interface{}{
			"name": "NewName",
		},
	}}
	seedCommittedSession(t, db, sessSvc, "sess-1", "b1", "u1", edits)
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "b1", "update", "u1", 1)

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}

	var name string
	db.Raw(`SELECT name FROM boms WHERE id = 'b1'`).Scan(&name)
	if name != "NewName" {
		t.Errorf("expected name=NewName, got %s", name)
	}
}

func TestCommitService_AppliesDeleteEditsToMainDB(t *testing.T) {
	svc, db, sessSvc, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	db.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

	edits := []model.BOMGuardEditOp{{
		Op:         "delete",
		EntityType: "bom",
		EntityID:   "b1",
	}}
	seedCommittedSession(t, db, sessSvc, "sess-1", "b1", "u1", edits)
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "b1", "delete", "u1", 3)

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}

	var count int64
	db.Raw(`SELECT COUNT(*) FROM boms WHERE id = 'b1'`).Count(&count)
	if count != 0 {
		t.Errorf("expected row deleted, count=%d", count)
	}
}

func TestCommitService_RejectsUnknownEntityType(t *testing.T) {
	svc, db, sessSvc, _, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	edits := []model.BOMGuardEditOp{{
		Op:         "create",
		EntityType: "weird_type",
		NewValue:   map[string]interface{}{"x": 1},
	}}
	seedCommittedSession(t, db, sessSvc, "sess-1", "b1", "u1", edits)
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "b1", "update", "u1", 1)

	_, err := svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err == nil {
		t.Errorf("expected error for unknown entity type")
	}

	// 应当 transition 到 failed
	var sess model.BOMGuardSandboxSession
	db.First(&sess, "id = ?", "sess-1")
	if sess.Status != model.BOMGuardSessionFailed {
		t.Errorf("expected session status=failed, got %s", sess.Status)
	}
}

// =============================================================================
// Snapshot 标记 consumed
// =============================================================================

func TestCommitService_MarksSnapshotsConsumed(t *testing.T) {
	svc, db, sessSvc, backupSvc, approvalSvc := makeCommitSvcDB(t)
	ctx := context.Background()

	db.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

	// 先创建快照
	backupResult, err := backupSvc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "sess-1", BOMID: "b1", BOMScope: "project", ActorID: "u1",
	})
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}

	edits := []model.BOMGuardEditOp{{
		Op:         "update",
		EntityType: "bom",
		EntityID:   "b1",
		NewValue:   map[string]interface{}{"name": "NewName"},
	}}
	seedCommittedSession(t, db, sessSvc, "sess-1", "b1", "u1", edits)
	seedApprovedRequest(t, db, approvalSvc, "req-1", "sess-1", "b1", "update", "u1", 1)

	_, err = svc.Commit(ctx, CommitInput{
		SessionID: "sess-1", RequestID: "req-1", CommitterID: "u1",
	})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// 验证所有快照 consumed_at 不为空
	for table, snapID := range backupResult.SnapshotIDs {
		var snap model.BOMGuardPreSnapshot
		if err := db.First(&snap, "id = ?", snapID).Error; err != nil {
			t.Errorf("snapshot %s/%s not found: %v", table, snapID, err)
			continue
		}
		if snap.ConsumedAt == nil {
			t.Errorf("snapshot %s consumed_at should be set", table)
		}
	}
}

// =============================================================================
// 辅助函数测试
// =============================================================================

func TestJoinCSV(t *testing.T) {
	if got := joinCSV([]string{"a", "b", "c"}); got != "a,b,c" {
		t.Errorf("expected 'a,b,c', got %s", got)
	}
	if got := joinCSV([]string{}); got != "" {
		t.Errorf("expected empty, got %s", got)
	}
	if got := joinCSV([]string{"only"}); got != "only" {
		t.Errorf("expected 'only', got %s", got)
	}
}

func TestInsertJSONTx_EmptyValue(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	err := insertJSONTx(db, "boms", nil)
	if err == nil {
		t.Errorf("expected error for nil value")
	}
}

func TestUpdateJSONTx_NoUpdatableFields(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	err := updateJSONTx(db, "boms", "b1", map[string]interface{}{"id": "ignored"})
	if err == nil {
		t.Errorf("expected error when only id is provided")
	}
}

func TestUpdateJSONTx_EmptyID(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	err := updateJSONTx(db, "boms", "", map[string]interface{}{"name": "x"})
	if err == nil {
		t.Errorf("expected error for empty id")
	}
}
