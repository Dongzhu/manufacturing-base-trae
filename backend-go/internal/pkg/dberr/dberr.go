// Package dberr 提供数据库错误处理的统一辅助函数。
//
// 设计目的：
//   - 消除代码库中 `_ = s.db...Error` 形式的静默吞错（共 52 处）
//   - 在辅助查询（enrichment）场景下，失败时降级为空数据但保留可观测性
//   - 忽略 gorm.ErrRecordNotFound（业务上视为空结果，非错误）
package dberr

import (
	"errors"
	"log"

	"gorm.io/gorm"
)

// LogWarn 记录数据库操作的警告级错误。
// 传 nil 或 gorm.ErrRecordNotFound 时静默返回；其他错误打 [WARN] 日志。
//
// 用法：
//
//	dberr.LogWarn("find batches by project", s.db.WithContext(ctx).Where("project_id = ?", pid).Find(&batches).Error)
func LogWarn(op string, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	log.Printf("[WARN] db %s: %v", op, err)
}
