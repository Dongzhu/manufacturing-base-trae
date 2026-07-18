package bomguard

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// =============================================================================
// 纯函数测试
// =============================================================================

func TestEntityToTable(t *testing.T) {
	cases := map[string]string{
		"bom":             "boms",
		"bom_item":        "bom_items",
		"bom_subsystem":   "bom_subsystems",
		"bom_substitute":  "bom_item_substitutes",
		"bom_inheritance": "bom_inheritances",
		"bom_assembly":    "bom_assemblies",
		"unknown":         "",
		"":                "",
	}
	for in, want := range cases {
		got := entityToTable(in)
		if got != want {
			t.Errorf("entityToTable(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildInsert(t *testing.T) {
	cols, vals := buildInsert("boms", map[string]interface{}{
		"id":       "b1",
		"name":     "X",
		"qty":      3,
		"is_nil":   nil,
	})
	if len(cols) != 4 || len(vals) != 4 {
		t.Errorf("expected 4 cols/vals, got %d/%d", len(cols), len(vals))
	}
	// map 迭代无序,改用 set 检查
	gotCols := map[string]string{}
	for i := range cols {
		// 反引号去掉便于比较
		key := cols[i]
		if len(key) >= 2 && key[0] == '`' && key[len(key)-1] == '`' {
			key = key[1 : len(key)-1]
		}
		gotCols[key] = vals[i]
	}
	expected := map[string]string{
		"id":     "'b1'",
		"name":   "'X'",
		"qty":    "'3'",
		"is_nil": "'<nil>'",
	}
	for k, v := range expected {
		if gotCols[k] != v {
			t.Errorf("col %s: expected %s, got %s", k, v, gotCols[k])
		}
	}
}

func TestBuildInsert_Empty(t *testing.T) {
	cols, vals := buildInsert("boms", map[string]interface{}{})
	if len(cols) != 0 || len(vals) != 0 {
		t.Errorf("expected 0 cols/vals for empty input")
	}
}

// =============================================================================
// SQLite-backed 测试(checkForeignKeys / checkQuantityNonNegative / checkNoOrphanItems)
// =============================================================================

// setupStagingDB 创建两个独立的 SQLite db(main + sand),并预建 boms/materials/bom_items 表
func setupStagingDB(t *testing.T) (mainDB, sandDB *gorm.DB, audit *AuditLogService, svc *StagingService) {
	t.Helper()
	mainDBRaw, mainCleanup := testDB(t)
	sandDBRaw, sandCleanup := testDB(t)
	t.Cleanup(mainCleanup)
	t.Cleanup(sandCleanup)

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
	if err := mainDBRaw.Exec(schema).Error; err != nil {
		t.Fatalf("main migrate: %v", err)
	}
	if err := sandDBRaw.Exec(schema).Error; err != nil {
		t.Fatalf("sand migrate: %v", err)
	}

	audit = NewAuditLogService(mainDBRaw)
	svc = NewStagingServiceWithDB(mainDBRaw, sandDBRaw, audit)
	return mainDBRaw, sandDBRaw, audit, svc
}

func TestStagingService_CheckQuantityNonNegative_AllValid(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm1', 5)`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i2', 'b1', 'm2', 10)`)

	results := svc.checkQuantityNonNegative(ctx, sandDB, "b1")
	if len(results) != 1 {
		t.Fatalf("expected 1 check result, got %d", len(results))
	}
	if !results[0].Passed {
		t.Errorf("expected passed=true with positive quantities, msg=%s", results[0].Message)
	}
}

func TestStagingService_CheckQuantityNonNegative_DetectsNegative(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm1', -5)`)

	results := svc.checkQuantityNonNegative(ctx, sandDB, "b1")
	if len(results) != 1 {
		t.Fatalf("expected 1 check result, got %d", len(results))
	}
	if results[0].Passed {
		t.Errorf("expected passed=false with negative quantity")
	}
	if results[0].Message == "" {
		t.Errorf("expected non-empty message describing the violation")
	}
}

func TestStagingService_CheckForeignKeys_AllValid(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO materials VALUES ('m1', 'Mat1')`)
	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm1', 5)`)

	results := svc.checkForeignKeys(ctx, sandDB, "b1")
	if len(results) != 2 {
		t.Fatalf("expected 2 FK check results, got %d", len(results))
	}
	for _, r := range results {
		if !r.Passed {
			t.Errorf("FK check %s should pass, msg=%s", r.Name, r.Message)
		}
	}
}

func TestStagingService_CheckForeignKeys_DetectsOrphan(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm999', 5)`)

	results := svc.checkForeignKeys(ctx, sandDB, "b1")
	anyFail := false
	for _, r := range results {
		if !r.Passed {
			anyFail = true
			break
		}
	}
	if !anyFail {
		t.Errorf("expected at least one FK check to fail (orphan material)")
	}
}

func TestStagingService_CheckNoOrphanItems_NoCircle(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO materials VALUES ('m1', 'Mat1')`)
	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'm1', 5)`)

	results := svc.checkNoOrphanItems(ctx, sandDB, "b1")
	if len(results) != 1 {
		t.Fatalf("expected 1 check result, got %d", len(results))
	}
	if !results[0].Passed {
		t.Errorf("expected passed=true with no circular ref, msg=%s", results[0].Message)
	}
}

func TestStagingService_CheckNoOrphanItems_DetectsCircle(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO boms VALUES ('b2', 'BOM2', 'p1', 'project')`)
	sandDB.Exec(`INSERT INTO bom_items VALUES ('i1', 'b1', 'b2', 1)`)

	results := svc.checkNoOrphanItems(ctx, sandDB, "b1")
	if results[0].Passed {
		t.Errorf("expected passed=false with circular ref")
	}
}

// =============================================================================
// applyEditToSandbox 测试
// =============================================================================

func TestStagingService_ApplyEditToSandbox_Create(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	edit := model.BOMGuardEditOp{
		Op:         "create",
		EntityType: "bom",
		NewValue: map[string]interface{}{
			"id":         "b-new",
			"name":       "New BOM",
			"project_id": "p1",
		},
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err != nil {
		t.Fatalf("applyEditToSandbox create: %v", err)
	}

	var name string
	sandDB.Raw(`SELECT name FROM boms WHERE id = ?`, "b-new").Scan(&name)
	if name != "New BOM" {
		t.Errorf("expected name=New BOM, got %s", name)
	}
}

func TestStagingService_ApplyEditToSandbox_Update(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'OldName', 'p1', 'project')`)

	edit := model.BOMGuardEditOp{
		Op:         "update",
		EntityType: "bom",
		EntityID:   "b1",
		NewValue: map[string]interface{}{
			"name": "NewName",
		},
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err != nil {
		t.Fatalf("applyEditToSandbox update: %v", err)
	}

	var name string
	sandDB.Raw(`SELECT name FROM boms WHERE id = ?`, "b1").Scan(&name)
	if name != "NewName" {
		t.Errorf("expected name=NewName, got %s", name)
	}
}

func TestStagingService_ApplyEditToSandbox_Delete(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sandDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

	edit := model.BOMGuardEditOp{
		Op:         "delete",
		EntityType: "bom",
		EntityID:   "b1",
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err != nil {
		t.Fatalf("applyEditToSandbox delete: %v", err)
	}

	var count int64
	sandDB.Raw(`SELECT COUNT(*) FROM boms WHERE id = ?`, "b1").Count(&count)
	if count != 0 {
		t.Errorf("expected row to be deleted, count=%d", count)
	}
}

func TestStagingService_ApplyEditToSandbox_UnknownEntity(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	edit := model.BOMGuardEditOp{
		Op:         "create",
		EntityType: "weird_type",
		NewValue:   map[string]interface{}{"x": 1},
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err == nil {
		t.Errorf("expected error for unknown entity type")
	}
}

func TestStagingService_ApplyEditToSandbox_UnknownOp(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	edit := model.BOMGuardEditOp{
		Op:         "weird_op",
		EntityType: "bom",
		EntityID:   "b1",
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err == nil {
		t.Errorf("expected error for unknown op")
	}
}

func TestStagingService_ApplyEditToSandbox_UpdateEmptyValue(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	edit := model.BOMGuardEditOp{
		Op:         "update",
		EntityType: "bom",
		EntityID:   "b1",
		NewValue:   map[string]interface{}{},
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err == nil {
		t.Errorf("expected error for empty NewValue on update")
	}
}

func TestStagingService_ApplyEditToSandbox_CreateEmptyValue(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	ctx := context.Background()

	edit := model.BOMGuardEditOp{
		Op:         "create",
		EntityType: "bom",
		NewValue:   nil,
	}
	if err := svc.applyEditToSandbox(ctx, sandDB, edit); err == nil {
		t.Errorf("expected error for nil NewValue on create")
	}
}

// =============================================================================
// ApplyToSandbox 端到端测试
// =============================================================================

func TestStagingService_ApplyToSandbox_EmptyEdits(t *testing.T) {
	mainDB, _, _, svc := setupStagingDB(t)
	ctx := context.Background()

	sess := &model.BOMGuardSandboxSession{
		ID:        "sess-1",
		UserID:    "u1",
		BOMID:     "b1",
		BOMScope:  "project",
		Status:    model.BOMGuardSessionEditing,
		EditsJSON: "[]",
	}
	mainDB.Create(sess)

	report, err := svc.ApplyToSandbox(ctx, ApplyToSandboxInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("ApplyToSandbox: %v", err)
	}
	if report.Applied != 0 {
		t.Errorf("expected 0 applied edits, got %d", report.Applied)
	}
	if !report.Passed {
		t.Errorf("expected report passed=true for empty edits, got false; checks=%d", len(report.Checks))
	}
}

func TestStagingService_ApplyToSandbox_SessionNotFound(t *testing.T) {
	_, _, _, svc := setupStagingDB(t)
	ctx := context.Background()

	_, err := svc.ApplyToSandbox(ctx, ApplyToSandboxInput{
		SessionID: "nonexistent", ActorID: "u1", IP: "127.0.0.1",
	})
	if err == nil {
		t.Errorf("expected error for nonexistent session")
	}
}

func TestStagingService_ApplyToSandbox_WithValidEdit(t *testing.T) {
	mainDB, _, _, svc := setupStagingDB(t)
	ctx := context.Background()

	mainDB.Exec(`INSERT INTO materials VALUES ('m1', 'Mat1')`)
	mainDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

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
	editsJSON, _ := json.Marshal(edits)
	sess := &model.BOMGuardSandboxSession{
		ID:        "sess-1",
		UserID:    "u1",
		BOMID:     "b1",
		BOMScope:  "project",
		Status:    model.BOMGuardSessionEditing,
		EditsJSON: string(editsJSON),
	}
	mainDB.Create(sess)

	report, err := svc.ApplyToSandbox(ctx, ApplyToSandboxInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("ApplyToSandbox: %v", err)
	}
	if report.Applied != 1 {
		t.Errorf("expected 1 applied, got %d", report.Applied)
	}
	if len(report.Checks) < 3 {
		t.Errorf("expected at least 3 checks (FK×2 + qty + orphan), got %d", len(report.Checks))
	}
}

func TestStagingService_ApplyToSandbox_FailingEdit(t *testing.T) {
	mainDB, _, _, svc := setupStagingDB(t)
	ctx := context.Background()

	mainDB.Exec(`INSERT INTO boms VALUES ('b1', 'BOM1', 'p1', 'project')`)

	edits := []model.BOMGuardEditOp{{
		Op:         "create",
		EntityType: "bom_item",
		NewValue: map[string]interface{}{
			"id":          "i-new",
			"bom_id":      "b1",
			"material_id": "m-not-exist",
			"quantity":    5,
		},
	}}
	editsJSON, _ := json.Marshal(edits)
	sess := &model.BOMGuardSandboxSession{
		ID:        "sess-1",
		UserID:    "u1",
		BOMID:     "b1",
		BOMScope:  "project",
		Status:    model.BOMGuardSessionEditing,
		EditsJSON: string(editsJSON),
	}
	mainDB.Create(sess)

	report, err := svc.ApplyToSandbox(ctx, ApplyToSandboxInput{
		SessionID: "sess-1", ActorID: "u1", IP: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("ApplyToSandbox: %v", err)
	}
	if report.Passed {
		t.Errorf("expected report passed=false due to FK violation")
	}
	foundFKFail := false
	for _, c := range report.Checks {
		if c.Name == "fk_bom_items_material" && !c.Passed {
			foundFKFail = true
		}
	}
	if !foundFKFail {
		t.Errorf("expected fk_bom_items_material check to fail")
	}
}

// =============================================================================
// 辅助测试
// =============================================================================

func TestSandDBFor_PreferTestDB(t *testing.T) {
	_, sandDB, _, svc := setupStagingDB(t)
	got := svc.sandDBFor()
	if got == nil {
		t.Fatalf("sandDBFor returned nil")
	}
	if got != sandDB {
		t.Errorf("expected sandDB to be returned, got different pointer")
	}
}
