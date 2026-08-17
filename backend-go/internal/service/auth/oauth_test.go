package auth

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestJWT(t *testing.T) *jwt.Manager {
	t.Helper()
	return jwt.NewManager("test-secret", 24*time.Hour)
}

func TestOAuthService_ProviderCRUD(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()

	p := &model.OAuthProvider{
		ProviderCode: "github",
		ProviderName: "GitHub",
		AuthType:     "oauth2",
		ClientID:     "client-id",
		ClientSecret: "secret",
		AuthorizeURL: "https://github.com/login/oauth/authorize",
		TokenURL:     "https://github.com/login/oauth/access_token",
		UserInfoURL:  "https://api.github.com/user",
		RedirectURL:  "https://app.example.com/callback",
		Scopes:       "read:user user:email",
		IsActive:     true,
	}
	if err := svc.CreateProvider(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}

	// ListProviders 应屏蔽 client_secret
	list, err := svc.ListProviders(ctx, false)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1, got %d", len(list))
	}
	if list[0].ClientSecret != "" {
		t.Error("client_secret should be masked in list")
	}

	// Update
	p2 := &model.OAuthProvider{
		ProviderName: "GitHub Updated",
		AuthType:     "oauth2",
		IsActive:     false,
	}
	updated, err := svc.UpdateProvider(ctx, p.ID, p2)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.ProviderName != "GitHub Updated" {
		t.Errorf("update failed: %s", updated.ProviderName)
	}
	if updated.IsActive {
		t.Error("is_active should be false")
	}

	// Delete
	if err := svc.DeleteProvider(ctx, p.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	list, _ = svc.ListProviders(ctx, false)
	if len(list) != 0 {
		t.Errorf("expected empty after delete, got %d", len(list))
	}
}

func TestOAuthService_GenerateAuthorizeURL(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()
	p := &model.OAuthProvider{
		ProviderCode: "feishu",
		ProviderName: "Feishu",
		AuthType:     "oauth2",
		ClientID:     "cli-123",
		AuthorizeURL: "https://open.feishu.cn/open-apis/authen/v1/index",
		RedirectURL:  "https://app.example.com/cb",
		Scopes:       "contact:user",
		IsActive:     true,
	}
	if err := svc.CreateProvider(ctx, p); err != nil {
		t.Fatalf("create: %v", err)
	}
	authURL, state, err := svc.GenerateAuthorizeURL(ctx, "feishu", "")
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	if state == "" {
		t.Error("state should not be empty")
	}
	if authURL == "" {
		t.Error("authURL should not be empty")
	}
	// state 必须可验证
	if !svc.validateState(state) {
		t.Error("state should validate once")
	}
	// state 只能使用一次
	if svc.validateState(state) {
		t.Error("state should not validate twice")
	}
}

func TestOAuthService_StateExpired(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	// 直接构造过期 state
	state := "expired-state-xyz"
	stateStore.entries[state] = stateEntry{
		ProviderCode: "x",
		ExpiresAt:    time.Now().Add(-1 * time.Minute),
	}
	if svc.validateState(state) {
		t.Error("expired state should fail")
	}
}

func TestOAuthService_ProviderNotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()
	if _, err := svc.GetProvider(ctx, "nonexistent"); err != ErrOAuthProviderNotFound {
		t.Errorf("expected ErrOAuthProviderNotFound, got %v", err)
	}
}

func TestOAuthService_SSOConfig(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()
	cfg := &model.SSOConfig{
		ConfigName: "company-saml",
		Protocol:   "saml2",
		EntityID:   "https://idp.example.com",
		SSOURL:     "https://idp.example.com/SSO",
		SLOURL:     "https://idp.example.com/SLO",
		IsActive:   true,
	}
	if err := svc.CreateSSOConfig(ctx, cfg); err != nil {
		t.Fatalf("create: %v", err)
	}
	list, err := svc.ListSSOConfigs(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1, got %d", len(list))
	}
	if err := svc.DeleteSSOConfig(ctx, cfg.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestOAuthService_SAMLGenerate(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()
	cfg := &model.SSOConfig{
		ConfigName: "saml-test",
		Protocol:   "saml2",
		SSOURL:     "https://idp.example.com/sso",
		IsActive:   true,
	}
	_ = svc.CreateSSOConfig(ctx, cfg)

	ssoURL, relayState, err := svc.GenerateSAMLAuthnRequest(ctx, "saml-test")
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	if ssoURL == "" || relayState == "" {
		t.Error("expected non-empty")
	}
}

func TestOAuthService_SAML_NotConfigured(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOAuthService(db, newTestJWT(t))
	ctx := context.Background()
	if _, _, err := svc.GenerateSAMLAuthnRequest(ctx, "nonexistent"); err != ErrSSONotConfigured {
		t.Errorf("expected ErrSSONotConfigured, got %v", err)
	}
}

func TestHMACSign(t *testing.T) {
	sig := HMACSign("hello", "key")
	if sig == "" {
		t.Fatal("empty signature")
	}
	// 相同输入相同输出
	if HMACSign("hello", "key") != sig {
		t.Error("HMAC should be deterministic")
	}
	// 不同密钥不同输出
	if HMACSign("hello", "key2") == sig {
		t.Error("different keys should produce different signatures")
	}
}