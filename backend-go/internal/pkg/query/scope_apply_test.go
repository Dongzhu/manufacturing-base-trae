package query

import (
	"testing"
)

func TestScope_Priority(t *testing.T) {
	scope := Scope{BatchID: "bat-123", ProjectID: "prj-456", CorrelationID: "corr-789"}
	if scope.BatchID != "bat-123" {
		t.Errorf("BatchID should be set")
	}
	if scope.ProjectID != "prj-456" {
		t.Errorf("ProjectID should be set")
	}
	if scope.CorrelationID != "corr-789" {
		t.Errorf("CorrelationID should be set")
	}
}

func TestScope_Empty(t *testing.T) {
	scope := Scope{}
	if scope.ProjectID != "" {
		t.Error("Empty scope should have empty ProjectID")
	}
	if scope.BatchID != "" {
		t.Error("Empty scope should have empty BatchID")
	}
	if scope.CorrelationID != "" {
		t.Error("Empty scope should have empty CorrelationID")
	}
}
