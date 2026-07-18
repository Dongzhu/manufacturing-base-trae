package settings

import (
	"context"
	"strings"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db), db
}

func TestEnsureDefaults_CreatesAllRegistryEntries(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	if err := svc.EnsureDefaults(ctx); err != nil {
		t.Fatalf("EnsureDefaults error: %v", err)
	}

	var count int64
	db.Model(&model.SystemSetting{}).Count(&count)
	if int(count) != len(Registry) {
		t.Errorf("created %d settings, want %d", count, len(Registry))
	}
}

func TestEnsureDefaults_Idempotent(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	if err := svc.EnsureDefaults(ctx); err != nil {
		t.Fatalf("first EnsureDefaults: %v", err)
	}
	if err := svc.EnsureDefaults(ctx); err != nil {
		t.Fatalf("second EnsureDefaults: %v", err)
	}
}

func TestList_ReturnsAllSettings(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	items, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != len(Registry) {
		t.Errorf("List returned %d items, want %d", len(items), len(Registry))
	}
}

func TestUpdateBatch_StringValue(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	items, err := svc.UpdateBatch(ctx, map[string]string{
		"numbering.po_prefix": "PO-CUSTOM",
	})
	if err != nil {
		t.Fatalf("UpdateBatch error: %v", err)
	}

	var found *model.SystemSetting
	for i := range items {
		if items[i].SettingKey == "numbering.po_prefix" {
			found = &items[i]
			break
		}
	}
	if found == nil {
		t.Fatal("numbering.po_prefix not found in result")
	}
	if found.SettingValue != "PO-CUSTOM" {
		t.Errorf("po_prefix value = %q, want %q", found.SettingValue, "PO-CUSTOM")
	}
}

func TestUpdateBatch_BooleanValidation(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"notification.email_enabled": "not-a-bool",
	})
	if err == nil {
		t.Error("expected error for invalid boolean, got nil")
	}
	if !strings.Contains(err.Error(), "true/false") {
		t.Errorf("error should mention true/false, got: %v", err)
	}
}

func TestUpdateBatch_BooleanValid(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"notification.email_enabled": "TRUE",
	})
	if err != nil {
		t.Errorf("valid boolean should not error: %v", err)
	}
}

func TestUpdateBatch_NumberValidation(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"dashboard.refresh_interval": "not-a-number",
	})
	if err == nil {
		t.Error("expected error for invalid number, got nil")
	}
}

func TestUpdateBatch_NumberNegative(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"dashboard.refresh_interval": "-5",
	})
	if err == nil {
		t.Error("expected error for negative number, got nil")
	}
}

func TestUpdateBatch_NumberValid(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"dashboard.refresh_interval": "60",
	})
	if err != nil {
		t.Errorf("valid number should not error: %v", err)
	}
}

func TestUpdateBatch_UnknownKey(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.EnsureDefaults(ctx)

	_, err := svc.UpdateBatch(ctx, map[string]string{
		"unknown.key": "value",
	})
	if err == nil {
		t.Error("expected error for unknown key, got nil")
	}
}

func TestUpdateBatch_EmptyMapReturnsList(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	items, err := svc.UpdateBatch(ctx, map[string]string{})
	if err != nil {
		t.Fatalf("UpdateBatch with empty map should not error: %v", err)
	}
	if len(items) != len(Registry) {
		t.Errorf("empty UpdateBatch should return List, got %d items, want %d", len(items), len(Registry))
	}
}

func TestPrefix_ReturnsFallback(t *testing.T) {
	_, db := newTestService(t)
	ctx := context.Background()

	// Prefix queries information_schema which doesn't exist in SQLite,
	// so it should fall through to fallback
	got := Prefix(ctx, db, "numbering.po_prefix", "FALLBACK")
	if got != "FALLBACK" {
		t.Errorf("Prefix on empty DB = %q, want fallback %q", got, "FALLBACK")
	}
}

func TestPrefix_ReturnsValueWhenSet(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// EnsureDefaults inserts settings; Prefix should find setting_value column
	// (not legacy key/value) and return the default value
	svc.EnsureDefaults(ctx)

	got := Prefix(ctx, db, "numbering.po_prefix", "FALLBACK")
	if got != "PO" {
		t.Errorf("Prefix = %q, want %q", got, "PO")
	}
}
