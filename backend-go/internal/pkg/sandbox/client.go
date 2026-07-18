// Package sandbox 提供 BOM 安全沙箱的 MySQL 客户端管理。
//
// 沙箱是独立于主库的 manufacturing_sandbox 数据库,用于:
//  1. staging 验证(把所有 BOM 写操作先在沙箱跑一遍)
//  2. 回滚演练(从 bom_pre_snapshots 还原到沙箱做 diff 校验)
//
// 沙箱连接与主库连接隔离,任一故障不影响另一端业务。
package sandbox

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/gorm"
)

// Client 沙箱连接管理(单例,线程安全)
type Client struct {
	mu       sync.RWMutex
	mainDB   *gorm.DB
	sandDB   *gorm.DB
	sandDSN  string
	lastInit time.Time
	healthy  bool
}

var (
	defaultClient *Client
	once          sync.Once
)

// Default 返回默认沙箱客户端(懒加载)。
func Default() *Client {
	once.Do(func() {
		defaultClient = &Client{}
	})
	return defaultClient
}

// Init 初始化沙箱连接。可重复调用,失败时返回 error。
func (c *Client) Init(mainDB *gorm.DB) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.initLocked(mainDB)
}

// initLocked 沙箱连接初始化(调用方需持锁)。可重复调用,失败时返回 error。
func (c *Client) initLocked(mainDB *gorm.DB) error {
	c.mainDB = mainDB
	c.sandDSN = dsn.LoadSandbox()
	if c.sandDSN == "" {
		return fmt.Errorf("BOM_SANDBOX_DSN 未配置,沙箱功能不可用")
	}

	db, err := db.Connect(c.sandDSN)
	if err != nil {
		c.healthy = false
		return fmt.Errorf("连接 BOM 沙箱库失败: %w", err)
	}
	c.sandDB = db
	c.lastInit = time.Now()
	c.healthy = true
	return nil
}

// DB 返回沙箱 *gorm.DB。调用方应自行处理 nil。
func (c *Client) DB() *gorm.DB {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sandDB
}

// MainDB 返回主库 *gorm.DB(便于做 diff 校验)。
func (c *Client) MainDB() *gorm.DB {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mainDB
}

// Healthy 返回沙箱健康状态。
func (c *Client) Healthy() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.healthy && c.sandDB != nil
}

// Close 关闭沙箱连接。
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sandDB == nil {
		return nil
	}
	sqlDB, err := c.sandDB.DB()
	if err != nil {
		return err
	}
	c.sandDB = nil
	c.healthy = false
	return sqlDB.Close()
}

// Ping 检测沙箱连通性,失败时自动重连一次。
func (c *Client) Ping() error {
	if c.sandDB == nil {
		if err := c.Init(c.mainDB); err != nil {
			return err
		}
	}
	sqlDB, err := c.sandDB.DB()
	if err != nil {
		return err
	}
	if err := sqlDB.Ping(); err != nil {
		// 重连一次
		if rerr := c.Init(c.mainDB); rerr != nil {
			return rerr
		}
		sqlDB, _ = c.sandDB.DB()
		return sqlDB.Ping()
	}
	return nil
}

// SandboxStats 统计 6 张 guard 表行数 + 沙箱连接状态。
// 返回 map[table_name]row_count,sand_healthy bool,dsn_masked string。
func (c *Client) SandboxStats(ctx context.Context) (map[string]int64, bool, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	stats := map[string]int64{}
	if c.sandDB == nil {
		return stats, false, ""
	}
	tables := []string{
		"bom_guard_pre_snapshots",
		"bom_guard_operation_logs",
		"bom_guard_approval_requests",
		"bom_guard_approval_steps",
		"bom_guard_sandbox_sessions",
		"bom_guard_risk_rules",
	}
	for _, t := range tables {
		var n int64
		if err := c.sandDB.WithContext(ctx).Table(t).Count(&n).Error; err != nil {
			stats[t] = -1
		} else {
			stats[t] = n
		}
	}
	masked := ""
	if c.sandDSN != "" {
		// 简单脱敏:只保留 host 部分
		masked = "***@" + c.sandDSN
	}
	return stats, c.healthy, masked
}

// Rebuild 重新初始化沙箱:关闭旧连接,重新 Init。
// 完整 DROP/CREATE DATABASE 由 scripts/create_sandbox_db.ps1 负责(本方法只重连)。
// 整体持锁完成,避免手动 Unlock/Init/Lock 引入的竞争窗口。
func (c *Client) Rebuild(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sandDB != nil {
		sqlDB, _ := c.sandDB.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
		c.sandDB = nil
		c.healthy = false
	}
	return c.initLocked(c.mainDB)
}
