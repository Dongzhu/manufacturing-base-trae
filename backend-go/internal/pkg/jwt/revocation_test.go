package jwt

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func jwtTime(t time.Time) *jwt.NumericDate {
	return jwt.NewNumericDate(t)
}

func jwtParseNoneToken() (string, error) {
	claims := Claims{
		UserID:   "u",
		Username: "u",
		Roles:    []string{},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        "fake-jti",
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	return tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
}

func jwtSignEmptyType(secret string) string {
	claims := Claims{
		UserID:   "legacy",
		Username: "legacy-user",
		Roles:    []string{"user"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        "legacy-jti",
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := tok.SignedString([]byte(secret))
	return s
}

func TestNewManagerWithRefresh(t *testing.T) {
	m := NewManagerWithRefresh("test-secret", time.Hour, 7*24*time.Hour)
	if m == nil {
		t.Fatal("NewManagerWithRefresh returned nil")
	}
	if m.refreshExpire != 7*24*time.Hour {
		t.Errorf("refreshExpire=%v, want %v", m.refreshExpire, 7*24*time.Hour)
	}

	m2 := NewManagerWithRefresh("test-secret", time.Hour, 0)
	if m2.refreshExpire != 7*time.Hour {
		t.Errorf("refreshExpire (auto)=%v, want %v", m2.refreshExpire, 7*time.Hour)
	}

	m3 := NewManagerWithRefresh("test-secret", time.Hour, -1*time.Hour)
	if m3.refreshExpire != 7*time.Hour {
		t.Errorf("refreshExpire (negative)=%v, want %v", m3.refreshExpire, 7*time.Hour)
	}

	m4 := NewManagerWithRefresh("test-secret", 10*time.Hour, time.Hour)
	if m4.refreshExpire != 10*time.Hour {
		t.Errorf("refreshExpire (clamped up)=%v, want %v", m4.refreshExpire, 10*time.Hour)
	}
}

func TestExpireSeconds(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	if got := m.ExpireSeconds(); got != 3600 {
		t.Errorf("ExpireSeconds()=%d, want 3600", got)
	}

	m2 := NewManager("test-secret", 30*time.Minute)
	if got := m2.ExpireSeconds(); got != 1800 {
		t.Errorf("ExpireSeconds()=%d, want 1800", got)
	}
}

func TestSignRefresh(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	token, err := m.SignRefresh("user-1", "alice", []string{"user"})
	if err != nil {
		t.Fatalf("SignRefresh error: %v", err)
	}
	if token == "" {
		t.Fatal("SignRefresh returned empty")
	}
}

func TestParse_RefreshTokenRejected(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	token, err := m.SignRefresh("user-1", "alice", []string{"user"})
	if err != nil {
		t.Fatalf("SignRefresh error: %v", err)
	}

	_, err = m.Parse(token)
	if err == nil {
		t.Fatal("Parse should reject refresh token")
	}
	if err.Error() != "refresh token cannot be used for access" {
		t.Errorf("err=%q, want refresh rejection", err.Error())
	}
}

func TestParseRefresh_AcceptsRefreshToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	token, err := m.SignRefresh("user-1", "alice", []string{"user"})
	if err != nil {
		t.Fatalf("SignRefresh error: %v", err)
	}
	claims, err := m.ParseRefresh(token)
	if err != nil {
		t.Fatalf("ParseRefresh error: %v", err)
	}
	if claims.UserID != "user-1" {
		t.Errorf("claims.UserID=%q, want user-1", claims.UserID)
	}
	if claims.TokenType != TokenTypeRefresh {
		t.Errorf("TokenType=%q, want refresh", claims.TokenType)
	}
}

func TestParseRefresh_RejectsAccessToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	token, err := m.Sign("user-1", "alice", []string{"user"})
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}
	_, err = m.ParseRefresh(token)
	if err == nil {
		t.Fatal("ParseRefresh should reject access token")
	}
	if err.Error() != "not a refresh token" {
		t.Errorf("err=%q, want access rejection", err.Error())
	}
}

func TestParse_InvalidSigningMethod(t *testing.T) {
	tok, err := jwtParseNoneToken()
	if err != nil {
		t.Fatalf("signing helper failed: %v", err)
	}
	m := NewManager("test-secret", time.Hour)
	if _, perr := m.Parse(tok); perr == nil {
		t.Fatal("Parse should reject none-signed token")
	}
}

func TestSetRevocationStore(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	store := NewInMemoryRevocationStore()
	m.SetRevocationStore(store)

	token, err := m.Sign("user-1", "alice", []string{"user"})
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if err := m.Revoke(context.Background(), claims); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}

	_, err = m.Parse(token)
	if err == nil {
		t.Fatal("Parse should reject revoked token")
	}
}

func TestRevoke_NoStore(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	claims := &Claims{UserID: "u-1"}
	claims.ID = "jti-1"
	claims.ExpiresAt = jwtTime(time.Now().Add(time.Hour))
	if err := m.Revoke(context.Background(), claims); err != nil {
		t.Errorf("Revoke without store should be no-op, got err=%v", err)
	}
	_ = m
}

func TestRevokeAllForUser(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	store := NewInMemoryRevocationStore()
	m.SetRevocationStore(store)

	oldToken, _ := m.Sign("user-1", "alice", []string{"user"})
	time.Sleep(1100 * time.Millisecond)
	if err := m.RevokeAllForUser(context.Background(), "user-1"); err != nil {
		t.Fatalf("RevokeAllForUser error: %v", err)
	}

	_, err := m.Parse(oldToken)
	if err == nil {
		t.Fatal("Parse should reject token from before RevokeAllForUser")
	}
}

func TestRevokeAllForUser_FreshTokenStillValid(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	store := NewInMemoryRevocationStore()
	m.SetRevocationStore(store)

	if err := m.RevokeAllForUser(context.Background(), "user-1"); err != nil {
		t.Fatalf("RevokeAllForUser error: %v", err)
	}
	time.Sleep(1100 * time.Millisecond)
	newToken, _ := m.Sign("user-1", "alice", []string{"user"})
	if _, err := m.Parse(newToken); err != nil {
		t.Errorf("Parse fresh token should succeed, got err=%v", err)
	}
}

func TestRevokeAllForUser_NoStore(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	if err := m.RevokeAllForUser(context.Background(), "user-1"); err != nil {
		t.Errorf("RevokeAllForUser without store should be no-op, got err=%v", err)
	}
}

func TestParseRefresh_ExpiredToken(t *testing.T) {
	m := NewManager("test-secret", 1*time.Millisecond)
	token, _ := m.SignRefresh("u-1", "alice", []string{"user"})
	time.Sleep(5 * time.Millisecond)

	_, err := m.ParseRefresh(token)
	if err == nil {
		t.Fatal("ParseRefresh of expired token expected error")
	}
}

func TestInMemoryRevocationStore_RevokeExpiredToken(t *testing.T) {
	store := NewInMemoryRevocationStore()
	past := time.Now().Add(-time.Hour)
	if err := store.Revoke(context.Background(), "jti-1", past); err != nil {
		t.Errorf("Revoke expired should be no-op, got err=%v", err)
	}

	revoked, err := store.IsRevoked(context.Background(), "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked error: %v", err)
	}
	if revoked {
		t.Error("expired revoke should not be active")
	}
}

func TestInMemoryRevocationStore_IsRevokedTTL(t *testing.T) {
	store := NewInMemoryRevocationStore()
	future := time.Now().Add(50 * time.Millisecond)
	if err := store.Revoke(context.Background(), "jti-2", future); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}
	revoked, _ := store.IsRevoked(context.Background(), "jti-2")
	if !revoked {
		t.Fatal("token should be revoked before TTL")
	}
	time.Sleep(100 * time.Millisecond)
	revoked, _ = store.IsRevoked(context.Background(), "jti-2")
	if revoked {
		t.Error("token should not be revoked after TTL expires")
	}
}

func TestInMemoryRevocationStore_RevokeAllForUser(t *testing.T) {
	store := NewInMemoryRevocationStore()
	if err := store.RevokeAllForUser(context.Background(), "u-1", time.Hour); err != nil {
		t.Fatalf("RevokeAllForUser error: %v", err)
	}
	oldTime := time.Now().Add(-time.Hour)
	revoked, _ := store.IsUserRevoked(context.Background(), "u-1", "jti-old", oldTime)
	if !revoked {
		t.Error("old token should be user-revoked")
	}

	freshTime := time.Now().Add(time.Hour)
	revoked, _ = store.IsUserRevoked(context.Background(), "u-1", "jti-new", freshTime)
	if revoked {
		t.Error("future token should not be user-revoked")
	}
}

func TestInMemoryRevocationStore_IsUserRevokedNotFound(t *testing.T) {
	store := NewInMemoryRevocationStore()
	revoked, err := store.IsUserRevoked(context.Background(), "ghost", "jti", time.Now())
	if err != nil {
		t.Errorf("err=%v, want nil", err)
	}
	if revoked {
		t.Error("ghost user should not be revoked")
	}
}

func TestInMemoryRevocationStore_IsRevokedNotFound(t *testing.T) {
	store := NewInMemoryRevocationStore()
	revoked, err := store.IsRevoked(context.Background(), "missing-jti")
	if err != nil {
		t.Errorf("err=%v, want nil", err)
	}
	if revoked {
		t.Error("missing jti should not be revoked")
	}
}

func TestParse_TokenTypeEmptyIsAccess(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	oldToken := jwtSignEmptyType("test-secret")
	claims, err := m.Parse(oldToken)
	if err != nil {
		t.Fatalf("Parse should accept legacy token, err=%v", err)
	}
	if claims == nil {
		t.Fatal("claims is nil")
	}
	_ = m
}

func TestParse_UserRevokedToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	store := NewInMemoryRevocationStore()
	m.SetRevocationStore(store)

	token, _ := m.Sign("user-2", "bob", []string{"user"})
	time.Sleep(1100 * time.Millisecond)
	if err := m.RevokeAllForUser(context.Background(), "user-2"); err != nil {
		t.Fatalf("RevokeAllForUser error: %v", err)
	}

	_, err := m.Parse(token)
	if err == nil {
		t.Fatal("Parse should reject user-revoked token")
	}
}

func TestParseRefresh_RevokedToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	store := NewInMemoryRevocationStore()
	m.SetRevocationStore(store)

	token, _ := m.SignRefresh("user-3", "carol", []string{"user"})
	claims, err := m.ParseRefresh(token)
	if err != nil {
		t.Fatalf("ParseRefresh error: %v", err)
	}
	if err := m.Revoke(context.Background(), claims); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}

	_, err = m.ParseRefresh(token)
	if err == nil {
		t.Fatal("ParseRefresh should reject revoked token")
	}
}

func TestParse_RevocationErrorIgnored(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	m.SetRevocationStore(failingRevocationStore{})

	token, _ := m.Sign("user-1", "alice", []string{"user"})
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse should ignore revocation store errors, got: %v", err)
	}
	if claims == nil {
		t.Fatal("claims is nil")
	}
}

func TestNewRedisRevocationStore_InvalidAddr(t *testing.T) {
	_, err := NewRedisRevocationStore("127.0.0.1:1", "")
	if err == nil {
		t.Fatal("expected connection error")
	}
}

type failingRevocationStore struct{}

func (failingRevocationStore) Revoke(ctx context.Context, jti string, expireAt time.Time) error {
	return errors.New("redis down")
}

func (failingRevocationStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	return false, errors.New("redis down")
}

func (failingRevocationStore) RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error {
	return errors.New("redis down")
}

func (failingRevocationStore) IsUserRevoked(ctx context.Context, userID, jti string, issuedAt time.Time) (bool, error) {
	return false, errors.New("redis down")
}