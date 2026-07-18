package trace

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	return NewService(testutil.NewTestDB(t))
}

func TestRecord_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	aggID := model.NewUUID()
	corrID := model.NewUUID()
	userID := model.NewUUID()

	err := svc.Record(ctx, RecordInput{
		EventType:     "PURCHASE_CREATED",
		AggregateType: "purchase_order",
		AggregateID:   aggID,
		CorrelationID: &corrID,
		UserID:        &userID,
		EventData:     map[string]string{"order_no": "PO-001", "amount": "1000"},
		Metadata:      map[string]interface{}{"source": "test"},
	})
	if err != nil {
		t.Fatalf("Record error: %v", err)
	}

	var events []model.TraceabilityEvent
	if err := svc.db.Find(&events).Error; err != nil {
		t.Fatalf("query events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events count = %d, want 1", len(events))
	}
	ev := events[0]
	if ev.EventType != "PURCHASE_CREATED" {
		t.Errorf("EventType = %q, want %q", ev.EventType, "PURCHASE_CREATED")
	}
	if ev.AggregateType != "purchase_order" {
		t.Errorf("AggregateType = %q, want %q", ev.AggregateType, "purchase_order")
	}
	if ev.AggregateID != aggID.String() {
		t.Errorf("AggregateID = %q, want %q", ev.AggregateID, aggID)
	}
	if ev.CorrelationID == nil || *ev.CorrelationID != corrID {
		t.Errorf("CorrelationID = %v, want %v", ev.CorrelationID, corrID)
	}
	if ev.UserID == nil || *ev.UserID != userID {
		t.Errorf("UserID = %v, want %v", ev.UserID, userID)
	}
	if len(ev.EventData) == 0 {
		t.Error("EventData should not be empty")
	}
	if len(ev.Metadata) == 0 {
		t.Error("Metadata should not be empty")
	}
	if ev.EventID.IsEmpty() {
		t.Error("EventID should not be empty")
	}
	if ev.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
}

func TestRecord_MinimalFields(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	err := svc.Record(ctx, RecordInput{
		EventType:     "TEST_EVENT",
		AggregateType: "test",
		AggregateID:   model.NewUUID(),
		EventData:     "simple string",
	})
	if err != nil {
		t.Fatalf("Record with minimal fields error: %v", err)
	}
}

func TestRecord_InvalidEventData(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	err := svc.Record(ctx, RecordInput{
		EventType:     "TEST_EVENT",
		AggregateType: "test",
		AggregateID:   model.NewUUID(),
		EventData:     make(chan int),
	})
	if err == nil {
		t.Error("expected error for unmarshallable EventData")
	}
}

func TestTimeline_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	aggID := model.NewUUID()

	for i, et := range []string{"CREATED", "UPDATED", "DELETED"} {
		if err := svc.Record(ctx, RecordInput{
			EventType:     et,
			AggregateType: "test",
			AggregateID:   aggID,
			EventData:     map[string]int{"seq": i},
		}); err != nil {
			t.Fatalf("Record[%d] error: %v", i, err)
		}
	}

	events, err := svc.Timeline(ctx, "test", aggID)
	if err != nil {
		t.Fatalf("Timeline error: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("events count = %d, want 3", len(events))
	}
	if events[0].EventType != "CREATED" {
		t.Errorf("first event = %q, want %q", events[0].EventType, "CREATED")
	}
	if events[2].EventType != "DELETED" {
		t.Errorf("last event = %q, want %q", events[2].EventType, "DELETED")
	}
}

func TestTimeline_Empty(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	events, err := svc.Timeline(ctx, "nonexistent", model.NewUUID())
	if err != nil {
		t.Fatalf("Timeline error: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("events count = %d, want 0", len(events))
	}
}

func TestTimeline_FiltersByAggregateType(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	aggID := model.NewUUID()

	svc.Record(ctx, RecordInput{
		EventType:     "EVENT_A",
		AggregateType: "type_a",
		AggregateID:   aggID,
		EventData:     "a",
	})
	svc.Record(ctx, RecordInput{
		EventType:     "EVENT_B",
		AggregateType: "type_b",
		AggregateID:   aggID,
		EventData:     "b",
	})

	events, err := svc.Timeline(ctx, "type_a", aggID)
	if err != nil {
		t.Fatalf("Timeline error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events count = %d, want 1 (filtered by type)", len(events))
	}
	if events[0].EventType != "EVENT_A" {
		t.Errorf("event type = %q, want %q", events[0].EventType, "EVENT_A")
	}
}

func TestByCorrelation_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	corrID := model.NewUUID()

	for i := 0; i < 3; i++ {
		svc.Record(ctx, RecordInput{
			EventType:     "CORR_EVENT",
			AggregateType: "test",
			AggregateID:   model.NewUUID(),
			CorrelationID: &corrID,
			EventData:     map[string]int{"i": i},
		})
	}
	svc.Record(ctx, RecordInput{
		EventType:     "OTHER_EVENT",
		AggregateType: "test",
		AggregateID:   model.NewUUID(),
		EventData:     "no correlation",
	})

	events, err := svc.ByCorrelation(ctx, corrID)
	if err != nil {
		t.Fatalf("ByCorrelation error: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("events count = %d, want 3", len(events))
	}
}

func TestByCorrelation_NoneMatching(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	events, err := svc.ByCorrelation(ctx, model.NewUUID())
	if err != nil {
		t.Fatalf("ByCorrelation error: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("events count = %d, want 0", len(events))
	}
}

func TestRecord_MultipleEventsSameAggregate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	aggID := model.NewUUID()

	for i := 0; i < 10; i++ {
		err := svc.Record(ctx, RecordInput{
			EventType:     "BATCH_EVENT",
			AggregateType: "batch",
			AggregateID:   aggID,
			EventData:     map[string]int{"seq": i},
		})
		if err != nil {
			t.Fatalf("Record[%d] error: %v", i, err)
		}
	}

	events, err := svc.Timeline(ctx, "batch", aggID)
	if err != nil {
		t.Fatalf("Timeline error: %v", err)
	}
	if len(events) != 10 {
		t.Errorf("events count = %d, want 10", len(events))
	}
}
