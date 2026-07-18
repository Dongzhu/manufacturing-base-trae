// Package bomguard 提供 BOM 数据安全编辑与数据保护机制的服务层。
// 包含审计日志、备份、风险评估、沙箱会话、审批、staging、commit、rollback 八个服务。
//
// 设计原则:
//  1. 零侵入:不修改任何现有 service 方法,通过包装层/新端点接入
//  2. 事务一致:commit 阶段使用单一事务,任一子步骤失败整体回滚
//  3. 可观测:所有操作写 bom_operation_logs,可追溯
//  4. 可回滚:每个写操作前必有全表 JSON 快照(bom_pre_snapshots)
package bomguard

import (
	"strconv"
	"time"
)

// Config BOM Guard 全局配置(从 .env 加载)
type Config struct {
	SandboxDSN           string
	SandboxRefreshSec    int
	PreSnapshotTTLDays   int
	SandboxSessionTTLHrs int
	ApprovalTTLHrs       int
	SessionMaxImpactRows int
	BcryptCost           int
	ApprovalMaxAttempts  int
}

// LoadConfig 读取配置(从环境变量)
func LoadConfig() Config {
	return Config{
		SandboxDSN:           getenv("BOM_SANDBOX_DSN", ""),
		SandboxRefreshSec:    getenvInt("BOM_SANDBOX_REFRESH_INTERVAL", 3600),
		PreSnapshotTTLDays:   getenvInt("BOM_PRE_SNAPSHOT_TTL_DAYS", 30),
		SandboxSessionTTLHrs: getenvInt("BOM_SANDBOX_SESSION_TTL_HOURS", 24),
		ApprovalTTLHrs:       getenvInt("BOM_APPROVAL_TTL_HOURS", 24),
		SessionMaxImpactRows: getenvInt("BOM_SESSION_MAX_IMPACT_ROWS", 1000),
		BcryptCost:           getenvInt("BOM_GUARD_BCRYPT_COST", 10),
		ApprovalMaxAttempts:  getenvInt("BOM_APPROVAL_MAX_ATTEMPTS", 3),
	}
}

func getenv(key, def string) string {
	if v := envLookup(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := envLookup(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// envLookup indirection for testability
var envLookup = func(key string) string {
	// 默认实现:从 .env 加载到 process env 后,这里直接读
	// (main.go 中已 godotenv.Load)
	return getOSEnv(key)
}

// 由 main.go 注入(在 cmd/.../main.go 启动时调用)
func getOSEnv(k string) string {
	if v, ok := lookupOS(k); ok {
		return v
	}
	return ""
}

// 避免引入 os 包循环 import;实际由 main.go 注入
var lookupOS = func(k string) (string, bool) { return "", false }

// 注入点
func init() {
	// 在 main.go 启动时通过 SetEnvLookup 注入
}

// SetEnvLookup 注入 env 查找函数(由 main.go 调用)
func SetEnvLookup(fn func(string) (string, bool)) {
	lookupOS = fn
	envLookup = func(k string) string {
		if v, ok := fn(k); ok {
			return v
		}
		return ""
	}
}

// Time helpers
func nowUTC() time.Time { return time.Now().UTC() }
