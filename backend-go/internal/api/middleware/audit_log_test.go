package middleware

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestIsAuditableMethod(t *testing.T) {
	tests := []struct {
		method string
		want   bool
	}{
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"GET", false},
		{"HEAD", false},
		{"OPTIONS", false},
		{"TRACE", false},
		{"CONNECT", false},
		{"post", false}, // case sensitive, should be uppercase
	}

	for _, tc := range tests {
		got := isAuditableMethod(tc.method)
		if got != tc.want {
			t.Errorf("isAuditableMethod(%q) = %v, want %v", tc.method, got, tc.want)
		}
	}
}

func TestAuditLog_InferAction_Post(t *testing.T) {
	a := &AuditLog{}

	tests := []struct {
		path string
		want string
	}{
		{"/api/v1/users", "create"},
		{"/api/v1/users/123", "create"},
	}

	for _, tc := range tests {
		got := a.inferAction("POST", tc.path)
		if got != tc.want {
			t.Errorf("inferAction(POST, %q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestAuditLog_InferAction_Put(t *testing.T) {
	a := &AuditLog{}

	got := a.inferAction("PUT", "/api/v1/users/123")
	if got != model.AuditActionUpdate {
		t.Errorf("inferAction(PUT) = %q, want %q", got, model.AuditActionUpdate)
	}
}

func TestAuditLog_InferAction_Patch(t *testing.T) {
	a := &AuditLog{}

	got := a.inferAction("PATCH", "/api/v1/users/123")
	if got != model.AuditActionUpdate {
		t.Errorf("inferAction(PATCH) = %q, want %q", got, model.AuditActionUpdate)
	}
}

func TestAuditLog_InferAction_Delete(t *testing.T) {
	a := &AuditLog{}

	got := a.inferAction("DELETE", "/api/v1/users/123")
	if got != model.AuditActionDelete {
		t.Errorf("inferAction(DELETE) = %q, want %q", got, model.AuditActionDelete)
	}
}

func TestAuditLog_InferAction_Get(t *testing.T) {
	a := &AuditLog{}

	got := a.inferAction("GET", "/api/v1/users")
	if got != "" {
		t.Errorf("inferAction(GET) = %q, want empty string", got)
	}
}

func TestAuditLog_InferAction_SpecialPaths(t *testing.T) {
	a := &AuditLog{}

	tests := []struct {
		path   string
		action string
	}{
		{"/api/v1/users/import", model.AuditActionImport},
		{"/api/v1/users/export", model.AuditActionExport},
		{"/api/v1/users/rollback", model.AuditActionRollback},
		{"/api/v1/users/commit", model.AuditActionCommit},
		{"/api/v1/users/restore", "restore"},
	}

	for _, tc := range tests {
		got := a.inferAction("POST", tc.path)
		if got != tc.action {
			t.Errorf("inferAction(POST, %q) = %q, want %q", tc.path, got, tc.action)
		}
	}
}

func TestAuditLog_InferAction_CaseInsensitive(t *testing.T) {
	a := &AuditLog{}

	tests := []struct {
		method string
		path   string
		want   string
	}{
		{"post", "/api/v1/users", "create"},
		{"put", "/api/v1/users/123", model.AuditActionUpdate},
		{"delete", "/api/v1/users/123", model.AuditActionDelete},
		{"post", "/api/v1/users/IMPORT", model.AuditActionImport},
	}

	for _, tc := range tests {
		got := a.inferAction(tc.method, tc.path)
		if got != tc.want {
			t.Errorf("inferAction(%s, %q) = %q, want %q", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestAuditLogConfig(t *testing.T) {
	cfg := AuditLogConfig{
		SkippedPathPrefixes: []string{"/health"},
		SkippedMethods:     []string{"GET"},
		MaxBodyCapture:      4096,
		ResourceExtractor:   nil,
	}

	if len(cfg.SkippedPathPrefixes) != 1 {
		t.Errorf("Expected 1 skipped path prefix, got %d", len(cfg.SkippedPathPrefixes))
	}
	if len(cfg.SkippedMethods) != 1 {
		t.Errorf("Expected 1 skipped method, got %d", len(cfg.SkippedMethods))
	}
	if cfg.MaxBodyCapture != 4096 {
		t.Errorf("Expected MaxBodyCapture 4096, got %d", cfg.MaxBodyCapture)
	}
}
