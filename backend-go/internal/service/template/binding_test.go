package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newBindingSvc builds a BindingService backed by a fresh in-memory DB.
func newBindingSvc(t *testing.T) (*BindingService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewBindingService(db), db
}

func uniqueCode(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// =============================================================================
// NewBindingService
// =============================================================================

func TestNewBindingService(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewBindingService(db)
	if svc == nil {
		t.Fatal("NewBindingService returned nil")
	}
	if svc.db == nil {
		t.Error("BindingService.db should be set")
	}
}

// =============================================================================
// CreateBinding
// =============================================================================

func TestCreateBinding_Success(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()
	op := model.NewUUID()

	b, err := svc.CreateBinding(ctx, BindingInput{
		EntityType:     "contract",
		BindingScope:   "default",
		TemplateID:     "TPL-001",
		TemplateSource: SourceCustom,
		Priority:       200,
		Remark:         "test remark",
	}, &op)
	if err != nil {
		t.Fatalf("CreateBinding error: %v", err)
	}
	if b.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if b.EntityType != "contract" {
		t.Errorf("EntityType = %q, want contract", b.EntityType)
	}
	if b.BindingScope != "default" {
		t.Errorf("BindingScope = %q, want default", b.BindingScope)
	}
	if b.TemplateSource != SourceCustom {
		t.Errorf("TemplateSource = %q, want custom", b.TemplateSource)
	}
	if b.Priority != 200 {
		t.Errorf("Priority = %d, want 200", b.Priority)
	}
	if !b.IsActive {
		t.Error("IsActive should default to true")
	}
	if b.CreatedBy == nil || *b.CreatedBy != op {
		t.Error("CreatedBy should equal operator")
	}
	// verify persisted
	var got model.TemplateBinding
	if err := db.First(&got, "id = ?", b.ID).Error; err != nil {
		t.Fatalf("not persisted: %v", err)
	}
}

func TestCreateBinding_Defaults(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	// Empty TemplateSource, BindingScope, Priority, IsActive → defaults applied
	b, err := svc.CreateBinding(ctx, BindingInput{
		EntityType: "invoice",
		TemplateID: "TPL-002",
	}, nil)
	if err != nil {
		t.Fatalf("CreateBinding error: %v", err)
	}
	if b.TemplateSource != SourceCustom {
		t.Errorf("default TemplateSource = %q, want custom", b.TemplateSource)
	}
	if b.BindingScope != "default" {
		t.Errorf("default BindingScope = %q, want default", b.BindingScope)
	}
	if b.Priority != 100 {
		t.Errorf("default Priority = %d, want 100", b.Priority)
	}
	if !b.IsActive {
		t.Error("default IsActive should be true")
	}
	if b.CreatedBy != nil {
		t.Error("CreatedBy should be nil when operator is nil")
	}
}

func TestCreateBinding_ExplicitActive(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()
	active := true
	b, err := svc.CreateBinding(ctx, BindingInput{
		EntityType: "report",
		TemplateID: "TPL-003",
		IsActive:   &active,
	}, nil)
	if err != nil {
		t.Fatalf("CreateBinding error: %v", err)
	}
	if !b.IsActive {
		t.Error("IsActive should be true when explicitly set")
	}
}

// =============================================================================
// GetBinding
// =============================================================================

func TestGetBinding_Success(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	created, err := svc.CreateBinding(ctx, BindingInput{
		EntityType: "contract",
		TemplateID: "TPL-GET",
	}, nil)
	if err != nil {
		t.Fatalf("CreateBinding error: %v", err)
	}

	got, err := svc.GetBinding(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetBinding error: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %q, want %q", got.ID, created.ID)
	}
	if got.EntityType != "contract" {
		t.Errorf("EntityType = %q", got.EntityType)
	}
}

func TestGetBinding_NotFound(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	_, err := svc.GetBinding(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// ListBindings
// =============================================================================

func TestListBindings_Empty(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	out, err := svc.ListBindings(ctx, "", false)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("expected empty list, got %d", len(out))
	}
}

func TestListBindings_Filters(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	// Create bindings across entity types and active states.
	// NOTE: CreateBinding cannot set IsActive=false directly (GORM default:true
	// overrides the zero value), so we deactivate via UpdateBinding (map update).
	a, _ := svc.CreateBinding(ctx, BindingInput{EntityType: "contract", TemplateID: "A", Priority: 50}, nil)
	b, _ := svc.CreateBinding(ctx, BindingInput{EntityType: "contract", TemplateID: "B", Priority: 100}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "invoice", TemplateID: "C", Priority: 75}, nil)
	// Deactivate B via UpdateBinding (uses map[string]interface{}, bypasses default tag)
	inactive := false
	svc.UpdateBinding(ctx, b.ID, BindingInput{IsActive: &inactive})

	// No filter → all 3
	all, err := svc.ListBindings(ctx, "", false)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("all = %d, want 3", len(all))
	}

	// Filter by entity_type=contract → 2
	contracts, err := svc.ListBindings(ctx, "contract", false)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(contracts) != 2 {
		t.Errorf("contracts = %d, want 2", len(contracts))
	}

	// Filter onlyActive → 2 (A and C; B is inactive)
	activeOnly, err := svc.ListBindings(ctx, "", true)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(activeOnly) != 2 {
		t.Errorf("activeOnly = %d, want 2", len(activeOnly))
	}

	// Combined: contract + onlyActive → 1 (A)
	contractActive, err := svc.ListBindings(ctx, "contract", true)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(contractActive) != 1 {
		t.Errorf("contractActive = %d, want 1", len(contractActive))
	}
	if contractActive[0].TemplateID != "A" {
		t.Errorf("TemplateID = %q, want A", contractActive[0].TemplateID)
	}
	_ = a
}

func TestListBindings_OrderByPriority(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", TemplateID: "LOW", Priority: 10}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", TemplateID: "HIGH", Priority: 999}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", TemplateID: "MID", Priority: 50}, nil)

	out, err := svc.ListBindings(ctx, "contract", false)
	if err != nil {
		t.Fatalf("ListBindings error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("got %d, want 3", len(out))
	}
	if out[0].TemplateID != "HIGH" {
		t.Errorf("first = %q, want HIGH (priority DESC)", out[0].TemplateID)
	}
	if out[2].TemplateID != "LOW" {
		t.Errorf("last = %q, want LOW", out[2].TemplateID)
	}
}

// =============================================================================
// UpdateBinding
// =============================================================================

func TestUpdateBinding_Success(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	created, _ := svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		TemplateID:   "TPL-OLD",
		Remark:       "old",
		Priority:     50,
		BindingScope: "default",
	}, nil)

	newActive := false
	updated, err := svc.UpdateBinding(ctx, created.ID, BindingInput{
		BindingScope:   "status",
		ScopeValue:     "status=approved",
		TemplateID:     "TPL-NEW",
		TemplateSource: SourceQuality,
		Priority:       300,
		IsActive:       &newActive,
		Remark:         "updated remark",
	})
	if err != nil {
		t.Fatalf("UpdateBinding error: %v", err)
	}
	if updated.BindingScope != "status" {
		t.Errorf("BindingScope = %q, want status", updated.BindingScope)
	}
	if updated.ScopeValue != "status=approved" {
		t.Errorf("ScopeValue = %q", updated.ScopeValue)
	}
	if updated.TemplateID != "TPL-NEW" {
		t.Errorf("TemplateID = %q, want TPL-NEW", updated.TemplateID)
	}
	if updated.TemplateSource != SourceQuality {
		t.Errorf("TemplateSource = %q, want quality", updated.TemplateSource)
	}
	if updated.Priority != 300 {
		t.Errorf("Priority = %d, want 300", updated.Priority)
	}
	if updated.IsActive {
		t.Error("IsActive should be false")
	}
	if updated.Remark != "updated remark" {
		t.Errorf("Remark = %q", updated.Remark)
	}
}

func TestUpdateBinding_PartialKeepsDefaults(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	created, _ := svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		TemplateID:   "TPL-P",
		BindingScope: "default",
		Priority:     150,
	}, nil)

	// Only update Remark; empty fields should not overwrite
	updated, err := svc.UpdateBinding(ctx, created.ID, BindingInput{
		Remark: "only remark changed",
	})
	if err != nil {
		t.Fatalf("UpdateBinding error: %v", err)
	}
	if updated.Remark != "only remark changed" {
		t.Errorf("Remark = %q", updated.Remark)
	}
	// Priority should remain 150 (zero-value skipped)
	if updated.Priority != 150 {
		t.Errorf("Priority = %d, want 150 (unchanged)", updated.Priority)
	}
	// BindingScope should remain "default"
	if updated.BindingScope != "default" {
		t.Errorf("BindingScope = %q, want default", updated.BindingScope)
	}
}

func TestUpdateBinding_NotFound(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	_, err := svc.UpdateBinding(ctx, model.NewUUID(), BindingInput{
		Remark: "noop",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// DeleteBinding
// =============================================================================

func TestDeleteBinding_Success(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	created, _ := svc.CreateBinding(ctx, BindingInput{
		EntityType: "contract",
		TemplateID: "TPL-DEL",
	}, nil)

	if err := svc.DeleteBinding(ctx, created.ID); err != nil {
		t.Fatalf("DeleteBinding error: %v", err)
	}
	// verify gone from DB
	var got model.TemplateBinding
	if err := db.First(&got, "id = ?", created.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected record not found after delete, got %v", err)
	}
}

func TestDeleteBinding_NotFound(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	err := svc.DeleteBinding(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// ResolveBinding
// =============================================================================

func TestResolveBinding_EmptyEntityType(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	_, err := svc.ResolveBinding(ctx, "", map[string]interface{}{})
	if err == nil {
		t.Error("expected error for empty entity_type")
	}
}

func TestResolveBinding_NotFound(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	_, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestResolveBinding_DefaultScope(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "default",
		TemplateID:   "TPL-DEF",
		Priority:     100,
	}, nil)

	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "TPL-DEF" {
		t.Errorf("TemplateID = %q, want TPL-DEF", res.TemplateID)
	}
	if res.BindingScope != "default" {
		t.Errorf("BindingScope = %q", res.BindingScope)
	}
	if res.FromFallback {
		t.Error("should not be fallback")
	}
	if res.BindingID == nil {
		t.Error("BindingID should be set")
	}
}

func TestResolveBinding_StatusScopeMatch(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	// status scope with scope_value "status=approved"
	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "status",
		ScopeValue:   "status=approved",
		TemplateID:   "TPL-APPROVED",
		Priority:     100,
	}, nil)
	// default as a lower-priority fallback binding
	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "default",
		TemplateID:   "TPL-DEF",
		Priority:     50,
	}, nil)

	// bizCtx matches status=approved → status scope wins (custom > project > category > status > default)
	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{
		"status": "approved",
	})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "TPL-APPROVED" {
		t.Errorf("TemplateID = %q, want TPL-APPROVED", res.TemplateID)
	}
	if res.BindingScope != "status" {
		t.Errorf("BindingScope = %q, want status", res.BindingScope)
	}
}

func TestResolveBinding_StatusScopeNoMatch_FallsToDefault(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "status",
		ScopeValue:   "status=approved",
		TemplateID:   "TPL-APPROVED",
		Priority:     100,
	}, nil)
	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "default",
		TemplateID:   "TPL-DEF",
		Priority:     50,
	}, nil)

	// bizCtx has status=draft (does not match approved) → falls through to default scope
	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{
		"status": "draft",
	})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "TPL-DEF" {
		t.Errorf("TemplateID = %q, want TPL-DEF", res.TemplateID)
	}
}

func TestResolveBinding_CustomScopeHighestPriority(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	// All scopes present; custom should win regardless of priority
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", BindingScope: "default", TemplateID: "D", Priority: 999}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", BindingScope: "status", ScopeValue: "status=x", TemplateID: "S", Priority: 999}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", BindingScope: "category", ScopeValue: "category=catA", TemplateID: "C", Priority: 999}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", BindingScope: "project", ScopeValue: "project=p1", TemplateID: "P", Priority: 999}, nil)
	svc.CreateBinding(ctx, BindingInput{EntityType: "contract", BindingScope: "custom", ScopeValue: "project=p1,category=catA,status=x", TemplateID: "X", Priority: 1}, nil)

	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{
		"project":  "p1",
		"category": "catA",
		"status":   "x",
	})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "X" {
		t.Errorf("TemplateID = %q, want X (custom scope wins)", res.TemplateID)
	}
}

func TestResolveBinding_JSONScopeValue(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "contract",
		BindingScope: "project",
		ScopeValue:   `{"project":"p1","category":"catA"}`,
		TemplateID:   "TPL-JSON",
		Priority:     100,
	}, nil)

	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{
		"project":  "p1",
		"category": "catA",
	})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "TPL-JSON" {
		t.Errorf("TemplateID = %q, want TPL-JSON", res.TemplateID)
	}
}

func TestResolveBinding_FallbackToDefaultTemplate(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	// No bindings at all, but a CustomTemplate with is_default=true & status=active
	tpl := &model.CustomTemplate{
		ID:           model.NewUUID(),
		TemplateCode: uniqueCode("DEF"),
		TemplateName: "Default Template",
		EntityType:   "contract",
		Category:     "custom",
		TemplateType: "html",
		Content:      "<p>default</p>",
		Version:      1,
		IsDefault:    true,
		Status:       StatusActive,
	}
	if err := db.Create(tpl).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}

	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != tpl.ID {
		t.Errorf("TemplateID = %q, want %q", res.TemplateID, tpl.ID)
	}
	if !res.FromFallback {
		t.Error("should be from fallback")
	}
	if res.RuleSnapshot != "is_default fallback" {
		t.Errorf("RuleSnapshot = %q", res.RuleSnapshot)
	}
}

func TestResolveBinding_FallbackLegacyDefault(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	// is_default=true but status=draft (not active) → legacy fallback path
	tpl := &model.CustomTemplate{
		ID:           model.NewUUID(),
		TemplateCode: uniqueCode("LEG"),
		TemplateName: "Legacy Default",
		EntityType:   "contract",
		Category:     "custom",
		TemplateType: "html",
		Content:      "<p>legacy</p>",
		Version:      1,
		IsDefault:    true,
		Status:       StatusDraft,
	}
	if err := db.Create(tpl).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}

	res, err := svc.ResolveBinding(ctx, "contract", map[string]interface{}{})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != tpl.ID {
		t.Errorf("TemplateID = %q", res.TemplateID)
	}
	if !res.FromFallback {
		t.Error("should be from fallback")
	}
	if res.RuleSnapshot != "is_default legacy fallback" {
		t.Errorf("RuleSnapshot = %q", res.RuleSnapshot)
	}
}

func TestResolveBinding_EntityKeyCanonicalization(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	// Seed an EntityType that maps legacy key "quality_report" → "quality.iqc"
	legacyJSON, _ := json.Marshal([]string{"quality_report"})
	et := &model.EntityType{
		ID:         model.NewUUID(),
		EntityKey:  "quality.iqc",
		LegacyKeys: string(legacyJSON),
		Label:      "IQC",
		Category:   "quality",
		IsActive:   true,
	}
	if err := db.Create(et).Error; err != nil {
		t.Fatalf("seed entity type: %v", err)
	}

	// Binding registered under canonical "quality.iqc"
	svc.CreateBinding(ctx, BindingInput{
		EntityType:   "quality.iqc",
		BindingScope: "default",
		TemplateID:   "TPL-IQC",
		Priority:     100,
	}, nil)

	// Call ResolveBinding with the legacy key → should canonicalize and match
	res, err := svc.ResolveBinding(ctx, "quality_report", map[string]interface{}{})
	if err != nil {
		t.Fatalf("ResolveBinding error: %v", err)
	}
	if res.TemplateID != "TPL-IQC" {
		t.Errorf("TemplateID = %q, want TPL-IQC", res.TemplateID)
	}
}

// =============================================================================
// ResolveEntityKey
// =============================================================================

func TestResolveEntityKey_Empty(t *testing.T) {
	svc, _ := newBindingSvc(t)
	ctx := context.Background()

	got, err := svc.ResolveEntityKey(ctx, "")
	if err != nil {
		t.Fatalf("ResolveEntityKey error: %v", err)
	}
	if got != "" {
		t.Errorf("empty key should return empty, got %q", got)
	}
}

func TestResolveEntityKey_ExactMatch(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	et := &model.EntityType{
		ID:        model.NewUUID(),
		EntityKey: "contract",
		Label:     "Contract",
		Category:  "doc",
		IsActive:  true,
	}
	if err := db.Create(et).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := svc.ResolveEntityKey(ctx, "contract")
	if err != nil {
		t.Fatalf("ResolveEntityKey error: %v", err)
	}
	if got != "contract" {
		t.Errorf("got %q, want contract", got)
	}
}

func TestResolveEntityKey_LegacyMatch(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	legacyJSON, _ := json.Marshal([]string{"old_contract", "legacy_contract"})
	et := &model.EntityType{
		ID:         model.NewUUID(),
		EntityKey:  "contract",
		LegacyKeys: string(legacyJSON),
		Label:      "Contract",
		Category:   "doc",
		IsActive:   true,
	}
	if err := db.Create(et).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	// Case-insensitive legacy match
	got, err := svc.ResolveEntityKey(ctx, "OLD_CONTRACT")
	if err != nil {
		t.Fatalf("ResolveEntityKey error: %v", err)
	}
	if got != "contract" {
		t.Errorf("got %q, want contract", got)
	}
}

func TestResolveEntityKey_NoMatch(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	// Seed one entity type with a legacy key
	legacyJSON, _ := json.Marshal([]string{"something_else"})
	et := &model.EntityType{
		ID:         model.NewUUID(),
		EntityKey:  "real_key",
		LegacyKeys: string(legacyJSON),
		Label:      "Real",
		Category:   "doc",
		IsActive:   true,
	}
	if err := db.Create(et).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	// Lookup a key that matches nothing → returns the input unchanged
	got, err := svc.ResolveEntityKey(ctx, "unknown_key")
	if err != nil {
		t.Fatalf("ResolveEntityKey error: %v", err)
	}
	if got != "unknown_key" {
		t.Errorf("got %q, want unknown_key", got)
	}
}

func TestResolveEntityKey_LegacyInvalidJSON(t *testing.T) {
	svc, db := newBindingSvc(t)
	ctx := context.Background()

	// Legacy keys field with invalid JSON → should be skipped, returns input
	et := &model.EntityType{
		ID:         model.NewUUID(),
		EntityKey:  "real_key",
		LegacyKeys: "not-valid-json",
		Label:      "Real",
		Category:   "doc",
		IsActive:   true,
	}
	if err := db.Create(et).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := svc.ResolveEntityKey(ctx, "anything")
	if err != nil {
		t.Fatalf("ResolveEntityKey error: %v", err)
	}
	if got != "anything" {
		t.Errorf("got %q, want anything", got)
	}
}

// =============================================================================
// Pure helpers: filterByScope / matchScopeValue / allRulesMatch
// =============================================================================

func TestFilterByScope(t *testing.T) {
	bindings := []model.TemplateBinding{
		{ID: model.NewID("1"), BindingScope: "default", Priority: 50},
		{ID: model.NewID("2"), BindingScope: "status", ScopeValue: "status=approved", Priority: 100},
		{ID: model.NewID("3"), BindingScope: "status", ScopeValue: "status=draft", Priority: 80},
		{ID: model.NewID("4"), BindingScope: "custom", ScopeValue: "x=y", Priority: 1},
	}
	bizCtx := map[string]interface{}{"status": "approved"}

	// default scope always matches
	def := filterByScope(bindings, "default", bizCtx)
	if len(def) != 1 || def[0].ID != "1" {
		t.Errorf("default filter = %v", def)
	}

	// status scope: only status=approved matches, sorted by priority DESC
	st := filterByScope(bindings, "status", bizCtx)
	if len(st) != 1 || st[0].ID != "2" {
		t.Errorf("status filter = %v", st)
	}

	// custom scope: x=y does not match bizCtx (no x key)
	cu := filterByScope(bindings, "custom", bizCtx)
	if len(cu) != 0 {
		t.Errorf("custom filter should be empty, got %v", cu)
	}
}

func TestFilterByScope_PrioritySort(t *testing.T) {
	bindings := []model.TemplateBinding{
		{ID: model.NewID("low"), BindingScope: "status", ScopeValue: "status=x", Priority: 10},
		{ID: model.NewID("high"), BindingScope: "status", ScopeValue: "status=x", Priority: 999},
		{ID: model.NewID("mid"), BindingScope: "status", ScopeValue: "status=x", Priority: 50},
	}
	bizCtx := map[string]interface{}{"status": "x"}
	out := filterByScope(bindings, "status", bizCtx)
	if len(out) != 3 {
		t.Fatalf("got %d, want 3", len(out))
	}
	if out[0].ID != "high" {
		t.Errorf("first = %s, want high", out[0].ID)
	}
	if out[1].ID != "mid" {
		t.Errorf("second = %s, want mid", out[1].ID)
	}
	if out[2].ID != "low" {
		t.Errorf("third = %s, want low", out[2].ID)
	}
}

func TestMatchScopeValue(t *testing.T) {
	bizCtx := map[string]interface{}{"status": "approved", "category": "A"}

	cases := []struct {
		name   string
		scope  string
		expect bool
	}{
		{"kv match", "status=approved", true},
		{"kv no match", "status=draft", false},
		{"multi kv all match", "status=approved,category=A", true},
		{"multi kv partial", "status=approved,category=B", false},
		{"json match", `{"status":"approved"}`, true},
		{"json no match", `{"status":"draft"}`, false},
		{"json multi match", `{"status":"approved","category":"A"}`, true},
		{"empty scope_value", "", false},
		{"malformed kv ignored", "status=approved,badpair,category=A", true},
		{"json invalid falls to kv", `{not json,status=approved`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := matchScopeValue(c.scope, bizCtx)
			if got != c.expect {
				t.Errorf("matchScopeValue(%q) = %v, want %v", c.scope, got, c.expect)
			}
		})
	}
}

func TestAllRulesMatch(t *testing.T) {
	bizCtx := map[string]interface{}{"a": "1", "b": "2", "num": 3}

	if !allRulesMatch(map[string]string{"a": "1"}, bizCtx) {
		t.Error("single match should be true")
	}
	if !allRulesMatch(map[string]string{"a": "1", "b": "2"}, bizCtx) {
		t.Error("multi match should be true")
	}
	if allRulesMatch(map[string]string{"a": "2"}, bizCtx) {
		t.Error("mismatch should be false")
	}
	if allRulesMatch(map[string]string{}, bizCtx) {
		t.Error("empty rules should be false")
	}
	// numeric value formatted via fmt.Sprintf("%v")
	if !allRulesMatch(map[string]string{"num": "3"}, bizCtx) {
		t.Error("numeric value should match string '3'")
	}
}
