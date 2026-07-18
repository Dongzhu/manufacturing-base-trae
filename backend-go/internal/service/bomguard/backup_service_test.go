package bomguard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestBackupService_CreateBackup(t *testing.T) {
	// 用空数据测试结构(没有 boms 表也能跑通 — 0 rows,仍然写入 snapshot 记录)
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewBackupService(db, audit, testConfig())
	ctx := context.Background()

	result, err := svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "sess-1", BOMID: "bom-1", BOMScope: "project", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if result == nil {
		t.Fatalf("nil result")
	}
	// 应该为 6 张表各创建一个 snapshot 记录
	if len(result.SnapshotIDs) != 6 {
		t.Errorf("expected 6 snapshot IDs, got %d", len(result.SnapshotIDs))
	}
	if len(result.TableRowCount) != 6 {
		t.Errorf("expected 6 table row counts, got %d", len(result.TableRowCount))
	}
	// 验证 hashes 一致
	for table, h := range result.PayloadHashes {
		if len(h) != 64 {
			t.Errorf("hash for %s should be 64 hex chars, got %d", table, len(h))
		}
	}
}

func TestBackupService_HashRoundTrip(t *testing.T) {
	// 验证 hash 计算的一致性
	payload := []byte(`[{"id":"x","value":1}]`)
	hash1 := sha256Hex(payload)
	hash2 := sha256Hex(payload)
	if hash1 != hash2 {
		t.Errorf("hash should be deterministic")
	}
	expected := sha256.Sum256(payload)
	if hash1 != hex.EncodeToString(expected[:]) {
		t.Errorf("hash mismatch")
	}
}

func TestBackupService_VerifySnapshotHash(t *testing.T) {
	// 构造一个假 snapshot 验证 VerifySnapshotHash
	payload := `[{"id":"x"}]`
	h := sha256.Sum256([]byte(payload))
	snap := &model.BOMGuardPreSnapshot{
		PayloadJSON: payload,
		PayloadHash: hex.EncodeToString(h[:]),
	}
	if !VerifySnapshotHash(snap) {
		t.Errorf("expected hash to match")
	}
	// 篡改 payload
	snap.PayloadJSON = `[{"id":"y"}]`
	if VerifySnapshotHash(snap) {
		t.Errorf("expected hash to mismatch")
	}
}

func TestBackupService_ListByBOM(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewBackupService(db, audit, testConfig())
	ctx := context.Background()

	_, _ = svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "s1", BOMID: "bom-A", BOMScope: "project", ActorID: "u1",
	})
	_, _ = svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "s2", BOMID: "bom-A", BOMScope: "project", ActorID: "u1",
	})
	_, _ = svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "s3", BOMID: "bom-B", BOMScope: "project", ActorID: "u1",
	})

	snaps, err := svc.ListByBOM(ctx, "bom-A", 100)
	if err != nil {
		t.Fatalf("ListByBOM: %v", err)
	}
	if len(snaps) != 12 { // 2 backups × 6 tables
		t.Errorf("expected 12 snapshots for bom-A, got %d", len(snaps))
	}
}

func TestBackupService_MarkConsumed(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewBackupService(db, audit, testConfig())
	ctx := context.Background()

	result, _ := svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "s1", BOMID: "b1", BOMScope: "project", ActorID: "u1",
	})

	ids := make([]string, 0)
	for _, id := range result.SnapshotIDs {
		ids = append(ids, id)
	}
	if err := svc.MarkConsumed(ctx, ids); err != nil {
		t.Fatalf("MarkConsumed: %v", err)
	}

	snaps, _ := svc.ListByBOM(ctx, "b1", 100)
	for _, s := range snaps {
		if s.ConsumedAt == nil {
			t.Errorf("expected ConsumedAt to be set")
		}
	}
}

func TestBackupService_CleanupExpired(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	audit := NewAuditLogService(db)
	svc := NewBackupService(db, audit, testConfig())
	ctx := context.Background()

	_, _ = svc.CreateBackup(ctx, CreateBackupInput{
		SessionID: "s1", BOMID: "b1", BOMScope: "project", ActorID: "u1",
	})

	// 手动把所有 snapshot expire_at 改成过去
	db.Exec("UPDATE bom_guard_pre_snapshots SET expire_at = ?", "2020-01-01 00:00:00")

	n, err := svc.CleanupExpired(ctx)
	if err != nil {
		t.Fatalf("CleanupExpired: %v", err)
	}
	if n < 1 {
		t.Errorf("expected at least 1 cleaned, got %d", n)
	}
}

// 辅助:把任意结构体 dump 为 JSON 字符串
func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
