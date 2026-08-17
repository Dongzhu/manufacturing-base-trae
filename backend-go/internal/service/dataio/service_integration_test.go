package dataio

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// =============================================================================
// 测试辅助函数
// =============================================================================

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	if err := db.AutoMigrate(&model.BOM{}, &model.BOMItem{}); err != nil {
		t.Fatalf("migrate bom/bom_item: %v", err)
	}
	return NewService(db), db
}

func mustCreate(t *testing.T, db *gorm.DB, v interface{}) {
	t.Helper()
	if err := db.Create(v).Error; err != nil {
		t.Fatalf("create %T: %v", v, err)
	}
}

func corr() model.ID { return model.NewUUID() }

// seedAll creates one record for every exportable entity type.
func seedAll(t *testing.T, db *gorm.DB) {
	t.Helper()
	ctx := context.Background()
	_ = ctx

	// Warehouses (needed by inventory)
	whRAW := model.Warehouse{ID: model.NewUUID(), Code: "RAW", Name: "原料仓", Type: "raw", IsActive: true}
	mustCreate(t, db, &whRAW)
	whFG := model.Warehouse{ID: model.NewUUID(), Code: "FG", Name: "成品仓", Type: "finished", IsActive: true}
	mustCreate(t, db, &whFG)

	// Supplier
	mustCreate(t, db, &model.Supplier{
		ID: model.NewUUID(), Code: "SUP-001", Name: "供应商A",
		ContactName: "张三", ContactPhone: "13800000001", Status: "active",
	})

	// Material
	mat := model.Material{
		ID: model.NewUUID(), Code: "MAT-001", Name: "物料A",
		Spec: "规格1", Unit: "pcs", Category: "金属",
	}
	mustCreate(t, db, &mat)

	// Product
	prod := model.Product{
		ID: model.NewUUID(), Code: "PROD-001", Name: "产品A",
		Spec: "规格P", Unit: "pcs", Category: "成品",
	}
	mustCreate(t, db, &prod)

	// PurchaseOrder
	po := model.PurchaseOrder{
		ID: model.NewUUID(), PurchaseOrderNo: "PO-001",
		SupplierID:    model.NewUUID(),
		CorrelationID: corr(),
		Status:        "draft",
		OrderDate:     time.Now(),
		TotalAmount:   1000,
		Currency:      "CNY",
	}
	mustCreate(t, db, &po)

	// ProductionOrder
	mustCreate(t, db, &model.ProductionOrder{
		ID: model.NewUUID(), ProductionOrderNo: "MO-001",
		ProductID:     prod.ID,
		CorrelationID: corr(),
		Status:        "planned",
		PlannedQty:    100,
		ActualQty:     0,
	})

	// QualityInspection
	mustCreate(t, db, &model.QualityInspection{
		ID: model.NewUUID(), InspectionNo: "QR-001",
		InspectionType: "IQC", SourceType: "purchase_order",
		SourceID:       model.NewUUID(),
		CorrelationID:  ptrID(corr()),
		Result:         "pending",
		DefectCount:    0,
		InspectionDate: time.Now(),
	})

	// Inventory
	mustCreate(t, db, &model.Inventory{
		ID: model.NewUUID(), MaterialID: mat.ID, WarehouseID: whRAW.ID,
		LotNo: "LOT-001", Quantity: 50,
	})

	// BOM + BOMItem
	bom := model.BOM{
		ID: model.NewUUID(), ProductID: &prod.ID, Version: "1.0", IsActive: true,
	}
	mustCreate(t, db, &bom)
	mustCreate(t, db, &model.BOMItem{
		ID: model.NewUUID(), BOMID: bom.ID, MaterialID: mat.ID,
		Quantity: 10, Unit: "pcs",
	})

	// Customer
	mustCreate(t, db, &model.Customer{
		ID: model.NewUUID(), Code: "CUST-001", Name: "客户A",
		ContactName: "李四", ContactPhone: "13900000001", Address: "地址1",
	})

	// SalesOrder
	so := model.SalesOrder{
		ID: model.NewUUID(), SalesOrderNo: "SO-001",
		CustomerID:    model.NewUUID(),
		CorrelationID: corr(),
		Status:        "draft",
		TotalAmount:   5000,
		Currency:      "CNY",
	}
	mustCreate(t, db, &so)

	// Shipment
	mustCreate(t, db, &model.Shipment{
		ID: model.NewUUID(), ShipmentNo: "SH-001",
		CorrelationID: corr(),
		Carrier:       "顺丰", TrackingNo: "TRACK-001",
		Status: "created",
	})

	// OutboundOrder
	mustCreate(t, db, &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB-001",
		CorrelationID: corr(),
		MaterialID:    mat.ID, WarehouseID: whFG.ID,
		Quantity: 20, LotNo: "LOT-OB-001",
		Status: "draft",
	})

	// Project
	mustCreate(t, db, &model.Project{
		ID: model.NewUUID(), Code: "PRJ-001", Name: "项目A",
		FlowLineID: "standard", Status: "active",
		CurrentStage: "procurement", RootCorrelationID: corr(),
	})

	// FieldDocuments (one per module type)
	for _, mt := range []string{"delivery_receipt", "installation", "acceptance", "asset"} {
		mustCreate(t, db, &model.FieldDocument{
			ID: model.NewUUID(), ModuleType: mt,
			FieldDocNo:    fmt.Sprintf("FD-%s-001", mt),
			CorrelationID: corr(), Status: "draft",
		})
	}

	// Invoice
	issueDate := time.Now()
	mustCreate(t, db, &model.Invoice{
		ID: model.NewUUID(), InvoiceNo: "INV-001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID:      model.NewUUID(),
		CorrelationID:    ptrID(corr()),
		TotalAmount:      3000,
		TaxRate:          0.13,
		AmountExclTax:    2654.87,
		TaxAmount:        345.13,
		Status:           "draft",
		IssueDate:        &issueDate,
		InvoiceKind:      "digital_normal",
		InvoiceDirection: "sales",
	})

	// Payment
	mustCreate(t, db, &model.Payment{
		ID: model.NewUUID(), PaymentNo: "PAY-001",
		InvoiceID:     model.NewUUID(),
		Amount:        1500,
		PaymentMethod: "bank_transfer",
		PaidAt:        time.Now(),
	})

	// Contract
	mustCreate(t, db, &model.Contract{
		ID: model.NewUUID(), ContractNo: "CT-001",
		Title: "合同A", ContractType: "purchase",
		CorrelationID: corr(),
		TotalAmount:   10000,
		Currency:      "CNY",
		Status:        "draft",
	})
}

func ptrID(id model.ID) *model.ID { return &id }

// =============================================================================
// NewService 测试
// =============================================================================

func TestNewService(t *testing.T) {
	svc, _ := newTestService(t)
	if svc == nil {
		t.Fatal("NewService returned nil")
	}
	if svc.db == nil {
		t.Error("db should not be nil")
	}
}

// =============================================================================
// GenerateTemplate 测试
// =============================================================================

func TestGenerateTemplate_Success(t *testing.T) {
	svc, _ := newTestService(t)

	importable := []string{
		"suppliers", "materials", "products", "boms", "quality_inspections",
		"field_delivery_receipts", "field_installations", "field_acceptances", "field_assets",
	}
	for _, entityType := range importable {
		t.Run(entityType, func(t *testing.T) {
			data, fileName, contentType, err := svc.GenerateTemplate(entityType)
			if err != nil {
				t.Fatalf("GenerateTemplate(%q) error: %v", entityType, err)
			}
			if len(data) == 0 {
				t.Error("data should not be empty")
			}
			if fileName == "" {
				t.Error("fileName should not be empty")
			}
			if contentType != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
				t.Errorf("contentType = %q", contentType)
			}
		})
	}
}

func TestGenerateTemplate_Unsupported(t *testing.T) {
	svc, _ := newTestService(t)

	// Non-importable (exportable only)
	_, _, _, err := svc.GenerateTemplate("purchase_orders")
	if err != ErrUnsupported {
		t.Errorf("non-importable: error = %v, want ErrUnsupported", err)
	}

	// Unknown entity
	_, _, _, err = svc.GenerateTemplate("unknown_entity")
	if err != ErrUnsupported {
		t.Errorf("unknown: error = %v, want ErrUnsupported", err)
	}
}

// =============================================================================
// Export 测试
// =============================================================================

func TestExport_AllEntities(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	exportable := []string{
		"suppliers", "materials", "products", "purchase_orders", "production_orders",
		"quality_inspections", "inventory", "boms", "customers", "sales_orders",
		"shipments", "outbound_orders", "projects",
		"field_delivery_receipts", "field_installations", "field_acceptances", "field_assets",
		"invoices", "payments", "contracts",
	}

	for _, entityType := range exportable {
		for _, format := range []string{"json", "xlsx", "csv"} {
			testName := fmt.Sprintf("%s/%s", entityType, format)
			t.Run(testName, func(t *testing.T) {
				data, fileName, contentType, err := svc.Export(ctx, entityType, format, ExportFilter{})
				if err != nil {
					t.Fatalf("Export(%q, %q) error: %v", entityType, format, err)
				}
				if len(data) == 0 {
					t.Error("data should not be empty")
				}
				if fileName == "" {
					t.Error("fileName should not be empty")
				}
				if contentType == "" {
					t.Error("contentType should not be empty")
				}
			})
		}
	}
}

func TestExport_DefaultFormatIsCSV(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	// Empty format → default CSV
	data, fileName, _, err := svc.Export(ctx, "suppliers", "", ExportFilter{})
	if err != nil {
		t.Fatalf("Export default format error: %v", err)
	}
	if len(data) == 0 {
		t.Error("data should not be empty")
	}
	if !strings.HasSuffix(fileName, ".csv") {
		t.Errorf("fileName = %q, want .csv suffix", fileName)
	}
}

func TestExport_Unsupported(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, _, _, err := svc.Export(ctx, "unknown_entity", "json", ExportFilter{})
	if err != ErrUnsupported {
		t.Errorf("error = %v, want ErrUnsupported", err)
	}
}

func TestExport_WithStatusFilter(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	// Export purchase_orders with status filter
	data, _, _, err := svc.Export(ctx, "purchase_orders", "json", ExportFilter{Status: "draft"})
	if err != nil {
		t.Fatalf("Export with filter error: %v", err)
	}
	if len(data) == 0 {
		t.Error("data should not be empty")
	}
}

func TestExport_WithScopedFilter(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	// Scoped filter adds "_筛选" to filename
	_, fileName, _, err := svc.Export(ctx, "purchase_orders", "csv", ExportFilter{Status: "draft"})
	if err != nil {
		t.Fatalf("Export scoped error: %v", err)
	}
	if !strings.Contains(fileName, "筛选") {
		t.Errorf("fileName = %q, want '筛选' in name", fileName)
	}
}

func TestExport_WithIDsFilter(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	// Export customers with IDs filter
	var cust model.Customer
	if err := db.First(&cust).Error; err != nil {
		t.Fatalf("query customer: %v", err)
	}

	data, _, _, err := svc.Export(ctx, "customers", "json", ExportFilter{IDs: []model.ID{cust.ID}})
	if err != nil {
		t.Fatalf("Export with IDs error: %v", err)
	}
	if len(data) == 0 {
		t.Error("data should not be empty")
	}
}

func TestExport_EmptyData(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	// Export entity with no data
	data, _, _, err := svc.Export(ctx, "suppliers", "json", ExportFilter{})
	if err != nil {
		t.Fatalf("Export empty data error: %v", err)
	}
	if len(data) == 0 {
		t.Error("data should not be empty even with no rows (json wrapper)")
	}
}

func TestExport_PaymentsWithInvoice(t *testing.T) {
	svc, db := newTestService(t)
	seedAll(t, db)
	ctx := context.Background()

	// Create payment linked to invoice
	inv := model.Invoice{
		ID: model.NewUUID(), InvoiceNo: "INV-PAY-001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID:      model.NewUUID(),
		TotalAmount:      500,
		InvoiceKind:      "digital_normal",
		InvoiceDirection: "sales",
		Status:           "draft",
	}
	mustCreate(t, db, &inv)
	mustCreate(t, db, &model.Payment{
		ID: model.NewUUID(), PaymentNo: "PAY-002",
		InvoiceID: inv.ID, Amount: 500, PaymentMethod: "cash",
		PaidAt: time.Now(),
	})

	data, _, _, err := svc.Export(ctx, "payments", "json", ExportFilter{})
	if err != nil {
		t.Fatalf("Export payments error: %v", err)
	}
	if len(data) == 0 {
		t.Error("data should not be empty")
	}
}

// =============================================================================
// Import 测试
// =============================================================================

func TestImport_Suppliers(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "编码,名称,联系人,电话\nSUP-IMP-001,导入供应商1,王五,13800001111\nSUP-IMP-002,导入供应商2,赵六,13800002222"
	result, err := svc.Import(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import suppliers error: %v", err)
	}
	if result.TotalRows != 2 {
		t.Errorf("TotalRows = %d, want 2", result.TotalRows)
	}
	if result.SuccessRows != 2 {
		t.Errorf("SuccessRows = %d, want 2", result.SuccessRows)
	}
	if result.FailedRows != 0 {
		t.Errorf("FailedRows = %d, want 0", result.FailedRows)
	}

	// Verify records created
	var count int64
	db.Model(&model.Supplier{}).Where("code LIKE ?", "SUP-IMP-%").Count(&count)
	if count != 2 {
		t.Errorf("created suppliers = %d, want 2", count)
	}
}

func TestImport_Suppliers_UpdateExisting(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Pre-create a supplier
	mustCreate(t, db, &model.Supplier{
		ID: model.NewUUID(), Code: "SUP-UPD-001", Name: "原名", Status: "active",
	})

	// Import with same code → should update
	csvContent := "编码,名称,联系人,电话\nSUP-UPD-001,更新名,新联系人,13900009999"
	result, err := svc.Import(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import update error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}

	var sup model.Supplier
	db.Where("code = ?", "SUP-UPD-001").First(&sup)
	if sup.Name != "更新名" {
		t.Errorf("Name = %q, want '更新名'", sup.Name)
	}
	if sup.ContactName != "新联系人" {
		t.Errorf("ContactName = %q, want '新联系人'", sup.ContactName)
	}
}

func TestImport_Suppliers_MissingRequired(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Missing name
	csvContent := "编码,名称\nSUP-ERR-001,"
	result, err := svc.Import(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import error: %v", err)
	}
	if result.FailedRows != 1 {
		t.Errorf("FailedRows = %d, want 1", result.FailedRows)
	}
	if result.SuccessRows != 0 {
		t.Errorf("SuccessRows = %d, want 0", result.SuccessRows)
	}
}

func TestImport_Materials(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "编码,名称,规格,单位,分类\nMAT-IMP-001,导入物料1,规格A,kg,金属\nMAT-IMP-002,导入物料2,,pcs,"
	result, err := svc.Import(ctx, "materials", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import materials error: %v", err)
	}
	if result.SuccessRows != 2 {
		t.Errorf("SuccessRows = %d, want 2", result.SuccessRows)
	}

	// Verify unit defaults to "pcs" when empty
	var mat model.Material
	db.Where("code = ?", "MAT-IMP-002").First(&mat)
	if mat.Unit != "pcs" {
		t.Errorf("Unit = %q, want 'pcs' (default)", mat.Unit)
	}
}

func TestImport_Products(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "编码,名称,规格,单位,分类\nPROD-IMP-001,导入产品1,规格P1,台,成品"
	result, err := svc.Import(ctx, "products", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import products error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}

	var count int64
	db.Model(&model.Product{}).Where("code = ?", "PROD-IMP-001").Count(&count)
	if count != 1 {
		t.Errorf("created products = %d, want 1", count)
	}
}

func TestImport_BOMs(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Pre-create product and material
	mustCreate(t, db, &model.Product{ID: model.NewUUID(), Code: "PROD-BOM-001", Name: "BOM产品"})
	mustCreate(t, db, &model.Material{ID: model.NewUUID(), Code: "MAT-BOM-001", Name: "BOM物料", Unit: "pcs"})

	csvContent := "产品编码,版本,物料编码,用量,单位\nPROD-BOM-001,1.0,MAT-BOM-001,5,pcs"
	result, err := svc.Import(ctx, "boms", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import boms error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}

	var count int64
	db.Model(&model.BOMItem{}).Count(&count)
	if count != 1 {
		t.Errorf("created bom_items = %d, want 1", count)
	}
}

func TestImport_BOMs_ProductNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "产品编码,版本,物料编码,用量,单位\nNONEXIST,1.0,MAT-X,5,pcs"
	result, err := svc.Import(ctx, "boms", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import error: %v", err)
	}
	if result.FailedRows != 1 {
		t.Errorf("FailedRows = %d, want 1", result.FailedRows)
	}
}

func TestImport_BOMs_InvalidQty(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	mustCreate(t, db, &model.Product{ID: model.NewUUID(), Code: "PROD-BOM-QTY", Name: "产品QTY"})
	mustCreate(t, db, &model.Material{ID: model.NewUUID(), Code: "MAT-BOM-QTY", Name: "物料QTY", Unit: "pcs"})

	csvContent := "产品编码,版本,物料编码,用量,单位\nPROD-BOM-QTY,1.0,MAT-BOM-QTY,0,pcs"
	result, err := svc.Import(ctx, "boms", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import error: %v", err)
	}
	if result.FailedRows != 1 {
		t.Errorf("FailedRows = %d, want 1 (qty <= 0)", result.FailedRows)
	}
}

func TestImport_QualityInspections(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "检验单号,类型,结果,缺陷数\nQR-IMP-001,IQC,pass,0\nQR-IMP-002,FQC,pending,3"
	result, err := svc.Import(ctx, "quality_inspections", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import inspections error: %v", err)
	}
	if result.SuccessRows != 2 {
		t.Errorf("SuccessRows = %d, want 2", result.SuccessRows)
	}

	var count int64
	db.Model(&model.QualityInspection{}).Where("inspection_no LIKE ?", "QR-IMP-%").Count(&count)
	if count != 2 {
		t.Errorf("created inspections = %d, want 2", count)
	}
}

func TestImport_QualityInspections_AutoNumber(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// No inspection_no → auto-generated
	csvContent := "类型,结果\nIQC,pass"
	result, err := svc.Import(ctx, "quality_inspections", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import auto-number error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}

	var insp model.QualityInspection
	if err := db.First(&insp).Error; err != nil {
		t.Fatalf("query inspection: %v", err)
	}
	if insp.InspectionNo == "" {
		t.Error("InspectionNo should be auto-generated")
	}
}

func TestImport_FieldDocuments(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	entityTypes := []string{
		"field_delivery_receipts", "field_installations",
		"field_acceptances", "field_assets",
	}
	for _, et := range entityTypes {
		t.Run(et, func(t *testing.T) {
			csvContent := fmt.Sprintf("单号,状态,链路 ID,备注\nFD-IMP-%s-001,draft,corr-001,测试备注", et)
			result, err := svc.Import(ctx, et, strings.NewReader(csvContent), userID)
			if err != nil {
				t.Fatalf("Import %s error: %v", et, err)
			}
			if result.SuccessRows != 1 {
				t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
			}
		})
	}
}

func TestImport_FieldDocuments_MissingDocNo(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "单号,状态\n,draft"
	result, err := svc.Import(ctx, "field_delivery_receipts", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import error: %v", err)
	}
	if result.FailedRows != 1 {
		t.Errorf("FailedRows = %d, want 1", result.FailedRows)
	}
}

func TestImport_FieldDocuments_UpdateExisting(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Pre-create a field document
	mustCreate(t, db, &model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt",
		FieldDocNo: "FD-UPD-001", CorrelationID: corr(), Status: "draft",
	})

	// Import with same doc_no → should update
	csvContent := "单号,状态,备注\nFD-UPD-001,confirmed,更新备注"
	result, err := svc.Import(ctx, "field_delivery_receipts", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("Import update error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}

	var fd model.FieldDocument
	db.Where("field_doc_no = ?", "FD-UPD-001").First(&fd)
	if fd.Status != "confirmed" {
		t.Errorf("Status = %q, want 'confirmed'", fd.Status)
	}
	if fd.Remark != "更新备注" {
		t.Errorf("Remark = %q, want '更新备注'", fd.Remark)
	}
}

func TestImport_UnsupportedEntity(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	_, err := svc.Import(ctx, "unknown_entity", strings.NewReader("a,b\n1,2"), userID)
	if err != ErrUnsupported {
		t.Errorf("error = %v, want ErrUnsupported", err)
	}
}

func TestImport_NonImportableEntity(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// purchase_orders is exportable but not importable
	_, err := svc.Import(ctx, "purchase_orders", strings.NewReader("a,b\n1,2"), userID)
	if err != ErrUnsupported {
		t.Errorf("error = %v, want ErrUnsupported", err)
	}
}

func TestImport_EmptyFile(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Only header, no data rows
	csvContent := "编码,名称"
	_, err := svc.Import(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err == nil {
		t.Error("expected error for empty file")
	}
}

func TestImport_InvalidCSV(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Invalid CSV (unterminated quoted field causes parse error)
	_, err := svc.Import(ctx, "suppliers", strings.NewReader("编码,名称\n\"unterminated"), userID)
	if err == nil {
		t.Error("expected error for malformed CSV")
	}
}

// =============================================================================
// BatchImport 测试
// =============================================================================

func TestBatchImport_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	csvContent := "编码,名称\nBI-001,批量导入1\nBI-002,批量导入2"
	result, err := svc.BatchImport(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("BatchImport error: %v", err)
	}
	if result.SuccessRows != 2 {
		t.Errorf("SuccessRows = %d, want 2", result.SuccessRows)
	}

	var count int64
	db.Model(&model.Supplier{}).Where("code LIKE ?", "BI-%").Count(&count)
	if count != 2 {
		t.Errorf("created suppliers = %d, want 2", count)
	}
}

func TestBatchImport_PartialFailure(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// One valid, one invalid (missing name)
	csvContent := "编码,名称\nBI-PARTIAL-001,有效供应商\nBI-PARTIAL-002,"
	result, err := svc.BatchImport(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err != nil {
		t.Fatalf("BatchImport partial error: %v", err)
	}
	if result.SuccessRows != 1 {
		t.Errorf("SuccessRows = %d, want 1", result.SuccessRows)
	}
	if result.FailedRows != 1 {
		t.Errorf("FailedRows = %d, want 1", result.FailedRows)
	}
}

func TestBatchImport_AllFail(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// All rows missing required fields
	csvContent := "编码,名称\n,"
	_, err := svc.BatchImport(ctx, "suppliers", strings.NewReader(csvContent), userID)
	if err == nil {
		t.Error("expected error when all rows fail")
	}
}

func TestBatchImport_Unsupported(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	_, err := svc.BatchImport(ctx, "unknown", strings.NewReader("a\n1"), userID)
	if err != ErrUnsupported {
		t.Errorf("error = %v, want ErrUnsupported", err)
	}
}

// =============================================================================
// BatchOperate 测试
// =============================================================================

func TestBatchOperate_PurchaseOrders(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Create draft order for approve
	po1 := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-BA-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po1)

	result, err := svc.BatchOperate(ctx, "purchase_orders", "approve", []string{po1.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate approve error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	// Verify status changed
	var updated model.PurchaseOrder
	db.First(&updated, "id = ?", po1.ID)
	if updated.Status != "approved" {
		t.Errorf("Status = %q, want 'approved'", updated.Status)
	}
}

func TestBatchOperate_PurchaseOrders_Revise(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	po := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-REV-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "approved", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po)

	result, err := svc.BatchOperate(ctx, "purchase_orders", "revise", []string{po.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate revise error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	var updated model.PurchaseOrder
	db.First(&updated, "id = ?", po.ID)
	if updated.Status != "draft" {
		t.Errorf("Status = %q, want 'draft'", updated.Status)
	}
}

func TestBatchOperate_PurchaseOrders_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	po := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-DEL-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po)

	result, err := svc.BatchOperate(ctx, "purchase_orders", "delete", []string{po.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_PurchaseOrders_WrongStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// draft order (succeeds approve) + approved order (fails approve)
	po1 := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-WS-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po1)
	po2 := model.PurchaseOrder{
		ID: model.NewID("2"), PurchaseOrderNo: "PO-WS-002",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "approved", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po2)

	result, err := svc.BatchOperate(ctx, "purchase_orders", "approve", []string{po1.ID.String(), po2.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate wrong status error: %v", err)
	}
	if result.FailedCount != 1 {
		t.Errorf("FailedCount = %d, want 1", result.FailedCount)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_PurchaseOrders_UnsupportedAction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	po := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-UA-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po)

	// unsupported action: all operations fail → BatchOperate returns error
	_, err := svc.BatchOperate(ctx, "purchase_orders", "unknown_action", []string{po.ID.String()}, userID)
	if err == nil {
		t.Error("expected error for unsupported action (all operations fail)")
	}
}

func TestBatchOperate_ProductionOrders(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	tests := []struct {
		name       string
		action     string
		initStatus string
		wantStatus string
	}{
		{"release", "release", "planned", "released"},
		{"revise_from_released", "revise", "released", "planned"},
		{"revise_from_in_progress", "revise", "in_progress", "planned"},
		{"pause", "pause", "in_progress", "paused"},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			po := model.ProductionOrder{
				ID: model.NewID(fmt.Sprintf("%d", i+1)), ProductionOrderNo: fmt.Sprintf("MO-BA-%s", tt.name),
				ProductID: model.NewUUID(), CorrelationID: corr(),
				Status: tt.initStatus, PlannedQty: 10,
			}
			mustCreate(t, db, &po)

			result, err := svc.BatchOperate(ctx, "production_orders", tt.action, []string{po.ID.String()}, userID)
			if err != nil {
				t.Fatalf("BatchOperate %s error: %v", tt.action, err)
			}
			if result.SuccessCount != 1 {
				t.Fatalf("SuccessCount = %d, want 1", result.SuccessCount)
			}

			var updated model.ProductionOrder
			db.First(&updated, "id = ?", po.ID)
			if updated.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", updated.Status, tt.wantStatus)
			}
		})
	}
}

func TestBatchOperate_ProductionOrders_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	po := model.ProductionOrder{
		ID: model.NewID("1"), ProductionOrderNo: "MO-DEL-001",
		ProductID: model.NewUUID(), CorrelationID: corr(),
		Status: "planned", PlannedQty: 10,
	}
	mustCreate(t, db, &po)

	result, err := svc.BatchOperate(ctx, "production_orders", "delete", []string{po.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_ProductionOrders_WrongStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// planned order (succeeds release) + released order (fails release)
	po1 := model.ProductionOrder{
		ID: model.NewID("1"), ProductionOrderNo: "MO-WS-001",
		ProductID: model.NewUUID(), CorrelationID: corr(),
		Status: "planned", PlannedQty: 10,
	}
	mustCreate(t, db, &po1)
	po2 := model.ProductionOrder{
		ID: model.NewID("2"), ProductionOrderNo: "MO-WS-002",
		ProductID: model.NewUUID(), CorrelationID: corr(),
		Status: "released", PlannedQty: 10,
	}
	mustCreate(t, db, &po2)

	result, err := svc.BatchOperate(ctx, "production_orders", "release", []string{po1.ID.String(), po2.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate error: %v", err)
	}
	if result.FailedCount != 1 {
		t.Errorf("FailedCount = %d, want 1", result.FailedCount)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_Inspections(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	tests := []struct {
		name       string
		action     string
		initResult string
		wantResult string
	}{
		{"submit", "submit", "pending", "passed"},
		{"void", "void", "pending", "void"},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			insp := model.QualityInspection{
				ID: model.NewID(fmt.Sprintf("%d", i+1)), InspectionNo: fmt.Sprintf("QR-BA-%s", tt.name),
				InspectionType: "IQC", SourceType: "manual",
				SourceID:       model.NewUUID(),
				Result:         tt.initResult,
				InspectionDate: time.Now(),
			}
			mustCreate(t, db, &insp)

			result, err := svc.BatchOperate(ctx, "quality_inspections", tt.action, []string{insp.ID.String()}, userID)
			if err != nil {
				t.Fatalf("BatchOperate %s error: %v", tt.action, err)
			}
			if result.SuccessCount != 1 {
				t.Fatalf("SuccessCount = %d, want 1", result.SuccessCount)
			}

			var updated model.QualityInspection
			db.First(&updated, "id = ?", insp.ID)
			if updated.Result != tt.wantResult {
				t.Errorf("Result = %q, want %q", updated.Result, tt.wantResult)
			}
		})
	}
}

func TestBatchOperate_Inspections_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	insp := model.QualityInspection{
		ID: model.NewID("1"), InspectionNo: "QR-DEL-001",
		InspectionType: "IQC", SourceType: "manual",
		SourceID: model.NewUUID(), Result: "pending",
		InspectionDate: time.Now(),
	}
	mustCreate(t, db, &insp)

	result, err := svc.BatchOperate(ctx, "quality_inspections", "delete", []string{insp.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_OutboundOrders(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// confirm: draft → confirmed
	ob := model.OutboundOrder{
		ID: model.NewID("1"), OutboundOrderNo: "OB-BA-001",
		CorrelationID: corr(), MaterialID: model.NewUUID(),
		WarehouseID: model.NewUUID(), Quantity: 10, LotNo: "L1",
		Status: "draft",
	}
	mustCreate(t, db, &ob)

	result, err := svc.BatchOperate(ctx, "outbound_orders", "confirm", []string{ob.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate confirm error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	// revise: confirmed → draft
	result, err = svc.BatchOperate(ctx, "outbound_orders", "revise", []string{ob.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate revise error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	var updated model.OutboundOrder
	db.First(&updated, "id = ?", ob.ID)
	if updated.Status != "draft" {
		t.Errorf("Status = %q, want 'draft'", updated.Status)
	}
}

func TestBatchOperate_OutboundOrders_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	ob := model.OutboundOrder{
		ID: model.NewID("1"), OutboundOrderNo: "OB-DEL-001",
		CorrelationID: corr(), MaterialID: model.NewUUID(),
		WarehouseID: model.NewUUID(), Quantity: 10, LotNo: "L1",
		Status: "draft",
	}
	mustCreate(t, db, &ob)

	result, err := svc.BatchOperate(ctx, "outbound_orders", "delete", []string{ob.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_SalesOrders(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// confirm: draft → confirmed
	so := model.SalesOrder{
		ID: model.NewID("1"), SalesOrderNo: "SO-BA-001",
		CustomerID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", TotalAmount: 100,
	}
	mustCreate(t, db, &so)

	result, err := svc.BatchOperate(ctx, "sales_orders", "confirm", []string{so.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate confirm error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	// void: create a new draft order and void it
	so2 := model.SalesOrder{
		ID: model.NewID("2"), SalesOrderNo: "SO-BA-002",
		CustomerID: model.NewUUID(), CorrelationID: corr(),
		Status: "draft", TotalAmount: 200,
	}
	mustCreate(t, db, &so2)

	result, err = svc.BatchOperate(ctx, "sales_orders", "void", []string{so2.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate void error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_Invoices(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// issue: draft → issued
	inv := model.Invoice{
		ID: model.NewID("1"), InvoiceNo: "INV-BA-001",
		InvoiceType: "sales", ReferenceType: "sales_order",
		ReferenceID: model.NewUUID(), TotalAmount: 500,
		InvoiceKind: "digital_normal", InvoiceDirection: "sales",
		Status: "draft",
	}
	mustCreate(t, db, &inv)

	result, err := svc.BatchOperate(ctx, "invoices", "issue", []string{inv.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate issue error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_Suppliers(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	sup := model.Supplier{ID: model.NewID("1"), Code: "SUP-BA-001", Name: "供应商", Status: "active"}
	mustCreate(t, db, &sup)

	// disable
	result, err := svc.BatchOperate(ctx, "suppliers", "disable", []string{sup.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate disable error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}

	var updated model.Supplier
	db.First(&updated, "id = ?", sup.ID)
	if updated.Status != "inactive" {
		t.Errorf("Status = %q, want 'inactive'", updated.Status)
	}

	// enable
	result, err = svc.BatchOperate(ctx, "suppliers", "enable", []string{sup.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate enable error: %v", err)
	}

	db.First(&updated, "id = ?", sup.ID)
	if updated.Status != "active" {
		t.Errorf("Status = %q, want 'active'", updated.Status)
	}
}

func TestBatchOperate_Suppliers_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	sup := model.Supplier{ID: model.NewID("1"), Code: "SUP-DEL-001", Name: "删除供应商", Status: "active"}
	mustCreate(t, db, &sup)

	result, err := svc.BatchOperate(ctx, "suppliers", "delete", []string{sup.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_Materials_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	mat := model.Material{ID: model.NewID("1"), Code: "MAT-DEL-001", Name: "删除物料", Unit: "pcs"}
	mustCreate(t, db, &mat)

	result, err := svc.BatchOperate(ctx, "materials", "delete", []string{mat.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_Materials_UnsupportedAction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	mat := model.Material{ID: model.NewID("1"), Code: "MAT-UA-001", Name: "test-material", Unit: "pcs"}
	mustCreate(t, db, &mat)

	// unsupported action: all operations fail, BatchOperate returns error
	_, err := svc.BatchOperate(ctx, "materials", "approve", []string{mat.ID.String()}, userID)
	if err == nil {
		t.Error("expected error for unsupported action (all operations fail)")
	}
}
func TestBatchOperate_Customers_Delete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	cust := model.Customer{ID: model.NewID("1"), Code: "CUST-DEL-001", Name: "删除客户"}
	mustCreate(t, db, &cust)

	result, err := svc.BatchOperate(ctx, "customers", "delete", []string{cust.ID.String()}, userID)
	if err != nil {
		t.Fatalf("BatchOperate delete error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("SuccessCount = %d, want 1", result.SuccessCount)
	}
}

func TestBatchOperate_UnsupportedEntity(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	_, err := svc.BatchOperate(ctx, "unknown_entity", "approve", []string{"id1"}, userID)
	if err != ErrUnsupported {
		t.Errorf("error = %v, want ErrUnsupported", err)
	}
}

func TestBatchOperate_EmptyIDs(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	_, err := svc.BatchOperate(ctx, "suppliers", "disable", []string{}, userID)
	if err == nil {
		t.Error("expected error for empty IDs")
	}
}

func TestBatchOperate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// non-existent numeric ID: all operations fail, BatchOperate returns error
	_, err := svc.BatchOperate(ctx, "suppliers", "delete", []string{"99999"}, userID)
	if err == nil {
		t.Error("expected error for not found (all operations fail)")
	}
}
func TestBatchOperate_AllFail(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Create an approved order, then try to approve (wrong status)
	po := model.PurchaseOrder{
		ID: model.NewID("1"), PurchaseOrderNo: "PO-AF-001",
		SupplierID: model.NewUUID(), CorrelationID: corr(),
		Status: "approved", OrderDate: time.Now(),
	}
	mustCreate(t, db, &po)

	_, err := svc.BatchOperate(ctx, "purchase_orders", "approve", []string{po.ID.String()}, userID)
	if err == nil {
		t.Error("expected error when all operations fail")
	}
}

func TestBatchOperate_MultipleIDs(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	userID := model.NewUUID()

	// Create 3 draft orders
	var ids []string
	for i := 0; i < 3; i++ {
		po := model.PurchaseOrder{
			ID: model.NewID(fmt.Sprintf("%d", i+1)), PurchaseOrderNo: fmt.Sprintf("PO-MULTI-%03d", i),
			SupplierID: model.NewUUID(), CorrelationID: corr(),
			Status: "draft", OrderDate: time.Now(),
		}
		mustCreate(t, db, &po)
		ids = append(ids, po.ID.String())
	}

	result, err := svc.BatchOperate(ctx, "purchase_orders", "approve", ids, userID)
	if err != nil {
		t.Fatalf("BatchOperate multiple error: %v", err)
	}
	if result.SuccessCount != 3 {
		t.Errorf("SuccessCount = %d, want 3", result.SuccessCount)
	}
	if result.TotalCount != 3 {
		t.Errorf("TotalCount = %d, want 3", result.TotalCount)
	}
}

// =============================================================================
// 辅助函数单元测试
// =============================================================================

func TestContains(t *testing.T) {
	tests := []struct {
		slice []string
		item  string
		want  bool
	}{
		{[]string{"a", "b", "c"}, "b", true},
		{[]string{"a", "b", "c"}, "d", false},
		{[]string{}, "a", false},
		{[]string{"a"}, "a", true},
		{[]string{"a"}, "b", false},
	}
	for _, tt := range tests {
		got := contains(tt.slice, tt.item)
		if got != tt.want {
			t.Errorf("contains(%v, %q) = %v, want %v", tt.slice, tt.item, got, tt.want)
		}
	}
}

func TestMapHeader(t *testing.T) {
	cols := []Column{
		{Key: "code", Label: "编码"},
		{Key: "name", Label: "名称"},
		{Key: "phone", Label: "电话"},
	}

	t.Run("match by label", func(t *testing.T) {
		headers := []string{"编码", "名称", "电话"}
		m := mapHeader(headers, cols)
		if m["code"] != 0 {
			t.Errorf("code index = %d, want 0", m["code"])
		}
		if m["name"] != 1 {
			t.Errorf("name index = %d, want 1", m["name"])
		}
		if m["phone"] != 2 {
			t.Errorf("phone index = %d, want 2", m["phone"])
		}
	})

	t.Run("match by key", func(t *testing.T) {
		headers := []string{"code", "name", "phone"}
		m := mapHeader(headers, cols)
		if m["code"] != 0 {
			t.Errorf("code index = %d, want 0", m["code"])
		}
	})

	t.Run("with BOM prefix", func(t *testing.T) {
		headers := []string{"\xEF\xBB\xBF编码", "名称"}
		m := mapHeader(headers, cols)
		if m["code"] != 0 {
			t.Errorf("code index = %d, want 0 (BOM stripped)", m["code"])
		}
	})

	t.Run("with whitespace", func(t *testing.T) {
		headers := []string{"  编码  ", "  名称  "}
		m := mapHeader(headers, cols)
		if m["code"] != 0 {
			t.Errorf("code index = %d, want 0 (trimmed)", m["code"])
		}
	})

	t.Run("no match", func(t *testing.T) {
		headers := []string{"unknown", "other"}
		m := mapHeader(headers, cols)
		if len(m) != 0 {
			t.Errorf("map should be empty, got %v", m)
		}
	})
}

func TestFieldModuleType(t *testing.T) {
	tests := []struct {
		entityType string
		want       string
	}{
		{"field_delivery_receipts", "delivery_receipt"},
		{"field_installations", "installation"},
		{"field_acceptances", "acceptance"},
		{"field_assets", "asset"},
		{"unknown", "unknown"},
	}
	for _, tt := range tests {
		got := fieldModuleType(tt.entityType)
		if got != tt.want {
			t.Errorf("fieldModuleType(%q) = %q, want %q", tt.entityType, got, tt.want)
		}
	}
}

func TestPtrTime(t *testing.T) {
	now := time.Now()
	p := ptrTime(now)
	if p == nil {
		t.Fatal("ptrTime returned nil")
	}
	if !p.Equal(now) {
		t.Errorf("ptrTime = %v, want %v", *p, now)
	}
}

// =============================================================================
// Registry / GetEntityDef 测试
// =============================================================================

func TestGetEntityDef(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		def, ok := GetEntityDef("suppliers")
		if !ok {
			t.Fatal("expected to find 'suppliers'")
		}
		if def.Key != "suppliers" {
			t.Errorf("Key = %q, want 'suppliers'", def.Key)
		}
		if def.Label != "供应商" {
			t.Errorf("Label = %q, want '供应商'", def.Label)
		}
		if !def.Exportable {
			t.Error("Exportable should be true")
		}
		if !def.Importable {
			t.Error("Importable should be true")
		}
		if len(def.Columns) == 0 {
			t.Error("Columns should not be empty")
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, ok := GetEntityDef("nonexistent")
		if ok {
			t.Error("expected not found")
		}
	})
}

func TestRegistry_AllExportable(t *testing.T) {
	for _, def := range Registry {
		if !def.Exportable {
			t.Errorf("Registry entry %q should be exportable", def.Key)
		}
		if def.Label == "" {
			t.Errorf("Registry entry %q has empty Label", def.Key)
		}
		if len(def.Columns) == 0 {
			t.Errorf("Registry entry %q has no Columns", def.Key)
		}
	}
}

// =============================================================================
// Labels 测试 (formatExportValue, statusLabel, entityStatusLabels)
// =============================================================================

func TestFormatExportValue(t *testing.T) {
	tests := []struct {
		entityType string
		key        string
		raw        string
		want       string
	}{
		// Empty raw → empty
		{"suppliers", "status", "", ""},
		// Status with label
		{"suppliers", "status", "active", "启用"},
		{"suppliers", "status", "inactive", "停用"},
		{"purchase_orders", "status", "draft", "草稿"},
		{"purchase_orders", "status", "approved", "已审批"},
		{"production_orders", "status", "planned", "计划中"},
		{"quality_inspections", "result", "pass", "合格"},
		{"quality_inspections", "result", "fail", "不合格"},
		{"shipments", "status", "shipped", "已发货"},
		{"sales_orders", "status", "confirmed", "已确认"},
		{"outbound_orders", "status", "draft", "草稿"},
		{"projects", "status", "active", "进行中"},
		{"invoices", "status", "draft", "草稿"},
		{"field_delivery_receipts", "status", "draft", "草稿"},
		{"field_installations", "status", "confirmed", "已确认"},
		// Non-status key → returns raw
		{"suppliers", "code", "SUP-001", "SUP-001"},
		{"suppliers", "name", "供应商A", "供应商A"},
		// Status with unknown value → returns raw
		{"suppliers", "status", "unknown_status", "unknown_status"},
		// Unknown entity → returns raw
		{"unknown_entity", "status", "draft", "draft"},
	}

	for _, tt := range tests {
		got := formatExportValue(tt.entityType, tt.key, tt.raw)
		if got != tt.want {
			t.Errorf("formatExportValue(%q, %q, %q) = %q, want %q",
				tt.entityType, tt.key, tt.raw, got, tt.want)
		}
	}
}

func TestStatusLabel(t *testing.T) {
	// Non-status/result key → empty
	if label := statusLabel("suppliers", "code", "active"); label != "" {
		t.Errorf("statusLabel with non-status key = %q, want empty", label)
	}

	// Unknown entity → empty
	if label := statusLabel("unknown", "status", "draft"); label != "" {
		t.Errorf("statusLabel with unknown entity = %q, want empty", label)
	}

	// Unknown value → empty
	if label := statusLabel("suppliers", "status", "unknown"); label != "" {
		t.Errorf("statusLabel with unknown value = %q, want empty", label)
	}
}

func TestEntityStatusLabels(t *testing.T) {
	entities := []string{
		"suppliers", "purchase_orders", "production_orders", "quality_inspections",
		"shipments", "sales_orders", "outbound_orders", "projects", "invoices",
		"field_delivery_receipts", "field_installations", "field_acceptances", "field_assets",
	}
	for _, et := range entities {
		m := entityStatusLabels(et)
		if m == nil {
			t.Errorf("entityStatusLabels(%q) = nil, want map", et)
		}
		if len(m) == 0 {
			t.Errorf("entityStatusLabels(%q) is empty", et)
		}
	}

	// Unknown entity → nil
	if m := entityStatusLabels("unknown"); m != nil {
		t.Errorf("entityStatusLabels('unknown') = %v, want nil", m)
	}
}

// =============================================================================
// exportCSV 测试 (via Export with csv format)
// =============================================================================

func TestExportCSV_Output(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// Create suppliers with known data
	mustCreate(t, db, &model.Supplier{
		ID: model.NewUUID(), Code: "SUP-CSV-001", Name: "CSV供应商",
		ContactName: "联系人", ContactPhone: "13800000000", Status: "active",
	})

	data, _, _, err := svc.Export(ctx, "suppliers", "csv", ExportFilter{})
	if err != nil {
		t.Fatalf("Export CSV error: %v", err)
	}

	// Verify BOM
	if len(data) < 3 || data[0] != 0xEF || data[1] != 0xBB || data[2] != 0xBF {
		t.Error("CSV should start with UTF-8 BOM")
	}

	// Parse CSV and verify content
	r := csv.NewReader(bytes.NewReader(data[3:])) // skip BOM
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(rows) < 2 {
		t.Fatalf("CSV has %d rows, want at least 2 (header + data)", len(rows))
	}
	// Header should contain "编码"
	found := false
	for _, h := range rows[0] {
		if h == "编码" {
			found = true
		}
	}
	if !found {
		t.Errorf("CSV header missing '编码', got: %v", rows[0])
	}
}

// =============================================================================
// Export JSON 验证内容
// =============================================================================

func TestExport_JSON_Content(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	mustCreate(t, db, &model.Supplier{
		ID: model.NewUUID(), Code: "SUP-JSON-001", Name: "JSON供应商",
		Status: "active",
	})

	data, _, _, err := svc.Export(ctx, "suppliers", "json", ExportFilter{})
	if err != nil {
		t.Fatalf("Export JSON error: %v", err)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}

	if payload["entity"] != "suppliers" {
		t.Errorf("entity = %v, want 'suppliers'", payload["entity"])
	}
	if payload["label"] != "供应商" {
		t.Errorf("label = %v, want '供应商'", payload["label"])
	}
	rows, ok := payload["rows"].([]interface{})
	if !ok {
		t.Fatal("rows should be an array")
	}
	if len(rows) == 0 {
		t.Error("rows should not be empty")
	}
}
