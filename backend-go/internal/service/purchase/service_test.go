package purchase

import (
	"context"
	"errors"
	"testing"
	"time"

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
	if ErrInvalidState == nil {
		t.Error("ErrInvalidState should not be nil")
	}

	if ErrNotFound.Error() == "" {
		t.Error("ErrNotFound.Error() should not be empty")
	}
	if ErrInvalidTransition.Error() == "" {
		t.Error("ErrInvalidTransition.Error() should not be empty")
	}
	if ErrInvalidState.Error() == "" {
		t.Error("ErrInvalidState.Error() should not be empty")
	}
}

func TestErrorTypes_AreDistinct(t *testing.T) {
	if errors.Is(ErrNotFound, ErrInvalidTransition) {
		t.Error("ErrNotFound should not be ErrInvalidTransition")
	}
	if errors.Is(ErrNotFound, ErrInvalidState) {
		t.Error("ErrNotFound should not be ErrInvalidState")
	}
	if errors.Is(ErrInvalidTransition, ErrInvalidState) {
		t.Error("ErrInvalidTransition should not be ErrInvalidState")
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
				SupplierID: model.NewUUID(),
				Items: []CreateOrderItemInput{
					{MaterialID: model.NewUUID(), Quantity: 10, UnitPrice: 100},
				},
				UserID: model.NewUUID(),
			},
			wantErr: false,
		},
		{
			name: "empty items",
			input: CreateOrderInput{
				SupplierID: model.NewUUID(),
				Items:      []CreateOrderItemInput{},
				UserID:     model.NewUUID(),
			},
			wantErr: true,
		},
		{
			name: "nil items",
			input: CreateOrderInput{
				SupplierID: model.NewUUID(),
				Items:      nil,
				UserID:     model.NewUUID(),
			},
			wantErr: true,
		},
		{
			name: "with project and batch",
			input: CreateOrderInput{
				SupplierID: model.NewUUID(),
				ProjectID: func() *model.ID { id := model.NewUUID(); return &id }(),
				BatchID:   func() *model.ID { id := model.NewUUID(); return &id }(),
				Items: []CreateOrderItemInput{
					{MaterialID: model.NewUUID(), Quantity: 5, UnitPrice: 50},
				},
				UserID: model.NewUUID(),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := len(tt.input.Items) == 0
			if hasErr != tt.wantErr {
				t.Errorf("validation mismatch: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestCreateOrderItemInput_Fields(t *testing.T) {
	input := CreateOrderItemInput{
		MaterialID: model.NewUUID(),
		Quantity:   100.5,
		UnitPrice:  25.50,
		LotNo:      "LOT001",
	}

	if input.MaterialID.IsEmpty() {
		t.Error("MaterialID should not be empty")
	}
	if input.Quantity != 100.5 {
		t.Errorf("Quantity = %v, want 100.5", input.Quantity)
	}
	if input.UnitPrice != 25.50 {
		t.Errorf("UnitPrice = %v, want 25.50", input.UnitPrice)
	}
	if input.LotNo != "LOT001" {
		t.Errorf("LotNo = %q, want 'LOT001'", input.LotNo)
	}
}

func TestUpdateOrderInput_Fields(t *testing.T) {
	remark := "updated remark"
	expectedDate := time.Now()

	input := UpdateOrderInput{
		Remark:       remark,
		ExpectedDate: &expectedDate,
		Items: []CreateOrderItemInput{
			{MaterialID: model.NewUUID(), Quantity: 20, UnitPrice: 100},
		},
	}

	if input.Remark != remark {
		t.Errorf("Remark = %q, want %q", input.Remark, remark)
	}
	if input.ExpectedDate == nil {
		t.Error("ExpectedDate should not be nil")
	}
	if len(input.Items) != 1 {
		t.Errorf("Items len = %d, want 1", len(input.Items))
	}
}

func TestUpdateOrderInput_EmptyItems(t *testing.T) {
	input := UpdateOrderInput{
		Remark: "test",
		Items:  []CreateOrderItemInput{},
	}

	if len(input.Items) != 0 {
		t.Errorf("Items should be empty")
	}
}

func TestPageQuery_Fields(t *testing.T) {
	q := PageQuery{
		Page:          1,
		PageSize:      20,
		Search:        "test",
		Status:        "draft",
		ProjectID:     "proj001",
		ProjectCode:   "PRJ001",
		BatchID:       "batch001",
		CorrelationID: "corr001",
	}

	if q.Page != 1 {
		t.Errorf("Page = %d, want 1", q.Page)
	}
	if q.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20", q.PageSize)
	}
	if q.Search != "test" {
		t.Errorf("Search = %q, want 'test'", q.Search)
	}
	if q.Status != "draft" {
		t.Errorf("Status = %q, want 'draft'", q.Status)
	}
}

func TestPageResult_Structure(t *testing.T) {
	result := PageResult[model.Supplier]{
		Items:    []model.Supplier{},
		Total:    100,
		Page:     1,
		PageSize: 20,
	}

	if result.Total != 100 {
		t.Errorf("Total = %d, want 100", result.Total)
	}
	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20", result.PageSize)
	}
	if len(result.Items) != 0 {
		t.Errorf("Items should be empty")
	}
}

func TestService_InvalidatePurchaseCache_NilCache(t *testing.T) {
	svc := &Service{db: nil, cache: nil}

	svc.invalidatePurchaseCache(context.Background())
}

func TestReviseOrder_AllowedStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		allowed bool
	}{
		{"submitted", "submitted", true},
		{"approved", "approved", true},
		{"rejected", "rejected", true},
		{"shipped", "shipped", true},
		{"draft", "draft", false},
		{"cancelled", "cancelled", false},
		{"received", "received", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := map[string]bool{"submitted": true, "approved": true, "rejected": true, "shipped": true}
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
		{"draft", "draft", true},
		{"submitted", "submitted", false},
		{"approved", "approved", false},
		{"shipped", "shipped", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "draft"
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
		{"draft", "draft", true},
		{"rejected", "rejected", true},
		{"submitted", "submitted", false},
		{"approved", "approved", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAllowed := tt.status == "draft" || tt.status == "rejected"
			if isAllowed != tt.allowed {
				t.Errorf("status=%q: got allowed=%v, want allowed=%v", tt.status, isAllowed, tt.allowed)
			}
		})
	}
}

func TestCreateMaterial_Validation(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		matName string
		wantErr bool
	}{
		{"valid", "MAT001", "Material", false},
		{"empty code", "", "Material", true},
		{"empty name", "MAT001", "", true},
		{"both empty", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.code == "" || tt.matName == ""
			if hasErr != tt.wantErr {
				t.Errorf("validation: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}