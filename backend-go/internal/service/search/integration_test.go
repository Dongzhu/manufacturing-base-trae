package search

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	db := testutil.NewTestDB(t)
	// search queries many entity tables; migrate the ones not in testutil.NewTestDB
	if err := db.AutoMigrate(
		&model.Project{},
		&model.GoodsBatch{},
		&model.Contract{},
		&model.FieldDocument{},
		&model.SalesOrder{},
		&model.Shipment{},
		&model.DeliveryReceipt{},
		&model.Product{},
	); err != nil {
		t.Fatalf("migrate search models: %v", err)
	}
	return NewService(db)
}

// =============================================================================
// Search 基础测试
// =============================================================================

func TestSearch_EmptyKeyword(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	result, err := svc.Search(ctx, Query{Keyword: ""})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("result = %d types, want 0", len(result))
	}
}

func TestSearch_WhitespaceKeyword(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	result, err := svc.Search(ctx, Query{Keyword: "   "})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("result = %d types, want 0", len(result))
	}
}

func TestSearch_NoMatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	// Search only types that don't use MySQL-specific COLLATE in their SQL
	// (searchContracts uses COLLATE utf8mb4_unicode_ci which SQLite doesn't support)
	result, err := svc.Search(ctx, Query{Keyword: "不存在的关键词", Types: []string{"supplier", "material", "customer"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("result = %d types, want 0", len(result))
	}
}

// =============================================================================
// Supplier 搜索测试
// =============================================================================

func TestSearch_Supplier_ByCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-001", Name: "华为技术"})
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-002", Name: "小米科技"})

	result, err := svc.Search(ctx, Query{Keyword: "SUP-001", Types: []string{"supplier"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits, ok := result["supplier"]
	if !ok || len(hits) != 1 {
		t.Fatalf("supplier hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "SUP-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "SUP-001")
	}
}

func TestSearch_Supplier_ByName(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-A", Name: "华为技术"})
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-B", Name: "小米科技"})

	result, err := svc.Search(ctx, Query{Keyword: "华为", Types: []string{"supplier"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["supplier"]
	if len(hits) != 1 {
		t.Fatalf("supplier hits = %d, want 1", len(hits))
	}
	if hits[0].Title == "" {
		t.Error("Title should not be empty")
	}
}

func TestSearch_Supplier_ExactMatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-EXACT", Name: "精确匹配测试"})

	// Exact match should find exact code
	result, err := svc.Search(ctx, Query{Keyword: "SUP-EXACT", Types: []string{"supplier"}, Exact: true})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) != 1 {
		t.Errorf("exact match hits = %d, want 1", len(result["supplier"]))
	}

	// Exact match should NOT find partial
	result2, _ := svc.Search(ctx, Query{Keyword: "SUP", Types: []string{"supplier"}, Exact: true})
	if len(result2["supplier"]) != 0 {
		t.Errorf("exact partial match hits = %d, want 0", len(result2["supplier"]))
	}
}

// =============================================================================
// Material 搜索测试
// =============================================================================

func TestSearch_Material_ByCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Material{ID: model.NewUUID(), Code: "MAT-001", Name: "钢板", Unit: "kg"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "MAT-002", Name: "铝板", Unit: "kg"})

	result, err := svc.Search(ctx, Query{Keyword: "MAT-001", Types: []string{"material"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["material"]
	if len(hits) != 1 {
		t.Fatalf("material hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "MAT-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "MAT-001")
	}
}

func TestSearch_Material_ByName(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Material{ID: model.NewUUID(), Code: "MAT-X", Name: "不锈钢板", Unit: "kg"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "MAT-Y", Name: "碳钢板", Unit: "kg"})

	result, err := svc.Search(ctx, Query{Keyword: "钢板", Types: []string{"material"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["material"]
	if len(hits) != 2 {
		t.Errorf("material hits = %d, want 2 (both contain 钢板)", len(hits))
	}
}

// =============================================================================
// Customer 搜索测试
// =============================================================================

func TestSearch_Customer_ByCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Customer{ID: model.NewUUID(), Code: "CUS-001", Name: "客户A"})
	db.Create(&model.Customer{ID: model.NewUUID(), Code: "CUS-002", Name: "客户B"})

	result, err := svc.Search(ctx, Query{Keyword: "CUS-001", Types: []string{"customer"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["customer"]
	if len(hits) != 1 {
		t.Fatalf("customer hits = %d, want 1", len(hits))
	}
}

// =============================================================================
// PurchaseOrder 搜索测试
// =============================================================================

func TestSearch_PurchaseOrder_ByNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-PO", Name: "供应商PO"}
	db.Create(&sup)
	db.Create(&model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-SEARCH-001",
		SupplierID:      sup.ID,
		Status:          "draft",
		TotalAmount:     100,
		CorrelationID:   model.NewUUID(),
	})

	result, err := svc.Search(ctx, Query{Keyword: "PO-SEARCH", Types: []string{"purchase_order"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["purchase_order"]
	if len(hits) != 1 {
		t.Fatalf("purchase_order hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "PO-SEARCH-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "PO-SEARCH-001")
	}
}

// =============================================================================
// 多类型搜索测试
// =============================================================================

func TestSearch_MultiType(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "MULTI", Name: "多类型供应商"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "MULTI", Name: "多类型材料", Unit: "pcs"})
	db.Create(&model.Customer{ID: model.NewUUID(), Code: "MULTI", Name: "多类型客户"})

	result, err := svc.Search(ctx, Query{Keyword: "MULTI", Types: []string{"supplier", "material", "customer"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result) != 3 {
		t.Errorf("result types = %d, want 3", len(result))
	}
}

// TestSearch_AllTypes 验证跨多个实体类型搜索的聚合行为。
// 注意：searchContracts 使用 MySQL 特定的 COLLATE utf8mb4_unicode_ci，
// SQLite 不支持；因此本测试显式限定 Types 为不包含 contract 的子集。
func TestSearch_AllTypes(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "UNIQUE-ALL", Name: "全类型搜索"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "UNIQUE-ALL", Name: "全类型物料", Unit: "pcs"})
	db.Create(&model.Customer{ID: model.NewUUID(), Code: "UNIQUE-ALL", Name: "全类型客户"})

	// 显式列出 SQLite 兼容的类型，避免触发 contract 的 COLLATE utf8mb4_unicode_ci
	result, err := svc.Search(ctx, Query{
		Keyword: "UNIQUE-ALL",
		Types:   []string{"supplier", "material", "customer", "project", "batch", "purchase_order", "production_order"},
	})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits, ok := result["supplier"]
	if !ok || len(hits) != 1 {
		t.Errorf("supplier hits = %d, want 1", len(hits))
	}
	if len(result) < 3 {
		t.Errorf("result types = %d, want >= 3 (supplier/material/customer)", len(result))
	}
}

// =============================================================================
// Limit 测试
// =============================================================================

func TestSearch_Limit(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	for i := 0; i < 10; i++ {
		db.Create(&model.Supplier{ID: model.NewUUID(), Code: "LIM-" + string(rune('A'+i)), Name: "Limit供应商"})
	}

	result, err := svc.Search(ctx, Query{Keyword: "LIM", Types: []string{"supplier"}, Limit: 3})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) > 3 {
		t.Errorf("hits = %d, want <= 3", len(result["supplier"]))
	}
}

func TestSearch_LimitDefault(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	for i := 0; i < 10; i++ {
		db.Create(&model.Supplier{ID: model.NewUUID(), Code: "DEF-" + string(rune('A'+i)), Name: "Default"})
	}

	result, err := svc.Search(ctx, Query{Keyword: "DEF", Types: []string{"supplier"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) > 5 {
		t.Errorf("hits = %d, want <= 5 (default limit)", len(result["supplier"]))
	}
}

// =============================================================================
// Field 过滤测试
// =============================================================================

func TestSearch_FieldFilter(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "FIELD-CODE", Name: "不匹配的名称"})

	// Search by code field only
	result, err := svc.Search(ctx, Query{Keyword: "FIELD-CODE", Types: []string{"supplier"}, Field: "code"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) != 1 {
		t.Errorf("field=code hits = %d, want 1", len(result["supplier"]))
	}

	// Search by name field — should not match
	result2, err := svc.Search(ctx, Query{Keyword: "FIELD-CODE", Types: []string{"supplier"}, Field: "name"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result2["supplier"]) != 0 {
		t.Errorf("field=name hits = %d, want 0", len(result2["supplier"]))
	}
}

// =============================================================================
// SearchFlat 测试
// =============================================================================

func TestSearchFlat_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "FLAT-1", Name: "扁平供应商"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "FLAT-2", Name: "扁平材料", Unit: "pcs"})

	flat, err := svc.SearchFlat(ctx, Query{Keyword: "FLAT", Types: []string{"supplier", "material"}})
	if err != nil {
		t.Fatalf("SearchFlat error: %v", err)
	}
	if len(flat) != 2 {
		t.Errorf("flat hits = %d, want 2", len(flat))
	}
}

func TestSearchFlat_Empty(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	flat, err := svc.SearchFlat(ctx, Query{Keyword: ""})
	if err != nil {
		t.Fatalf("SearchFlat error: %v", err)
	}
	if len(flat) != 0 {
		t.Errorf("flat hits = %d, want 0", len(flat))
	}
}

// =============================================================================
// Type alias 测试 (通过 Search 接口)
// =============================================================================

func TestSearch_ChineseAlias(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "ALIAS-1", Name: "别名供应商"})

	result, err := svc.Search(ctx, Query{Keyword: "ALIAS", Types: []string{"供应商"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) != 1 {
		t.Errorf("chinese alias hits = %d, want 1", len(result["supplier"]))
	}
}

func TestSearch_PluralAlias(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Material{ID: model.NewUUID(), Code: "PLURAL-1", Name: "复数材料", Unit: "pcs"})

	result, err := svc.Search(ctx, Query{Keyword: "PLURAL", Types: []string{"materials"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["material"]) != 1 {
		t.Errorf("plural alias hits = %d, want 1", len(result["material"]))
	}
}

// =============================================================================
// ProductionOrder 搜索测试
// =============================================================================

func TestSearch_ProductionOrder(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.ProductionOrder{
		ID:                model.NewUUID(),
		ProductionOrderNo: "MO-SEARCH-001",
		ProductID:         model.NewUUID(),
		CorrelationID:     model.NewUUID(),
		Status:            "planning",
	})

	result, err := svc.Search(ctx, Query{Keyword: "MO-SEARCH", Types: []string{"production_order"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["production_order"]
	if len(hits) != 1 {
		t.Fatalf("production_order hits = %d, want 1", len(hits))
	}
}

// =============================================================================
// Invoice 搜索测试
// =============================================================================

func TestSearch_Invoice(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	cus := model.Customer{ID: model.NewUUID(), Code: "CUS-INV", Name: "发票客户"}
	db.Create(&cus)
	cusID := cus.ID
	db.Create(&model.Invoice{
		ID:         model.NewUUID(),
		InvoiceNo:  "INV-SEARCH-001",
		CustomerID: &cusID,
		Status:     "draft",
	})

	result, err := svc.Search(ctx, Query{Keyword: "INV-SEARCH", Types: []string{"invoice"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["invoice"]
	if len(hits) != 1 {
		t.Fatalf("invoice hits = %d, want 1", len(hits))
	}
}

// =============================================================================
// Project 搜索测试
// =============================================================================

func TestSearch_Project_ByCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Project{
		ID:                model.NewUUID(),
		Code:              "PRJ-001",
		Name:              "测试项目",
		RootCorrelationID: model.NewUUID(),
		Status:            "planning",
	})

	result, err := svc.Search(ctx, Query{Keyword: "PRJ-001", Types: []string{"project"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["project"]
	if len(hits) != 1 {
		t.Fatalf("project hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "PRJ-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "PRJ-001")
	}
}

func TestSearch_Project_ByName(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Project{
		ID:                model.NewUUID(),
		Code:              "PRJ-NAME",
		Name:              "特殊项目名称",
		RootCorrelationID: model.NewUUID(),
	})

	result, err := svc.Search(ctx, Query{Keyword: "特殊", Types: []string{"project"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["project"]) != 1 {
		t.Errorf("project hits = %d, want 1", len(result["project"]))
	}
}

// =============================================================================
// Batch 搜索测试
// =============================================================================

func TestSearch_Batch_ByLotNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	projID := model.NewUUID()
	db.Create(&model.Project{
		ID:                projID,
		Code:              "PRJ-BATCH",
		Name:              "批次所属项目",
		RootCorrelationID: model.NewUUID(),
	})
	db.Create(&model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         "LOT-001",
		ProjectID:     projID,
		CorrelationID: model.NewUUID(),
		CurrentStage:  "procurement",
	})

	result, err := svc.Search(ctx, Query{Keyword: "LOT-001", Types: []string{"batch"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["batch"]
	if len(hits) != 1 {
		t.Fatalf("batch hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "LOT-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "LOT-001")
	}
}

// =============================================================================
// FieldDocument 搜索测试
// =============================================================================

func TestSearch_FieldDocument_ByNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.FieldDocument{
		ID:            model.NewUUID(),
		FieldDocNo:    "FD-001",
		ModuleType:    "delivery_receipt",
		CorrelationID: model.NewUUID(),
		Status:        "draft",
	})

	result, err := svc.Search(ctx, Query{Keyword: "FD-001", Types: []string{"field_document"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["field_document"]
	if len(hits) != 1 {
		t.Fatalf("field_document hits = %d, want 1", len(hits))
	}
}

func TestSearch_FieldDocument_ByModuleType(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.FieldDocument{
		ID:            model.NewUUID(),
		FieldDocNo:    "FD-MT-1",
		ModuleType:    "installation_special",
		CorrelationID: model.NewUUID(),
	})

	result, err := svc.Search(ctx, Query{Keyword: "installation_special", Types: []string{"field_document"}, Field: "module_type"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["field_document"]) != 1 {
		t.Errorf("field_document hits = %d, want 1", len(result["field_document"]))
	}
}

// =============================================================================
// SalesOrder 搜索测试
// =============================================================================

func TestSearch_SalesOrder_ByNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	cus := model.Customer{ID: model.NewUUID(), Code: "CUS-SO", Name: "销售客户"}
	db.Create(&cus)
	db.Create(&model.SalesOrder{
		ID:            model.NewUUID(),
		SalesOrderNo:  "SO-001",
		CustomerID:    cus.ID,
		CorrelationID: model.NewUUID(),
		Status:        "draft",
	})

	result, err := svc.Search(ctx, Query{Keyword: "SO-001", Types: []string{"sales_order"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["sales_order"]
	if len(hits) != 1 {
		t.Fatalf("sales_order hits = %d, want 1", len(hits))
	}
}

// =============================================================================
// Shipment 搜索测试
// =============================================================================

func TestSearch_Shipment_ByNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    "SH-001",
		CorrelationID: model.NewUUID(),
		Carrier:       "顺丰",
		Status:        "created",
	})

	result, err := svc.Search(ctx, Query{Keyword: "SH-001", Types: []string{"shipment"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["shipment"]
	if len(hits) != 1 {
		t.Fatalf("shipment hits = %d, want 1", len(hits))
	}
}

func TestSearch_Shipment_ByCarrier(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    "SH-CAR-1",
		CorrelationID: model.NewUUID(),
		Carrier:       "UniqueCarrierXYZ",
		Status:        "created",
	})

	result, err := svc.Search(ctx, Query{Keyword: "UniqueCarrierXYZ", Types: []string{"shipment"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["shipment"]) != 1 {
		t.Errorf("shipment hits = %d, want 1", len(result["shipment"]))
	}
}

// =============================================================================
// DeliveryReceipt 搜索测试
// =============================================================================

func TestSearch_DeliveryReceipt_ByNo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	sh := model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    "SH-DR-1",
		CorrelationID: model.NewUUID(),
	}
	db.Create(&sh)
	db.Create(&model.DeliveryReceipt{
		ID:            model.NewUUID(),
		ReceiptNo:     "DR-001",
		ShipmentID:    sh.ID,
		CorrelationID: model.NewUUID(),
		SignerName:    "张三",
		Status:        "pending",
	})

	result, err := svc.Search(ctx, Query{Keyword: "DR-001", Types: []string{"delivery_receipt"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["delivery_receipt"]
	if len(hits) != 1 {
		t.Fatalf("delivery_receipt hits = %d, want 1", len(hits))
	}
}

// =============================================================================
// Product 搜索测试
// =============================================================================

func TestSearch_Product_ByCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Product{
		ID:   model.NewUUID(),
		Code: "PROD-001",
		Name: "成品A",
	})

	result, err := svc.Search(ctx, Query{Keyword: "PROD-001", Types: []string{"product"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["product"]
	if len(hits) != 1 {
		t.Fatalf("product hits = %d, want 1", len(hits))
	}
}

func TestSearch_Product_ByName(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Product{
		ID:   model.NewUUID(),
		Code: "PROD-N",
		Name: "UniqueProductName",
	})

	result, err := svc.Search(ctx, Query{Keyword: "UniqueProductName", Types: []string{"product"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["product"]) != 1 {
		t.Errorf("product hits = %d, want 1", len(result["product"]))
	}
}

// =============================================================================
// Correlation 搜索测试
// =============================================================================

func TestSearch_Correlation_ByProjectRootID(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	corrID := model.NewUUID()
	db.Create(&model.Project{
		ID:                model.NewUUID(),
		Code:              "PRJ-CORR",
		Name:              "链路项目",
		RootCorrelationID: corrID,
	})

	result, err := svc.Search(ctx, Query{Keyword: string(corrID), Types: []string{"correlation"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["correlation"]
	if len(hits) != 1 {
		t.Fatalf("correlation hits = %d, want 1", len(hits))
	}
	if hits[0].CorrelationID != string(corrID) {
		t.Errorf("CorrelationID = %q, want %q", hits[0].CorrelationID, corrID)
	}
}

func TestSearch_Correlation_ByBatchCorrelationID(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	projID := model.NewUUID()
	corrID := model.NewUUID()
	db.Create(&model.Project{
		ID:                projID,
		Code:              "PRJ-CORR-B",
		Name:              "链路项目B",
		RootCorrelationID: model.NewUUID(),
	})
	db.Create(&model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         "LOT-CORR",
		ProjectID:     projID,
		CorrelationID: corrID,
	})

	result, err := svc.Search(ctx, Query{Keyword: string(corrID), Types: []string{"correlation"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["correlation"]
	if len(hits) != 1 {
		t.Fatalf("correlation hits = %d, want 1", len(hits))
	}
	if hits[0].BatchID == "" {
		t.Error("BatchID should not be empty")
	}
}

func TestSearch_Correlation_TooShort(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	// keyword < 6 chars should return no hits
	result, err := svc.Search(ctx, Query{Keyword: "abc", Types: []string{"correlation"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if _, ok := result["correlation"]; ok {
		t.Errorf("short keyword should not return correlation hits")
	}
}

// =============================================================================
// searchByType 未知类型测试
// =============================================================================

func TestSearch_UnknownType(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	// 未知类型应被 normalizeTypes 保留（不在 alias map 中），
	// 然后 searchByType 默认分支返回 nil, nil
	result, err := svc.Search(ctx, Query{Keyword: "test", Types: []string{"unknown_type"}})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	// 未知类型不会产生 hits
	if _, ok := result["unknown_type"]; ok {
		t.Errorf("unknown type should not produce hits")
	}
}

// =============================================================================
// withMatch 边界测试
// =============================================================================

func TestSearch_EmptyKeywordAfterTrim(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	// 空白关键词应返回空结果（不调用任何搜索函数）
	result, err := svc.Search(ctx, Query{Keyword: ""})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("empty keyword result = %d types, want 0", len(result))
	}
}

func TestSearch_FieldFilter_Match(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Material{
		ID:   model.NewUUID(),
		Code: "MAT-SPEC",
		Name: "ByNameOnly",
		Spec: "UniqueSpec123",
		Unit: "kg",
	})

	// 按 spec 字段过滤
	result, err := svc.Search(ctx, Query{Keyword: "UniqueSpec123", Types: []string{"material"}, Field: "spec"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["material"]) != 1 {
		t.Errorf("material hits by spec = %d, want 1", len(result["material"]))
	}

	// 按 code 字段过滤——不应匹配 spec 值
	result2, err := svc.Search(ctx, Query{Keyword: "UniqueSpec123", Types: []string{"material"}, Field: "code"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result2["material"]) != 0 {
		t.Errorf("material hits by code (no match) = %d, want 0", len(result2["material"]))
	}
}

func TestSearch_LimitCappedAt50(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	for i := 0; i < 60; i++ {
		db.Create(&model.Supplier{ID: model.NewUUID(), Code: "CAP50-" + string(rune('A'+i)), Name: "Cap"})
	}

	// 显式指定 100，应被截断为 50
	result, err := svc.Search(ctx, Query{Keyword: "CAP50", Types: []string{"supplier"}, Limit: 100})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["supplier"]) > 50 {
		t.Errorf("hits = %d, want <= 50 (capped)", len(result["supplier"]))
	}
}

// =============================================================================
// SearchFlat 多类型顺序测试
// =============================================================================

func TestSearchFlat_AllTypesOrder(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	// 仅创建 supplier 和 material，验证 SearchFlat 按 allTypes 顺序输出
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "ORDER-1", Name: "顺序供应商"})
	db.Create(&model.Material{ID: model.NewUUID(), Code: "ORDER-2", Name: "顺序材料", Unit: "pcs"})

	flat, err := svc.SearchFlat(ctx, Query{Keyword: "ORDER", Types: []string{"supplier", "material"}})
	if err != nil {
		t.Fatalf("SearchFlat error: %v", err)
	}
	if len(flat) != 2 {
		t.Fatalf("flat hits = %d, want 2", len(flat))
	}
	// supplier 在 allTypes 中位于 material 之前
	if flat[0].Type != "supplier" {
		t.Errorf("flat[0].Type = %q, want 'supplier'", flat[0].Type)
	}
	if flat[1].Type != "material" {
		t.Errorf("flat[1].Type = %q, want 'material'", flat[1].Type)
	}
}

// =============================================================================
// Contract 搜索测试（仅 SQLite 兼容分支；searchContracts 的模糊全字段分支
// 使用 MySQL 特定的 COLLATE utf8mb4_unicode_ci，SQLite 不支持，故此处只覆盖
// exact=true、field=contract_no/title/project_code/default 等简单 LIKE 分支）
// =============================================================================

func TestSearch_Contract_ExactMatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-EXACT-001",
		Title:         "精确合同",
		ContractType:  "sales",
		Stage:         "signed",
		CorrelationID: model.NewUUID(),
		Status:        "active",
	})

	// exact=true 走 withMatch 路径（SQLite 兼容）
	result, err := svc.Search(ctx, Query{Keyword: "CON-EXACT-001", Types: []string{"contract"}, Exact: true})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	hits := result["contract"]
	if len(hits) != 1 {
		t.Fatalf("contract exact hits = %d, want 1", len(hits))
	}
	if hits[0].Code != "CON-EXACT-001" {
		t.Errorf("Code = %q, want %q", hits[0].Code, "CON-EXACT-001")
	}
}

func TestSearch_Contract_ByContractNoField(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-NO-001",
		Title:         "按编号搜索",
		ContractType:  "sales",
		CorrelationID: model.NewUUID(),
	})

	// field=contract_no 走简单 LIKE（SQLite 兼容）
	result, err := svc.Search(ctx, Query{Keyword: "CON-NO", Types: []string{"contract"}, Field: "contract_no"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["contract"]) != 1 {
		t.Errorf("contract hits by contract_no = %d, want 1", len(result["contract"]))
	}
}

func TestSearch_Contract_ByTitleField(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-TITLE-1",
		Title:         "UniqueTitleXYZ",
		ContractType:  "sales",
		CorrelationID: model.NewUUID(),
	})

	// field=title 走简单 LIKE（SQLite 兼容）
	result, err := svc.Search(ctx, Query{Keyword: "UniqueTitleXYZ", Types: []string{"contract"}, Field: "title"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["contract"]) != 1 {
		t.Errorf("contract hits by title = %d, want 1", len(result["contract"]))
	}
}

func TestSearch_Contract_ByProjectCodeField(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	projID := model.NewUUID()
	db.Create(&model.Project{
		ID:                projID,
		Code:              "PRJ-CONTRACT",
		Name:              "合同关联项目",
		RootCorrelationID: model.NewUUID(),
	})
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-PC-1",
		Title:         "项目关联合同",
		ContractType:  "sales",
		ProjectID:     &projID,
		CorrelationID: model.NewUUID(),
	})

	// field=project_code 走子查询简单 LIKE（SQLite 兼容）
	result, err := svc.Search(ctx, Query{Keyword: "PRJ-CONTRACT", Types: []string{"contract"}, Field: "project_code"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["contract"]) != 1 {
		t.Errorf("contract hits by project_code = %d, want 1", len(result["contract"]))
	}
}

func TestSearch_Contract_DefaultFieldFallback(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-DEFAULT-1",
		Title:         "默认字段回退",
		ContractType:  "sales",
		CorrelationID: model.NewUUID(),
	})

	// field=unknown_field 走 default 分支（简单 LIKE contract_no/title）
	result, err := svc.Search(ctx, Query{Keyword: "CON-DEFAULT", Types: []string{"contract"}, Field: "unknown_field"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["contract"]) != 1 {
		t.Errorf("contract hits (default field) = %d, want 1", len(result["contract"]))
	}
}

func TestSearch_Contract_NoMatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CON-NM-1",
		Title:         "无匹配测试",
		ContractType:  "sales",
		CorrelationID: model.NewUUID(),
	})

	// exact=true 不匹配任何字段
	result, err := svc.Search(ctx, Query{Keyword: "NOT-EXIST", Types: []string{"contract"}, Exact: true})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if _, ok := result["contract"]; ok {
		t.Errorf("contract should not have hits for non-matching keyword")
	}
}

// =============================================================================
// FieldDocument field 过滤分支测试
// =============================================================================

func TestSearch_FieldDocument_DefaultField(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	db.Create(&model.FieldDocument{
		ID:            model.NewUUID(),
		FieldDocNo:    "FD-DEF-1",
		ModuleType:    "installation",
		CorrelationID: model.NewUUID(),
	})

	// field=unknown 走 default 分支
	result, err := svc.Search(ctx, Query{Keyword: "FD-DEF", Types: []string{"field_document"}, Field: "unknown"})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["field_document"]) != 1 {
		t.Errorf("field_document hits (default field) = %d, want 1", len(result["field_document"]))
	}
}

// =============================================================================
// Invoice field 过滤测试
// =============================================================================

func TestSearch_Invoice_ExactMatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.db
	cus := model.Customer{ID: model.NewUUID(), Code: "CUS-INV-EX", Name: "发票客户精确"}
	db.Create(&cus)
	cusID := cus.ID
	db.Create(&model.Invoice{
		ID:         model.NewUUID(),
		InvoiceNo:  "INV-EXACT-001",
		CustomerID: &cusID,
		Status:     "draft",
	})

	result, err := svc.Search(ctx, Query{Keyword: "INV-EXACT-001", Types: []string{"invoice"}, Exact: true})
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(result["invoice"]) != 1 {
		t.Errorf("invoice exact hits = %d, want 1", len(result["invoice"]))
	}
}
