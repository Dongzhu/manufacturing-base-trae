package settings

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// Prefix 读取系统参数中的编号前缀，缺失时返回 fallback。
// 兼容 setting_key/setting_value 与旧版 key/value 列名。
func Prefix(ctx context.Context, db *gorm.DB, key, fallback string) string {
	var v string
	if err := db.WithContext(ctx).Raw(
		"SELECT setting_value FROM system_settings WHERE setting_key = ? LIMIT 1", key,
	).Scan(&v).Error; err == nil {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	var legacy int64
	_ = db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_settings' AND column_name = 'key'",
	).Scan(&legacy).Error
	if legacy > 0 {
		_ = db.WithContext(ctx).Raw(
			"SELECT `value` FROM system_settings WHERE `key` = ? LIMIT 1", key,
		).Scan(&v).Error
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return fallback
}
