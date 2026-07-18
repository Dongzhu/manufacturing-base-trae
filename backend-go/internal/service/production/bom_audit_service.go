package production

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BOMAuditService BOM审计日志服务
type BOMAuditService struct {
	db *gorm.DB
}

// NewBOMAuditService 创建审计服务
func NewBOMAuditService(db *gorm.DB) *BOMAuditService {
	return &BOMAuditService{db: db}
}

// FieldChange 字段变更
type FieldChange struct {
	FieldName string `json:"field_name"`
	OldValue  string `json:"old_value"`
	NewValue  string `json:"new_value"`
}

// AuditLogInput 审计日志输入
type AuditLogInput struct {
	EntityType   string
	EntityID     model.ID
	Action       string
	Changes      []FieldChange
	ChangedBy    model.ID
	ChangeReason string
	BomScope     string
	ProjectID    *model.ID
	BatchID      *model.ID
}

// AuditLogFilter 审计日志查询过滤
type AuditLogFilter struct {
	EntityType string
	EntityID   string
	Action     string
	ChangedBy  string
	StartTime  *time.Time
	EndTime    *time.Time
	BomScope   string
	Page       int
	PageSize   int
}

// RecordAudit 记录审计日志
func (s *BOMAuditService) RecordAudit(ctx context.Context, in AuditLogInput) error {
	if len(in.Changes) == 0 {
		// 无字段变更时记录一条汇总日志
		log := model.BOMAuditLog{
			ID:           model.NewUUID(),
			EntityType:   in.EntityType,
			EntityID:     in.EntityID,
			Action:       in.Action,
			ChangedBy:    &in.ChangedBy,
			ChangedAt:    time.Now(),
			ChangeReason: in.ChangeReason,
			BomScope:     in.BomScope,
			ProjectID:    in.ProjectID,
			BatchID:      in.BatchID,
		}
		return s.db.WithContext(ctx).Create(&log).Error
	}

	for _, change := range in.Changes {
		log := model.BOMAuditLog{
			ID:           model.NewUUID(),
			EntityType:   in.EntityType,
			EntityID:     in.EntityID,
			Action:       in.Action,
			FieldName:    change.FieldName,
			OldValue:     change.OldValue,
			NewValue:     change.NewValue,
			ChangedBy:    &in.ChangedBy,
			ChangedAt:    time.Now(),
			ChangeReason: in.ChangeReason,
			BomScope:     in.BomScope,
			ProjectID:    in.ProjectID,
			BatchID:      in.BatchID,
		}
		if err := s.db.WithContext(ctx).Create(&log).Error; err != nil {
			return err
		}
	}
	return nil
}

// RecordAuditBatch 批量记录审计日志
func (s *BOMAuditService) RecordAuditBatch(ctx context.Context, logs []model.BOMAuditLog) error {
	if len(logs) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).CreateInBatches(logs, 200).Error
}

// ListAuditLogs 查询审计日志
func (s *BOMAuditService) ListAuditLogs(ctx context.Context, filter AuditLogFilter) ([]model.BOMAuditLog, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	q := s.db.WithContext(ctx).Model(&model.BOMAuditLog{})
	if filter.EntityType != "" {
		q = q.Where("entity_type = ?", filter.EntityType)
	}
	if filter.EntityID != "" {
		q = q.Where("entity_id = ?", filter.EntityID)
	}
	if filter.Action != "" {
		q = q.Where("action = ?", filter.Action)
	}
	if filter.ChangedBy != "" {
		q = q.Where("changed_by = ?", filter.ChangedBy)
	}
	if filter.BomScope != "" {
		q = q.Where("bom_scope = ?", filter.BomScope)
	}
	if filter.StartTime != nil {
		q = q.Where("changed_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		q = q.Where("changed_at <= ?", *filter.EndTime)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var logs []model.BOMAuditLog
	offset := (filter.Page - 1) * filter.PageSize
	if err := q.Order("changed_at DESC").Offset(offset).Limit(filter.PageSize).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// RestoreFromAudit 从审计日志恢复数据
func (s *BOMAuditService) RestoreFromAudit(ctx context.Context, entityType string, entityID model.ID, targetTime time.Time) error {
	var logs []model.BOMAuditLog
	if err := s.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ? AND changed_at <= ?", entityType, entityID, targetTime).
		Order("changed_at ASC").
		Find(&logs).Error; err != nil {
		return err
	}
	if len(logs) == 0 {
		return fmt.Errorf("未找到目标时间点之前的审计记录")
	}

	// 按字段聚合最终状态
	restored := make(map[string]string)
	for _, log := range logs {
		if log.FieldName != "" {
			restored[log.FieldName] = log.OldValue
		}
	}

	if len(restored) == 0 {
		return fmt.Errorf("无可恢复的字段数据")
	}

	updates := make(map[string]interface{})
	for field, val := range restored {
		updates[field] = val
	}

	tableName := "boms"
	if entityType == "bom_item" {
		tableName = "bom_items"
	}

	return s.db.WithContext(ctx).Table(tableName).Where("id = ?", entityID).Updates(updates).Error
}

// DiffFields 比较两个map并返回字段变更列表
func DiffFields(oldData, newData map[string]interface{}) []FieldChange {
	var changes []FieldChange
	for key, newVal := range newData {
		oldVal, exists := oldData[key]
		oldStr := ""
		newStr := ""
		if exists {
			oldBytes, _ := json.Marshal(oldVal)
			oldStr = string(oldBytes)
		}
		newBytes, _ := json.Marshal(newVal)
		newStr = string(newBytes)
		if oldStr != newStr {
			changes = append(changes, FieldChange{
				FieldName: key,
				OldValue:  oldStr,
				NewValue:  newStr,
			})
		}
	}
	return changes
}