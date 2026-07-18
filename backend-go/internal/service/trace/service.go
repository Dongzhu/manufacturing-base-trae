package trace

import (
	"context"
	"encoding/json"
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
	EventType     string
	AggregateType string
	AggregateID   model.ID
	CorrelationID *model.ID
	UserID        *model.ID
	EventData     interface{}
	Metadata      map[string]interface{}
}

func (s *Service) Record(ctx context.Context, in RecordInput) error {
	data, err := json.Marshal(in.EventData)
	if err != nil {
		return err
	}
	var meta []byte
	if in.Metadata != nil {
		meta, _ = json.Marshal(in.Metadata)
	}
	ev := model.TraceabilityEvent{
		ID:            model.NewUUID(),
		EventID:       model.NewUUID(),
		EventType:     in.EventType,
		AggregateType: in.AggregateType,
		AggregateID:   in.AggregateID.String(),
		CorrelationID: in.CorrelationID,
		EventData:     data,
		Metadata:      meta,
		UserID:        in.UserID,
		OccurredAt:    time.Now(),
	}
	return s.db.WithContext(ctx).Create(&ev).Error
}

func (s *Service) Timeline(ctx context.Context, aggregateType string, aggregateID model.ID) ([]model.TraceabilityEvent, error) {
	var events []model.TraceabilityEvent
	err := s.db.WithContext(ctx).
		Where("aggregate_type = ? AND aggregate_id = ?", aggregateType, aggregateID).
		Order("occurred_at ASC").
		Find(&events).Error
	return events, err
}

func (s *Service) ByCorrelation(ctx context.Context, correlationID model.ID) ([]model.TraceabilityEvent, error) {
	var events []model.TraceabilityEvent
	err := s.db.WithContext(ctx).
		Where("correlation_id = ?", correlationID).
		Order("occurred_at ASC").
		Find(&events).Error
	return events, err
}
