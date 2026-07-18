package jwt

import (
	"strings"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	secret := "test-secret-key"
	expire := time.Hour
	m := NewManager(secret, expire)
	if m == nil {
		t.Fatal("NewManager returned nil")
	}
	if string(m.secret) != secret {
		t.Errorf("NewManager secret mismatch")
	}
	if m.expire != expire {
		t.Errorf("NewManager expire=%v, want %v", m.expire, expire)
	}
}

func TestSign(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	token, err := m.Sign("user-123", "admin", []string{"admin", "user"})
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}
	if token == "" {
		t.Fatal("Sign returned empty token")
	}
	// JWT 格式：header.payload.signature
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Errorf("Sign token parts=%d, want 3", len(parts))
	}
}

func TestSign_DifferentUsers(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	token1, _ := m.Sign("user-1", "alice", []string{"user"})
	token2, _ := m.Sign("user-2", "bob", []string{"admin"})

	if token1 == token2 {
		t.Error("Sign should produce different tokens for different users")
	}
}

func TestSign_SameUserDifferentTime(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	token1, _ := m.Sign("user-1", "alice", []string{"user"})
	// 等待 1ms 确保 IssuedAt 不同
	time.Sleep(2 * time.Millisecond)
	token2, _ := m.Sign("user-1", "alice", []string{"user"})

	// 同用户不同时间，token 应不同（因为 IssuedAt 和 ID 不同）
	if token1 == token2 {
		t.Error("Sign should produce different tokens at different times")
	}
}

func TestParse_Valid(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	userID := "user-123"
	username := "admin"
	roles := []string{"admin", "user"}

	token, err := m.Sign(userID, username, roles)
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Parse UserID=%q, want %q", claims.UserID, userID)
	}
	if claims.Username != username {
		t.Errorf("Parse Username=%q, want %q", claims.Username, username)
	}
	if len(claims.Roles) != len(roles) {
		t.Errorf("Parse Roles len=%d, want %d", len(claims.Roles), len(roles))
	}
	for i, r := range roles {
		if claims.Roles[i] != r {
			t.Errorf("Parse Roles[%d]=%q, want %q", i, claims.Roles[i], r)
		}
	}
}

func TestParse_InvalidToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	cases := []string{
		"",                    // 空
		"invalid-token",       // 格式错误
		"header.payload",      // 缺少签名
		"a.b.c.d",             // 多余部分
		"header.payload.invalid-signature", // 签名错误
	}

	for _, token := range cases {
		_, err := m.Parse(token)
		if err == nil {
			t.Errorf("Parse(%q) expected error, got none", token)
		}
	}
}

func TestParse_WrongSecret(t *testing.T) {
	m1 := NewManager("secret-1", time.Hour)
	m2 := NewManager("secret-2", time.Hour)

	token, _ := m1.Sign("user-1", "alice", []string{"user"})

	// 用不同 secret 解析应失败
	_, err := m2.Parse(token)
	if err == nil {
		t.Error("Parse with wrong secret expected error, got none")
	}
}

func TestParse_ExpiredToken(t *testing.T) {
	// 创建 1ms 过期的 manager
	m := NewManager("test-secret", 1 * time.Millisecond)

	token, _ := m.Sign("user-1", "alice", []string{"user"})

	// 等待过期
	time.Sleep(5 * time.Millisecond)

	_, err := m.Parse(token)
	if err == nil {
		t.Error("Parse expired token expected error, got none")
	}
}

func TestParse_EmptyRoles(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	token, _ := m.Sign("user-1", "alice", []string{})
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(claims.Roles) != 0 {
		t.Errorf("Parse Roles len=%d, want 0", len(claims.Roles))
	}
}

func TestParse_SingleRole(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	token, _ := m.Sign("user-1", "alice", []string{"user"})
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(claims.Roles) != 1 {
		t.Errorf("Parse Roles len=%d, want 1", len(claims.Roles))
	}
	if claims.Roles[0] != "user" {
		t.Errorf("Parse Roles[0]=%q, want 'user'", claims.Roles[0])
	}
}

func TestParse_MultipleRoles(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	roles := []string{"admin", "user", "manager", "viewer"}
	token, _ := m.Sign("user-1", "alice", roles)
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(claims.Roles) != len(roles) {
		t.Errorf("Parse Roles len=%d, want %d", len(claims.Roles), len(roles))
	}
}

func TestClaims_RegisteredClaims(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	token, _ := m.Sign("user-1", "alice", []string{"user"})
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	// 验证 IssuedAt 存在
	if claims.IssuedAt == nil {
		t.Error("Parse IssuedAt is nil")
	}

	// 验证 ExpiresAt 存在
	if claims.ExpiresAt == nil {
		t.Error("Parse ExpiresAt is nil")
	}

	// 验证 ID 存在（UUID 格式）
	if claims.ID == "" {
		t.Error("Parse ID is empty")
	}
	if len(claims.ID) != 36 {
		t.Errorf("Parse ID len=%d, want 36 (UUID format)", len(claims.ID))
	}
}

func TestManager_SecretLength(t *testing.T) {
	// 不同长度 secret 都应正常工作
	secrets := []string{
		"a",
		"short",
		"medium-length-secret",
		"very-long-secret-key-with-many-characters-1234567890",
	}

	for _, secret := range secrets {
		m := NewManager(secret, time.Hour)
		token, err := m.Sign("user-1", "alice", []string{"user"})
		if err != nil {
			t.Errorf("Sign with secret len=%d error: %v", len(secret), err)
		}
		claims, err := m.Parse(token)
		if err != nil {
			t.Errorf("Parse with secret len=%d error: %v", len(secret), err)
		}
		if claims.Username != "alice" {
			t.Errorf("Parse Username=%q, want 'alice'", claims.Username)
		}
	}
}

func TestManager_ExpireDuration(t *testing.T) {
	// 不同过期时间
	expireCases := []time.Duration{
		time.Minute,
		time.Hour,
		24 * time.Hour,
		7 * 24 * time.Hour,
	}

	for _, expire := range expireCases {
		m := NewManager("test-secret", expire)
		token, _ := m.Sign("user-1", "alice", []string{"user"})
		claims, err := m.Parse(token)
		if err != nil {
			t.Errorf("Parse with expire=%v error: %v", expire, err)
		}
		// 验证过期时间正确
		expectedExpiry := claims.IssuedAt.Add(expire)
		if claims.ExpiresAt.Time != expectedExpiry {
			t.Errorf("ExpiresAt=%v, want %v", claims.ExpiresAt.Time, expectedExpiry)
		}
	}
}

func TestSign_SpecialCharacters(t *testing.T) {
	m := NewManager("test-secret", time.Hour)

	// 特殊字符用户名
	cases := []struct {
		userID   string
		username string
	}{
		{"user-123", "张三"},
		{"user-456", "admin@test.com"},
		{"user-789", "user-name-with-dashes"},
	}

	for _, c := range cases {
		token, err := m.Sign(c.userID, c.username, []string{"user"})
		if err != nil {
			t.Errorf("Sign(%q, %q) error: %v", c.userID, c.username, err)
		}
		claims, err := m.Parse(token)
		if err != nil {
			t.Errorf("Parse after Sign(%q, %q) error: %v", c.userID, c.username, err)
		}
		if claims.Username != c.username {
			t.Errorf("Parse Username=%q, want %q", claims.Username, c.username)
		}
	}
}