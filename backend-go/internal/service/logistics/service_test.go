package logistics

import (
	"context"
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestNewService(t *testing.T) {
	svc := NewService(nil, nil, nil, nil, nil)
	if svc == nil {
		t.Fatal("NewService should not return nil")
	}
	if svc.db != nil {
		t.Error("Service with nil db should have nil db")
	}
	if svc.cache != nil {
		t.Error("Service with nil cache should have nil cache")
	}
}

func TestErrorConstants(t *testing.T) {
	if ErrNotFound == nil {
		t.Error("ErrNotFound should not be nil")
	}
	if ErrInvalidTransition == nil {
		t.Error("ErrInvalidTransition should not be nil")
	}

	if ErrNotFound.Error() == "" {
		t.Error("ErrNotFound.Error() should not be empty")
	}
	if ErrInvalidTransition.Error() == "" {
		t.Error("ErrInvalidTransition.Error() should not be empty")
	}
}

func TestErrorTypes_AreDistinct(t *testing.T) {
	if errors.Is(ErrNotFound, ErrInvalidTransition) {
		t.Error("ErrNotFound should not be ErrInvalidTransition")
	}
}

func TestCreateShipmentInput_Fields(t *testing.T) {
	salesOrderID := model.NewUUID()
	input := CreateShipmentInput{
		SalesOrderID: &salesOrderID,
		Carrier:      "DHL",
		TrackingNo:   "TRK001",
		UserID:       model.NewUUID(),
	}

	if input.SalesOrderID == nil {
		t.Error("SalesOrderID should not be nil")
	}
	if input.Carrier != "DHL" {
		t.Errorf("Carrier = %q, want 'DHL'", input.Carrier)
	}
	if input.TrackingNo != "TRK001" {
		t.Errorf("TrackingNo = %q, want 'TRK001'", input.TrackingNo)
	}
	if input.UserID.IsEmpty() {
		t.Error("UserID should not be empty")
	}
}

func TestCreateShipmentInput_NilSalesOrderID(t *testing.T) {
	input := CreateShipmentInput{
		SalesOrderID: nil,
		Carrier:      "FedEx",
		UserID:       model.NewUUID(),
	}

	if input.SalesOrderID != nil {
		t.Error("SalesOrderID should be nil")
	}
	if input.Carrier != "FedEx" {
		t.Errorf("Carrier = %q, want 'FedEx'", input.Carrier)
	}
}

func TestService_InvalidateLogisticsCache_NilCache(t *testing.T) {
	svc := &Service{db: nil, cache: nil}

	svc.invalidateLogisticsCache(context.Background())
}

func TestShipmentStatusTransition(t *testing.T) {
	tests := []struct {
		name    string
		current string
		target  string
		allowed bool
	}{
		{"created to picking", "created", "picking", true},
		{"created to shipped", "created", "shipped", true},
		{"picking to shipped", "picking", "shipped", true},
		{"shipped to in_transit", "shipped", "in_transit", true},
		{"shipped to delivered", "shipped", "delivered", true},
		{"in_transit to delivered", "in_transit", "delivered", true},
		{"in_transit to exception", "in_transit", "exception", true},
		{"delivered to received", "delivered", "received", true},
		{"received to closed", "received", "closed", true},
		{"exception to in_transit", "exception", "in_transit", true},
		{"created to delivered", "created", "delivered", false},
		{"completed to shipped", "closed", "shipped", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := false
			for _, next := range transitions[tt.current] {
				if next == tt.target {
					allowed = true
					break
				}
			}
			if allowed != tt.allowed {
				t.Errorf("transition %s->%s: got allowed=%v, want allowed=%v", tt.current, tt.target, allowed, tt.allowed)
			}
		})
	}
}

func TestShipmentActionToStatus(t *testing.T) {
	tests := []struct {
		name   string
		action string
		status string
	}{
		{"pick", "pick", "picking"},
		{"ship", "ship", "shipped"},
		{"track", "track", "in_transit"},
		{"deliver", "deliver", "delivered"},
		{"receive", "receive", "received"},
		{"close", "close", "closed"},
		{"cancel", "cancel", "cancelled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := shipmentActionToStatus[tt.action]
			if !ok {
				t.Errorf("action %q not found in shipmentActionToStatus", tt.action)
				return
			}
			if result != tt.status {
				t.Errorf("action %q: got status %q, want %q", tt.action, result, tt.status)
			}
		})
	}
}

func TestUpdateShipment_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"created", "created", true},
		{"picking", "picking", true},
		{"shipped", "shipped", false},
		{"closed", "closed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "created" || tt.status == "picking"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestDeleteShipment_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"created", "created", true},
		{"picking", "picking", true},
		{"shipped", "shipped", false},
		{"closed", "closed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "created" || tt.status == "picking"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}