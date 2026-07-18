package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenType 标识令牌用途，用于区分 access 与 refresh。
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

type Claims struct {
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	TokenType string   `json:"token_type,omitempty"` // 空（旧令牌兼容）或 "access" 或 "refresh"
	jwt.RegisteredClaims
}

type Manager struct {
	secret        []byte
	expire        time.Duration
	refreshExpire time.Duration
}

// NewManager 创建 JWT 管理器，refresh 过期时间默认为 access 的 7 倍。
// 保持向后兼容：现有调用者无需改动。
func NewManager(secret string, expire time.Duration) *Manager {
	refreshExpire := expire * 7
	if refreshExpire < expire {
		refreshExpire = expire
	}
	return &Manager{secret: []byte(secret), expire: expire, refreshExpire: refreshExpire}
}

// NewManagerWithRefresh 创建 JWT 管理器，显式指定 refresh 过期时间。
// 生产环境应使用此构造函数，从配置读取独立的 refresh 过期时间。
func NewManagerWithRefresh(secret string, expire, refreshExpire time.Duration) *Manager {
	if refreshExpire <= 0 {
		refreshExpire = expire * 7
	}
	if refreshExpire < expire {
		refreshExpire = expire
	}
	return &Manager{secret: []byte(secret), expire: expire, refreshExpire: refreshExpire}
}

// Sign 签发 access token。
func (m *Manager) Sign(userID string, username string, roles []string) (string, error) {
	return m.signWithType(userID, username, roles, TokenTypeAccess, m.expire)
}

// SignRefresh 签发 refresh token，使用更长过期时间并标记 token_type=refresh。
// refresh token 仅用于通过 /auth/refresh 端点换取新的 access token，不能用于 API 鉴权。
func (m *Manager) SignRefresh(userID string, username string, roles []string) (string, error) {
	return m.signWithType(userID, username, roles, TokenTypeRefresh, m.refreshExpire)
}

func (m *Manager) signWithType(userID, username string, roles []string, tokenType string, expire time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		Username:  username,
		Roles:     roles,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(expire)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// Parse 解析 access token。refresh token 会被拒绝。
// 旧令牌（无 token_type claim）视为 access token，保持向后兼容。
func (m *Manager) Parse(tokenStr string) (*Claims, error) {
	claims, err := m.parse(tokenStr)
	if err != nil {
		return nil, err
	}
	if claims.TokenType == TokenTypeRefresh {
		return nil, errors.New("refresh token cannot be used for access")
	}
	return claims, nil
}

// ParseRefresh 解析 refresh token。access token 会被拒绝。
func (m *Manager) ParseRefresh(tokenStr string) (*Claims, error) {
	claims, err := m.parse(tokenStr)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenTypeRefresh {
		return nil, errors.New("not a refresh token")
	}
	return claims, nil
}

func (m *Manager) parse(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (m *Manager) ExpireSeconds() int64 {
	return int64(m.expire.Seconds())
}
