package bomguard

import (
	"context"
	"encoding/json"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// AuditLogService 操作日志服务
type AuditLogService struct {
	db *gorm.DB
}

// NewAuditLogService
func NewAuditLogService(db *gorm.DB) *AuditLogService {
	return &AuditLogService{db: db}
}

// RecordInput
type RecordInput struct {
	SessionID  *string
	ActorID    string
	Action     string
	EntityType string
	EntityID   *string
	BOMID      *string
	BOMScope   *string
	Result     string
	ErrorMsg   string
	Payload    interface{}
	IP         string
	UserAgent  string
}

// Record
func (s *AuditLogService) Record(ctx context.Context, in RecordInput) error {
	return s.RecordTx(ctx, s.db, in)
}

// RecordWithTx 在指定事务中记录审计日志
// 用于确保审计日志与业务操作在同一事务中
func (s *AuditLogService) RecordWithTx(tx *gorm.DB, in RecordInput) error {
	log := model.BOMGuardOperationLog{
		ID:         string(model.NewUUID()),
		SessionID:  in.SessionID,
		ActorID:    in.ActorID,
		Action:     in.Action,
		EntityType: in.EntityType,
		EntityID:   in.EntityID,
		BOMID:      in.BOMID,
		BOMScope:   in.BOMScope,
		Result:     in.Result,
		ErrorMsg:   in.ErrorMsg,
		IP:         in.IP,
		UserAgent:  in.UserAgent,
		CreatedAt:  nowUTC(),
	}
	if in.Payload != nil {
		b, _ := json.Marshal(in.Payload)
		log.Payload = b
	}
	return tx.Create(&log).Error
}

// RecordTx
func (s *AuditLogService) RecordTx(ctx context.Context, tx *gorm.DB, in RecordInput) error {
	log := model.BOMGuardOperationLog{
		ID:         string(model.NewUUID()),
		SessionID:  in.SessionID,
		ActorID:    in.ActorID,
		Action:     in.Action,
		EntityType: in.EntityType,
		EntityID:   in.EntityID,
		BOMID:      in.BOMID,
		BOMScope:   in.BOMScope,
		Result:     in.Result,
		ErrorMsg:   in.ErrorMsg,
		IP:         in.IP,
		UserAgent:  in.UserAgent,
		CreatedAt:  nowUTC(),
	}
	if in.Payload != nil {
		b, _ := json.Marshal(in.Payload)
		log.Payload = b
	}
	return tx.WithContext(ctx).Create(&log).Error
}

// ListFilter
type ListFilter struct {
	ActorID   string
	BOMID     string
	Action    string
	SessionID string
	StartTime *int64
	EndTime   *int64
	Page      int
	PageSize  int
}

// List
func (s *AuditLogService) List(ctx context.Context, f ListFilter) ([]model.BOMGuardOperationLog, int64, error) {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	q := s.db.WithContext(ctx).Model(&model.BOMGuardOperationLog{})
	if f.ActorID != "" {
		q = q.Where("actor_id = ?", f.ActorID)
	}
	if f.BOMID != "" {
		q = q.Where("bom_id = ?", f.BOMID)
	}
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.SessionID != "" {
		q = q.Where("session_id = ?", f.SessionID)
	}
	if f.StartTime != nil {
		q = q.Where("created_at >= FROM_UNIXTIME(?)", *f.StartTime/1000)
	}
	if f.EndTime != nil {
		q = q.Where("created_at <= FROM_UNIXTIME(?)", *f.EndTime/1000)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.BOMGuardOperationLog
	err := q.Order("created_at DESC").Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).Find(&logs).Error
	return logs, total, err
}
