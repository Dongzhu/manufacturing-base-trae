package template

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// =============================================================================
// Helpers
// =============================================================================

// newBindingRender builds a BindingRender backed by a fresh in-memory DB with
// loader tables reshaped and all sub-services wired.
func newBindingRender(t *testing.T) (*BindingRender, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	setupLoaderTables(t, db)
	br := NewBindingRender(db, NewBindingService(db), NewDataLoader(db), NewService(db))
	return br, db
}

func seedCustomTemplate(t *testing.T, db *gorm.DB, entityType, content string) *model.CustomTemplate {
	t.Helper()
	svc := NewService(db)
	ct, err := svc.Create(context.Background(), UpsertInput{
		TemplateCode: uniqueCode("TPL"),
		TemplateName: "Test Template",
		EntityType:   entityType,
		TemplateType: "html",
		Content:      content,
		Status:       StatusActive,
	})
	if err != nil {
		t.Fatalf("seed custom template: %v", err)
	}
	return ct
}

func seedDefaultCustomTemplate(t *testing.T, db *gorm.DB, entityType, content string) *model.CustomTemplate {
	t.Helper()
	svc := NewService(db)
	ct, err := svc.Create(context.Background(), UpsertInput{
		TemplateCode: uniqueCode("TPL"),
		TemplateName: "Default Template",
		EntityType:   entityType,
		TemplateType: "html",
		Content:      content,
		Status:       StatusActive,
		IsDefault:    true,
	})
	if err != nil {
		t.Fatalf("seed default custom template: %v", err)
	}
	return ct
}

func seedQualityTemplate(t *testing.T, db *gorm.DB, content string) *model.QualityTemplate {
	t.Helper()
	qt := &model.QualityTemplate{
		ID:               model.NewUUID(),
		TemplateCode:     uniqueCode("QT"),
		TemplateName:     "Quality Test Template",
		TemplateType:     "inspection",
		SchemaDefinition: []byte("{}"),
		HTMLTemplate:     content,
		IsActive:         true,
	}
	if err := db.Create(qt).Error; err != nil {
		t.Fatalf("seed quality template: %v", err)
	}
	return qt
}

func seedBinding(t *testing.T, svc *BindingService, entityType, scope, scopeValue, templateID, source string) *model.TemplateBinding {
	t.Helper()
	b, err := svc.CreateBinding(context.Background(), BindingInput{
		EntityType:     entityType,
		BindingScope:   scope,
		ScopeValue:     scopeValue,
		TemplateID:     templateID,
		TemplateSource: source,
		Priority:       100,
	}, nil)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	return b
}

func seedProductionOrder(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	if err := db.Exec(
		`INSERT INTO production_orders (id, order_no, product_code, product_name, quantity, status) VALUES (?, ?, ?, ?, ?, ?)`,
		id, "PO-"+id, "P001", "Widget", 100.0, "planned",
	).Error; err != nil {
		t.Fatalf("seed production order: %v", err)
	}
}

// insertReport inserts a BusinessObjectReport row via raw SQL to have full
// control over generated_at (bypassing GORM autoCreateTime).
func insertReport(t *testing.T, db *gorm.DB, entityType, entityID string, generatedAt time.Time) {
	t.Helper()
	if err := db.Exec(
		`INSERT INTO business_object_reports (id, entity_type, entity_id, format, generated_at, template_source) VALUES (?, ?, ?, ?, ?, ?)`,
		model.NewUUID(), entityType, entityID, "html", generatedAt, SourceCustom,
	).Error; err != nil {
		t.Fatalf("insert report: %v", err)
	}
}

// =============================================================================
// NewBindingRender
// =============================================================================

func TestNewBindingRender(t *testing.T) {
	db := testutil.NewTestDB(t)
	br := NewBindingRender(db, NewBindingService(db), NewDataLoader(db), NewService(db))
	if br == nil {
		t.Fatal("NewBindingRender returned nil")
	}
	if br.db == nil {
		t.Error("BindingRender.db should be set")
	}
	if br.binding == nil {
		t.Error("BindingRender.binding should be set")
	}
	if br.loader == nil {
		t.Error("BindingRender.loader should be set")
	}
	if br.template == nil {
		t.Error("BindingRender.template should be set")
	}
}

// =============================================================================
// stringOrEmpty
// =============================================================================

func TestStringOrEmpty_Nil(t *testing.T) {
	if got := stringOrEmpty(nil); got != "" {
		t.Errorf("stringOrEmpty(nil) = %q, want empty", got)
	}
}

func TestStringOrEmpty_Value(t *testing.T) {
	id := model.NewID("abc-123")
	if got := stringOrEmpty(&id); got != "abc-123" {
		t.Errorf("stringOrEmpty = %q, want abc-123", got)
	}
}

// =============================================================================
// PreviewByBinding — custom template
// =============================================================================

func TestPreviewByBinding_CustomTemplate(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	ct := seedCustomTemplate(t, db, "production.order", "Hello {{.EntityType}}")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-001")

	result, err := br.PreviewByBinding(ctx, "production.order", "po-001", nil)
	if err != nil {
		t.Fatalf("PreviewByBinding error: %v", err)
	}
	if result.HTML != "Hello production.order" {
		t.Errorf("HTML = %q, want 'Hello production.order'", result.HTML)
	}
	if result.TemplateSource != SourceCustom {
		t.Errorf("TemplateSource = %q, want custom", result.TemplateSource)
	}
	if result.TemplateID != ct.ID.String() {
		t.Errorf("TemplateID = %q, want %s", result.TemplateID, ct.ID)
	}
	if result.TemplateName != "Test Template" {
		t.Errorf("TemplateName = %q, want 'Test Template'", result.TemplateName)
	}
	if result.FromFallback {
		t.Error("FromFallback should be false (binding matched)")
	}
	if result.EntityType != "production.order" {
		t.Errorf("EntityType = %q", result.EntityType)
	}
	if result.EntityID != "po-001" {
		t.Errorf("EntityID = %q", result.EntityID)
	}
	if result.BindingID == "" {
		t.Error("BindingID should be non-empty (binding matched)")
	}
	if result.RuleSnapshot == "" {
		t.Error("RuleSnapshot should be non-empty")
	}

	// Preview must NOT persist a report record
	var count int64
	db.Model(&model.BusinessObjectReport{}).Count(&count)
	if count != 0 {
		t.Errorf("preview wrote %d report records, want 0", count)
	}
}

// =============================================================================
// PreviewByBinding — quality template
// =============================================================================

func TestPreviewByBinding_QualityTemplate(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	qt := seedQualityTemplate(t, db, "QC: {{.EntityType}}")
	seedBinding(t, br.binding, "production.order", "default", "", qt.ID.String(), SourceQuality)
	seedProductionOrder(t, db, "po-002")

	result, err := br.PreviewByBinding(ctx, "production.order", "po-002", nil)
	if err != nil {
		t.Fatalf("PreviewByBinding error: %v", err)
	}
	if result.HTML != "QC: production.order" {
		t.Errorf("HTML = %q, want 'QC: production.order'", result.HTML)
	}
	if result.TemplateSource != SourceQuality {
		t.Errorf("TemplateSource = %q, want quality", result.TemplateSource)
	}
	if result.TemplateName != "Quality Test Template" {
		t.Errorf("TemplateName = %q", result.TemplateName)
	}
}

// =============================================================================
// PreviewByBinding — bizCtx injection
// =============================================================================

func TestPreviewByBinding_BizCtxInjected(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	ct := seedCustomTemplate(t, db, "production.order", "Field={{.CustomField}}")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-003")

	result, err := br.PreviewByBinding(ctx, "production.order", "po-003", map[string]interface{}{
		"CustomField": "injected-value",
	})
	if err != nil {
		t.Fatalf("PreviewByBinding error: %v", err)
	}
	if result.HTML != "Field=injected-value" {
		t.Errorf("HTML = %q, want 'Field=injected-value'", result.HTML)
	}
}

// TestPreviewByBinding_BizCtxDoesNotOverwrite verifies that bizCtx keys do not
// overwrite data already set by the loader.
func TestPreviewByBinding_BizCtxDoesNotOverwrite(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	ct := seedCustomTemplate(t, db, "production.order", "{{.EntityType}}")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-004")

	result, err := br.PreviewByBinding(ctx, "production.order", "po-004", map[string]interface{}{
		"EntityType": "should-not-overwrite",
	})
	if err != nil {
		t.Fatalf("PreviewByBinding error: %v", err)
	}
	// EntityType is set by the loader to "production.order"; bizCtx must not overwrite it
	if result.HTML != "production.order" {
		t.Errorf("HTML = %q, want 'production.order' (loader value should win)", result.HTML)
	}
}

// =============================================================================
// PreviewByBinding — error paths
// =============================================================================

func TestPreviewByBinding_ResolveError(t *testing.T) {
	br, _ := newBindingRender(t)
	ctx := context.Background()

	// No binding, no default template → ResolveBinding returns ErrNotFound
	_, err := br.PreviewByBinding(ctx, "production.order", "po-005", nil)
	if err == nil {
		t.Fatal("expected error from ResolveBinding, got nil")
	}
	if !strings.Contains(err.Error(), "解析模板绑定失败") {
		t.Errorf("error = %q, want it to contain '解析模板绑定失败'", err.Error())
	}
}

func TestPreviewByBinding_LoaderError(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// Create a binding for an unsupported entity type so ResolveBinding succeeds
	// but Load fails.
	ct := seedCustomTemplate(t, db, "unknown.type", "Hello")
	seedBinding(t, br.binding, "unknown.type", "default", "", ct.ID.String(), SourceCustom)

	_, err := br.PreviewByBinding(ctx, "unknown.type", "x-001", nil)
	if err == nil {
		t.Fatal("expected error from Load, got nil")
	}
	if !strings.Contains(err.Error(), "加载业务数据失败") {
		t.Errorf("error = %q, want it to contain '加载业务数据失败'", err.Error())
	}
}

func TestPreviewByBinding_CustomTemplateNotFound(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// Binding points to a non-existent custom template ID
	seedBinding(t, br.binding, "production.order", "default", "", "nonexistent-ct-001", SourceCustom)
	seedProductionOrder(t, db, "po-006")

	_, err := br.PreviewByBinding(ctx, "production.order", "po-006", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "自定义模板不存在") {
		t.Errorf("error = %q, want it to contain '自定义模板不存在'", err.Error())
	}
}

func TestPreviewByBinding_QualityTemplateNotFound(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// Binding points to a non-existent quality template ID
	seedBinding(t, br.binding, "production.order", "default", "", "nonexistent-qt-001", SourceQuality)
	seedProductionOrder(t, db, "po-007")

	_, err := br.PreviewByBinding(ctx, "production.order", "po-007", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "质检模板不存在") {
		t.Errorf("error = %q, want it to contain '质检模板不存在'", err.Error())
	}
}

func TestPreviewByBinding_RenderError(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// Invalid template syntax (unclosed action) → RenderContent parse error
	ct := seedCustomTemplate(t, db, "production.order", "{{.EntityType")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-008")

	_, err := br.PreviewByBinding(ctx, "production.order", "po-008", nil)
	if err == nil {
		t.Fatal("expected render error, got nil")
	}
}

// =============================================================================
// PreviewByBinding — fallback to is_default template
// =============================================================================

func TestPreviewByBinding_FallbackDefault(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// No binding, but a default custom template exists → fallback
	seedDefaultCustomTemplate(t, db, "production.order", "Fallback: {{.EntityType}}")
	seedProductionOrder(t, db, "po-009")

	result, err := br.PreviewByBinding(ctx, "production.order", "po-009", nil)
	if err != nil {
		t.Fatalf("PreviewByBinding error: %v", err)
	}
	if !result.FromFallback {
		t.Error("FromFallback should be true")
	}
	if result.TemplateSource != SourceCustom {
		t.Errorf("TemplateSource = %q, want custom", result.TemplateSource)
	}
	if result.HTML != "Fallback: production.order" {
		t.Errorf("HTML = %q, want 'Fallback: production.order'", result.HTML)
	}
	// No binding was matched, so BindingID is empty
	if result.BindingID != "" {
		t.Errorf("BindingID = %q, want empty (fallback has no binding)", result.BindingID)
	}
}

// =============================================================================
// GenerateByBinding — writes history
// =============================================================================

func TestGenerateByBinding_Success(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	ct := seedCustomTemplate(t, db, "production.order", "Gen: {{.EntityType}}")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-010")
	operator := model.NewUUID()

	result, err := br.GenerateByBinding(ctx, "production.order", "po-010", nil, &operator)
	if err != nil {
		t.Fatalf("GenerateByBinding error: %v", err)
	}
	if result.HTML != "Gen: production.order" {
		t.Errorf("HTML = %q", result.HTML)
	}

	// Verify a report record was persisted
	var reports []model.BusinessObjectReport
	if err := db.Find(&reports).Error; err != nil {
		t.Fatalf("query reports: %v", err)
	}
	if len(reports) != 1 {
		t.Fatalf("expected 1 report record, got %d", len(reports))
	}
	rec := reports[0]
	if rec.EntityType != "production.order" {
		t.Errorf("report EntityType = %q", rec.EntityType)
	}
	if rec.EntityID.String() != "po-010" {
		t.Errorf("report EntityID = %q, want po-010", rec.EntityID)
	}
	if rec.TemplateSource != SourceCustom {
		t.Errorf("report TemplateSource = %q", rec.TemplateSource)
	}
	if rec.Format != "html" {
		t.Errorf("report Format = %q, want html", rec.Format)
	}
	if rec.GeneratedBy == nil || *rec.GeneratedBy != operator {
		t.Errorf("report GeneratedBy = %v, want %s", rec.GeneratedBy, operator)
	}
	if rec.TemplateID == nil || rec.TemplateID.String() != ct.ID.String() {
		t.Errorf("report TemplateID = %v, want %s", rec.TemplateID, ct.ID)
	}

	// ListReports should return the same record
	listed, err := br.ListReports(ctx, "production.order", "po-010", 10)
	if err != nil {
		t.Fatalf("ListReports error: %v", err)
	}
	if len(listed) != 1 {
		t.Errorf("ListReports returned %d, want 1", len(listed))
	}
}

func TestGenerateByBinding_NilOperator(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	ct := seedCustomTemplate(t, db, "production.order", "NilOp: {{.EntityType}}")
	seedBinding(t, br.binding, "production.order", "default", "", ct.ID.String(), SourceCustom)
	seedProductionOrder(t, db, "po-011")

	result, err := br.GenerateByBinding(ctx, "production.order", "po-011", nil, nil)
	if err != nil {
		t.Fatalf("GenerateByBinding error: %v", err)
	}
	if result.HTML != "NilOp: production.order" {
		t.Errorf("HTML = %q", result.HTML)
	}

	// Verify record was persisted even with nil operator
	var count int64
	db.Model(&model.BusinessObjectReport{}).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 report record, got %d", count)
	}
}

// =============================================================================
// ListReports
// =============================================================================

func TestListReports_Empty(t *testing.T) {
	br, _ := newBindingRender(t)
	ctx := context.Background()

	out, err := br.ListReports(ctx, "production.order", "po-empty", 10)
	if err != nil {
		t.Fatalf("ListReports error: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("expected empty list, got %d", len(out))
	}
}

func TestListReports_WithRecords(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	base := time.Now()
	// Insert 3 records with ascending generated_at times
	insertReport(t, db, "production.order", "po-list", base.Add(-2*time.Hour))
	insertReport(t, db, "production.order", "po-list", base.Add(-1*time.Hour))
	insertReport(t, db, "production.order", "po-list", base)

	out, err := br.ListReports(ctx, "production.order", "po-list", 10)
	if err != nil {
		t.Fatalf("ListReports error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 records, got %d", len(out))
	}
	// Verify DESC ordering (newest first)
	if !out[0].GeneratedAt.Equal(base) {
		t.Errorf("first record GeneratedAt = %v, want %v (newest)", out[0].GeneratedAt, base)
	}
	if !out[2].GeneratedAt.Equal(base.Add(-2 * time.Hour)) {
		t.Errorf("last record GeneratedAt = %v, want %v (oldest)", out[2].GeneratedAt, base.Add(-2*time.Hour))
	}
}

func TestListReports_LimitClamping(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	// Insert 25 records so we can distinguish clamped limits (20) from total
	base := time.Now()
	for i := 0; i < 25; i++ {
		insertReport(t, db, "production.order", "po-limit", base.Add(time.Duration(i)*time.Second))
	}

	tests := []struct {
		name    string
		limit   int
		wantLen int
	}{
		{"zero_clamps_to_20", 0, 20},
		{"negative_clamps_to_20", -5, 20},
		{"over_100_clamps_to_20", 150, 20},
		{"exact_20", 20, 20},
		{"small_limit", 5, 5},
		{"exact_100", 100, 25}, // only 25 exist, so 100 returns all 25
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := br.ListReports(ctx, "production.order", "po-limit", tt.limit)
			if err != nil {
				t.Fatalf("ListReports error: %v", err)
			}
			if len(out) != tt.wantLen {
				t.Errorf("limit=%d → got %d records, want %d", tt.limit, len(out), tt.wantLen)
			}
		})
	}
}

// =============================================================================
// ListReports — filters by entity_type + entity_id
// =============================================================================

func TestListReports_FiltersByEntity(t *testing.T) {
	br, db := newBindingRender(t)
	ctx := context.Background()

	base := time.Now()
	insertReport(t, db, "production.order", "po-a", base)
	insertReport(t, db, "production.order", "po-b", base)
	insertReport(t, db, "purchase.order", "po-a", base)

	// Only 1 record matches (production.order, po-a)
	out, err := br.ListReports(ctx, "production.order", "po-a", 10)
	if err != nil {
		t.Fatalf("ListReports error: %v", err)
	}
	if len(out) != 1 {
		t.Errorf("expected 1 record for (production.order, po-a), got %d", len(out))
	}
}
