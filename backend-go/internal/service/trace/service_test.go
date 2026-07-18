package trace

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestRecordInputStructure(t *testing.T) {
	userID := model.NewUUID()
	corrID := model.NewUUID()

	in := RecordInput{
		EventType:     "TEST_EVENT",
		AggregateType: "test_aggregate",
		AggregateID:   model.NewUUID(),
		CorrelationID: &corrID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"key1": "value1",
			"key2": 123,
		},
		Metadata: map[string]interface{}{
			"source": "test",
		},
	}

	if in.EventType != "TEST_EVENT" {
		t.Errorf("in.EventType = %q, want 'TEST_EVENT'", in.EventType)
	}
	if in.AggregateType != "test_aggregate" {
		t.Errorf("in.AggregateType = %q, want 'test_aggregate'", in.AggregateType)
	}
	if in.CorrelationID == nil {
		t.Error("in.CorrelationID should not be nil")
	} else if *in.CorrelationID != corrID {
		t.Errorf("in.CorrelationID = %q, want %q", *in.CorrelationID, corrID)
	}
	if in.UserID == nil {
		t.Error("in.UserID should not be nil")
	} else if *in.UserID != userID {
		t.Errorf("in.UserID = %q, want %q", *in.UserID, userID)
	}
}

func TestRecordInputNilFields(t *testing.T) {
	in := RecordInput{
		EventType:     "TEST_EVENT",
		AggregateType: "test_aggregate",
		AggregateID:   model.NewUUID(),
	}

	if in.CorrelationID != nil {
		t.Error("in.CorrelationID should be nil")
	}
	if in.UserID != nil {
		t.Error("in.UserID should be nil")
	}
	if in.EventData != nil {
		t.Error("in.EventData should be nil")
	}
	if in.Metadata != nil {
		t.Error("in.Metadata should be nil")
	}
}

func TestServiceCreation(t *testing.T) {
	s := NewService(nil)
	if s == nil {
		t.Error("NewService should not return nil")
	}
}

func TestEventTypeValidation(t *testing.T) {
	validTypes := []string{
		"CONTRACT_CREATED",
		"CONTRACT_SIGNED",
		"PURCHASE_CREATED",
		"PURCHASE_APPROVED",
		"PRODUCTION_STARTED",
		"INSPECTION_PASSED",
	}

	for _, et := range validTypes {
		t.Run(et, func(t *testing.T) {
			in := RecordInput{
				EventType:     et,
				AggregateType: "test",
				AggregateID:   model.NewUUID(),
			}
			if in.EventType == "" {
				t.Errorf("EventType should not be empty")
			}
		})
	}
}

func TestAggregateIDValidation(t *testing.T) {
	id := model.NewUUID()
	if id.IsEmpty() {
		t.Error("AggregateID should not be empty")
	}

	emptyID := model.ID("")
	if !emptyID.IsEmpty() {
		t.Error("Empty ID should be considered empty")
	}
}