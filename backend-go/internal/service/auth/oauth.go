package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrOAuthProviderNotFound = errors.New("OAuth 提供方不存在或未启用")
	ErrOAuthConfigInvalid    = errors.New("OAuth 配置不完整")
	ErrOAuthStateMismatch    = errors.New("OAuth state 校验失败")
	ErrOAuthExchangeFailed   = errors.New("OAuth code 换取 access_token 失败")
	ErrOAuthUserInfoFailed   = errors.New("获取 OAuth 用户信息失败")
	ErrOAuthBindingNotFound  = errors.New("第三方账号未绑定")
	ErrSSONotConfigured      = errors.New("SSO 未配置")
	ErrSSOInvalidSAML        = errors.New("SAML 断言无效")
)

// OAuthService 提供 OAuth2.0 + SSO 单点登录的统一封装
type OAuthService struct {
	db         *gorm.DB
	jwt        *jwtmgr.Manager
	httpClient *http.Client
}

func NewOAuthService(db *gorm.DB, jwt *jwtmgr.Manager) *OAuthService {
	return &OAuthService{
		db:         db,
		jwt:        jwt,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// =============== Provider CRUD ===============

func (s *OAuthService) ListProviders(ctx context.Context, activeOnly bool) ([]model.OAuthProvider, error) {
	q := s.db.WithContext(ctx).Model(&model.OAuthProvider{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	var providers []model.OAuthProvider
	if err := q.Order("provider_name ASC").Find(&providers).Error; err != nil {
		return nil, err
	}
	// 出于安全,清空 client_secret
	for i := range providers {
		providers[i].ClientSecret = ""
	}
	return providers, nil
}

func (s *OAuthService) GetProvider(ctx context.Context, code string) (*model.OAuthProvider, error) {
	var p model.OAuthProvider
	err := s.db.WithContext(ctx).Where("provider_code = ?", code).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOAuthProviderNotFound
	}
	if err != nil {
		return nil, err
	}
	if !p.IsActive {
		return nil, ErrOAuthProviderNotFound
	}
	return &p, nil
}

func (s *OAuthService) CreateProvider(ctx context.Context, p *model.OAuthProvider) error {
	if p.ID.IsEmpty() {
		p.ID = model.ID(idgen.OAuthProviderID())
	}
	if p.ProviderCode == "" || p.ProviderName == "" {
		return errors.New("provider_code 与 provider_name 必填")
	}
	if p.AuthType == "" {
		p.AuthType = "oauth2"
	}
	if p.ClientSecret != "" {
		// 加密保存(简化:此处仅做哈希展示位;生产建议 AES)
		// 保持可逆:此处直接存储,但返回 ListProviders 时屏蔽
	}
	return s.db.WithContext(ctx).Create(p).Error
}

func (s *OAuthService) UpdateProvider(ctx context.Context, id model.ID, p *model.OAuthProvider) (*model.OAuthProvider, error) {
	updates := map[string]interface{}{}
	if p.ProviderName != "" {
		updates["provider_name"] = p.ProviderName
	}
	if p.AuthType != "" {
		updates["auth_type"] = p.AuthType
	}
	if p.ClientID != "" {
		updates["client_id"] = p.ClientID
	}
	if p.ClientSecret != "" {
		updates["client_secret"] = p.ClientSecret
	}
	if p.AuthorizeURL != "" {
		updates["authorize_url"] = p.AuthorizeURL
	}
	if p.TokenURL != "" {
		updates["token_url"] = p.TokenURL
	}
	if p.UserInfoURL != "" {
		updates["user_info_url"] = p.UserInfoURL
	}
	if p.RedirectURL != "" {
		updates["redirect_url"] = p.RedirectURL
	}
	if p.Scopes != "" {
		updates["scopes"] = p.Scopes
	}
	if p.FieldMapping != "" {
		updates["field_mapping"] = p.FieldMapping
	}
	updates["is_active"] = p.IsActive
	updates["auto_register"] = p.AutoRegister
	if p.DefaultRoleID != nil {
		updates["default_role_id"] = p.DefaultRoleID
	}
	if err := s.db.WithContext(ctx).Model(&model.OAuthProvider{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetProviderRaw(ctx, id)
}

func (s *OAuthService) GetProviderRaw(ctx context.Context, id model.ID) (*model.OAuthProvider, error) {
	var p model.OAuthProvider
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOAuthProviderNotFound
		}
		return nil, err
	}
	p.ClientSecret = ""
	return &p, nil
}

func (s *OAuthService) DeleteProvider(ctx context.Context, id model.ID) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.OAuthProvider{}).Error
}

// =============== OAuth2.0 Authorization Code Flow ===============

// GenerateAuthorizeURL 生成授权跳转 URL(含 state/state_expires)
func (s *OAuthService) GenerateAuthorizeURL(ctx context.Context, providerCode, redirect string) (string, string, error) {
	provider, err := s.GetProvider(ctx, providerCode)
	if err != nil {
		return "", "", err
	}
	if provider.AuthorizeURL == "" || provider.ClientID == "" || provider.RedirectURL == "" {
		return "", "", ErrOAuthConfigInvalid
	}
	// 生成 state(防 CSRF)
	stateBytes := make([]byte, 24)
	if _, err := rand.Read(stateBytes); err != nil {
		return "", "", err
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)
	// state 持久化(此处简化使用内存,生产应使用 Redis)
	s.persistState(state, providerCode, redirect)

	scopes := provider.Scopes
	if scopes == "" {
		scopes = "openid profile email"
	}
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", provider.ClientID)
	params.Set("redirect_uri", provider.RedirectURL)
	params.Set("scope", scopes)
	params.Set("state", state)
	return provider.AuthorizeURL + "?" + params.Encode(), state, nil
}

// ExchangeCode 用 code 换取 access_token 并获取用户信息
func (s *OAuthService) ExchangeCode(ctx context.Context, providerCode, code, state string) (*LoginResult, error) {
	provider, err := s.GetProvider(ctx, providerCode)
	if err != nil {
		return nil, err
	}
	if !s.validateState(state) {
		return nil, ErrOAuthStateMismatch
	}
	// 1. POST token
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", provider.ClientID)
	if provider.ClientSecret != "" {
		form.Set("client_secret", provider.ClientSecret)
	}
	form.Set("redirect_uri", provider.RedirectURL)

	req, err := http.NewRequestWithContext(ctx, "POST", provider.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s", ErrOAuthExchangeFailed, string(body))
	}
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		OpenID       string `json:"openid"`
		UnionID      string `json:"unionid"`
		TokenType    string `json:"token_type"`
		IDToken      string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	if tokenResp.AccessToken == "" {
		return nil, ErrOAuthExchangeFailed
	}
	// 2. GET user info
	userInfo, externalID, err := s.fetchUserInfo(ctx, provider, tokenResp.AccessToken)
	if err != nil {
		return nil, err
	}
	if externalID == "" {
		// 兜底:部分平台(如GitHub)可能直接放 user_info.id
		if idStr, ok := userInfo["id"].(string); ok {
			externalID = idStr
		} else if idNum, ok := userInfo["id"].(float64); ok {
			externalID = fmt.Sprintf("%.0f", idNum)
		}
	}
	if externalID == "" {
		return nil, errors.New("未能从第三方平台获取用户唯一标识")
	}
	// 3. 查找或创建绑定/用户
	return s.loginOrRegister(ctx, provider, externalID, userInfo, tokenResp)
}

func (s *OAuthService) fetchUserInfo(ctx context.Context, provider *model.OAuthProvider, accessToken string) (map[string]interface{}, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", provider.UserInfoURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrOAuthUserInfoFailed, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%w: status=%d body=%s", ErrOAuthUserInfoFailed, resp.StatusCode, string(body))
	}
	var info map[string]interface{}
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, "", err
	}
	// 字段映射
	externalID := ""
	if provider.FieldMapping != "" {
		var mapping map[string]string
		if json.Unmarshal([]byte(provider.FieldMapping), &mapping) == nil {
			if k, ok := mapping["external_id"]; ok && k != "" {
				externalID, _ = info[k].(string)
			}
		}
	}
	return info, externalID, nil
}

func (s *OAuthService) loginOrRegister(ctx context.Context, provider *model.OAuthProvider, externalID string, info map[string]interface{}, tokenResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	OpenID       string `json:"openid"`
	UnionID      string `json:"unionid"`
	TokenType    string `json:"token_type"`
	IDToken      string `json:"id_token"`
}) (*LoginResult, error) {
	// 1. 查询绑定
	var binding model.OAuthBinding
	err := s.db.WithContext(ctx).Where("provider_code = ? AND external_id = ?", provider.ProviderCode, externalID).First(&binding).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var user *model.User
	if err == nil {
		// 已绑定:查询用户
		var u model.User
		if err := s.db.WithContext(ctx).Preload("Roles.Permissions").Where("id = ?", binding.UserID).First(&u).Error; err != nil {
			return nil, err
		}
		if !u.IsActive {
			return nil, ErrUserDisabled
		}
		user = &u
		// 更新绑定信息
		s.db.WithContext(ctx).Model(&binding).Updates(map[string]interface{}{
			"access_token":  tokenResp.AccessToken,
			"refresh_token": tokenResp.RefreshToken,
			"external_user_info": serializeJSON(info),
		})
	} else if provider.AutoRegister {
		// 2. 自动注册
		mapping := map[string]string{}
		if provider.FieldMapping != "" {
			_ = json.Unmarshal([]byte(provider.FieldMapping), &mapping)
		}
		username := pickStr(info, mapping["username"], "username", "login", "preferred_username")
		displayName := pickStr(info, mapping["display_name"], "name", "nickname")
		email := pickStr(info, mapping["email"], "email", "mail")

		// 用户名冲突时自动追加序号
		baseUsername := username
		if baseUsername == "" {
			baseUsername = provider.ProviderCode + "_" + externalID[:min(8, len(externalID))]
		}
		username = baseUsername
		for i := 1; i < 100; i++ {
			var cnt int64
			s.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).Count(&cnt)
			if cnt == 0 {
				break
			}
			username = fmt.Sprintf("%s_%d", baseUsername, i)
		}
		// 随机密码(用户后续可改)
		randomPwd := make([]byte, 16)
		rand.Read(randomPwd)
		pwdHash, _ := bcrypt.GenerateFromPassword(randomPwd, bcrypt.DefaultCost)
		newUser := &model.User{
			ID:           model.ID(idgen.UserID()),
			Username:     username,
			DisplayName:  displayName,
			Email:        email,
			PasswordHash: string(pwdHash),
			IsActive:     true,
		}
		if err := s.db.WithContext(ctx).Create(newUser).Error; err != nil {
			return nil, err
		}
		// 绑定默认角色
		if provider.DefaultRoleID != nil {
			s.db.WithContext(ctx).Exec("INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)", newUser.ID, *provider.DefaultRoleID)
		}
		// 创建绑定
		newBinding := model.OAuthBinding{
			ID:              model.ID(idgen.OAuthBindingID()),
			UserID:          newUser.ID,
			ProviderCode:    provider.ProviderCode,
			ExternalID:      externalID,
			ExternalUserInfo: serializeJSON(info),
			AccessToken:     tokenResp.AccessToken,
			RefreshToken:    tokenResp.RefreshToken,
		}
		if tokenResp.ExpiresIn > 0 {
			exp := time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
			newBinding.ExpiresAt = &exp
		}
		if err := s.db.WithContext(ctx).Create(&newBinding).Error; err != nil {
			return nil, err
		}
		// 重新加载(含角色)
		var u model.User
		s.db.WithContext(ctx).Preload("Roles.Permissions").Where("id = ?", newUser.ID).First(&u)
		user = &u
	} else {
		return nil, ErrOAuthBindingNotFound
	}
	// 3. 颁发本系统 JWT
	accessToken, err := s.jwt.Sign(user.ID.String(), user.Username, roleCodes(user.Roles))
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwt.SignRefresh(user.ID.String(), user.Username, roleCodes(user.Roles))
	if err != nil {
		return nil, err
	}
	expiresIn := s.jwt.ExpireSeconds()
	// 4. 更新 last_login_at
	now := time.Now()
	s.db.WithContext(ctx).Model(user).Update("last_login_at", now)
	// 5. 组装 DTO
	roleNames := make([]string, 0, len(user.Roles))
	permSet := map[string]bool{}
	for _, r := range user.Roles {
		roleNames = append(roleNames, r.Code)
		for _, p := range r.Permissions {
			permSet[p.Code] = true
		}
	}
	perms := make([]string, 0, len(permSet))
	for k := range permSet {
		perms = append(perms, k)
	}
	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: UserDTO{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			Roles:       roleNames,
			Permissions: perms,
		},
	}, nil
}

// UnbindOAuth 解绑第三方账号
func (s *OAuthService) UnbindOAuth(ctx context.Context, userID model.ID, providerCode string) error {
	return s.db.WithContext(ctx).
		Where("user_id = ? AND provider_code = ?", userID, providerCode).
		Delete(&model.OAuthBinding{}).Error
}

// ListBindings 列出用户已绑定账号
func (s *OAuthService) ListBindings(ctx context.Context, userID model.ID) ([]model.OAuthBinding, error) {
	var bs []model.OAuthBinding
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&bs).Error
	// 清空敏感字段
	for i := range bs {
		bs[i].AccessToken = ""
		bs[i].RefreshToken = ""
	}
	return bs, err
}

// =============== SSO ===============

// GenerateSAMLAuthnRequest 生成 SAML AuthnRequest + RelayState
func (s *OAuthService) GenerateSAMLAuthnRequest(ctx context.Context, configName string) (string, string, error) {
	var cfg model.SSOConfig
	err := s.db.WithContext(ctx).Where("config_name = ? AND is_active = ?", configName, true).First(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", ErrSSONotConfigured
	}
	if err != nil {
		return "", "", err
	}
	// 简化:此处返回 SSO URL + RelayState (实际生产应做 SAMLRequest deflate+base64)
	stateBytes := make([]byte, 16)
	rand.Read(stateBytes)
	relayState := base64.RawURLEncoding.EncodeToString(stateBytes)
	s.persistState(relayState, "sso:"+configName, "")

	return cfg.SSOURL + "?SAMLRequest=PLACEHOLDER&RelayState=" + url.QueryEscape(relayState), relayState, nil
}

// ValidateSAMLAssertion 校验 SAML 断言并登录(简化版:接收 user_id,生产需 XML+签名校验)
func (s *OAuthService) ValidateSAMLAssertion(ctx context.Context, configName, nameID, relayState string) (*LoginResult, error) {
	var cfg model.SSOConfig
	if err := s.db.WithContext(ctx).Where("config_name = ? AND is_active = ?", configName, true).First(&cfg).Error; err != nil {
		return nil, ErrSSONotConfigured
	}
	if !s.validateState(relayState) {
		return nil, ErrSSOInvalidSAML
	}
	if nameID == "" {
		return nil, errors.New("SAML NameID 为空")
	}
	// 根据 attribute mapping 查找用户
	var mapping map[string]string
	if cfg.AttributeMapping != "" {
		_ = json.Unmarshal([]byte(cfg.AttributeMapping), &mapping)
	}
	usernameField := mapping["username"]
	if usernameField == "" {
		usernameField = "username"
	}
	// 按 nameID 匹配用户名
	var user model.User
	err := s.db.WithContext(ctx).Preload("Roles.Permissions").Where(fmt.Sprintf("%s = ? OR username = ?", usernameField), nameID, nameID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOAuthBindingNotFound
	}
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserDisabled
	}
	accessToken, err := s.jwt.Sign(user.ID.String(), user.Username, roleCodes(user.Roles))
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwt.SignRefresh(user.ID.String(), user.Username, roleCodes(user.Roles))
	if err != nil {
		return nil, err
	}
	expiresIn := s.jwt.ExpireSeconds()
	s.db.WithContext(ctx).Model(&user).Update("last_login_at", time.Now())
	roleNames := make([]string, 0)
	permSet := map[string]bool{}
	for _, r := range user.Roles {
		roleNames = append(roleNames, r.Code)
		for _, p := range r.Permissions {
			permSet[p.Code] = true
		}
	}
	perms := make([]string, 0, len(permSet))
	for k := range permSet {
		perms = append(perms, k)
	}
	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: UserDTO{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			Roles:       roleNames,
			Permissions: perms,
		},
	}, nil
}

// ListSSOConfigs 列出 SSO 配置(不含敏感字段)
func (s *OAuthService) ListSSOConfigs(ctx context.Context) ([]model.SSOConfig, error) {
	var configs []model.SSOConfig
	if err := s.db.WithContext(ctx).Find(&configs).Error; err != nil {
		return nil, err
	}
	for i := range configs {
		configs[i].X509Cert = ""
		configs[i].MetadataXML = ""
	}
	return configs, nil
}

func (s *OAuthService) CreateSSOConfig(ctx context.Context, cfg *model.SSOConfig) error {
	if cfg.ID.IsEmpty() {
		cfg.ID = model.ID(idgen.SSOConfigID())
	}
	return s.db.WithContext(ctx).Create(cfg).Error
}

func (s *OAuthService) DeleteSSOConfig(ctx context.Context, id model.ID) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.SSOConfig{}).Error
}

// =============== state 内存存储(简化) ===============

type stateEntry struct {
	ProviderCode string
	Redirect     string
	ExpiresAt    time.Time
}

var stateStore = struct {
	entries map[string]stateEntry
}{entries: map[string]stateEntry{}}

func (s *OAuthService) persistState(state, providerCode, redirect string) {
	stateStore.entries[state] = stateEntry{
		ProviderCode: providerCode,
		Redirect:     redirect,
		ExpiresAt:    time.Now().Add(10 * time.Minute),
	}
}

func (s *OAuthService) validateState(state string) bool {
	if state == "" {
		return false
	}
	entry, ok := stateStore.entries[state]
	if !ok {
		return false
	}
	if time.Now().After(entry.ExpiresAt) {
		delete(stateStore.entries, state)
		return false
	}
	delete(stateStore.entries, state)
	return true
}

// =============== Helpers ===============

func pickStr(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func serializeJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// HMACSign 计算 HMAC-SHA256 签名(供 SAML 签名验证使用)
func HMACSign(message, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}