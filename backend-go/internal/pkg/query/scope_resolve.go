package query

import (
	"context"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// ResolveScope 解析工作上下文：支持 project_code 别名，统一为 project_id 过滤。
func ResolveScope(ctx context.Context, db *gorm.DB, projectID, projectCode, batchID, correlationID string) Scope {
	projectID = strings.TrimSpace(projectID)
	projectCode = strings.TrimSpace(projectCode)
	batchID = strings.TrimSpace(batchID)
	correlationID = strings.TrimSpace(correlationID)

	if projectID == "" && projectCode != "" && db != nil {
		var p model.Project
		if err := db.WithContext(ctx).Select("id").Where("code = ?", projectCode).First(&p).Error; err == nil {
			projectID = p.ID.String()
		}
	}
	return ScopeFromQuery(projectID, batchID, correlationID)
}

// ScopeFromCtx 从 HTTP 查询参数构建 scope（project_code 与 project_id 二选一）。
func ScopeFromCtx(ctx context.Context, db *gorm.DB, get func(string) string) Scope {
	return ResolveScope(ctx, db,
		get("project_id"),
		get("project_code"),
		get("batch_id"),
		get("correlation_id"),
	)
}
