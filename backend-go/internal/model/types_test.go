package model

import (
	"testing"

	"github.com/google/uuid"
)

func TestID_IsEmpty(t *testing.T) {
	cases := []struct {
		id    ID
		want  bool
	}{
		{"", true},
		{"0", true},
		{"null", true},
		{"abc", false},
		{"123", false},
		{"PRJ260101ab", false},
	}

	for _, tc := range cases {
		if got := tc.id.IsEmpty(); got != tc.want {
			t.Errorf("ID(%q).IsEmpty() = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestID_IsUUID(t *testing.T) {
	validUUID := uuid.New().String()
	cases := []struct {
		id    ID
		want  bool
	}{
		{ID(validUUID), true},
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"not-a-uuid", false},
		{"", false},
		{"PRJ260101ab", false},
		{"123", false},
	}

	for _, tc := range cases {
		if got := tc.id.IsUUID(); got != tc.want {
			t.Errorf("ID(%q).IsUUID() = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestID_String(t *testing.T) {
	id := ID("test-id-123")
	if got := id.String(); got != "test-id-123" {
		t.Errorf("ID.String() = %q, want %q", got, "test-id-123")
	}
}

func TestNewID(t *testing.T) {
	id := NewID("my-id")
	if id != "my-id" {
		t.Errorf("NewID() = %q, want %q", id, "my-id")
	}
}

func TestNewUUID(t *testing.T) {
	id := NewUUID()
	if id.IsEmpty() {
		t.Error("NewUUID() should return non-empty ID")
	}
	if !id.IsUUID() {
		t.Errorf("NewUUID() should return valid UUID, got %q", id)
	}
}

func TestIDFromUUID(t *testing.T) {
	u := uuid.New()
	id := IDFromUUID(u)
	if !id.IsUUID() {
		t.Error("IDFromUUID should produce valid UUID string")
	}
}

func TestIDPtrFromUUID(t *testing.T) {
	u := uuid.New()
	ptr := IDPtrFromUUID(&u)
	if ptr == nil {
		t.Fatal("IDPtrFromUUID with valid UUID should return non-nil pointer")
	}
	if !ptr.IsUUID() {
		t.Error("IDPtrFromUUID should produce valid UUID")
	}
}

func TestIDPtrFromUUID_Nil(t *testing.T) {
	ptr := IDPtrFromUUID(nil)
	if ptr != nil {
		t.Error("IDPtrFromUUID with nil should return nil")
	}
}

func TestUUIDPtrFromID(t *testing.T) {
	u := uuid.New()
	id := ID(u.String())
	ptr := UUIDPtrFromID(&id)
	if ptr == nil {
		t.Fatal("UUIDPtrFromID with valid UUID ID should return non-nil pointer")
	}
	if ptr.String() != u.String() {
		t.Errorf("UUIDPtrFromID got %q, want %q", ptr.String(), u.String())
	}
}

func TestUUIDPtrFromID_Empty(t *testing.T) {
	emptyID := ID("")
	ptr := UUIDPtrFromID(&emptyID)
	if ptr != nil {
		t.Error("UUIDPtrFromID with empty ID should return nil")
	}
}

func TestUUIDPtrFromID_NotUUID(t *testing.T) {
	nonUUIDID := ID("PRJ260101ab")
	ptr := UUIDPtrFromID(&nonUUIDID)
	if ptr != nil {
		t.Error("UUIDPtrFromID with non-UUID ID should return nil")
	}
}

func TestUUIDPtrFromID_NilID(t *testing.T) {
	ptr := UUIDPtrFromID(nil)
	if ptr != nil {
		t.Error("UUIDPtrFromID with nil ID should return nil")
	}
}

func TestUUIDFromID(t *testing.T) {
	u := uuid.New()
	id := ID(u.String())
	got := UUIDFromID(id)
	if got != u {
		t.Errorf("UUIDFromID got %v, want %v", got, u)
	}
}

func TestUUIDFromID_Empty(t *testing.T) {
	id := ID("")
	got := UUIDFromID(id)
	if got != uuid.Nil {
		t.Error("UUIDFromID with empty ID should return uuid.Nil")
	}
}

func TestUUIDFromID_NotUUID(t *testing.T) {
	id := ID("not-a-uuid")
	got := UUIDFromID(id)
	if got != uuid.Nil {
		t.Error("UUIDFromID with non-UUID ID should return uuid.Nil")
	}
}

func TestOptionalID_IsEmpty(t *testing.T) {
	validID := NewOptionalID(ID("test-123"))
	if validID.IsEmpty() {
		t.Error("Valid OptionalID should not be empty")
	}

	emptyID := EmptyOptionalID()
	if !emptyID.IsEmpty() {
		t.Error("Empty OptionalID should be empty")
	}

	invalidID := OptionalID{ID: ID("test"), Valid: false}
	if !invalidID.IsEmpty() {
		t.Error("OptionalID with Valid=false should be empty")
	}
}

func TestOptionalID_NewOptionalID(t *testing.T) {
	id := NewOptionalID(ID("test-456"))
	if id.ID != "test-456" {
		t.Errorf("NewOptionalID ID=%q, want %q", id.ID, "test-456")
	}
	if !id.Valid {
		t.Error("NewOptionalID Valid should be true")
	}
}

func TestOptionalID_EmptyOptionalID(t *testing.T) {
	id := EmptyOptionalID()
	if id.Valid {
		t.Error("EmptyOptionalID Valid should be false")
	}
	if !id.IsEmpty() {
		t.Error("EmptyOptionalID should be empty")
	}
}

func TestOptionalID_String(t *testing.T) {
	id := NewOptionalID(ID("test-789"))
	if s := id.String(); s != "test-789" {
		t.Errorf("OptionalID.String() = %q, want %q", s, "test-789")
	}

	emptyID := EmptyOptionalID()
	if s := emptyID.String(); s != "" {
		t.Errorf("EmptyOptionalID.String() = %q, want empty", s)
	}
}
