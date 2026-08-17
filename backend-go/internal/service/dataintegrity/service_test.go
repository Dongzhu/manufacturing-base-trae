package dataintegrity_test

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/dataintegrity"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newSvc(t *testing.T) (*dataintegrity.Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return dataintegrity.NewService(db), db
}

func TestCheckAll_Empty(t *testing.T) {
	svc, _ := newSvc(t)
	results, err := svc.CheckAll(context.Background())
	if err != nil {
		t.Fatalf("CheckAll: %v", err)
	}
	if len(results) != 7 {
		t.Fatalf("results len = %d, want 7", len(results))
	}
	for _, r := range results {
		if r.Status != "pass" {
			t.Errorf("check %s status = %s, want pass (empty DB)", r.CheckName, r.Status)
		}
	}
}

func TestCheckProjectBatchIntegrity_Pass(t *testing.T) {
	svc, db := newSvc(t)
	projID := model.NewUUID()
	corrID := model.NewUUID()
	if err := db.Create(&model.Project{
		ID: projID, Code: "P001", Name: "Project",
		RootCorrelationID: corrID, Status: "active",
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	if err := db.Create(&model.GoodsBatch{
		ID: model.NewUUID(), LotNo: "LOT001", ProjectID: projID,
		CorrelationID: corrID, Quantity: 100, Unit: "个",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}

	result, err := svc.CheckProjectBatchIntegrity(context.Background())
	if err != nil {
		t.Fatalf("CheckProjectBatchIntegrity: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckProjectBatchIntegrity_BatchWithoutProject(t *testing.T) {
	svc, db := newSvc(t)
	// use map-based create to insert empty project_id (bypasses GORM zero-value omission)
	if err := db.Model(&model.GoodsBatch{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "lot_no": "LOT002",
		"project_id": "", "correlation_id": model.NewUUID(),
		"quantity": 50, "unit": "个",
		"flow_line_id": "standard", "lifecycle": "active", "current_stage": "procurement",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}

	result, err := svc.CheckProjectBatchIntegrity(context.Background())
	if err != nil {
		t.Fatalf("CheckProjectBatchIntegrity: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckProjectBatchIntegrity_ProjectWithoutRootCorrelation(t *testing.T) {
	svc, db := newSvc(t)
	// use map-based create to insert empty root_correlation_id
	if err := db.Model(&model.Project{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "code": "P002", "name": "Project2",
		"status": "active", "flow_line_id": "standard",
		"root_correlation_id": "",
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}

	result, err := svc.CheckProjectBatchIntegrity(context.Background())
	if err != nil {
		t.Fatalf("CheckProjectBatchIntegrity: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckProductionOrderReferences_Pass(t *testing.T) {
	svc, db := newSvc(t)
	prodID := model.NewUUID()
	if err := db.Create(&model.Product{
		ID: prodID, Code: "PRD001", Name: "Product",
	}).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	if err := db.Create(&model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "PO001",
		ProductID: prodID, CorrelationID: model.NewUUID(),
		Status: "draft", PlannedQty: 1,
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	result, err := svc.CheckProductionOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckProductionOrderReferences: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckProductionOrderReferences_WithoutProduct(t *testing.T) {
	svc, db := newSvc(t)
	// use map-based create to insert empty product_id (bypasses GORM zero-value omission)
	if err := db.Model(&model.ProductionOrder{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "production_order_no": "PO002",
		"product_id": "", "correlation_id": model.NewUUID(),
		"status": "draft", "planned_qty": 1,
		"created_at": time.Now(), "updated_at": time.Now(),
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	result, err := svc.CheckProductionOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckProductionOrderReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckProductionOrderReferences_InvalidProduct(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Create(&model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "PO003",
		ProductID: "NONEXISTENT", CorrelationID: model.NewUUID(),
		Status: "draft", PlannedQty: 1,
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	result, err := svc.CheckProductionOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckProductionOrderReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckProductionOrderReferences_WithoutCorrelation(t *testing.T) {
	svc, db := newSvc(t)
	prodID := model.NewUUID()
	if err := db.Create(&model.Product{
		ID: prodID, Code: "PRD002", Name: "Product2",
	}).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	// use map-based create to insert empty correlation_id (bypasses GORM zero-value omission)
	if err := db.Model(&model.ProductionOrder{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "production_order_no": "PO004",
		"product_id": prodID, "correlation_id": "",
		"status": "draft", "planned_qty": 1,
		"created_at": time.Now(), "updated_at": time.Now(),
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	result, err := svc.CheckProductionOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckProductionOrderReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckPurchaseOrderReferences_Pass(t *testing.T) {
	svc, db := newSvc(t)
	supID := model.NewUUID()
	poID := model.NewUUID()
	if err := db.Create(&model.Supplier{
		ID: supID, Code: "SUP001", Name: "Supplier",
	}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: poID, PurchaseOrderNo: "PUR001", SupplierID: supID,
		CorrelationID: model.NewUUID(), Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}
	if err := db.Create(&model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: poID, MaterialID: model.NewUUID(),
		Quantity: 10, UnitPrice: 100, Amount: 1000,
	}).Error; err != nil {
		t.Fatalf("create purchase order item: %v", err)
	}

	result, err := svc.CheckPurchaseOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckPurchaseOrderReferences: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckPurchaseOrderReferences_WithoutSupplier(t *testing.T) {
	svc, db := newSvc(t)
	// use map-based create to insert empty supplier_id (bypasses GORM zero-value omission)
	if err := db.Model(&model.PurchaseOrder{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "purchase_order_no": "PUR002",
		"supplier_id": "", "correlation_id": model.NewUUID(),
		"status": "draft", "created_at": time.Now(),
	}).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}

	result, err := svc.CheckPurchaseOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckPurchaseOrderReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckPurchaseOrderReferences_WithoutItems(t *testing.T) {
	svc, db := newSvc(t)
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{
		ID: supID, Code: "SUP002", Name: "Supplier2",
	}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PUR003", SupplierID: supID,
		CorrelationID: model.NewUUID(), Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}

	result, err := svc.CheckPurchaseOrderReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckPurchaseOrderReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckQualityInspectionReferences_Pass(t *testing.T) {
	svc, db := newSvc(t)
	inspectorID := model.NewUUID()
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QI001",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID: model.NewUUID(), Result: "pending",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QI002",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: model.NewUUID(), Result: "pass", InspectorID: &inspectorID,
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}

	result, err := svc.CheckQualityInspectionReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckQualityInspectionReferences: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckQualityInspectionReferences_WithoutSource(t *testing.T) {
	svc, db := newSvc(t)
	// use map-based create to insert empty source_id
	if err := db.Model(&model.QualityInspection{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "inspection_no": "QI003",
		"inspection_type": "IQC", "source_type": "purchase_order",
		"source_id": "", "result": "pending",
		"created_at": time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}

	result, err := svc.CheckQualityInspectionReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckQualityInspectionReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckQualityInspectionReferences_CompletedWithoutInspector(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Create(&model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QI004",
		InspectionType: "FQC", SourceType: "production_order",
		SourceID: model.NewUUID(), Result: "pass",
		CreatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}

	result, err := svc.CheckQualityInspectionReferences(context.Background())
	if err != nil {
		t.Fatalf("CheckQualityInspectionReferences: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckInventoryConsistency_Pass(t *testing.T) {
	svc, db := newSvc(t)
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Inventory{
		ID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 100, LotNo: "LOT001",
	}).Error; err != nil {
		t.Fatalf("create inventory: %v", err)
	}
	// add matching receipt transaction so calculated qty == inventory qty
	if err := db.Create(&model.InventoryTransaction{
		ID: model.NewUUID(), TransactionNo: "IT_PASS",
		MaterialID: matID, WarehouseID: whID,
		LotNo: "LOT001", TransactionType: "receipt", Quantity: 100,
	}).Error; err != nil {
		t.Fatalf("create transaction: %v", err)
	}

	result, err := svc.CheckInventoryConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckInventoryConsistency: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckInventoryConsistency_Negative(t *testing.T) {
	svc, db := newSvc(t)
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Inventory{
		ID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: -50, LotNo: "LOT002",
	}).Error; err != nil {
		t.Fatalf("create inventory: %v", err)
	}

	result, err := svc.CheckInventoryConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckInventoryConsistency: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckInventoryConsistency_Inconsistent(t *testing.T) {
	svc, db := newSvc(t)
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Inventory{
		ID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 100, LotNo: "LOT003",
	}).Error; err != nil {
		t.Fatalf("create inventory: %v", err)
	}
	if err := db.Create(&model.InventoryTransaction{
		ID: model.NewUUID(), TransactionNo: "IT001",
		MaterialID: matID, WarehouseID: whID,
		LotNo: "LOT003", TransactionType: "receipt", Quantity: 80,
	}).Error; err != nil {
		t.Fatalf("create transaction: %v", err)
	}

	result, err := svc.CheckInventoryConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckInventoryConsistency: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckInventoryConsistency_ConsistentWithTransactions(t *testing.T) {
	svc, db := newSvc(t)
	matID := model.NewUUID()
	whID := model.NewUUID()
	if err := db.Create(&model.Inventory{
		ID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 80, LotNo: "LOT004",
	}).Error; err != nil {
		t.Fatalf("create inventory: %v", err)
	}
	if err := db.Create(&model.InventoryTransaction{
		ID: model.NewUUID(), TransactionNo: "IT002",
		MaterialID: matID, WarehouseID: whID,
		LotNo: "LOT004", TransactionType: "receipt", Quantity: 100,
	}).Error; err != nil {
		t.Fatalf("create transaction: %v", err)
	}
	if err := db.Create(&model.InventoryTransaction{
		ID: model.NewUUID(), TransactionNo: "IT003",
		MaterialID: matID, WarehouseID: whID,
		LotNo: "LOT004", TransactionType: "issue", Quantity: 20,
	}).Error; err != nil {
		t.Fatalf("create transaction: %v", err)
	}

	result, err := svc.CheckInventoryConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckInventoryConsistency: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckTraceEventConsistency_Empty(t *testing.T) {
	svc, _ := newSvc(t)
	result, err := svc.CheckTraceEventConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckTraceEventConsistency: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass (empty DB)", result.Status)
	}
}

func TestCheckTraceEventConsistency_MissingTrace(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Model(&model.Project{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "code": "P003", "name": "Project3",
		"status": "active", "flow_line_id": "standard",
		"root_correlation_id": model.NewUUID(),
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}

	result, err := svc.CheckTraceEventConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckTraceEventConsistency: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckTraceEventConsistency_WithTrace(t *testing.T) {
	svc, db := newSvc(t)
	projID := model.NewUUID()
	corrID := model.NewUUID()
	if err := db.Create(&model.Project{
		ID: projID, Code: "P004", Name: "Project4",
		RootCorrelationID: corrID, Status: "active",
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	if err := db.Create(&model.TraceabilityEvent{
		ID: model.NewUUID(), EventID: model.NewUUID(),
		EventType: "PROJECT_CREATED", AggregateType: "project",
		AggregateID: string(projID), CorrelationID: &corrID,
		EventData: []byte(`{}`), OccurredAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create trace event: %v", err)
	}

	result, err := svc.CheckTraceEventConsistency(context.Background())
	if err != nil {
		t.Fatalf("CheckTraceEventConsistency: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckOrphanRecords_Pass(t *testing.T) {
	svc, db := newSvc(t)
	bomID := model.NewUUID()
	poID := model.NewUUID()
	prodOrderID := model.NewUUID()
	prodID := model.NewUUID()
	if err := db.Create(&model.BOM{ID: bomID, BomNo: "BOM001", ProductID: &prodID}).Error; err != nil {
		t.Fatalf("create bom: %v", err)
	}
	if err := db.Create(&model.BOMItem{
		ID: model.NewUUID(), BOMID: bomID, MaterialID: model.NewUUID(),
		Quantity: 10,
	}).Error; err != nil {
		t.Fatalf("create bom item: %v", err)
	}
	supID := model.NewUUID()
	if err := db.Create(&model.Supplier{
		ID: supID, Code: "SUP003", Name: "Supplier3",
	}).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if err := db.Create(&model.PurchaseOrder{
		ID: poID, PurchaseOrderNo: "PUR004", SupplierID: supID,
		CorrelationID: model.NewUUID(), Status: "draft",
		Base: model.Base{CreatedAt: time.Now()},
	}).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}
	if err := db.Create(&model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: poID, MaterialID: model.NewUUID(),
		Quantity: 5, UnitPrice: 50, Amount: 250,
	}).Error; err != nil {
		t.Fatalf("create purchase order item: %v", err)
	}
	if err := db.Model(&model.ProductionOrder{}).Create(map[string]interface{}{
		"id": prodOrderID, "production_order_no": "PO005",
		"product_id": model.NewUUID(), "correlation_id": model.NewUUID(),
		"status": "draft", "planned_qty": 1,
		"created_at": time.Now(), "updated_at": time.Now(),
	}).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}
	if err := db.Create(&model.WorkReport{
		ID: model.NewUUID(), OrderID: prodOrderID, Qty: 1,
		ReportedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create work report: %v", err)
	}

	result, err := svc.CheckOrphanRecords(context.Background())
	if err != nil {
		t.Fatalf("CheckOrphanRecords: %v", err)
	}
	if result.Status != "pass" {
		t.Errorf("status = %s, want pass; issues: %v", result.Status, result.Issues)
	}
}

func TestCheckOrphanRecords_OrphanBOMItem(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Create(&model.BOMItem{
		ID: model.NewUUID(), BOMID: "NONEXISTENT", MaterialID: model.NewUUID(),
		Quantity: 10,
	}).Error; err != nil {
		t.Fatalf("create bom item: %v", err)
	}

	result, err := svc.CheckOrphanRecords(context.Background())
	if err != nil {
		t.Fatalf("CheckOrphanRecords: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckOrphanRecords_OrphanPurchaseItem(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Create(&model.PurchaseOrderItem{
		ID: model.NewUUID(), OrderID: "NONEXISTENT", MaterialID: model.NewUUID(),
		Quantity: 5, UnitPrice: 50, Amount: 250,
	}).Error; err != nil {
		t.Fatalf("create purchase order item: %v", err)
	}

	result, err := svc.CheckOrphanRecords(context.Background())
	if err != nil {
		t.Fatalf("CheckOrphanRecords: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckOrphanRecords_OrphanWorkReport(t *testing.T) {
	svc, db := newSvc(t)
	if err := db.Create(&model.WorkReport{
		ID: model.NewUUID(), OrderID: "NONEXISTENT", Qty: 1,
		ReportedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("create work report: %v", err)
	}

	result, err := svc.CheckOrphanRecords(context.Background())
	if err != nil {
		t.Fatalf("CheckOrphanRecords: %v", err)
	}
	if result.Status != "fail" {
		t.Errorf("status = %s, want fail", result.Status)
	}
}

func TestCheckAll_WithIssues(t *testing.T) {
	svc, db := newSvc(t)
	// create a project with empty root_correlation_id via map to trigger an issue
	if err := db.Model(&model.Project{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "code": "P005", "name": "Project5",
		"status": "active", "flow_line_id": "standard",
		"root_correlation_id": "",
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}

	results, err := svc.CheckAll(context.Background())
	if err != nil {
		t.Fatalf("CheckAll: %v", err)
	}
	if len(results) != 7 {
		t.Fatalf("results len = %d, want 7", len(results))
	}
	found := false
	for _, r := range results {
		if r.CheckName == "项目批次完整性检查" && r.Status == "fail" {
			found = true
		}
	}
	if !found {
		t.Error("expected project batch integrity check to fail")
	}
}
