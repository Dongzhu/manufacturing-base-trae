package contract

import "testing"

func TestCanTransition(t *testing.T) {
	allowed := []struct {
		from, to string
	}{
		{"draft", "pending"},
		{"draft", "terminated"},
		{"pending", "signed"},
		{"pending", "signing"},
		{"pending", "terminated"},
		{"signing", "signed"},
		{"signing", "terminated"},
		{"signed", "executing"},
		{"signed", "terminated"},
		{"executing", "completed"},
		{"executing", "terminated"},
	}
	for _, tc := range allowed {
		if !CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be allowed", tc.from, tc.to)
		}
	}

	denied := []struct {
		from, to string
	}{
		{"draft", "signed"},
		{"draft", "executing"},
		{"pending", "completed"},
		{"signing", "executing"},
		{"signed", "pending"},
		{"executing", "signed"},
		{"completed", "draft"},
		{"completed", "pending"},
		{"terminated", "draft"},
		{"completed", "terminated"},
		{"unknown", "draft"},
	}
	for _, tc := range denied {
		if CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be denied", tc.from, tc.to)
		}
	}
}

func TestCanTransition_FinalStates(t *testing.T) {
	if CanTransition("completed", "pending") {
		t.Fatal("completed should have no outgoing transitions")
	}
	if CanTransition("terminated", "pending") {
		t.Fatal("terminated should have no outgoing transitions")
	}
}

func TestActionToStatus(t *testing.T) {
	cases := []struct {
		action     string
		wantStatus string
		wantOk     bool
	}{
		{"submit", "pending", true},
		{"sign", "signed", true},
		{"execute", "executing", true},
		{"complete", "completed", true},
		{"terminate", "terminated", true},
		{"start_sign", "signing", true},
		{"finish_sign", "signed", true},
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

func TestActionToStatus_ElectronicSigning(t *testing.T) {
	s, ok := ActionToStatus("start_sign")
	if !ok || s != "signing" {
		t.Fatalf("expected signing, got %s", s)
	}

	s, ok = ActionToStatus("finish_sign")
	if !ok || s != "signed" {
		t.Fatalf("expected signed, got %s", s)
	}
}