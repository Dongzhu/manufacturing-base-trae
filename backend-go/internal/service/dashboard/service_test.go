package dashboard

import (
	"testing"
	"time"
)

func TestScopeInfoStructure(t *testing.T) {
	scope := ScopeInfo{
		ProjectID:     "proj-123",
		BatchID:       "batch-456",
		CorrelationID: "corr-789",
	}

	if scope.ProjectID != "proj-123" {
		t.Errorf("scope.ProjectID = %q, want 'proj-123'", scope.ProjectID)
	}
	if scope.BatchID != "batch-456" {
		t.Errorf("scope.BatchID = %q, want 'batch-456'", scope.BatchID)
	}
	if scope.CorrelationID != "corr-789" {
		t.Errorf("scope.CorrelationID = %q, want 'corr-789'", scope.CorrelationID)
	}
}

func TestScopeInfoEmpty(t *testing.T) {
	scope := ScopeInfo{}

	if scope.ProjectID != "" {
		t.Errorf("empty scope.ProjectID should be empty, got %q", scope.ProjectID)
	}
	if scope.BatchID != "" {
		t.Errorf("empty scope.BatchID should be empty, got %q", scope.BatchID)
	}
	if scope.CorrelationID != "" {
		t.Errorf("empty scope.CorrelationID should be empty, got %q", scope.CorrelationID)
	}
}

func TestSummaryStructure(t *testing.T) {
	now := time.Now()
	summary := Summary{
		Scope:              &ScopeInfo{ProjectID: "proj-1"},
		ContextLabel:       "Project 1",
		FlowProgress:       50,
		PurchaseOrders:     10,
		ProductionOrders:   5,
		PendingInspections: 3,
		InventoryItems:     100,
		LowStockItems:      5,
		ShipmentsInTransit: 2,
		UnpaidInvoices:     1,
		InspectionPassRate: 95.5,
		Projects:           20,
		Contracts:          50,
		ShipmentsTotal:     100,
		Installations:      15,
		ContractsPending:   10,
		ShipmentsDelivered: 90,
		InstallationsPending: 5,
		GeneratedAt:         now,
	}

	if summary.FlowProgress != 50 {
		t.Errorf("summary.FlowProgress = %d, want 50", summary.FlowProgress)
	}
	if summary.PurchaseOrders != 10 {
		t.Errorf("summary.PurchaseOrders = %d, want 10", summary.PurchaseOrders)
	}
	if summary.InspectionPassRate != 95.5 {
		t.Errorf("summary.InspectionPassRate = %v, want 95.5", summary.InspectionPassRate)
	}
	if summary.Projects != 20 {
		t.Errorf("summary.Projects = %d, want 20", summary.Projects)
	}
	if summary.Contracts != 50 {
		t.Errorf("summary.Contracts = %d, want 50", summary.Contracts)
	}
	if summary.GeneratedAt != now {
		t.Errorf("summary.GeneratedAt mismatch")
	}
}

func TestRecentOrderStructure(t *testing.T) {
	now := time.Now()
	order := RecentOrder{
		ID:            "order-1",
		OrderNo:       "PO-2024-001",
		Type:          "purchase",
		Status:        "approved",
		Amount:        1000.0,
		CorrelationID: "corr-1",
		CreatedAt:     now,
	}

	if order.ID != "order-1" {
		t.Errorf("order.ID = %q, want 'order-1'", order.ID)
	}
	if order.OrderNo != "PO-2024-001" {
		t.Errorf("order.OrderNo = %q, want 'PO-2024-001'", order.OrderNo)
	}
	if order.Type != "purchase" {
		t.Errorf("order.Type = %q, want 'purchase'", order.Type)
	}
	if order.Amount != 1000.0 {
		t.Errorf("order.Amount = %v, want 1000.0", order.Amount)
	}
}

func TestRecentActivityStructure(t *testing.T) {
	now := time.Now()
	activity := RecentActivity{
		ID:            "act-1",
		EntityType:    "purchase_order",
		DocNo:         "PO-2024-001",
		Action:        "created",
		Status:        "draft",
		Stage:         "procurement",
		CorrelationID: "corr-1",
		OccurredAt:    now,
	}

	if activity.ID != "act-1" {
		t.Errorf("activity.ID = %q, want 'act-1'", activity.ID)
	}
	if activity.EntityType != "purchase_order" {
		t.Errorf("activity.EntityType = %q, want 'purchase_order'", activity.EntityType)
	}
	if activity.DocNo != "PO-2024-001" {
		t.Errorf("activity.DocNo = %q, want 'PO-2024-001'", activity.DocNo)
	}
	if activity.Action != "created" {
		t.Errorf("activity.Action = %q, want 'created'", activity.Action)
	}
}

func TestPipelineStageStructure(t *testing.T) {
	stage := PipelineStage{
		Key:    "purchase",
		Label:  "采购",
		Count:  10,
		Status: "active",
	}

	if stage.Key != "purchase" {
		t.Errorf("stage.Key = %q, want 'purchase'", stage.Key)
	}
	if stage.Label != "采购" {
		t.Errorf("stage.Label = %q, want '采购'", stage.Label)
	}
	if stage.Count != 10 {
		t.Errorf("stage.Count = %d, want 10", stage.Count)
	}
	if stage.Status != "active" {
		t.Errorf("stage.Status = %q, want 'active'", stage.Status)
	}
}

func TestServiceCreation(t *testing.T) {
	s := NewService(nil, nil)
	if s == nil {
		t.Error("NewService should not return nil")
	}
}

func TestPipelineStatusValues(t *testing.T) {
	statuses := []string{"active", "warning", "error", "success"}

	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			stage := PipelineStage{Status: status}
			if stage.Status != status {
				t.Errorf("stage.Status = %q, want %q", stage.Status, status)
			}
		})
	}
}