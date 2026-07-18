package purchase

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	// trace is nil because purchase.Service calls trace.Record inside a transaction
	// via s.db (not tx), which causes "database table is locked" under sqlite.
	// trace is optional — the service checks s.trace != nil before calling.
	return NewService(db, nil, nil, nil, nil), db
}

// =============================================================================
// Supplier CRUD 测试
// =============================================================================

func TestCreateSupplier_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	sup := &model.Supplier{
		ID:   model.NewUUID(),
		Code: "SUP-001",
		Name: "测试供应商",
	}
	err := svc.CreateSupplier(ctx, sup)
	if err != nil {
		t.Fatalf("CreateSupplier error: %v", err)
	}

	var found model.Supplier
	if err := db.First(&found, "id = ?", sup.ID).Error; err != nil {
		t.Fatalf("query supplier: %v", err)
	}
	if found.Code != "SUP-001" {
		t.Errorf("Code = %q, want %q", found.Code, "SUP-001")
	}
	if found.Name != "测试供应商" {
		t.Errorf("Name = %q, want %q", found.Name, "测试供应商")
	}
}

func TestCreateSupplier_AutoID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	sup := &model.Supplier{Code: "SUP-002", Name: "供应商2"}
	err := svc.CreateSupplier(ctx, sup)
	if err != nil {
		t.Fatalf("CreateSupplier error: %v", err)
	}
	if sup.ID.IsEmpty() {
		t.Error("ID should be auto-generated")
	}
}

func TestGetSupplier_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	sup := &model.Supplier{Code: "SUP-003", Name: "供应商3"}
	svc.CreateSupplier(ctx, sup)

	found, err := svc.GetSupplier(ctx, sup.ID)
	if err != nil {
		t.Fatalf("GetSupplier error: %v", err)
	}
	if found.Code != "SUP-003" {
		t.Errorf("Code = %q, want %q", found.Code, "SUP-003")
	}
}

func TestGetSupplier_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetSupplier(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListSuppliers_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		svc.CreateSupplier(ctx, &model.Supplier{
			Code: "SUP-LIST-" + string(rune('A'+i)),
			Name: "供应商" + string(rune('A'+i)),
		})
	}

	result, err := svc.ListSuppliers(ctx, PageQuery{Page: 1, PageSize: 3})
	if err != nil {
		t.Fatalf("ListSuppliers error: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 3 {
		t.Errorf("Items count = %d, want 3", len(result.Items))
	}
	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize != 3 {
		t.Errorf("PageSize = %d, want 3", result.PageSize)
	}
}

func TestListSuppliers_Search(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	svc.CreateSupplier(ctx, &model.Supplier{Code: "SUP-S1", Name: "Alpha供应商"})
	svc.CreateSupplier(ctx, &model.Supplier{Code: "SUP-S2", Name: "Beta供应商"})

	result, err := svc.ListSuppliers(ctx, PageQuery{Page: 1, PageSize: 20, Search: "Alpha"})
	if err != nil {
		t.Fatalf("ListSuppliers error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 {
		t.Fatalf("Items = %d, want 1", len(result.Items))
	}
	if result.Items[0].Name != "Alpha供应商" {
		t.Errorf("Name = %q, want %q", result.Items[0].Name, "Alpha供应商")
	}
}

func TestListSuppliers_DefaultPagination(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	svc.CreateSupplier(ctx, &model.Supplier{Code: "SUP-D1", Name: "供应商D1"})

	result, err := svc.ListSuppliers(ctx, PageQuery{})
	if err != nil {
		t.Fatalf("ListSuppliers error: %v", err)
	}
	if result.Page != 1 {
		t.Errorf("default Page = %d, want 1", result.Page)
	}
	if result.PageSize != 20 {
		t.Errorf("default PageSize = %d, want 20", result.PageSize)
	}
}

func TestUpdateSupplier_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	sup := &model.Supplier{Code: "SUP-UPD", Name: "原名称"}
	svc.CreateSupplier(ctx, sup)

	updated, err := svc.UpdateSupplier(ctx, sup.ID, map[string]interface{}{
		"name": "新名称",
		"code": "SUP-UPD-2",
	})
	if err != nil {
		t.Fatalf("UpdateSupplier error: %v", err)
	}
	if updated.Name != "新名称" {
		t.Errorf("Name = %q, want %q", updated.Name, "新名称")
	}
	if updated.Code != "SUP-UPD-2" {
		t.Errorf("Code = %q, want %q", updated.Code, "SUP-UPD-2")
	}
}

func TestUpdateSupplier_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateSupplier(ctx, model.NewUUID(), map[string]interface{}{"name": "test"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteSupplier_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	sup := &model.Supplier{Code: "SUP-DEL", Name: "删除测试"}
	svc.CreateSupplier(ctx, sup)

	err := svc.DeleteSupplier(ctx, sup.ID)
	if err != nil {
		t.Fatalf("DeleteSupplier error: %v", err)
	}

	var count int64
	db.Model(&model.Supplier{}).Count(&count)
	if count != 0 {
		t.Errorf("supplier count = %d, want 0", count)
	}
}

func TestDeleteSupplier_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteSupplier(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Material CRUD 测试
// =============================================================================

func TestCreateMaterial_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	m := &model.Material{
		Code: "MAT-001",
		Name: "钢材",
		Unit: "kg",
	}
	err := svc.CreateMaterial(ctx, m)
	if err != nil {
		t.Fatalf("CreateMaterial error: %v", err)
	}

	var found model.Material
	if err := db.First(&found, "id = ?", m.ID).Error; err != nil {
		t.Fatalf("query material: %v", err)
	}
	if found.Code != "MAT-001" {
		t.Errorf("Code = %q, want %q", found.Code, "MAT-001")
	}
	if found.Unit != "kg" {
		t.Errorf("Unit = %q, want %q", found.Unit, "kg")
	}
}

func TestCreateMaterial_MissingCode(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.CreateMaterial(ctx, &model.Material{Name: "无编码"})
	if err == nil {
		t.Error("expected error for missing code")
	}
}

func TestCreateMaterial_MissingName(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.CreateMaterial(ctx, &model.Material{Code: "MAT-X"})
	if err == nil {
		t.Error("expected error for missing name")
	}
}

func TestCreateMaterial_DefaultUnit(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	m := &model.Material{Code: "MAT-UNIT", Name: "默认单位"}
	err := svc.CreateMaterial(ctx, m)
	if err != nil {
		t.Fatalf("CreateMaterial error: %v", err)
	}
	if m.Unit != "pcs" {
		t.Errorf("Unit = %q, want %q", m.Unit, "pcs")
	}
}

func TestGetMaterial_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	m := &model.Material{Code: "MAT-GET", Name: "查询测试"}
	svc.CreateMaterial(ctx, m)

	found, err := svc.GetMaterial(ctx, m.ID)
	if err != nil {
		t.Fatalf("GetMaterial error: %v", err)
	}
	if found.Code != "MAT-GET" {
		t.Errorf("Code = %q, want %q", found.Code, "MAT-GET")
	}
}

func TestGetMaterial_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetMaterial(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListMaterials_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		svc.CreateMaterial(ctx, &model.Material{
			Code: "MAT-L" + string(rune('A'+i)),
			Name: "材料" + string(rune('A'+i)),
		})
	}

	result, err := svc.ListMaterials(ctx, PageQuery{Page: 1, PageSize: 3})
	if err != nil {
		t.Fatalf("ListMaterials error: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 3 {
		t.Errorf("Items count = %d, want 3", len(result.Items))
	}
}

func TestListMaterials_Search(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	svc.CreateMaterial(ctx, &model.Material{Code: "MAT-SR1", Name: "铝材"})
	svc.CreateMaterial(ctx, &model.Material{Code: "MAT-SR2", Name: "钢材"})

	result, err := svc.ListMaterials(ctx, PageQuery{Page: 1, PageSize: 20, Search: "铝"})
	if err != nil {
		t.Fatalf("ListMaterials error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestUpdateMaterial_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	m := &model.Material{Code: "MAT-UPD", Name: "原名称"}
	svc.CreateMaterial(ctx, m)

	updated, err := svc.UpdateMaterial(ctx, m.ID, map[string]interface{}{
		"name": "新名称",
		"unit": "m",
	})
	if err != nil {
		t.Fatalf("UpdateMaterial error: %v", err)
	}
	if updated.Name != "新名称" {
		t.Errorf("Name = %q, want %q", updated.Name, "新名称")
	}
	if updated.Unit != "m" {
		t.Errorf("Unit = %q, want %q", updated.Unit, "m")
	}
}

func TestUpdateMaterial_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateMaterial(ctx, model.NewUUID(), map[string]interface{}{"name": "x"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteMaterial_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	m := &model.Material{Code: "MAT-DEL", Name: "删除测试"}
	svc.CreateMaterial(ctx, m)

	err := svc.DeleteMaterial(ctx, m.ID)
	if err != nil {
		t.Fatalf("DeleteMaterial error: %v", err)
	}

	var count int64
	db.Model(&model.Material{}).Count(&count)
	if count != 0 {
		t.Errorf("material count = %d, want 0", count)
	}
}

func TestDeleteMaterial_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteMaterial(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Order 测试
// =============================================================================

func createTestOrder(t *testing.T, db *gorm.DB, status string) model.PurchaseOrder {
	t.Helper()
	uid := model.NewUUID().String()
	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-" + uid[:8], Name: "订单供应商"}
	if err := db.Create(&sup).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	mat := model.Material{ID: model.NewUUID(), Code: "MAT-" + uid[:8], Name: "订单物料", Unit: "pcs"}
	if err := db.Create(&mat).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	corrID := model.NewUUID()
	order := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-" + uid[:8],
		SupplierID:      sup.ID,
		CorrelationID:   corrID,
		Status:          status,
		OrderDate:       time.Now(),
		TotalAmount:     1000.0,
		Currency:        "CNY",
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}
	item := model.PurchaseOrderItem{
		ID:         model.NewUUID(),
		OrderID:    order.ID,
		MaterialID: mat.ID,
		Quantity:   10,
		UnitPrice:  100,
		Amount:     1000,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item: %v", err)
	}
	return order
}

func TestGetOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	found, err := svc.GetOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("GetOrder error: %v", err)
	}
	if found.PurchaseOrderNo != order.PurchaseOrderNo {
		t.Errorf("PurchaseOrderNo = %q, want %q", found.PurchaseOrderNo, order.PurchaseOrderNo)
	}
	if found.SupplierID != order.SupplierID {
		t.Errorf("SupplierID mismatch")
	}
	if len(found.Items) != 1 {
		t.Errorf("Items count = %d, want 1", len(found.Items))
	}
}

func TestGetOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetOrder(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListOrders_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	createTestOrder(t, db, "draft")
	createTestOrder(t, db, "approved")

	result, err := svc.ListOrders(ctx, PageQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListOrders error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListOrders_FilterByStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	createTestOrder(t, db, "draft")
	createTestOrder(t, db, "approved")

	result, err := svc.ListOrders(ctx, PageQuery{Page: 1, PageSize: 20, Status: "approved"})
	if err != nil {
		t.Fatalf("ListOrders error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].Status != "approved" {
		t.Errorf("Status = %q, want %q", result.Items[0].Status, "approved")
	}
}

func TestUpdateOrder_DraftSuccess(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")
	expected := time.Now().Add(48 * time.Hour)

	updated, err := svc.UpdateOrder(ctx, order.ID, UpdateOrderInput{
		Remark:       "更新备注",
		ExpectedDate: &expected,
	})
	if err != nil {
		t.Fatalf("UpdateOrder error: %v", err)
	}
	if updated.Remark != "更新备注" {
		t.Errorf("Remark = %q, want %q", updated.Remark, "更新备注")
	}
}

func TestUpdateOrder_InvalidState(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "approved")

	_, err := svc.UpdateOrder(ctx, order.ID, UpdateOrderInput{Remark: "test"})
	if err != ErrInvalidState {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestUpdateOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateOrder(ctx, model.NewUUID(), UpdateOrderInput{Remark: "test"})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestReviseOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "approved")

	updated, err := svc.ReviseOrder(ctx, order.ID, "需要修改")
	if err != nil {
		t.Fatalf("ReviseOrder error: %v", err)
	}
	if updated.Status != "draft" {
		t.Errorf("Status = %q, want %q", updated.Status, "draft")
	}
}

func TestReviseOrder_InvalidState(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	_, err := svc.ReviseOrder(ctx, order.ID, "test")
	if err != ErrInvalidState {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestReviseOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.ReviseOrder(ctx, model.NewUUID(), "test")
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteOrder_DraftSuccess(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	err := svc.DeleteOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("DeleteOrder error: %v", err)
	}

	var count int64
	db.Model(&model.PurchaseOrder{}).Count(&count)
	if count != 0 {
		t.Errorf("order count = %d, want 0", count)
	}
}

func TestDeleteOrder_InvalidState(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "approved")

	err := svc.DeleteOrder(ctx, order.ID)
	if err != ErrInvalidState {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestDeleteOrder_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteOrder(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetTrace_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	traceSvc := trace.NewService(db)
	svc := NewService(db, traceSvc, nil, nil, nil)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")

	traceSvc.Record(ctx, trace.RecordInput{
		EventType:     "PURCHASE_CREATED",
		AggregateType: "purchase_order",
		AggregateID:   order.ID,
		CorrelationID: &order.CorrelationID,
		EventData:     "test",
	})

	events, err := svc.GetTrace(ctx, order.ID)
	if err != nil {
		t.Fatalf("GetTrace error: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("events count = %d, want 1", len(events))
	}
}

func TestGetTrace_OrderNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetTrace(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateOrder_WithItems(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	order := createTestOrder(t, db, "draft")
	mat2 := model.Material{ID: model.NewUUID(), Code: "MAT-2", Name: "材料2", Unit: "pcs"}
	db.Create(&mat2)

	updated, err := svc.UpdateOrder(ctx, order.ID, UpdateOrderInput{
		Remark: "替换明细",
		Items: []CreateOrderItemInput{
			{MaterialID: mat2.ID, Quantity: 5, UnitPrice: 200, LotNo: "LOT-2"},
		},
	})
	if err != nil {
		t.Fatalf("UpdateOrder with items error: %v", err)
	}
	if len(updated.Items) != 1 {
		t.Fatalf("Items count = %d, want 1", len(updated.Items))
	}
	if updated.Items[0].MaterialID != mat2.ID {
		t.Errorf("MaterialID = %q, want %q", updated.Items[0].MaterialID, mat2.ID)
	}
	if updated.TotalAmount != 1000.0 {
		t.Errorf("TotalAmount = %v, want 1000", updated.TotalAmount)
	}
}
