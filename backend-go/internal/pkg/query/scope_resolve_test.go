package query

import (
	"context"
	"testing"
)

func TestResolveScope_TrimsWhitespace(t *testing.T) {
	ctx := context.Background()
	
	result := ResolveScope(ctx, nil, "  prj-1  ", "  CODE  ", "  bat-1  ", "  corr-1  ")
	
	if result.ProjectID != "prj-1" {
		t.Errorf("ResolveScope should trim projectID whitespace")
	}
	if result.BatchID != "bat-1" {
		t.Errorf("ResolveScope should trim batchID whitespace")
	}
	if result.CorrelationID != "corr-1" {
		t.Errorf("ResolveScope should trim correlationID whitespace")
	}
}

func TestResolveScope_EmptyProjectCode(t *testing.T) {
	ctx := context.Background()

	result := ResolveScope(ctx, nil, "", "", "", "")
	
	if result.ProjectID != "" {
		t.Errorf("ResolveScope with empty inputs should return empty ProjectID")
	}
	if result.BatchID != "" {
		t.Errorf("ResolveScope with empty inputs should return empty BatchID")
	}
	if result.CorrelationID != "" {
		t.Errorf("ResolveScope with empty inputs should return empty CorrelationID")
	}
}

func TestResolveScope_NilDB(t *testing.T) {
	ctx := context.Background()
	
	result := ResolveScope(ctx, nil, "", "SOME_CODE", "", "")
	
	if result.ProjectID != "" {
		t.Errorf("ResolveScope with nil DB and projectCode should not set ProjectID")
	}
}

func TestScopeFromCtx_EmptyParams(t *testing.T) {
	ctx := context.Background()
	
	get := func(key string) string { return "" }
	result := ScopeFromCtx(ctx, nil, get)
	
	if result.ProjectID != "" {
		t.Errorf("ScopeFromCtx with empty params should return empty ProjectID")
	}
	if result.BatchID != "" {
		t.Errorf("ScopeFromCtx with empty params should return empty BatchID")
	}
	if result.CorrelationID != "" {
		t.Errorf("ScopeFromCtx with empty params should return empty CorrelationID")
	}
}

func TestScopeFromCtx_AllParams(t *testing.T) {
	ctx := context.Background()
	
	get := func(key string) string {
		switch key {
		case "project_id":
			return "prj-123"
		case "project_code":
			return "CODE-456"
		case "batch_id":
			return "bat-789"
		case "correlation_id":
			return "corr-abc"
		}
		return ""
	}
	result := ScopeFromCtx(ctx, nil, get)
	
	if result.ProjectID != "prj-123" {
		t.Errorf("ScopeFromCtx ProjectID=%q, want %q", result.ProjectID, "prj-123")
	}
	if result.BatchID != "bat-789" {
		t.Errorf("ScopeFromCtx BatchID=%q, want %q", result.BatchID, "bat-789")
	}
	if result.CorrelationID != "corr-abc" {
		t.Errorf("ScopeFromCtx CorrelationID=%q, want %q", result.CorrelationID, "corr-abc")
	}
}

func TestScopeFromCtx_PriorityProjectIDOverProjectCode(t *testing.T) {
	ctx := context.Background()
	
	get := func(key string) string {
		switch key {
		case "project_id":
			return "prj-direct"
		case "project_code":
			return "code-from-lookup"
		}
		return ""
	}
	result := ScopeFromCtx(ctx, nil, get)
	
	if result.ProjectID != "prj-direct" {
		t.Errorf("ScopeFromCtx should prioritize project_id over project_code")
	}
}
