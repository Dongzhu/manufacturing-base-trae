package dataio

import (
	"net/url"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestParseExportFilter_EmptyValues(t *testing.T) {
	values := url.Values{}
	f := ParseExportFilter(values)

	if f.ProjectID != "" {
		t.Errorf("ProjectID=%q, want empty", f.ProjectID)
	}
	if f.BatchID != "" {
		t.Errorf("BatchID=%q, want empty", f.BatchID)
	}
	if f.CorrelationID != "" {
		t.Errorf("CorrelationID=%q, want empty", f.CorrelationID)
	}
	if f.Status != "" {
		t.Errorf("Status=%q, want empty", f.Status)
	}
	if f.InspectionType != "" {
		t.Errorf("InspectionType=%q, want empty", f.InspectionType)
	}
	if f.Result != "" {
		t.Errorf("Result=%q, want empty", f.Result)
	}
	if len(f.IDs) != 0 {
		t.Errorf("IDs len=%d, want 0", len(f.IDs))
	}
}

func TestParseExportFilter_SingleFields(t *testing.T) {
	values := url.Values{}
	values.Set("project_id", "proj-123")
	values.Set("batch_id", "batch-456")
	values.Set("correlation_id", "corr-789")
	values.Set("status", "approved")
	values.Set("inspection_type", "iqc")
	values.Set("result", "pass")

	f := ParseExportFilter(values)

	if f.ProjectID != "proj-123" {
		t.Errorf("ProjectID=%q, want 'proj-123'", f.ProjectID)
	}
	if f.BatchID != "batch-456" {
		t.Errorf("BatchID=%q, want 'batch-456'", f.BatchID)
	}
	if f.CorrelationID != "corr-789" {
		t.Errorf("CorrelationID=%q, want 'corr-789'", f.CorrelationID)
	}
	if f.Status != "approved" {
		t.Errorf("Status=%q, want 'approved'", f.Status)
	}
	if f.InspectionType != "iqc" {
		t.Errorf("InspectionType=%q, want 'iqc'", f.InspectionType)
	}
	if f.Result != "pass" {
		t.Errorf("Result=%q, want 'pass'", f.Result)
	}
}

func TestParseExportFilter_TrimsWhitespace(t *testing.T) {
	values := url.Values{}
	values.Set("project_id", "  proj-123  ")
	values.Set("status", "  approved  ")

	f := ParseExportFilter(values)

	if f.ProjectID != "proj-123" {
		t.Errorf("ProjectID=%q, want 'proj-123' (trimmed)", f.ProjectID)
	}
	if f.Status != "approved" {
		t.Errorf("Status=%q, want 'approved' (trimmed)", f.Status)
	}
}

func TestParseExportFilter_IDs_Single(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "id-1")

	f := ParseExportFilter(values)

	if len(f.IDs) != 1 {
		t.Fatalf("IDs len=%d, want 1", len(f.IDs))
	}
	if f.IDs[0] != model.ID("id-1") {
		t.Errorf("IDs[0]=%q, want 'id-1'", f.IDs[0])
	}
}

func TestParseExportFilter_IDs_Multiple(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "id-1,id-2,id-3")

	f := ParseExportFilter(values)

	if len(f.IDs) != 3 {
		t.Fatalf("IDs len=%d, want 3", len(f.IDs))
	}
	expected := []model.ID{"id-1", "id-2", "id-3"}
	for i, id := range expected {
		if f.IDs[i] != id {
			t.Errorf("IDs[%d]=%q, want %q", i, f.IDs[i], id)
		}
	}
}

func TestParseExportFilter_IDs_WithSpaces(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "  id-1 , id-2 , id-3  ")

	f := ParseExportFilter(values)

	if len(f.IDs) != 3 {
		t.Fatalf("IDs len=%d, want 3", len(f.IDs))
	}
	expected := []model.ID{"id-1", "id-2", "id-3"}
	for i, id := range expected {
		if f.IDs[i] != id {
			t.Errorf("IDs[%d]=%q, want %q", i, f.IDs[i], id)
		}
	}
}

func TestParseExportFilter_IDs_EmptyParts(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "id-1,,id-2,,,id-3,")

	f := ParseExportFilter(values)

	if len(f.IDs) != 3 {
		t.Fatalf("IDs len=%d, want 3 (empty parts skipped)", len(f.IDs))
	}
}

func TestParseExportFilter_IDs_EmptyString(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "")

	f := ParseExportFilter(values)

	if len(f.IDs) != 0 {
		t.Errorf("IDs len=%d, want 0 for empty ids param", len(f.IDs))
	}
}

func TestParseExportFilter_IDs_OnlyCommas(t *testing.T) {
	values := url.Values{}
	values.Set("ids", ",,,")

	f := ParseExportFilter(values)

	if len(f.IDs) != 0 {
		t.Errorf("IDs len=%d, want 0 for commas-only", len(f.IDs))
	}
}

func TestParseExportFilter_IDs_WhitespaceOnly(t *testing.T) {
	values := url.Values{}
	values.Set("ids", "   ")

	f := ParseExportFilter(values)

	if len(f.IDs) != 0 {
		t.Errorf("IDs len=%d, want 0 for whitespace-only ids", len(f.IDs))
	}
}

func TestExportFilter_scoped(t *testing.T) {
	tests := []struct {
		name   string
		filter ExportFilter
		want   bool
	}{
		{
			name:   "empty filter not scoped",
			filter: ExportFilter{},
			want:   false,
		},
		{
			name:   "with project_id is scoped",
			filter: ExportFilter{ProjectID: "p1"},
			want:   true,
		},
		{
			name:   "with batch_id is scoped",
			filter: ExportFilter{BatchID: "b1"},
			want:   true,
		},
		{
			name:   "with correlation_id is scoped",
			filter: ExportFilter{CorrelationID: "c1"},
			want:   true,
		},
		{
			name:   "with status is scoped",
			filter: ExportFilter{Status: "draft"},
			want:   true,
		},
		{
			name:   "with inspection_type is scoped",
			filter: ExportFilter{InspectionType: "iqc"},
			want:   true,
		},
		{
			name:   "with result is scoped",
			filter: ExportFilter{Result: "pass"},
			want:   true,
		},
		{
			name:   "with ids is scoped",
			filter: ExportFilter{IDs: []model.ID{"id1"}},
			want:   true,
		},
		{
			name:   "multiple fields is scoped",
			filter: ExportFilter{ProjectID: "p1", Status: "approved"},
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.scoped(); got != tt.want {
				t.Errorf("scoped() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApplyScope_NoFilters(t *testing.T) {
	f := ExportFilter{}
	db := applyScope(nil, f, true, true, true)
	if db != nil {
		t.Error("applyScope with no filters should return db unchanged")
	}
}
