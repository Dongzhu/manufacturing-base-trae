package scope

import (
	"testing"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestIDPtrFromUUID(t *testing.T) {
	cases := []struct {
		input    *uuid.UUID
		wantNil  bool
	}{
		{nil, true},
	}

	for _, tc := range cases {
		result := model.IDPtrFromUUID(tc.input)
		if tc.wantNil && result != nil {
			t.Error("IDPtrFromUUID(nil) should return nil")
		}
	}
}

func TestNewUUID(t *testing.T) {
	id := model.NewUUID()
	if id.IsEmpty() {
		t.Error("NewUUID should return non-empty ID")
	}
}