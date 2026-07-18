package query

import "testing"

func TestScopeFromQuery(t *testing.T) {
	cases := []struct {
		projectID     string
		batchID       string
		correlationID string
		wantProjectID     string
		wantBatchID       string
		wantCorrelationID string
	}{
		{"prj-1", "bat-1", "corr-1", "prj-1", "bat-1", "corr-1"},
		{"", "", "", "", "", ""},
		{"prj-only", "", "", "prj-only", "", ""},
		{"", "bat-only", "", "", "bat-only", ""},
	}

	for _, tc := range cases {
		s := ScopeFromQuery(tc.projectID, tc.batchID, tc.correlationID)
		if s.ProjectID != tc.wantProjectID {
			t.Errorf("ScopeFromQuery ProjectID=%q, want %q", s.ProjectID, tc.wantProjectID)
		}
		if s.BatchID != tc.wantBatchID {
			t.Errorf("ScopeFromQuery BatchID=%q, want %q", s.BatchID, tc.wantBatchID)
		}
		if s.CorrelationID != tc.wantCorrelationID {
			t.Errorf("ScopeFromQuery CorrelationID=%q, want %q", s.CorrelationID, tc.wantCorrelationID)
		}
	}
}

func TestNormalizePage(t *testing.T) {
	cases := []struct {
		page     int
		pageSize int
		wantPage int
		wantSize int
	}{
		{1, 20, 1, 20},
		{0, 20, 1, 20},
		{-1, 20, 1, 20},
		{5, 0, 5, 20},
		{5, -1, 5, 20},
		{5, 200, 5, 20},
		{5, 150, 5, 20},
		{10, 100, 10, 100},
	}

	for _, tc := range cases {
		q := &Page{Page: tc.page, PageSize: tc.pageSize}
		NormalizePage(q)
		if q.Page != tc.wantPage {
			t.Errorf("NormalizePage Page=%d, want %d", q.Page, tc.wantPage)
		}
		if q.PageSize != tc.wantSize {
			t.Errorf("NormalizePage PageSize=%d, want %d", q.PageSize, tc.wantSize)
		}
	}
}