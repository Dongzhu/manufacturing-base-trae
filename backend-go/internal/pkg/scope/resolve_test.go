package scope

import (
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestResolved_ZeroValue(t *testing.T) {
	r := Resolved{}
	if !r.CorrelationID.IsEmpty() {
		t.Error("Zero Resolved should have empty CorrelationID")
	}
	if r.ProjectID != nil {
		t.Error("Zero Resolved should have nil ProjectID")
	}
	if r.BatchID != nil {
		t.Error("Zero Resolved should have nil BatchID")
	}
}

func TestResolved_WithValues(t *testing.T) {
	projectID := model.NewID("prj-123")
	batchID := model.NewID("bat-456")
	correlationID := model.NewUUID()

	r := Resolved{
		CorrelationID: correlationID,
		ProjectID:     &projectID,
		BatchID:       &batchID,
	}

	if r.CorrelationID != correlationID {
		t.Errorf("CorrelationID mismatch")
	}
	if r.ProjectID == nil || *r.ProjectID != projectID {
		t.Errorf("ProjectID mismatch")
	}
	if r.BatchID == nil || *r.BatchID != batchID {
		t.Errorf("BatchID mismatch")
	}
}

func TestErrNotFound(t *testing.T) {
	if ErrNotFound == nil {
		t.Error("ErrNotFound should not be nil")
	}
	if ErrNotFound.Error() == "" {
		t.Error("ErrNotFound should have error message")
	}
	if ErrNotFound.Error() != "项目或批次不存在" {
		t.Errorf("ErrNotFound message = %q, want %q", ErrNotFound.Error(), "项目或批次不存在")
	}
}

func TestResolve_ErrorsAreDistinct(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	
	if errors.Is(err1, err2) {
		t.Error("Different errors should not be Is")
	}
}

func TestIDPtr_Empty(t *testing.T) {
	id := model.NewID("")
	if !id.IsEmpty() {
		t.Error("Empty ID should be empty")
	}
}

func TestIDPtr_NotEmpty(t *testing.T) {
	id := model.NewID("PRJ260101ab")
	if id.IsEmpty() {
		t.Error("Non-empty ID should not be empty")
	}
}
