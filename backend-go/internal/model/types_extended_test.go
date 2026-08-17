package model

import (
	"encoding/json"
	"testing"
)

func TestID_MarshalJSON(t *testing.T) {
	id := ID("test-id-123")
	data, err := json.Marshal(id)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	want := `"test-id-123"`
	if string(data) != want {
		t.Errorf("MarshalJSON = %s, want %s", data, want)
	}
}

func TestID_UnmarshalJSON(t *testing.T) {
	var id ID
	err := json.Unmarshal([]byte(`"test-id-456"`), &id)
	if err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if id != "test-id-456" {
		t.Errorf("UnmarshalJSON = %q, want %q", id, "test-id-456")
	}
}

func TestID_UnmarshalJSON_InvalidJSON(t *testing.T) {
	var id ID
	err := json.Unmarshal([]byte(`123`), &id)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestID_Value(t *testing.T) {
	tests := []struct {
		id    ID
		want  interface{}
		isNil bool
	}{
		{"test-id", "test-id", false},
		{"", nil, true},
	}

	for _, tc := range tests {
		got, err := tc.id.Value()
		if err != nil {
			t.Errorf("ID(%q).Value() error: %v", tc.id, err)
			continue
		}
		if tc.isNil {
			if got != nil {
				t.Errorf("ID(%q).Value() = %v, want nil", tc.id, got)
			}
		} else {
			if got != tc.want {
				t.Errorf("ID(%q).Value() = %v, want %v", tc.id, got, tc.want)
			}
		}
	}
}

func TestID_Scan(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    ID
		wantErr bool
	}{
		{"string", "test-string", "test-string", false},
		{"[]byte", []byte("test-byte"), "test-byte", false},
		{"nil", nil, "", false},
		{"int", 123, "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var id ID
			err := id.Scan(tc.value)
			if tc.wantErr {
				if err == nil {
					t.Error("Expected error")
				}
				return
			}
			if err != nil {
				t.Errorf("Scan(%T) error: %v", tc.value, err)
				return
			}
			if id != tc.want {
				t.Errorf("Scan(%T) = %q, want %q", tc.value, id, tc.want)
			}
		})
	}
}

func TestOptionalID_Scan(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		wantID  ID
		wantValid bool
		wantErr bool
	}{
		{"string", "test-string", "test-string", true, false},
		{"[]byte", []byte("test-byte"), "test-byte", true, false},
		{"nil", nil, "", false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var id OptionalID
			err := id.Scan(tc.value)
			if tc.wantErr {
				if err == nil {
					t.Error("Expected error")
				}
				return
			}
			if err != nil {
				t.Errorf("Scan(%T) error: %v", tc.value, err)
				return
			}
			if id.ID != tc.wantID {
				t.Errorf("Scan(%T).ID = %q, want %q", tc.value, id.ID, tc.wantID)
			}
			if id.Valid != tc.wantValid {
				t.Errorf("Scan(%T).Valid = %v, want %v", tc.value, id.Valid, tc.wantValid)
			}
		})
	}
}

func TestOptionalID_Value(t *testing.T) {
	validID := NewOptionalID(ID("valid-id"))
	got, err := validID.Value()
	if err != nil {
		t.Errorf("Valid OptionalID.Value() error: %v", err)
	}
	if got != "valid-id" {
		t.Errorf("Valid OptionalID.Value() = %v, want %s", got, "valid-id")
	}

	emptyID := EmptyOptionalID()
	got, err = emptyID.Value()
	if err != nil {
		t.Errorf("Empty OptionalID.Value() error: %v", err)
	}
	if got != nil {
		t.Errorf("Empty OptionalID.Value() = %v, want nil", got)
	}
}

func TestIDFromPtr(t *testing.T) {
	id := ID("test-id")
	ptr := &id

	got := IDFromPtr(ptr)
	if got != id {
		t.Errorf("IDFromPtr = %q, want %q", got, id)
	}

	got = IDFromPtr(nil)
	if got != "" {
		t.Errorf("IDFromPtr(nil) = %q, want empty", got)
	}
}

func TestID_IsNil(t *testing.T) {
	// Test that there's a method to check if ID is nil
	id := ID("")
	if !id.IsEmpty() {
		t.Error("Empty ID should be empty")
	}

	id = ID("test")
	if id.IsEmpty() {
		t.Error("Non-empty ID should not be empty")
	}
}

// Benchmarks
func BenchmarkID_String(b *testing.B) {
	id := ID("test-id-123")
	for i := 0; i < b.N; i++ {
		_ = id.String()
	}
}

func BenchmarkID_IsUUID(b *testing.B) {
	id := ID("550e8400-e29b-41d4-a716-446655440000")
	for i := 0; i < b.N; i++ {
		_ = id.IsUUID()
	}
}

func BenchmarkNewUUID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewUUID()
	}
}
