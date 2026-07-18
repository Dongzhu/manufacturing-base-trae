package dashboard

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// =============================================================================
// Test helpers
// =============================================================================

// newTestService wires up a dashboard Service backed by an in-memory sqlite DB
// and a nil cache so the DB code paths are exercised directly.
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db, nil), db
}

// newTestServiceWithCache returns a Service with a memory-only cache
// (enabled=false → L1 sync.Map only, no Redis) so cache hit/miss branches
// in GetSummary are exercised.
func newTestServiceWithCache(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	c := cache.New("", "")
	return NewService(db, c), db
}

// seedProject creates and returns a project with the given status and stage.
func seedProject(t *testing.T, db *gorm.DB, code, name, status, stage string, corr model.ID) model.Project {
	t.Helper()
	p := model.Project{
		ID:                model.NewUUID(),
		Code:              code,
		Name:              name,
		Status:            status,
		CurrentStage:      stage,
		RootCorrelationID: corr,
	}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return p
}

// seedBatch creates and returns a goods batch.
func seedBatch(t *testing.T, db *gorm.DB, lotNo string, projID, corr model.ID) model.GoodsBatch {
	t.Helper()
	b := model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         lotNo,
		ProjectID:     projID,
		CorrelationID: corr,
		CurrentStage:  "procurement",
		Lifecycle:     "active",
	}
	if err := db.Create(&b).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}
	return b
}

// seedSupplier creates and returns a supplier.
func seedSupplier(t *testing.T, db *gorm.DB, code, name string) model.Supplier {
	t.Helper()
	s := model.Supplier{ID: model.NewUUID(), Code: code, Name: name}
	if err := db.Create(&s).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	return s
}

// seedMaterial creates and returns a material.
func seedMaterial(t *testing.T, db *gorm.DB, code, name string) model.Material {
	t.Helper()
	m := model.Material{ID: model.NewUUID(), Code: code, Name: name}
	if err := db.Create(&m).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	return m
}

// seedProduct creates and returns a product.
func seedProduct(t *testing.T, db *gorm.DB, code, name string) model.Product {
	t.Helper()
	p := model.Product{ID: model.NewUUID(), Code: code, Name: name}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	return p
}

// seedWarehouse creates and returns a warehouse.
func seedWarehouse(t *testing.T, db *gorm.DB, code, name string) model.Warehouse {
	t.Helper()
	w := model.Warehouse{ID: model.NewUUID(), Code: code, Name: name}
	if err := db.Create(&w).Error; err != nil {
		t.Fatalf("create warehouse: %v", err)
	}
	return w
}

// seedPurchaseOrder creates a purchase order with given status and correlation.
func seedPurchaseOrder(t *testing.T, db *gorm.DB, no string, suppID, corr model.ID, status string, amount float64) model.PurchaseOrder {
	t.Helper()
	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: no,
		SupplierID:      suppID,
		CorrelationID:   corr,
		Status:          status,
		TotalAmount:     amount,
	}
	if err := db.Create(&po).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}
	return po
}

// seedProductionOrder creates a production order with given status.
func seedProductionOrder(t *testing.T, db *gorm.DB, no string, prodID, corr model.ID, status string) model.ProductionOrder {
	t.Helper()
	mo := model.ProductionOrder{
		ID:                model.NewUUID(),
		ProductionOrderNo: no,
		ProductID:         prodID,
		CorrelationID:     corr,
		Status:            status,
	}
	if err := db.Create(&mo).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}
	return mo
}

// seedQualityInspection creates a quality inspection with given result.
func seedQualityInspection(t *testing.T, db *gorm.DB, no, result string, corr *model.ID) model.QualityInspection {
	t.Helper()
	qi := model.QualityInspection{
		ID:             model.NewUUID(),
		InspectionNo:   no,
		InspectionType: "incoming",
		SourceType:     "purchase_order",
		SourceID:       model.NewUUID(),
		CorrelationID:  corr,
		Result:         result,
	}
	if err := db.Create(&qi).Error; err != nil {
		t.Fatalf("create quality inspection: %v", err)
	}
	return qi
}

// seedShipment creates a shipment with given status.
func seedShipment(t *testing.T, db *gorm.DB, no string, corr model.ID, status string) model.Shipment {
	t.Helper()
	s := model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    no,
		CorrelationID: corr,
		Status:        status,
	}
	if err := db.Create(&s).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}
	return s
}

// seedInvoice creates an invoice with given status.
func seedInvoice(t *testing.T, db *gorm.DB, no, status string, corr *model.ID, amount float64) model.Invoice {
	t.Helper()
	inv := model.Invoice{
		ID:          model.NewUUID(),
		InvoiceNo:   no,
		InvoiceType: "sales",
		InvoiceKind: "digital_normal",
		CorrelationID: corr,
		Status:      status,
		TotalAmount: amount,
	}
	if err := db.Create(&inv).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	return inv
}

// seedContract creates a contract with given status.
func seedContract(t *testing.T, db *gorm.DB, no, title, status string, corr model.ID) model.Contract {
	t.Helper()
	c := model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    no,
		Title:         title,
		ContractType:  "sales",
		CorrelationID: corr,
		Status:        status,
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("create contract: %v", err)
	}
	return c
}

// seedFieldDocument creates a field document with given module type and status.
func seedFieldDocument(t *testing.T, db *gorm.DB, no, moduleType, status string, corr model.ID) model.FieldDocument {
	t.Helper()
	fd := model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    moduleType,
		FieldDocNo:    no,
		CorrelationID: corr,
		Status:        status,
	}
	if err := db.Create(&fd).Error; err != nil {
		t.Fatalf("create field document: %v", err)
	}
	return fd
}

// seedOutboundOrder creates an outbound order with given status.
func seedOutboundOrder(t *testing.T, db *gorm.DB, no string, matID, whID, corr model.ID, status string) model.OutboundOrder {
	t.Helper()
	oo := model.OutboundOrder{
		ID:              model.NewUUID(),
		OutboundOrderNo: no,
		CorrelationID:   corr,
		MaterialID:      matID,
		WarehouseID:     whID,
		Quantity:        10,
		LotNo:           "LOT-1",
		Status:          status,
	}
	if err := db.Create(&oo).Error; err != nil {
		t.Fatalf("create outbound order: %v", err)
	}
	return oo
}

// seedInventory creates an inventory record.
func seedInventory(t *testing.T, db *gorm.DB, matID, whID model.ID, lotNo string, qty float64) model.Inventory {
	t.Helper()
	inv := model.Inventory{
		ID:          model.NewUUID(),
		MaterialID:  matID,
		WarehouseID: whID,
		LotNo:       lotNo,
		Quantity:    qty,
	}
	if err := db.Create(&inv).Error; err != nil {
		t.Fatalf("create inventory: %v", err)
	}
	return inv
}

// seedInventoryTxn creates an inventory transaction.
func seedInventoryTxn(t *testing.T, db *gorm.DB, no string, matID, whID, corr model.ID, lotNo string) model.InventoryTransaction {
	t.Helper()
	txn := model.InventoryTransaction{
		ID:              model.NewUUID(),
		TransactionNo:   no,
		MaterialID:      matID,
		WarehouseID:     whID,
		LotNo:           lotNo,
		TransactionType: "in",
		Quantity:        10,
		CorrelationID:   &corr,
	}
	if err := db.Create(&txn).Error; err != nil {
		t.Fatalf("create inventory transaction: %v", err)
	}
	return txn
}

// seedTraceEvent creates a traceability event.
func seedTraceEvent(t *testing.T, db *gorm.DB, eventType, aggType string, corr *model.ID, occurredAt time.Time) model.TraceabilityEvent {
	t.Helper()
	ev := model.TraceabilityEvent{
		ID:            model.NewUUID(),
		EventID:       model.NewUUID(),
		EventType:     eventType,
		AggregateType: aggType,
		AggregateID:   model.NewUUID().String(),
		CorrelationID: corr,
		EventData:     []byte("{}"),
		OccurredAt:    occurredAt,
	}
	if err := db.Create(&ev).Error; err != nil {
		t.Fatalf("create traceability event: %v", err)
	}
	return ev
}

// =============================================================================
// NewService
// =============================================================================

func TestNewService_NotNil(t *testing.T) {
	s := NewService(nil, nil)
	if s == nil {
		t.Fatal("NewService should not return nil")
	}
}

// =============================================================================
// GetSummary - nil cache paths
// =============================================================================

func TestGetSummary_NilCache_BypassCache(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary == nil {
		t.Fatal("summary should not be nil")
	}
	if summary.GeneratedAt.IsZero() {
		t.Error("GeneratedAt should be set")
	}
	// Empty DB → all counts should be 0
	if summary.PurchaseOrders != 0 {
		t.Errorf("PurchaseOrders = %d, want 0", summary.PurchaseOrders)
	}
	if summary.ProductionOrders != 0 {
		t.Errorf("ProductionOrders = %d, want 0", summary.ProductionOrders)
	}
	if summary.Projects != 0 {
		t.Errorf("Projects = %d, want 0", summary.Projects)
	}
}

func TestGetSummary_NilCache_NoBypass(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	// With nil cache, bypassCache=false should still go to DB path (cache == nil check)
	summary, err := svc.GetSummary(ctx, query.Scope{}, false)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary == nil {
		t.Fatal("summary should not be nil")
	}
}

func TestGetSummary_EmptyDB_AllZeros(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.PurchaseOrders != 0 || summary.ProductionOrders != 0 {
		t.Errorf("empty DB counts should be 0")
	}
	if summary.PendingInspections != 0 {
		t.Errorf("PendingInspections = %d, want 0", summary.PendingInspections)
	}
	if summary.InventoryItems != 0 {
		t.Errorf("InventoryItems = %d, want 0", summary.InventoryItems)
	}
	if summary.LowStockItems != 0 {
		t.Errorf("LowStockItems = %d, want 0", summary.LowStockItems)
	}
	if summary.ShipmentsInTransit != 0 {
		t.Errorf("ShipmentsInTransit = %d, want 0", summary.ShipmentsInTransit)
	}
	if summary.UnpaidInvoices != 0 {
		t.Errorf("UnpaidInvoices = %d, want 0", summary.UnpaidInvoices)
	}
	if summary.InspectionPassRate != 0 {
		t.Errorf("InspectionPassRate = %v, want 0", summary.InspectionPassRate)
	}
	if summary.Projects != 0 {
		t.Errorf("Projects = %d, want 0", summary.Projects)
	}
	if summary.Contracts != 0 {
		t.Errorf("Contracts = %d, want 0", summary.Contracts)
	}
	if summary.ShipmentsTotal != 0 {
		t.Errorf("ShipmentsTotal = %d, want 0", summary.ShipmentsTotal)
	}
	if summary.Installations != 0 {
		t.Errorf("Installations = %d, want 0", summary.Installations)
	}
	if len(summary.Pipeline) != 6 {
		t.Errorf("Pipeline stages = %d, want 6", len(summary.Pipeline))
	}
	if len(summary.RecentOrders) != 0 {
		t.Errorf("RecentOrders = %d, want 0", len(summary.RecentOrders))
	}
	if len(summary.RecentActivities) != 0 {
		t.Errorf("RecentActivities = %d, want 0", len(summary.RecentActivities))
	}
}

// =============================================================================
// GetSummary - with cache paths
// =============================================================================

func TestGetSummary_WithCache_BypassTrue(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	corr := model.NewUUID()
	seedShipment(t, db, "SH-1", corr, "created")

	// bypassCache=true should skip cache even when cache is set
	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ShipmentsInTransit != 1 {
		t.Errorf("ShipmentsInTransit = %d, want 1", summary.ShipmentsInTransit)
	}
}

func TestGetSummary_WithCache_CacheMissThenHit(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	corr := model.NewUUID()
	seedShipment(t, db, "SH-CACHE", corr, "created")

	// First call: cache miss → loader → store in L1
	summary1, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, false)
	if err != nil {
		t.Fatalf("GetSummary first call error: %v", err)
	}
	if summary1.ShipmentsInTransit != 1 {
		t.Errorf("first call ShipmentsInTransit = %d, want 1", summary1.ShipmentsInTransit)
	}

	// Second call: cache hit from L1
	summary2, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, false)
	if err != nil {
		t.Fatalf("GetSummary second call error: %v", err)
	}
	if summary2.ShipmentsInTransit != 1 {
		t.Errorf("cached ShipmentsInTransit = %d, want 1", summary2.ShipmentsInTransit)
	}
}

// =============================================================================
// GetSummary - KPI counts
// =============================================================================

func TestGetSummary_PurchaseOrders_KPI(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S1", "供应商1")
	corr := model.NewUUID()

	// Active statuses (not closed/cancelled/received)
	seedPurchaseOrder(t, db, "PO-1", supp.ID, corr, "draft", 100)
	seedPurchaseOrder(t, db, "PO-2", supp.ID, corr, "approved", 200)
	// Excluded statuses
	seedPurchaseOrder(t, db, "PO-3", supp.ID, corr, "closed", 300)
	seedPurchaseOrder(t, db, "PO-4", supp.ID, corr, "cancelled", 400)
	seedPurchaseOrder(t, db, "PO-5", supp.ID, corr, "received", 500)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.PurchaseOrders != 2 {
		t.Errorf("PurchaseOrders = %d, want 2 (only draft+approved)", summary.PurchaseOrders)
	}
}

func TestGetSummary_ProductionOrders_KPI(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	prod := seedProduct(t, db, "P1", "产品1")
	corr := model.NewUUID()

	// Active statuses
	seedProductionOrder(t, db, "MO-1", prod.ID, corr, "planned")
	seedProductionOrder(t, db, "MO-2", prod.ID, corr, "in_progress")
	seedProductionOrder(t, db, "MO-3", prod.ID, corr, "paused")
	// Excluded
	seedProductionOrder(t, db, "MO-4", prod.ID, corr, "completed")

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ProductionOrders != 3 {
		t.Errorf("ProductionOrders = %d, want 3 (planned+in_progress+paused)", summary.ProductionOrders)
	}
}

func TestGetSummary_PendingInspections_KPI(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	seedQualityInspection(t, db, "QI-1", "pending", &corr)
	seedQualityInspection(t, db, "QI-2", "pending", &corr)
	seedQualityInspection(t, db, "QI-3", "pass", &corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.PendingInspections != 2 {
		t.Errorf("PendingInspections = %d, want 2", summary.PendingInspections)
	}
}

func TestGetSummary_InspectionPassRate(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	// 3 pass + 1 fail = 75% pass rate
	seedQualityInspection(t, db, "QI-P1", "pass", &corr)
	seedQualityInspection(t, db, "QI-P2", "passed", &corr)
	seedQualityInspection(t, db, "QI-P3", "pass", &corr)
	seedQualityInspection(t, db, "QI-F1", "fail", &corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.InspectionPassRate != 75.0 {
		t.Errorf("InspectionPassRate = %v, want 75.0", summary.InspectionPassRate)
	}
}

func TestGetSummary_InspectionPassRate_NoInspections(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	// Only pending inspections, no pass/fail
	seedQualityInspection(t, db, "QI-PEND", "pending", &corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.InspectionPassRate != 0 {
		t.Errorf("InspectionPassRate = %v, want 0 (no pass/fail inspections)", summary.InspectionPassRate)
	}
}

func TestGetSummary_ShipmentsInTransit_KPI(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	// In-transit statuses
	seedShipment(t, db, "SH-1", corr, "created")
	seedShipment(t, db, "SH-2", corr, "shipped")
	seedShipment(t, db, "SH-3", corr, "in_transit")
	seedShipment(t, db, "SH-4", corr, "arrived")
	// Excluded
	seedShipment(t, db, "SH-5", corr, "delivered")
	seedShipment(t, db, "SH-6", corr, "closed")

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ShipmentsInTransit != 4 {
		t.Errorf("ShipmentsInTransit = %d, want 4", summary.ShipmentsInTransit)
	}
}

func TestGetSummary_UnpaidInvoices_KPI(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	// Unpaid statuses
	seedInvoice(t, db, "INV-1", "draft", &corr, 100)
	seedInvoice(t, db, "INV-2", "sent", &corr, 200)
	// Paid
	seedInvoice(t, db, "INV-3", "paid", &corr, 300)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.UnpaidInvoices != 2 {
		t.Errorf("UnpaidInvoices = %d, want 2 (draft+sent)", summary.UnpaidInvoices)
	}
}

// =============================================================================
// GetSummary - extended stats
// =============================================================================

func TestGetSummary_Projects_GlobalView(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	// Active projects (not closed)
	seedProject(t, db, "P1", "项目1", "planning", "", corr)
	seedProject(t, db, "P2", "项目2", "executing", "production", corr)
	// Closed project (excluded)
	seedProject(t, db, "P3", "项目3", "closed", "assets", corr)

	// Global scope (no project/batch/correlation filter)
	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.Projects != 2 {
		t.Errorf("Projects = %d, want 2 (non-closed)", summary.Projects)
	}
}

func TestGetSummary_Projects_ScopedView(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-SC", "范围项目", "executing", "production", corr)

	// Add another project with different correlation
	proj2 := model.Project{
		ID: model.NewUUID(), Code: "P-SC2", Name: "项目2",
		Status: "executing", RootCorrelationID: model.NewUUID(),
	}
	db.Create(&proj2)

	// Note: ApplyScope filters by project_id/correlation_id columns, but the
	// projects table uses root_correlation_id (not correlation_id) and has no
	// project_id column. So scoped project count may be 0 — this tests that
	// the code path runs without error and returns a valid summary.
	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary == nil {
		t.Fatal("summary should not be nil")
	}
	// Scope should be set
	if summary.Scope == nil {
		t.Error("Scope should be set for scoped view")
	}
}

func TestGetSummary_Contracts_Stats(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	seedContract(t, db, "C-1", "合同1", "draft", corr)
	seedContract(t, db, "C-2", "合同2", "signed", corr)
	seedContract(t, db, "C-3", "合同3", "draft", corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.Contracts != 3 {
		t.Errorf("Contracts = %d, want 3", summary.Contracts)
	}
	if summary.ContractsPending != 2 {
		t.Errorf("ContractsPending = %d, want 2 (draft)", summary.ContractsPending)
	}
}

func TestGetSummary_Shipments_Stats(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	seedShipment(t, db, "SH-1", corr, "created")
	seedShipment(t, db, "SH-2", corr, "delivered")
	seedShipment(t, db, "SH-3", corr, "shipped")

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ShipmentsTotal != 3 {
		t.Errorf("ShipmentsTotal = %d, want 3", summary.ShipmentsTotal)
	}
	if summary.ShipmentsDelivered != 1 {
		t.Errorf("ShipmentsDelivered = %d, want 1", summary.ShipmentsDelivered)
	}
}

func TestGetSummary_Installations_Stats(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	seedFieldDocument(t, db, "FD-1", "installation", "pending", corr)
	seedFieldDocument(t, db, "FD-2", "installation", "completed", corr)
	seedFieldDocument(t, db, "FD-3", "acceptance", "completed", corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.Installations != 2 {
		t.Errorf("Installations = %d, want 2", summary.Installations)
	}
	if summary.InstallationsPending != 1 {
		t.Errorf("InstallationsPending = %d, want 1", summary.InstallationsPending)
	}
}

func TestGetSummary_PendingOutbound_Pipeline(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	mat := seedMaterial(t, db, "M1", "物料1")
	wh := seedWarehouse(t, db, "W1", "仓库1")

	seedOutboundOrder(t, db, "OO-1", mat.ID, wh.ID, corr, "draft")
	seedOutboundOrder(t, db, "OO-2", mat.ID, wh.ID, corr, "pending")
	seedOutboundOrder(t, db, "OO-3", mat.ID, wh.ID, corr, "approved")
	seedOutboundOrder(t, db, "OO-4", mat.ID, wh.ID, corr, "completed")

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	// Pipeline warehouse stage should reflect pending outbound count
	warehouseStage := findPipelineStage(summary.Pipeline, "warehouse")
	if warehouseStage == nil {
		t.Fatal("warehouse pipeline stage not found")
	}
	if warehouseStage.Count != 3 {
		t.Errorf("warehouse pipeline Count = %d, want 3 (draft+pending+approved)", warehouseStage.Count)
	}
}

func TestGetSummary_PipelineStatuses(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// Empty DB → PendingInspections=0 → quality status should be "active"
	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	qualityStage := findPipelineStage(summary.Pipeline, "quality")
	if qualityStage == nil {
		t.Fatal("quality pipeline stage not found")
	}
	if qualityStage.Status != "active" {
		t.Errorf("quality Status = %q, want active (no pending)", qualityStage.Status)
	}
	financeStage := findPipelineStage(summary.Pipeline, "finance")
	if financeStage == nil {
		t.Fatal("finance pipeline stage not found")
	}
	if financeStage.Status != "active" {
		t.Errorf("finance Status = %q, want active (no unpaid)", financeStage.Status)
	}

	// Now add pending inspections → quality status should be "warning"
	corr := model.NewUUID()
	seedQualityInspection(t, db, "QI-W", "pending", &corr)
	seedInvoice(t, db, "INV-W", "draft", &corr, 100)

	summary2, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	qualityStage2 := findPipelineStage(summary2.Pipeline, "quality")
	if qualityStage2.Status != "warning" {
		t.Errorf("quality Status = %q, want warning (has pending)", qualityStage2.Status)
	}
	financeStage2 := findPipelineStage(summary2.Pipeline, "finance")
	if financeStage2.Status != "warning" {
		t.Errorf("finance Status = %q, want warning (has unpaid)", financeStage2.Status)
	}
}

func findPipelineStage(stages []PipelineStage, key string) *PipelineStage {
	for i := range stages {
		if stages[i].Key == key {
			return &stages[i]
		}
	}
	return nil
}

// =============================================================================
// GetSummary - Inventory stats
// =============================================================================

func TestGetSummary_Inventory_GlobalScope(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	mat := seedMaterial(t, db, "M-INV", "物料库存")
	wh := seedWarehouse(t, db, "W-INV", "仓库")

	seedInventory(t, db, mat.ID, wh.ID, "LOT-A", 100)
	seedInventory(t, db, mat.ID, wh.ID, "LOT-B", 5)  // low stock (< 10)

	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.InventoryItems != 2 {
		t.Errorf("InventoryItems = %d, want 2", summary.InventoryItems)
	}
	if summary.LowStockItems != 1 {
		t.Errorf("LowStockItems = %d, want 1", summary.LowStockItems)
	}
}

func TestGetSummary_Inventory_ScopedByCorrelation(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	mat := seedMaterial(t, db, "M-SC", "物料范围")
	wh := seedWarehouse(t, db, "W-SC", "仓库范围")

	// Create inventory matching the scope via inventory_transaction
	seedInventory(t, db, mat.ID, wh.ID, "LOT-SC", 50)
	seedInventoryTxn(t, db, "TXN-SC", mat.ID, wh.ID, corr, "LOT-SC")

	// Inventory not matching scope
	mat2 := seedMaterial(t, db, "M-NS", "物料不匹配")
	seedInventory(t, db, mat2.ID, wh.ID, "LOT-NS", 30)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.InventoryItems != 1 {
		t.Errorf("InventoryItems = %d, want 1 (scoped)", summary.InventoryItems)
	}
}

// =============================================================================
// GetSummary - Scope info and context label
// =============================================================================

func TestGetSummary_ScopeInfo_Set(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.Scope == nil {
		t.Fatal("Scope should be set when scope is non-empty")
	}
	if summary.Scope.CorrelationID != corr.String() {
		t.Errorf("Scope.CorrelationID = %q, want %q", summary.Scope.CorrelationID, corr.String())
	}
}

func TestGetSummary_ScopeInfo_NotSet_ForGlobalScope(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	summary, err := svc.GetSummary(ctx, query.Scope{}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.Scope != nil {
		t.Errorf("Scope should be nil for global scope, got %+v", summary.Scope)
	}
}

// =============================================================================
// fillScopeMeta - batch scope
// =============================================================================

func TestFillScopeMeta_BatchScope_WithMaterial(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-FB", "项目FB", "executing", "production", corr)
	mat := seedMaterial(t, db, "M-FB", "物料FB")
	batch := seedBatch(t, db, "LOT-FB", proj.ID, corr)
	batch.MaterialID = &mat.ID
	batch.CurrentStage = "shipping"
	db.Save(&batch)

	summary, err := svc.GetSummary(ctx, query.Scope{BatchID: batch.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ContextLabel == "" {
		t.Error("ContextLabel should be set for batch scope")
	}
	// Should contain lot number and material name
	if !contains(summary.ContextLabel, "LOT-FB") {
		t.Errorf("ContextLabel = %q, want to contain LOT-FB", summary.ContextLabel)
	}
	if !contains(summary.ContextLabel, "物料FB") {
		t.Errorf("ContextLabel = %q, want to contain material name", summary.ContextLabel)
	}
	if summary.FlowProgress == 0 {
		t.Error("FlowProgress should be non-zero for shipping stage")
	}
}

func TestFillScopeMeta_BatchScope_NoMaterial(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-FB2", "项目FB2", "planning", "", corr)
	batch := seedBatch(t, db, "LOT-FB2", proj.ID, corr)
	batch.CurrentStage = "procurement"
	db.Save(&batch)

	summary, err := svc.GetSummary(ctx, query.Scope{BatchID: batch.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ContextLabel != "LOT-FB2" {
		t.Errorf("ContextLabel = %q, want LOT-FB2 (no material)", summary.ContextLabel)
	}
}

func TestFillScopeMeta_BatchScope_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	fakeBatchID := model.NewUUID().String()

	summary, err := svc.GetSummary(ctx, query.Scope{BatchID: fakeBatchID}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	// fillScopeMeta returns early if batch not found
	if summary.ContextLabel != "" {
		t.Errorf("ContextLabel = %q, want empty (batch not found)", summary.ContextLabel)
	}
}

// =============================================================================
// fillScopeMeta - project scope
// =============================================================================

func TestFillScopeMeta_ProjectScope_WithBatches(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-FP", "项目FP", "executing", "production", corr)
	batch1 := seedBatch(t, db, "LOT-FP1", proj.ID, corr)
	batch1.CurrentStage = "production"
	db.Save(&batch1)
	batch2 := seedBatch(t, db, "LOT-FP2", proj.ID, corr)
	batch2.CurrentStage = "shipping"
	db.Save(&batch2)

	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ContextLabel == "" {
		t.Error("ContextLabel should be set for project scope")
	}
	if !contains(summary.ContextLabel, "P-FP") {
		t.Errorf("ContextLabel = %q, want to contain project code", summary.ContextLabel)
	}
	if summary.FlowProgress == 0 {
		t.Error("FlowProgress should be non-zero with active batches")
	}
}

func TestFillScopeMeta_ProjectScope_NoBatches(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-FP2", "项目FP2", "executing", "shipping", corr)
	// No batches for this project

	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if !contains(summary.ContextLabel, "P-FP2") {
		t.Errorf("ContextLabel = %q, want to contain project code", summary.ContextLabel)
	}
	// Should fall back to project's own stage
	if summary.FlowProgress == 0 {
		t.Error("FlowProgress should be non-zero (from project stage)")
	}
}

func TestFillScopeMeta_ProjectScope_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	fakeProjID := model.NewUUID().String()

	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: fakeProjID}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.ContextLabel != "" {
		t.Errorf("ContextLabel = %q, want empty (project not found)", summary.ContextLabel)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// =============================================================================
// collectRecentOrders
// =============================================================================

func TestCollectRecentOrders_PurchaseAndProduction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S-RO", "供应商RO")
	prod := seedProduct(t, db, "P-RO", "产品RO")
	corr := model.NewUUID()

	seedPurchaseOrder(t, db, "PO-RO1", supp.ID, corr, "draft", 100)
	seedPurchaseOrder(t, db, "PO-RO2", supp.ID, corr, "approved", 200)
	seedProductionOrder(t, db, "MO-RO1", prod.ID, corr, "planned")

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if len(summary.RecentOrders) != 3 {
		t.Errorf("RecentOrders count = %d, want 3", len(summary.RecentOrders))
	}
	// Verify sorted by CreatedAt DESC (all created roughly at same time, just check they exist)
	types := map[string]bool{}
	for _, o := range summary.RecentOrders {
		types[o.Type] = true
	}
	if !types["purchase"] {
		t.Error("expected purchase type in recent orders")
	}
	if !types["production"] {
		t.Error("expected production type in recent orders")
	}
}

func TestCollectRecentOrders_Limit(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S-RL", "供应商RL")
	corr := model.NewUUID()

	// Create more than 5 purchase orders
	for i := 0; i < 8; i++ {
		seedPurchaseOrder(t, db, "PO-RL-"+string(rune('A'+i)), supp.ID, corr, "draft", 100)
	}

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if len(summary.RecentOrders) > 5 {
		t.Errorf("RecentOrders count = %d, should be capped at 5", len(summary.RecentOrders))
	}
}

// =============================================================================
// collectRecentActivities
// =============================================================================

func TestCollectRecentActivities_MultipleEntityTypes(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S-ACT", "供应商ACT")
	prod := seedProduct(t, db, "P-ACT", "产品ACT")
	mat := seedMaterial(t, db, "M-ACT", "物料ACT")
	wh := seedWarehouse(t, db, "W-ACT", "仓库ACT")
	corr := model.NewUUID()

	seedPurchaseOrder(t, db, "PO-ACT", supp.ID, corr, "approved", 100)
	seedProductionOrder(t, db, "MO-ACT", prod.ID, corr, "in_progress")
	seedQualityInspection(t, db, "QI-ACT", "pass", &corr)
	seedOutboundOrder(t, db, "OO-ACT", mat.ID, wh.ID, corr, "approved")
	seedShipment(t, db, "SH-ACT", corr, "shipped")
	seedInvoice(t, db, "INV-ACT", "sent", &corr, 100)
	seedFieldDocument(t, db, "FD-ACT", "installation", "pending", corr)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if len(summary.RecentActivities) == 0 {
		t.Fatal("RecentActivities should not be empty")
	}
	// Verify multiple entity types present
	entityTypes := map[string]bool{}
	for _, a := range summary.RecentActivities {
		entityTypes[a.EntityType] = true
	}
	if len(entityTypes) < 5 {
		t.Errorf("entity types = %d, want >= 5", len(entityTypes))
	}
}

func TestCollectRecentActivities_ScopeFiltering(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S-SF", "供应商SF")
	corr1 := model.NewUUID()
	corr2 := model.NewUUID()

	// Orders with corr1
	seedPurchaseOrder(t, db, "PO-SF1", supp.ID, corr1, "draft", 100)
	// Orders with corr2
	seedPurchaseOrder(t, db, "PO-SF2", supp.ID, corr2, "draft", 200)

	// Query with corr1 scope
	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr1.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	for _, a := range summary.RecentActivities {
		if a.CorrelationID != corr1.String() {
			t.Errorf("activity CorrelationID = %q, want %q (scope filtered)", a.CorrelationID, corr1.String())
		}
	}
}

func TestCollectRecentActivities_Deduplication(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supp := seedSupplier(t, db, "S-DD", "供应商DD")
	corr := model.NewUUID()

	// Same purchase order should not appear twice (dedup by EntityType:ID)
	seedPurchaseOrder(t, db, "PO-DD", supp.ID, corr, "draft", 100)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	poCount := 0
	for _, a := range summary.RecentActivities {
		if a.EntityType == "purchase_order" {
			poCount++
		}
	}
	if poCount > 1 {
		t.Errorf("purchase_order activities = %d, want <= 1 (deduplicated)", poCount)
	}
}

func TestCollectRecentActivities_TraceEvents(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	now := time.Now()

	// Create a trace event with correlation_id
	seedTraceEvent(t, db, "PURCHASE_CREATED", "purchase_order", &corr, now)

	summary, err := svc.GetSummary(ctx, query.Scope{CorrelationID: corr.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	found := false
	for _, a := range summary.RecentActivities {
		if a.EntityType == "purchase_order" && a.DocNo == "PURCHASE_CREATED" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected trace event in recent activities")
	}
}

// =============================================================================
// activityAction (direct unit test)
// =============================================================================

func TestActivityAction_AllStatuses(t *testing.T) {
	tests := []struct {
		entityType string
		status     string
		wantSubstr string
	}{
		{"purchase_order", "draft", "草稿"},
		{"purchase_order", "submitted", "待处理"},
		{"purchase_order", "pending", "待处理"},
		{"purchase_order", "approved", "已审批"},
		{"purchase_order", "confirmed", "已审批"},
		{"purchase_order", "signed", "已审批"},
		{"production_order", "in_progress", "进行中"},
		{"production_order", "executing", "进行中"},
		{"production_order", "planned", "进行中"},
		{"shipment", "shipped", "运输中"},
		{"shipment", "in_transit", "运输中"},
		{"shipment", "created", "运输中"},
		{"shipment", "delivered", "已完成"},
		{"invoice", "completed", "已完成"},
		{"quality_inspection", "received", "已完成"},
		{"outbound_order", "closed", "已完成"},
		{"quality_inspection", "pass", "检验合格"},
		{"quality_inspection", "passed", "检验合格"},
		{"quality_inspection", "fail", "检验不合格"},
		{"quality_inspection", "failed", "检验不合格"},
		{"purchase_order", "cancelled", "已取消"},
		{"purchase_order", "rejected", "已取消"},
		{"purchase_order", "unknown_status", "unknown_status"},
	}
	for _, tt := range tests {
		got := activityAction(tt.entityType, tt.status)
		if !containsStr(got, tt.wantSubstr) {
			t.Errorf("activityAction(%q, %q) = %q, want to contain %q", tt.entityType, tt.status, got, tt.wantSubstr)
		}
	}
}

func TestActivityAction_UnknownEntityType(t *testing.T) {
	got := activityAction("unknown_entity", "draft")
	if !containsStr(got, "unknown_entity") {
		t.Errorf("activityAction for unknown entity should contain entity type, got %q", got)
	}
	if !containsStr(got, "草稿") {
		t.Errorf("activityAction for draft status should contain 草稿, got %q", got)
	}
}

func TestActivityAction_EntityLabel(t *testing.T) {
	labels := map[string]string{
		"purchase_order":     "采购订单",
		"production_order":   "生产工单",
		"quality_inspection": "质量检验",
		"outbound_order":     "出库备运",
		"shipment":           "物流发货",
		"invoice":            "财务发票",
		"delivery_receipt":   "签收入库",
		"installation":       "安装调试",
		"acceptance":         "验收上线",
		"asset":              "资产管理",
	}
	for entityType, label := range labels {
		got := activityAction(entityType, "draft")
		if !containsStr(got, label) {
			t.Errorf("activityAction(%q, ...) = %q, want to contain label %q", entityType, got, label)
		}
	}
}

// =============================================================================
// GetSummary - scope filtering by project_id and batch_id
// =============================================================================

func TestGetSummary_ScopeByProjectID(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-SP", "项目SP", "executing", "production", corr)
	supp := seedSupplier(t, db, "S-SP", "供应商SP")

	// Purchase order with project_id matching
	po := seedPurchaseOrder(t, db, "PO-SP", supp.ID, corr, "draft", 100)
	po.ProjectID = &proj.ID
	db.Save(&po)

	// Another PO without project_id
	seedPurchaseOrder(t, db, "PO-SP2", supp.ID, model.NewUUID(), "draft", 200)

	// ApplyScope matches project_id OR correlation_id
	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.PurchaseOrders != 1 {
		t.Errorf("PurchaseOrders = %d, want 1 (scoped by project)", summary.PurchaseOrders)
	}
}

func TestGetSummary_ScopeByBatchID(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-SB", "项目SB", "executing", "production", corr)
	batch := seedBatch(t, db, "LOT-SB", proj.ID, corr)
	supp := seedSupplier(t, db, "S-SB", "供应商SB")

	// Purchase order with batch_id matching
	po := seedPurchaseOrder(t, db, "PO-SB", supp.ID, corr, "draft", 100)
	po.BatchID = &batch.ID
	db.Save(&po)

	// Another PO without batch_id
	seedPurchaseOrder(t, db, "PO-SB2", supp.ID, model.NewUUID(), "draft", 200)

	summary, err := svc.GetSummary(ctx, query.Scope{BatchID: batch.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	if summary.PurchaseOrders != 1 {
		t.Errorf("PurchaseOrders = %d, want 1 (scoped by batch)", summary.PurchaseOrders)
	}
}

// =============================================================================
// GetSummary - field documents scope in activities
// =============================================================================

func TestCollectRecentActivities_FieldDocuments_ProjectScope(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-FD", "项目FD", "executing", "production", corr)

	// Field document with project_id
	fd := seedFieldDocument(t, db, "FD-PS", "installation", "pending", corr)
	fd.ProjectID = &proj.ID
	db.Save(&fd)

	// Field document without project_id
	seedFieldDocument(t, db, "FD-NS", "installation", "pending", model.NewUUID())

	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	found := false
	for _, a := range summary.RecentActivities {
		if a.DocNo == "FD-PS" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected field document FD-PS in recent activities (project scoped)")
	}
}

// =============================================================================
// GetSummary - trace events with project/batch scope (subquery path)
// =============================================================================

func TestCollectRecentActivities_TraceEvents_ProjectScope(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	proj := seedProject(t, db, "P-TE", "项目TE", "executing", "production", corr)
	supp := seedSupplier(t, db, "S-TE", "供应商TE")

	// Purchase order with project_id (so trace event subquery can find correlation_id)
	po := seedPurchaseOrder(t, db, "PO-TE", supp.ID, corr, "draft", 100)
	po.ProjectID = &proj.ID
	db.Save(&po)

	// Trace event with correlation_id matching the purchase order's correlation_id
	seedTraceEvent(t, db, "PO_CREATED", "purchase_order", &corr, time.Now())

	summary, err := svc.GetSummary(ctx, query.Scope{ProjectID: proj.ID.String()}, true)
	if err != nil {
		t.Fatalf("GetSummary error: %v", err)
	}
	// The trace event should appear via the subquery path
	found := false
	for _, a := range summary.RecentActivities {
		if a.DocNo == "PO_CREATED" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected trace event PO_CREATED in recent activities (project scoped via subquery)")
	}
}

// Ensure time import is used.
var _ = time.Now
