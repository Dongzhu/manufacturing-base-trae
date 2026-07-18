package purchase

import "testing"

func TestCanTransition(t *testing.T) {
	if !CanTransition("draft", "submitted") {
		t.Fatal("draft -> submitted should be allowed")
	}
	if CanTransition("draft", "approved") {
		t.Fatal("draft -> approved should be denied")
	}
	if !CanTransition("submitted", "approved") {
		t.Fatal("submitted -> approved should be allowed")
	}
}

func TestActionToStatus(t *testing.T) {
	s, ok := ActionToStatus("submit")
	if !ok || s != "submitted" {
		t.Fatalf("expected submitted, got %s", s)
	}
}
