package jwt

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RevocationStore JWT 吊销存储接口
type RevocationStore interface {
	// Revoke 将 jti 加入黑名单
	Revoke(ctx context.Context, jti string, expireAt time.Time) error

	// IsRevoked 检查 jti 是否被吊销
	IsRevoked(ctx context.Context, jti string) (bool, error)

	// RevokeAllForUser 吊销用户所有 token（通过设置吊销时间戳）
	RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error

	// IsUserRevoked 检查用户 token 是否在吊销时间戳之后颁发
	IsUserRevoked(ctx context.Context, userID, jti string, issuedAt time.Time) (bool, error)
}

// RedisRevocationStore 基于 Redis 的吊销存储
// 使用 Redis 作为黑名单存储，支持分布式部署
type RedisRevocationStore struct {
	client *redis.Client
}

// NewRedisRevocationStore 创建 Redis 吊销存储
func NewRedisRevocationStore(addr, password string) (*RedisRevocationStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
	})
	
	// 验证连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	
	return &RedisRevocationStore{client: client}, nil
}

// Revoke 将指定 jti 加入黑名单
// expireAt: token 的原始过期时间，用于设置 Redis key 的 TTL
func (s *RedisRevocationStore) Revoke(ctx context.Context, jti string, expireAt time.Time) error {
	ttl := time.Until(expireAt)
	if ttl <= 0 {
		// token 已过期，无需吊销
		return nil
	}
	key := "jwt:revoked:" + jti
	return s.client.Set(ctx, key, "1", ttl).Err()
}

// IsRevoked 检查指定 jti 是否已被吊销
func (s *RedisRevocationStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	key := "jwt:revoked:" + jti
	n, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RevokeAllForUser 吊销用户所有 token
// 通过设置"全局吊销时间戳"，所有 issued_at < 此时间戳 的 token 全部失效
func (s *RedisRevocationStore) RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error {
	key := "jwt:user_revoked:" + userID
	return s.client.Set(ctx, key, time.Now().Unix(), ttl).Err()
}

// IsUserRevoked 检查用户 token 是否在吊销时间戳之后颁发
// 如果 issuedAt < revokedAt，返回 true（token 已被吊销）
func (s *RedisRevocationStore) IsUserRevoked(ctx context.Context, userID, jti string, issuedAt time.Time) (bool, error) {
	key := "jwt:user_revoked:" + userID
	revokedAtStr, err := s.client.Get(ctx, key).Int64()
	if err == redis.Nil {
		// 无吊销记录，用户 token 有效
		return false, nil
	}
	if err != nil {
		return false, err
	}
	
	// 如果 token 颁发时间早于吊销时间，则已失效
	return issuedAt.Unix() < revokedAtStr, nil
}

// Close 关闭 Redis 连接
func (s *RedisRevocationStore) Close() error {
	return s.client.Close()
}

// InMemoryRevocationStore 内存版吊销存储（用于开发环境或单机部署）
type InMemoryRevocationStore struct {
	revokedJTIs map[string]time.Time
	userRevoked map[string]int64 // userID -> revokedAt timestamp
}

func NewInMemoryRevocationStore() *InMemoryRevocationStore {
	return &InMemoryRevocationStore{
		revokedJTIs: make(map[string]time.Time),
		userRevoked: make(map[string]int64),
	}
}

func (s *InMemoryRevocationStore) Revoke(ctx context.Context, jti string, expireAt time.Time) error {
	ttl := time.Until(expireAt)
	if ttl <= 0 {
		return nil
	}
	s.revokedJTIs[jti] = time.Now().Add(ttl)
	return nil
}

func (s *InMemoryRevocationStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	expireAt, ok := s.revokedJTIs[jti]
	if !ok {
		return false, nil
	}
	if time.Now().After(expireAt) {
		delete(s.revokedJTIs, jti)
		return false, nil
	}
	return true, nil
}

func (s *InMemoryRevocationStore) RevokeAllForUser(ctx context.Context, userID string, ttl time.Duration) error {
	s.userRevoked[userID] = time.Now().Unix()
	return nil
}

func (s *InMemoryRevocationStore) IsUserRevoked(ctx context.Context, userID, jti string, issuedAt time.Time) (bool, error) {
	revokedAt, ok := s.userRevoked[userID]
	if !ok {
		return false, nil
	}
	return issuedAt.Unix() < revokedAt, nil
}
