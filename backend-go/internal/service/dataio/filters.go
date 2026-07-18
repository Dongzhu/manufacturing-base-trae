package dataio

import (
	"net/url"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// ExportFilter 导出筛选条件（与列表页 / 工作上下文一致）
type ExportFilter struct {
	ProjectID      string
	BatchID        string
	CorrelationID  string
	Status         string
	InspectionType string
	Result         string
	IDs            []model.ID
}

func ParseExportFilter(values url.Values) ExportFilter {
	f := ExportFilter{
		ProjectID:      strings.TrimSpace(values.Get("project_id")),
		BatchID:        strings.TrimSpace(values.Get("batch_id")),
		CorrelationID:  strings.TrimSpace(values.Get("correlation_id")),
		Status:         strings.TrimSpace(values.Get("status")),
		InspectionType: strings.TrimSpace(values.Get("inspection_type")),
		Result:         strings.TrimSpace(values.Get("result")),
	}
	if raw := strings.TrimSpace(values.Get("ids")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				f.IDs = append(f.IDs, model.ID(part))
			}
		}
	}
	return f
}

func (f ExportFilter) scoped() bool {
	return f.ProjectID != "" || f.BatchID != "" || f.CorrelationID != "" ||
		f.Status != "" || f.InspectionType != "" || f.Result != "" || len(f.IDs) > 0
}

func applyScope(db *gorm.DB, f ExportFilter, hasProject, hasBatch, hasCorr bool) *gorm.DB {
	if f.ProjectID != "" && hasProject {
		db = db.Where("project_id = ?", f.ProjectID)
	}
	if f.BatchID != "" && hasBatch {
		db = db.Where("batch_id = ?", f.BatchID)
	}
	if f.CorrelationID != "" && hasCorr {
		db = db.Where("correlation_id = ?", f.CorrelationID)
	}
	if len(f.IDs) > 0 {
		db = db.Where("id IN ?", f.IDs)
	}
	return db
}
