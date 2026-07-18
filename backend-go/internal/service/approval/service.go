package approval

import (
	"context"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type RecordInput struct {
	EntityType string
	EntityID   model.ID
	Action     string
	FromStatus string
	ToStatus   string
	ActorID    model.ID
	Comment    string
}

func (s *Service) Record(ctx context.Context, in RecordInput) error {
	rec := model.ApprovalRecord{
		ID:         model.NewUUID(),
		EntityType: in.EntityType,
		EntityID:   in.EntityID,
		Action:     in.Action,
		FromStatus: in.FromStatus,
		ToStatus:   in.ToStatus,
		ActorID:    in.ActorID,
		Comment:    in.Comment,
		CreatedAt:  time.Now(),
	}
	return s.db.WithContext(ctx).Create(&rec).Error
}

func (s *Service) ListByEntity(ctx context.Context, entityType string, entityID model.ID) ([]model.ApprovalRecord, error) {
	var records []model.ApprovalRecord
	err := s.db.WithContext(ctx).
		Preload("Actor").
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at ASC").
		Find(&records).Error
	return records, err
}
