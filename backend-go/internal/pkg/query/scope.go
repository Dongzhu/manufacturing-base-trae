package query

import "gorm.io/gorm"

// Scope 工作上下文：项目 / 批次 / 追溯 ID
type Scope struct {
	ProjectID     string
	BatchID       string
	CorrelationID string
}

func ScopeFromQuery(projectID, batchID, correlationID string) Scope {
	return Scope{
		ProjectID:     projectID,
		BatchID:       batchID,
		CorrelationID: correlationID,
	}
}

func ApplyScope(db *gorm.DB, scope Scope) *gorm.DB {
	if scope.BatchID != "" {
		return db.Where("batch_id = ?", scope.BatchID)
	}
	if scope.ProjectID != "" {
		// 支持两种匹配方式：直接匹配project_id，或者通过correlation_id关联
		return db.Where("project_id = ? OR correlation_id = ?", scope.ProjectID, scope.ProjectID)
	}
	if scope.CorrelationID != "" {
		return db.Where("correlation_id = ?", scope.CorrelationID)
	}
	return db
}
