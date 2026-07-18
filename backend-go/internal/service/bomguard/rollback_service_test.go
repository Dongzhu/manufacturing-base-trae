package bomguard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// makeRollbackSvcDB 构造 rollback service 测试环境
func makeRollbackSvcDB(t *testing.T) (svc *RollbackService, db *gorm.DB, sessSvc *SessionService, backupSvc *BackupService, audit *AuditLogService) {
	t.Helper()
	db, cleanup := testDB(t)
	t.Cleanup(cleanup)

	audit = NewAuditLogService(db)
	sessSvc = NewSessionService(db, audit, testConfig())
	backupSvc = NewBackupService(db, audit, testConfig())
	svc = NewRollbackService(db, sessSvc, backupSvc, audit)
	return svc, db, sessSvc, backupSvc, audit
}

// seedSnapshotWithRows 直接向 bom_guard_pre_snapshots 插入一条带 rows 的 snapshot
func seedSnapshotWithRows(t *testing.T, db *gorm.DB, sessionID, bomID, scope, table string, rows []map[string]interface{}) string {
	t.Helper()
	payload, _ := json.Marshal(rows)
	hash := sha256.Sum256(payload)
	snapID := "snap-" + sessionID + "-" + table
	snap := &model.BOMGuardPreSnapshot{
		ID:          snapID,
		SessionID:   sessionID,
		BOMID:       bomID,
		BOMScope:    scope,
		Table:       table,
		RowCount:    len(rows),
		PayloadJSON: string(payload),
		PayloadHash: hex.EncodeToString(hash[:]),
		CreatedBy:   "u1",
	}
	if err := db.Create(snap).Error; err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	return snapID
}

// seedSession 创建一个 session 并返回
func seedSession(t *testing.T, db *gorm.DB, sessSvc *SessionService, sessID, bomID, scope string) *model.BOMGuardSandboxSession {
	t.Helper()
	_ = sessSvc
	sess := &model.BOMGuardSandboxSession{
		ID: sessID, UserID: "u1", BOMID: bomID, BOMScope: scope,
		Status: model.BOMGuardSessionCommitted, EditsJSON: "[]",
	}
	if err := db.Create(sess).Error; err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return sess
}

// =============================================================================
// RollbackBySession 测试
// =============================================================================

func TestRollbackService_RollbackBySession_NoSnapshots(t *testing.T) {
	svc, db, sessSvc, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	seedSession(t, db, sessSvc, "sess-1", "b1", "project")

	_, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for session with no snapshots")
	}
}

func TestRollbackService_RollbackBySession_HashMismatch(t *testing.T) {
	svc, db, sessSvc, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	seedSession(t, db, sessSvc, "sess-1", "b1", "project")
	// 插入 hash 错误的 snapshot
	db.Create(&model.BOMGuardPreSnapshot{
		ID:          "snap-bad",
		SessionID:   "sess-1",
		BOMID:       "b1",
		BOMScope:    "project",
		Table:       "boms",
		RowCount:    1,
		PayloadJSON: `[{"id":"b1","name":"X"}]`,
		PayloadHash: "0000000000000000000000000000000000000000000000000000000000000000", // 错的 hash
		CreatedBy:   "u1",
	})

	_, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for hash mismatch")
	}
}

func TestRollbackService_RollbackBySession_RestoresBoms(t *testing.T) {
	svc, db, sessSvc, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	// 准备主库:当前 boms 表有一行(被改过的)
	db.Exec(`INSERT INTO boms VALUES ('b1', 'ModifiedName', 'p1', 'project')`)

	// 创建 session
	seedSession(t, db, sessSvc, "sess-1", "b1", "project")

	// 创建 snapshot,内容是原始的 boms 行
	rows := []map[string]interface{}{
		{"id": "b1", "name": "OriginalName", "project_id": "p1", "bom_scope": "project"},
	}
	seedSnapshotWithRows(t, db, "sess-1", "b1", "project", "boms", rows)

	result, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1", Reason: "test rollback",
	})
	if err != nil {
		t.Fatalf("RollbackBySession: %v", err)
	}
	if len(result.SnapshotIDs) != 1 {
		t.Errorf("expected 1 snapshot restored, got %d", len(result.SnapshotIDs))
	}

	// 验证主库已恢复
	var name string
	db.Raw(`SELECT name FROM boms WHERE id = 'b1'`).Scan(&name)
	if name != "OriginalName" {
		t.Errorf("expected name=OriginalName after rollback, got %s", name)
	}

	// 验证 session 状态变为 rolled_back
	var sess model.BOMGuardSandboxSession
	db.First(&sess, "id = ?", "sess-1")
	if sess.Status != model.BOMGuardSessionRolledBack {
		t.Errorf("expected session status=rolled_back, got %s", sess.Status)
	}
}

func TestRollbackService_RollbackBySession_RestoresBOMItems(t *testing.T) {
	svc, db, sessSvc, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	db.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm1', 999)`) // 当前的错误 qty
	seedSession(t, db, sessSvc, "sess-1", "b1", "project")

	// 原始数据
	rows := []map[string]interface{}{
		{"id": "i1", "bom_id": "b1", "material_id": "m1", "quantity": 5.0},
	}
	seedSnapshotWithRows(t, db, "sess-1", "b1", "project", "bom_items", rows)

	_, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("RollbackBySession: %v", err)
	}

	var qty float64
	db.Raw(`SELECT quantity FROM bom_items WHERE id = 'i1'`).Scan(&qty)
	if qty != 5.0 {
		t.Errorf("expected qty=5, got %f", qty)
	}
}

func TestRollbackService_RollbackBySession_SessionNotFound(t *testing.T) {
	svc, _, _, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	_, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "nonexistent", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for nonexistent session")
	}
}

func TestRollbackService_RollbackBySession_MultipleSnapshots(t *testing.T) {
	svc, db, sessSvc, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	seedSession(t, db, sessSvc, "sess-1", "b1", "project")

	// 创建多张表的 snapshot
	rows1 := []map[string]interface{}{{"id": "b1", "name": "B", "project_id": "p1", "bom_scope": "project"}}
	rows2 := []map[string]interface{}{{"id": "s1", "bom_id": "b1", "name": "Sub"}}
	seedSnapshotWithRows(t, db, "sess-1", "b1", "project", "boms", rows1)
	seedSnapshotWithRows(t, db, "sess-1", "b1", "project", "bom_subsystems", rows2)

	result, err := svc.RollbackBySession(ctx, RollbackBySessionInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("RollbackBySession: %v", err)
	}
	if len(result.SnapshotIDs) != 2 {
		t.Errorf("expected 2 snapshots restored, got %d", len(result.SnapshotIDs))
	}
}

// =============================================================================
// RollbackToSnapshot 测试
// =============================================================================

func TestRollbackService_RollbackToSnapshot_NotFound(t *testing.T) {
	svc, _, _, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	_, err := svc.RollbackToSnapshot(ctx, RollbackToSnapshotInput{
		SnapshotID: "nonexistent", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for nonexistent snapshot")
	}
}

func TestRollbackService_RollbackToSnapshot_HashMismatch(t *testing.T) {
	svc, db, _, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	db.Create(&model.BOMGuardPreSnapshot{
		ID:          "snap-bad",
		SessionID:   "sess-1",
		BOMID:       "b1",
		BOMScope:    "project",
		Table:       "boms",
		RowCount:    1,
		PayloadJSON: `[{"id":"b1"}]`,
		PayloadHash: "0000000000000000000000000000000000000000000000000000000000000000",
		CreatedBy:   "u1",
	})

	_, err := svc.RollbackToSnapshot(ctx, RollbackToSnapshotInput{
		SnapshotID: "snap-bad", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for hash mismatch")
	}
}

func TestRollbackService_RollbackToSnapshot_RestoresBoms(t *testing.T) {
	svc, db, _, _, _ := makeRollbackSvcDB(t)
	ctx := context.Background()

	db.Exec(`INSERT INTO boms VALUES ('b1', 'ModifiedName', 'p1', 'project')`)

	rows := []map[string]interface{}{
		{"id": "b1", "name": "OriginalName", "project_id": "p1", "bom_scope": "project"},
	}
	snapID := seedSnapshotWithRows(t, db, "sess-1", "b1", "project", "boms", rows)

	result, err := svc.RollbackToSnapshot(ctx, RollbackToSnapshotInput{
		SnapshotID: snapID, ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("RollbackToSnapshot: %v", err)
	}
	if len(result.SnapshotIDs) != 1 {
		t.Errorf("expected 1 snapshot, got %d", len(result.SnapshotIDs))
	}

	var name string
	db.Raw(`SELECT name FROM boms WHERE id = 'b1'`).Scan(&name)
	if name != "OriginalName" {
		t.Errorf("expected name=OriginalName, got %s", name)
	}

	// 验证 snapshot 标记为 consumed
	var snap model.BOMGuardPreSnapshot
	db.First(&snap, "id = ?", snapID)
	if snap.ConsumedAt == nil {
		t.Errorf("expected snapshot consumed_at to be set")
	}
}

// =============================================================================
// restoreTableTx 表驱动测试
// =============================================================================

func TestRollbackService_RestoreTableTx_AllTables(t *testing.T) {
	// 验证 restoreTableTx 对 3 张代表性表都能正确处理(其余 3 张表逻辑类似)
	cases := []struct {
		table     string
		bomID     string
		row       map[string]interface{}
		verifySQL string
		verifyArg []interface{}
	}{
		{
			table:     "boms",
			bomID:     "b1",
			row:       map[string]interface{}{"id": "b1", "name": "TestBOM", "project_id": "p1", "bom_scope": "project"},
			verifySQL: `SELECT COUNT(*) FROM boms WHERE id = ? AND name = ?`,
			verifyArg: []interface{}{"b1", "TestBOM"},
		},
		{
			table:     "bom_items",
			bomID:     "b1",
			row:       map[string]interface{}{"id": "i1", "bom_id": "b1", "material_id": "m1", "quantity": 7.0},
			verifySQL: `SELECT COUNT(*) FROM bom_items WHERE id = ? AND quantity = ?`,
			verifyArg: []interface{}{"i1", 7.0},
		},
		{
			table:     "bom_subsystems",
			bomID:     "b1",
			row:       map[string]interface{}{"id": "s1", "bom_id": "b1", "name": "Sub1"},
			verifySQL: `SELECT COUNT(*) FROM bom_subsystems WHERE id = ? AND name = ?`,
			verifyArg: []interface{}{"s1", "Sub1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.table, func(t *testing.T) {
			db, cleanup := testDB(t)
			defer cleanup()

			svc := &RollbackService{mainDB: db}
			err := svc.restoreTableTx(context.Background(), db, tc.table, tc.bomID, []map[string]interface{}{tc.row})
			if err != nil {
				t.Fatalf("restoreTableTx(%s): %v", tc.table, err)
			}
			var count int64
			db.Raw(tc.verifySQL, tc.verifyArg...).Count(&count)
			if count == 0 {
				t.Errorf("expected row to be inserted into %s", tc.table)
			}
		})
	}
}

func TestRollbackService_RestoreTableTx_UnsupportedTable(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	svc := &RollbackService{mainDB: db}
	err := svc.restoreTableTx(context.Background(), db, "weird_table", "b1", []map[string]interface{}{{"x": 1}})
	if err == nil {
		t.Errorf("expected error for unsupported table")
	}
}

func TestRollbackService_RestoreTableTx_EmptyRows(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	db.Exec(`INSERT INTO boms VALUES ('b1', 'Keep', 'p1', 'project')`)

	svc := &RollbackService{mainDB: db}
	// 空 rows:应当只 DELETE,没有 INSERT
	err := svc.restoreTableTx(context.Background(), db, "boms", "b1", []map[string]interface{}{})
	if err != nil {
		t.Fatalf("restoreTableTx: %v", err)
	}
	var count int64
	db.Raw(`SELECT COUNT(*) FROM boms WHERE id = 'b1'`).Count(&count)
	if count != 0 {
		t.Errorf("expected b1 to be deleted (empty rows), got count=%d", count)
	}
}

func TestRollbackService_RestoreTableTx_NilRows(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	svc := &RollbackService{mainDB: db}
	err := svc.restoreTableTx(context.Background(), db, "boms", "b1", nil)
	if err != nil {
		t.Fatalf("restoreTableTx: %v", err)
	}
}

// =============================================================================
// 辅助函数测试
// =============================================================================

func TestUnmarshalRows(t *testing.T) {
	rows, err := unmarshalRows(`[{"id":"x","name":"y"}]`)
	if err != nil {
		t.Fatalf("unmarshalRows: %v", err)
	}
	if len(rows) != 1 {
		t.Errorf("expected 1 row, got %d", len(rows))
	}
	if rows[0]["id"] != "x" {
		t.Errorf("expected id=x, got %v", rows[0]["id"])
	}
}

func TestUnmarshalRows_Empty(t *testing.T) {
	rows, err := unmarshalRows("")
	if err != nil {
		t.Errorf("expected no error for empty string, got %v", err)
	}
	if rows != nil {
		t.Errorf("expected nil rows for empty string")
	}
}

func TestUnmarshalRows_InvalidJSON(t *testing.T) {
	_, err := unmarshalRows("not json")
	if err == nil {
		t.Errorf("expected error for invalid JSON")
	}
}

func TestMapKeysUnion_SameKeys(t *testing.T) {
	rows := []map[string]interface{}{
		{"a": 1, "b": 2},
		{"a": 3, "b": 4},
	}
	keys := mapKeysUnion(rows)
	if len(keys) != 2 {
		t.Errorf("expected 2 unique keys, got %d", len(keys))
	}
}

func TestMapKeysUnion_DifferentKeys(t *testing.T) {
	rows := []map[string]interface{}{
		{"a": 1, "b": 2},
		{"a": 3, "c": 4},
		{"d": 5},
	}
	keys := mapKeysUnion(rows)
	if len(keys) != 4 {
		t.Errorf("expected 4 unique keys (a,b,c,d), got %d: %v", len(keys), keys)
	}
}

func TestMapKeysUnion_Empty(t *testing.T) {
	keys := mapKeysUnion(nil)
	if keys != nil {
		t.Errorf("expected nil for empty input")
	}
	keys = mapKeysUnion([]map[string]interface{}{})
	if keys != nil {
		t.Errorf("expected nil for empty slice")
	}
}
