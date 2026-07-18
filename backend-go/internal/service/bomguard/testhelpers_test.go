package bomguard

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// testDB 创建带 BOM Guard 6 张表的内存 SQLite。
// 返回 db 与 cleanup 函数。
func testDB(t *testing.T) (*gorm.DB, func()) {
	t.Helper()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "bomguard_test.db")
	dsn := dbPath + "?_pragma=foreign_keys(1)"

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	if err := db.AutoMigrate(
		&model.BOMGuardSandboxSession{},
		&model.BOMGuardPreSnapshot{},
		&model.BOMGuardOperationLog{},
		&model.BOMGuardApprovalRequest{},
		&model.BOMGuardApprovalStep{},
		&model.BOMGuardRiskRule{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 同时预建 BOM 业务表(供 backup/staging/commit/rollback 服务的 dump/restore 使用)
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS boms (id TEXT PRIMARY KEY, name TEXT, project_id TEXT, bom_scope TEXT);
		CREATE TABLE IF NOT EXISTS materials (id TEXT PRIMARY KEY, name TEXT);
		CREATE TABLE IF NOT EXISTS bom_items (
			id TEXT PRIMARY KEY, bom_id TEXT, material_id TEXT, quantity REAL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS bom_subsystems (
			id TEXT PRIMARY KEY, bom_id TEXT, name TEXT
		);
		CREATE TABLE IF NOT EXISTS bom_item_substitutes (
			id TEXT PRIMARY KEY, bom_item_id TEXT, substitute_material_id TEXT
		);
		CREATE TABLE IF NOT EXISTS bom_inheritances (
			id TEXT PRIMARY KEY, parent_bom_id TEXT, child_bom_id TEXT
		);
		CREATE TABLE IF NOT EXISTS bom_assemblies (
			id TEXT PRIMARY KEY, assembly_bom_id TEXT, component_bom_id TEXT
		);
	`).Error; err != nil {
		t.Fatalf("create bom tables: %v", err)
	}

	// 兼容 sql.DB.Close
	cleanup := func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
		_ = os.RemoveAll(tmpDir)
	}
	return db, cleanup
}

// testConfig 构造测试用 Config
func testConfig() Config {
	return Config{
		SandboxDSN:           "",
		SandboxRefreshSec:    0,
		PreSnapshotTTLDays:   30,
		SandboxSessionTTLHrs: 24,
		ApprovalTTLHrs:       24,
		SessionMaxImpactRows: 1000,
		BcryptCost:           4, // 测试用低 cost
		ApprovalMaxAttempts:  3,
	}
}

// openRawDB 打开裸 sql.DB,用于测试驱动
func openRawDB(t *testing.T) *sql.DB {
	t.Helper()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "raw_test.db")
	dsn := dbPath + "?_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open raw: %v", err)
	}
	return db
}
