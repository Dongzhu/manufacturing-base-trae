package logistics

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/contract"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// =============================================================================
// Test helpers
// =============================================================================

// newTestService wires up a logistics Service backed by an in-memory sqlite DB,
// a SEPARATE trace DB (to avoid SQLite "database table is locked" when
// trace.Record runs alongside transactions), and a nil cache so DB paths
// are exercised directly. states is nil so CanTransition falls back to the
// hardcoded canTransition function.
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil, nil, nil), db
}

// newTestServiceWithCache returns a Service with a memory-only cache
// (enabled=false → L1 sync.Map only, no Redis) so cache hit/miss branches
// in List methods are exercised.
func newTestServiceWithCache(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "")
	return NewService(db, traceSvc, nil, c, nil), db
}

// newTestServiceWithContract returns a Service with a real contract service
// attached, to cover the TransitionSalesOrder → EnsureFromSalesOrder branch.
func newTestServiceWithContract(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "")
	svc := NewService(db, traceSvc, nil, c, nil)
	contractSvc := contract.NewService(db, traceSvc, c)
	svc.SetContractService(contractSvc)
	return svc, db
}

// seedCustomer creates and returns a customer.
func seedCustomer(t *testing.T, db *gorm.DB, code, name string) model.Customer {
	t.Helper()
	return testutil.SeedCustomer(t, db, code, name)
}

// seedProduct creates and returns a product for sales order items.
func seedProduct(t *testing.T, db *gorm.DB, code, name string) model.Product {
	t.Helper()
	p := model.Product{ID: model.NewUUID(), Code: code, Name: name, Unit: "pcs"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	return p
}

// createShipmentDirectly inserts a shipment row bypassing the service so we
// can set arbitrary statuses for transition/revise/delete tests.
func createShipmentDirectly(t *testing.T, db *gorm.DB, status string) model.Shipment {
	t.Helper()
	now := time.Now()
	ship := model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    "SH-TEST-" + model.NewUUID().String()[:8],
		CorrelationID: model.NewUUID(),
		Status:        status,
		ShippingDate:  &now,
	}
	if err := db.Create(&ship).Error; err != nil {
		t.Fatalf("create shipment directly: %v", err)
	}
	return ship
}

// createSalesOrderDirectly inserts a sales order with given status.
func createSalesOrderDirectly(t *testing.T, db *gorm.DB, custID model.ID, status string) model.SalesOrder {
	t.Helper()
	so := model.SalesOrder{
		ID:            model.NewUUID(),
		SalesOrderNo:  "SO-TEST-" + model.NewUUID().String()[:8],
		CustomerID:    custID,
		CorrelationID: model.NewUUID(),
		Status:        status,
		TotalAmount:   1000,
	}
	if err := db.Create(&so).Error; err != nil {
		t.Fatalf("create sales order directly: %v", err)
	}
	return so
}

// createReceiptDirectly inserts a delivery receipt with given status.
func createReceiptDirectly(t *testing.T, db *gorm.DB, shipID model.ID, status string) model.DeliveryReceipt {
	t.Helper()
	r := model.DeliveryReceipt{
		ID:            model.NewUUID(),
		ReceiptNo:     "DR-TEST-" + model.NewUUID().String()[:8],
		ShipmentID:    shipID,
		CorrelationID: model.NewUUID(),
		Status:        status,
		SignMethod:    "manual",
		SignerName:    "测试签收人",
		SignedAt:      time.Now(),
	}
	if err := db.Create(&r).Error; err != nil {
		t.Fatalf("create receipt directly: %v", err)
	}
	return r
}

// =============================================================================
// SetContractService / SetStateGuard
// =============================================================================

func TestSetContractService_SetsField(t *testing.T) {
	svc, _ := newTestService(t)
	if svc.contract != nil {
		t.Fatal("contract should start nil")
	}
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	cs := contract.NewService(db, trace.NewService(traceDB), nil)
	svc.SetContractService(cs)
	if svc.contract == nil {
		t.Error("contract should be set after SetContractService")
	}
}

func TestSetStateGuard_SetsField(t *testing.T) {
	svc, _ := newTestService(t)
	if svc.states != nil {
		t.Fatal("states should start nil")
	}
	svc.SetStateGuard(nil)
	if svc.states != nil {
		t.Error("states should remain nil when passed nil")
	}
}

// =============================================================================
// CreateShipment
// =============================================================================

func TestCreateShipment_NoSalesOrder(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	ship, err := svc.CreateShipment(ctx, CreateShipmentInput{
		Carrier:    "DHL",
		TrackingNo: "TRK001",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateShipment error: %v", err)
	}
	if ship.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if ship.Status != "created" {
		t.Errorf("Status = %q, want created", ship.Status)
	}
	if ship.Carrier != "DHL" {
		t.Errorf("Carrier = %q, want DHL", ship.Carrier)
	}
	if ship.TrackingNo != "TRK001" {
		t.Errorf("TrackingNo = %q, want TRK001", ship.TrackingNo)
	}
	if ship.CorrelationID.IsEmpty() {
		t.Error("CorrelationID should be auto-generated")
	}
	if ship.ShipmentNo == "" {
		t.Error("ShipmentNo should be generated")
	}
	if !strings.HasPrefix(ship.ShipmentNo, "SH") {
		t.Errorf("ShipmentNo = %q, want prefix SH", ship.ShipmentNo)
	}
	if ship.ShippingDate == nil {
		t.Error("ShippingDate should be set")
	}
}

func TestCreateShipment_WithConfirmedSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-CSO", "客户CSO")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	ship, err := svc.CreateShipment(ctx, CreateShipmentInput{
		SalesOrderID: &so.ID,
		Carrier:      "FedEx",
		UserID:       model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateShipment error: %v", err)
	}
	if ship.CorrelationID != so.CorrelationID {
		t.Errorf("CorrelationID = %q, want %q (from SO)", ship.CorrelationID, so.CorrelationID)
	}
	if ship.SalesOrderID == nil || *ship.SalesOrderID != so.ID {
		t.Errorf("SalesOrderID mismatch")
	}
}

func TestCreateShipment_WithShippedSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-CSO2", "客户CSO2")
	so := createSalesOrderDirectly(t, db, cust.ID, "shipped")

	ship, err := svc.CreateShipment(ctx, CreateShipmentInput{
		SalesOrderID: &so.ID,
		UserID:       model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateShipment error: %v", err)
	}
	if ship.CorrelationID != so.CorrelationID {
		t.Errorf("CorrelationID should come from shipped SO")
	}
}

func TestCreateShipment_SalesOrderWrongStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-CSO3", "客户CSO3")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	_, err := svc.CreateShipment(ctx, CreateShipmentInput{
		SalesOrderID: &so.ID,
		UserID:       model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for draft SO status, got nil")
	}
	if !strings.Contains(err.Error(), "已确认或已发货") {
		t.Errorf("error = %v, want mention of status requirement", err)
	}
}

func TestCreateShipment_SalesOrderNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	fakeID := model.NewUUID()

	_, err := svc.CreateShipment(ctx, CreateShipmentInput{
		SalesOrderID: &fakeID,
		UserID:       model.NewUUID(),
	})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// GetShipment
// =============================================================================

func TestGetShipment_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	got, err := svc.GetShipment(ctx, ship.ID)
	if err != nil {
		t.Fatalf("GetShipment error: %v", err)
	}
	if got.ID != ship.ID {
		t.Errorf("ID = %q, want %q", got.ID, ship.ID)
	}
	if got.ShipmentNo != ship.ShipmentNo {
		t.Errorf("ShipmentNo mismatch")
	}
}

func TestGetShipment_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetShipment(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetShipment_WithPreloads(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-GP", "客户GP")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")
	ship := createShipmentDirectly(t, db, "created")
	ship.SalesOrderID = &so.ID
	ship.CorrelationID = so.CorrelationID
	db.Save(&ship)

	// Add a track
	db.Create(&model.ShipmentTrack{
		ID: model.NewUUID(), ShipmentID: ship.ID, Status: "created",
		Location: "仓库", TrackedAt: time.Now(),
	})

	got, err := svc.GetShipment(ctx, ship.ID)
	if err != nil {
		t.Fatalf("GetShipment error: %v", err)
	}
	if got.SalesOrder == nil {
		t.Error("SalesOrder should be preloaded")
	}
	if got.SalesOrder.Customer == nil {
		t.Error("SalesOrder.Customer should be preloaded")
	}
	if len(got.Tracks) != 1 {
		t.Errorf("Tracks count = %d, want 1", len(got.Tracks))
	}
}

// =============================================================================
// ListShipments
// =============================================================================

func TestListShipments_NilCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	createShipmentDirectly(t, db, "created")
	createShipmentDirectly(t, db, "shipped")

	result, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items count = %d, want 2", len(result.Items))
	}
}

func TestListShipments_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	createShipmentDirectly(t, db, "created")

	// First call: cache miss → loader → store in L1
	result, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Second call: cache hit from L1
	result2, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListShipments cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListShipments_StatusFilter(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	createShipmentDirectly(t, db, "created")
	createShipmentDirectly(t, db, "shipped")
	createShipmentDirectly(t, db, "created")

	result, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10, Status: "created"})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2 (created only)", result.Total)
	}
}

func TestListShipments_CorrelationScope(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	ship1 := createShipmentDirectly(t, db, "created")
	ship1.CorrelationID = corr
	db.Save(&ship1)
	createShipmentDirectly(t, db, "created") // different correlation

	result, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10, CorrelationID: corr.String()})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (filtered by correlation)", result.Total)
	}
}

// =============================================================================
// UpdateShipment
// =============================================================================

func TestUpdateShipment_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	updated, err := svc.UpdateShipment(ctx, ship.ID, UpdateShipmentInput{
		Carrier:    "UPS",
		TrackingNo: "TRK-NEW",
	})
	if err != nil {
		t.Fatalf("UpdateShipment error: %v", err)
	}
	if updated.Carrier != "UPS" {
		t.Errorf("Carrier = %q, want UPS", updated.Carrier)
	}
	if updated.TrackingNo != "TRK-NEW" {
		t.Errorf("TrackingNo = %q, want TRK-NEW", updated.TrackingNo)
	}
}

func TestUpdateShipment_DeliveredError(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	_, err := svc.UpdateShipment(ctx, ship.ID, UpdateShipmentInput{Carrier: "X"})
	if err == nil {
		t.Error("expected error for delivered shipment, got nil")
	}
}

func TestUpdateShipment_ClosedError(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "closed")

	_, err := svc.UpdateShipment(ctx, ship.ID, UpdateShipmentInput{Carrier: "X"})
	if err == nil {
		t.Error("expected error for closed shipment, got nil")
	}
}

func TestUpdateShipment_NoUpdates(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	updated, err := svc.UpdateShipment(ctx, ship.ID, UpdateShipmentInput{})
	if err != nil {
		t.Fatalf("UpdateShipment error: %v", err)
	}
	if updated.Carrier != ship.Carrier {
		t.Errorf("Carrier should be unchanged")
	}
}

func TestUpdateShipment_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateShipment(ctx, model.NewUUID(), UpdateShipmentInput{Carrier: "X"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// DeleteShipment
// =============================================================================

func TestDeleteShipment_CreatedStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")
	userID := model.NewUUID()

	err := svc.DeleteShipment(ctx, ship.ID, &userID)
	if err != nil {
		t.Fatalf("DeleteShipment error: %v", err)
	}

	// Verify deleted
	_, err = svc.GetShipment(ctx, ship.ID)
	if err != ErrNotFound {
		t.Errorf("after delete, error = %v, want ErrNotFound", err)
	}
}

func TestDeleteShipment_NonCreatedWithCancelledSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DS2", "客户DS2")
	so := createSalesOrderDirectly(t, db, cust.ID, "cancelled")
	ship := createShipmentDirectly(t, db, "shipped")
	ship.SalesOrderID = &so.ID
	db.Save(&ship)

	err := svc.DeleteShipment(ctx, ship.ID, nil)
	if err != nil {
		t.Fatalf("DeleteShipment error: %v", err)
	}
}

func TestDeleteShipment_NonCreatedWithActiveSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DS3", "客户DS3")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")
	ship := createShipmentDirectly(t, db, "shipped")
	ship.SalesOrderID = &so.ID
	db.Save(&ship)

	err := svc.DeleteShipment(ctx, ship.ID, nil)
	if err == nil {
		t.Error("expected error for non-created shipment with active SO, got nil")
	}
}

func TestDeleteShipment_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteShipment(ctx, model.NewUUID(), nil)
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// ReviseShipment
// =============================================================================

func TestReviseShipment_ShippedStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "shipped")

	updated, err := svc.ReviseShipment(ctx, ship.ID, "地址错误")
	if err != nil {
		t.Fatalf("ReviseShipment error: %v", err)
	}
	if updated.Status != "created" {
		t.Errorf("Status = %q, want created", updated.Status)
	}
}

func TestReviseShipment_InTransitStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "in_transit")

	updated, err := svc.ReviseShipment(ctx, ship.ID, "退回修正")
	if err != nil {
		t.Fatalf("ReviseShipment error: %v", err)
	}
	if updated.Status != "created" {
		t.Errorf("Status = %q, want created", updated.Status)
	}
}

func TestReviseShipment_ExceptionStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "exception")

	_, err := svc.ReviseShipment(ctx, ship.ID, "异常处理")
	if err != nil {
		t.Fatalf("ReviseShipment error: %v", err)
	}
}

func TestReviseShipment_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	_, err := svc.ReviseShipment(ctx, ship.ID, "不可退回")
	if err == nil {
		t.Error("expected error for created status revise, got nil")
	}
}

func TestReviseShipment_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.ReviseShipment(ctx, model.NewUUID(), "test")
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Transition
// =============================================================================

func TestTransition_Pick(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	updated, err := svc.Transition(ctx, ship.ID, "picking", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "picking" {
		t.Errorf("Status = %q, want picking", updated.Status)
	}
}

func TestTransition_DeliveredSetsActualArrival(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "shipped")

	updated, err := svc.Transition(ctx, ship.ID, "delivered", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "delivered" {
		t.Errorf("Status = %q, want delivered", updated.Status)
	}
	if updated.ActualArrival == nil {
		t.Error("ActualArrival should be set when transitioning to delivered")
	}
}

func TestTransition_CancelFromCreated(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	updated, err := svc.Transition(ctx, ship.ID, "cancelled", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "cancelled" {
		t.Errorf("Status = %q, want cancelled", updated.Status)
	}
}

func TestTransition_ExceptionFromInTransit(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "in_transit")

	updated, err := svc.Transition(ctx, ship.ID, "exception", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "exception" {
		t.Errorf("Status = %q, want exception", updated.Status)
	}
}

func TestTransition_Invalid(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	_, err := svc.Transition(ctx, ship.ID, "received", model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid transition created→received, got nil")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("error = %v, want ErrInvalidTransition", err)
	}
}

func TestTransition_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.Transition(ctx, model.NewUUID(), "picking", model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// ShipmentAction
// =============================================================================

func TestShipmentAction_ReceiveBlocked(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	_, err := svc.ShipmentAction(ctx, ship.ID, "receive", model.NewUUID())
	if err == nil {
		t.Error("expected error for receive action, got nil")
	}
	if !strings.Contains(err.Error(), "签收回单") {
		t.Errorf("error = %v, want mention of receipt", err)
	}
}

func TestShipmentAction_UnknownAction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	_, err := svc.ShipmentAction(ctx, ship.ID, "bogus", model.NewUUID())
	if err == nil {
		t.Error("expected error for unknown action, got nil")
	}
}

func TestShipmentAction_Ship(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	updated, err := svc.ShipmentAction(ctx, ship.ID, "ship", model.NewUUID())
	if err != nil {
		t.Fatalf("ShipmentAction error: %v", err)
	}
	if updated.Status != "shipped" {
		t.Errorf("Status = %q, want shipped", updated.Status)
	}
}

// =============================================================================
// ConfirmDelivery / ConfirmDeliveryReceipt
// =============================================================================

func TestConfirmDelivery_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	receipt, err := svc.ConfirmDelivery(ctx, ship.ID, "张三", model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDelivery error: %v", err)
	}
	if receipt.SignerName != "张三" {
		t.Errorf("SignerName = %q, want 张三", receipt.SignerName)
	}
	if receipt.Status != "signed" {
		t.Errorf("Status = %q, want signed", receipt.Status)
	}
	if receipt.SignMethod != "manual" {
		t.Errorf("SignMethod = %q, want manual", receipt.SignMethod)
	}
	if receipt.CargoCondition != "intact" {
		t.Errorf("CargoCondition = %q, want intact", receipt.CargoCondition)
	}

	// Shipment should be updated to received
	got, _ := svc.GetShipment(ctx, ship.ID)
	if got.Status != "received" {
		t.Errorf("shipment Status = %q, want received", got.Status)
	}
}

func TestConfirmDeliveryReceipt_EmptySigner(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	_, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "",
		UserID:     model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for empty signer, got nil")
	}
}

func TestConfirmDeliveryReceipt_WrongShipmentStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "created")

	_, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "李四",
		UserID:     model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for created status, got nil")
	}
}

func TestConfirmDeliveryReceipt_DuplicateReceipt(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	createReceiptDirectly(t, db, ship.ID, "signed")

	_, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "王五",
		UserID:     model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for duplicate receipt, got nil")
	}
	if !strings.Contains(err.Error(), "已存在") {
		t.Errorf("error = %v, want mention of existing receipt", err)
	}
}

func TestConfirmDeliveryReceipt_ExceptionStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	receipt, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName:        "赵六",
		CargoCondition:    "damaged",
		ExceptionQuantity: 5,
		ExceptionReason:   "包装破损",
		UserID:            model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
	if receipt.Status != "exception" {
		t.Errorf("Status = %q, want exception", receipt.Status)
	}
}

func TestConfirmDeliveryReceipt_ShortageStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	receipt, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName:     "钱七",
		CargoCondition: "shortage",
		UserID:         model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
	if receipt.Status != "exception" {
		t.Errorf("Status = %q, want exception (shortage)", receipt.Status)
	}
}

func TestConfirmDeliveryReceipt_WithProofURL(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	receipt, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "孙八",
		ProofURL:   "https://example.com/proof.pdf",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
	if receipt.Status != "signed" {
		t.Errorf("Status = %q, want signed", receipt.Status)
	}

	// Verify proof URL is saved on shipment
	got, _ := svc.GetShipment(ctx, ship.ID)
	if got.DeliveryProofURL != "https://example.com/proof.pdf" {
		t.Errorf("DeliveryProofURL = %q, want proof URL", got.DeliveryProofURL)
	}
}

func TestConfirmDeliveryReceipt_WithSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-CDR", "客户CDR")
	so := createSalesOrderDirectly(t, db, cust.ID, "shipped")
	ship := createShipmentDirectly(t, db, "delivered")
	ship.SalesOrderID = &so.ID
	ship.CorrelationID = so.CorrelationID
	db.Save(&ship)

	receipt, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "周九",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
	if receipt.SalesOrderID == nil || *receipt.SalesOrderID != so.ID {
		t.Errorf("SalesOrderID should be set from shipment")
	}
	if receipt.CustomerID == nil || *receipt.CustomerID != cust.ID {
		t.Errorf("CustomerID should be set from shipment's sales order")
	}
}

func TestConfirmDeliveryReceipt_InTransitShipment(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "in_transit")

	_, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "吴十",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
}

func TestConfirmDeliveryReceipt_ShippedShipment(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "shipped")

	_, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "郑十一",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
}

func TestConfirmDeliveryReceipt_DefaultSignMethod(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")

	receipt, err := svc.ConfirmDeliveryReceipt(ctx, ship.ID, ConfirmDeliveryReceiptInput{
		SignerName: "测试",
		SignMethod: "",
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ConfirmDeliveryReceipt error: %v", err)
	}
	if receipt.SignMethod != "manual" {
		t.Errorf("SignMethod = %q, want manual (default)", receipt.SignMethod)
	}
}

// =============================================================================
// ListDeliveryReceipts
// =============================================================================

func TestListDeliveryReceipts_NilCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	createReceiptDirectly(t, db, ship.ID, "signed")
	createReceiptDirectly(t, db, ship.ID, "voided")

	result, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListDeliveryReceipts_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	createReceiptDirectly(t, db, ship.ID, "signed")

	result, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Cache hit
	result2, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListDeliveryReceipts_StatusFilter(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	createReceiptDirectly(t, db, ship.ID, "signed")
	createReceiptDirectly(t, db, ship.ID, "voided")

	result, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10, Status: "signed"})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (signed only)", result.Total)
	}
}

func TestListDeliveryReceipts_Search(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	ship.ShipmentNo = "SH-SEARCH-001"
	db.Save(&ship)
	r := createReceiptDirectly(t, db, ship.ID, "signed")
	r.SignerName = "搜索测试人"
	db.Save(&r)

	// Search by signer name
	result, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10, Search: "搜索"})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (search match)", result.Total)
	}
}

func TestListDeliveryReceipts_BatchScope(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	batchID := model.NewUUID()
	ship := createShipmentDirectly(t, db, "delivered")
	r := createReceiptDirectly(t, db, ship.ID, "signed")
	r.BatchID = &batchID
	db.Save(&r)
	// Another receipt without batch
	ship2 := createShipmentDirectly(t, db, "delivered")
	createReceiptDirectly(t, db, ship2.ID, "signed")

	result, err := svc.ListDeliveryReceipts(ctx, query.Page{Page: 1, PageSize: 10, BatchID: batchID.String()})
	if err != nil {
		t.Fatalf("ListDeliveryReceipts error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (batch scope)", result.Total)
	}
}

// =============================================================================
// GetDeliveryReceipt
// =============================================================================

func TestGetDeliveryReceipt_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	receipt := createReceiptDirectly(t, db, ship.ID, "signed")

	got, err := svc.GetDeliveryReceipt(ctx, receipt.ID)
	if err != nil {
		t.Fatalf("GetDeliveryReceipt error: %v", err)
	}
	if got.ID != receipt.ID {
		t.Errorf("ID mismatch")
	}
	if got.Shipment == nil {
		t.Error("Shipment should be preloaded")
	}
}

func TestGetDeliveryReceipt_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetDeliveryReceipt(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// VoidDeliveryReceipt
// =============================================================================

func TestVoidDeliveryReceipt_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	receipt := createReceiptDirectly(t, db, ship.ID, "signed")

	updated, err := svc.VoidDeliveryReceipt(ctx, receipt.ID, "客户拒收", model.NewUUID())
	if err != nil {
		t.Fatalf("VoidDeliveryReceipt error: %v", err)
	}
	if updated.Status != "voided" {
		t.Errorf("Status = %q, want voided", updated.Status)
	}
}

func TestVoidDeliveryReceipt_AlreadyVoided(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	ship := createShipmentDirectly(t, db, "delivered")
	receipt := createReceiptDirectly(t, db, ship.ID, "voided")

	updated, err := svc.VoidDeliveryReceipt(ctx, receipt.ID, "再次作废", model.NewUUID())
	if err != nil {
		t.Fatalf("VoidDeliveryReceipt error: %v", err)
	}
	if updated.Status != "voided" {
		t.Errorf("Status = %q, want voided (idempotent)", updated.Status)
	}
}

func TestVoidDeliveryReceipt_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.VoidDeliveryReceipt(ctx, model.NewUUID(), "test", model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Customer CRUD
// =============================================================================

func TestListCustomers_NilCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedCustomer(t, db, "C-LC1", "客户甲")
	seedCustomer(t, db, "C-LC2", "客户乙")

	result, err := svc.ListCustomers(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListCustomers error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListCustomers_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	seedCustomer(t, db, "C-LC3", "缓存客户")

	result, err := svc.ListCustomers(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListCustomers error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Cache hit
	result2, err := svc.ListCustomers(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListCustomers cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListCustomers_Search(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedCustomer(t, db, "C-S1", "特殊客户")
	seedCustomer(t, db, "C-S2", "普通客户")

	result, err := svc.ListCustomers(ctx, query.Page{Page: 1, PageSize: 10, Search: "特殊"})
	if err != nil {
		t.Fatalf("ListCustomers error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (search match)", result.Total)
	}
}

func TestCreateCustomer_AutoID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	c := &model.Customer{Code: "C-CC", Name: "创建客户"}
	err := svc.CreateCustomer(ctx, c)
	if err != nil {
		t.Fatalf("CreateCustomer error: %v", err)
	}
	if c.ID.IsEmpty() {
		t.Error("ID should be auto-generated")
	}
}

func TestCreateCustomer_PresetID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	presetID := model.NewUUID()
	c := &model.Customer{ID: presetID, Code: "C-PI", Name: "预设ID客户"}
	err := svc.CreateCustomer(ctx, c)
	if err != nil {
		t.Fatalf("CreateCustomer error: %v", err)
	}
	if c.ID != presetID {
		t.Errorf("ID = %q, want %q (preset)", c.ID, presetID)
	}
}

func TestGetCustomer_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-GC", "查询客户")

	got, err := svc.GetCustomer(ctx, cust.ID)
	if err != nil {
		t.Fatalf("GetCustomer error: %v", err)
	}
	if got.Name != cust.Name {
		t.Errorf("Name = %q, want %q", got.Name, cust.Name)
	}
}

func TestGetCustomer_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetCustomer(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateCustomer_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-UC", "更新客户")

	updated, err := svc.UpdateCustomer(ctx, cust.ID, map[string]interface{}{
		"name":         "更新后名称",
		"contact_name": "联系人",
	})
	if err != nil {
		t.Fatalf("UpdateCustomer error: %v", err)
	}
	if updated.Name != "更新后名称" {
		t.Errorf("Name = %q, want 更新后名称", updated.Name)
	}
	if updated.ContactName != "联系人" {
		t.Errorf("ContactName = %q, want 联系人", updated.ContactName)
	}
}

func TestUpdateCustomer_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateCustomer(ctx, model.NewUUID(), map[string]interface{}{"name": "X"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteCustomer_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DC", "删除客户")
	userID := model.NewUUID()

	err := svc.DeleteCustomer(ctx, cust.ID, &userID)
	if err != nil {
		t.Fatalf("DeleteCustomer error: %v", err)
	}

	// Verify deleted
	_, err = svc.GetCustomer(ctx, cust.ID)
	if err != ErrNotFound {
		t.Errorf("after delete, error = %v, want ErrNotFound", err)
	}
}

func TestDeleteCustomer_ActiveSalesOrders(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DC2", "有订单客户")
	createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	err := svc.DeleteCustomer(ctx, cust.ID, nil)
	if err == nil {
		t.Error("expected error for customer with active orders, got nil")
	}
	if !strings.Contains(err.Error(), "销售订单") {
		t.Errorf("error = %v, want mention of sales orders", err)
	}
}

func TestDeleteCustomer_InvoiceRefs(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DC3", "有发票客户")
	custID := cust.ID
	db.Create(&model.Invoice{
		ID:            model.NewUUID(),
		InvoiceNo:     "INV-TEST-001",
		InvoiceType:   "sales",
		InvoiceKind:   "digital_normal",
		ReferenceType: "manual",
		TotalAmount:   100,
		CustomerID:    &custID,
		Status:        "draft",
	})

	err := svc.DeleteCustomer(ctx, cust.ID, nil)
	if err == nil {
		t.Error("expected error for customer with invoices, got nil")
	}
	if !strings.Contains(err.Error(), "发票") {
		t.Errorf("error = %v, want mention of invoices", err)
	}
}

func TestDeleteCustomer_CashReceiptRefs(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DC4", "有收款客户")
	custID := cust.ID
	db.Create(&model.CashReceipt{
		ID:              model.NewUUID(),
		ReceiptNo:       "CR-TEST-001",
		Direction:       model.CashReceivable,
		FundType:        model.FundGoods,
		CounterpartyID:  &custID,
		CounterpartyName: "测试",
		Amount:           100,
		ReceiptDate:      "2024-01-01",
		Status:           model.CashDraft,
	})

	err := svc.DeleteCustomer(ctx, cust.ID, nil)
	if err == nil {
		t.Error("expected error for customer with cash receipts, got nil")
	}
	if !strings.Contains(err.Error(), "收款") {
		t.Errorf("error = %v, want mention of cash receipts", err)
	}
}

func TestDeleteCustomer_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteCustomer(ctx, model.NewUUID(), nil)
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// SalesOrder CRUD
// =============================================================================

func TestCreateSalesOrder_Basic(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-SO1", "客户SO1")
	prod := seedProduct(t, db, "P-SO1", "产品SO1")

	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		Items: []struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{
			{ProductID: prod.ID, Quantity: 10, UnitPrice: 50},
			{ProductID: prod.ID, Quantity: 5, UnitPrice: 100},
		},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}
	if order.Status != "draft" {
		t.Errorf("Status = %q, want draft", order.Status)
	}
	if order.TotalAmount != 1000 {
		t.Errorf("TotalAmount = %v, want 1000", order.TotalAmount)
	}
	if order.SalesOrderNo == "" {
		t.Error("SalesOrderNo should be generated")
	}
	if !strings.HasPrefix(order.SalesOrderNo, "SO") {
		t.Errorf("SalesOrderNo = %q, want prefix SO", order.SalesOrderNo)
	}
	if order.CorrelationID.IsEmpty() {
		t.Error("CorrelationID should be auto-generated")
	}
	if len(order.Items) != 2 {
		t.Errorf("Items count = %d, want 2", len(order.Items))
	}
	if order.Customer == nil {
		t.Error("Customer should be preloaded")
	}
}

func TestCreateSalesOrder_WithCorrelationID(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-SO2", "客户SO2")
	corr := model.NewUUID()

	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID:    cust.ID,
		CorrelationID: &corr,
		UserID:        model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}
	if order.CorrelationID != corr {
		t.Errorf("CorrelationID = %q, want %q", order.CorrelationID, corr)
	}
}

func TestCreateSalesOrder_WithProjectID(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-SO3", "客户SO3")
	corr := model.NewUUID()
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-SO",
		Name:              "测试项目",
		RootCorrelationID: corr,
	}
	db.Create(&proj)

	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		ProjectID:  &proj.ID,
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}
	if order.CorrelationID != corr {
		t.Errorf("CorrelationID = %q, want %q (from project)", order.CorrelationID, corr)
	}
	if order.ProjectID == nil || *order.ProjectID != proj.ID {
		t.Errorf("ProjectID mismatch")
	}
}

func TestCreateSalesOrder_WithBatchID(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-SO4", "客户SO4")
	corr := model.NewUUID()
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              "PROJ-SO2",
		Name:              "测试项目2",
		RootCorrelationID: corr,
	}
	db.Create(&proj)
	batch := model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         "LOT-SO",
		ProjectID:     proj.ID,
		CorrelationID: corr,
	}
	db.Create(&batch)

	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		BatchID:    &batch.ID,
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}
	if order.CorrelationID != corr {
		t.Errorf("CorrelationID = %q, want %q (from batch)", order.CorrelationID, corr)
	}
	if order.BatchID == nil || *order.BatchID != batch.ID {
		t.Errorf("BatchID mismatch")
	}
}

func TestCreateSalesOrder_EmptyItems(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-SO5", "客户SO5")

	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		Items:      []struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}
	if order.TotalAmount != 0 {
		t.Errorf("TotalAmount = %v, want 0 for empty items", order.TotalAmount)
	}
}

// =============================================================================
// ListSalesOrders
// =============================================================================

func TestListSalesOrders_NilCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-LSO", "客户LSO")
	createSalesOrderDirectly(t, db, cust.ID, "draft")
	createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	result, err := svc.ListSalesOrders(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListSalesOrders error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListSalesOrders_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-LSO2", "客户LSO2")
	createSalesOrderDirectly(t, db, cust.ID, "draft")

	result, err := svc.ListSalesOrders(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListSalesOrders error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Cache hit
	result2, err := svc.ListSalesOrders(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListSalesOrders cache hit error: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListSalesOrders_StatusFilter(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-LSO3", "客户LSO3")
	createSalesOrderDirectly(t, db, cust.ID, "draft")
	createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	result, err := svc.ListSalesOrders(ctx, query.Page{Page: 1, PageSize: 10, Status: "draft"})
	if err != nil {
		t.Fatalf("ListSalesOrders error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1 (draft only)", result.Total)
	}
}

// =============================================================================
// GetSalesOrder / UpdateSalesOrder / DeleteSalesOrder
// =============================================================================

func TestGetSalesOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-GSO", "客户GSO")
	prod := seedProduct(t, db, "P-GSO", "产品GSO")

	created, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		Items: []struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{{ProductID: prod.ID, Quantity: 3, UnitPrice: 20}},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}

	got, err := svc.GetSalesOrder(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetSalesOrder error: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID mismatch")
	}
	if got.Customer == nil {
		t.Error("Customer should be preloaded")
	}
	if len(got.Items) != 1 {
		t.Errorf("Items count = %d, want 1", len(got.Items))
	}
	if got.Items[0].Product == nil {
		t.Error("Product should be preloaded")
	}
}

func TestGetSalesOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetSalesOrder(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateSalesOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-USO", "客户USO")
	prod := seedProduct(t, db, "P-USO", "产品USO")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	updated, err := svc.UpdateSalesOrder(ctx, so.ID, UpdateSalesOrderInput{
		Remark: "更新备注",
		Items: []struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{{ProductID: prod.ID, Quantity: 5, UnitPrice: 30}},
	})
	if err != nil {
		t.Fatalf("UpdateSalesOrder error: %v", err)
	}
	if updated.Remark != "更新备注" {
		t.Errorf("Remark = %q, want 更新备注", updated.Remark)
	}
	if updated.TotalAmount != 150 {
		t.Errorf("TotalAmount = %v, want 150", updated.TotalAmount)
	}
	if len(updated.Items) != 1 {
		t.Errorf("Items count = %d, want 1", len(updated.Items))
	}
}

func TestUpdateSalesOrder_NotDraft(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-USO2", "客户USO2")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	_, err := svc.UpdateSalesOrder(ctx, so.ID, UpdateSalesOrderInput{Remark: "X"})
	if err == nil {
		t.Error("expected error for non-draft update, got nil")
	}
}

func TestUpdateSalesOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateSalesOrder(ctx, model.NewUUID(), UpdateSalesOrderInput{Remark: "X"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteSalesOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DSO", "客户DSO")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	err := svc.DeleteSalesOrder(ctx, so.ID)
	if err != nil {
		t.Fatalf("DeleteSalesOrder error: %v", err)
	}

	_, err = svc.GetSalesOrder(ctx, so.ID)
	if err != ErrNotFound {
		t.Errorf("after delete, error = %v, want ErrNotFound", err)
	}
}

func TestDeleteSalesOrder_NotDraft(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-DSO2", "客户DSO2")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	err := svc.DeleteSalesOrder(ctx, so.ID)
	if err == nil {
		t.Error("expected error for non-draft delete, got nil")
	}
}

func TestDeleteSalesOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteSalesOrder(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// TransitionSalesOrder
// =============================================================================

func TestTransitionSalesOrder_Confirm(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO", "客户TSO")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	updated, err := svc.TransitionSalesOrder(ctx, so.ID, "confirm", model.NewUUID())
	if err != nil {
		t.Fatalf("TransitionSalesOrder error: %v", err)
	}
	if updated.Status != "confirmed" {
		t.Errorf("Status = %q, want confirmed", updated.Status)
	}
}

func TestTransitionSalesOrder_Ship(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO2", "客户TSO2")
	so := createSalesOrderDirectly(t, db, cust.ID, "confirmed")

	updated, err := svc.TransitionSalesOrder(ctx, so.ID, "ship", model.NewUUID())
	if err != nil {
		t.Fatalf("TransitionSalesOrder error: %v", err)
	}
	if updated.Status != "shipped" {
		t.Errorf("Status = %q, want shipped", updated.Status)
	}
}

func TestTransitionSalesOrder_Close(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO3", "客户TSO3")
	so := createSalesOrderDirectly(t, db, cust.ID, "shipped")

	updated, err := svc.TransitionSalesOrder(ctx, so.ID, "close", model.NewUUID())
	if err != nil {
		t.Fatalf("TransitionSalesOrder error: %v", err)
	}
	if updated.Status != "closed" {
		t.Errorf("Status = %q, want closed", updated.Status)
	}
}

func TestTransitionSalesOrder_Cancel(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO4", "客户TSO4")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	updated, err := svc.TransitionSalesOrder(ctx, so.ID, "cancel", model.NewUUID())
	if err != nil {
		t.Fatalf("TransitionSalesOrder error: %v", err)
	}
	if updated.Status != "cancelled" {
		t.Errorf("Status = %q, want cancelled", updated.Status)
	}
}

func TestTransitionSalesOrder_InvalidAction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO5", "客户TSO5")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	_, err := svc.TransitionSalesOrder(ctx, so.ID, "bogus", model.NewUUID())
	if err == nil {
		t.Error("expected error for unknown action, got nil")
	}
}

func TestTransitionSalesOrder_InvalidTransition(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO6", "客户TSO6")
	so := createSalesOrderDirectly(t, db, cust.ID, "draft")

	// draft → ship is not valid (must go draft → confirmed first)
	_, err := svc.TransitionSalesOrder(ctx, so.ID, "ship", model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid transition draft→shipped, got nil")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("error = %v, want ErrInvalidTransition", err)
	}
}

func TestTransitionSalesOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.TransitionSalesOrder(ctx, model.NewUUID(), "confirm", model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestTransitionSalesOrder_WithContractService(t *testing.T) {
	svc, db := newTestServiceWithContract(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "C-TSO7", "客户TSO7")
	prod := seedProduct(t, db, "P-TSO7", "产品TSO7")

	// Create a sales order with items so EnsureFromSalesOrder has data to work with
	order, err := svc.CreateSalesOrder(ctx, CreateSalesOrderInput{
		CustomerID: cust.ID,
		Items: []struct {
			ProductID model.ID
			Quantity  int
			UnitPrice float64
		}{{ProductID: prod.ID, Quantity: 2, UnitPrice: 100}},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateSalesOrder error: %v", err)
	}

	// Transition to confirmed should trigger EnsureFromSalesOrder (error ignored)
	updated, err := svc.TransitionSalesOrder(ctx, order.ID, "confirm", model.NewUUID())
	if err != nil {
		t.Fatalf("TransitionSalesOrder error: %v", err)
	}
	if updated.Status != "confirmed" {
		t.Errorf("Status = %q, want confirmed", updated.Status)
	}
}

// =============================================================================
// invalidateLogisticsCache (with cache)
// =============================================================================

func TestInvalidateLogisticsCache_WithCache(t *testing.T) {
	svc, db := newTestServiceWithCache(t)
	ctx := context.Background()
	// Populate cache by listing shipments
	createShipmentDirectly(t, db, "created")
	result, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("initial Total = %d, want 1", result.Total)
	}

	// Create a new shipment via service (triggers invalidateLogisticsCache)
	_, err = svc.CreateShipment(ctx, CreateShipmentInput{
		Carrier: "Test",
		UserID:  model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateShipment error: %v", err)
	}

	// Next list should reflect new data (shipments cache was invalidated)
	result2, err := svc.ListShipments(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListShipments error: %v", err)
	}
	if result2.Total != 2 {
		t.Errorf("Total = %d, want 2 (after cache invalidation)", result2.Total)
	}
}

// =============================================================================
// canTransition (direct unit test of fallback function)
// =============================================================================

func TestCanTransition_Function(t *testing.T) {
	tests := []struct {
		from, to string
		want     bool
	}{
		{"created", "picking", true},
		{"created", "shipped", true},
		{"created", "cancelled", true},
		{"picking", "shipped", true},
		{"shipped", "in_transit", true},
		{"shipped", "delivered", true},
		{"in_transit", "delivered", true},
		{"in_transit", "exception", true},
		{"delivered", "received", true},
		{"received", "closed", true},
		{"exception", "in_transit", true},
		{"exception", "delivered", true},
		{"exception", "cancelled", true},
		{"created", "received", false},
		{"closed", "shipped", false},
		{"unknown", "created", false},
	}
	for _, tt := range tests {
		got := canTransition(tt.from, tt.to)
		if got != tt.want {
			t.Errorf("canTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

// Ensure time import is used in case future helpers need it.
var _ = time.Now
