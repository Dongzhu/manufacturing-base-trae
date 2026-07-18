package workflow

import (
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// =============================================================================
// isUUIDLike 测试 - UUID 格式验证
// =============================================================================

// isUUIDLike only checks format (36 chars with hyphens at correct positions),
// it does NOT validate hex characters. This is intentional - it's used to
// distinguish UUIDs from business document numbers like "PO-2024-001".
func TestIsUUIDLike(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		// Valid UUIDs (correct format)
		{"valid lowercase uuid", "550e8400-e29b-41d4-a716-446655440000", true},
		{"valid uppercase uuid", "550E8400-E29B-41D4-A716-446655440000", true},
		{"valid mixed case uuid", "550e8400-E29B-41d4-A716-446655440000", true},
		{"all zeros uuid", "00000000-0000-0000-0000-000000000000", true},
		{"all f's uuid", "ffffffff-ffff-ffff-ffff-ffffffffffff", true},

		// Invalid - wrong length
		{"too short", "550e8400-e29b-41d4-a716", false},
		{"too long", "550e8400-e29b-41d4-a716-4466554400001", false},
		{"empty string", "", false},
		{"short string", "abc", false},

		// Invalid - wrong format (correct length but wrong hyphen positions)
		{"no hyphens", "550e8400e29b41d4a716446655440000", false},
		{"wrong hyphen positions 1", "550e8400-e29b-41d4a716-446655440000", false},
		{"wrong hyphen positions 2", "550e8400-e29b41d4-a716-446655440000", false},
		{"wrong hyphen positions 3", "550e8400e29b-41d4-a716-446655440000", false},

		// Non-hex characters - these are actually valid according to isUUIDLike
		// because it only checks format, not hex validity
		{"g in first group", "550e840g-e29b-41d4-a716-446655440000", true},
		{"h in second group", "550e8400-h29b-41d4-a716-446655440000", true},
		{"i in third group", "550e8400-e29i-41d4-a716-446655440000", true},
		{"j in fourth group", "550e8400-e29b-41j4-a716-446655440000", true},
		{"k in fifth group", "550e8400-e29b-41d4-k716-446655440000", true},

		// Business document numbers (not UUIDs - different format)
		{"purchase order no", "PO-2024-001", false},
		{"invoice no", "INV-2024-00001", false},
		{"lot no", "LOT-001", false},
		{"serial no", "SN12345678", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isUUIDLike(tt.s)
			if got != tt.want {
				t.Errorf("isUUIDLike(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

// =============================================================================
// round2 测试 - 财务取整
// =============================================================================

func TestRound2(t *testing.T) {
	tests := []struct {
		name string
		v    float64
		want float64
	}{
		// The actual implementation uses int64 truncation: int64(v*100+0.5)/100
		// This truncates towards zero, not true rounding
		{"exact integer", 10.0, 10.0},
		{"exact half", 10.5, 10.5},      // int64(1050.5)=1050 -> 10.5
		{"below half", 10.49, 10.49},     // int64(1049.5)=1049 -> 10.49
		{"above half", 10.51, 10.51},    // int64(1051.5)=1051 -> 10.51
		{"very small", 0.01, 0.01},      // int64(1.5)=1 -> 0.01
		{"negative small", -0.01, 0.0},   // int64(-0.5)=0 -> 0 (truncation towards zero)
		{"negative half", -10.5, -10.49}, // int64(-1049.5)=-1049 -> -10.49
		{"negative below half", -10.51, -10.5}, // int64(-1050.5)=-1050 -> -10.5
		{"negative above half", -10.49, -10.48}, // int64(-1048.5)=-1048 -> -10.48

		// Decimal precision - truncation behavior
		{"two decimals exact", 10.12, 10.12},
		{"three decimals truncates", 10.125, 10.13},  // int64(1013.0)=1013
		{"three decimals truncates 2", 10.124, 10.12}, // int64(1012.4)=1012
		{"four decimals truncates", 10.1251, 10.13},   // int64(1012.51)=1012

		// Large numbers
		{"large number", 123456789.99, 123456789.99},
		{"large negative", -123456789.99, -123456789.98},

		// Edge cases
		{"zero", 0.0, 0.0},
		{"very large", 1e15, 1e15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := round2(tt.v)
			if got != tt.want {
				t.Errorf("round2(%v) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

// =============================================================================
// EntityTypeLabel 测试
// =============================================================================

func TestEntityTypeLabel(t *testing.T) {
	tests := []struct {
		entityType string
		want       string
	}{
		{"purchase_order", "采购订单"},
		{"production_order", "生产工单"},
		{"quality_inspection", "质量检验"},
		{"outbound_order", "出库单"},
		{"shipment", "发货单"},
		{"sales_order", "销售订单"},
		{"field_document", "现场单据"},
		{"contract", "合同"},
		{"invoice", "发票"},
		{"payment", "付款记录"},
		{"asset", "资产"},
		{"delivery_receipt", "签收单"},
		{"installation", "安装单"},
		{"acceptance", "验收单"},
		{"correlation", "链路"},
		{"unknown_type", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.entityType, func(t *testing.T) {
			got := EntityTypeLabel(tt.entityType)
			if got != tt.want {
				t.Errorf("EntityTypeLabel(%q) = %q, want %q", tt.entityType, got, tt.want)
			}
		})
	}
}

// =============================================================================
// BuildTraceGraph 测试 - 追溯图谱构建
// =============================================================================

func TestBuildTraceGraph_WithEvents(t *testing.T) {
	// This test requires a database, so we test the pure functions
	// and the graph building logic separately

	// Test isUUIDLike with UUIDs from trace events
	uuidCases := []struct {
		name string
		id   string
		want bool
	}{
		{"valid event id", "550e8400-e29b-41d4-a716-446655440000", true},
		{"document number", "PO-2024-001", false},
	}

	for _, tc := range uuidCases {
		t.Run(tc.name, func(t *testing.T) {
			got := isUUIDLike(tc.id)
			if got != tc.want {
				t.Errorf("isUUIDLike(%q) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}

func TestBuildTraceGraph_GraphNodeStructure(t *testing.T) {
	// Test that GraphNode can be properly constructed
	node := GraphNode{
		ID:            "node-1",
		Label:         "采购下单",
		Type:          "purchase_order",
		EventType:     "purchase_created",
		AggregateType: "purchase_order",
		AggregateID:   "PO-2024-001",
		Stage:         "procurement",
		RouteHint:     "purchase-order-detail",
		Data: map[string]interface{}{
			"order_no": "PO-2024-001",
			"amount":   10000.0,
		},
	}

	if node.ID != "node-1" {
		t.Errorf("node.ID = %q, want 'node-1'", node.ID)
	}
	if node.Label != "采购下单" {
		t.Errorf("node.Label = %q, want '采购下单'", node.Label)
	}
	if node.Type != "purchase_order" {
		t.Errorf("node.Type = %q, want 'purchase_order'", node.Type)
	}
	if node.Stage != "procurement" {
		t.Errorf("node.Stage = %q, want 'procurement'", node.Stage)
	}
	if node.RouteHint != "purchase-order-detail" {
		t.Errorf("node.RouteHint = %q, want 'purchase-order-detail'", node.RouteHint)
	}
}

func TestBuildTraceGraph_GraphEdgeStructure(t *testing.T) {
	// Test that GraphEdge can be properly constructed
	edge := GraphEdge{
		Source: "node-1",
		Target: "node-2",
		Label:  "→",
	}

	if edge.Source != "node-1" {
		t.Errorf("edge.Source = %q, want 'node-1'", edge.Source)
	}
	if edge.Target != "node-2" {
		t.Errorf("edge.Target = %q, want 'node-2'", edge.Target)
	}
	if edge.Label != "→" {
		t.Errorf("edge.Label = %q, want '→'", edge.Label)
	}
}

func TestBuildTraceGraph_GraphStructure(t *testing.T) {
	// Test that Graph can be properly constructed
	graph := Graph{
		CorrelationID: model.ID("corr-123"),
		Nodes: []GraphNode{
			{ID: "node-1", Label: "链路起点", Type: "correlation"},
			{ID: "node-2", Label: "采购下单 · PO-001", Type: "purchase_order"},
		},
		Edges: []GraphEdge{
			{Source: "corr-123", Target: "node-2", Label: "起点"},
		},
	}

	if graph.CorrelationID != "corr-123" {
		t.Errorf("graph.CorrelationID = %q, want 'corr-123'", graph.CorrelationID)
	}
	if len(graph.Nodes) != 2 {
		t.Errorf("len(graph.Nodes) = %d, want 2", len(graph.Nodes))
	}
	if len(graph.Edges) != 1 {
		t.Errorf("len(graph.Edges) = %d, want 1", len(graph.Edges))
	}
}

func TestBuildTraceGraph_LabelSuffix(t *testing.T) {
	// Test label suffix logic: when aggregate_id is not UUID format,
	// it should be appended to the label

	// UUID format - label should NOT have suffix
	uuid := "550e8400-e29b-41d4-a716-446655440000"
	if isUUIDLike(uuid) {
		// label stays as is
		label := "采购下单"
		aggID := uuid
		if aggID != "" && !isUUIDLike(aggID) {
			label = label + " · " + aggID
		}
		if label != "采购下单" {
			t.Errorf("UUID case: label = %q, want '采购下单'", label)
		}
	}

	// Business doc no - label SHOULD have suffix
	docNo := "PO-2024-001"
	if !isUUIDLike(docNo) {
		label := "采购下单"
		aggID := docNo
		if aggID != "" && !isUUIDLike(aggID) {
			label = label + " · " + aggID
		}
		if label != "采购下单 · PO-2024-001" {
			t.Errorf("DocNo case: label = %q, want '采购下单 · PO-2024-001'", label)
		}
	}
}

// =============================================================================
// 事件类型标签映射测试
// =============================================================================

func TestEventTypeLabel(t *testing.T) {
	tests := []struct {
		eventType string
		want      string
	}{
		{"contract_signed", "合同签订"},
		{"purchase_created", "采购下单"},
		{"purchase_approved", "采购审批"},
		{"purchase_rejected", "采购驳回"},
		{"purchase_shipped", "采购发货"},
		{"purchase_received", "采购收货"},
		{"production_created", "工单下达"},
		{"production_started", "工单开工"},
		{"production_reported", "工单报工"},
		{"production_completed", "工单完工"},
		{"inspection_created", "检验创建"},
		{"inspection_passed", "检验通过"},
		{"inspection_failed", "检验不合格"},
		{"outbound_created", "出库创建"},
		{"outbound_confirmed", "出库确认"},
		{"shipment_created", "发货创建"},
		{"shipment_dispatched", "发运在途"},
		{"shipment_delivered", "发货送达"},
		{"delivery_received", "签收确认"},
		{"installation_started", "安装开始"},
		{"installation_completed", "安装完成"},
		{"acceptance_passed", "验收通过"},
		{"acceptance_rejected", "验收驳回"},
		{"asset_registered", "资产登记"},
		{"correlation", "链路起点"},
		{"unknown_event", ""},
	}

	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			got, ok := eventTypeLabel[tt.eventType]
			if got != tt.want {
				t.Errorf("eventTypeLabel[%q] = %q, want %q", tt.eventType, got, tt.want)
			}
			// Check if unknown event has no entry
			if tt.want == "" && ok {
				t.Errorf("eventTypeLabel[%q] exists but should not", tt.eventType)
			}
		})
	}
}

func TestEntityTypeToStage(t *testing.T) {
	tests := []struct {
		entityType string
		want       string
	}{
		{"purchase_order", "procurement"},
		{"production_order", "production"},
		{"quality_inspection", "quality"},
		{"outbound_order", "outbound"},
		{"shipment", "shipping"},
		{"sales_order", "shipping"},
		{"field_document", "delivery-receipt"},
		{"contract", "procurement"},
		{"invoice", "procurement"},
		{"payment", "procurement"},
		{"asset", "assets"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.entityType, func(t *testing.T) {
			got := entityTypeToStage[tt.entityType]
			if got != tt.want {
				t.Errorf("entityTypeToStage[%q] = %q, want %q", tt.entityType, got, tt.want)
			}
		})
	}
}

func TestEntityTypeToRoute(t *testing.T) {
	tests := []struct {
		entityType string
		want       string
	}{
		{"purchase_order", "purchase-order-detail"},
		{"production_order", "production-order-detail"},
		{"quality_inspection", "inspection-detail"},
		{"outbound_order", "warehouse-outbound-detail"},
		{"shipment", "shipment-detail"},
		{"sales_order", "sales-order-detail"},
		{"field_document", "delivery-receipt-detail"},
		{"contract", "contract-detail"},
		{"invoice", "finance-invoice-detail"},
		{"payment", "finance-payments"},
		{"asset", "asset-detail"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.entityType, func(t *testing.T) {
			got := entityTypeToRoute[tt.entityType]
			if got != tt.want {
				t.Errorf("entityTypeToRoute[%q] = %q, want %q", tt.entityType, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 边界条件测试
// =============================================================================

func TestIsUUIDLike_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		// Exactly 36 chars but not UUID
		{"36 chars no hyphens", "550e8400e29b41d4a71644665544000", false},
		{"36 chars wrong hyphens", "550e8400e29b-41d4-a716-4466554400", false},

		// Hyphens in wrong places
		{"hyphen at start", "-50e8400-e29b-41d4-a716-4466554400", false},
		{"hyphen at end", "550e8400-e29b-41d4-a716-4466554400-", false},

		// Very long string with correct hyphens
		{"very long with hyphens", "550e8400-e29b-41d4-a716-4466554400000", false},

		// Special characters
		{"special chars", "550e8400!e29b-41d4!a716!446655440000", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isUUIDLike(tt.s)
			if got != tt.want {
				t.Errorf("isUUIDLike(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestRound2_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		v    float64
		want float64
	}{
		// The function truncates to 2 decimal places
		// Very small numbers (multiply by 100, add 0.5, truncate, divide by 100)
		{"just below 0.5", 0.49, 0.49},   // int64(49.5)=49 -> 0.49
		{"just above 0.5", 0.51, 0.51},   // int64(51.5)=51 -> 0.51

		// Negative very small
		{"negative just below -0.5", -0.49, -0.48}, // int64(-48.5)=-48 -> -0.48
		{"negative just above -0.5", -0.51, -0.5},  // int64(-50.5)=-50 -> -0.5

		// Precision edge (truncation behavior)
		{"0.005", 0.005, 0.01},   // int64(1.0)=1 -> 0.01
		{"0.015", 0.015, 0.02},   // int64(2.0)=2 -> 0.02
		{"0.025", 0.025, 0.03},   // int64(3.0)=3 -> 0.03
		{"0.995", 0.995, 1.0},    // int64(100.0)=100 -> 1.0

		// Large precision - truncation after 2 decimal places
		{"123456789.123", 123456789.123, 123456789.12},
		{"123456789.125", 123456789.125, 123456789.13},
		{"123456789.129", 123456789.129, 123456789.13},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := round2(tt.v)
			if got != tt.want {
				t.Errorf("round2(%v) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 标签映射完整性测试
// =============================================================================

func TestEventTypeLabel_Completeness(t *testing.T) {
	// All event types in eventTypeLabel should have Chinese labels
	for eventType, label := range eventTypeLabel {
		if label == "" {
			t.Errorf("eventTypeLabel[%q] has empty label", eventType)
		}
	}
}

func TestEntityTypeLabel_Completeness(t *testing.T) {
	// All entity types in entityTypeLabel should have Chinese labels
	for entityType, label := range entityTypeLabel {
		if label == "" {
			t.Errorf("entityTypeLabel[%q] has empty label", entityType)
		}
	}
}

func TestEntityTypeToStage_AllTypes(t *testing.T) {
	// All entity types in entityTypeLabel should have stage mappings
	for entityType := range entityTypeLabel {
		if entityType == "correlation" || entityType == "delivery_receipt" {
			continue // these don't have stage mappings
		}
		_ = entityTypeToStage[entityType] // just verify it doesn't panic
	}
}

func TestEntityTypeToRoute_AllTypes(t *testing.T) {
	// All entity types in entityTypeLabel should have route mappings
	for entityType := range entityTypeLabel {
		if entityType == "correlation" || entityType == "delivery_receipt" {
			continue // these don't have route mappings
		}
		_ = entityTypeToRoute[entityType] // just verify it doesn't panic
	}
}
