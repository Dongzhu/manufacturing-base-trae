package linkage_test

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/linkage"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newSvc(t *testing.T) (*linkage.Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return linkage.NewService(db), db
}

func mkBatch(t *testing.T, db *gorm.DB, id model.ID, lotNo string, corrID model.ID, projectID model.ID) {
	t.Helper()
	if err := db.Create(&model.GoodsBatch{
		ID:            id,
		LotNo:         lotNo,
		ProjectID:     projectID,
		CorrelationID: corrID,
		Quantity:      10,
		Unit:          "个",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}
}

func mkProject(t *testing.T, db *gorm.DB, id model.ID, code, name, corrID string) {
	t.Helper()
	if err := db.Create(&model.Project{
		ID:                id,
		Code:              code,
		Name:              name,
		FlowLineID:        "standard",
		Status:            "active",
		CurrentStage:      "procurement",
		RootCorrelationID: model.ID(corrID),
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
}

func TestBuildLinkGraph_Empty(t *testing.T) {
	svc, _ := newSvc(t)
	g, err := svc.BuildLinkGraph(context.Background(), model.NewUUID())
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Project != nil || g.Batch != nil {
		t.Errorf("expected nil containers, got project=%v batch=%v", g.Project, g.Batch)
	}
	if len(g.Links) != 0 {
		t.Errorf("expected 0 links, got %d", len(g.Links))
	}
	if g.Context != nil {
		t.Errorf("expected nil context, got %v", g.Context)
	}
}

func TestBuildLinkGraph_BatchOnly(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	projID := model.NewUUID()
	mkProject(t, db, projID, "P001", "Project1", string(corrID))
	matID := model.NewUUID()
	if err := db.Create(&model.Material{ID: matID, Code: "M001", Name: "Material1"}).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	batchID := model.NewUUID()
	if err := db.Create(&model.GoodsBatch{
		ID: batchID, LotNo: "LOT001", ProjectID: projID, MaterialID: &matID,
		CorrelationID: corrID, Quantity: 10, Unit: "个",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Batch == nil {
		t.Fatal("expected batch container")
	}
	if g.Batch.Code != "LOT001" {
		t.Errorf("batch code = %s, want LOT001", g.Batch.Code)
	}
	if g.Project == nil {
		t.Fatal("expected project container (via batch.ProjectID)")
	}
	if g.FlowLineID != "standard" {
		t.Errorf("flow_line_id = %s, want standard", g.FlowLineID)
	}
	// batch name should include material name
	if g.Batch.Name == "LOT001" {
		t.Errorf("batch name should include material name, got %q", g.Batch.Name)
	}
	// context.Goods should be set
	if g.Context == nil || g.Context.Goods == nil {
		t.Errorf("expected context.Goods, got %v", g.Context)
	}
	if g.Context.Goods.MaterialName != "Material1" {
		t.Errorf("goods material name = %s, want Material1", g.Context.Goods.MaterialName)
	}
}

func TestBuildLinkGraph_ProjectOnly(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	projID := model.NewUUID()
	mkProject(t, db, projID, "P001", "Project1", string(corrID))

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Project == nil {
		t.Fatal("expected project container")
	}
	if g.Project.Code != "P001" {
		t.Errorf("project code = %s, want P001", g.Project.Code)
	}
	if g.Batch != nil {
		t.Errorf("expected no batch container")
	}
	if g.FlowLineID != "standard" {
		t.Errorf("flow_line_id = %s, want standard", g.FlowLineID)
	}
	if g.CurrentStage != "procurement" {
		t.Errorf("current_stage = %s, want procurement", g.CurrentStage)
	}
}

func TestBuildLinkGraph_WithPurchaseOrders(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{ID: supID, Code: "SUP001", Name: "Supplier1"}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PUR001", SupplierID: supID,
		CorrelationID: corrID, Status: "approved",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create po: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PUR002", SupplierID: supID,
		CorrelationID: corrID, Status: "draft",
		Base: model.Base{CreatedAt: time.Now().Add(time.Second)},
	}).Error; err != nil {
		t.Fatalf("create po2: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var poLinks []linkage.EntityLink
	for _, l := range g.Links {
		if l.EntityType == "purchase_order" {
			poLinks = append(poLinks, l)
		}
	}
	if len(poLinks) != 2 {
		t.Fatalf("expected 2 purchase_order links, got %d", len(poLinks))
	}
	if poLinks[0].Stage != "procurement" {
		t.Errorf("stage = %s, want procurement", poLinks[0].Stage)
	}
	if poLinks[0].RouteHint != "purchase-order-detail" {
		t.Errorf("route_hint = %s, want purchase-order-detail", poLinks[0].RouteHint)
	}
}

func TestBuildLinkGraph_WithProductionOrders(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	if err := db.Create(&model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "PO001",
		ProductID: model.NewUUID(), CorrelationID: corrID,
		Status: "in_progress", PlannedQty: 10,
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "production_order" {
			found = true
			if l.Stage != "production" {
				t.Errorf("stage = %s, want production", l.Stage)
			}
			if l.RouteHint != "production-order-detail" {
				t.Errorf("route_hint = %s, want production-order-detail", l.RouteHint)
			}
		}
	}
	if !found {
		t.Error("no production_order link found")
	}
}

func TestBuildLinkGraph_WithInspections(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	// IQC inspection
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QC001",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: &corrID,
		Result: "pass", InspectionDate: time.Now(),
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}
	// FQC inspection
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QC002",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: model.NewUUID(), CorrelationID: &corrID,
		Result: "fail", InspectionDate: time.Now(),
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection2: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var iqcCount, fqcCount int
	for _, l := range g.Links {
		if l.EntityType == "quality_inspection" {
			if l.Stage == "quality_incoming" {
				iqcCount++
			}
			if l.Stage == "quality_final" {
				fqcCount++
			}
			if l.SourceType != "purchase_order" && l.SourceType != "production_order" {
				t.Errorf("unexpected source_type: %s", l.SourceType)
			}
		}
	}
	if iqcCount != 1 || fqcCount != 1 {
		t.Errorf("iqc=%d fqc=%d, want 1 and 1", iqcCount, fqcCount)
	}
}

func TestBuildLinkGraph_WithOutbound(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Material{ID: matID, Code: "M001", Name: "Material1"}).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	if err := db.Create(&model.Warehouse{ID: whID, Code: "WH001", Name: "Warehouse1", Type: "raw"}).Error; err != nil {
		t.Fatalf("create warehouse: %v", err)
	}
	if err := db.Create(&model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OUT001",
		CorrelationID: corrID, MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "outbound_order" {
			found = true
			if l.Stage != "outbound" {
				t.Errorf("stage = %s, want outbound", l.Stage)
			}
			if l.RouteHint != "warehouse-outbound-detail" {
				t.Errorf("route_hint = %s, want warehouse-outbound-detail", l.RouteHint)
			}
		}
	}
	if !found {
		t.Error("no outbound_order link found")
	}
}

func TestBuildLinkGraph_WithShipments(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	if err := db.Create(&model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH001",
		CorrelationID: corrID, Status: "shipped",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "shipment" {
			found = true
			if l.Stage != "shipping" {
				t.Errorf("stage = %s, want shipping", l.Stage)
			}
		}
	}
	if !found {
		t.Error("no shipment link found")
	}
	// context.Delivery should be set with stage=shipping
	if g.Context == nil || g.Context.Delivery == nil {
		t.Fatal("expected context.Delivery")
	}
	if g.Context.Delivery.Stage != "shipping" {
		t.Errorf("delivery stage = %s, want shipping", g.Context.Delivery.Stage)
	}
}

func TestBuildLinkGraph_WithFieldDocs(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	for _, mt := range []string{"delivery_receipt", "installation", "acceptance", "asset"} {
		if err := db.Create(&model.FieldDocument{
			ID: model.NewUUID(), ModuleType: mt,
			FieldDocNo: "FD-" + mt, CorrelationID: corrID, Status: "draft",
			Base: model.Base{CreatedAt: time.Now()},
		}).Error; err != nil {
			t.Fatalf("create field doc %s: %v", mt, err)
		}
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var count int
	stageSet := map[string]bool{}
	for _, l := range g.Links {
		if l.EntityType == "field_document" {
			count++
			stageSet[l.Stage] = true
		}
	}
	if count != 4 {
		t.Errorf("expected 4 field_document links, got %d", count)
	}
	expectedStages := map[string]bool{
		"delivery-receipt": true, "installation": true,
		"acceptance": true, "assets": true,
	}
	for s := range expectedStages {
		if !stageSet[s] {
			t.Errorf("missing stage %s", s)
		}
	}
}

func TestBuildLinkGraph_WithContracts(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	// contract with stage
	if err := db.Create(&model.Contract{
		ID: model.NewUUID(), ContractNo: "C001", Title: "Contract1",
		ContractType: "purchase", Stage: "negotiation",
		CorrelationID: corrID, Status: "active",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create contract1: %v", err)
	}
	// contract without stage (should default to "procurement")
	refID := model.NewUUID()
	if err := db.Create(&model.Contract{
		ID: model.NewUUID(), ContractNo: "C002", Title: "Contract2",
		ContractType: "purchase", Stage: "",
		ReferenceType: "purchase_order", ReferenceID: &refID,
		CorrelationID: corrID, Status: "draft",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create contract2: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var stages []string
	for _, l := range g.Links {
		if l.EntityType == "contract" {
			stages = append(stages, l.Stage)
			if l.DocNo == "C002" {
				if l.Stage != "procurement" {
					t.Errorf("empty stage should default to procurement, got %s", l.Stage)
				}
				if l.SourceType != "purchase_order" {
					t.Errorf("source_type = %s, want purchase_order", l.SourceType)
				}
				if l.SourceID == nil || *l.SourceID == "" {
					t.Errorf("expected non-nil source_id")
				}
			}
		}
	}
	if len(stages) != 2 {
		t.Errorf("expected 2 contract links, got %d", len(stages))
	}
}

func TestBuildLinkGraph_WithInvoices(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	if err := db.Create(&model.Invoice{
		ID: model.NewUUID(), InvoiceNo: "INV001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID: model.NewUUID(), CorrelationID: &corrID,
		TotalAmount: 1000, Status: "issued",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "invoice" {
			found = true
			if l.Stage != "procurement" {
				t.Errorf("stage = %s, want procurement", l.Stage)
			}
			if l.RouteHint != "finance-invoice-detail" {
				t.Errorf("route_hint = %s, want finance-invoice-detail", l.RouteHint)
			}
		}
	}
	if !found {
		t.Error("no invoice link found")
	}
}

func TestBuildLinkGraph_WithSalesOrders(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	custID := model.NewUUID()
	if err := db.Create(&model.Customer{ID: custID, Code: "CUST001", Name: "Customer1"}).Error; err != nil {
		t.Fatalf("create customer: %v", err)
	}
	if err := db.Create(&model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO001", CustomerID: custID,
		CorrelationID: corrID, Status: "confirmed", TotalAmount: 5000,
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create sales order: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "sales_order" {
			found = true
			if l.Stage != "shipping" {
				t.Errorf("stage = %s, want shipping", l.Stage)
			}
		}
	}
	if !found {
		t.Error("no sales_order link found")
	}
}

func TestBuildLinkGraph_WithPayments(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	invID := model.NewUUID()
	if err := db.Create(&model.Invoice{
		ID: invID, InvoiceNo: "INV001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID: model.NewUUID(), CorrelationID: &corrID,
		TotalAmount: 1000, Status: "issued",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	if err := db.Create(&model.Payment{
		ID: model.NewUUID(), PaymentNo: "PAY001", InvoiceID: invID,
		Amount: 500, PaymentMethod: "bank_transfer", PaidAt: time.Now(),
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create payment: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "payment" {
			found = true
			if l.DocNo != "PAY001" {
				t.Errorf("doc_no = %s, want PAY001", l.DocNo)
			}
			if l.RouteHint != "finance-payments" {
				t.Errorf("route_hint = %s, want finance-payments", l.RouteHint)
			}
		}
	}
	if !found {
		t.Error("no payment link found")
	}
}

func TestBuildLinkGraph_PaymentsWithoutInvoices(t *testing.T) {
	svc, _ := newSvc(t)
	corrID := model.NewUUID()
	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	for _, l := range g.Links {
		if l.EntityType == "payment" {
			t.Error("should not have payment links without invoices")
		}
	}
}

func TestBuildLinkGraph_MultipleBatchesInProject(t *testing.T) {
	svc, db := newSvc(t)
	projID := model.NewUUID()
	corrID1 := model.NewUUID()
	corrID2 := model.NewUUID()
	mkProject(t, db, projID, "P001", "Project1", string(corrID1))
	// batch1 with corrID1 (matches the entry point)
	mkBatch(t, db, model.NewUUID(), "LOT001", corrID1, projID)
	// batch2 with corrID2 (different correlation but same project)
	mkBatch(t, db, model.NewUUID(), "LOT002", corrID2, projID)

	// PO with corrID2 — should be found via project's batch correlation expansion
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{ID: supID, Code: "SUP001", Name: "Supplier1"}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PUR002", SupplierID: supID,
		CorrelationID: corrID2, Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create po: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID1)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	var found bool
	for _, l := range g.Links {
		if l.EntityType == "purchase_order" && l.DocNo == "PUR002" {
			found = true
		}
	}
	if !found {
		t.Error("PUR002 (different correlation, same project) should be found via batch expansion")
	}
}

func TestBuildLinkGraph_ContextProductViaProductionOrder(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	prodID := model.NewUUID()
	if err := db.Create(&model.Product{ID: prodID, Code: "PRD001", Name: "Product1", Spec: "V1"}).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	matID := model.NewUUID()
	if err := db.Create(&model.Material{ID: matID, Code: "M001", Name: "Material1"}).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	bomID := model.NewUUID()
	if err := db.Create(&model.BOM{
		ID: bomID, ProductID: &prodID, BomNo: "BOM001",
	}).Error; err != nil {
		t.Fatalf("create bom: %v", err)
	}
	if err := db.Create(&model.BOMItem{
		ID: model.NewUUID(), BOMID: bomID, MaterialID: matID,
		Quantity: 2, Unit: "pcs",
	}).Error; err != nil {
		t.Fatalf("create bom item: %v", err)
	}
	if err := db.Create(&model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "PO001",
		ProductID: prodID, BOMID: &bomID, CorrelationID: corrID,
		Status: "planned", PlannedQty: 1,
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Context == nil || g.Context.Product == nil {
		t.Fatal("expected context.Product")
	}
	if g.Context.Product.Code != "PRD001" {
		t.Errorf("product code = %s, want PRD001", g.Context.Product.Code)
	}
	if len(g.Context.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(g.Context.Components))
	}
	if g.Context.Components[0].MaterialCode != "M001" {
		t.Errorf("component material code = %s, want M001", g.Context.Components[0].MaterialCode)
	}
}

func TestBuildLinkGraph_ContextProductViaSalesOrder(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	custID := model.NewUUID()
	prodID := model.NewUUID()
	if err := db.Create(&model.Customer{ID: custID, Code: "CUST001", Name: "Customer1"}).Error; err != nil {
		t.Fatalf("create customer: %v", err)
	}
	if err := db.Create(&model.Product{ID: prodID, Code: "PRD001", Name: "Product1"}).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	soID := model.NewUUID()
	if err := db.Create(&model.SalesOrder{
		ID: soID, SalesOrderNo: "SO001", CustomerID: custID,
		CorrelationID: corrID, Status: "confirmed",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create sales order: %v", err)
	}
	if err := db.Create(&model.SalesOrderItem{
		ID: model.NewUUID(), OrderID: soID, ProductID: prodID,
		Quantity: 5, UnitPrice: 100, Amount: 500,
	}).Error; err != nil {
		t.Fatalf("create sales order item: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Context == nil || g.Context.Product == nil {
		t.Fatal("expected context.Product via sales order fallback")
	}
	if g.Context.Product.Code != "PRD001" {
		t.Errorf("product code = %s, want PRD001", g.Context.Product.Code)
	}
}

func TestBuildLinkGraph_ContextDeliveryFieldDoc(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	if err := db.Create(&model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "installation",
		FieldDocNo: "FD-INST-001", CorrelationID: corrID, Status: "completed",
		Base: model.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create field doc: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Context == nil || g.Context.Delivery == nil {
		t.Fatal("expected context.Delivery")
	}
	if g.Context.Delivery.Stage != "installation" {
		t.Errorf("delivery stage = %s, want installation", g.Context.Delivery.Stage)
	}
	if g.Context.Delivery.DocNo != "FD-INST-001" {
		t.Errorf("delivery doc_no = %s, want FD-INST-001", g.Context.Delivery.DocNo)
	}
}

func TestBuildLinkGraph_ContextDeliveryFallback(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	projID := model.NewUUID()
	mkProject(t, db, projID, "P001", "Project1", string(corrID))
	// batch with current_stage but no shipment/field_doc → fallback to graph.CurrentStage
	if err := db.Create(&model.GoodsBatch{
		ID: model.NewUUID(), LotNo: "LOT001", ProjectID: projID,
		CorrelationID: corrID, Quantity: 10, Unit: "个",
		CurrentStage: "production",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if g.Context == nil || g.Context.Delivery == nil {
		t.Fatal("expected context.Delivery fallback")
	}
	if g.Context.Delivery.Stage != "production" {
		t.Errorf("delivery stage = %s, want production", g.Context.Delivery.Stage)
	}
	if g.Context.Delivery.Status != "in_progress" {
		t.Errorf("delivery status = %s, want in_progress", g.Context.Delivery.Status)
	}
}

func TestBuildLinkGraph_WithAttachments(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{ID: supID, Code: "SUP001", Name: "Supplier1"}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	poID := model.NewUUID()
	if err := db.Create(&model.PurchaseOrder{
		ID: poID, PurchaseOrderNo: "PUR001", SupplierID: supID,
		CorrelationID: corrID, Status: "approved",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create po: %v", err)
	}
	// document file attached to the PO
	if err := db.Create(&model.DocumentFile{
		ID: model.NewUUID(), DocumentFileNo: "DF001",
		OriginalName: "invoice.pdf", StoragePath: "/files/df001.pdf",
		MimeType: "application/pdf", FileSize: 1024,
		EntityType: "purchase_order", EntityID: poID,
		FileCategory: "attachment",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create document file: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if len(g.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(g.Attachments))
	}
	att := g.Attachments[0]
	if att.OriginalName != "invoice.pdf" {
		t.Errorf("original_name = %s, want invoice.pdf", att.OriginalName)
	}
	if att.RouteHint != "purchase-order-detail" {
		t.Errorf("route_hint = %s, want purchase-order-detail", att.RouteHint)
	}
	if att.EntityDocNo != "PUR001" {
		t.Errorf("entity_doc_no = %s, want PUR001", att.EntityDocNo)
	}
}

func TestBuildLinkGraph_AttachmentsFieldDocRoute(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	fdID := model.NewUUID()
	if err := db.Create(&model.FieldDocument{
		ID: fdID, ModuleType: "delivery_receipt",
		FieldDocNo: "FD-DR-001", CorrelationID: corrID, Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create field doc: %v", err)
	}
	if err := db.Create(&model.DocumentFile{
		ID: model.NewUUID(), DocumentFileNo: "DF002",
		OriginalName: "receipt.jpg", StoragePath: "/files/df002.jpg",
		MimeType: "image/jpeg", FileSize: 2048,
		EntityType: "field_document", EntityID: fdID,
		FileCategory: "photo",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create document file: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if len(g.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(g.Attachments))
	}
	att := g.Attachments[0]
	// field_document attachments should use the fieldRouteMap based on link.SourceType
	if att.RouteHint != "delivery-receipt-detail" {
		t.Errorf("route_hint = %s, want delivery-receipt-detail", att.RouteHint)
	}
}

func TestBuildLinkGraph_AttachmentsNoLinks(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	// document file with unrelated entity_id — no links means no attachments query
	if err := db.Create(&model.DocumentFile{
		ID: model.NewUUID(), DocumentFileNo: "DF003",
		OriginalName: "orphan.pdf", StoragePath: "/files/df003.pdf",
		MimeType: "application/pdf", FileSize: 512,
		EntityType: "purchase_order", EntityID: model.NewUUID(),
		FileCategory: "attachment",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create document file: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	if len(g.Attachments) != 0 {
		t.Errorf("expected 0 attachments (no links), got %d", len(g.Attachments))
	}
}

func TestBuildLinkGraph_AllEntityTypesCombined(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	projID := model.NewUUID()
	mkProject(t, db, projID, "P001", "Project1", string(corrID))
	mkBatch(t, db, model.NewUUID(), "LOT001", corrID, projID)

	// purchase
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{ID: supID, Code: "SUP001", Name: "Supplier1"}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PUR001", SupplierID: supID,
		CorrelationID: corrID, Status: "approved",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create po: %v", err)
	}
	// production
	if err := db.Create(&model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "PO001",
		ProductID: model.NewUUID(), CorrelationID: corrID,
		Status: "planned", PlannedQty: 1,
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}
	// quality
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QC001",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), CorrelationID: &corrID,
		Result: "pass", InspectionDate: time.Now(),
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}
	// shipment
	if err := db.Create(&model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH001",
		CorrelationID: corrID, Status: "shipped",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}
	// sales order
	custID := model.NewUUID()
	if err := db.Create(&model.Customer{ID: custID, Code: "CUST001", Name: "Customer1"}).Error; err != nil {
		t.Fatalf("create customer: %v", err)
	}
	if err := db.Create(&model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO001", CustomerID: custID,
		CorrelationID: corrID, Status: "confirmed",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create sales order: %v", err)
	}
	// contract
	if err := db.Create(&model.Contract{
		ID: model.NewUUID(), ContractNo: "C001", Title: "Contract1",
		ContractType: "purchase", Stage: "signed",
		CorrelationID: corrID, Status: "active",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create contract: %v", err)
	}
	// invoice + payment
	invID := model.NewUUID()
	if err := db.Create(&model.Invoice{
		ID: invID, InvoiceNo: "INV001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID: model.NewUUID(), CorrelationID: &corrID,
		TotalAmount: 1000, Status: "issued",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	if err := db.Create(&model.Payment{
		ID: model.NewUUID(), PaymentNo: "PAY001", InvoiceID: invID,
		Amount: 1000, PaymentMethod: "bank_transfer", PaidAt: time.Now(),
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create payment: %v", err)
	}
	// field doc
	if err := db.Create(&model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "acceptance",
		FieldDocNo: "FD-ACC-001", CorrelationID: corrID, Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create field doc: %v", err)
	}
	// outbound
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Material{ID: matID, Code: "M001", Name: "Material1"}).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	if err := db.Create(&model.Warehouse{ID: whID, Code: "WH001", Name: "Warehouse1", Type: "raw"}).Error; err != nil {
		t.Fatalf("create warehouse: %v", err)
	}
	if err := db.Create(&model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OUT001",
		CorrelationID: corrID, MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}

	g, err := svc.BuildLinkGraph(context.Background(), corrID)
	if err != nil {
		t.Fatalf("BuildLinkGraph: %v", err)
	}
	// expect all 9 entity types (payment requires invoice, both present)
	expectedTypes := map[string]bool{
		"purchase_order": true, "production_order": true, "quality_inspection": true,
		"shipment": true, "sales_order": true, "contract": true,
		"invoice": true, "payment": true, "field_document": true, "outbound_order": true,
	}
	foundTypes := map[string]bool{}
	for _, l := range g.Links {
		foundTypes[l.EntityType] = true
	}
	for et := range expectedTypes {
		if !foundTypes[et] {
			t.Errorf("missing entity type: %s", et)
		}
	}
	if g.Batch == nil {
		t.Error("expected batch container")
	}
	if g.Project == nil {
		t.Error("expected project container")
	}
}
