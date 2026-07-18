package project

import "testing"

func TestComputeProjectStage(t *testing.T) {
	if got := ComputeProjectStage(nil); got != "procurement" {
		t.Fatalf("empty -> procurement, got %s", got)
	}
	stages := []string{"procurement", "quality", "shipping"}
	if got := ComputeProjectStage(stages); got != "shipping" {
		t.Fatalf("expected shipping, got %s", got)
	}
}

func TestComputeProjectStage_EmptyStrings(t *testing.T) {
	stages := []string{"procurement", "", "shipping"}
	if got := ComputeProjectStage(stages); got != "shipping" {
		t.Fatalf("expected shipping, got %s", got)
	}
}

func TestComputeProjectStage_UnknownStage(t *testing.T) {
	stages := []string{"procurement", "unknown_stage", "shipping"}
	if got := ComputeProjectStage(stages); got != "shipping" {
		t.Fatalf("expected shipping, got %s", got)
	}
}

func TestDeriveProjectStatus(t *testing.T) {
	cases := map[string]string{
		"procurement": "planning",
		"production":  "executing",
		"shipping":    "delivering",
		"assets":      "completed",
	}
	for stage, want := range cases {
		if got := DeriveProjectStatus(stage); got != want {
			t.Fatalf("%s -> want %s got %s", stage, want, got)
		}
	}
}

func TestDeriveProjectStatus_AllStages(t *testing.T) {
	cases := map[string]string{
		"procurement":      "planning",
		"quality_incoming": "executing",
		"production":       "executing",
		"quality_final":     "executing",
		"outbound":         "executing",
		"shipping":         "delivering",
		"installation":     "delivering",
		"acceptance":       "delivering",
		"delivery-receipt": "delivering",
		"assets":           "completed",
		"rejected":         "planning", // rejected has order=0, gets normalized to 1 (planning)
	}
	for stage, want := range cases {
		if got := DeriveProjectStatus(stage); got != want {
			t.Errorf("DeriveProjectStatus(%s) = %s, want %s", stage, got, want)
		}
	}
}

func TestCanAdvanceStage(t *testing.T) {
	cases := []struct {
		from, to string
		want      bool
	}{
		{"procurement", "quality_incoming", true},
		{"quality_incoming", "production", true},
		{"quality_incoming", "outbound", true},
		{"quality_incoming", "rejected", true},
		{"production", "quality_final", true},
		{"quality_final", "outbound", true},
		{"quality_final", "rejected", true},
		{"outbound", "shipping", true},
		{"shipping", "installation", true},
		{"installation", "acceptance", true},
		{"acceptance", "delivery-receipt", true},
		{"delivery-receipt", "assets", true},
		{"assets", "procurement", false},
		{"procurement", "production", false},
		{"production", "outbound", false},
		{"unknown_stage", "production", false},
		{"procurement", "unknown_stage", false},
	}
	for _, tc := range cases {
		if got := CanAdvanceStage(tc.from, tc.to); got != tc.want {
			t.Errorf("CanAdvanceStage(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestGetNextStage(t *testing.T) {
	cases := []struct {
		current string
		want    string
	}{
		{"procurement", "quality_incoming"},
		{"quality_incoming", "production"},
		{"production", "quality_final"},
		{"quality_final", "outbound"},
		{"outbound", "shipping"},
		{"shipping", "installation"},
		{"installation", "acceptance"},
		{"acceptance", "delivery-receipt"},
		{"delivery-receipt", "assets"},
		{"assets", ""},
		{"rejected", ""},
	}
	for _, tc := range cases {
		if got := GetNextStage(tc.current); got != tc.want {
			t.Errorf("GetNextStage(%s) = %s, want %s", tc.current, got, tc.want)
		}
	}
}

func TestStageProgress(t *testing.T) {
	cases := []struct {
		stage string
		want  int
	}{
		{"procurement", 10},
		{"quality_incoming", 20},
		{"production", 30},
		{"quality_final", 40},
		{"outbound", 50},
		{"shipping", 60},
		{"installation", 70},
		{"acceptance", 80},
		{"delivery-receipt", 90},
		{"assets", 100},
		{"unknown", 0},
	}
	for _, tc := range cases {
		if got := StageProgress(tc.stage); got != tc.want {
			t.Errorf("StageProgress(%s) = %d, want %d", tc.stage, got, tc.want)
		}
	}
}

func TestSyncProjectStage(t *testing.T) {
	var status, currentStage string

	SyncProjectStage(&status, &currentStage, nil)
	if currentStage != "procurement" {
		t.Errorf("SyncProjectStage with nil should set currentStage to procurement, got %s", currentStage)
	}
	if status != "planning" {
		t.Errorf("SyncProjectStage with nil should set status to planning, got %s", status)
	}

	SyncProjectStage(&status, &currentStage, []string{"production"})
	if currentStage != "production" {
		t.Errorf("SyncProjectStage with stages should set currentStage to production, got %s", currentStage)
	}
	if status != "executing" {
		t.Errorf("SyncProjectStage with production should set status to executing, got %s", status)
	}

	SyncProjectStage(&status, &currentStage, []string{"shipping"})
	if currentStage != "shipping" {
		t.Errorf("SyncProjectStage with shipping should set currentStage to shipping, got %s", currentStage)
	}
	if status != "delivering" {
		t.Errorf("SyncProjectStage with shipping should set status to delivering, got %s", status)
	}
}

func TestStageOrder(t *testing.T) {
	expected := map[string]int{
		"procurement":      1,
		"quality_incoming": 2,
		"production":       3,
		"quality_final":    4,
		"outbound":         5,
		"shipping":         6,
		"installation":     7,
		"acceptance":       8,
		"delivery-receipt": 9,
		"assets":           10,
	}
	for stage, order := range expected {
		if stageOrder[stage] != order {
			t.Errorf("stageOrder[%s] = %d, want %d", stage, stageOrder[stage], order)
		}
	}
}

func TestFlowLineStartStage(t *testing.T) {
	if flowLineStartStage["standard"] != "procurement" {
		t.Errorf("flowLineStartStage[standard] = %s, want procurement", flowLineStartStage["standard"])
	}
	if flowLineStartStage["direct-ship"] != "procurement" {
		t.Errorf("flowLineStartStage[direct-ship] = %s, want procurement", flowLineStartStage["direct-ship"])
	}
	if flowLineStartStage["service-only"] != "installation" {
		t.Errorf("flowLineStartStage[service-only] = %s, want installation", flowLineStartStage["service-only"])
	}
}
