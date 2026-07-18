package production

import "testing"

func TestCanTransition(t *testing.T) {
	allowed := []struct {
		from, to string
	}{
		{"planned", "released"},
		{"planned", "cancelled"},
		{"released", "in_progress"},
		{"released", "cancelled"},
		{"in_progress", "quality_check"},
		{"in_progress", "paused"},
		{"in_progress", "cancelled"},
		{"paused", "in_progress"},
		{"paused", "cancelled"},
		{"quality_check", "completed"},
		{"quality_check", "in_progress"},
		{"completed", "closed"},
	}
	for _, tc := range allowed {
		if !CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be allowed", tc.from, tc.to)
		}
	}

	denied := []struct {
		from, to string
	}{
		{"planned", "in_progress"},
		{"planned", "completed"},
		{"released", "quality_check"},
		{"in_progress", "released"},
		{"paused", "quality_check"},
		{"quality_check", "released"},
		{"completed", "in_progress"},
		{"completed", "cancelled"},
		{"closed", "draft"},
		{"unknown", "planned"},
	}
	for _, tc := range denied {
		if CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be denied", tc.from, tc.to)
		}
	}
}

func TestCanTransition_ClosedState(t *testing.T) {
	if CanTransition("closed", "in_progress") {
		t.Fatal("closed should have no outgoing transitions")
	}
}

func TestActionToStatus(t *testing.T) {
	cases := []struct {
		action     string
		wantStatus string
		wantOk     bool
	}{
		{"release", "released", true},
		{"start", "in_progress", true},
		{"pause", "paused", true},
		{"resume", "in_progress", true},
		{"inspect", "quality_check", true},
		{"complete", "completed", true},
		{"close", "closed", true},
		{"cancel", "cancelled", true},
		{"unknown", "", false},
		{"", "", false},
	}

	for _, tc := range cases {
		s, ok := ActionToStatus(tc.action)
		if ok != tc.wantOk {
			t.Errorf("ActionToStatus(%q) ok=%v, want %v", tc.action, ok, tc.wantOk)
		}
		if s != tc.wantStatus {
			t.Errorf("ActionToStatus(%q) status=%q, want %q", tc.action, s, tc.wantStatus)
		}
	}
}

func TestActionToStatus_Resume(t *testing.T) {
	s, ok := ActionToStatus("resume")
	if !ok || s != "in_progress" {
		t.Fatalf("expected in_progress, got %s", s)
	}
}

func TestActionToStatus_Inspect(t *testing.T) {
	s, ok := ActionToStatus("inspect")
	if !ok || s != "quality_check" {
		t.Fatalf("expected quality_check, got %s", s)
	}
}