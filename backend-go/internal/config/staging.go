package config

import (
	"fmt"
	"os"
	"strings"
)

// StagingConfig BOM 独立测试库配置
// 用于 bom_guard 8 层防护链的 staging 步骤
// 与主库共享 MySQL 实例,但通过独立 schema 完全隔离
type StagingConfig struct {
	// DSN 格式:mysql://user:pass@host:3306/bom_staging?charset=utf8mb4
	DSN string
	// Schema 名称 (用于明确 schema 切换)
	Schema string
	// 是否启用独立测试库 (默认 true,设置 BOM_STAGING_ENABLED=false 可关闭回退到主库 sandbox)
	Enabled bool
}

// LoadStagingConfig 从环境变量加载 staging 配置
// 优先级: BOM_STAGING_DSN > 主库 DSN 派生 > 空 (回退到内存 sandbox)
func LoadStagingConfig() StagingConfig {
	enabled := strings.ToLower(strings.TrimSpace(os.Getenv("BOM_STAGING_ENABLED"))) != "false"

	dsn := os.Getenv("BOM_STAGING_DSN")
	if dsn == "" {
		// 默认:与主库同实例,使用 bom_staging schema
		host := envOr("DB_HOST", "localhost")
		port := envOr("DB_PORT", "3306")
		user := envOr("DB_USER", "root")
		pass := os.Getenv("DB_PASSWORD")
		if pass == "" {
			pass = "root"
		}
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/bom_staging?charset=utf8mb4&parseTime=True&loc=Local",
			user, pass, host, port)
	}

	return StagingConfig{
		DSN:     dsn,
		Schema:  "bom_staging",
		Enabled: enabled,
	}
}
