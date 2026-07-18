package settings

import (
	"context"

	"gorm.io/gorm"
)

// usesLegacyKeyValueColumns 检测是否仍为 000012 的 key/value 列名。
func usesLegacyKeyValueColumns(ctx context.Context, db *gorm.DB) bool {
	var count int64
	_ = db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_settings' AND column_name = 'key'",
	).Scan(&count).Error
	return count > 0
}
