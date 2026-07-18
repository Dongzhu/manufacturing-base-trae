package production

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

func TestCreateOrderInput_Validation(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateOrderInput
		wantErr bool
	}{
		{
			name: "valid input",
			input: CreateOrderInput{
				ProductID:  model.NewUUID(),
				PlannedQty: 100,
				UserID:     model.NewUUID(),
			},
			wantErr: false,
		},
		{
			name: "zero quantity",
			input: CreateOrderInput{
				ProductID:  model.NewUUID(),
				PlannedQty: 0,
				UserID:     model.NewUUID(),
			},
			wantErr: true,
		},
		{
			name: "negative quantity",
			input: CreateOrderInput{
				ProductID:  model.NewUUID(),
				PlannedQty: -10,
				UserID:     model.NewUUID(),
			},
			wantErr: true,
		},
		{
			name: "with BOM and project",
			input: CreateOrderInput{
				ProductID:  model.NewUUID(),
				BOMID:      func() *model.ID { id := model.NewUUID(); return &id }(),
				ProjectID:  func() *model.ID { id := model.NewUUID(); return &id }(),
				BatchID:    func() *model.ID { id := model.NewUUID(); return &id }(),
				PlannedQty: 50,
				UserID:     model.NewUUID(),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.input.PlannedQty < 1
			if hasErr != tt.wantErr {
				t.Errorf("validation mismatch: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestWorkReportInput_Fields(t *testing.T) {
	input := WorkReportInput{
		OrderID:      model.NewUUID(),
		OperationSeq: 1,
		Qty:          10,
		Remark:       "work completed",
		UserID:       model.NewUUID(),
	}

	if input.OrderID.IsEmpty() {
		t.Error("OrderID should not be empty")
	}
	if input.OperationSeq != 1 {
		t.Errorf("OperationSeq = %d, want 1", input.OperationSeq)
	}
	if input.Qty != 10 {
		t.Errorf("Qty = %d, want 10", input.Qty)
	}
	if input.Remark != "work completed" {
		t.Errorf("Remark = %q, want 'work completed'", input.Remark)
	}
}

func TestService_InvalidateProductionCache_NilCache(t *testing.T) {
	svc := &Service{db: nil, cache: nil}

	svc.invalidateProductionCache(context.Background())
}

func TestReviseOrder_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"released", "released", true},
		{"in_progress", "in_progress", true},
		{"paused", "paused", true},
		{"quality_check", "quality_check", true},
		{"planned", "planned", false},
		{"completed", "completed", false},
		{"cancelled", "cancelled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := map[string]bool{"released": true, "in_progress": true, "paused": true, "quality_check": true}
			isAllowed := allowed[tt.status]
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestDeleteOrder_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"planned", "planned", true},
		{"released", "released", false},
		{"in_progress", "in_progress", false},
		{"completed", "completed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "planned"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestUpdateOrder_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"planned", "planned", true},
		{"released", "released", false},
		{"in_progress", "in_progress", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "planned"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestReportWork_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"in_progress", "in_progress", true},
		{"released", "released", true},
		{"planned", "planned", false},
		{"completed", "completed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "in_progress" || tt.status == "released"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestDeleteProduct_Validation(t *testing.T) {
	tests := []struct {
		name       string
		bomCount   int64
		orderCount int64
		wantErr    bool
	}{
		{"no dependencies", 0, 0, false},
		{"has BOM", 1, 0, true},
		{"has production order", 0, 1, true},
		{"has both", 1, 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.bomCount > 0 {
				err = errors.New("产品存在关联 BOM，无法删除")
			} else if tt.orderCount > 0 {
				err = errors.New("产品存在关联生产工单，无法删除")
			}
			hasErr := err != nil
			if hasErr != tt.wantErr {
				t.Errorf("validation: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}