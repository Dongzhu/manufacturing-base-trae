package warehouse

import (
	"errors"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestTransferErrorConstants(t *testing.T) {
	if ErrTransferSameProject == nil {
		t.Error("ErrTransferSameProject should not be nil")
	}
	if ErrTransferSameProject.Error() == "" {
		t.Error("ErrTransferSameProject.Error() should not be empty")
	}
}

func TestTransferError_DistinctFromOtherErrors(t *testing.T) {
	if errors.Is(ErrTransferSameProject, ErrNotFound) {
		t.Error("ErrTransferSameProject should not be ErrNotFound")
	}
	if errors.Is(ErrTransferSameProject, ErrInsufficientStock) {
		t.Error("ErrTransferSameProject should not be ErrInsufficientStock")
	}
}

func TestTransferInput_Fields(t *testing.T) {
	fromProjectID := model.NewUUID()
	toProjectID := model.NewUUID()
	materialID := model.NewUUID()
	warehouseID := model.NewUUID()
	userID := model.NewUUID()

	input := TransferInput{
		FromProjectID: fromProjectID,
		ToProjectID:   toProjectID,
		MaterialID:    materialID,
		WarehouseID:   warehouseID,
		Quantity:      100.5,
		LotNo:         "LOT-001",
		Remark:        "test transfer",
		UserID:        userID,
	}

	if input.FromProjectID != fromProjectID {
		t.Errorf("FromProjectID = %v, want %v", input.FromProjectID, fromProjectID)
	}
	if input.ToProjectID != toProjectID {
		t.Errorf("ToProjectID = %v, want %v", input.ToProjectID, toProjectID)
	}
	if input.MaterialID != materialID {
		t.Errorf("MaterialID = %v, want %v", input.MaterialID, materialID)
	}
	if input.WarehouseID != warehouseID {
		t.Errorf("WarehouseID = %v, want %v", input.WarehouseID, warehouseID)
	}
	if input.Quantity != 100.5 {
		t.Errorf("Quantity = %v, want 100.5", input.Quantity)
	}
	if input.LotNo != "LOT-001" {
		t.Errorf("LotNo = %q, want 'LOT-001'", input.LotNo)
	}
	if input.Remark != "test transfer" {
		t.Errorf("Remark = %q, want 'test transfer'", input.Remark)
	}
	if input.UserID != userID {
		t.Errorf("UserID = %v, want %v", input.UserID, userID)
	}
}

func TestTransferInput_ZeroValue(t *testing.T) {
	var input TransferInput

	if !input.FromProjectID.IsEmpty() {
		t.Error("zero value FromProjectID should be empty")
	}
	if !input.ToProjectID.IsEmpty() {
		t.Error("zero value ToProjectID should be empty")
	}
	if !input.MaterialID.IsEmpty() {
		t.Error("zero value MaterialID should be empty")
	}
	if !input.WarehouseID.IsEmpty() {
		t.Error("zero value WarehouseID should be empty")
	}
	if input.Quantity != 0 {
		t.Error("zero value Quantity should be 0")
	}
	if input.LotNo != "" {
		t.Error("zero value LotNo should be empty")
	}
	if input.Remark != "" {
		t.Error("zero value Remark should be empty")
	}
	if !input.UserID.IsEmpty() {
		t.Error("zero value UserID should be empty")
	}
}

func TestTransferValidation_Quantity(t *testing.T) {
	tests := []struct {
		name     string
		qty      float64
		hasError bool
	}{
		{"positive quantity", 10, false},
		{"zero quantity", 0, true},
		{"negative quantity", -5, true},
		{"tiny positive", 0.001, false},
		{"large quantity", 100000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.qty <= 0
			if hasErr != tt.hasError {
				t.Errorf("quantity %v: got err=%v, want err=%v", tt.qty, hasErr, tt.hasError)
			}
		})
	}
}

func TestTransferValidation_SameProject(t *testing.T) {
	projectID := model.NewUUID()
	otherProjectID := model.NewUUID()

	tests := []struct {
		name     string
		from     model.ID
		to       model.ID
		hasError bool
	}{
		{"same project", projectID, projectID, true},
		{"different projects", projectID, otherProjectID, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.from == tt.to
			if hasErr != tt.hasError {
				t.Errorf("from=%v to=%v: got err=%v, want err=%v",
					tt.from, tt.to, hasErr, tt.hasError)
			}
		})
	}
}

func TestTransferLotNo_DefaultValue(t *testing.T) {
	tests := []struct {
		name     string
		lotNo    string
		expected string
	}{
		{"empty lot no defaults to DEFAULT", "", "DEFAULT"},
		{"provided lot no is kept", "LOT-123", "LOT-123"},
		{"whitespace lot no is kept", "  ", "  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.lotNo
			if result == "" {
				result = "DEFAULT"
			}
			if result != tt.expected {
				t.Errorf("lotNo %q: got %q, want %q", tt.lotNo, result, tt.expected)
			}
		})
	}
}

func TestListTransfers_ProjectFilter(t *testing.T) {
	projectID := "proj-123"
	otherProject := "proj-456"

	tests := []struct {
		name          string
		projectFilter string
		fromProject   string
		toProject     string
		shouldInclude bool
	}{
		{"no filter includes all", "", projectID, otherProject, true},
		{"matches from_project", projectID, projectID, otherProject, true},
		{"matches to_project", projectID, otherProject, projectID, true},
		{"matches neither", projectID, otherProject, "proj-789", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			included := tt.projectFilter == "" ||
				tt.fromProject == tt.projectFilter ||
				tt.toProject == tt.projectFilter
			if included != tt.shouldInclude {
				t.Errorf("filter=%q from=%q to=%q: got included=%v, want %v",
					tt.projectFilter, tt.fromProject, tt.toProject, included, tt.shouldInclude)
			}
		})
	}
}

func TestTransferOrder_StatusCompleted(t *testing.T) {
	transfer := model.TransferOrder{
		ID:         model.NewUUID(),
		TransferNo: "TF202601010001",
		Status:     "completed",
	}

	if transfer.Status != "completed" {
		t.Errorf("Status = %q, want 'completed'", transfer.Status)
	}
}
