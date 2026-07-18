package contract

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestStageLabel(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		expected string
	}{
		{"procurement", "procurement", "原料采购"},
		{"production", "production", "生产制造"},
		{"quality", "quality", "质量检验"},
		{"outbound", "outbound", "出库备运"},
		{"shipping", "shipping", "物流发货"},
		{"delivery-receipt", "delivery-receipt", "签收入库"},
		{"installation", "installation", "安装调试"},
		{"acceptance", "acceptance", "验收上线"},
		{"assets", "assets", "资产管理"},
		{"unknown stage", "unknown", "unknown"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stageLabel(tt.key)
			if got != tt.expected {
				t.Errorf("stageLabel(%q) = %q, want %q", tt.key, got, tt.expected)
			}
		})
	}
}

func TestDerefID(t *testing.T) {
	id := model.NewUUID()
	ptr := &id

	got := derefID(nil)
	if got.IsEmpty() {
		t.Errorf("derefID(nil) should return new UUID, got empty ID")
	}

	got = derefID(ptr)
	if got != id {
		t.Errorf("derefID(%q) = %q, want %q", *ptr, got, id)
	}

	emptyID := model.ID("")
	emptyPtr := &emptyID
	got = derefID(emptyPtr)
	if got.IsEmpty() {
		t.Errorf("derefID(empty) should return new UUID, got empty ID")
	}
}

func TestErrorConstants(t *testing.T) {
	if ErrNotFound == nil {
		t.Error("ErrNotFound should not be nil")
	}
	if ErrInvalidTransition == nil {
		t.Error("ErrInvalidTransition should not be nil")
	}
	if ErrNotFound.Error() != "记录不存在" {
		t.Errorf("ErrNotFound.Error() = %q, want %q", ErrNotFound.Error(), "记录不存在")
	}
	if ErrInvalidTransition.Error() != "状态流转不合法" {
		t.Errorf("ErrInvalidTransition.Error() = %q, want %q", ErrInvalidTransition.Error(), "状态流转不合法")
	}
}

func TestCreateInputDefaults(t *testing.T) {
	in := CreateInput{
		Title:        "Test Contract",
		ContractType: "purchase",
		TotalAmount:  1000.0,
		UserID:       model.NewUUID(),
	}

	if in.Currency == "" {
		t.Log("Currency is empty, will default to CNY in Create")
	}

	if in.PartyID == nil {
		t.Log("PartyID is nil, which is valid")
	}

	if in.ProjectID == nil {
		t.Log("ProjectID is nil, which is valid")
	}
}

func TestUpdateInputOptionalFields(t *testing.T) {
	title := "Updated Title"
	amount := 2000.0
	remark := "Updated Remark"

	in := UpdateInput{
		Title:       &title,
		TotalAmount: &amount,
		Remark:      &remark,
	}

	if *in.Title != "Updated Title" {
		t.Errorf("in.Title = %q, want 'Updated Title'", *in.Title)
	}
	if *in.TotalAmount != 2000.0 {
		t.Errorf("in.TotalAmount = %v, want 2000.0", *in.TotalAmount)
	}
	if *in.Remark != "Updated Remark" {
		t.Errorf("in.Remark = %q, want 'Updated Remark'", *in.Remark)
	}

	emptyIn := UpdateInput{}
	if emptyIn.Title != nil {
		t.Error("empty UpdateInput.Title should be nil")
	}
	if emptyIn.TotalAmount != nil {
		t.Error("empty UpdateInput.TotalAmount should be nil")
	}
}

func TestListQueryDefaults(t *testing.T) {
	q := ListQuery{}

	if q.Page.Page == 0 {
		t.Log("Page is 0, will be normalized to 1")
	}
	if q.Page.PageSize == 0 {
		t.Log("PageSize is 0, will be normalized")
	}
}

func TestDimensionItemStructure(t *testing.T) {
	item := DimensionItem{
		Key:          "key1",
		Label:        "Label 1",
		Count:        10,
		TotalAmount:  1000.0,
		PendingCount: 5,
		SignedCount:  5,
	}

	if item.Key != "key1" {
		t.Errorf("item.Key = %q, want 'key1'", item.Key)
	}
	if item.Label != "Label 1" {
		t.Errorf("item.Label = %q, want 'Label 1'", item.Label)
	}
	if item.Count != 10 {
		t.Errorf("item.Count = %d, want 10", item.Count)
	}
	if item.TotalAmount != 1000.0 {
		t.Errorf("item.TotalAmount = %v, want 1000.0", item.TotalAmount)
	}
	if item.PendingCount != 5 {
		t.Errorf("item.PendingCount = %d, want 5", item.PendingCount)
	}
	if item.SignedCount != 5 {
		t.Errorf("item.SignedCount = %d, want 5", item.SignedCount)
	}
}

func TestSummaryStructure(t *testing.T) {
	summary := Summary{
		Total:    100,
		ByStatus: map[string]int64{"draft": 10, "pending": 20, "signed": 70},
		ByType:   map[string]int64{"purchase": 50, "sales": 30, "service": 20},
		Dimensions: map[string][]DimensionItem{
			"project": {
				{Key: "proj1", Label: "Project 1", Count: 50, TotalAmount: 50000.0},
			},
		},
	}

	if summary.Total != 100 {
		t.Errorf("summary.Total = %d, want 100", summary.Total)
	}
	if summary.ByStatus["draft"] != 10 {
		t.Errorf("summary.ByStatus[draft] = %d, want 10", summary.ByStatus["draft"])
	}
	if summary.ByType["purchase"] != 50 {
		t.Errorf("summary.ByType[purchase] = %d, want 50", summary.ByType["purchase"])
	}
	if len(summary.Dimensions["project"]) != 1 {
		t.Errorf("len(summary.Dimensions[project]) = %d, want 1", len(summary.Dimensions["project"]))
	}
}