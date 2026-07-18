package references

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) (*Service) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db)
}

func TestMaterialReferences_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.MaterialReferences(ctx, model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent material, got nil")
	}
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestMaterialReferences_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	mat := model.Material{ID: model.NewUUID(), Code: "MAT-REF", Name: "引用测试物料", Unit: "kg"}
	if err := db.Create(&mat).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}

	refs, err := svc.MaterialReferences(ctx, mat.ID)
	if err != nil {
		t.Fatalf("MaterialReferences error: %v", err)
	}
	if refs.Material.ID != mat.ID {
		t.Errorf("material ID = %v, want %v", refs.Material.ID, mat.ID)
	}
	if len(refs.PurchaseOrders) != 0 {
		t.Errorf("expected 0 purchase orders, got %d", len(refs.PurchaseOrders))
	}
}

func TestMaterialReferences_WithPurchaseOrder(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	mat := model.Material{ID: model.NewUUID(), Code: "MAT-PO", Name: "采购物料", Unit: "kg"}
	db.Create(&mat)
	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-REF", Name: "供应商"}
	db.Create(&sup)

	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-REF-001",
		SupplierID:      sup.ID,
		CorrelationID:   model.NewUUID(),
		Status:          "draft",
	}
	db.Create(&po)
	db.Create(&model.PurchaseOrderItem{
		ID:         model.NewUUID(),
		OrderID:    po.ID,
		MaterialID: mat.ID,
		Quantity:   10,
		UnitPrice:  100,
		Amount:     1000,
	})

	refs, err := svc.MaterialReferences(ctx, mat.ID)
	if err != nil {
		t.Fatalf("MaterialReferences error: %v", err)
	}
	if len(refs.PurchaseOrders) != 1 {
		t.Errorf("purchase orders = %d, want 1", len(refs.PurchaseOrders))
	}
	if len(refs.PurchaseOrders) > 0 && refs.PurchaseOrders[0].DocNo != "PO-REF-001" {
		t.Errorf("po doc_no = %q, want %q", refs.PurchaseOrders[0].DocNo, "PO-REF-001")
	}
}

func TestMaterialReferences_WithInventory(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	mat := model.Material{ID: model.NewUUID(), Code: "MAT-INV", Name: "库存物料", Unit: "kg"}
	db.Create(&mat)
	wh := model.Warehouse{ID: model.NewUUID(), Code: "WH-REF", Name: "仓库", Type: "raw"}
	db.Create(&wh)
	db.Create(&model.Inventory{
		ID:          model.NewUUID(),
		MaterialID:  mat.ID,
		WarehouseID: wh.ID,
		LotNo:       "LOT-INV",
		Quantity:    50,
	})

	refs, err := svc.MaterialReferences(ctx, mat.ID)
	if err != nil {
		t.Fatalf("MaterialReferences error: %v", err)
	}
	if len(refs.Inventory) != 1 {
		t.Errorf("inventory = %d, want 1", len(refs.Inventory))
	}
}

func TestSupplierReferences_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.SupplierReferences(ctx, model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent supplier, got nil")
	}
}

func TestSupplierReferences_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-REF2", Name: "供应商引用测试"}
	db.Create(&sup)

	refs, err := svc.SupplierReferences(ctx, sup.ID)
	if err != nil {
		t.Fatalf("SupplierReferences error: %v", err)
	}
	if refs.Supplier.ID != sup.ID {
		t.Errorf("supplier ID mismatch")
	}
	if len(refs.PurchaseOrders) != 0 {
		t.Errorf("expected 0 purchase orders, got %d", len(refs.PurchaseOrders))
	}
}

func TestSupplierReferences_WithPurchaseOrders(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	sup := model.Supplier{ID: model.NewUUID(), Code: "SUP-PO", Name: "有订单的供应商"}
	db.Create(&sup)

	for i := 0; i < 3; i++ {
		db.Create(&model.PurchaseOrder{
			ID:              model.NewUUID(),
			PurchaseOrderNo: "PO-SUP-" + string(rune('A'+i)),
			SupplierID:      sup.ID,
			CorrelationID:   model.NewUUID(),
			Status:          "draft",
		})
	}

	refs, err := svc.SupplierReferences(ctx, sup.ID)
	if err != nil {
		t.Fatalf("SupplierReferences error: %v", err)
	}
	if len(refs.PurchaseOrders) != 3 {
		t.Errorf("purchase orders = %d, want 3", len(refs.PurchaseOrders))
	}
}

func TestCustomerReferences_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.CustomerReferences(ctx, model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent customer, got nil")
	}
}

func TestCustomerReferences_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	cus := model.Customer{ID: model.NewUUID(), Code: "CUS-REF", Name: "客户引用测试"}
	db.Create(&cus)

	refs, err := svc.CustomerReferences(ctx, cus.ID)
	if err != nil {
		t.Fatalf("CustomerReferences error: %v", err)
	}
	if refs.Customer.ID != cus.ID {
		t.Errorf("customer ID mismatch")
	}
}

func TestCustomerReferences_WithSalesOrders(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	cus := model.Customer{ID: model.NewUUID(), Code: "CUS-SO", Name: "有订单的客户"}
	db.Create(&cus)

	db.Create(&model.SalesOrder{
		ID:            model.NewUUID(),
		SalesOrderNo:  "SO-CUS-001",
		CustomerID:    cus.ID,
		CorrelationID: model.NewUUID(),
		Status:        "draft",
	})

	refs, err := svc.CustomerReferences(ctx, cus.ID)
	if err != nil {
		t.Fatalf("CustomerReferences error: %v", err)
	}
	if len(refs.SalesOrders) != 1 {
		t.Errorf("sales orders = %d, want 1", len(refs.SalesOrders))
	}
}

func TestCustomerReferences_WithProjects(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	cusID := model.NewUUID()
	cus := model.Customer{ID: cusID, Code: "CUS-PRJ", Name: "有项目的客户"}
	db.Create(&cus)
	db.Create(&model.Project{
		ID:                model.NewUUID(),
		Code:              "PRJ-CUS",
		Name:              "客户项目",
		CustomerID:        &cusID,
		RootCorrelationID: model.NewUUID(),
	})

	refs, err := svc.CustomerReferences(ctx, cus.ID)
	if err != nil {
		t.Fatalf("CustomerReferences error: %v", err)
	}
	if len(refs.Projects) != 1 {
		t.Errorf("projects = %d, want 1", len(refs.Projects))
	}
}

func TestCustomerReferences_WithInvoices(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db)
	ctx := context.Background()

	cusID := model.NewUUID()
	cus := model.Customer{ID: cusID, Code: "CUS-INV-REF", Name: "有发票的客户"}
	db.Create(&cus)
	db.Create(&model.Invoice{
		ID:         model.NewUUID(),
		InvoiceNo:  "INV-CUS-001",
		CustomerID: &cusID,
		Status:     "draft",
	})

	refs, err := svc.CustomerReferences(ctx, cus.ID)
	if err != nil {
		t.Fatalf("CustomerReferences error: %v", err)
	}
	if len(refs.Invoices) != 1 {
		t.Errorf("invoices = %d, want 1", len(refs.Invoices))
	}
}
