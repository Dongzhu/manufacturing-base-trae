package purchase

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newTestServiceWithCache creates a Service with a memory-only cache (no Redis)
// and a separate trace DB. This covers the cache hit/miss branches in List methods.
func newTestServiceWithCache(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "") // enabled=false → memory-only L1 cache
	return NewService(db, traceSvc, nil, c, nil), db
}

// newTestServiceWithTraceDB creates a Service with a SEPARATE in-memory DB for
// trace.Service. This avoids SQLite "database table is locked" when
// CreateOrder/Transition/SplitOrder call trace.Record inside a transaction
// (trace.Record uses s.db — a different connection — which would otherwise
// contend with the transaction's lock on the same DB).
func newTestServiceWithTraceDB(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil, nil, nil), db
}

// newTestDBWithProjectBatch extends NewTestDB with Project + GoodsBatch tables
// (needed by SplitOrder which calls scopepkg.Resolve with a non-nil projectID).
func newTestDBWithProjectBatch(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewTestDB(t)
	if err := db.AutoMigrate(&model.Project{}, &model.GoodsBatch{}); err != nil {
		t.Fatalf("migrate project/goodsbatch: %v", err)
	}
	return db
}

func newTestServiceWithTraceDBAndProject(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := newTestDBWithProjectBatch(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil, nil, nil), db
}

// =============================================================================
// SetContractService / SetStateGuard 测试
// =============================================================================

func TestSetContractService(t *testing.T) {
	svc, _ := newTestService(t)
	svc.SetContractService(nil)
	if svc.contract != nil {
		t.Error("contract should be nil")
	}
}

func TestSetStateGuard(t *testing.T) {
	svc, _ := newTestService(t)
	svc.SetStateGuard(nil)
	if svc.states != nil {
		t.Error("states should be nil")
	}
}

// =============================================================================
// CreateOrder 测试
// =============================================================================

func TestCreateOrder_Success(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-CO", Name: "供应商CO"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-CO", Name: "材料CO", Unit: "pcs"}
	db.Create(&mat)
	userID := model.NewUUID()

	order, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 10, UnitPrice: 50, LotNo: "LOT-1"},
			{MaterialID: mat.ID, Quantity: 5, UnitPrice: 100, LotNo: "LOT-2"},
		},
		UserID: userID,
		Remark: "测试创建订单",
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}
	if order.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if order.Status != "draft" {
		t.Errorf("Status = %q, want %q", order.Status, "draft")
	}
	if order.TotalAmount != 1000 {
		t.Errorf("TotalAmount = %v, want 1000", order.TotalAmount)
	}
	if order.PurchaseOrderNo == "" {
		t.Error("PurchaseOrderNo should not be empty")
	}
	if order.Currency != "CNY" {
		t.Errorf("Currency = %q, want %q", order.Currency, "CNY")
	}
	if order.CorrelationID.IsEmpty() {
		t.Error("CorrelationID should not be empty (auto-generated)")
	}
	if len(order.Items) != 2 {
		t.Errorf("Items count = %d, want 2", len(order.Items))
	}
}

func TestCreateOrder_EmptyItems(t *testing.T) {
	svc, _ := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	_, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: model.NewUUID(),
		Items:      []CreateOrderItemInput{},
		UserID:     model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for empty items, got nil")
	}
}

func TestCreateOrder_WithExpectedDate(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-ED", Name: "供应商ED"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-ED", Name: "材料ED", Unit: "pcs"}
	db.Create(&mat)
	expected := time.Now().Add(72 * time.Hour)

	order, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID:   sup.ID,
		ExpectedDate: &expected,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 1, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}
	if order.ExpectedDate == nil {
		t.Error("ExpectedDate should not be nil")
	}
}

func TestCreateOrder_WithProjectID(t *testing.T) {
	svc, db := newTestServiceWithTraceDBAndProject(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-PI", Name: "供应商PI"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-PI", Name: "材料PI", Unit: "pcs"}
	db.Create(&mat)
	corrID := model.NewUUID()
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-1",
		Name:              "测试项目",
		RootCorrelationID: corrID,
	}
	db.Create(&proj)

	order, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		ProjectID:  &proj.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 2, UnitPrice: 25},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}
	if order.CorrelationID != corrID {
		t.Errorf("CorrelationID = %q, want %q", order.CorrelationID, corrID)
	}
	if order.ProjectID == nil || *order.ProjectID != proj.ID {
		t.Errorf("ProjectID mismatch")
	}
}

func TestCreateOrder_ProjectNotFound(t *testing.T) {
	svc, db := newTestServiceWithTraceDBAndProject(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-PNF", Name: "供应商PNF"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-PNF", Name: "材料PNF", Unit: "pcs"}
	db.Create(&mat)
	fakeProjectID := model.NewUUID()

	_, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		ProjectID:  &fakeProjectID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 1, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for non-existent project, got nil")
	}
}

// =============================================================================
// Transition 测试 (states=nil → fallback to domain.CanTransition)
// =============================================================================

func TestTransition_Submit(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")
	userID := model.NewUUID()

	updated, err := svc.Transition(ctx, order.ID, "submit", userID)
	if err != nil {
		t.Fatalf("Transition submit error: %v", err)
	}
	if updated.Status != "submitted" {
		t.Errorf("Status = %q, want %q", updated.Status, "submitted")
	}
}

func TestTransition_Approve(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "submitted")
	userID := model.NewUUID()

	updated, err := svc.Transition(ctx, order.ID, "approve", userID)
	if err != nil {
		t.Fatalf("Transition approve error: %v", err)
	}
	if updated.Status != "approved" {
		t.Errorf("Status = %q, want %q", updated.Status, "approved")
	}
	if updated.ApprovedBy == nil || *updated.ApprovedBy != userID {
		t.Errorf("ApprovedBy mismatch")
	}
	if updated.ApprovedAt == nil {
		t.Error("ApprovedAt should not be nil")
	}
}

func TestTransition_Reject(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "submitted")

	updated, err := svc.Transition(ctx, order.ID, "reject", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition reject error: %v", err)
	}
	if updated.Status != "rejected" {
		t.Errorf("Status = %q, want %q", updated.Status, "rejected")
	}
}

func TestTransition_Ship(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "approved")

	updated, err := svc.Transition(ctx, order.ID, "ship", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition ship error: %v", err)
	}
	if updated.Status != "shipped" {
		t.Errorf("Status = %q, want %q", updated.Status, "shipped")
	}
}

func TestTransition_Receive(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "shipped")

	updated, err := svc.Transition(ctx, order.ID, "receive", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition receive error: %v", err)
	}
	if updated.Status != "received" {
		t.Errorf("Status = %q, want %q", updated.Status, "received")
	}
}

func TestTransition_Close(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "received")

	updated, err := svc.Transition(ctx, order.ID, "close", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition close error: %v", err)
	}
	if updated.Status != "closed" {
		t.Errorf("Status = %q, want %q", updated.Status, "closed")
	}
}

func TestTransition_Cancel(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	updated, err := svc.Transition(ctx, order.ID, "cancel", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition cancel error: %v", err)
	}
	if updated.Status != "cancelled" {
		t.Errorf("Status = %q, want %q", updated.Status, "cancelled")
	}
}

func TestTransition_InvalidAction(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	_, err := svc.Transition(ctx, order.ID, "bogus_action", model.NewUUID())
	if err == nil {
		t.Error("expected error for unknown action, got nil")
	}
}

func TestTransition_InvalidTransition(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	// draft → approved is not a valid direct transition
	order := createTestOrder(t, db, "draft")

	_, err := svc.Transition(ctx, order.ID, "approve", model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid transition draft→approved, got nil")
	}
}

func TestTransition_OrderNotFound(t *testing.T) {
	svc, _ := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	_, err := svc.Transition(ctx, model.NewUUID(), "submit", model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// SplitOrder 测试
// =============================================================================

func TestSplitOrder_Success(t *testing.T) {
	svc, db := newTestServiceWithTraceDBAndProject(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-SP", Name: "供应商SP"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-SP", Name: "材料SP", Unit: "pcs"}
	db.Create(&mat)
	corrID := model.NewUUID()
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-SP",
		Name:              "拆分目标项目",
		RootCorrelationID: corrID,
	}
	db.Create(&proj)

	parent, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 100, UnitPrice: 10, LotNo: "LOT-SP"},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}
	// 推进到 approved
	svc.Transition(ctx, parent.ID, "submit", model.NewUUID())
	svc.Transition(ctx, parent.ID, "approve", model.NewUUID())

	child, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         parent.ID,
		TargetProjectID: proj.ID,
		Items: []SplitItemInput{
			{ItemID: parent.Items[0].ID, Quantity: 30},
		},
		Remark: "拆分30件",
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("SplitOrder error: %v", err)
	}
	if child.ID.IsEmpty() {
		t.Error("child ID should not be empty")
	}
	if child.ParentOrderID == nil || *child.ParentOrderID != parent.ID {
		t.Errorf("ParentOrderID mismatch")
	}
	if child.Status != "approved" {
		t.Errorf("child Status = %q, want %q", child.Status, "approved")
	}
	if child.TotalAmount != 300 {
		t.Errorf("child TotalAmount = %v, want 300", child.TotalAmount)
	}
	if child.CorrelationID != corrID {
		t.Errorf("child CorrelationID = %q, want %q", child.CorrelationID, corrID)
	}
}

func TestSplitOrder_InvalidStatus(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft") // draft 不可拆分

	_, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         order.ID,
		TargetProjectID: model.NewUUID(),
		Items: []SplitItemInput{
			{ItemID: model.NewUUID(), Quantity: 1},
		},
	})
	if err != ErrSplitInvalid {
		t.Errorf("error = %v, want ErrSplitInvalid", err)
	}
}

func TestSplitOrder_EmptyItems(t *testing.T) {
	svc, db := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "approved")

	_, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         order.ID,
		TargetProjectID: model.NewUUID(),
		Items:           []SplitItemInput{},
	})
	if err == nil {
		t.Error("expected error for empty split items, got nil")
	}
}

func TestSplitOrder_InvalidQty(t *testing.T) {
	svc, db := newTestServiceWithTraceDBAndProject(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-SQ", Name: "供应商SQ"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-SQ", Name: "材料SQ", Unit: "pcs"}
	db.Create(&mat)
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-SQ",
		Name:              "项目SQ",
		RootCorrelationID: model.NewUUID(),
	}
	db.Create(&proj)

	parent, _ := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 50, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	svc.Transition(ctx, parent.ID, "submit", model.NewUUID())
	svc.Transition(ctx, parent.ID, "approve", model.NewUUID())

	// qty <= 0
	_, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         parent.ID,
		TargetProjectID: proj.ID,
		Items: []SplitItemInput{
			{ItemID: parent.Items[0].ID, Quantity: 0},
		},
	})
	if err != ErrSplitQty {
		t.Errorf("error = %v, want ErrSplitQty", err)
	}

	// qty >= original
	_, err = svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         parent.ID,
		TargetProjectID: proj.ID,
		Items: []SplitItemInput{
			{ItemID: parent.Items[0].ID, Quantity: 50},
		},
	})
	if err != ErrSplitQty {
		t.Errorf("error = %v, want ErrSplitQty", err)
	}
}

func TestSplitOrder_ItemNotFound(t *testing.T) {
	svc, db := newTestServiceWithTraceDBAndProject(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-SNF", Name: "供应商SNF"}
	db.Create(&sup)
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-SNF", Name: "材料SNF", Unit: "pcs"}
	db.Create(&mat)
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-SNF",
		Name:              "项目SNF",
		RootCorrelationID: model.NewUUID(),
	}
	db.Create(&proj)

	parent, _ := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: mat.ID, Quantity: 50, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	svc.Transition(ctx, parent.ID, "submit", model.NewUUID())
	svc.Transition(ctx, parent.ID, "approve", model.NewUUID())

	_, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         parent.ID,
		TargetProjectID: proj.ID,
		Items: []SplitItemInput{
			{ItemID: model.NewUUID(), Quantity: 10},
		},
	})
	if err == nil {
		t.Error("expected error for non-existent item, got nil")
	}
}

func TestSplitOrder_OrderNotFound(t *testing.T) {
	svc, _ := newTestServiceWithTraceDB(t)
	ctx := context.Background()

	_, err := svc.SplitOrder(ctx, SplitOrderInput{
		OrderID:         model.NewUUID(),
		TargetProjectID: model.NewUUID(),
		Items: []SplitItemInput{
			{ItemID: model.NewUUID(), Quantity: 1},
		},
	})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// List 方法缓存分支测试
// =============================================================================

func TestListSuppliers_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()

	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-C1", Name: "缓存供应商1"})
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-C2", Name: "缓存供应商2"})

	// First call: cache miss → loader → store in L1
	result, err := svc.ListSuppliers(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListSuppliers error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}

	// Second call: cache hit from L1
	result2, err := svc.ListSuppliers(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListSuppliers cache hit error: %v", err)
	}
	if result2.Total != 2 {
		t.Errorf("cached Total = %d, want 2", result2.Total)
	}
}

func TestListSuppliers_WithCache_Search(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()

	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-S1", Name: "特殊供应商"})
	db.Create(&model.Supplier{ID: model.NewUUID(), Code: "SUP-S2", Name: "普通供应商"})

	result, err := svc.ListSuppliers(ctx, PageQuery{Page: 1, PageSize: 10, Search: "特殊"})
	if err != nil {
		t.Fatalf("ListSuppliers search error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestListMaterials_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()

	db.Create(&model.Material{ID: model.NewUUID(), Code: "MAT-C1", Name: "缓存材料1", Unit: "pcs"})

	result, err := svc.ListMaterials(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListMaterials error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Cache hit
	result2, err := svc.ListMaterials(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListMaterials cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListOrders_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-LO", Name: "供应商LO"}
	db.Create(&sup)

	// Create order via service to populate cache invalidation path
	order, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: model.NewUUID(), Quantity: 1, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}

	result, err := svc.ListOrders(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListOrders error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].ID != order.ID {
		t.Errorf("Items[0].ID mismatch")
	}

	// Cache hit
	result2, err := svc.ListOrders(ctx, PageQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListOrders cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListOrders_WithCache_Search(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-LS", Name: "搜索供应商"}
	db.Create(&sup)
	order, err := svc.CreateOrder(ctx, CreateOrderInput{
		SupplierID: sup.ID,
		Items: []CreateOrderItemInput{
			{MaterialID: model.NewUUID(), Quantity: 1, UnitPrice: 10},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}

	// Search only matches purchase_order_no (not remark)
	result, err := svc.ListOrders(ctx, PageQuery{Page: 1, PageSize: 10, Search: order.PurchaseOrderNo})
	if err != nil {
		t.Fatalf("ListOrders search error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestCreateSupplier_WithCache(t *testing.T) {
	svc, _ := newTestServiceWithCache(t)
	ctx := context.Background()

	sup := &model.Supplier{Code: "SUP-CC", Name: "缓存创建"}
	err := svc.CreateSupplier(ctx, sup)
	if err != nil {
		t.Fatalf("CreateSupplier error: %v", err)
	}
	if sup.ID.IsEmpty() {
		t.Error("ID should be auto-generated")
	}
}

func TestCreateMaterial_WithCache(t *testing.T) {
	svc, _ := newTestServiceWithCache(t)
	ctx := context.Background()

	mat := &model.Material{Code: "MAT-CC", Name: "缓存材料创建", Unit: "pcs"}
	err := svc.CreateMaterial(ctx, mat)
	if err != nil {
		t.Fatalf("CreateMaterial error: %v", err)
	}
	if mat.ID.IsEmpty() {
		t.Error("ID should be auto-generated")
	}
}
