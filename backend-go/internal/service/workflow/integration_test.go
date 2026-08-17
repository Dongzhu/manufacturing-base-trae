package workflow

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	projsvc "github.com/manufacturing-base/backend-go/internal/service/project"
	"github.com/manufacturing-base/backend-go/internal/service/quality"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/service/warehouse"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// =============================================================================
// 测试辅助函数
// =============================================================================

// newTraceDB 创建一个独立的 SQLite 内存数据库，仅用于 trace.Service 记录事件。
// 关键点：warehouse/quality/project 服务的 trace.Record 在事务内部被调用，
// 若 trace 与主业务共用同一个 *gorm.DB，SQLite 共享缓存模式下的表级锁
// 会导致 "database table is locked" 错误。通过使用独立的 trace DB 彻底规避。
func newTraceDB(t *testing.T) *gorm.DB {
	t.Helper()
	traceDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open trace db: %v", err)
	}
	if err := traceDB.AutoMigrate(&model.TraceabilityEvent{}); err != nil {
		t.Fatalf("migrate trace db: %v", err)
	}
	return traceDB
}

// newTestWorkflowService 创建完整的 workflow 服务实例，包含所有依赖服务。
// trace 服务使用独立的内存 DB 以避免 SQLite 锁冲突。
func newTestWorkflowService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := newTraceDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "") // memory-only, enabled=false
	whSvc := warehouse.NewService(db, traceSvc, c)
	qualSvc := quality.NewService(db, traceSvc, c)
	projSvc := projsvc.NewService(db, traceSvc, c)
	svc := NewService(db, whSvc, qualSvc, traceSvc, projSvc)
	return svc, db
}

// newTestWorkflowServiceNoProject 创建不带 project 服务的 workflow 实例，
// 用于测试 advanceBatch 在 project 为 nil 时的行为。
func newTestWorkflowServiceNoProject(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := newTraceDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "")
	whSvc := warehouse.NewService(db, traceSvc, c)
	qualSvc := quality.NewService(db, traceSvc, c)
	svc := NewService(db, whSvc, qualSvc, traceSvc, nil)
	return svc, db
}

func mustCreate(t *testing.T, db *gorm.DB, v interface{}) {
	t.Helper()
	if err := db.Create(v).Error; err != nil {
		t.Fatalf("create %T: %v", v, err)
	}
}

func ptrID(id model.ID) *model.ID { return &id }

// seedFixture 包含测试所需的所有种子数据
type seedFixture struct {
	corr     model.ID
	userID   model.ID
	whRAW    model.Warehouse
	whFG     model.Warehouse
	whWIP    model.Warehouse
	supplier model.Supplier
	mat      model.Material
	matFG    model.Material
	prod     model.Product
	tplIQC   model.QualityTemplate
	tplFQC   model.QualityTemplate
	customer model.Customer
}

// seedWorkflowData 创建所有必要的种子数据并返回 fixture。
func seedWorkflowData(t *testing.T, db *gorm.DB) *seedFixture {
	t.Helper()
	f := &seedFixture{
		corr:   model.NewUUID(),
		userID: model.NewUUID(),
	}

	// Warehouses
	f.whRAW = model.Warehouse{ID: model.NewUUID(), Code: "RAW", Name: "原料仓", Type: "raw", IsActive: true}
	mustCreate(t, db, &f.whRAW)
	f.whFG = model.Warehouse{ID: model.NewUUID(), Code: "FG", Name: "成品仓", Type: "finished", IsActive: true}
	mustCreate(t, db, &f.whFG)
	f.whWIP = model.Warehouse{ID: model.NewUUID(), Code: "WIP", Name: "在制仓", Type: "wip", IsActive: true}
	mustCreate(t, db, &f.whWIP)

	// Supplier
	f.supplier = model.Supplier{ID: model.NewUUID(), Code: "SUP-001", Name: "供应商A", Status: "active"}
	mustCreate(t, db, &f.supplier)

	// Material (raw)
	f.mat = model.Material{ID: model.NewUUID(), Code: "MAT-001", Name: "物料A", Spec: "规格1", Unit: "pcs", Category: "金属"}
	mustCreate(t, db, &f.mat)

	// Product
	f.prod = model.Product{ID: model.NewUUID(), Code: "PROD-001", Name: "产品A", Spec: "规格P", Unit: "pcs", Category: "成品"}
	mustCreate(t, db, &f.prod)

	// Material (finished good) - code 必须为 "FG-" + product.Code
	f.matFG = model.Material{ID: model.NewUUID(), Code: "FG-PROD-001", Name: "成品物料A", Spec: "规格FG", Unit: "pcs", Category: "成品"}
	mustCreate(t, db, &f.matFG)

	// QualityTemplate (IQC, default)
	f.tplIQC = model.QualityTemplate{
		ID: model.NewUUID(), TemplateCode: "TPL-IQC-001", TemplateName: "IQC模板",
		TemplateType: "IQC", Category: "custom", IsDefault: true, IsActive: true,
		SchemaDefinition: []byte("{}"),
	}
	mustCreate(t, db, &f.tplIQC)

	// QualityTemplate (FQC, default)
	f.tplFQC = model.QualityTemplate{
		ID: model.NewUUID(), TemplateCode: "TPL-FQC-001", TemplateName: "FQC模板",
		TemplateType: "FQC", Category: "custom", IsDefault: true, IsActive: true,
		SchemaDefinition: []byte("{}"),
	}
	mustCreate(t, db, &f.tplFQC)

	// Customer
	f.customer = model.Customer{ID: model.NewUUID(), Code: "CUST-001", Name: "客户A"}
	mustCreate(t, db, &f.customer)

	return f
}

// =============================================================================
// NewService 测试
// =============================================================================

func TestNewService_Constructor(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	if svc == nil {
		t.Fatal("NewService returned nil")
	}
	if svc.db == nil {
		t.Error("db should not be nil")
	}
	if svc.wh == nil {
		t.Error("wh should not be nil")
	}
	if svc.qual == nil {
		t.Error("qual should not be nil")
	}
	if svc.trace == nil {
		t.Error("trace should not be nil")
	}
	if svc.project == nil {
		t.Error("project should not be nil")
	}
}

// =============================================================================
// OnPurchaseReceived 测试
// =============================================================================

func TestOnPurchaseReceived_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-TEST-001",
		SupplierID:      f.supplier.ID,
		CorrelationID:   f.corr,
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     1000,
		Currency:        "CNY",
	}
	mustCreate(t, db, &po)

	poItem := model.PurchaseOrderItem{
		ID:        model.NewUUID(),
		OrderID:   po.ID,
		MaterialID: f.mat.ID,
		Quantity:  100,
		UnitPrice: 10,
		Amount:    1000,
		LotNo:     "LOT-PO-001",
	}
	mustCreate(t, db, &poItem)

	err := svc.OnPurchaseReceived(ctx, po.ID, f.userID)
	if err != nil {
		t.Fatalf("OnPurchaseReceived error: %v", err)
	}

	// 验证库存已创建
	var inv model.Inventory
	if err := db.Where("material_id = ? AND warehouse_id = ? AND lot_no = ?", f.mat.ID, f.whRAW.ID, "LOT-PO-001").First(&inv).Error; err != nil {
		t.Errorf("inventory not created: %v", err)
	}
	if inv.Quantity != 100 {
		t.Errorf("inventory quantity = %v, want 100", inv.Quantity)
	}

	// 验证 IQC 已创建
	var insp model.QualityInspection
	if err := db.Where("source_type = ? AND source_id = ? AND inspection_type = ?", "purchase_order", po.ID, "IQC").First(&insp).Error; err != nil {
		t.Errorf("IQC not created: %v", err)
	}
	if insp.Result != "pending" {
		t.Errorf("IQC result = %q, want 'pending'", insp.Result)
	}
}

func TestOnPurchaseReceived_NoLotNo(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-TEST-NOLOT",
		SupplierID:      f.supplier.ID,
		CorrelationID:   f.corr,
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     500,
		Currency:        "CNY",
	}
	mustCreate(t, db, &po)

	// Item without LotNo - workflow should use "PO-{PurchaseOrderNo}" as lot
	poItem := model.PurchaseOrderItem{
		ID:         model.NewUUID(),
		OrderID:    po.ID,
		MaterialID: f.mat.ID,
		Quantity:   50,
		UnitPrice:  10,
		Amount:     500,
	}
	mustCreate(t, db, &poItem)

	err := svc.OnPurchaseReceived(ctx, po.ID, f.userID)
	if err != nil {
		t.Fatalf("OnPurchaseReceived error: %v", err)
	}

	// 验证库存使用默认批次号
	lotNo := fmt.Sprintf("PO-%s", po.PurchaseOrderNo)
	var inv model.Inventory
	if err := db.Where("material_id = ? AND lot_no = ?", f.mat.ID, lotNo).First(&inv).Error; err != nil {
		t.Errorf("inventory with default lot not created: %v", err)
	}
}

func TestOnPurchaseReceived_NotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	err := svc.OnPurchaseReceived(ctx, model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent order")
	}
}

func TestOnPurchaseReceived_NoWarehouse(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 不创建仓库
	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-NO-WH",
		SupplierID:      model.NewUUID(),
		CorrelationID:   model.NewUUID(),
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     100,
		Currency:        "CNY",
	}
	mustCreate(t, db, &po)

	err := svc.OnPurchaseReceived(ctx, po.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error when RAW warehouse not found")
	}
}

func TestOnPurchaseReceived_NoTemplate(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 只创建仓库，不创建模板
	whRAW := model.Warehouse{ID: model.NewUUID(), Code: "RAW", Name: "原料仓", Type: "raw", IsActive: true}
	mustCreate(t, db, &whRAW)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-NOTPL", Name: "物料", Unit: "pcs"}
	mustCreate(t, db, &mat)

	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-NOTPL",
		SupplierID:      model.NewUUID(),
		CorrelationID:   model.NewUUID(),
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     100,
		Currency:        "CNY",
	}
	mustCreate(t, db, &po)
	poItem := model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: po.ID, MaterialID: mat.ID,
		Quantity: 10, UnitPrice: 10, Amount: 100, LotNo: "LOT1",
	}
	mustCreate(t, db, &poItem)

	// 没有模板也应成功（只是不创建 IQC）
	err := svc.OnPurchaseReceived(ctx, po.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("OnPurchaseReceived without template error: %v", err)
	}

	// 验证没有 IQC 被创建
	var count int64
	db.Model(&model.QualityInspection{}).Where("source_id = ?", po.ID).Count(&count)
	if count != 0 {
		t.Errorf("IQC should not be created without template, got %d", count)
	}
}

func TestOnPurchaseReceived_ExistingPendingIQC(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-EXIST-IQC",
		SupplierID:      f.supplier.ID,
		CorrelationID:   f.corr,
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     100,
		Currency:        "CNY",
	}
	mustCreate(t, db, &po)
	poItem := model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: po.ID, MaterialID: f.mat.ID,
		Quantity: 10, UnitPrice: 10, Amount: 100, LotNo: "LOT-EI",
	}
	mustCreate(t, db, &poItem)

	// 预创建一个 pending IQC
	existingIQC := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-EXIST-001",
		InspectionType: "IQC", SourceType: "purchase_order", SourceID: po.ID,
		CorrelationID: ptrID(f.corr), Result: "pending", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &existingIQC)

	err := svc.OnPurchaseReceived(ctx, po.ID, f.userID)
	if err != nil {
		t.Fatalf("OnPurchaseReceived error: %v", err)
	}

	// 验证没有新的 IQC 被创建（已存在 pending）
	var count int64
	db.Model(&model.QualityInspection{}).Where("source_id = ? AND inspection_type = ?", po.ID, "IQC").Count(&count)
	if count != 1 {
		t.Errorf("IQC count = %d, want 1 (should not create duplicate)", count)
	}
}

// =============================================================================
// OnProductionStart 测试
// =============================================================================

func TestOnProductionStart_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	bom := model.BOM{ID: model.NewUUID(), ProductID: &f.prod.ID, Version: "1.0", IsActive: true, BomType: "mbom"}
	mustCreate(t, db, &bom)
	bomItem := model.BOMItem{ID: model.NewUUID(), BOMID: bom.ID, MaterialID: f.mat.ID, Quantity: 2, Unit: "pcs"}
	mustCreate(t, db, &bomItem)

	// 预创建库存以使领料成功
	inv := model.Inventory{ID: model.NewUUID(), MaterialID: f.mat.ID, WarehouseID: f.whRAW.ID, LotNo: "LOT001", Quantity: 1000}
	mustCreate(t, db, &inv)

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-TEST-001",
		ProductID: f.prod.ID, BOMID: ptrID(bom.ID),
		CorrelationID: f.corr, Status: "started", PlannedQty: 50,
	}
	mustCreate(t, db, &mo)

	err := svc.OnProductionStart(ctx, mo.ID, f.userID)
	if err != nil {
		t.Fatalf("OnProductionStart error: %v", err)
	}

	// 验证库存被扣减
	var invAfter model.Inventory
	db.Where("material_id = ? AND lot_no = ?", f.mat.ID, "LOT001").First(&invAfter)
	if invAfter.Quantity != 900 { // 1000 - 2*50 = 900
		t.Errorf("inventory after issue = %v, want 900", invAfter.Quantity)
	}
}

func TestOnProductionStart_NoBOM(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-NOBOM-001",
		ProductID: f.prod.ID, BOMID: nil,
		CorrelationID: f.corr, Status: "started", PlannedQty: 10,
	}
	mustCreate(t, db, &mo)

	// BOMID 为 nil 时应直接返回 nil
	err := svc.OnProductionStart(ctx, mo.ID, f.userID)
	if err != nil {
		t.Errorf("OnProductionStart with nil BOMID should return nil, got: %v", err)
	}
}

func TestOnProductionStart_NotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	err := svc.OnProductionStart(ctx, model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent order")
	}
}

func TestOnProductionStart_IssueFailure(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	bom := model.BOM{ID: model.NewUUID(), ProductID: &f.prod.ID, Version: "1.0", IsActive: true, BomType: "mbom"}
	mustCreate(t, db, &bom)
	bomItem := model.BOMItem{ID: model.NewUUID(), BOMID: bom.ID, MaterialID: f.mat.ID, Quantity: 5, Unit: "pcs"}
	mustCreate(t, db, &bomItem)

	// 不创建库存 - Issue 会失败但 workflow 应继续（记录日志）
	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-NOINV-001",
		ProductID: f.prod.ID, BOMID: ptrID(bom.ID),
		CorrelationID: f.corr, Status: "started", PlannedQty: 10,
	}
	mustCreate(t, db, &mo)

	// 即使领料失败，方法仍应成功返回（trace.Record 仍执行）
	err := svc.OnProductionStart(ctx, mo.ID, f.userID)
	if err != nil {
		t.Fatalf("OnProductionStart should succeed even with issue failure: %v", err)
	}
}

// =============================================================================
// OnProductionComplete 测试
// =============================================================================

func TestOnProductionComplete_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-COMP-001",
		ProductID: f.prod.ID, CorrelationID: f.corr,
		Status: "completed", PlannedQty: 100, ActualQty: 95,
	}
	mustCreate(t, db, &mo)

	err := svc.OnProductionComplete(ctx, mo.ID, f.userID)
	if err != nil {
		t.Fatalf("OnProductionComplete error: %v", err)
	}

	// 验证成品库存已创建
	var inv model.Inventory
	lotNo := fmt.Sprintf("FG-%s", mo.ProductionOrderNo)
	if err := db.Where("material_id = ? AND lot_no = ?", f.matFG.ID, lotNo).First(&inv).Error; err != nil {
		t.Errorf("finished goods inventory not created: %v", err)
	}
	if inv.Quantity != 95 { // ActualQty > 0, use ActualQty
		t.Errorf("inventory quantity = %v, want 95", inv.Quantity)
	}

	// 验证 FQC 已创建
	var insp model.QualityInspection
	if err := db.Where("source_type = ? AND source_id = ? AND inspection_type = ?", "production_order", mo.ID, "FQC").First(&insp).Error; err != nil {
		t.Errorf("FQC not created: %v", err)
	}
}

func TestOnProductionComplete_PlannedQtyOnly(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-PLANNED-001",
		ProductID: f.prod.ID, CorrelationID: f.corr,
		Status: "completed", PlannedQty: 80, ActualQty: 0,
	}
	mustCreate(t, db, &mo)

	err := svc.OnProductionComplete(ctx, mo.ID, f.userID)
	if err != nil {
		t.Fatalf("OnProductionComplete error: %v", err)
	}

	// 验证使用 PlannedQty
	var inv model.Inventory
	lotNo := fmt.Sprintf("FG-%s", mo.ProductionOrderNo)
	db.Where("material_id = ? AND lot_no = ?", f.matFG.ID, lotNo).First(&inv)
	if inv.Quantity != 80 {
		t.Errorf("inventory quantity = %v, want 80 (PlannedQty)", inv.Quantity)
	}
}

func TestOnProductionComplete_NotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	err := svc.OnProductionComplete(ctx, model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent order")
	}
}

func TestOnProductionComplete_NoFGMaterial(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 创建仓库和产品，但不创建对应的成品物料
	whFG := model.Warehouse{ID: model.NewUUID(), Code: "FG", Name: "成品仓", Type: "finished", IsActive: true}
	mustCreate(t, db, &whFG)
	prod := model.Product{ID: model.NewUUID(), Code: "PROD-NOFG", Name: "产品无FG", Unit: "pcs"}
	mustCreate(t, db, &prod)

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-NOFG-001",
		ProductID: prod.ID, CorrelationID: model.NewUUID(),
		Status: "completed", PlannedQty: 10,
	}
	mustCreate(t, db, &mo)

	err := svc.OnProductionComplete(ctx, mo.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error when FG material not found")
	}
}

func TestOnProductionComplete_NoFGWarehouse(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 创建产品和成品物料，但不创建 FG 仓库
	prod := model.Product{ID: model.NewUUID(), Code: "PROD-NOFGWH", Name: "产品", Unit: "pcs"}
	mustCreate(t, db, &prod)
	matFG := model.Material{ID: model.NewUUID(), Code: "FG-PROD-NOFGWH", Name: "成品物料", Unit: "pcs"}
	mustCreate(t, db, &matFG)

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-NOFGWH",
		ProductID: prod.ID, CorrelationID: model.NewUUID(),
		Status: "completed", PlannedQty: 10,
	}
	mustCreate(t, db, &mo)

	err := svc.OnProductionComplete(ctx, mo.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error when FG warehouse not found")
	}
}

// =============================================================================
// OnInspectionPassed 测试
// =============================================================================

func TestOnInspectionPassed_IQC(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-IQC-PASS",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed IQC error: %v", err)
	}
}

func TestOnInspectionPassed_FQC_CreatesOutbound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-FQC-001",
		ProductID: f.prod.ID, CorrelationID: f.corr,
		Status: "completed", PlannedQty: 30, ActualQty: 25,
	}
	mustCreate(t, db, &mo)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FQC-PASS",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: mo.ID, CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed FQC error: %v", err)
	}

	// 验证出库单已创建
	var ob model.OutboundOrder
	if err := db.Where("correlation_id = ?", f.corr).First(&ob).Error; err != nil {
		t.Errorf("outbound order not created: %v", err)
	}
	if ob.Quantity != 25 { // ActualQty > 0
		t.Errorf("outbound quantity = %v, want 25", ob.Quantity)
	}
	if ob.MaterialID != f.matFG.ID {
		t.Errorf("outbound material_id = %v, want %v", ob.MaterialID, f.matFG.ID)
	}
}

func TestOnInspectionPassed_FQC_PurchaseOrderSource(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// FQC with purchase_order source type (not production_order)
	po := model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PO-FQC-001",
		SupplierID: f.supplier.ID, CorrelationID: f.corr,
		Status: "approved", OrderDate: time.Now(), TotalAmount: 100, Currency: "CNY",
	}
	mustCreate(t, db, &po)
	poItem := model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: po.ID, MaterialID: f.mat.ID,
		Quantity: 10, UnitPrice: 10, Amount: 100,
	}
	mustCreate(t, db, &poItem)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FQC-PO",
		InspectionType: "FQC", SourceType: "purchase_order",
		SourceID: po.ID, CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed FQC purchase_order error: %v", err)
	}

	// 验证出库单已创建
	var ob model.OutboundOrder
	if err := db.Where("correlation_id = ?", f.corr).First(&ob).Error; err != nil {
		t.Errorf("outbound order not created: %v", err)
	}
}

func TestOnInspectionPassed_NotPass(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-NOTPASS",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "pending", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// Result 不是 "pass" 时应直接返回 nil
	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Errorf("OnInspectionPassed with non-pass result should return nil, got: %v", err)
	}
}

func TestOnInspectionPassed_NilCorrelation(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-NILCORR",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: nil,
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// CorrelationID 为 nil 时应直接返回 nil
	err := svc.OnInspectionPassed(ctx, &insp, model.NewUUID())
	if err != nil {
		t.Errorf("OnInspectionPassed with nil correlation should return nil, got: %v", err)
	}
}

func TestOnInspectionPassed_FQC_ExistingOutbound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建出库单
	existingOB := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-EXIST-001",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 10, LotNo: "LOT-EXIST", Status: "draft",
	}
	mustCreate(t, db, &existingOB)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FQC-EXIST",
		InspectionType: "FQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed error: %v", err)
	}

	// 验证没有创建新的出库单
	var count int64
	db.Model(&model.OutboundOrder{}).Where("correlation_id = ?", f.corr).Count(&count)
	if count != 1 {
		t.Errorf("outbound count = %d, want 1 (should not create duplicate)", count)
	}
}

// =============================================================================
// OnInspectionFailed 测试
// =============================================================================

func TestOnInspectionFailed_IQC(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	po := model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PO-FAIL-001",
		SupplierID: f.supplier.ID, CorrelationID: f.corr,
		Status: "approved", OrderDate: time.Now(), TotalAmount: 100, Currency: "CNY",
		Remark: "原始备注",
	}
	mustCreate(t, db, &po)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-IQC-FAIL",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: po.ID, CorrelationID: ptrID(f.corr),
		Result: "fail", DefectCount: 5, InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionFailed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionFailed IQC error: %v", err)
	}

	// 验证采购单备注被更新（冻结）
	var poAfter model.PurchaseOrder
	db.First(&poAfter, "id = ?", po.ID)
	if poAfter.Remark == "原始备注" {
		t.Error("purchase order remark should be updated (frozen)")
	}
}

func TestOnInspectionFailed_FQC(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FQC-FAIL",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "fail", DefectCount: 3, InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionFailed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionFailed FQC error: %v", err)
	}
}

func TestOnInspectionFailed_NotFail(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-NOTFAIL",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// Result 不是 "fail" 时应直接返回 nil
	err := svc.OnInspectionFailed(ctx, &insp, f.userID)
	if err != nil {
		t.Errorf("OnInspectionFailed with non-fail result should return nil, got: %v", err)
	}
}

func TestOnInspectionFailed_NilCorrelation(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FAIL-NILCORR",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: nil,
		Result: "fail", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// CorrelationID 为 nil 时应直接返回 nil
	err := svc.OnInspectionFailed(ctx, &insp, model.NewUUID())
	if err != nil {
		t.Errorf("OnInspectionFailed with nil correlation should return nil, got: %v", err)
	}
}

func TestOnInspectionFailed_IQC_NonPurchaseSource(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// IQC 失败但 source_type 不是 purchase_order（不应冻结采购单）
	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-IQC-NONPO",
		InspectionType: "IQC", SourceType: "manual",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "fail", DefectCount: 1, InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionFailed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionFailed IQC non-purchase error: %v", err)
	}
}

// =============================================================================
// OnShipmentDelivered 测试
// =============================================================================

func TestOnShipmentDelivered_WithInvoice(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-SHIP-001",
		CustomerID: f.customer.ID, CorrelationID: f.corr,
		Status: "confirmed", TotalAmount: 5000, Currency: "CNY",
	}
	mustCreate(t, db, &so)

	ship := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-INV-001",
		SalesOrderID: ptrID(so.ID), CorrelationID: f.corr,
		Carrier: "顺丰", TrackingNo: "TRK001", Status: "delivered",
	}
	mustCreate(t, db, &ship)

	inv, err := svc.OnShipmentDelivered(ctx, ship.ID, f.userID)
	if err != nil {
		t.Fatalf("OnShipmentDelivered error: %v", err)
	}
	if inv == nil {
		t.Fatal("expected invoice to be created")
	}
	if inv.TotalAmount != 5000 {
		t.Errorf("invoice total = %v, want 5000", inv.TotalAmount)
	}
	if inv.InvoiceType != "sales" {
		t.Errorf("invoice type = %q, want 'sales'", inv.InvoiceType)
	}

	// 验证安装单据已创建
	var fd model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "installation").First(&fd).Error; err != nil {
		t.Errorf("installation field document not created: %v", err)
	}
}

func TestOnShipmentDelivered_NoSalesOrder(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 无关联销售订单
	ship := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-NOSO-001",
		CorrelationID: f.corr, Carrier: "物流", TrackingNo: "TRK002",
		Status: "delivered",
	}
	mustCreate(t, db, &ship)

	inv, err := svc.OnShipmentDelivered(ctx, ship.ID, f.userID)
	if err != nil {
		t.Fatalf("OnShipmentDelivered error: %v", err)
	}
	if inv != nil {
		t.Error("expected nil invoice when no sales order and no total amount")
	}

	// 验证安装单据仍被创建
	var fd model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "installation").First(&fd).Error; err != nil {
		t.Errorf("installation field document should still be created: %v", err)
	}
}

func TestOnShipmentDelivered_ExistingInvoice(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建发票
	existingInv := model.Invoice{
		ID: model.NewUUID(), InvoiceNo: "INV-EXIST-001",
		InvoiceType: "sales", ReferenceType: "shipment",
		ReferenceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		TotalAmount: 3000, TaxRate: 0.13, AmountExclTax: 2654.87,
		TaxAmount: 345.13, Status: "draft",
		InvoiceKind: "digital_normal", InvoiceDirection: "sales",
	}
	mustCreate(t, db, &existingInv)

	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-EXIST-INV",
		CustomerID: f.customer.ID, CorrelationID: f.corr,
		Status: "confirmed", TotalAmount: 5000, Currency: "CNY",
	}
	mustCreate(t, db, &so)

	ship := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-EXIST-INV",
		SalesOrderID: ptrID(so.ID), CorrelationID: f.corr,
		Status: "delivered",
	}
	mustCreate(t, db, &ship)

	inv, err := svc.OnShipmentDelivered(ctx, ship.ID, f.userID)
	if err != nil {
		t.Fatalf("OnShipmentDelivered error: %v", err)
	}
	if inv != nil {
		t.Error("expected nil invoice when invoice already exists")
	}

	// 验证没有创建新发票
	var count int64
	db.Model(&model.Invoice{}).Where("correlation_id = ?", f.corr).Count(&count)
	if count != 1 {
		t.Errorf("invoice count = %d, want 1", count)
	}
}

func TestOnShipmentDelivered_NotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	_, err := svc.OnShipmentDelivered(ctx, model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent shipment")
	}
}

func TestOnShipmentDelivered_SalesOrderByCorrelation(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 销售订单不直接关联到 shipment，但通过 correlation_id 关联
	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-CORR-001",
		CustomerID: f.customer.ID, CorrelationID: f.corr,
		Status: "confirmed", TotalAmount: 2000, Currency: "CNY",
	}
	mustCreate(t, db, &so)

	ship := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-CORR-001",
		CorrelationID: f.corr, Status: "delivered",
	}
	mustCreate(t, db, &ship)

	inv, err := svc.OnShipmentDelivered(ctx, ship.ID, f.userID)
	if err != nil {
		t.Fatalf("OnShipmentDelivered error: %v", err)
	}
	if inv == nil {
		t.Fatal("expected invoice to be created from SO found by correlation")
	}
	if inv.TotalAmount != 2000 {
		t.Errorf("invoice total = %v, want 2000", inv.TotalAmount)
	}
}

// =============================================================================
// OnOutboundConfirmed 测试
// =============================================================================

func TestOnOutboundConfirmed_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建库存以使出库成功
	inv := model.Inventory{
		ID: model.NewUUID(), MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		LotNo: "LOT-OB-001", Quantity: 100,
	}
	mustCreate(t, db, &inv)

	ob := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-TEST-001",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 20, LotNo: "LOT-OB-001", Status: "confirmed",
	}
	mustCreate(t, db, &ob)

	ship, err := svc.OnOutboundConfirmed(ctx, &ob, f.userID)
	if err != nil {
		t.Fatalf("OnOutboundConfirmed error: %v", err)
	}
	if ship == nil {
		t.Fatal("expected shipment to be created")
	}
	if ship.Status != "created" {
		t.Errorf("shipment status = %q, want 'created'", ship.Status)
	}

	// 验证库存被扣减
	var invAfter model.Inventory
	db.Where("material_id = ? AND lot_no = ?", f.matFG.ID, "LOT-OB-001").First(&invAfter)
	if invAfter.Quantity != 80 { // 100 - 20 = 80
		t.Errorf("inventory after issue = %v, want 80", invAfter.Quantity)
	}
}

func TestOnOutboundConfirmed_ExistingShipment(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建库存
	inv := model.Inventory{
		ID: model.NewUUID(), MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		LotNo: "LOT-OB-EX", Quantity: 100,
	}
	mustCreate(t, db, &inv)

	// 预创建发货单（非 delivered/closed 状态）
	existingShip := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-EXIST-OB",
		CorrelationID: f.corr, Status: "created",
	}
	mustCreate(t, db, &existingShip)

	ob := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-EXIST-SHIP",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 10, LotNo: "LOT-OB-EX", Status: "confirmed",
	}
	mustCreate(t, db, &ob)

	ship, err := svc.OnOutboundConfirmed(ctx, &ob, f.userID)
	if err != nil {
		t.Fatalf("OnOutboundConfirmed error: %v", err)
	}
	if ship != nil {
		t.Error("expected nil shipment when existing shipment found")
	}

	// 验证没有创建新发货单
	var count int64
	db.Model(&model.Shipment{}).Where("correlation_id = ?", f.corr).Count(&count)
	if count != 1 {
		t.Errorf("shipment count = %d, want 1", count)
	}
}

func TestOnOutboundConfirmed_IssueError(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 不创建库存 - Issue 会失败
	ob := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-NOINV-001",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 10, LotNo: "LOT-NOINV", Status: "confirmed",
	}
	mustCreate(t, db, &ob)

	_, err := svc.OnOutboundConfirmed(ctx, &ob, f.userID)
	if err == nil {
		t.Error("expected error when issue fails (insufficient stock)")
	}
}

// =============================================================================
// OnDeliveryReceiptConfirmed 测试
// =============================================================================

func TestOnDeliveryReceiptConfirmed_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "DR-TEST-001", CorrelationID: f.corr,
		Status: "confirmed",
	}
	mustCreate(t, db, &doc)

	err := svc.OnDeliveryReceiptConfirmed(ctx, &doc, f.userID)
	if err != nil {
		t.Fatalf("OnDeliveryReceiptConfirmed error: %v", err)
	}

	// 验证资产单据已创建
	var asset model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "asset").First(&asset).Error; err != nil {
		t.Errorf("asset field document not created: %v", err)
	}

	// 验证库存已创建（WIP 仓库）
	var inv model.Inventory
	lotNo := fmt.Sprintf("PRJ-%s", doc.FieldDocNo)
	if err := db.Where("lot_no = ?", lotNo).First(&inv).Error; err != nil {
		t.Errorf("inventory not created in WIP: %v", err)
	}
}

func TestOnDeliveryReceiptConfirmed_WithExtraQty(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "DR-EXTRA-001", CorrelationID: f.corr,
		Status: "confirmed",
		Extra: map[string]interface{}{"received_qty": float64(15)},
	}
	_ = doc.BeforeSave(nil)
	mustCreate(t, db, &doc)

	err := svc.OnDeliveryReceiptConfirmed(ctx, &doc, f.userID)
	if err != nil {
		t.Fatalf("OnDeliveryReceiptConfirmed error: %v", err)
	}

	// 验证库存数量使用了 Extra 中的 received_qty
	var inv model.Inventory
	lotNo := fmt.Sprintf("PRJ-%s", doc.FieldDocNo)
	db.Where("lot_no = ?", lotNo).First(&inv)
	if inv.Quantity != 15 {
		t.Errorf("inventory quantity = %v, want 15 (from extra)", inv.Quantity)
	}
}

func TestOnDeliveryReceiptConfirmed_NoWIP(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 只创建 FG 仓库，不创建 WIP
	whFG := model.Warehouse{ID: model.NewUUID(), Code: "FG", Name: "成品仓", Type: "finished", IsActive: true}
	mustCreate(t, db, &whFG)
	prod := model.Product{ID: model.NewUUID(), Code: "PROD-NOWIP", Name: "产品", Unit: "pcs"}
	mustCreate(t, db, &prod)

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "DR-NOWIP-001", CorrelationID: model.NewUUID(),
		Status: "confirmed",
	}
	mustCreate(t, db, &doc)

	// 应回退到 FG 仓库
	err := svc.OnDeliveryReceiptConfirmed(ctx, &doc, model.NewUUID())
	if err != nil {
		t.Fatalf("OnDeliveryReceiptConfirmed should fallback to FG: %v", err)
	}
}

func TestOnDeliveryReceiptConfirmed_NoWarehouse(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 不创建任何仓库
	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "DR-NOWH-001", CorrelationID: model.NewUUID(),
		Status: "confirmed",
	}
	mustCreate(t, db, &doc)

	err := svc.OnDeliveryReceiptConfirmed(ctx, &doc, model.NewUUID())
	if err == nil {
		t.Error("expected error when no WIP or FG warehouse found")
	}
}

// =============================================================================
// OnInstallationComplete 测试
// =============================================================================

func TestOnInstallationComplete_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "installation",
		FieldDocNo: "INS-TEST-001", CorrelationID: f.corr,
		Status: "completed",
	}
	mustCreate(t, db, &doc)

	err := svc.OnInstallationComplete(ctx, &doc, f.userID)
	if err != nil {
		t.Fatalf("OnInstallationComplete error: %v", err)
	}

	// 验收单据应被创建
	var acc model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "acceptance").First(&acc).Error; err != nil {
		t.Errorf("acceptance field document not created: %v", err)
	}
}

// =============================================================================
// OnAcceptancePassed 测试
// =============================================================================

func TestOnAcceptancePassed_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "acceptance",
		FieldDocNo: "ACC-TEST-001", CorrelationID: f.corr,
		Status: "passed",
	}
	mustCreate(t, db, &doc)

	err := svc.OnAcceptancePassed(ctx, &doc, f.userID)
	if err != nil {
		t.Fatalf("OnAcceptancePassed error: %v", err)
	}

	// 签收单据应被创建
	var dr model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "delivery_receipt").First(&dr).Error; err != nil {
		t.Errorf("delivery_receipt field document not created: %v", err)
	}
}

// =============================================================================
// BuildTraceGraph 测试
// =============================================================================

func TestBuildTraceGraph_IntegrationWithEvents(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()
	corrID := model.NewUUID()

	// 直接在主 DB 中插入追溯事件（trace.Record 写入 trace DB，BuildTraceGraph 读取主 DB）
	now := time.Now()
	events := []model.TraceabilityEvent{
		{
			ID: model.NewUUID(), EventID: model.NewUUID(),
			EventType: "purchase_created", AggregateType: "purchase_order",
			AggregateID: "PO-001", CorrelationID: ptrID(corrID),
			EventData: []byte(`{"amount": 1000}`), OccurredAt: now.Add(-2 * time.Hour),
		},
		{
			ID: model.NewUUID(), EventID: model.NewUUID(),
			EventType: "production_started", AggregateType: "production_order",
			AggregateID: "MO-001", CorrelationID: ptrID(corrID),
			EventData: []byte(`{"qty": 100}`), OccurredAt: now.Add(-1 * time.Hour),
		},
		{
			ID: model.NewUUID(), EventID: model.NewUUID(),
			EventType: "inspection_passed", AggregateType: "quality_inspection",
			AggregateID: model.NewUUID().String(), CorrelationID: ptrID(corrID),
			EventData: []byte(`{"result": "pass"}`), OccurredAt: now,
		},
	}
	for i := range events {
		mustCreate(t, db, &events[i])
	}

	graph, err := svc.BuildTraceGraph(ctx, corrID)
	if err != nil {
		t.Fatalf("BuildTraceGraph error: %v", err)
	}
	if graph == nil {
		t.Fatal("expected non-nil graph")
	}
	if graph.CorrelationID != corrID {
		t.Errorf("graph correlation_id = %v, want %v", graph.CorrelationID, corrID)
	}

	// 3 个事件节点 + 1 个链路起点节点 = 4
	if len(graph.Nodes) != 4 {
		t.Errorf("nodes count = %d, want 4", len(graph.Nodes))
	}

	// 验证第一个节点是链路起点
	if graph.Nodes[0].Type != "correlation" {
		t.Errorf("first node type = %q, want 'correlation'", graph.Nodes[0].Type)
	}
	if graph.Nodes[0].Label != "链路起点" {
		t.Errorf("first node label = %q, want '链路起点'", graph.Nodes[0].Label)
	}

	// 验证边：起点→第一个事件 + 两个事件之间的边 = 3
	if len(graph.Edges) != 3 {
		t.Errorf("edges count = %d, want 3", len(graph.Edges))
	}

	// 验证业务单据号被附加到标签
	foundPOLabel := false
	for _, n := range graph.Nodes {
		if n.AggregateID == "PO-001" {
			foundPOLabel = true
			if n.Label != "采购下单 · PO-001" {
				t.Errorf("PO label = %q, want '采购下单 · PO-001'", n.Label)
			}
		}
	}
	if !foundPOLabel {
		t.Error("PO-001 node not found in graph")
	}
}

func TestBuildTraceGraph_NoEvents(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	ctx := context.Background()
	corrID := model.NewUUID()

	graph, err := svc.BuildTraceGraph(ctx, corrID)
	if err != nil {
		t.Fatalf("BuildTraceGraph error: %v", err)
	}
	if graph == nil {
		t.Fatal("expected non-nil graph")
	}
	if len(graph.Nodes) != 0 {
		t.Errorf("nodes count = %d, want 0", len(graph.Nodes))
	}
	if len(graph.Edges) != 0 {
		t.Errorf("edges count = %d, want 0", len(graph.Edges))
	}
}

func TestBuildTraceGraph_UnknownEventType(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()
	corrID := model.NewUUID()

	// 使用未知事件类型，标签应回退到原始事件类型
	ev := model.TraceabilityEvent{
		ID: model.NewUUID(), EventID: model.NewUUID(),
		EventType: "custom_unknown_event", AggregateType: "custom_entity",
		AggregateID: "DOC-001", CorrelationID: ptrID(corrID),
		EventData: []byte(`{}`), OccurredAt: time.Now(),
	}
	mustCreate(t, db, &ev)

	graph, err := svc.BuildTraceGraph(ctx, corrID)
	if err != nil {
		t.Fatalf("BuildTraceGraph error: %v", err)
	}
	if len(graph.Nodes) != 2 { // 1 event + 1 correlation start
		t.Fatalf("nodes count = %d, want 2", len(graph.Nodes))
	}

	// 第二个节点是事件节点（第一个是链路起点）
	eventNode := graph.Nodes[1]
	if eventNode.Label != "custom_unknown_event · DOC-001" {
		t.Errorf("label = %q, want 'custom_unknown_event · DOC-001'", eventNode.Label)
	}
}

func TestBuildTraceGraph_UUIDAggregateID(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()
	corrID := model.NewUUID()
	uuidAggID := model.NewUUID().String()

	// AggregateID 是 UUID 格式时，标签不应附加后缀
	ev := model.TraceabilityEvent{
		ID: model.NewUUID(), EventID: model.NewUUID(),
		EventType: "purchase_created", AggregateType: "purchase_order",
		AggregateID: uuidAggID, CorrelationID: ptrID(corrID),
		EventData: []byte(`{}`), OccurredAt: time.Now(),
	}
	mustCreate(t, db, &ev)

	graph, err := svc.BuildTraceGraph(ctx, corrID)
	if err != nil {
		t.Fatalf("BuildTraceGraph error: %v", err)
	}

	eventNode := graph.Nodes[1]
	// UUID 格式的 AggregateID 不应附加到标签
	if eventNode.Label != "采购下单" {
		t.Errorf("label = %q, want '采购下单' (no suffix for UUID)", eventNode.Label)
	}
}

func TestBuildTraceGraph_InvalidEventData(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()
	corrID := model.NewUUID()

	// 无效的 JSON EventData
	ev := model.TraceabilityEvent{
		ID: model.NewUUID(), EventID: model.NewUUID(),
		EventType: "purchase_created", AggregateType: "purchase_order",
		AggregateID: "PO-BAD", CorrelationID: ptrID(corrID),
		EventData: []byte(`invalid json`), OccurredAt: time.Now(),
	}
	mustCreate(t, db, &ev)

	graph, err := svc.BuildTraceGraph(ctx, corrID)
	if err != nil {
		t.Fatalf("BuildTraceGraph should not fail on invalid JSON: %v", err)
	}
	if len(graph.Nodes) != 2 {
		t.Errorf("nodes count = %d, want 2", len(graph.Nodes))
	}
	// Data 应为 nil（反序列化失败）
	if graph.Nodes[1].Data != nil {
		t.Error("expected nil Data for invalid JSON")
	}
}

// =============================================================================
// resolveInspectionMaterial 测试（间接通过 OnInspectionPassed FQC 测试）
// =============================================================================

func TestResolveInspectionMaterial_ProductionOrder(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-RIM-001",
		ProductID: f.prod.ID, CorrelationID: f.corr,
		Status: "completed", PlannedQty: 10,
	}
	mustCreate(t, db, &mo)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-RIM-PO",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: mo.ID, CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// 通过 OnInspectionPassed 触发 resolveInspectionMaterial
	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed error: %v", err)
	}

	// 验证出库单使用了正确的成品物料
	var ob model.OutboundOrder
	db.Where("correlation_id = ?", f.corr).First(&ob)
	if ob.MaterialID != f.matFG.ID {
		t.Errorf("outbound material = %v, want %v (FG material)", ob.MaterialID, f.matFG.ID)
	}
}

func TestResolveInspectionMaterial_PurchaseOrder(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	po := model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PO-RIM-001",
		SupplierID: f.supplier.ID, CorrelationID: f.corr,
		Status: "approved", OrderDate: time.Now(), TotalAmount: 100, Currency: "CNY",
	}
	mustCreate(t, db, &po)
	poItem := model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: po.ID, MaterialID: f.mat.ID,
		Quantity: 10, UnitPrice: 10, Amount: 100,
	}
	mustCreate(t, db, &poItem)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-RIM-PO2",
		InspectionType: "FQC", SourceType: "purchase_order",
		SourceID: po.ID, CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	// 通过 OnInspectionPassed 触发 resolveInspectionMaterial
	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed error: %v", err)
	}

	// 验证出库单使用了采购物料
	var ob model.OutboundOrder
	db.Where("correlation_id = ?", f.corr).First(&ob)
	if ob.MaterialID != f.mat.ID {
		t.Errorf("outbound material = %v, want %v (purchase material)", ob.MaterialID, f.mat.ID)
	}
}

func TestResolveInspectionMaterial_Fallback(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// SourceType 不是 production_order 或 purchase_order，应回退到第一个物料
	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-RIM-FALL",
		InspectionType: "FQC", SourceType: "manual",
		SourceID: model.NewUUID(), CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed error: %v", err)
	}

	// 验证出库单已创建（使用回退物料）
	var ob model.OutboundOrder
	if err := db.Where("correlation_id = ?", f.corr).First(&ob).Error; err != nil {
		t.Errorf("outbound not created with fallback material: %v", err)
	}
}

// =============================================================================
// resolveFinishedMaterialID 测试
// =============================================================================

func TestResolveFinishedMaterialID_Success(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	matID, err := svc.resolveFinishedMaterialID(ctx, f.prod.ID)
	if err != nil {
		t.Fatalf("resolveFinishedMaterialID error: %v", err)
	}
	if matID != f.matFG.ID {
		t.Errorf("material ID = %v, want %v", matID, f.matFG.ID)
	}
}

func TestResolveFinishedMaterialID_ProductNotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	_, err := svc.resolveFinishedMaterialID(ctx, model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent product")
	}
}

func TestResolveFinishedMaterialID_NoFGMaterial(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 创建产品但不创建对应的成品物料
	prod := model.Product{ID: model.NewUUID(), Code: "PROD-NOFG-001", Name: "产品", Unit: "pcs"}
	mustCreate(t, db, &prod)

	_, err := svc.resolveFinishedMaterialID(ctx, prod.ID)
	if err == nil {
		t.Error("expected error when FG material not found")
	}
}

// =============================================================================
// findWarehouseByCode 测试
// =============================================================================

func TestFindWarehouseByCode_Found(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	wh, err := svc.findWarehouseByCode(ctx, "RAW")
	if err != nil {
		t.Fatalf("findWarehouseByCode error: %v", err)
	}
	if wh.ID != f.whRAW.ID {
		t.Errorf("warehouse ID = %v, want %v", wh.ID, f.whRAW.ID)
	}
}

func TestFindWarehouseByCode_NotFound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	seedWorkflowData(t, db)
	ctx := context.Background()

	_, err := svc.findWarehouseByCode(ctx, "NONEXIST")
	if err == nil {
		t.Error("expected error for non-existent warehouse code")
	}
}

// =============================================================================
// ensureFieldDocument 测试
// =============================================================================

func TestEnsureFieldDocument_New(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	svc.ensureFieldDocument(ctx, "asset", f.corr, nil, nil, "active", map[string]interface{}{
		"asset_name": "测试资产",
	}, f.userID)

	var fd model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "asset").First(&fd).Error; err != nil {
		t.Errorf("field document not created: %v", err)
	}
	if fd.Status != "active" {
		t.Errorf("status = %q, want 'active'", fd.Status)
	}
}

func TestEnsureFieldDocument_Existing(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建一个非取消状态的现场单据
	existing := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "asset",
		FieldDocNo: "AST-EXIST-001", CorrelationID: f.corr,
		Status: "active",
	}
	mustCreate(t, db, &existing)

	svc.ensureFieldDocument(ctx, "asset", f.corr, nil, nil, "active", nil, f.userID)

	// 验证没有创建新的单据
	var count int64
	db.Model(&model.FieldDocument{}).Where("correlation_id = ? AND module_type = ?", f.corr, "asset").Count(&count)
	if count != 1 {
		t.Errorf("document count = %d, want 1 (should not create duplicate)", count)
	}
}

func TestEnsureFieldDocument_NilExtra(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// nil extra 应正常工作
	svc.ensureFieldDocument(ctx, "installation", f.corr, nil, nil, "planned", nil, f.userID)

	var fd model.FieldDocument
	if err := db.Where("correlation_id = ? AND module_type = ?", f.corr, "installation").First(&fd).Error; err != nil {
		t.Errorf("field document not created with nil extra: %v", err)
	}
}

// =============================================================================
// advanceBatch 测试
// =============================================================================

func TestAdvanceBatch_NilProject(t *testing.T) {
	svc, _ := newTestWorkflowServiceNoProject(t)
	ctx := context.Background()

	// project 为 nil 时应安全返回（不 panic）
	batchID := model.NewUUID()
	svc.advanceBatch(ctx, &batchID, "production", model.NewUUID())
	// 无 panic 即通过
}

func TestAdvanceBatch_NilBatchID(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	ctx := context.Background()

	// batchID 为 nil 时应安全返回
	svc.advanceBatch(ctx, nil, "production", model.NewUUID())
	// 无 panic 即通过
}

func TestAdvanceBatch_EmptyBatchID(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	ctx := context.Background()

	// batchID 为空字符串时应安全返回
	emptyID := model.ID("")
	svc.advanceBatch(ctx, &emptyID, "production", model.NewUUID())
	// 无 panic 即通过
}

func TestAdvanceBatch_EmptyStage(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	ctx := context.Background()

	// stage 为空时应安全返回
	batchID := model.NewUUID()
	svc.advanceBatch(ctx, &batchID, "", model.NewUUID())
	// 无 panic 即通过
}

func TestAdvanceBatch_BatchNotFound(t *testing.T) {
	svc, _ := newTestWorkflowService(t)
	ctx := context.Background()

	// 批次不存在时应安全返回（AdvanceBatchStage 返回错误但被忽略）
	batchID := model.NewUUID()
	svc.advanceBatch(ctx, &batchID, "production", model.NewUUID())
	// 无 panic 即通过
}

// =============================================================================
// advanceBatch 通过 On* 方法的集成测试
// =============================================================================

func TestAdvanceBatch_WithActiveBatch(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 创建项目和活跃批次
	proj := model.Project{
		ID: model.NewUUID(), Code: "PRJ-ADV-001", Name: "项目A",
		FlowLineID: "standard", Status: "executing",
		CurrentStage: "procurement", RootCorrelationID: f.corr,
	}
	mustCreate(t, db, &proj)

	batch := model.GoodsBatch{
		ID: model.NewUUID(), LotNo: "LOT-ADV-001",
		ProjectID: proj.ID, Quantity: 100, Unit: "pcs",
		FlowLineID: "standard", Lifecycle: "active",
		CurrentStage: "procurement", CorrelationID: f.corr,
	}
	mustCreate(t, db, &batch)

	po := model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PO-ADV-001",
		SupplierID: f.supplier.ID, CorrelationID: f.corr,
		ProjectID: ptrID(proj.ID), BatchID: ptrID(batch.ID),
		Status: "approved", OrderDate: time.Now(), TotalAmount: 100, Currency: "CNY",
	}
	mustCreate(t, db, &po)
	poItem := model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: po.ID, MaterialID: f.mat.ID,
		Quantity: 10, UnitPrice: 10, Amount: 100, LotNo: "LOT-ADV",
	}
	mustCreate(t, db, &poItem)

	err := svc.OnPurchaseReceived(ctx, po.ID, f.userID)
	if err != nil {
		t.Fatalf("OnPurchaseReceived error: %v", err)
	}

	// 验证批次阶段被推进
	var batchAfter model.GoodsBatch
	db.First(&batchAfter, "id = ?", batch.ID)
	if batchAfter.CurrentStage != "quality_incoming" {
		t.Errorf("batch stage = %q, want 'quality_incoming'", batchAfter.CurrentStage)
	}
}

// =============================================================================
// OnShipmentDelivered with project/batch 测试
// =============================================================================

func TestOnShipmentDelivered_WithProjectBatch(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	proj := model.Project{
		ID: model.NewUUID(), Code: "PRJ-SHIP-001", Name: "项目",
		FlowLineID: "standard", Status: "executing",
		CurrentStage: "shipping", RootCorrelationID: f.corr,
	}
	mustCreate(t, db, &proj)
	batch := model.GoodsBatch{
		ID: model.NewUUID(), LotNo: "LOT-SHIP-001",
		ProjectID: proj.ID, Quantity: 50, Unit: "pcs",
		FlowLineID: "standard", Lifecycle: "active",
		CurrentStage: "shipping", CorrelationID: f.corr,
	}
	mustCreate(t, db, &batch)

	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-PB-001",
		CustomerID: f.customer.ID, CorrelationID: f.corr,
		ProjectID: ptrID(proj.ID), BatchID: ptrID(batch.ID),
		Status: "confirmed", TotalAmount: 3000, Currency: "CNY",
	}
	mustCreate(t, db, &so)

	ship := model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-PB-001",
		CorrelationID: f.corr, ProjectID: ptrID(proj.ID), BatchID: ptrID(batch.ID),
		Status: "delivered",
	}
	mustCreate(t, db, &ship)

	inv, err := svc.OnShipmentDelivered(ctx, ship.ID, f.userID)
	if err != nil {
		t.Fatalf("OnShipmentDelivered error: %v", err)
	}
	if inv == nil {
		t.Fatal("expected invoice to be created")
	}
	if inv.ProjectID == nil || *inv.ProjectID != proj.ID {
		t.Errorf("invoice project_id not set correctly")
	}
}

// =============================================================================
// OnOutboundConfirmed with SalesOrder 测试
// =============================================================================

func TestOnOutboundConfirmed_WithSalesOrder(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 创建库存
	inv := model.Inventory{
		ID: model.NewUUID(), MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		LotNo: "LOT-OB-SO", Quantity: 100,
	}
	mustCreate(t, db, &inv)

	// 创建销售订单（通过 correlation_id 关联）
	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-OB-001",
		CustomerID: f.customer.ID, CorrelationID: f.corr,
		Status: "confirmed", TotalAmount: 2000, Currency: "CNY",
	}
	mustCreate(t, db, &so)

	ob := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-SO-001",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 10, LotNo: "LOT-OB-SO", Status: "confirmed",
	}
	mustCreate(t, db, &ob)

	ship, err := svc.OnOutboundConfirmed(ctx, &ob, f.userID)
	if err != nil {
		t.Fatalf("OnOutboundConfirmed error: %v", err)
	}
	if ship == nil {
		t.Fatal("expected shipment to be created")
	}
	if ship.SalesOrderID == nil || *ship.SalesOrderID != so.ID {
		t.Errorf("shipment sales_order_id not set correctly")
	}
}

// =============================================================================
// OnDeliveryReceiptConfirmed with no product/material 测试
// =============================================================================

func TestOnDeliveryReceiptConfirmed_NoProductNoMaterial(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	ctx := context.Background()

	// 只创建仓库，不创建产品和物料
	whWIP := model.Warehouse{ID: model.NewUUID(), Code: "WIP", Name: "在制仓", Type: "wip", IsActive: true}
	mustCreate(t, db, &whWIP)

	doc := model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "DR-EMPTY-001", CorrelationID: model.NewUUID(),
		Status: "confirmed",
	}
	mustCreate(t, db, &doc)

	// 没有产品或物料时，matID 为空，不应创建库存但应创建资产单据
	err := svc.OnDeliveryReceiptConfirmed(ctx, &doc, model.NewUUID())
	if err != nil {
		t.Fatalf("OnDeliveryReceiptConfirmed error: %v", err)
	}

	// 验证资产单据仍被创建
	var fd model.FieldDocument
	if err := db.Where("module_type = ?", "asset").First(&fd).Error; err != nil {
		t.Errorf("asset field document should still be created: %v", err)
	}
}

// =============================================================================
// OnInspectionPassed FQC with cancelled outbound 测试
// =============================================================================

func TestOnInspectionPassed_FQC_OnlyCancelledOutbound(t *testing.T) {
	svc, db := newTestWorkflowService(t)
	f := seedWorkflowData(t, db)
	ctx := context.Background()

	// 预创建已取消的出库单（应被忽略，新出库单仍应创建）
	cancelledOB := model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-CANCEL-001",
		CorrelationID: f.corr, MaterialID: f.matFG.ID, WarehouseID: f.whFG.ID,
		Quantity: 5, LotNo: "LOT-CANCEL", Status: "cancelled",
	}
	mustCreate(t, db, &cancelledOB)

	mo := model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-FQC-CANC",
		ProductID: f.prod.ID, CorrelationID: f.corr,
		Status: "completed", PlannedQty: 20,
	}
	mustCreate(t, db, &mo)

	insp := model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-FQC-CANC",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: mo.ID, CorrelationID: ptrID(f.corr),
		Result: "pass", InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	err := svc.OnInspectionPassed(ctx, &insp, f.userID)
	if err != nil {
		t.Fatalf("OnInspectionPassed error: %v", err)
	}

	// 验证新出库单已创建（cancelled 的不算）
	var count int64
	db.Model(&model.OutboundOrder{}).Where("correlation_id = ? AND status != ?", f.corr, "cancelled").Count(&count)
	if count != 1 {
		t.Errorf("non-cancelled outbound count = %d, want 1", count)
	}
}
