package template

import (
	"context"
	"strings"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// =============================================================================
// Helpers
// =============================================================================

func newSampleSvc(t *testing.T) (*SampleService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewSampleService(db), db
}

func seedTemplateForSample(t *testing.T, db *gorm.DB) *model.CustomTemplate {
	t.Helper()
	svc := NewService(db)
	ct, err := svc.Create(context.Background(), UpsertInput{
		TemplateCode: uniqueCode("TPL"),
		TemplateName: "Sample Template",
		EntityType:   "production.order",
		TemplateType: "html",
		Content:      "<h1>{{.title}}</h1>",
		Status:       StatusActive,
	})
	if err != nil {
		t.Fatalf("seed template: %v", err)
	}
	return ct
}

func seedSampleRow(t *testing.T, svc *SampleService, templateID, code string) *model.ReportTemplateSample {
	t.Helper()
	s, err := svc.Create(context.Background(), SampleInput{
		TemplateID: templateID,
		SampleCode: code,
		SampleName: "Sample " + code,
	}, "tester")
	if err != nil {
		t.Fatalf("seed sample: %v", err)
	}
	return s
}

func seedDS(t *testing.T, svc *SampleService, code, sourceType string, config map[string]any) *model.ReportFieldDataSource {
	t.Helper()
	enabled := true
	ds, err := svc.CreateDataSource(context.Background(), DataSourceInput{
		SourceCode: code,
		SourceName: "DS " + code,
		SourceType: sourceType,
		Config:     config,
		Enabled:    &enabled,
	}, "tester")
	if err != nil {
		t.Fatalf("seed data source: %v", err)
	}
	return ds
}

// =============================================================================
// NewSampleService / Create
// =============================================================================

func TestNewSampleService(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewSampleService(db)
	if svc == nil || svc.db == nil {
		t.Fatal("NewSampleService returned nil or nil db")
	}
}

func TestSampleService_Create_Success(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)

	s, err := svc.Create(ctx, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "S-001",
		SampleName: "Test Sample",
	}, "alice")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if s.ID == "" {
		t.Error("ID should not be empty")
	}
	if s.Version != 1 || s.Revision != 1 {
		t.Errorf("Version=%d Revision=%d, want 1/1", s.Version, s.Revision)
	}
	if s.Status != "draft" {
		t.Errorf("Status = %q, want draft", s.Status)
	}
	if s.Source != "user" {
		t.Errorf("Source = %q, want user", s.Source)
	}
	revs, _ := svc.ListRevisions(ctx, s.ID)
	if len(revs) != 1 {
		t.Errorf("expected 1 revision, got %d", len(revs))
	}
}

func TestSampleService_Create_TemplateNotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.Create(ctx, SampleInput{
		TemplateID: "nonexistent",
		SampleCode: "S-err",
		SampleName: "Error",
	}, "alice")
	if err == nil || !strings.Contains(err.Error(), "关联模板不存在") {
		t.Errorf("error = %v, want '关联模板不存在'", err)
	}
}

func TestSampleService_Create_CodeExists(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	seedSampleRow(t, svc, ct.ID.String(), "DUP")
	_, err := svc.Create(ctx, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "DUP",
		SampleName: "Duplicate",
	}, "alice")
	if err == nil || !strings.Contains(err.Error(), "样例编号已存在") {
		t.Errorf("error = %v, want '样例编号已存在'", err)
	}
}

func TestSampleService_Create_WithFieldsAndBindings(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	ds := seedDS(t, svc, "DS-1", "constant", map[string]any{"values": map[string]any{"title": "hello"}})

	s, err := svc.Create(ctx, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "S-fb",
		SampleName: "Fields+Bindings",
		Fields: []SampleFieldInput{
			{FieldKey: "title", FieldLabel: "Title", FieldType: "string", SortOrder: 1},
		},
		Bindings: []SampleBindingInput{
			{FieldKey: "title", DataSourceID: ds.ID, SourcePath: "$.title"},
		},
	}, "alice")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	fields, _ := svc.ListFieldsBySample(ctx, s.ID)
	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(fields))
	}
	bindings, _ := svc.ListBindingsBySample(ctx, s.ID)
	if len(bindings) != 1 {
		t.Fatalf("expected 1 binding, got %d", len(bindings))
	}
}

// =============================================================================
// Get / GetByCode / List
// =============================================================================

func TestSampleService_Get_Success(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "GET-1")
	got, err := svc.Get(ctx, s.ID)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if got.SampleCode != "GET-1" {
		t.Errorf("SampleCode = %q", got.SampleCode)
	}
}

func TestSampleService_Get_NotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.Get(ctx, "nonexistent")
	if err == nil || !strings.Contains(err.Error(), "样例不存在") {
		t.Errorf("error = %v, want '样例不存在'", err)
	}
}

func TestSampleService_GetByCode(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	seedSampleRow(t, svc, ct.ID.String(), "CODE-1")
	got, err := svc.GetByCode(ctx, "CODE-1")
	if err != nil {
		t.Fatalf("GetByCode error: %v", err)
	}
	if got.SampleCode != "CODE-1" {
		t.Errorf("SampleCode = %q", got.SampleCode)
	}
}

func TestSampleService_GetByCode_NotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.GetByCode(ctx, "nonexistent")
	if err == nil || !strings.Contains(err.Error(), "样例不存在") {
		t.Errorf("error = %v, want '样例不存在'", err)
	}
}

func TestSampleService_List_Filters(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	seedSampleRow(t, svc, ct.ID.String(), "L-1")
	s2 := seedSampleRow(t, svc, ct.ID.String(), "L-2")
	svc.Publish(ctx, s2.ID, "tester")

	all, total, err := svc.List(ctx, SampleListFilter{})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if total != 2 || len(all) != 2 {
		t.Errorf("total=%d len=%d, want 2/2", total, len(all))
	}
	active, total, _ := svc.List(ctx, SampleListFilter{Status: "active"})
	if total != 1 || len(active) != 1 {
		t.Errorf("active total=%d, want 1", total)
	}
	found, _, _ := svc.List(ctx, SampleListFilter{Search: "L-1"})
	if len(found) != 1 {
		t.Errorf("search len = %d, want 1", len(found))
	}
}

func TestSampleService_List_Pagination(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	for i := 0; i < 5; i++ {
		seedSampleRow(t, svc, ct.ID.String(), "P-"+string(rune('A'+i)))
	}
	rows, total, err := svc.List(ctx, SampleListFilter{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if total != 5 || len(rows) != 2 {
		t.Errorf("total=%d len=%d, want 5/2", total, len(rows))
	}
	rows, _, _ = svc.List(ctx, SampleListFilter{Page: 3, PageSize: 2})
	if len(rows) != 1 {
		t.Errorf("page 3 len = %d, want 1", len(rows))
	}
}

// =============================================================================
// Update / MicroAdjust / Delete / Clone
// =============================================================================

func TestSampleService_Update_Success(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "U-1")
	updated, err := svc.Update(ctx, s.ID, SampleInput{
		TemplateID:  ct.ID.String(),
		SampleCode:  "U-1",
		SampleName:  "Updated Name",
		Description: "updated desc",
		Status:      "active",
	}, "bob")
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if updated.SampleName != "Updated Name" {
		t.Errorf("SampleName = %q", updated.SampleName)
	}
	if updated.Revision != 2 {
		t.Errorf("Revision = %d, want 2", updated.Revision)
	}
}

func TestSampleService_Update_NotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.Update(ctx, "nonexistent", SampleInput{SampleCode: "x", SampleName: "x"}, "bob")
	if err == nil {
		t.Error("expected error for nonexistent sample")
	}
}

func TestSampleService_Update_WithFields(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "UF-1")
	_, err := svc.Update(ctx, s.ID, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "UF-1",
		SampleName: "Updated",
		Fields:     []SampleFieldInput{{FieldKey: "new_field", FieldLabel: "New Field"}},
	}, "bob")
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	fields, _ := svc.ListFieldsBySample(ctx, s.ID)
	if len(fields) != 1 || fields[0].FieldKey != "new_field" {
		t.Errorf("fields = %v", fields)
	}
}

func TestSampleService_MicroAdjust(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "MA-1")
	newContent := "<h2>Adjusted</h2>"
	newCSS := "body { color: red; }"
	adjusted, err := svc.MicroAdjust(ctx, s.ID, MicroAdjustInput{
		ContentOverride: &newContent,
		CSSOverride:     &newCSS,
		StyleOverride:   map[string]any{"color": "red"},
		ChangeSummary:   "test adjust",
	}, "bob")
	if err != nil {
		t.Fatalf("MicroAdjust error: %v", err)
	}
	if adjusted.ContentOverride != newContent {
		t.Errorf("ContentOverride = %q", adjusted.ContentOverride)
	}
	if adjusted.Revision != 2 {
		t.Errorf("Revision = %d, want 2", adjusted.Revision)
	}
}

func TestSampleService_Delete_Success(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "DEL-1")
	if err := svc.Delete(ctx, s.ID, "tester"); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	_, err := svc.Get(ctx, s.ID)
	if err == nil {
		t.Error("sample should be soft-deleted")
	}
}

func TestSampleService_Clone(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "CLN-1")
	svc.AddField(ctx, s.ID, AddFieldInput{FieldKey: "f1", FieldLabel: "F1"}, "tester")
	clone, err := svc.Clone(ctx, s.ID, "CLN-2", "Clone Name", "bob")
	if err != nil {
		t.Fatalf("Clone error: %v", err)
	}
	if clone.Source != "clone" {
		t.Errorf("Source = %q, want clone", clone.Source)
	}
	fields, _ := svc.ListFieldsBySample(ctx, clone.ID)
	if len(fields) != 1 {
		t.Errorf("expected 1 cloned field, got %d", len(fields))
	}
}

// =============================================================================
// Publish / Archive
// =============================================================================

func TestSampleService_Publish(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "PUB-1")
	if err := svc.Publish(ctx, s.ID, "tester"); err != nil {
		t.Fatalf("Publish error: %v", err)
	}
	got, _ := svc.Get(ctx, s.ID)
	if got.Status != "active" {
		t.Errorf("Status = %q, want active", got.Status)
	}
	// Idempotent
	if err := svc.Publish(ctx, s.ID, "tester"); err != nil {
		t.Fatalf("Publish (idempotent) error: %v", err)
	}
}

func TestSampleService_Publish_WrongStatus(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "PUB-2")
	svc.Archive(ctx, s.ID, "tester")
	err := svc.Publish(ctx, s.ID, "tester")
	if err == nil || !strings.Contains(err.Error(), "仅 draft 状态可发布") {
		t.Errorf("error = %v, want '仅 draft 状态可发布'", err)
	}
}

func TestSampleService_Archive(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "ARC-1")
	if err := svc.Archive(ctx, s.ID, "tester"); err != nil {
		t.Fatalf("Archive error: %v", err)
	}
	got, _ := svc.Get(ctx, s.ID)
	if got.Status != "archived" {
		t.Errorf("Status = %q, want archived", got.Status)
	}
}

// =============================================================================
// Field operations
// =============================================================================

func TestSampleService_AddField(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "AF-1")
	f, err := svc.AddField(ctx, s.ID, AddFieldInput{
		FieldKey: "qty", FieldLabel: "Quantity", FieldType: "number", IsRequired: true,
	}, "tester")
	if err != nil {
		t.Fatalf("AddField error: %v", err)
	}
	if f.FieldType != "number" {
		t.Errorf("FieldType = %q", f.FieldType)
	}
}

func TestSampleService_AddField_Duplicate(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "AF-2")
	svc.AddField(ctx, s.ID, AddFieldInput{FieldKey: "dup", FieldLabel: "Dup"}, "tester")
	_, err := svc.AddField(ctx, s.ID, AddFieldInput{FieldKey: "dup", FieldLabel: "Dup"}, "tester")
	if err == nil || !strings.Contains(err.Error(), "字段已存在") {
		t.Errorf("error = %v, want '字段已存在'", err)
	}
}

func TestSampleService_UpdateField(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "UFD-1")
	f, _ := svc.AddField(ctx, s.ID, AddFieldInput{FieldKey: "k", FieldLabel: "Old"}, "tester")
	updated, err := svc.UpdateField(ctx, f.ID, AddFieldInput{
		FieldKey: "k", FieldLabel: "New Label", FieldType: "number",
	}, "tester")
	if err != nil {
		t.Fatalf("UpdateField error: %v", err)
	}
	if updated.FieldLabel != "New Label" {
		t.Errorf("FieldLabel = %q", updated.FieldLabel)
	}
}

func TestSampleService_UpdateField_NotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.UpdateField(ctx, "nonexistent", AddFieldInput{FieldKey: "k", FieldLabel: "L"}, "tester")
	if err == nil || !strings.Contains(err.Error(), "字段不存在") {
		t.Errorf("error = %v, want '字段不存在'", err)
	}
}

func TestSampleService_DeleteField(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "DF-1")
	f, _ := svc.AddField(ctx, s.ID, AddFieldInput{FieldKey: "k", FieldLabel: "K"}, "tester")
	if err := svc.DeleteField(ctx, f.ID); err != nil {
		t.Fatalf("DeleteField error: %v", err)
	}
	fields, _ := svc.ListFieldsBySample(ctx, s.ID)
	if len(fields) != 0 {
		t.Errorf("expected 0 fields after delete, got %d", len(fields))
	}
}

func TestSampleService_ListFieldsByTemplate(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	db.Create(&model.ReportTemplateField{
		ID:         "fld-tpl-1",
		TemplateID: ptrStr(ct.ID.String()),
		FieldKey:   "tpl_field",
		FieldLabel: "TPL Field",
		GroupName:  "默认",
	})
	fields, err := svc.ListFieldsByTemplate(ctx, ct.ID.String())
	if err != nil {
		t.Fatalf("ListFieldsByTemplate error: %v", err)
	}
	if len(fields) != 1 {
		t.Errorf("expected 1 field, got %d", len(fields))
	}
}

// =============================================================================
// Data Source operations
// =============================================================================

func TestSampleService_CreateDataSource(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	ds, err := svc.CreateDataSource(ctx, DataSourceInput{
		SourceCode: "DS-create",
		SourceName: "Test DS",
		SourceType: "constant",
		Config:     map[string]any{"values": map[string]any{"k": "v"}},
	}, "alice")
	if err != nil {
		t.Fatalf("CreateDataSource error: %v", err)
	}
	if !ds.Enabled {
		t.Error("Enabled should default to true")
	}
}

func TestSampleService_CreateDataSource_InvalidType(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.CreateDataSource(ctx, DataSourceInput{
		SourceCode: "DS-bad",
		SourceName: "Bad",
		SourceType: "invalid_type",
		Config:     map[string]any{},
	}, "alice")
	if err == nil || !strings.Contains(err.Error(), "不支持的数据源类型") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_CreateDataSource_CodeExists(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	seedDS(t, svc, "DS-dup", "constant", map[string]any{})
	_, err := svc.CreateDataSource(ctx, DataSourceInput{
		SourceCode: "DS-dup",
		SourceName: "Dup",
		SourceType: "constant",
		Config:     map[string]any{},
	}, "alice")
	if err == nil || !strings.Contains(err.Error(), "数据源编码已存在") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_UpdateDataSource(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	ds := seedDS(t, svc, "DS-upd", "constant", map[string]any{})
	updated, err := svc.UpdateDataSource(ctx, ds.ID, DataSourceInput{
		SourceCode:      "DS-upd",
		SourceName:      "Updated Name",
		SourceType:      "constant",
		Config:          map[string]any{"new": true},
		CacheTTLSeconds: 60,
	}, "bob")
	if err != nil {
		t.Fatalf("UpdateDataSource error: %v", err)
	}
	if updated.SourceName != "Updated Name" {
		t.Errorf("SourceName = %q", updated.SourceName)
	}
}

func TestSampleService_UpdateDataSource_NotFound(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	_, err := svc.UpdateDataSource(ctx, "nonexistent", DataSourceInput{
		SourceCode: "x", SourceName: "x", SourceType: "constant", Config: map[string]any{},
	}, "bob")
	if err == nil || !strings.Contains(err.Error(), "数据源不存在") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_DeleteDataSource(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	ds := seedDS(t, svc, "DS-del", "constant", map[string]any{})
	if err := svc.DeleteDataSource(ctx, ds.ID); err != nil {
		t.Fatalf("DeleteDataSource error: %v", err)
	}
	list, _ := svc.ListDataSources(ctx, "", nil)
	for _, d := range list {
		if d.ID == ds.ID {
			t.Error("data source should have been soft-deleted")
		}
	}
}

func TestSampleService_DeleteDataSource_InUse(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	ds := seedDS(t, svc, "DS-inuse", "constant", map[string]any{})
	svc.Create(ctx, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "S-inuse",
		SampleName: "InUse",
		Fields:     []SampleFieldInput{{FieldKey: "f", FieldLabel: "F"}},
		Bindings:   []SampleBindingInput{{FieldKey: "f", DataSourceID: ds.ID}},
	}, "tester")
	err := svc.DeleteDataSource(ctx, ds.ID)
	if err == nil || !strings.Contains(err.Error(), "仍被字段使用") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_ListDataSources(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	seedDS(t, svc, "DS-l1", "constant", map[string]any{})
	seedDS(t, svc, "DS-l2", "db_table", map[string]any{"table": "materials"})
	all, err := svc.ListDataSources(ctx, "", nil)
	if err != nil {
		t.Fatalf("ListDataSources error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2, got %d", len(all))
	}
	consts, _ := svc.ListDataSources(ctx, "constant", nil)
	if len(consts) != 1 {
		t.Errorf("expected 1 constant, got %d", len(consts))
	}
}

// =============================================================================
// PreviewDataSource / executeDataSource
// =============================================================================

func TestSampleService_PreviewDataSource_Constant(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	ds := seedDS(t, svc, "DS-pc", "constant", map[string]any{
		"values": map[string]any{"name": "test", "now": "$NOW$"},
	})
	result, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err != nil {
		t.Fatalf("PreviewDataSource error: %v", err)
	}
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", result)
	}
	if m["name"] != "test" {
		t.Errorf("name = %v", m["name"])
	}
	if m["now"] == "$NOW$" {
		t.Error("$NOW$ should have been replaced")
	}
}

func TestSampleService_PreviewDataSource_DbTable(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	db.Create(&model.Material{ID: model.NewID("m1"), Code: uniqueCode("MAT"), Name: "TestMat"})
	ds := seedDS(t, svc, "DS-pt", "db_table", map[string]any{
		"table":   "materials",
		"columns": []any{"code", "name"},
	})
	result, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err != nil {
		t.Fatalf("PreviewDataSource error: %v", err)
	}
	rows, ok := result.([]map[string]any)
	if !ok {
		t.Fatalf("expected []map, got %T", result)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
}

func TestSampleService_PreviewDataSource_DbQuery(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	db.Create(&model.Material{ID: model.NewID("m2"), Code: uniqueCode("MAT"), Name: "QueryMat"})
	ds := seedDS(t, svc, "DS-pq", "db_query", map[string]any{
		"sql": "SELECT count(*) AS cnt FROM materials",
	})
	result, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err != nil {
		t.Fatalf("PreviewDataSource error: %v", err)
	}
	rows, ok := result.([]map[string]any)
	if !ok {
		t.Fatalf("expected []map, got %T", result)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
}

func TestSampleService_PreviewDataSource_Aggregate(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	db.Create(&model.Material{ID: model.NewID("m3"), Code: uniqueCode("MAT"), Name: "AggMat"})
	ds := seedDS(t, svc, "DS-pa", "aggregate", map[string]any{
		"table": "materials", "function": "count", "column": "id",
	})
	result, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err != nil {
		t.Fatalf("PreviewDataSource error: %v", err)
	}
	rows, ok := result.([]map[string]any)
	if !ok {
		t.Fatalf("expected []map, got %T", result)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
}

func TestSampleService_PreviewDataSource_Disabled(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	disabled := false
	ds, _ := svc.CreateDataSource(ctx, DataSourceInput{
		SourceCode: "DS-disabled",
		SourceName: "Disabled",
		SourceType: "constant",
		Config:     map[string]any{},
		Enabled:    &disabled,
	}, "tester")
	_, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err == nil || !strings.Contains(err.Error(), "数据源已禁用") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_PreviewDataSource_ApiNotImplemented(t *testing.T) {
	svc, _ := newSampleSvc(t)
	ctx := context.Background()
	ds := seedDS(t, svc, "DS-api", "api", map[string]any{})
	_, err := svc.PreviewDataSource(ctx, ds.ID, nil)
	if err == nil || !strings.Contains(err.Error(), "暂未实现") {
		t.Errorf("error = %v", err)
	}
}

// =============================================================================
// ResolveBindings / Preview
// =============================================================================

func TestSampleService_ResolveBindings(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	ds := seedDS(t, svc, "DS-rb", "constant", map[string]any{
		"values": map[string]any{"title": "resolved_value"},
	})
	s, err := svc.Create(ctx, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "S-rb",
		SampleName: "Resolve",
		Fields: []SampleFieldInput{
			{FieldKey: "title", FieldLabel: "Title", DefaultValue: "default_val"},
		},
		Bindings: []SampleBindingInput{
			{FieldKey: "title", DataSourceID: ds.ID, SourcePath: "title", Overwrite: true},
		},
	}, "tester")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	result, err := svc.ResolveBindings(ctx, s.ID, nil)
	if err != nil {
		t.Fatalf("ResolveBindings error: %v", err)
	}
	if result["title"] != "resolved_value" {
		t.Errorf("title = %v, want resolved_value", result["title"])
	}
}

func TestSampleService_Preview(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s, err := svc.Create(ctx, SampleInput{
		TemplateID:      ct.ID.String(),
		SampleCode:      "S-prev",
		SampleName:      "Preview",
		ContentOverride: "<h1>{{ .title }}</h1>",
		Fields: []SampleFieldInput{
			{FieldKey: "title", FieldLabel: "Title", DefaultValue: "DefaultTitle"},
		},
	}, "tester")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	html, err := svc.Preview(ctx, s.ID, map[string]any{})
	if err != nil {
		t.Fatalf("Preview error: %v", err)
	}
	if !strings.Contains(html, "DefaultTitle") {
		t.Errorf("html = %q, want it to contain 'DefaultTitle'", html)
	}
}

func TestSampleService_Preview_TemplateNotFound(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	db.Create(&model.ReportTemplateSample{
		ID:         "s-direct",
		TemplateID: "nonexistent-tpl",
		SampleCode: "S-direct",
		SampleName: "Direct",
		Status:     "draft",
		Source:     "user",
	})
	_, err := svc.Preview(ctx, "s-direct", nil)
	if err == nil || !strings.Contains(err.Error(), "关联模板不存在") {
		t.Errorf("error = %v", err)
	}
}

// =============================================================================
// Revisions / Rollback
// =============================================================================

func TestSampleService_ListRevisions(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "REV-1")
	svc.Update(ctx, s.ID, SampleInput{
		TemplateID: ct.ID.String(),
		SampleCode: "REV-1",
		SampleName: "Updated",
	}, "tester")
	revs, err := svc.ListRevisions(ctx, s.ID)
	if err != nil {
		t.Fatalf("ListRevisions error: %v", err)
	}
	if len(revs) != 2 {
		t.Errorf("expected 2 revisions, got %d", len(revs))
	}
	if revs[0].Revision != 2 {
		t.Errorf("first revision = %d, want 2", revs[0].Revision)
	}
}

func TestSampleService_GetRevision(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "GR-1")
	rev, err := svc.GetRevision(ctx, s.ID, 1)
	if err != nil {
		t.Fatalf("GetRevision error: %v", err)
	}
	if rev.Revision != 1 {
		t.Errorf("Revision = %d, want 1", rev.Revision)
	}
}

func TestSampleService_GetRevision_NotFound(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "GR-2")
	_, err := svc.GetRevision(ctx, s.ID, 999)
	if err == nil || !strings.Contains(err.Error(), "历史版本不存在") {
		t.Errorf("error = %v", err)
	}
}

func TestSampleService_Rollback(t *testing.T) {
	svc, db := newSampleSvc(t)
	ctx := context.Background()
	ct := seedTemplateForSample(t, db)
	s := seedSampleRow(t, svc, ct.ID.String(), "RB-1")
	newContent := "<p>updated</p>"
	svc.Update(ctx, s.ID, SampleInput{
		TemplateID:      ct.ID.String(),
		SampleCode:      "RB-1",
		SampleName:      "Updated",
		ContentOverride: newContent,
	}, "tester")
	rolled, err := svc.Rollback(ctx, s.ID, 1, "tester")
	if err != nil {
		t.Fatalf("Rollback error: %v", err)
	}
	if rolled.ContentOverride != "" {
		t.Errorf("ContentOverride = %q, want empty (rolled back to r1)", rolled.ContentOverride)
	}
	if rolled.Revision != 3 {
		t.Errorf("Revision = %d, want 3", rolled.Revision)
	}
}
