package auth

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedRoles(t, db, [2]string{"admin", "管理员"}, [2]string{"user", "普通用户"})
	jwt := jwtmgr.NewManagerWithRefresh("test-secret-key-1234567890", time.Hour, 7*24*time.Hour)
	return NewService(db, jwt, nil), db
}

func TestLogin_Success(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	ctx := context.Background()
	result, err := svc.Login(ctx, "admin", "password123", "")
	if err != nil {
		t.Fatalf("Login error: %v", err)
	}
	if result.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if result.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}
	if result.AccessToken == result.RefreshToken {
		t.Error("Access and refresh tokens should differ")
	}
	if result.ExpiresIn <= 0 {
		t.Errorf("ExpiresIn = %d, want > 0", result.ExpiresIn)
	}
	if result.User.Username != "admin" {
		t.Errorf("Username = %q, want %q", result.User.Username, "admin")
	}
	if len(result.User.Roles) != 1 || result.User.Roles[0] != "admin" {
		t.Errorf("Roles = %v, want [admin]", result.User.Roles)
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	_, err := svc.Login(context.Background(), "admin", "wrongpassword", "")
	if err != ErrInvalidCredentials {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, _ := newTestService(t)

	_, err := svc.Login(context.Background(), "nonexistent", "password", "")
	if err != ErrInvalidCredentials {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_DisabledUser(t *testing.T) {
	svc, db := newTestService(t)
	user := testutil.SeedUserWithRoles(t, db, "disabled", "password123", nil)
	db.Model(&model.User{}).Where("id = ?", user.ID).Update("is_active", false)

	_, err := svc.Login(context.Background(), "disabled", "password123", "")
	if err != ErrUserDisabled {
		t.Errorf("error = %v, want ErrUserDisabled", err)
	}
}

func TestRefresh_Success(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	result, _ := svc.Login(context.Background(), "admin", "password123", "")

	refreshed, err := svc.Refresh(context.Background(), result.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh error: %v", err)
	}
	if refreshed.AccessToken == "" {
		t.Error("Refreshed AccessToken should not be empty")
	}
	if refreshed.RefreshToken == result.RefreshToken {
		t.Error("Refresh token should be rotated")
	}
	if refreshed.User.Username != "admin" {
		t.Errorf("Username = %q, want %q", refreshed.User.Username, "admin")
	}
}

func TestRefresh_InvalidToken(t *testing.T) {
	svc, _ := newTestService(t)

	_, err := svc.Refresh(context.Background(), "invalid.token.here")
	if err != ErrInvalidRefreshToken {
		t.Errorf("error = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestRefresh_ExpiredToken(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	expiredJwt := jwtmgr.NewManagerWithRefresh("test-secret-key-1234567890", -time.Hour, -time.Hour)
	token, _ := expiredJwt.SignRefresh("some-user-id", "admin", []string{"admin"})

	_, err := svc.Refresh(context.Background(), token)
	if err != ErrInvalidRefreshToken {
		t.Errorf("error = %v, want ErrInvalidRefreshToken", err)
	}
}

func TestCreateUser_Success(t *testing.T) {
	svc, _ := newTestService(t)

	result, err := svc.CreateUser(context.Background(), CreateUserInput{
		Username:    "newuser",
		Password:    "password123",
		DisplayName: "New User",
		Email:       "new@test.com",
		Roles:       []string{"user"},
	})
	if err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	if result.Username != "newuser" {
		t.Errorf("Username = %q, want %q", result.Username, "newuser")
	}
	if result.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if !result.IsActive {
		t.Error("New user should be active")
	}
	if len(result.Roles) != 1 || result.Roles[0] != "user" {
		t.Errorf("Roles = %v, want [user]", result.Roles)
	}
}

func TestCreateUser_DuplicateUsername(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "existing", "password123", nil)

	_, err := svc.CreateUser(context.Background(), CreateUserInput{
		Username:    "existing",
		Password:    "password123",
		DisplayName: "Duplicate",
	})
	if err != ErrUsernameTaken {
		t.Errorf("error = %v, want ErrUsernameTaken", err)
	}
}

func TestCreateUser_MissingFields(t *testing.T) {
	svc, _ := newTestService(t)

	cases := []struct {
		name string
		in   CreateUserInput
	}{
		{"empty username", CreateUserInput{Password: "p", DisplayName: "d"}},
		{"empty password", CreateUserInput{Username: "u", DisplayName: "d"}},
		{"empty display name", CreateUserInput{Username: "u", Password: "p"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateUser(context.Background(), tc.in)
			if err == nil {
				t.Error("expected error for missing fields")
			}
		})
	}
}

func TestCreateUser_NonexistentRole(t *testing.T) {
	svc, _ := newTestService(t)

	_, err := svc.CreateUser(context.Background(), CreateUserInput{
		Username:    "newuser",
		Password:    "password123",
		DisplayName: "New User",
		Roles:       []string{"nonexistent-role"},
	})
	if err != ErrRoleNotFound {
		t.Errorf("error = %v, want ErrRoleNotFound", err)
	}
}

func TestListUsers(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "user1", "p", []string{"admin"})
	testutil.SeedUserWithRoles(t, db, "user2", "p", []string{"user"})
	testutil.SeedUserWithRoles(t, db, "user3", "p", nil)

	users, err := svc.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	if len(users) != 3 {
		t.Errorf("users count = %d, want 3", len(users))
	}
	if users[0].Username != "user1" {
		t.Errorf("first user = %q, want %q (ordered by username)", users[0].Username, "user1")
	}
}

func TestGetUser(t *testing.T) {
	svc, db := newTestService(t)
	user := testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	result, err := svc.GetUser(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("GetUser error: %v", err)
	}
	if result.ID != user.ID {
		t.Errorf("ID = %v, want %v", result.ID, user.ID)
	}
	if result.Username != "admin" {
		t.Errorf("Username = %q, want %q", result.Username, "admin")
	}
	if len(result.Roles) != 1 || result.Roles[0] != "admin" {
		t.Errorf("Roles = %v, want [admin]", result.Roles)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	svc, _ := newTestService(t)

	_, err := svc.GetUser(context.Background(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent user")
	}
}

func TestUpdateUser(t *testing.T) {
	svc, db := newTestService(t)
	user := testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	newName := "Updated Name"
	newEmail := "updated@test.com"
	isActive := false
	result, err := svc.UpdateUser(context.Background(), user.ID, UpdateUserInput{
		DisplayName: &newName,
		Email:       &newEmail,
		IsActive:    &isActive,
	})
	if err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}
	if result.DisplayName != "Updated Name" {
		t.Errorf("DisplayName = %q, want %q", result.DisplayName, "Updated Name")
	}
	if result.Email != "updated@test.com" {
		t.Errorf("Email = %q, want %q", result.Email, "updated@test.com")
	}
	if result.IsActive {
		t.Error("IsActive should be false")
	}
}

func TestUpdateUser_ChangePassword(t *testing.T) {
	svc, db := newTestService(t)
	user := testutil.SeedUserWithRoles(t, db, "admin", "oldpassword", []string{"admin"})

	newPassword := "newpassword456"
	_, err := svc.UpdateUser(context.Background(), user.ID, UpdateUserInput{
		Password: &newPassword,
	})
	if err != nil {
		t.Fatalf("UpdateUser password error: %v", err)
	}

	_, err = svc.Login(context.Background(), "admin", "oldpassword", "")
	if err != ErrInvalidCredentials {
		t.Errorf("old password should fail: error = %v, want ErrInvalidCredentials", err)
	}

	_, err = svc.Login(context.Background(), "admin", "newpassword456", "")
	if err != nil {
		t.Errorf("login with new password error: %v", err)
	}
}

func TestUpdateUser_ChangeRoles(t *testing.T) {
	svc, db := newTestService(t)
	user := testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	result, err := svc.UpdateUser(context.Background(), user.ID, UpdateUserInput{
		Roles: []string{"user"},
	})
	if err != nil {
		t.Fatalf("UpdateUser roles error: %v", err)
	}
	if len(result.Roles) != 1 || result.Roles[0] != "user" {
		t.Errorf("Roles = %v, want [user]", result.Roles)
	}
}

func TestListRoles(t *testing.T) {
	svc, _ := newTestService(t)

	roles, err := svc.ListRoles(context.Background())
	if err != nil {
		t.Fatalf("ListRoles error: %v", err)
	}
	if len(roles) != 2 {
		t.Errorf("roles count = %d, want 2", len(roles))
	}
	if roles[0].Code != "admin" {
		t.Errorf("first role code = %q, want %q (ordered)", roles[0].Code, "admin")
	}
}

func TestLoadPermissions(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedPermissions(t, db, "admin",
		[3]string{"system:admin", "系统管理", "system"},
		[3]string{"users:read", "查看用户", "users"},
	)
	user := testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	perms, err := svc.LoadPermissionsForUser(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("LoadPermissionsForUser error: %v", err)
	}
	if len(perms) != 2 {
		t.Errorf("perms count = %d, want 2", len(perms))
	}
}

func TestLogin_UpdatesLastLoginAt(t *testing.T) {
	svc, db := newTestService(t)
	testutil.SeedUserWithRoles(t, db, "admin", "password123", []string{"admin"})

	_, err := svc.Login(context.Background(), "admin", "password123", "")
	if err != nil {
		t.Fatalf("Login error: %v", err)
	}

	var user model.User
	db.First(&user, "username = ?", "admin")
	if user.LastLoginAt == nil {
		t.Error("LastLoginAt should be set after login")
	}
}
