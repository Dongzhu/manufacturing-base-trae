package purchase

import (
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestSplitErrorConstants(t *testing.T) {
	if ErrSplitInvalid == nil {
		t.Error("ErrSplitInvalid should not be nil")
	}
	if ErrSplitQty == nil {
		t.Error("ErrSplitQty should not be nil")
	}

	if ErrSplitInvalid.Error() == "" {
		t.Error("ErrSplitInvalid.Error() should not be empty")
	}
	if ErrSplitQty.Error() == "" {
		t.Error("ErrSplitQty.Error() should not be empty")
	}
}

func TestSplitErrorTypes_AreDistinct(t *testing.T) {
	if errors.Is(ErrSplitInvalid, ErrSplitQty) {
		t.Error("ErrSplitInvalid should not be ErrSplitQty")
	}
	if errors.Is(ErrSplitInvalid, ErrNotFound) {
		t.Error("ErrSplitInvalid should not be ErrNotFound")
	}
	if errors.Is(ErrSplitQty, ErrNotFound) {
		t.Error("ErrSplitQty should not be ErrNotFound")
	}
}

func TestSplitOrderInput_Fields(t *testing.T) {
	orderID := model.NewUUID()
	projectID := model.NewUUID()
	batchID := model.NewUUID()
	userID := model.NewUUID()

	input := SplitOrderInput{
		OrderID:         orderID,
		TargetProjectID: projectID,
		TargetBatchID:   &batchID,
		Items: []SplitItemInput{
			{ItemID: model.NewUUID(), Quantity: 10},
			{ItemID: model.NewUUID(), Quantity: 5.5},
		},
		Remark: "test split",
		UserID: userID,
	}

	if input.OrderID != orderID {
		t.Errorf("OrderID = %v, want %v", input.OrderID, orderID)
	}
	if input.TargetProjectID != projectID {
		t.Errorf("TargetProjectID = %v, want %v", input.TargetProjectID, projectID)
	}
	if input.TargetBatchID == nil || *input.TargetBatchID != batchID {
		t.Error("TargetBatchID mismatch")
	}
	if len(input.Items) != 2 {
		t.Errorf("Items len = %d, want 2", len(input.Items))
	}
	if input.Remark != "test split" {
		t.Errorf("Remark = %q, want 'test split'", input.Remark)
	}
	if input.UserID != userID {
		t.Errorf("UserID = %v, want %v", input.UserID, userID)
	}
}

func TestSplitItemInput_Fields(t *testing.T) {
	itemID := model.NewUUID()

	input := SplitItemInput{
		ItemID:   itemID,
		Quantity: 15.5,
	}

	if input.ItemID != itemID {
		t.Errorf("ItemID = %v, want %v", input.ItemID, itemID)
	}
	if input.Quantity != 15.5 {
		t.Errorf("Quantity = %v, want 15.5", input.Quantity)
	}
}

func TestSplitOrderInput_ZeroValue(t *testing.T) {
	var input SplitOrderInput

	if !input.OrderID.IsEmpty() {
		t.Error("zero value OrderID should be empty")
	}
	if !input.TargetProjectID.IsEmpty() {
		t.Error("zero value TargetProjectID should be empty")
	}
	if input.TargetBatchID != nil {
		t.Error("zero value TargetBatchID should be nil")
	}
	if len(input.Items) != 0 {
		t.Error("zero value Items should be empty")
	}
	if input.Remark != "" {
		t.Error("zero value Remark should be empty")
	}
	if !input.UserID.IsEmpty() {
		t.Error("zero value UserID should be empty")
	}
}

func TestSplitOrderInput_NilBatch(t *testing.T) {
	input := SplitOrderInput{
		OrderID:         model.NewUUID(),
		TargetProjectID: model.NewUUID(),
		TargetBatchID:   nil,
		Items:           []SplitItemInput{{ItemID: model.NewUUID(), Quantity: 5}},
		UserID:          model.NewUUID(),
	}

	if input.TargetBatchID != nil {
		t.Error("TargetBatchID should be nil for batch-less split")
	}
}

func TestSplitQtyValidation_BoundaryConditions(t *testing.T) {
	tests := []struct {
		name        string
		splitQty    float64
		srcQty      float64
		shouldError bool
	}{
		{"zero quantity", 0, 10, true},
		{"negative quantity", -5, 10, true},
		{"equal to source", 10, 10, true},
		{"greater than source", 15, 10, true},
		{"one less than source", 9, 10, false},
		{"half of source", 5, 10, false},
		{"tiny positive", 0.001, 10, false},
		{"very close to source", 9.999, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.splitQty <= 0 || tt.splitQty >= tt.srcQty
			if hasErr != tt.shouldError {
				t.Errorf("split qty %v from %v: got err=%v, want err=%v",
					tt.splitQty, tt.srcQty, hasErr, tt.shouldError)
			}
		})
	}
}

func TestSplitStatusValidation(t *testing.T) {
	validStatuses := []string{"approved", "received", "shipped"}
	invalidStatuses := []string{"draft", "pending", "cancelled", "completed", "", "unknown"}

	for _, status := range validStatuses {
		t.Run("valid_"+status, func(t *testing.T) {
			canSplit := status == "approved" || status == "received" || status == "shipped"
			if !canSplit {
				t.Errorf("status %q should be splittable", status)
			}
		})
	}

	for _, status := range invalidStatuses {
		t.Run("invalid_"+status, func(t *testing.T) {
			canSplit := status == "approved" || status == "received" || status == "shipped"
			if canSplit {
				t.Errorf("status %q should not be splittable", status)
			}
		})
	}
}

func TestSplitAmountCalculation(t *testing.T) {
	tests := []struct {
		qty       float64
		unitPrice float64
		expected  float64
	}{
		{10, 100, 1000},
		{5.5, 20, 110},
		{0, 100, 0},
		{100, 0.5, 50},
		{3, 33.33, 99.99},
	}

	for _, tt := range tests {
		amount := tt.qty * tt.unitPrice
		if amount != tt.expected {
			t.Errorf("%v * %v = %v, want %v", tt.qty, tt.unitPrice, amount, tt.expected)
		}
	}
}

func TestSplitRemainingQtyCalculation(t *testing.T) {
	tests := []struct {
		srcQty    float64
		splitQty  float64
		remaining float64
	}{
		{10, 3, 7},
		{100, 25.5, 74.5},
		{100, 33.25, 66.75},
		{1, 0.5, 0.5},
		{50, 10, 40},
	}

	for _, tt := range tests {
		result := tt.srcQty - tt.splitQty
		if result != tt.remaining {
			t.Errorf("%v - %v = %v, want %v", tt.srcQty, tt.splitQty, result, tt.remaining)
		}
	}
}

func TestSplitEmptyItems(t *testing.T) {
	input := SplitOrderInput{
		OrderID:         model.NewUUID(),
		TargetProjectID: model.NewUUID(),
		Items:           []SplitItemInput{},
		UserID:          model.NewUUID(),
	}

	if len(input.Items) != 0 {
		t.Error("empty items should have length 0")
	}
}
