package warehouse

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// ensureMigrated runs an idempotent AutoMigrate for all models the warehouse
// service touches. testutil.NewTestDB already migrates these, but this is a
// safety net so the warehouse tests remain green even if the shared testutil
// migration list changes underneath us.
func ensureMigrated(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.AutoMigrate(
		&model.Material{},
		&model.Supplier{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.TraceabilityEvent{},
		&model.Warehouse{},
		&model.Inventory{},
		&model.InventoryTransaction{},
		&model.ProductionOrder{},
		&model.Project{},
		&model.TransferOrder{},
	); err != nil {
		t.Fatalf("ensureMigrate: %v", err)
	}
}

// newTestService returns a warehouse Service with no cache (covers the nil-cache
// code path). The trace service is backed by a SEPARATE in-memory db so that
// trace.Record's write (which runs inside move()'s transaction but on s.db,
// not the txn's dbtx) does not conflict with sqlite's single-writer-per-db
// locking model. The trace db is returned so tests can assert on events.
func newTestService(t *testing.T) (*Service, *gorm.DB, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	ensureMigrated(t, db)
	traceDB := testutil.NewTestDB(t)
	ensureMigrated(t, traceDB)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil), db, traceDB
}

// newTestServiceWithCache returns a warehouse Service backed by an in-memory
// (no Redis) cache so the cache hit/miss and invalidation branches are exercised.
func newTestServiceWithCache(t *testing.T) (*Service, *gorm.DB, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	ensureMigrated(t, db)
	traceDB := testutil.NewTestDB(t)
	ensureMigrated(t, traceDB)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "") // redis disabled → in-memory fallback
	return NewService(db, traceSvc, c), db, traceDB
}

func seedWarehouse(t *testing.T, db *gorm.DB, code, name string) model.Warehouse {
	t.Helper()
	wh := model.Warehouse{ID: model.NewUUID(), Code: code, Name: name, Type: "raw", IsActive: true}
	if err := db.Create(&wh).Error; err != nil {
		t.Fatalf("seed warehouse: %v", err)
	}
	return wh
}

func seedMaterial(t *testing.T, db *gorm.DB, code, name string) model.Material {
	t.Helper()
	m := model.Material{ID: model.NewUUID(), Code: code, Name: name, Unit: "pcs"}
	if err := db.Create(&m).Error; err != nil {
		t.Fatalf("seed material: %v", err)
	}
	return m
}

func seedUser(t *testing.T, db *gorm.DB) model.User {
	t.Helper()
	return testutil.SeedUserWithRoles(t, db, "whuser", "password123", nil)
}

func seedProject(t *testing.T, db *gorm.DB, code, name string) model.Project {
	t.Helper()
	p := model.Project{
		ID:                model.NewUUID(),
		Code:              code,
		Name:              name,
		RootCorrelationID: model.NewUUID(),
		Status:            "planning",
		FlowLineID:        "standard",
	}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("seed project: %v", err)
	}
	return p
}

// --- NewService & error constants ---
// (covered by service_test.go: TestNewService, TestErrorConstants, TestErrorTypes_AreDistinct)

// --- Warehouse CRUD ---

func TestCreateWarehouse_GeneratesID(t *testing.T) {
	svc, _, _ := newTestService(t)
	wh := &model.Warehouse{Code: "WH01", Name: "主仓库", Type: "raw"}
	if err := svc.CreateWarehouse(context.Background(), wh); err != nil {
		t.Fatalf("CreateWarehouse: %v", err)
	}
	if wh.ID.IsEmpty() {
		t.Error("ID should be auto-generated")
	}
	if wh.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set by DB")
	}
}

func TestCreateWarehouse_KeepsExistingID(t *testing.T) {
	svc, _, _ := newTestService(t)
	id := model.NewUUID()
	wh := &model.Warehouse{ID: id, Code: "WH02", Name: "东仓"}
	if err := svc.CreateWarehouse(context.Background(), wh); err != nil {
		t.Fatalf("CreateWarehouse: %v", err)
	}
	if wh.ID != id {
		t.Errorf("ID = %v, want %v (should be preserved)", wh.ID, id)
	}
}

func TestCreateWarehouse_DuplicateCode(t *testing.T) {
	svc, _, _ := newTestService(t)
	wh := &model.Warehouse{Code: "DUP", Name: "一"}
	if err := svc.CreateWarehouse(context.Background(), wh); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if err := svc.CreateWarehouse(context.Background(), &model.Warehouse{Code: "DUP", Name: "二"}); err == nil {
		t.Error("expected error for duplicate code (unique index)")
	}
}

func TestGetWarehouse_Success(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "G1", "get仓库")

	got, err := svc.GetWarehouse(context.Background(), wh.ID)
	if err != nil {
		t.Fatalf("GetWarehouse: %v", err)
	}
	if got.ID != wh.ID || got.Code != "G1" {
		t.Errorf("got = %+v, want code G1", got)
	}
}

func TestGetWarehouse_NotFound(t *testing.T) {
	svc, _, _ := newTestService(t)
	_, err := svc.GetWarehouse(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListWarehouses_OnlyActive_OrderedByCode(t *testing.T) {
	svc, db, _ := newTestService(t)
	seedWarehouse(t, db, "C", "三")
	seedWarehouse(t, db, "A", "一")
	seedWarehouse(t, db, "B", "二")
	// inactive should be excluded
	inactive := seedWarehouse(t, db, "Z", "停用")
	db.Model(&model.Warehouse{}).Where("id = ?", inactive.ID).Update("is_active", false)

	whs, err := svc.ListWarehouses(context.Background())
	if err != nil {
		t.Fatalf("ListWarehouses: %v", err)
	}
	if len(whs) != 3 {
		t.Fatalf("count = %d, want 3 (inactive excluded)", len(whs))
	}
	if whs[0].Code != "A" || whs[1].Code != "B" || whs[2].Code != "C" {
		t.Errorf("order = %v %v %v, want A B C", whs[0].Code, whs[1].Code, whs[2].Code)
	}
}

func TestListWarehouses_Empty(t *testing.T) {
	svc, _, _ := newTestService(t)
	whs, err := svc.ListWarehouses(context.Background())
	if err != nil {
		t.Fatalf("ListWarehouses: %v", err)
	}
	if len(whs) != 0 {
		t.Errorf("count = %d, want 0", len(whs))
	}
}

func TestListWarehouses_WithCache(t *testing.T) {
	svc, db, _ := newTestServiceWithCache(t)
	seedWarehouse(t, db, "CH1", "缓存一")
	seedWarehouse(t, db, "CH2", "缓存二")

	// first call populates cache
	whs, err := svc.ListWarehouses(context.Background())
	if err != nil {
		t.Fatalf("ListWarehouses (cache miss): %v", err)
	}
	if len(whs) != 2 {
		t.Fatalf("count = %d, want 2", len(whs))
	}
	// second call should hit cache (same result)
	whs2, err := svc.ListWarehouses(context.Background())
	if err != nil {
		t.Fatalf("ListWarehouses (cache hit): %v", err)
	}
	if len(whs2) != 2 {
		t.Errorf("cached count = %d, want 2", len(whs2))
	}
}

func TestUpdateWarehouse_Success(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "U1", "原名")

	got, err := svc.UpdateWarehouse(context.Background(), wh.ID, map[string]any{"name": "新名", "type": "finished"})
	if err != nil {
		t.Fatalf("UpdateWarehouse: %v", err)
	}
	if got.Name != "新名" {
		t.Errorf("Name = %q, want 新名", got.Name)
	}
	if got.Type != "finished" {
		t.Errorf("Type = %q, want finished", got.Type)
	}
}

func TestUpdateWarehouse_EmptyUpdates_DelegatesToGet(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "UE", "空更新")

	got, err := svc.UpdateWarehouse(context.Background(), wh.ID, map[string]any{})
	if err != nil {
		t.Fatalf("UpdateWarehouse empty: %v", err)
	}
	if got.ID != wh.ID {
		t.Errorf("ID = %v, want %v", got.ID, wh.ID)
	}
}

func TestUpdateWarehouse_NotFound(t *testing.T) {
	svc, _, _ := newTestService(t)
	_, err := svc.UpdateWarehouse(context.Background(), model.NewUUID(), map[string]any{"name": "x"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteWarehouse_SoftDelete(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "D1", "待删")

	if err := svc.DeleteWarehouse(context.Background(), wh.ID); err != nil {
		t.Fatalf("DeleteWarehouse: %v", err)
	}
	// record still exists but is_active = false
	var got model.Warehouse
	if err := db.Where("id = ?", wh.ID).First(&got).Error; err != nil {
		t.Fatalf("record should still exist (soft delete): %v", err)
	}
	if got.IsActive {
		t.Error("IsActive should be false after delete")
	}
	// excluded from ListWarehouses
	whs, _ := svc.ListWarehouses(context.Background())
	for _, w := range whs {
		if w.ID == wh.ID {
			t.Error("deleted warehouse should not appear in ListWarehouses")
		}
	}
}

func TestDeleteWarehouse_NotFound(t *testing.T) {
	svc, _, _ := newTestService(t)
	err := svc.DeleteWarehouse(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// --- Receipt (inbound) ---

func TestReceipt_Success_CreatesInventoryAndTransaction(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "R1", "入库仓")
	mat := seedMaterial(t, db, "M1", "螺丝")
	user := seedUser(t, db)

	txn, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		LotNo:       "LOT-A",
		Quantity:    100,
		SourceType:  "manual",
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	if txn.ID.IsEmpty() {
		t.Error("txn ID should be set")
	}
	if txn.TransactionType != "receipt" {
		t.Errorf("TransactionType = %q, want receipt", txn.TransactionType)
	}
	if txn.Quantity != 100 {
		t.Errorf("Quantity = %v, want 100", txn.Quantity)
	}
	if txn.BeforeQty != 0 {
		t.Errorf("BeforeQty = %v, want 0", txn.BeforeQty)
	}
	if txn.AfterQty != 100 {
		t.Errorf("AfterQty = %v, want 100", txn.AfterQty)
	}
	if !strings.HasPrefix(txn.TransactionNo, "IN") {
		t.Errorf("TransactionNo = %q, want IN prefix", txn.TransactionNo)
	}
	if txn.LotNo != "LOT-A" {
		t.Errorf("LotNo = %q, want LOT-A", txn.LotNo)
	}

	// inventory row created
	var inv model.Inventory
	if err := db.Where("material_id = ? AND warehouse_id = ? AND lot_no = ?", mat.ID, wh.ID, "LOT-A").First(&inv).Error; err != nil {
		t.Fatalf("inventory not created: %v", err)
	}
	if inv.Quantity != 100 {
		t.Errorf("inventory Quantity = %v, want 100", inv.Quantity)
	}

	// traceability event recorded (in the trace service's own db)
	var ev model.TraceabilityEvent
	if err := traceDB.Where("aggregate_type = ? AND aggregate_id = ?", "inventory", inv.ID).First(&ev).Error; err != nil {
		t.Fatalf("traceability event not recorded: %v", err)
	}
	if ev.EventType != "INVENTORY_receipt" {
		t.Errorf("EventType = %q, want INVENTORY_receipt", ev.EventType)
	}
}

func TestReceipt_DefaultLotNo(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "R2", "默认批次")
	mat := seedMaterial(t, db, "M2", "螺母")
	user := seedUser(t, db)

	txn, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    10,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	if txn.LotNo != "DEFAULT" {
		t.Errorf("LotNo = %q, want DEFAULT", txn.LotNo)
	}
}

func TestReceipt_IncrementsExistingInventory(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "R3", "累加仓")
	mat := seedMaterial(t, db, "M3", "垫片")
	user := seedUser(t, db)

	in := StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		LotNo:       "L",
		Quantity:    50,
		UserID:      user.ID,
	}
	if _, err := svc.Receipt(context.Background(), in); err != nil {
		t.Fatalf("first Receipt: %v", err)
	}
	in.Quantity = 30
	txn, err := svc.Receipt(context.Background(), in)
	if err != nil {
		t.Fatalf("second Receipt: %v", err)
	}
	if txn.BeforeQty != 50 {
		t.Errorf("BeforeQty = %v, want 50", txn.BeforeQty)
	}
	if txn.AfterQty != 80 {
		t.Errorf("AfterQty = %v, want 80", txn.AfterQty)
	}

	var inv model.Inventory
	db.Where("material_id = ? AND lot_no = ?", mat.ID, "L").First(&inv)
	if inv.Quantity != 80 {
		t.Errorf("inventory Quantity = %v, want 80", inv.Quantity)
	}
}

func TestReceipt_ZeroQuantity(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "R4", "零数量")
	mat := seedMaterial(t, db, "M4", "X")
	user := seedUser(t, db)

	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    0,
		UserID:      user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v, want contains '大于 0'", err)
	}
}

func TestReceipt_NegativeQuantity(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "R5", "负数量")
	mat := seedMaterial(t, db, "M5", "Y")
	user := seedUser(t, db)

	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    -5,
		UserID:      user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v, want contains '大于 0'", err)
	}
}

// --- Issue (outbound) ---

func TestIssue_Success(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "I1", "出库仓")
	mat := seedMaterial(t, db, "M6", "成品")
	user := seedUser(t, db)

	in := StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		LotNo:       "L",
		Quantity:    100,
		UserID:      user.ID,
	}
	if _, err := svc.Receipt(context.Background(), in); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	in.Quantity = 40
	txn, err := svc.Issue(context.Background(), in)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if txn.TransactionType != "issue" {
		t.Errorf("TransactionType = %q, want issue", txn.TransactionType)
	}
	if txn.BeforeQty != 100 {
		t.Errorf("BeforeQty = %v, want 100", txn.BeforeQty)
	}
	if txn.AfterQty != 60 {
		t.Errorf("AfterQty = %v, want 60", txn.AfterQty)
	}
	if !strings.HasPrefix(txn.TransactionNo, "OUT") {
		t.Errorf("TransactionNo = %q, want OUT prefix", txn.TransactionNo)
	}

	var inv model.Inventory
	db.Where("material_id = ? AND lot_no = ?", mat.ID, "L").First(&inv)
	if inv.Quantity != 60 {
		t.Errorf("inventory Quantity = %v, want 60", inv.Quantity)
	}
}

func TestIssue_ZeroQuantity(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "I2", "零出")
	mat := seedMaterial(t, db, "M7", "Z")
	user := seedUser(t, db)

	_, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    0,
		UserID:      user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v, want contains '大于 0'", err)
	}
}

func TestIssue_NoInventory_ReturnsInsufficientStock(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "I3", "空仓")
	mat := seedMaterial(t, db, "M8", "新料")
	user := seedUser(t, db)

	_, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		LotNo:       "NEW",
		Quantity:    10,
		UserID:      user.ID,
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("error = %v, want ErrInsufficientStock", err)
	}
	// no transaction should have been created
	var count int64
	db.Model(&model.InventoryTransaction{}).Where("material_id = ?", mat.ID).Count(&count)
	if count != 0 {
		t.Errorf("transaction count = %d, want 0 (rollback on insufficient stock)", count)
	}
}

func TestIssue_InsufficientStock(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "I4", "不足仓")
	mat := seedMaterial(t, db, "M9", "料")
	user := seedUser(t, db)

	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 30, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	_, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 50, UserID: user.ID,
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("error = %v, want ErrInsufficientStock", err)
	}
	// inventory unchanged after failed issue
	var inv model.Inventory
	db.Where("material_id = ? AND lot_no = ?", mat.ID, "L").First(&inv)
	if inv.Quantity != 30 {
		t.Errorf("inventory Quantity = %v, want 30 (unchanged)", inv.Quantity)
	}
}

func TestIssue_ExactQuantity_Succeeds(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "I5", "刚好")
	mat := seedMaterial(t, db, "M10", "料")
	user := seedUser(t, db)

	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 25, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	txn, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 25, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("Issue exact: %v", err)
	}
	if txn.AfterQty != 0 {
		t.Errorf("AfterQty = %v, want 0", txn.AfterQty)
	}
}

// --- Correlation resolution paths ---

func TestReceipt_WithExplicitCorrelationID(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "C1", "关联")
	mat := seedMaterial(t, db, "M11", "料")
	user := seedUser(t, db)
	corr := model.NewUUID()

	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      5,
		CorrelationID: &corr,
		UserID:        user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	var ev model.TraceabilityEvent
	if err := traceDB.Where("aggregate_type = ?", "inventory").First(&ev).Error; err != nil {
		t.Fatalf("event not found: %v", err)
	}
	if ev.CorrelationID == nil || *ev.CorrelationID != corr {
		t.Errorf("CorrelationID = %v, want %v", ev.CorrelationID, corr)
	}
}

func TestReceipt_WithProjectID_ResolvesCorrelation(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "C2", "项目")
	mat := seedMaterial(t, db, "M12", "料")
	user := seedUser(t, db)
	proj := seedProject(t, db, "P1", "项目一")

	pid := proj.ID
	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    5,
		ProjectID:   &pid,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	var ev model.TraceabilityEvent
	traceDB.Where("aggregate_type = ?", "inventory").First(&ev)
	if ev.CorrelationID == nil || *ev.CorrelationID != proj.RootCorrelationID {
		t.Errorf("CorrelationID = %v, want %v (project root)", ev.CorrelationID, proj.RootCorrelationID)
	}
}

func TestReceipt_WithPurchaseOrderSource_ResolvesCorrelation(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "C3", "采购源")
	mat := seedMaterial(t, db, "M13", "料")
	user := seedUser(t, db)
	sup := seedSupplier(t, db, "S1")

	poCorr := model.NewUUID()
	poID := model.NewUUID()
	if err := db.Exec(
		"INSERT INTO purchase_orders (id, purchase_order_no, supplier_id, correlation_id, status, order_date, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		poID, "PO001", sup.ID, poCorr, "draft", timeNow(), timeNow(), timeNow(),
	).Error; err != nil {
		t.Fatalf("seed purchase order: %v", err)
	}

	sid := poID
	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    5,
		SourceType:  "purchase_order",
		SourceID:    &sid,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	var ev model.TraceabilityEvent
	traceDB.Where("aggregate_type = ?", "inventory").First(&ev)
	if ev.CorrelationID == nil || *ev.CorrelationID != poCorr {
		t.Errorf("CorrelationID = %v, want %v (from purchase order)", ev.CorrelationID, poCorr)
	}
}

func TestReceipt_WithProductionOrderSource_ResolvesCorrelation(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "C4", "生产源")
	mat := seedMaterial(t, db, "M14", "料")
	user := seedUser(t, db)

	prodCorr := model.NewUUID()
	prodID := model.NewUUID()
	if err := db.Exec(
		"INSERT INTO production_orders (id, production_order_no, product_id, correlation_id, status, planned_qty, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		prodID, "PROD001", mat.ID, prodCorr, "planned", 1, timeNow(), timeNow(),
	).Error; err != nil {
		t.Fatalf("seed production order: %v", err)
	}

	sid := prodID
	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    5,
		SourceType:  "production_order",
		SourceID:    &sid,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	var ev model.TraceabilityEvent
	traceDB.Where("aggregate_type = ?", "inventory").First(&ev)
	if ev.CorrelationID == nil || *ev.CorrelationID != prodCorr {
		t.Errorf("CorrelationID = %v, want %v (from production order)", ev.CorrelationID, prodCorr)
	}
}

func TestReceipt_UnknownSourceType_GeneratesCorrelation(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "C5", "未知源")
	mat := seedMaterial(t, db, "M15", "料")
	user := seedUser(t, db)

	sid := model.NewUUID()
	_, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		Quantity:    5,
		SourceType:  "unknown_type",
		SourceID:    &sid,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	var ev model.TraceabilityEvent
	if err := traceDB.Where("aggregate_type = ?", "inventory").First(&ev).Error; err != nil {
		t.Fatalf("event not recorded: %v", err)
	}
	if ev.CorrelationID == nil || ev.CorrelationID.IsEmpty() {
		t.Error("CorrelationID should be auto-generated for unknown source type")
	}
}

// --- Inventory & transaction queries ---

func TestListInventory_Pagination(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "L1", "列表仓")
	user := seedUser(t, db)
	for i := 0; i < 3; i++ {
		mat := seedMaterial(t, db, "MAT"+string(rune('A'+i)), "料"+string(rune('A'+i)))
		if _, err := svc.Receipt(context.Background(), StockMovementInput{
			MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 10, UserID: user.ID,
		}); err != nil {
			t.Fatalf("Receipt %d: %v", i, err)
		}
	}

	res, err := svc.ListInventory(context.Background(), query.Page{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("ListInventory: %v", err)
	}
	if res.Total != 3 {
		t.Errorf("Total = %d, want 3", res.Total)
	}
	if len(res.Items) != 2 {
		t.Errorf("Items len = %d, want 2", len(res.Items))
	}
	if res.Page != 1 || res.PageSize != 2 {
		t.Errorf("Page/PageSize = %d/%d, want 1/2", res.Page, res.PageSize)
	}
	// Material & Warehouse preloaded
	if res.Items[0].Material == nil {
		t.Error("Material should be preloaded")
	}
	if res.Items[0].Warehouse == nil {
		t.Error("Warehouse should be preloaded")
	}
}

func TestListInventory_Search(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "L2", "搜索仓")
	user := seedUser(t, db)
	seedMaterial(t, db, "CODE-AAA", "轴承")
	seedMaterial(t, db, "CODE-BBB", "齿轮")
	for _, code := range []string{"CODE-AAA", "CODE-BBB"} {
		var mat model.Material
		db.Where("code = ?", code).First(&mat)
		if _, err := svc.Receipt(context.Background(), StockMovementInput{
			MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 5, UserID: user.ID,
		}); err != nil {
			t.Fatalf("Receipt %s: %v", code, err)
		}
	}

	res, err := svc.ListInventory(context.Background(), query.Page{Search: "AAA"})
	if err != nil {
		t.Fatalf("ListInventory search: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
	if res.Items[0].Material.Code != "CODE-AAA" {
		t.Errorf("Material.Code = %q, want CODE-AAA", res.Items[0].Material.Code)
	}
}

func TestListInventory_NormalizesInvalidPage(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "L3", "归一化")
	mat := seedMaterial(t, db, "N1", "料")
	user := seedUser(t, db)
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 1, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	// Page=0, PageSize=0 → NormalizePage sets Page=1, PageSize=20
	res, err := svc.ListInventory(context.Background(), query.Page{Page: 0, PageSize: 0})
	if err != nil {
		t.Fatalf("ListInventory: %v", err)
	}
	if res.Page != 1 || res.PageSize != 20 {
		t.Errorf("Page/PageSize = %d/%d, want 1/20", res.Page, res.PageSize)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
}

func TestListInventory_WithCache(t *testing.T) {
	svc, db, _ := newTestServiceWithCache(t)
	wh := seedWarehouse(t, db, "LC", "缓存")
	mat := seedMaterial(t, db, "MC", "料")
	user := seedUser(t, db)
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 7, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}

	// cache miss path
	r1, err := svc.ListInventory(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInventory (miss): %v", err)
	}
	if r1.Total != 1 {
		t.Errorf("Total = %d, want 1", r1.Total)
	}
	// cache hit path (same key)
	r2, err := svc.ListInventory(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInventory (hit): %v", err)
	}
	if r2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", r2.Total)
	}
}

func TestListTransactions(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "T1", "流水仓")
	mat := seedMaterial(t, db, "MT", "料")
	user := seedUser(t, db)

	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 10, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	if _, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 3, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Issue: %v", err)
	}

	res, err := svc.ListTransactions(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTransactions: %v", err)
	}
	if res.Total != 2 {
		t.Errorf("Total = %d, want 2", res.Total)
	}
	if len(res.Items) != 2 {
		t.Errorf("Items len = %d, want 2", len(res.Items))
	}
	// Both transactions were created within the same second, so sqlite's
	// second-level created_at precision makes DESC ordering non-deterministic
	// between them. Assert both types are present instead of strict ordering.
	types := map[string]bool{}
	for _, it := range res.Items {
		types[it.TransactionType] = true
	}
	if !types["receipt"] || !types["issue"] {
		t.Errorf("txn types = %v, want both receipt and issue", types)
	}
	if res.Items[0].Material == nil || res.Items[0].Warehouse == nil {
		t.Error("Material and Warehouse should be preloaded")
	}
}

func TestListTransactions_WithCache(t *testing.T) {
	svc, db, _ := newTestServiceWithCache(t)
	wh := seedWarehouse(t, db, "TC", "缓存流水")
	mat := seedMaterial(t, db, "MTC", "料")
	user := seedUser(t, db)
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 5, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}

	r1, err := svc.ListTransactions(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTransactions (miss): %v", err)
	}
	if r1.Total != 1 {
		t.Errorf("Total = %d, want 1", r1.Total)
	}
	r2, err := svc.ListTransactions(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTransactions (hit): %v", err)
	}
	if r2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", r2.Total)
	}
}

func TestListTransactions_Empty(t *testing.T) {
	svc, _, _ := newTestService(t)
	res, err := svc.ListTransactions(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTransactions: %v", err)
	}
	if res.Total != 0 || len(res.Items) != 0 {
		t.Errorf("Total=%d Items=%d, want 0/0", res.Total, len(res.Items))
	}
}

// --- Transaction number generation ---

func TestGenerateTxNo_Prefixes(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "G2", "单号")
	mat := seedMaterial(t, db, "MG", "料")
	user := seedUser(t, db)

	// receipt → IN prefix
	t1, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 1, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("first receipt: %v", err)
	}
	if !strings.HasPrefix(t1.TransactionNo, "IN") {
		t.Errorf("receipt no = %q, want IN prefix", t1.TransactionNo)
	}
	// issue → OUT prefix
	t2, err := svc.Issue(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 1, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if !strings.HasPrefix(t2.TransactionNo, "OUT") {
		t.Errorf("issue no = %q, want OUT prefix", t2.TransactionNo)
	}
	// sequential numbering: second receipt should be IN....0002
	t3, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 1, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("second receipt: %v", err)
	}
	if !strings.HasSuffix(t3.TransactionNo, "0002") {
		t.Errorf("second receipt no = %q, want suffix 0002", t3.TransactionNo)
	}
}

// --- Cache invalidation on writes ---

func TestCreateWarehouse_InvalidatesCache(t *testing.T) {
	svc, _, _ := newTestServiceWithCache(t)
	// warm cache
	_, _ = svc.ListWarehouses(context.Background())
	// create → should invalidate cache
	wh := &model.Warehouse{Code: "INV", Name: "失效"}
	if err := svc.CreateWarehouse(context.Background(), wh); err != nil {
		t.Fatalf("CreateWarehouse: %v", err)
	}
	// next list should reflect the new warehouse
	whs, err := svc.ListWarehouses(context.Background())
	if err != nil {
		t.Fatalf("ListWarehouses after create: %v", err)
	}
	found := false
	for _, w := range whs {
		if w.Code == "INV" {
			found = true
		}
	}
	if !found {
		t.Error("new warehouse not visible after cache invalidation")
	}
}

func TestDeleteWarehouse_InvalidatesCache(t *testing.T) {
	svc, db, _ := newTestServiceWithCache(t)
	wh := seedWarehouse(t, db, "DEL", "删缓存")
	// warm cache
	_, _ = svc.ListWarehouses(context.Background())
	// delete
	if err := svc.DeleteWarehouse(context.Background(), wh.ID); err != nil {
		t.Fatalf("DeleteWarehouse: %v", err)
	}
	// list should no longer include it
	whs, _ := svc.ListWarehouses(context.Background())
	for _, w := range whs {
		if w.ID == wh.ID {
			t.Error("deleted warehouse still in list after invalidation")
		}
	}
}

func TestReceipt_InvalidatesCache(t *testing.T) {
	svc, db, _ := newTestServiceWithCache(t)
	wh := seedWarehouse(t, db, "RC", "入缓存")
	mat := seedMaterial(t, db, "MRC", "料")
	user := seedUser(t, db)
	// warm inventory cache
	_, _ = svc.ListInventory(context.Background(), query.Page{Page: 1, PageSize: 10})
	// receipt → invalidate
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 5, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	res, err := svc.ListInventory(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInventory after receipt: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1 (cache invalidated)", res.Total)
	}
}

// --- Transfer (project-to-project stock move) ---

func TestTransfer_Success(t *testing.T) {
	svc, db, traceDB := newTestService(t)
	wh := seedWarehouse(t, db, "TF1", "调拨仓")
	mat := seedMaterial(t, db, "MTF", "料")
	user := seedUser(t, db)
	fromProj := seedProject(t, db, "PF", "源项目")
	toProj := seedProject(t, db, "PT", "目标项目")

	// seed inventory so Issue inside Transfer has stock to deduct
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 100, UserID: user.ID,
	}); err != nil {
		t.Fatalf("seed Receipt: %v", err)
	}

	transfer, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID,
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      40,
		LotNo:         "L",
		Remark:        "测试调拨",
		UserID:        user.ID,
	})
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if transfer.ID.IsEmpty() {
		t.Error("transfer ID should be set")
	}
	if !strings.HasPrefix(transfer.TransferNo, "TF") {
		t.Errorf("TransferNo = %q, want TF prefix", transfer.TransferNo)
	}
	if transfer.Status != "completed" {
		t.Errorf("Status = %q, want completed", transfer.Status)
	}
	if transfer.Quantity != 40 {
		t.Errorf("Quantity = %v, want 40", transfer.Quantity)
	}
	if transfer.Remark != "测试调拨" {
		t.Errorf("Remark = %q, want 测试调拨", transfer.Remark)
	}

	// inventory unchanged in aggregate (issue 40 + receipt 40 = net 0)
	var inv model.Inventory
	db.Where("material_id = ? AND lot_no = ?", mat.ID, "L").First(&inv)
	if inv.Quantity != 100 {
		t.Errorf("inventory Quantity = %v, want 100 (transfer is net-zero within same warehouse)", inv.Quantity)
	}

	// two transactions created: one issue, one receipt
	var txns []model.InventoryTransaction
	db.Where("material_id = ? AND reference_no = ?", mat.ID, transfer.TransferNo).Find(&txns)
	if len(txns) != 2 {
		t.Fatalf("transaction count = %d, want 2 (issue + receipt)", len(txns))
	}
	types := map[string]bool{}
	for _, tx := range txns {
		types[tx.TransactionType] = true
	}
	if !types["issue"] || !types["receipt"] {
		t.Errorf("txn types = %v, want both issue and receipt", types)
	}

	// transfer_order trace event recorded
	var ev model.TraceabilityEvent
	if err := traceDB.Where("aggregate_type = ? AND aggregate_id = ?", "transfer_order", transfer.ID).First(&ev).Error; err != nil {
		t.Fatalf("transfer trace event not recorded: %v", err)
	}
	if ev.EventType != "INVENTORY_TRANSFER" {
		t.Errorf("EventType = %q, want INVENTORY_TRANSFER", ev.EventType)
	}
}

func TestTransfer_ZeroQuantity(t *testing.T) {
	svc, db, _ := newTestService(t)
	fromProj := seedProject(t, db, "Z1", "源")
	toProj := seedProject(t, db, "Z2", "目标")
	mat := seedMaterial(t, db, "MZ", "料")
	wh := seedWarehouse(t, db, "WZ", "仓")
	user := seedUser(t, db)

	_, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID,
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      0,
		UserID:        user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v, want contains '大于 0'", err)
	}
}

func TestTransfer_NegativeQuantity(t *testing.T) {
	svc, db, _ := newTestService(t)
	fromProj := seedProject(t, db, "N1", "源")
	toProj := seedProject(t, db, "N2", "目标")
	mat := seedMaterial(t, db, "MN", "料")
	wh := seedWarehouse(t, db, "WN", "仓")
	user := seedUser(t, db)

	_, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID,
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      -5,
		UserID:        user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v, want contains '大于 0'", err)
	}
}

func TestTransfer_SameProject(t *testing.T) {
	svc, db, _ := newTestService(t)
	proj := seedProject(t, db, "SAME", "同项目")
	mat := seedMaterial(t, db, "MS", "料")
	wh := seedWarehouse(t, db, "WS", "仓")
	user := seedUser(t, db)

	_, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: proj.ID,
		ToProjectID:   proj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      10,
		UserID:        user.ID,
	})
	if !errors.Is(err, ErrTransferSameProject) {
		t.Errorf("error = %v, want ErrTransferSameProject", err)
	}
}

func TestTransfer_InsufficientStock(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "TI", "不足")
	mat := seedMaterial(t, db, "MI", "料")
	user := seedUser(t, db)
	fromProj := seedProject(t, db, "FI", "源")
	toProj := seedProject(t, db, "TI2", "目标")

	// seed only 10 units, try to transfer 50
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, LotNo: "L", Quantity: 10, UserID: user.ID,
	}); err != nil {
		t.Fatalf("seed Receipt: %v", err)
	}
	_, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID,
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      50,
		LotNo:         "L",
		UserID:        user.ID,
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("error = %v, want ErrInsufficientStock", err)
	}
	// no transfer order should have been created
	var count int64
	db.Model(&model.TransferOrder{}).Where("material_id = ?", mat.ID).Count(&count)
	if count != 0 {
		t.Errorf("transfer order count = %d, want 0 (rollback on failure)", count)
	}
}

func TestTransfer_DefaultLotNo(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "TD", "默认")
	mat := seedMaterial(t, db, "MD", "料")
	user := seedUser(t, db)
	fromProj := seedProject(t, db, "FD", "源")
	toProj := seedProject(t, db, "TD2", "目标")

	// seed inventory on DEFAULT lot (since Transfer will use DEFAULT when LotNo is empty)
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 20, UserID: user.ID,
	}); err != nil {
		t.Fatalf("seed Receipt: %v", err)
	}
	transfer, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID,
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      5,
		UserID:        user.ID,
		// LotNo intentionally empty
	})
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if transfer.LotNo != "DEFAULT" {
		t.Errorf("LotNo = %q, want DEFAULT", transfer.LotNo)
	}
}

func TestTransfer_NotFound_FromProject(t *testing.T) {
	svc, db, _ := newTestService(t)
	toProj := seedProject(t, db, "TNF", "目标")
	mat := seedMaterial(t, db, "MNF", "料")
	wh := seedWarehouse(t, db, "WNF", "仓")
	user := seedUser(t, db)

	_, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: model.NewUUID(), // non-existent
		ToProjectID:   toProj.ID,
		MaterialID:    mat.ID,
		WarehouseID:   wh.ID,
		Quantity:      5,
		UserID:        user.ID,
	})
	if err == nil || !strings.Contains(err.Error(), "源项目不存在") {
		t.Errorf("error = %v, want contains '源项目不存在'", err)
	}
}

// --- ListTransfers ---

func TestListTransfers_Empty(t *testing.T) {
	svc, _, _ := newTestService(t)
	items, err := svc.ListTransfers(context.Background(), "")
	if err != nil {
		t.Fatalf("ListTransfers: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("count = %d, want 0", len(items))
	}
}

func TestListTransfers_ReturnsAll_Preloads(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "LT", "列表")
	mat := seedMaterial(t, db, "MLT", "料")
	user := seedUser(t, db)
	fromProj := seedProject(t, db, "LF", "源")
	toProj := seedProject(t, db, "LT2", "目标")

	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 50, UserID: user.ID,
	}); err != nil {
		t.Fatalf("seed Receipt: %v", err)
	}
	if _, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: fromProj.ID, ToProjectID: toProj.ID,
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 10, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Transfer: %v", err)
	}

	items, err := svc.ListTransfers(context.Background(), "")
	if err != nil {
		t.Fatalf("ListTransfers: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("count = %d, want 1", len(items))
	}
	if items[0].Material == nil {
		t.Error("Material should be preloaded")
	}
	if items[0].Warehouse == nil {
		t.Error("Warehouse should be preloaded")
	}
}

func TestListTransfers_FilterByProject(t *testing.T) {
	svc, db, _ := newTestService(t)
	wh := seedWarehouse(t, db, "LF", "过滤")
	mat := seedMaterial(t, db, "MLF", "料")
	user := seedUser(t, db)
	projA := seedProject(t, db, "PA", "项目A")
	projB := seedProject(t, db, "PB", "项目B")
	projC := seedProject(t, db, "PC", "项目C")

	// seed inventory
	if _, err := svc.Receipt(context.Background(), StockMovementInput{
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 100, UserID: user.ID,
	}); err != nil {
		t.Fatalf("seed Receipt: %v", err)
	}
	// transfer A -> B
	if _, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: projA.ID, ToProjectID: projB.ID,
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 10, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Transfer A->B: %v", err)
	}
	// transfer B -> C
	if _, err := svc.Transfer(context.Background(), TransferInput{
		FromProjectID: projB.ID, ToProjectID: projC.ID,
		MaterialID: mat.ID, WarehouseID: wh.ID, Quantity: 5, UserID: user.ID,
	}); err != nil {
		t.Fatalf("Transfer B->C: %v", err)
	}

	// filter by projA: only A->B matches (from_project_id = A)
	itemsA, err := svc.ListTransfers(context.Background(), projA.ID.String())
	if err != nil {
		t.Fatalf("ListTransfers by projA: %v", err)
	}
	if len(itemsA) != 1 {
		t.Errorf("projA count = %d, want 1", len(itemsA))
	}

	// filter by projB: both transfers match (B is to_project in first, from_project in second)
	itemsB, err := svc.ListTransfers(context.Background(), projB.ID.String())
	if err != nil {
		t.Fatalf("ListTransfers by projB: %v", err)
	}
	if len(itemsB) != 2 {
		t.Errorf("projB count = %d, want 2", len(itemsB))
	}

	// filter by projC: only B->C matches (to_project_id = C)
	itemsC, err := svc.ListTransfers(context.Background(), projC.ID.String())
	if err != nil {
		t.Fatalf("ListTransfers by projC: %v", err)
	}
	if len(itemsC) != 1 {
		t.Errorf("projC count = %d, want 1", len(itemsC))
	}
}

// --- helpers ---

func seedSupplier(t *testing.T, db *gorm.DB, code string) model.Supplier {
	t.Helper()
	s := model.Supplier{ID: model.NewUUID(), Code: code, Name: code + "供应商", Status: "active"}
	if err := db.Create(&s).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	return s
}

// timeNow is a tiny helper so we don't import time everywhere.
func timeNow() time.Time { return time.Now() }
