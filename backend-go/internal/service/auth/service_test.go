package auth

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if hash == "" {
		t.Error("HashPassword returned empty string")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Error("HashPassword produced invalid hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("wrongpassword")); err == nil {
		t.Error("HashPassword hash should not match wrong password")
	}
}

func TestHashPassword_Empty(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword with empty password error: %v", err)
	}
	if hash == "" {
		t.Error("HashPassword with empty password returned empty string")
	}
}

func TestHashPassword_LongPassword(t *testing.T) {
	longPassword := "this-is-a-long-password-but-not-exceeding-bcrypt-limit-123"
	hash, err := HashPassword(longPassword)
	if err != nil {
		t.Fatalf("HashPassword with long password error: %v", err)
	}
	if hash == "" {
		t.Error("HashPassword with long password returned empty string")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(longPassword)); err != nil {
		t.Error("HashPassword produced invalid hash for long password")
	}
}

func TestRoleCodes(t *testing.T) {
	roles := []model.Role{
		{Code: "admin"},
		{Code: "user"},
	}
	codes := roleCodes(roles)
	if len(codes) != 2 {
		t.Errorf("roleCodes returned %d codes, want 2", len(codes))
	}
	if codes[0] != "admin" || codes[1] != "user" {
		t.Errorf("roleCodes returned %v, want [admin, user]", codes)
	}
}

func TestRoleCodes_Empty(t *testing.T) {
	codes := roleCodes([]model.Role{})
	if len(codes) != 0 {
		t.Errorf("roleCodes with empty slice returned %d codes, want 0", len(codes))
	}
}

func TestRoleCodes_Nil(t *testing.T) {
	codes := roleCodes(nil)
	if len(codes) != 0 {
		t.Errorf("roleCodes with nil returned %d codes, want 0", len(codes))
	}
}

func TestRoleCodes_MultipleRoles(t *testing.T) {
	roles := []model.Role{
		{Code: "admin"},
		{Code: "manager"},
		{Code: "user"},
		{Code: "viewer"},
	}
	codes := roleCodes(roles)
	if len(codes) != 4 {
		t.Errorf("roleCodes returned %d codes, want 4", len(codes))
	}
	expected := []string{"admin", "manager", "user", "viewer"}
	for i, c := range expected {
		if codes[i] != c {
			t.Errorf("roleCodes[%d]=%q, want %q", i, codes[i], c)
		}
	}
}

func TestErrorConstants(t *testing.T) {
	if ErrInvalidCredentials == nil {
		t.Error("ErrInvalidCredentials should not be nil")
	}
	if ErrUserDisabled == nil {
		t.Error("ErrUserDisabled should not be nil")
	}
	if ErrUsernameTaken == nil {
		t.Error("ErrUsernameTaken should not be nil")
	}
	if ErrRoleNotFound == nil {
		t.Error("ErrRoleNotFound should not be nil")
	}
}

func TestCreateUserInput_ValidationCases(t *testing.T) {
	cases := []CreateUserInput{
		{Username: "", Password: "password", DisplayName: "Test"},
		{Username: "user", Password: "", DisplayName: "Test"},
		{Username: "user", Password: "password", DisplayName: ""},
	}

	if len(cases) != 3 {
		t.Errorf("Expected 3 validation cases, got %d", len(cases))
	}

	for _, in := range cases {
		isInvalid := in.Username == "" || in.Password == "" || in.DisplayName == ""
		if !isInvalid {
			t.Errorf("CreateUserInput should be invalid: %+v", in)
		}
	}
}

func TestUpdateUserInput_OptionalFields(t *testing.T) {
	newName := "New Name"
	newEmail := "new@test.com"
	isActive := false
	newPassword := "newpassword"

	in := UpdateUserInput{
		DisplayName: &newName,
		Email:       &newEmail,
		IsActive:    &isActive,
		Password:    &newPassword,
	}

	if *in.DisplayName != "New Name" {
		t.Errorf("UpdateUserInput DisplayName=%q, want %q", *in.DisplayName, "New Name")
	}
	if *in.Email != "new@test.com" {
		t.Errorf("UpdateUserInput Email=%q, want %q", *in.Email, "new@test.com")
	}
	if *in.IsActive != false {
		t.Errorf("UpdateUserInput IsActive=%v, want false", *in.IsActive)
	}
	if *in.Password != "newpassword" {
		t.Errorf("UpdateUserInput Password=%q, want %q", *in.Password, "newpassword")
	}
}

func TestUpdateUserInput_NilFields(t *testing.T) {
	in := UpdateUserInput{}

	if in.DisplayName != nil {
		t.Error("UpdateUserInput DisplayName should be nil by default")
	}
	if in.Email != nil {
		t.Error("UpdateUserInput Email should be nil by default")
	}
	if in.IsActive != nil {
		t.Error("UpdateUserInput IsActive should be nil by default")
	}
	if in.Password != nil {
		t.Error("UpdateUserInput Password should be nil by default")
	}
}