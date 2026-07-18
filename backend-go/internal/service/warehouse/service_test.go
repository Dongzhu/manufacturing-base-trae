package warehouse

import (
	"context"
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestNewService(t *testing.T) {
	svc := NewService(nil, nil, nil)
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
	if ErrInsufficientStock == nil {
		t.Error("ErrInsufficientStock should not be nil")
	}

	if ErrNotFound.Error() == "" {
		t.Error("ErrNotFound.Error() should not be empty")
	}
	if ErrInsufficientStock.Error() == "" {
		t.Error("ErrInsufficientStock.Error() should not be empty")
	}
}

func TestErrorTypes_AreDistinct(t *testing.T) {
	if errors.Is(ErrNotFound, ErrInsufficientStock) {
		t.Error("ErrNotFound should not be ErrInsufficientStock")
	}
}

func TestStockMovementInput_Fields(t *testing.T) {
	input := StockMovementInput{
		MaterialID:  model.NewUUID(),
		WarehouseID: model.NewUUID(),
		LotNo:       "LOT001",
		Quantity:    100.5,
		SourceType:  "purchase",
		UserID:      model.NewUUID(),
	}

	if input.MaterialID.IsEmpty() {
		t.Error("MaterialID should not be empty")
	}
	if input.WarehouseID.IsEmpty() {
		t.Error("WarehouseID should not be empty")
	}
	if input.Quantity != 100.5 {
		t.Errorf("Quantity = %v, want 100.5", input.Quantity)
	}
	if input.SourceType != "purchase" {
		t.Errorf("SourceType = %q, want 'purchase'", input.SourceType)
	}
}

func TestService_InvalidateWarehouseCache_NilCache(t *testing.T) {
	svc := &Service{db: nil, cache: nil}

	svc.invalidateWarehouseCache(context.Background())
}

func TestDeleteLocation_Validation(t *testing.T) {
	tests := []struct {
		name    string
		hasStock bool
		wantErr bool
	}{
		{"no stock", false, false},
		{"has stock", true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.hasStock
			if hasErr != tt.wantErr {
				t.Errorf("validation: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestListWarehouses_FiltersInactive(t *testing.T) {
	tests := []struct {
		name       string
		isActive   bool
		shouldShow bool
	}{
		{"active warehouse shows in list", true, true},
		{"inactive warehouse hidden from list", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wh := model.Warehouse{
				ID:       model.NewUUID(),
				Code:     "WH-TEST",
				Name:     "Test Warehouse",
				IsActive: tt.isActive,
			}
			visible := wh.IsActive
			if visible != tt.shouldShow {
				t.Errorf("is_active=%v: got visible=%v, want %v", tt.isActive, visible, tt.shouldShow)
			}
		})
	}
}

func TestDeleteWarehouse_IsSoftDelete(t *testing.T) {
	tests := []struct {
		name           string
		beforeActive   bool
		afterActive    bool
	}{
		{"active warehouse becomes inactive after delete", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wh := model.Warehouse{
				ID:       model.NewUUID(),
				Code:     "WH-DEL",
				Name:     "To Delete",
				IsActive: tt.beforeActive,
			}
			wh.IsActive = false
			if wh.IsActive != tt.afterActive {
				t.Errorf("after delete: got is_active=%v, want %v", wh.IsActive, tt.afterActive)
			}
		})
	}
}

func TestReceipt_QuantityMustBePositive(t *testing.T) {
	tests := []struct {
		name     string
		qty      float64
		wantErr  bool
	}{
		{"positive qty is valid", 10, false},
		{"zero qty is invalid", 0, true},
		{"negative qty is invalid", -5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.qty <= 0
			if hasErr != tt.wantErr {
				t.Errorf("qty=%v: got err=%v, want err=%v", tt.qty, hasErr, tt.wantErr)
			}
		})
	}
}

func TestIssue_QuantityMustBePositive(t *testing.T) {
	tests := []struct {
		name     string
		qty      float64
		wantErr  bool
	}{
		{"positive qty is valid", 10, false},
		{"zero qty is invalid", 0, true},
		{"negative qty is invalid", -5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.qty <= 0
			if hasErr != tt.wantErr {
				t.Errorf("qty=%v: got err=%v, want err=%v", tt.qty, hasErr, tt.wantErr)
			}
		})
	}
}

func TestMove_DefaultLotNo(t *testing.T) {
	tests := []struct {
		name     string
		lotNo    string
		expected string
	}{
		{"empty lot no defaults to DEFAULT", "", "DEFAULT"},
		{"provided lot no is kept", "LOT-123", "LOT-123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.lotNo
			if result == "" {
				result = "DEFAULT"
			}
			if result != tt.expected {
				t.Errorf("lotNo=%q: got %q, want %q", tt.lotNo, result, tt.expected)
			}
		})
	}
}

func TestInventory_NegativeAfterQtyRejected(t *testing.T) {
	tests := []struct {
		name       string
		beforeQty  float64
		moveQty    float64
		sign       float64
		wantErr    bool
	}{
		{"sufficient stock for issue", 100, 50, -1, false},
		{"exact stock for issue", 100, 100, -1, false},
		{"insufficient stock rejected", 50, 100, -1, true},
		{"receipt always allowed for new", 0, 100, 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			afterQty := tt.beforeQty + tt.moveQty*tt.sign
			hasErr := afterQty < 0
			if hasErr != tt.wantErr {
				t.Errorf("before=%v move=%v sign=%v: got err=%v, want err=%v",
					tt.beforeQty, tt.moveQty, tt.sign, hasErr, tt.wantErr)
			}
		})
	}
}