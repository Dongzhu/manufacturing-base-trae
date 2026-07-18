package search

import (
	"testing"
)

func TestNormalizeTypes(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty input returns all types",
			input:    []string{},
			expected: allTypes,
		},
		{
			name:     "nil input returns all types",
			input:    nil,
			expected: allTypes,
		},
		{
			name:     "single type",
			input:    []string{"project"},
			expected: []string{TypeProject},
		},
		{
			name:     "multiple types",
			input:    []string{"project", "contract", "batch"},
			expected: []string{TypeProject, TypeContract, TypeBatch},
		},
		{
			name:     "duplicate types are deduplicated",
			input:    []string{"project", "project", "contract", "contract"},
			expected: []string{TypeProject, TypeContract},
		},
		{
			name:     "chinese aliases are converted",
			input:    []string{"项目", "合同", "批次"},
			expected: []string{TypeProject, TypeContract, TypeBatch},
		},
		{
			name:     "plural aliases are converted",
			input:    []string{"projects", "contracts", "batches"},
			expected: []string{TypeProject, TypeContract, TypeBatch},
		},
		{
			name:     "mixed aliases",
			input:    []string{"purchase", "销售单", "生产单"},
			expected: []string{TypePurchaseOrder, TypeSalesOrder, TypeProductionOrder},
		},
		{
			name:     "empty strings are filtered",
			input:    []string{"", "project", "", "contract"},
			expected: []string{TypeProject, TypeContract},
		},
		{
			name:     "whitespace strings are filtered",
			input:    []string{" ", "\t", "project"},
			expected: []string{TypeProject},
		},
		{
			name:     "all empty returns all types",
			input:    []string{"", " ", "\t"},
			expected: allTypes,
		},
		{
			name:     "case insensitive",
			input:    []string{"PROJECT", "Contract", "baTch"},
			expected: []string{TypeProject, TypeContract, TypeBatch},
		},
		{
			name:     "field_document aliases",
			input:    []string{"form", "表单", "现场单据"},
			expected: []string{TypeFieldDocument},
		},
		{
			name:     "correlation aliases",
			input:    []string{"correlation_id", "链路"},
			expected: []string{TypeCorrelation},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeTypes(tt.input)
			if len(got) != len(tt.expected) {
				t.Errorf("normalizeTypes(%v) returned %d types, want %d", tt.input, len(got), len(tt.expected))
				return
			}
			for i, expectedType := range tt.expected {
				if got[i] != expectedType {
					t.Errorf("normalizeTypes(%v)[%d] = %q, want %q", tt.input, i, got[i], expectedType)
				}
			}
		})
	}
}

func TestTypeAliases(t *testing.T) {
	tests := []struct {
		alias    string
		expected string
	}{
		{"projects", TypeProject},
		{"项目", TypeProject},
		{"contracts", TypeContract},
		{"合同", TypeContract},
		{"form", TypeFieldDocument},
		{"forms", TypeFieldDocument},
		{"field", TypeFieldDocument},
		{"表单", TypeFieldDocument},
		{"现场单据", TypeFieldDocument},
		{"batches", TypeBatch},
		{"批次", TypeBatch},
		{"purchase", TypePurchaseOrder},
		{"采购单", TypePurchaseOrder},
		{"production", TypeProductionOrder},
		{"生产单", TypeProductionOrder},
		{"sales", TypeSalesOrder},
		{"销售单", TypeSalesOrder},
		{"shipments", TypeShipment},
		{"发货单", TypeShipment},
		{"receipt", TypeDeliveryReceipt},
		{"回单", TypeDeliveryReceipt},
		{"invoices", TypeInvoice},
		{"发票", TypeInvoice},
		{"customers", TypeCustomer},
		{"客户", TypeCustomer},
		{"suppliers", TypeSupplier},
		{"供应商", TypeSupplier},
		{"materials", TypeMaterial},
		{"物料", TypeMaterial},
		{"products", TypeProduct},
		{"产品", TypeProduct},
		{"correlations", TypeCorrelation},
		{"链路", TypeCorrelation},
		{"correlation_id", TypeCorrelation},
	}

	for _, tt := range tests {
		t.Run(tt.alias, func(t *testing.T) {
			normalized := normalizeTypes([]string{tt.alias})
			if len(normalized) != 1 || normalized[0] != tt.expected {
				t.Errorf("alias %q should map to %q, got %v", tt.alias, tt.expected, normalized)
			}
		})
	}
}

func TestAllTypesConstant(t *testing.T) {
	expectedTypes := []string{
		TypeProject, TypeContract, TypeFieldDocument, TypeBatch,
		TypePurchaseOrder, TypeProductionOrder, TypeSalesOrder,
		TypeShipment, TypeDeliveryReceipt, TypeInvoice,
		TypeCustomer, TypeSupplier, TypeMaterial, TypeProduct,
		TypeCorrelation,
	}

	if len(allTypes) != len(expectedTypes) {
		t.Errorf("allTypes has %d types, expected %d", len(allTypes), len(expectedTypes))
		return
	}

	for i, expectedType := range expectedTypes {
		if allTypes[i] != expectedType {
			t.Errorf("allTypes[%d] = %q, want %q", i, allTypes[i], expectedType)
		}
	}
}

func TestSearchQueryDefaults(t *testing.T) {
	q := Query{
		Keyword: "",
		Exact:   false,
		Types:   nil,
		Field:   "",
		Limit:   0,
	}

	keyword := q.Keyword
	if keyword != "" {
		t.Errorf("Keyword should be empty by default, got %q", keyword)
	}

	if q.Limit != 0 {
		t.Errorf("Limit should be 0 by default, got %d", q.Limit)
	}

	types := normalizeTypes(q.Types)
	if len(types) != len(allTypes) {
		t.Errorf("Empty Types should normalize to all types")
	}
}

func TestHitStructure(t *testing.T) {
	hit := Hit{
		Type:        "project",
		ID:          "123",
		Title:       "Test Project",
		Subtitle:    "Test Subtitle",
		Code:        "PRJ-001",
		Status:      "active",
		ProjectID:   "proj-1",
		BatchID:     "batch-1",
		CorrelationID: "corr-1",
		Extra:       map[string]interface{}{"key": "value"},
	}

	if hit.Type != "project" {
		t.Errorf("hit.Type = %q, want 'project'", hit.Type)
	}
	if hit.ID != "123" {
		t.Errorf("hit.ID = %q, want '123'", hit.ID)
	}
	if hit.Title != "Test Project" {
		t.Errorf("hit.Title = %q, want 'Test Project'", hit.Title)
	}
	if hit.Extra["key"] != "value" {
		t.Errorf("hit.Extra[key] = %q, want 'value'", hit.Extra["key"])
	}
}

func TestSearchFlatOrdering(t *testing.T) {
	grouped := map[string][]Hit{
		TypeContract:        {{ID: "c1"}},
		TypeProject:         {{ID: "p1"}},
		TypeFieldDocument:   {{ID: "f1"}},
		TypeBatch:           {{ID: "b1"}},
		TypePurchaseOrder:   {{ID: "po1"}},
		TypeProductionOrder: {{ID: "mo1"}},
		TypeSalesOrder:      {{ID: "so1"}},
		TypeShipment:        {{ID: "sh1"}},
		TypeDeliveryReceipt: {{ID: "dr1"}},
		TypeInvoice:         {{ID: "inv1"}},
		TypeCustomer:        {{ID: "cust1"}},
		TypeSupplier:        {{ID: "sup1"}},
		TypeMaterial:        {{ID: "mat1"}},
		TypeProduct:         {{ID: "prod1"}},
		TypeCorrelation:     {{ID: "corr1"}},
	}

	flat := make([]Hit, 0, 32)
	for _, t := range allTypes {
		flat = append(flat, grouped[t]...)
	}

	expectedOrder := []string{"p1", "c1", "f1", "b1", "po1", "mo1", "so1", "sh1", "dr1", "inv1", "cust1", "sup1", "mat1", "prod1", "corr1"}
	for i, expectedID := range expectedOrder {
		if flat[i].ID != expectedID {
			t.Errorf("flat[%d].ID = %q, want %q", i, flat[i].ID, expectedID)
		}
	}
}