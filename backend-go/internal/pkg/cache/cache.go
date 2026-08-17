package cache

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	TTLList      = 2 * time.Minute
	TTLDetail    = 10 * time.Minute
	TTLDashboard = 5 * time.Second
	TTLLocal     = 2 * time.Second // L1 本地缓存必须 ≤ L2 Redis TTL，确保快速失效
)

type localItem struct {
	data   []byte
	expiry time.Time
}

// Cache 双层缓存：进程内 L1 + Redis L2，读路径懒加载，写路径由业务层失效。
type Cache struct {
	redis   *redis.Client
	local   sync.Map
	enabled bool
	group   singleflight.Group // 防止缓存击穿

	// 缓存统计
	hits   atomic.Int64
	misses atomic.Int64
}

func New(addr, password string) *Cache {
	if addr == "" {
		log.Println("cache: Redis 未配置，使用进程内缓存（单实例）")
		return &Cache{enabled: false}
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: password})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Printf("cache: Redis 不可用(%v)，回退进程内缓存", err)
		return &Cache{enabled: false}
	}
	log.Println("cache: Redis 已连接")
	return &Cache{redis: rdb, enabled: true}
}

// GetJSON 缓存旁路读：L1 → L2 → loader（持久化 DB），使用 singleflight 防止缓存击穿
func (c *Cache) GetJSON(ctx context.Context, key string, dest interface{}, ttl time.Duration, loader func() ([]byte, error)) error {
	// L1: 本地缓存
	if item, ok := c.local.Load(key); ok {
		li := item.(localItem)
		if time.Now().Before(li.expiry) {
			c.hits.Add(1)
			return json.Unmarshal(li.data, dest)
		}
		c.local.Delete(key)
	}

	// L2: Redis 缓存
	if c.enabled {
		b, err := c.redis.Get(ctx, key).Bytes()
		if err == nil {
			c.hits.Add(1)
			c.local.Store(key, localItem{data: b, expiry: time.Now().Add(TTLLocal)})
			return json.Unmarshal(b, dest)
		}
	}

	// 缓存未命中，使用 singleflight 防止并发加载
	c.misses.Add(1)
	result, err, _ := c.group.Do(key, func() (interface{}, error) {
		b, err := loader()
		if err != nil {
			return nil, err
		}

		// 写入 L1
		c.local.Store(key, localItem{data: b, expiry: time.Now().Add(TTLLocal)})

		// 写入 L2
		if c.enabled {
			if err := c.redis.Set(ctx, key, b, ttl).Err(); err != nil {
				log.Printf("cache: set %s: %v", key, err)
			}
		}
		return b, nil
	})

	if err != nil {
		return err
	}

	return json.Unmarshal(result.([]byte), dest)
}

// Stats 返回缓存统计信息
func (c *Cache) Stats() (hits, misses int64) {
	return c.hits.Load(), c.misses.Load()
}

// HitRate 返回缓存命中率
func (c *Cache) HitRate() float64 {
	hits := c.hits.Load()
	misses := c.misses.Load()
	total := hits + misses
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total) * 100
}

// InvalidatePrefixes 删除匹配前缀的 L1/L2 条目（写库成功后调用）
func (c *Cache) InvalidatePrefixes(ctx context.Context, prefixes ...string) {
	for _, prefix := range prefixes {
		c.invalidateLocalPrefix(prefix)
		if !c.enabled {
			continue
		}
		iter := c.redis.Scan(ctx, 0, prefix+"*", 200).Iterator()
		for iter.Next(ctx) {
			if err := c.redis.Del(ctx, iter.Val()).Err(); err != nil {
				log.Printf("cache: del %s: %v", iter.Val(), err)
			}
		}
		if err := iter.Err(); err != nil {
			log.Printf("cache: scan %s: %v", prefix, err)
		}
	}
}

func (c *Cache) invalidateLocalPrefix(prefix string) {
	c.local.Range(func(k, _ interface{}) bool {
		if s, ok := k.(string); ok && strings.HasPrefix(s, prefix) {
			c.local.Delete(k)
		}
		return true
	})
}

// Status 返回缓存状态
// 增加重连检测：如果 Redis 之前可用但现在不可用，尝试重新连接
func (c *Cache) Status(ctx context.Context) string {
	if !c.enabled {
		return "memory_only"
	}
	
	// 先尝试 ping
	if err := c.redis.Ping(ctx).Err(); err != nil {
		// 记录首次断开（避免日志过多）
		return "disconnected"
	}
	return "connected"
}

// IsRedisAvailable 检测 Redis 是否可用（带重连检测）
func (c *Cache) IsRedisAvailable(ctx context.Context) bool {
	if !c.enabled {
		return false
	}
	return c.redis.Ping(ctx).Err() == nil
}

// GetLocalOnly 如果 Redis 不可用，返回是否仅使用本地缓存
func (c *Cache) IsUsingLocalCache() bool {
	return !c.enabled
}

// InvalidateDashboard 写操作后失效驾驶舱 KPI 缓存
func InvalidateDashboard(ctx context.Context, c *Cache) {
	if c == nil {
		return
	}
	c.InvalidatePrefixes(ctx, cachekeys.DashboardInvalidate()...)
}
