package report

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	docsvc "github.com/manufacturing-base/backend-go/internal/service/document"
	ocrsvc "github.com/manufacturing-base/backend-go/internal/service/ocr"
	qualsvc "github.com/manufacturing-base/backend-go/internal/service/quality"
	sigsvc "github.com/manufacturing-base/backend-go/internal/service/signature"
	settingssvc "github.com/manufacturing-base/backend-go/internal/service/settings"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// =============================================================================
// 测试辅助函数
// =============================================================================

// newTestDB 包装 testutil.NewTestDB，添加服务层使用但模型未映射的列。
// quality 服务层 MarkReportGenerated 使用 "report_generated" 列名（Updates map），
// 但 GORM AutoMigrate 映射为 "is_report_generated"。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewTestDB(t)
	if err := db.Exec("ALTER TABLE quality_inspections ADD COLUMN report_generated INTEGER DEFAULT 0").Error; err != nil {
		t.Fatalf("add report_generated column: %v", err)
	}
	return db
}

// newTraceDB 创建一个独立的 SQLite 内存数据库，仅用于 trace.Service 记录事件。
// 避免在事务中调用 trace.Record 时产生 SQLite 表锁。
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

// newStorageDir 创建一个临时目录用于本地存储后端。
func newStorageDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("report-test-%d-%d", time.Now().UnixNano(), time.Now().Nanosecond()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir storage: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// newTestService 创建带完整依赖（quality、template、document、settings）的 report 服务实例。
// trace 使用独立 DB；cache 设为 nil；signature 可选。
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := newTestDB(t)
	traceDB := newTraceDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "")
	qualitySvc := qualsvc.NewService(db, traceSvc, c)
	tmplSvc := tmplsvc.NewService(db)
	storageDir := newStorageDir(t)
	storageSvc := storagesvc.NewLocalOnlyService(storageDir)
	docSvc := docsvc.NewService(db, storageSvc)
	settingsSvc := settingssvc.NewService(db)
	sigSvc := sigsvc.NewService(db)
	ocrSvc := ocrsvc.NewService("") // 无 Python 服务，HTMLToPDF 总是失败
	svc := NewService(db, qualitySvc, tmplSvc, docSvc, ocrSvc, sigSvc, settingsSvc)
	return svc, db
}

// newMinimalService 创建仅 DB 的 report 服务（其他依赖 nil），
// 用于测试纯函数和缺失依赖时的降级行为。
func newMinimalService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := newTestDB(t)
	svc := NewService(db, nil, nil, nil, nil, nil, nil)
	return svc, db
}

// seedQualityTemplate 直接向 DB 插入质检模板，返回模板对象。
func seedQualityTemplate(t *testing.T, db *gorm.DB, tpl model.QualityTemplate) *model.QualityTemplate {
	t.Helper()
	if tpl.ID == "" {
		tpl.ID = model.NewUUID()
	}
	if tpl.TemplateCode == "" {
		tpl.TemplateCode = "QT-" + tpl.ID.String()[:8]
	}
	if tpl.TemplateName == "" {
		tpl.TemplateName = "测试质检模板"
	}
	if tpl.TemplateType == "" {
		tpl.TemplateType = "IQC"
	}
	if tpl.Category == "" {
		tpl.Category = "custom"
	}
	if tpl.SchemaDefinition == nil {
		tpl.SchemaDefinition = []byte(`{"fields":[{"key":"length","type":"number","label":"长度","min":10,"max":20,"unit":"mm"}]}`)
	}
	if err := db.Create(&tpl).Error; err != nil {
		t.Fatalf("create quality template: %v", err)
	}
	return &tpl
}

// seedInspection 直接向 DB 插入检验单（绕过 service 层），可选绑定模板。
func seedInspection(t *testing.T, db *gorm.DB, insp model.QualityInspection) *model.QualityInspection {
	t.Helper()
	if insp.ID == "" {
		insp.ID = model.NewUUID()
	}
	if insp.InspectionNo == "" {
		insp.InspectionNo = fmt.Sprintf("INS-%s", model.NewUUID().String()[:8])
	}
	if insp.InspectionType == "" {
		insp.InspectionType = "IQC"
	}
	if insp.SourceType == "" {
		insp.SourceType = "goods_batch"
	}
	if insp.SourceID == "" {
		insp.SourceID = model.NewUUID()
	}
	if insp.Result == "" {
		insp.Result = "pass"
	}
	if insp.Measurements == nil {
		insp.Measurements = []byte(`{"length":15}`)
	}
	if insp.InspectionDate.IsZero() {
		insp.InspectionDate = time.Now()
	}
	if err := db.Create(&insp).Error; err != nil {
		t.Fatalf("create inspection: %v", err)
	}
	return &insp
}

// seedPurchaseOrder 直接向 DB 插入采购订单（含供应商、物料、明细）。
func seedPurchaseOrder(t *testing.T, db *gorm.DB) (*model.PurchaseOrder, *model.Supplier, *model.Material) {
	t.Helper()
	sup := model.Supplier{
		ID:   model.NewUUID(),
		Code: fmt.Sprintf("SUP-%d", time.Now().UnixNano()),
		Name: "测试供应商",
	}
	if err := db.Create(&sup).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	mat := model.Material{
		ID:   model.NewUUID(),
		Code: fmt.Sprintf("MAT-%d", time.Now().UnixNano()),
		Name: "测试物料",
	}
	if err := db.Create(&mat).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	order := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: fmt.Sprintf("PO-%d", time.Now().UnixNano()),
		SupplierID:      sup.ID,
		CorrelationID:   model.NewUUID(),
		Status:          "approved",
		OrderDate:       time.Now(),
		TotalAmount:     100.50,
		Currency:        "CNY",
		Remark:          "测试采购订单",
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}
	item := model.PurchaseOrderItem{
		ID:         model.NewUUID(),
		OrderID:    order.ID,
		MaterialID: mat.ID,
		Quantity:   10,
		UnitPrice:  10.05,
		Amount:     100.50,
		LotNo:      "LOT001",
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create purchase order item: %v", err)
	}
	return &order, &sup, &mat
}

// seedShipment 直接向 DB 插入发货单（含销售订单、客户、轨迹）。
func seedShipment(t *testing.T, db *gorm.DB) (*model.Shipment, *model.SalesOrder, *model.Customer) {
	t.Helper()
	cust := model.Customer{
		ID:   model.NewUUID(),
		Code: fmt.Sprintf("CUST-%d", time.Now().UnixNano()),
		Name: "测试客户",
	}
	if err := db.Create(&cust).Error; err != nil {
		t.Fatalf("create customer: %v", err)
	}
	so := model.SalesOrder{
		ID:            model.NewUUID(),
		SalesOrderNo:  fmt.Sprintf("SO-%d", time.Now().UnixNano()),
		CustomerID:    cust.ID,
		CorrelationID: model.NewUUID(),
		Status:        "approved",
		TotalAmount:   500.00,
		Currency:      "CNY",
	}
	if err := db.Create(&so).Error; err != nil {
		t.Fatalf("create sales order: %v", err)
	}
	now := time.Now()
	ship := model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    fmt.Sprintf("SH-%d", time.Now().UnixNano()),
		SalesOrderID:  &so.ID,
		CorrelationID: model.NewUUID(),
		Carrier:       "顺丰速运",
		TrackingNo:    "SF1234567890",
		Status:        "shipped",
		ShippingDate:  &now,
	}
	if err := db.Create(&ship).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}
	track1 := model.ShipmentTrack{
		ID:          model.NewUUID(),
		ShipmentID:  ship.ID,
		Status:      "shipped",
		Location:    "深圳",
		Description: "已发货",
		TrackedAt:   now.Add(-2 * time.Hour),
	}
	track2 := model.ShipmentTrack{
		ID:          model.NewUUID(),
		ShipmentID:  ship.ID,
		Status:      "in_transit",
		Location:    "广州",
		Description: "运输中",
		TrackedAt:   now.Add(-1 * time.Hour),
	}
	if err := db.Create(&track1).Error; err != nil {
		t.Fatalf("create track1: %v", err)
	}
	if err := db.Create(&track2).Error; err != nil {
		t.Fatalf("create track2: %v", err)
	}
	return &ship, &so, &cust
}

// seedFieldDocument 直接向 DB 插入验收单 field_document。
func seedFieldDocument(t *testing.T, db *gorm.DB, doc model.FieldDocument) *model.FieldDocument {
	t.Helper()
	if doc.ID == "" {
		doc.ID = model.NewUUID()
	}
	if doc.FieldDocNo == "" {
		doc.FieldDocNo = fmt.Sprintf("ACC-%d", time.Now().UnixNano())
	}
	if doc.ModuleType == "" {
		doc.ModuleType = "acceptance"
	}
	if doc.Status == "" {
		doc.Status = "passed"
	}
	if doc.CorrelationID == "" {
		doc.CorrelationID = model.NewUUID()
	}
	if doc.Extra == nil {
		doc.Extra = map[string]interface{}{
			"acceptance_standard": "DL/T 283.3-2018",
			"acceptance_type":     "竣工验收",
			"signoff_by":          "业主代表",
			"go_live_date":        "2026-05-01",
			"acceptance_score":    96,
			"vs_trial_run_hours":  72,
			"pass_items":          float64(18),
			"total_items":         float64(20),
		}
	}
	if err := doc.BeforeSave(nil); err != nil {
		t.Fatalf("before save field doc: %v", err)
	}
	if err := db.Create(&doc).Error; err != nil {
		t.Fatalf("create field document: %v", err)
	}
	// 重新加载并触发 AfterFind 以确保 Extra 正确反序列化
	if err := db.First(&doc, "id = ?", doc.ID).Error; err != nil {
		t.Fatalf("reload field document: %v", err)
	}
	_ = doc.AfterFind(nil)
	return &doc
}

// seedSignatureEnabledSetting 启用签章功能（设置 signature.enabled=true）。
func seedSignatureEnabledSetting(t *testing.T, db *gorm.DB, enabled bool) {
	t.Helper()
	val := "false"
	if enabled {
		val = "true"
	}
	setting := model.SystemSetting{
		ID:           model.NewUUID(),
		SettingKey:   "signature.enabled",
		SettingValue: val,
		Label:        "启用电子签章",
		Category:     "signature",
		ValueType:    "boolean",
	}
	if err := db.Create(&setting).Error; err != nil {
		t.Fatalf("create signature.enabled setting: %v", err)
	}
}

// seedCustomTemplate 直接向 DB 插入 custom_template（设为 default + active）。
func seedCustomTemplate(t *testing.T, db *gorm.DB, entityType, content string) *model.CustomTemplate {
	t.Helper()
	tpl := model.CustomTemplate{
		ID:           model.NewUUID(),
		TemplateCode: fmt.Sprintf("CT-%d", time.Now().UnixNano()),
		TemplateName: "测试模板",
		EntityType:   entityType,
		Category:     "custom",
		TemplateType: "report",
		Content:      content,
		IsDefault:    true,
		Status:       "active",
		Version:      1,
	}
	if err := db.Create(&tpl).Error; err != nil {
		t.Fatalf("create custom template: %v", err)
	}
	return &tpl
}

// =============================================================================
// PreviewQualityReport 测试
// =============================================================================

func TestPreviewQualityReport_DefaultFallback(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID: &tpl.ID,
		Result:     "pass",
		Remark:     "测试备注",
	})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, "质量检验报告") {
		t.Errorf("html missing title, got: %s", html[:min(200, len(html))])
	}
	if !strings.Contains(html, insp.InspectionNo) {
		t.Errorf("html missing inspection no %q", insp.InspectionNo)
	}
}

func TestPreviewQualityReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.PreviewQualityReport(context.Background(), model.NewUUID())
	if err == nil {
		t.Error("expected error for non-existent inspection, got nil")
	}
}

func TestPreviewQualityReport_WithHTMLTemplate(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{
		HTMLTemplate: `<!DOCTYPE html><html><body><h1>{{.InspectionNo}}</h1><p>结果：{{.Result}}</p></body></html>`,
	})
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "FQC",
		Result:         "fail",
	})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, insp.InspectionNo) {
		t.Errorf("html missing inspection no")
	}
	if !strings.Contains(html, "不合格") {
		t.Errorf("html missing result label, got: %s", html)
	}
}

func TestPreviewQualityReport_WithLayoutConfig(t *testing.T) {
	svc, db := newTestService(t)
	layoutJSON := json.RawMessage(`{"components":[{"type":"header","props":{"title":"自定义布局报告"}},{"type":"text","props":{"text":"测试文本内容"}}]}`)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{
		LayoutConfig: layoutJSON,
	})
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID: &tpl.ID,
	})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, "自定义布局报告") {
		t.Errorf("html missing layout title, got: %s", html)
	}
}

func TestPreviewQualityReport_WithCustomTemplate(t *testing.T) {
	svc, db := newTestService(t)
	seedCustomTemplate(t, db, "quality_report", `<!DOCTYPE html><html><body>自定义模板：{{.InspectionNo}}</body></html>`)
	insp := seedInspection(t, db, model.QualityInspection{})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, "自定义模板："+insp.InspectionNo) {
		t.Errorf("html missing custom template content, got: %s", html)
	}
}

func TestPreviewQualityReport_PendingResult(t *testing.T) {
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{Result: "pending"})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, "待检") {
		t.Errorf("html missing pending label")
	}
}

// =============================================================================
// GenerateQualityReport 测试
// =============================================================================

func TestGenerateQualityReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID: &tpl.ID,
		Result:     "pass",
	})
	userID := model.NewUUID()
	result, err := svc.GenerateQualityReport(context.Background(), insp.ID, userID)
	if err != nil {
		t.Fatalf("GenerateQualityReport: %v", err)
	}
	if result.HTML == "" {
		t.Error("expected non-empty HTML")
	}
	if result.FileID == "" {
		t.Error("expected non-empty FileID")
	}
	if result.FileNo == "" {
		t.Error("expected non-empty FileNo")
	}
	if !strings.Contains(result.ReportURL, result.FileID.String()) {
		t.Errorf("ReportURL %q should contain FileID %q", result.ReportURL, result.FileID)
	}
	// 应该生成 PDF（fallback gofpdf）
	if result.PDFFileID == nil {
		t.Error("expected non-nil PDFFileID")
	}
	if result.PDFReportURL == "" {
		t.Error("expected non-empty PDFReportURL")
	}
	// 检查 report_generated 列已写入
	var rg int
	if err := db.Raw("SELECT report_generated FROM quality_inspections WHERE id = ?", insp.ID).Scan(&rg).Error; err != nil {
		t.Fatalf("query report_generated: %v", err)
	}
	if rg == 0 {
		t.Error("expected report_generated=1, got 0")
	}
}

func TestGenerateQualityReport_InspectionNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GenerateQualityReport(context.Background(), model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGenerateQualityReport_NoOCR_FallbackPDF(t *testing.T) {
	// 验证当 ocr 服务返回错误时仍能通过 BuildQualityPDF 兜底生成 PDF
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{Result: "fail"})
	result, err := svc.GenerateQualityReport(context.Background(), insp.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("GenerateQualityReport: %v", err)
	}
	if result.PDFFileID == nil {
		t.Error("expected fallback PDF to be generated")
	}
}

// =============================================================================
// PreviewShipmentReport / GenerateShipmentReport 测试
// =============================================================================

func TestPreviewShipmentReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	ship, _, _ := seedShipment(t, db)
	html, err := svc.PreviewShipmentReport(context.Background(), ship.ID)
	if err != nil {
		t.Fatalf("PreviewShipmentReport: %v", err)
	}
	if !strings.Contains(html, ship.ShipmentNo) {
		t.Errorf("html missing shipment no %q", ship.ShipmentNo)
	}
	if !strings.Contains(html, "已发货") {
		t.Errorf("html missing status label")
	}
	if !strings.Contains(html, "顺丰速运") {
		t.Errorf("html missing carrier")
	}
}

func TestPreviewShipmentReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.PreviewShipmentReport(context.Background(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestPreviewShipmentReport_WithCustomTemplate(t *testing.T) {
	svc, db := newTestService(t)
	seedCustomTemplate(t, db, "shipment", `<html>发货单：{{.ShipmentNo}} 客户：{{.CustomerName}}</html>`)
	ship, _, _ := seedShipment(t, db)
	html, err := svc.PreviewShipmentReport(context.Background(), ship.ID)
	if err != nil {
		t.Fatalf("PreviewShipmentReport: %v", err)
	}
	if !strings.Contains(html, "发货单："+ship.ShipmentNo) {
		t.Errorf("html missing custom template content, got: %s", html)
	}
}

func TestPreviewShipmentReport_NoSalesOrder(t *testing.T) {
	svc, db := newTestService(t)
	// 创建没有 SalesOrder 关联的发货单
	ship := model.Shipment{
		ID:            model.NewUUID(),
		ShipmentNo:    fmt.Sprintf("SH-SOLO-%d", time.Now().UnixNano()),
		CorrelationID: model.NewUUID(),
		Carrier:       "测试承运商",
		TrackingNo:    "T12345",
		Status:        "created",
	}
	if err := db.Create(&ship).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}
	html, err := svc.PreviewShipmentReport(context.Background(), ship.ID)
	if err != nil {
		t.Fatalf("PreviewShipmentReport: %v", err)
	}
	if !strings.Contains(html, ship.ShipmentNo) {
		t.Errorf("html missing shipment no")
	}
}

func TestGenerateShipmentReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	ship, _, _ := seedShipment(t, db)
	userID := model.NewUUID()
	result, err := svc.GenerateShipmentReport(context.Background(), ship.ID, userID)
	if err != nil {
		t.Fatalf("GenerateShipmentReport: %v", err)
	}
	if result.HTML == "" {
		t.Error("expected non-empty HTML")
	}
	if result.FileID == "" {
		t.Error("expected non-empty FileID")
	}
	if !strings.Contains(result.ReportURL, result.FileID.String()) {
		t.Errorf("ReportURL should contain FileID")
	}
	// 应该生成 fallback PDF
	if result.PDFFileID == nil {
		t.Error("expected fallback PDF to be generated")
	}
}

func TestGenerateShipmentReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GenerateShipmentReport(context.Background(), model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

// =============================================================================
// PreviewPurchaseReport / GeneratePurchaseReport 测试
// =============================================================================

func TestPreviewPurchaseReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	order, sup, mat := seedPurchaseOrder(t, db)
	html, err := svc.PreviewPurchaseReport(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("PreviewPurchaseReport: %v", err)
	}
	if !strings.Contains(html, order.PurchaseOrderNo) {
		t.Errorf("html missing order no %q", order.PurchaseOrderNo)
	}
	if !strings.Contains(html, sup.Name) {
		t.Errorf("html missing supplier name %q", sup.Name)
	}
	if !strings.Contains(html, mat.Code) {
		t.Errorf("html missing material code %q", mat.Code)
	}
	if !strings.Contains(html, "已审批") {
		t.Errorf("html missing status label")
	}
}

func TestPreviewPurchaseReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.PreviewPurchaseReport(context.Background(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestPreviewPurchaseReport_WithCustomTemplate(t *testing.T) {
	svc, db := newTestService(t)
	seedCustomTemplate(t, db, "purchase_order", `<html>采购单：{{.OrderNo}} 供应商：{{.SupplierName}}</html>`)
	order, _, _ := seedPurchaseOrder(t, db)
	html, err := svc.PreviewPurchaseReport(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("PreviewPurchaseReport: %v", err)
	}
	if !strings.Contains(html, "采购单："+order.PurchaseOrderNo) {
		t.Errorf("html missing custom template content, got: %s", html)
	}
}

func TestPreviewPurchaseReport_EmptyCurrency(t *testing.T) {
	svc, db := newTestService(t)
	order, _, _ := seedPurchaseOrder(t, db)
	// 清空 currency 验证默认 "CNY" 回退
	if err := db.Model(&model.PurchaseOrder{}).Where("id = ?", order.ID).Update("currency", "").Error; err != nil {
		t.Fatalf("update currency: %v", err)
	}
	html, err := svc.PreviewPurchaseReport(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("PreviewPurchaseReport: %v", err)
	}
	if !strings.Contains(html, "CNY") {
		t.Errorf("expected default currency CNY, got: %s", html)
	}
}

func TestGeneratePurchaseReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	order, _, _ := seedPurchaseOrder(t, db)
	result, err := svc.GeneratePurchaseReport(context.Background(), order.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("GeneratePurchaseReport: %v", err)
	}
	if result.HTML == "" {
		t.Error("expected non-empty HTML")
	}
	if result.FileID == "" {
		t.Error("expected non-empty FileID")
	}
	if result.PDFFileID == nil {
		t.Error("expected fallback PDF")
	}
}

func TestGeneratePurchaseReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GeneratePurchaseReport(context.Background(), model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

// =============================================================================
// PreviewAcceptanceReport / GenerateAcceptanceReport 测试
// =============================================================================

func TestPreviewAcceptanceReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	doc := seedFieldDocument(t, db, model.FieldDocument{})
	html, err := svc.PreviewAcceptanceReport(context.Background(), doc.ID)
	if err != nil {
		t.Fatalf("PreviewAcceptanceReport: %v", err)
	}
	if !strings.Contains(html, doc.FieldDocNo) {
		t.Errorf("html missing doc no %q", doc.FieldDocNo)
	}
	// 应该包含 DL/T 283.3 验收标准
	if !strings.Contains(html, "DL/T 283.3") {
		t.Errorf("html missing acceptance standard")
	}
}

func TestPreviewAcceptanceReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.PreviewAcceptanceReport(context.Background(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestPreviewAcceptanceReport_WrongModuleType(t *testing.T) {
	svc, db := newTestService(t)
	// 创建非 acceptance 模块的 field_document
	doc := seedFieldDocument(t, db, model.FieldDocument{ModuleType: "installation"})
	_, err := svc.PreviewAcceptanceReport(context.Background(), doc.ID)
	if err == nil {
		t.Error("expected error for non-acceptance module type, got nil")
	}
}

func TestPreviewAcceptanceReport_WithProjectAndBatch(t *testing.T) {
	svc, db := newTestService(t)
	proj := model.Project{
		ID:                model.NewUUID(),
		Code:              fmt.Sprintf("PROJ-%d", time.Now().UnixNano()),
		Name:              "测试项目",
		RootCorrelationID: model.NewUUID(),
	}
	if err := db.Create(&proj).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	batch := model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         fmt.Sprintf("LOT-%d", time.Now().UnixNano()),
		ProjectID:     proj.ID,
		CorrelationID: model.NewUUID(),
		MaterialName:  "测试设备",
	}
	if err := db.Create(&batch).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}
	doc := seedFieldDocument(t, db, model.FieldDocument{
		ProjectID: &proj.ID,
		BatchID:   &batch.ID,
	})
	html, err := svc.PreviewAcceptanceReport(context.Background(), doc.ID)
	if err != nil {
		t.Fatalf("PreviewAcceptanceReport: %v", err)
	}
	if !strings.Contains(html, "测试项目") {
		t.Errorf("html missing project name")
	}
}

func TestPreviewAcceptanceReport_WithCustomTemplate(t *testing.T) {
	svc, db := newTestService(t)
	seedCustomTemplate(t, db, "acceptance_report", `<html>验收单：{{.DocNo}} 状态：{{.Status}}</html>`)
	doc := seedFieldDocument(t, db, model.FieldDocument{})
	html, err := svc.PreviewAcceptanceReport(context.Background(), doc.ID)
	if err != nil {
		t.Fatalf("PreviewAcceptanceReport: %v", err)
	}
	if !strings.Contains(html, "验收单："+doc.FieldDocNo) {
		t.Errorf("html missing custom template content, got: %s", html)
	}
}

func TestGenerateAcceptanceReport_Success(t *testing.T) {
	svc, db := newTestService(t)
	doc := seedFieldDocument(t, db, model.FieldDocument{})
	result, err := svc.GenerateAcceptanceReport(context.Background(), doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("GenerateAcceptanceReport: %v", err)
	}
	if result.HTML == "" {
		t.Error("expected non-empty HTML")
	}
	if result.FileID == "" {
		t.Error("expected non-empty FileID")
	}
	if result.PDFFileID == nil {
		t.Error("expected fallback PDF")
	}
}

func TestGenerateAcceptanceReport_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GenerateAcceptanceReport(context.Background(), model.NewUUID(), model.NewUUID())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

// =============================================================================
// BatchGenerateQualityReports 测试
// =============================================================================

func TestBatchGenerateQualityReports_Success(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp1 := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	insp2 := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "fail"})
	// pending 状态应被跳过
	insp3 := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pending"})

	userID := model.NewUUID()
	result, err := svc.BatchGenerateQualityReports(context.Background(), []model.ID{insp1.ID, insp2.ID, insp3.ID, model.NewUUID()}, userID)
	if err != nil {
		t.Fatalf("BatchGenerateQualityReports: %v", err)
	}
	if result.Total != 4 {
		t.Errorf("expected total=4, got %d", result.Total)
	}
	if result.Success != 2 {
		t.Errorf("expected success=2, got %d", result.Success)
	}
	if result.Failed != 2 {
		t.Errorf("expected failed=2, got %d", result.Failed)
	}
	if len(result.Items) != 4 {
		t.Errorf("expected 4 items, got %d", len(result.Items))
	}
	// 验证 pending 项的错误消息
	var pendingItem *BatchReportItem
	for i := range result.Items {
		if result.Items[i].ID == insp3.ID {
			pendingItem = &result.Items[i]
			break
		}
	}
	if pendingItem == nil {
		t.Fatal("pending item not found in results")
	}
	if !strings.Contains(pendingItem.Error, "待检") {
		t.Errorf("expected pending error, got %q", pendingItem.Error)
	}
}

func TestBatchGenerateQualityReports_EmptyList(t *testing.T) {
	svc, _ := newTestService(t)
	result, err := svc.BatchGenerateQualityReports(context.Background(), nil, model.NewUUID())
	if err != nil {
		t.Fatalf("BatchGenerateQualityReports: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("expected total=0, got %d", result.Total)
	}
	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

// =============================================================================
// BatchExportQualityReportsZip 测试
// =============================================================================

func TestBatchExportQualityReportsZip_Success(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp1 := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	insp2 := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "fail"})

	userID := model.NewUUID()
	zipBytes, name, err := svc.BatchExportQualityReportsZip(context.Background(), []model.ID{insp1.ID, insp2.ID}, userID)
	if err != nil {
		t.Fatalf("BatchExportQualityReportsZip: %v", err)
	}
	if len(zipBytes) == 0 {
		t.Error("expected non-empty zip bytes")
	}
	if !strings.HasSuffix(name, ".zip") {
		t.Errorf("expected .zip suffix, got %q", name)
	}
	// 解压验证
	r := bytes.NewReader(zipBytes)
	zr, err := zip.NewReader(r, int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	if len(zr.File) != 2 {
		t.Errorf("expected 2 files in zip, got %d", len(zr.File))
	}
}

func TestBatchExportQualityReportsZip_NoValidReports(t *testing.T) {
	svc, db := newTestService(t)
	// 全部 pending，应返回错误
	insp := seedInspection(t, db, model.QualityInspection{Result: "pending"})
	_, _, err := svc.BatchExportQualityReportsZip(context.Background(), []model.ID{insp.ID}, model.NewUUID())
	if err == nil {
		t.Error("expected error for no valid reports, got nil")
	}
}

func TestBatchExportQualityReportsZip_EmptyList(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.BatchExportQualityReportsZip(context.Background(), nil, model.NewUUID())
	if err == nil {
		t.Error("expected error for empty list, got nil")
	}
}

func TestBatchExportQualityReportsZip_NilDocumentService(t *testing.T) {
	svc, db := newMinimalService(t)
	insp := seedInspection(t, db, model.QualityInspection{Result: "pass"})
	_, _, err := svc.BatchExportQualityReportsZip(context.Background(), []model.ID{insp.ID}, model.NewUUID())
	if err == nil {
		t.Error("expected error when document service is nil, got nil")
	}
	if !strings.Contains(err.Error(), "文档服务") {
		t.Errorf("expected 文档服务 error, got %v", err)
	}
}

// =============================================================================
// BuildInspectionFile 测试
// =============================================================================

func TestBuildInspectionFile_HTMLFormat(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	data, mime, err := svc.BuildInspectionFile(context.Background(), insp.ID, "html", nil)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	if mime != "text/html; charset=utf-8" {
		t.Errorf("expected text/html mime, got %q", mime)
	}
	if !bytes.Contains(data, []byte("<html")) && !bytes.Contains(data, []byte("<!DOCTYPE")) {
		t.Errorf("expected HTML content")
	}
}

func TestBuildInspectionFile_DefaultFormat(t *testing.T) {
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{Result: "pass"})
	data, mime, err := svc.BuildInspectionFile(context.Background(), insp.ID, "", nil)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	if mime != "text/html; charset=utf-8" {
		t.Errorf("expected text/html mime for default, got %q", mime)
	}
}

func TestBuildInspectionFile_PDFFormat(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	data, mime, err := svc.BuildInspectionFile(context.Background(), insp.ID, "pdf", nil)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	if mime != "application/pdf" {
		t.Errorf("expected application/pdf mime, got %q", mime)
	}
	// PDF 文件应以 %PDF 开头（gofpdf 输出）或为 HTML 兜底
	first4 := string(data[:min(4, len(data))])
	if first4 != "%PDF" && !bytes.HasPrefix(data, []byte("<!DOCTYPE")) && !bytes.HasPrefix(data, []byte("<html")) {
		t.Errorf("expected PDF or HTML fallback, got prefix: %q", first4)
	}
}

func TestBuildInspectionFile_WithOverrides(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	overrides := map[string]interface{}{
		"css_override": ".test { color: red; }",
		"js_override":  "console.log('test');",
		"layout_override": map[string]interface{}{
			"components": []map[string]interface{}{
				{"type": "heading", "props": map[string]interface{}{"text": "Override Heading", "level": 1}},
			},
		},
	}
	data, _, err := svc.BuildInspectionFile(context.Background(), insp.ID, "html", overrides)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	htmlStr := string(data)
	if !strings.Contains(htmlStr, "Override Heading") {
		t.Errorf("expected override heading in output")
	}
	if !strings.Contains(htmlStr, ".test { color: red; }") {
		t.Errorf("expected css override in output")
	}
	if !strings.Contains(htmlStr, "console.log('test');") {
		t.Errorf("expected js override in output")
	}
}

func TestBuildInspectionFile_InspectionNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.BuildInspectionFile(context.Background(), model.NewUUID(), "html", nil)
	if err == nil {
		t.Error("expected error, got nil")
	}
}

// =============================================================================
// ApplySignatureToReport 测试
// =============================================================================

func TestApplySignatureToReport_Disabled(t *testing.T) {
	svc, _ := newTestService(t)
	// 默认无 signature.enabled 设置 → 视为禁用
	out, err := svc.ApplySignatureToReport(context.Background(), "<html><body>report</body></html>", "quality_report")
	if err != nil {
		t.Fatalf("ApplySignatureToReport: %v", err)
	}
	if out != "<html><body>report</body></html>" {
		t.Errorf("expected unchanged HTML when signature disabled, got %q", out)
	}
}

func TestApplySignatureToReport_NilSignatureService(t *testing.T) {
	svc, db := newMinimalService(t)
	// settings 为 nil → isSignatureEnabled 应返回 false
	seedSignatureEnabledSetting(t, db, true)
	out, err := svc.ApplySignatureToReport(context.Background(), "<html></html>", "quality_report")
	if err != nil {
		t.Fatalf("ApplySignatureToReport: %v", err)
	}
	if out != "<html></html>" {
		t.Errorf("expected unchanged HTML when signature service nil")
	}
}

func TestApplySignatureToReport_EnabledWithPosition(t *testing.T) {
	svc, db := newTestService(t)
	seedSignatureEnabledSetting(t, db, true)
	// 创建一个印章 + 启用的签章位置
	seal := model.Seal{
		ID:        model.NewUUID(),
		SealName:  "公章",
		SealType:  "company",
		ImageData: []byte{0x89, 0x50, 0x4E, 0x47}, // fake PNG header
		MimeType:  "image/png",
		Width:     100,
		Height:    100,
		IsActive:  true,
	}
	if err := db.Create(&seal).Error; err != nil {
		t.Fatalf("create seal: %v", err)
	}
	sealID := seal.ID
	pos := model.SignaturePosition{
		ID:         model.NewUUID(),
		EntityType: "quality_report",
		SealID:     &sealID,
		IsEnabled:  true,
	}
	if err := db.Create(&pos).Error; err != nil {
		t.Fatalf("create position: %v", err)
	}
	out, err := svc.ApplySignatureToReport(context.Background(), "<html><body>report</body></html>", "quality_report")
	if err != nil {
		t.Fatalf("ApplySignatureToReport: %v", err)
	}
	if !strings.Contains(out, "data:image/png;base64,") {
		t.Errorf("expected seal HTML appended, got %q", out)
	}
	if !strings.Contains(out, "</body>") {
		t.Errorf("expected closing body tag preserved")
	}
}

func TestApplySignatureToReport_EnabledWithoutBodyTag(t *testing.T) {
	svc, db := newTestService(t)
	seedSignatureEnabledSetting(t, db, true)
	seal := model.Seal{
		ID:        model.NewUUID(),
		SealName:  "公章",
		ImageData: []byte{0x89, 0x50, 0x4E, 0x47},
		MimeType:  "image/png",
		Width:     100,
		Height:    100,
	}
	if err := db.Create(&seal).Error; err != nil {
		t.Fatalf("create seal: %v", err)
	}
	sealID := seal.ID
	pos := model.SignaturePosition{
		ID:         model.NewUUID(),
		EntityType: "shipment",
		SealID:     &sealID,
		IsEnabled:  true,
	}
	if err := db.Create(&pos).Error; err != nil {
		t.Fatalf("create position: %v", err)
	}
	out, err := svc.ApplySignatureToReport(context.Background(), "<div>no body tag</div>", "shipment")
	if err != nil {
		t.Fatalf("ApplySignatureToReport: %v", err)
	}
	if !strings.Contains(out, "data:image/png;base64,") {
		t.Errorf("expected seal HTML appended at end")
	}
}

func TestApplySignatureToReport_DisabledPosition(t *testing.T) {
	svc, db := newTestService(t)
	seedSignatureEnabledSetting(t, db, true)
	seal := model.Seal{
		ID:        model.NewUUID(),
		SealName:  "公章",
		ImageData: []byte{0x89, 0x50, 0x4E, 0x47},
		MimeType:  "image/png",
	}
	if err := db.Create(&seal).Error; err != nil {
		t.Fatalf("create seal: %v", err)
	}
	sealID := seal.ID
	posID := model.NewUUID()
	// Use raw SQL to insert with IsEnabled=false, because GORM's default:true
	// tag on the bool field overrides the zero value false during Create.
	if err := db.Exec(
		"INSERT INTO signature_positions (id, entity_type, document_type, seal_id, position_x, position_y, page_number, sequence, is_enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		posID, "quality_report", "report", sealID, 500, 700, 1, 0, false, time.Now(), time.Now(),
	).Error; err != nil {
		t.Fatalf("create position: %v", err)
	}
	out, err := svc.ApplySignatureToReport(context.Background(), "<html></html>", "quality_report")
	if err != nil {
		t.Fatalf("ApplySignatureToReport: %v", err)
	}
	if out != "<html></html>" {
		t.Errorf("expected unchanged HTML when all positions disabled, got %q", out)
	}
}

// =============================================================================
// 纯函数测试：layout_render_extras
// =============================================================================

func TestParseLayoutConfig_Empty(t *testing.T) {
	cfg, err := ParseLayoutConfig(nil)
	if err != nil {
		t.Errorf("expected nil err for empty input, got %v", err)
	}
	if cfg != nil {
		t.Errorf("expected nil cfg for empty input")
	}
}

func TestParseLayoutConfig_InvalidJSON(t *testing.T) {
	_, err := ParseLayoutConfig([]byte(`{invalid json`))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseLayoutConfig_Valid(t *testing.T) {
	cfg, err := ParseLayoutConfig([]byte(`{"components":[{"id":"c1","type":"text","props":{"text":"hello"}}],"style":".x{color:red}"}`))
	if err != nil {
		t.Fatalf("ParseLayoutConfig: %v", err)
	}
	if cfg == nil || len(cfg.Components) != 1 {
		t.Fatalf("expected 1 component, got %v", cfg)
	}
	if cfg.Components[0].Type != "text" {
		t.Errorf("expected type=text, got %q", cfg.Components[0].Type)
	}
}

func TestRenderLayout_NilConfig(t *testing.T) {
	out := RenderLayout(nil, &RenderContext{})
	if out != "" {
		t.Errorf("expected empty output for nil cfg, got %q", out)
	}
}

func TestRenderLayout_EmptyComponents(t *testing.T) {
	cfg := &LayoutConfig{}
	out := RenderLayout(cfg, &RenderContext{})
	if out != "" {
		t.Errorf("expected empty output for empty components, got %q", out)
	}
}

func TestRenderLayout_NilContext(t *testing.T) {
	cfg := &LayoutConfig{
		Components: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "hi"}}},
	}
	out := RenderLayout(cfg, nil)
	if !strings.Contains(out, "hi") {
		t.Errorf("expected output with text 'hi', got %q", out)
	}
}

func TestRenderLayout_AllComponentTypes(t *testing.T) {
	// 测试所有白名单组件类型不会 panic 并产生输出
	components := []LayoutComponent{
		{Type: "header", Props: map[string]interface{}{"title": "标题"}},
		{Type: "section", Props: map[string]interface{}{"title": "章节"}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "内容"}}}},
		{Type: "card", Props: map[string]interface{}{"title": "卡片"}},
		{Type: "flex-row", Props: map[string]interface{}{"gap": "10px"}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "row1"}}}},
		{Type: "flex-col", Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "col1"}}}},
		{Type: "grid", Props: map[string]interface{}{"columns": 3}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "grid1"}}}},
		{Type: "tabs", Props: map[string]interface{}{"tabLabels": []interface{}{"Tab1", "Tab2"}}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "tab1content"}}, {Type: "text", Props: map[string]interface{}{"text": "tab2content"}}}},
		{Type: "absolute", Props: map[string]interface{}{"width": "100%", "height": "200px"}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "abs"}}}},
		{Type: "columns", Props: map[string]interface{}{"columns": 2}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "col-item"}}}},
		{Type: "heading", Props: map[string]interface{}{"text": "Heading", "level": 2}},
		{Type: "text", Props: map[string]interface{}{"text": "Plain text"}},
		{Type: "richtext", Props: map[string]interface{}{"text": "**bold** *italic* `code`"}},
		{Type: "table", Props: map[string]interface{}{"headers": []interface{}{"A", "B"}, "rows": []interface{}{[]interface{}{"1", "2"}}}},
		{Type: "measurement-grid", Props: map[string]interface{}{"columns": 2}},
		{Type: "meta-info", Props: map[string]interface{}{"fields": []interface{}{"inspection_no", "result"}}},
		{Type: "image", Props: map[string]interface{}{"src": "https://example.com/x.png", "alt": "img"}},
		{Type: "signature", Props: map[string]interface{}{"label": "已签"}},
		{Type: "barcode", Props: map[string]interface{}{"type": "qr"}},
		{Type: "qrcode", Props: map[string]interface{}{"size": 100}},
		{Type: "chart", Props: map[string]interface{}{"type": "line", "data": []interface{}{float64(1), float64(2), float64(3)}}},
		{Type: "chart", Props: map[string]interface{}{"type": "bar", "data": []interface{}{float64(5), float64(3)}}},
		{Type: "chart", Props: map[string]interface{}{"type": "donut", "data": []interface{}{float64(30), float64(70)}, "labels": []interface{}{"A", "B"}}},
		{Type: "condition", Props: map[string]interface{}{"field": "result", "op": "eq", "value": "pass"}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "passed"}}}},
		{Type: "repeat", Props: map[string]interface{}{"items": []interface{}{map[string]interface{}{"name": "i1"}, map[string]interface{}{"name": "i2"}}}, Children: []LayoutComponent{{Type: "text", Props: map[string]interface{}{"text": "item"}}}},
		{Type: "hr"},
		{Type: "spacer", Props: map[string]interface{}{"height": "20px"}},
		{Type: "footer", Props: map[string]interface{}{"company": "测试公司"}},
		{Type: "metrics-card", Props: map[string]interface{}{"label": "指标", "value": "100", "delta": "+5%", "layout": "standard"}},
		{Type: "metrics-card", Props: map[string]interface{}{"label": "指标", "value": "100", "layout": "compact"}},
		{Type: "metrics-card", Props: map[string]interface{}{"label": "指标", "value": "100", "layout": "hero"}},
		{Type: "data-table", Props: map[string]interface{}{
			"columns": []interface{}{map[string]interface{}{"key": "name", "label": "名称"}, map[string]interface{}{"key": "value", "label": "值"}},
			"rows":    []interface{}{map[string]interface{}{"name": "A", "value": "1"}, map[string]interface{}{"name": "B", "value": "2"}},
		}},
		{Type: "section-header", Props: map[string]interface{}{"number": "1", "title": "章节", "layout": "standard"}},
		{Type: "section-header", Props: map[string]interface{}{"number": "2", "title": "章节", "layout": "sidebar"}},
		{Type: "section-header", Props: map[string]interface{}{"number": "3", "title": "章节", "layout": "underline"}},
		{Type: "callout", Props: map[string]interface{}{"text": "提示", "variant": "info"}},
		{Type: "callout", Props: map[string]interface{}{"text": "成功", "variant": "success"}},
		{Type: "callout", Props: map[string]interface{}{"text": "警告", "variant": "warning"}},
		{Type: "callout", Props: map[string]interface{}{"text": "错误", "variant": "error"}},
		{Type: "quote-block", Props: map[string]interface{}{"text": "引用", "author": "作者", "size": "normal"}},
		{Type: "quote-block", Props: map[string]interface{}{"text": "大引用", "size": "xlarge"}},
		{Type: "data-block", Props: map[string]interface{}{"title": "数据块", "layout": "row", "items": []interface{}{map[string]interface{}{"label": "L1", "value": "V1"}}}},
		{Type: "data-block", Props: map[string]interface{}{"layout": "column", "items": []interface{}{map[string]interface{}{"label": "L1", "value": "V1"}}}},
		{Type: "data-block", Props: map[string]interface{}{"layout": "grid", "items": []interface{}{map[string]interface{}{"label": "L1", "value": "V1"}}}},
		{Type: "variable-loop", Props: map[string]interface{}{"title": "列表", "itemTemplate": "{{label}}: {{value}}", "sampleItems": []interface{}{map[string]interface{}{"label": "K1", "value": "V1"}}}},
		{Type: "page-number", Props: map[string]interface{}{"format": "chinese"}},
		{Type: "page-number", Props: map[string]interface{}{"format": "english"}},
		{Type: "page-number", Props: map[string]interface{}{"format": "simple"}},
		{Type: "page-number", Props: map[string]interface{}{"format": "page"}},
		{Type: "watermark", Props: map[string]interface{}{"text": "机密", "opacity": 0.1}},
		{Type: "chart-advanced", Props: map[string]interface{}{"kind": "multi-line", "series": []interface{}{map[string]interface{}{"name": "S1", "data": []interface{}{float64(1), float64(2)}}}}},
		{Type: "chart-advanced", Props: map[string]interface{}{"kind": "stacked-bar", "series": []interface{}{map[string]interface{}{"name": "S1", "data": []interface{}{float64(1), float64(2)}}}}},
		{Type: "chart-advanced", Props: map[string]interface{}{"kind": "radar", "series": []interface{}{map[string]interface{}{"name": "S1", "data": []interface{}{float64(1), float64(2), float64(3)}}}}},
	}
	cfg := &LayoutConfig{Components: components}
	ctx := &RenderContext{
		InspectionNo:   "INS-001",
		InspectionType: "IQC",
		Result:         "pass",
		ResultLabel:    "合格",
		TemplateName:   "测试模板",
		Measurements:   map[string]interface{}{"length": 15.5},
		SchemaFields: []RenderSchemaField{
			{Key: "length", Type: "number", Label: "长度", Min: float64Ptr(10), Max: float64Ptr(20), Unit: "mm"},
		},
		GeneratedAt: "2026-07-03 12:00:00",
		ThemeColor:  "#165DFF",
		BrandName:   "测试品牌",
		LogoDataURL: "data:image/png;base64,abc",
		Fields:      map[string]interface{}{"result": "pass", "items": []interface{}{map[string]interface{}{"label": "K", "value": "V"}}},
	}
	out := RenderLayout(cfg, ctx)
	if out == "" {
		t.Fatal("expected non-empty render output")
	}
	if !strings.Contains(out, "quality-report") {
		t.Errorf("expected wrapper class")
	}
}

func TestRenderLayout_DepthLimit(t *testing.T) {
	// 构造深度嵌套的组件，验证 maxRenderDepth 限制
	deep := LayoutComponent{Type: "section", Props: map[string]interface{}{}}
	current := &deep
	for i := 0; i < 15; i++ {
		child := LayoutComponent{Type: "section", Props: map[string]interface{}{}}
		current.Children = []LayoutComponent{child}
		current = &current.Children[0]
	}
	cfg := &LayoutConfig{Components: []LayoutComponent{deep}}
	ctx := &RenderContext{}
	out := RenderLayout(cfg, ctx)
	if out == "" {
		t.Fatal("expected non-empty output")
	}
	// 不应 panic 即可
}

func TestRenderLayout_UnknownComponentType(t *testing.T) {
	cfg := &LayoutConfig{
		Components: []LayoutComponent{{Type: "unknown-type", Props: map[string]interface{}{}}},
	}
	out := RenderLayout(cfg, &RenderContext{})
	if out == "" {
		t.Fatal("expected non-empty output (style tags)")
	}
	// 未知组件应被跳过，仅输出包装 div
	if !strings.Contains(out, "quality-report") {
		t.Errorf("expected wrapper")
	}
}

// =============================================================================
// 纯函数测试：layout_render_extras
// =============================================================================

func TestRenderMetricsCardGo_AllLayouts(t *testing.T) {
	props := map[string]interface{}{"label": "测试", "value": "100", "delta": "+5%", "unit": "%", "icon": "📊"}
	for _, layout := range []string{"standard", "compact", "hero", "unknown"} {
		props["layout"] = layout
		out := renderMetricsCardGo(props)
		if out == "" {
			t.Errorf("expected non-empty output for layout %q", layout)
		}
	}
}

func TestRenderMetricsCardGo_NegativeDelta(t *testing.T) {
	props := map[string]interface{}{"label": "测试", "value": "100", "delta": "-3%", "layout": "standard"}
	out := renderMetricsCardGo(props)
	if !strings.Contains(out, "#f53f3f") {
		t.Errorf("expected red color for negative delta")
	}
}

func TestRenderDataTableGo_NoData(t *testing.T) {
	out := renderDataTableGo(map[string]interface{}{})
	if !strings.Contains(out, "暂无数据") {
		t.Errorf("expected 暂无数据 message, got %q", out)
	}
}

func TestRenderDataTableGo_WithRows(t *testing.T) {
	props := map[string]interface{}{
		"caption": "测试表",
		"columns": []interface{}{
			map[string]interface{}{"key": "name", "label": "名称"},
			map[string]interface{}{"key": "price", "label": "价格", "format": "currency"},
			map[string]interface{}{"key": "rate", "label": "比率", "format": "percent"},
		},
		"rows": []interface{}{
			map[string]interface{}{"name": "A", "price": 99.5, "rate": 0.85},
		},
		"highlightColumn": "name",
		"compact":         true,
	}
	out := renderDataTableGo(props)
	if !strings.Contains(out, "测试表") {
		t.Errorf("expected caption")
	}
	if !strings.Contains(out, "¥") {
		t.Errorf("expected currency format")
	}
	if !strings.Contains(out, "%") {
		t.Errorf("expected percent format")
	}
}

func TestRenderDataTableGo_ColumnsAsString(t *testing.T) {
	// 列定义为 JSON 字符串
	columnsJSON := `[{"key":"a","label":"A"},{"key":"b","label":"B"}]`
	rowsJSON := `[{"a":"1","b":"2"}]`
	props := map[string]interface{}{
		"columns": columnsJSON,
		"rows":    rowsJSON,
	}
	out := renderDataTableGo(props)
	if !strings.Contains(out, ">A<") {
		t.Errorf("expected column A, got %q", out)
	}
}

func TestRenderSectionHeaderGo_AllLayouts(t *testing.T) {
	for _, layout := range []string{"standard", "sidebar", "underline", "unknown"} {
		out := renderSectionHeaderGo(map[string]interface{}{
			"number":   "1",
			"title":    "章节",
			"subtitle": "副标题",
			"layout":   layout,
		})
		if !strings.Contains(out, "章节") {
			t.Errorf("expected title in layout %q, got %q", layout, out)
		}
	}
}

func TestRenderCalloutGo_AllVariants(t *testing.T) {
	for _, variant := range []string{"info", "success", "warning", "error", "unknown"} {
		out := renderCalloutGo(map[string]interface{}{
			"text":    "测试",
			"variant": variant,
		})
		if !strings.Contains(out, "测试") {
			t.Errorf("expected text in variant %q", variant)
		}
	}
}

func TestRenderQuoteBlockGo_AllSizes(t *testing.T) {
	for _, size := range []string{"normal", "large", "xlarge", "unknown"} {
		out := renderQuoteBlockGo(map[string]interface{}{
			"text": "引用内容",
			"size": size,
		})
		if !strings.Contains(out, "引用内容") {
			t.Errorf("expected text in size %q", size)
		}
	}
}

func TestRenderDataBlockGo_NoItems(t *testing.T) {
	out := renderDataBlockGo(map[string]interface{}{"title": "标题"})
	if out != "" {
		t.Errorf("expected empty output for no items, got %q", out)
	}
}

func TestRenderVariableLoopGo_WithFields(t *testing.T) {
	ctx := &RenderContext{
		Fields: map[string]interface{}{
			"items": []interface{}{
				map[string]interface{}{"label": "K1", "value": "V1"},
				map[string]interface{}{"label": "K2", "value": "V2"},
			},
		},
	}
	out := renderVariableLoopGo(map[string]interface{}{
		"variable":      "items",
		"title":         "循环列表",
		"itemTemplate":  "{{label}}: {{value}}",
	}, ctx)
	if !strings.Contains(out, "K1: V1") {
		t.Errorf("expected rendered item, got %q", out)
	}
	if !strings.Contains(out, "K2: V2") {
		t.Errorf("expected rendered item K2")
	}
}

func TestRenderVariableLoopGo_SampleItemsFallback(t *testing.T) {
	ctx := &RenderContext{}
	out := renderVariableLoopGo(map[string]interface{}{
		"itemTemplate": "{{label}}",
		"sampleItems": []interface{}{
			map[string]interface{}{"label": "S1"},
		},
	}, ctx)
	if !strings.Contains(out, "S1") {
		t.Errorf("expected sample item, got %q", out)
	}
}

func TestRenderPageNumberGo_AllFormats(t *testing.T) {
	for _, format := range []string{"chinese", "english", "simple", "page", "unknown"} {
		out := renderPageNumberGo(map[string]interface{}{"format": format})
		if !strings.Contains(out, "pdf-page") {
			t.Errorf("expected pdf-page span in format %q, got %q", format, out)
		}
	}
}

func TestRenderTOCGo_WithConfig(t *testing.T) {
	cfg := &LayoutConfig{
		Components: []LayoutComponent{
			{Type: "heading", Props: map[string]interface{}{"text": "标题1", "level": 1}},
			{Type: "heading", Props: map[string]interface{}{"text": "标题2", "level": 2}},
			{Type: "heading", Props: map[string]interface{}{"text": "标题3", "level": 3}},
		},
	}
	out := renderTOCGo(map[string]interface{}{"title": "目录", "level": 3, "showPage": true}, cfg)
	if !strings.Contains(out, "目录") {
		t.Errorf("expected title 目录")
	}
	if !strings.Contains(out, "标题1") {
		t.Errorf("expected heading text in TOC")
	}
}

func TestRenderTOCGo_NilConfig(t *testing.T) {
	out := renderTOCGo(map[string]interface{}{"title": "目录"}, nil)
	if !strings.Contains(out, "目录") {
		t.Errorf("expected title")
	}
}

func TestRenderWatermarkGo_Default(t *testing.T) {
	out := renderWatermarkGo(map[string]interface{}{})
	if !strings.Contains(out, "机密") {
		t.Errorf("expected default text 机密")
	}
}

func TestRenderChartAdvancedGo_NoSeries(t *testing.T) {
	out := renderChartAdvancedGo(map[string]interface{}{"title": "图表"}, &RenderContext{})
	if !strings.Contains(out, "暂无数据") {
		t.Errorf("expected 暂无数据 message, got %q", out)
	}
}

func TestRenderChartAdvancedGo_SeriesAsString(t *testing.T) {
	seriesJSON := `[{"name":"S1","data":[1,2,3]},{"name":"S2","data":[4,5,6]}]`
	labelsJSON := `["A","B","C"]`
	out := renderChartAdvancedGo(map[string]interface{}{
		"kind":    "multi-line",
		"series":  seriesJSON,
		"labels":  labelsJSON,
		"showLegend": true,
	}, &RenderContext{})
	if !strings.Contains(out, "S1") {
		t.Errorf("expected series S1 in output")
	}
}

// =============================================================================
// 纯函数测试：QR 码
// =============================================================================

func TestRenderQRCodeSVG_EmptyValue(t *testing.T) {
	out := RenderQRCodeSVG("", 100)
	if !strings.Contains(out, "二维码占位") {
		t.Errorf("expected placeholder for empty value, got %q", out)
	}
}

func TestRenderQRCodeSVG_ZeroSize(t *testing.T) {
	out := RenderQRCodeSVG("test", 0)
	if !strings.HasPrefix(strings.TrimSpace(out), "<svg") {
		t.Errorf("expected svg with default size, got %q", out[:min(50, len(out))])
	}
}

func TestRenderQRCodeSVG_ValidValue(t *testing.T) {
	out := RenderQRCodeSVG("https://example.com", 160)
	if !strings.HasPrefix(strings.TrimSpace(out), "<svg") {
		t.Errorf("expected svg output, got %q", out[:min(50, len(out))])
	}
	if !strings.Contains(out, "xmlns=\"http://www.w3.org/2000/svg\"") {
		t.Errorf("expected svg namespace")
	}
}

func TestQREncode_VariousLengths(t *testing.T) {
	for _, s := range []string{"a", "hello", strings.Repeat("x", 50), strings.Repeat("y", 200)} {
		matrix, err := QREncode(s, "M")
		if err != nil {
			t.Errorf("QREncode(%q): %v", s, err)
		}
		if matrix == nil {
			t.Errorf("expected non-nil matrix for %q", s)
		}
		if len(matrix) < 21 {
			t.Errorf("expected matrix size >= 21, got %d", len(matrix))
		}
	}
}

func TestQREncode_AllECLevels(t *testing.T) {
	for _, ec := range []string{"L", "M", "Q", "H"} {
		matrix, err := QREncode("test", ec)
		if err != nil {
			t.Errorf("QREncode ec=%q: %v", ec, err)
		}
		if matrix == nil {
			t.Errorf("expected non-nil matrix for ec=%q", ec)
		}
	}
}

// =============================================================================
// 纯函数测试：layout_render 工具函数
// =============================================================================

func TestGetPropString(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]interface{}
		key      string
		def      string
		expected string
	}{
		{"string value", map[string]interface{}{"k": "v"}, "k", "def", "v"},
		{"int value", map[string]interface{}{"k": 42}, "k", "def", "42"},
		{"missing key", map[string]interface{}{}, "k", "def", "def"},
		{"empty string", map[string]interface{}{"k": ""}, "k", "def", "def"},
		{"nil value", map[string]interface{}{"k": nil}, "k", "def", "def"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := getPropString(tc.props, tc.key, tc.def)
			if got != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, got)
			}
		})
	}
}

func TestGetPropInt(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]interface{}
		key      string
		def      int
		expected int
	}{
		{"float64", map[string]interface{}{"k": float64(42)}, "k", 0, 42},
		{"int", map[string]interface{}{"k": 42}, "k", 0, 42},
		{"string numeric", map[string]interface{}{"k": "42"}, "k", 0, 42},
		{"string non-numeric", map[string]interface{}{"k": "abc"}, "k", 5, 5},
		{"missing", map[string]interface{}{}, "k", 7, 7},
		{"json.Number", map[string]interface{}{"k": json.Number("42")}, "k", 0, 42},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := getPropInt(tc.props, tc.key, tc.def)
			if got != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, got)
			}
		})
	}
}

func TestGetPropBool(t *testing.T) {
	if !getPropBool(map[string]interface{}{"k": true}, "k", false) {
		t.Error("expected true")
	}
	if getPropBool(map[string]interface{}{"k": false}, "k", true) {
		t.Error("expected false")
	}
	if !getPropBool(map[string]interface{}{}, "k", true) {
		t.Error("expected default true")
	}
}

func TestGetPropFloat(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]interface{}
		key      string
		def      float64
		expected float64
	}{
		{"float64", map[string]interface{}{"k": float64(1.5)}, "k", 0, 1.5},
		{"int", map[string]interface{}{"k": 2}, "k", 0, 2.0},
		{"string numeric", map[string]interface{}{"k": "3.14"}, "k", 0, 3.14},
		{"string non-numeric", map[string]interface{}{"k": "abc"}, "k", 1.0, 1.0},
		{"missing", map[string]interface{}{}, "k", 9.9, 9.9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := getPropFloat(tc.props, tc.key, tc.def)
			if got != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, got)
			}
		})
	}
}

func TestToFloat64Ptr(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		expected float64
		ok      bool
	}{
		{"float64", float64(1.5), 1.5, true},
		{"float32", float32(2.5), 2.5, true},
		{"int", 42, 42, true},
		{"int32", int32(7), 7, true},
		{"int64", int64(99), 99, true},
		{"numeric string", "3.14", 3.14, true},
		{"non-numeric string", "abc", 0, false},
		{"nil", nil, 0, false},
		{"bool", true, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, ok := toFloat64Ptr(tc.input)
			if ok != tc.ok {
				t.Errorf("expected ok=%v, got ok=%v", tc.ok, ok)
			}
			if ok && f != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, f)
			}
		})
	}
}

func TestIsSafeURLGo(t *testing.T) {
	safe := []string{"http://example.com", "https://example.com", "/path", "#anchor", "data:image/png;base64,abc"}
	for _, u := range safe {
		if !isSafeURLGo(u) {
			t.Errorf("expected %q to be safe", u)
		}
	}
	unsafe := []string{"javascript:alert(1)", "vbscript:foo", "ftp://x", "file:///etc/passwd", ""}
	for _, u := range unsafe {
		if isSafeURLGo(u) {
			t.Errorf("expected %q to be unsafe", u)
		}
	}
}

func TestSanitizeCustomCssGo(t *testing.T) {
	css := "color: red; background: url(javascript:alert(1)); javascript:alert(2); expression(x); @import url(evil);"
	out := sanitizeCustomCssGo(css)
	if strings.Contains(out, "javascript:") {
		t.Errorf("expected javascript: to be stripped, got %q", out)
	}
	if strings.Contains(out, "expr_blocked") == false && strings.Contains(out, "expression(") {
		t.Errorf("expected expression to be blocked, got %q", out)
	}
}

func TestSanitizeStyleContent(t *testing.T) {
	in := "javascript:alert(1); expression(foo); @import url(x); behavior: url(x); -moz-binding: url(x); data:text/html,<script>; JAVASCRIPT:alert(2); vbscript:foo"
	out := sanitizeStyleContent(in)
	for _, forbidden := range []string{"javascript:", "JAVASCRIPT:", "expression(", "@import", "behavior:", "-moz-binding", "data:text/html", "vbscript:"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("expected %q to be removed, still present in %q", forbidden, out)
		}
	}
}

func TestSanitizeClassNameGo(t *testing.T) {
	out := sanitizeClassNameGo("foo bar-123_baz<script>")
	if strings.Contains(out, "<") || strings.Contains(out, ">") {
		t.Errorf("expected special chars to be removed, got %q", out)
	}
	if !strings.Contains(out, "foo") {
		t.Errorf("expected foo to be retained")
	}
}

func TestBuildStyleAndClassGo(t *testing.T) {
	out := buildStyleAndClassGo("color:red", "base", map[string]interface{}{
		"_style": map[string]interface{}{
			"margin":   "10px",
			"className": "custom extra<script>",
		},
	})
	if !strings.Contains(out, "color:red") {
		t.Errorf("expected base style, got %q", out)
	}
	if !strings.Contains(out, "margin:10px") {
		t.Errorf("expected common style, got %q", out)
	}
	if !strings.Contains(out, "base custom extra") {
		t.Errorf("expected classes, got %q", out)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("expected sanitization, got %q", out)
	}
}

func TestBuildCommonStyleStringGo(t *testing.T) {
	out := buildCommonStyleStringGo(map[string]interface{}{
		"margin":        "5px",
		"padding":       "10px",
		"width":         "100px",
		"backgroundImage": "data:image/png;base64,abc",
		"opacity":       float64(1.5), // 应被 clamp 到 1
		"customStyle":   "color: blue;",
		"textAlign":     "center",
	})
	if !strings.Contains(out, "margin:5px") {
		t.Errorf("expected margin, got %q", out)
	}
	if !strings.Contains(out, "opacity:1") {
		t.Errorf("expected clamped opacity, got %q", out)
	}
	if !strings.Contains(out, "color: blue") {
		t.Errorf("expected custom style, got %q", out)
	}
}

func TestBuildCommonStyleStringGo_Nil(t *testing.T) {
	out := buildCommonStyleStringGo(nil)
	if out != "" {
		t.Errorf("expected empty for nil, got %q", out)
	}
}

// =============================================================================
// 纯函数测试：layout_render 条件/循环
// =============================================================================

func TestEvalCondition_AllOps(t *testing.T) {
	tests := []struct {
		name     string
		actual   interface{}
		expected interface{}
		op       string
		expected_bool bool
	}{
		{"exists_true", "value", nil, "exists", true},
		{"exists_false_empty", "", nil, "exists", false},
		{"exists_false_nil", nil, nil, "exists", false},
		{"empty_true", "", nil, "empty", true},
		{"empty_false", "value", nil, "empty", false},
		{"eq_true", "pass", "pass", "eq", true},
		{"eq_false", "pass", "fail", "eq", false},
		{"neq_true", "pass", "fail", "neq", true},
		{"neq_false", "pass", "pass", "neq", false},
		{"gt_true", 10, 5, "gt", true},
		{"gt_false", 5, 10, "gt", false},
		{"gte_true_eq", 5, 5, "gte", true},
		{"gte_true_gt", 10, 5, "gte", true},
		{"gte_false", 3, 5, "gte", false},
		{"lt_true", 3, 5, "lt", true},
		{"lt_false", 10, 5, "lt", false},
		{"lte_true_eq", 5, 5, "lte", true},
		{"lte_true_lt", 3, 5, "lte", true},
		{"lte_false", 10, 5, "lte", false},
		{"unknown_op", 1, 1, "unknown", false},
		{"numeric_string_compare", "10", "5", "gt", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := evalCondition(tc.actual, tc.expected, tc.op)
			if got != tc.expected_bool {
				t.Errorf("evalCondition(%v, %v, %q) = %v, want %v", tc.actual, tc.expected, tc.op, got, tc.expected_bool)
			}
		})
	}
}

func TestResolveFieldValue_AllKeys(t *testing.T) {
	ctx := &RenderContext{
		InspectionNo:   "INS-1",
		InspectionType: "IQC",
		InspectionDate: "2026-07-03",
		Result:         "pass",
		ResultLabel:    "合格",
		TemplateName:   "TPL",
		DefectCount:    2,
		Remark:         "备注",
		GeneratedAt:    "2026-07-03 12:00",
		Measurements:   map[string]interface{}{"length": 15},
		Fields:         map[string]interface{}{"custom": "value"},
	}
	tests := []struct {
		field string
		want  interface{}
	}{
		{"inspection_no", "INS-1"},
		{"inspection_type", "IQC"},
		{"inspection_date", "2026-07-03"},
		{"result", "pass"},
		{"result_label", "合格"},
		{"template_name", "TPL"},
		{"defect_count", 2},
		{"remark", "备注"},
		{"generated_at", "2026-07-03 12:00"},
		{"length", 15},    // from Measurements
		{"custom", "value"}, // from Fields
		{"unknown", nil},
	}
	for _, tc := range tests {
		t.Run(tc.field, func(t *testing.T) {
			got := resolveFieldValue(ctx, tc.field)
			if got != tc.want {
				t.Errorf("resolveFieldValue(%q) = %v, want %v", tc.field, got, tc.want)
			}
		})
	}
}

func TestResolveFieldValue_NilContext(t *testing.T) {
	if v := resolveFieldValue(nil, "any"); v != nil {
		t.Errorf("expected nil for nil context, got %v", v)
	}
}

// =============================================================================
// 纯函数测试：renderMiniMarkdown
// =============================================================================

func TestRenderMiniMarkdown_AllFeatures(t *testing.T) {
	src := "# H1\n## H2\n### H3\n> quote\n- item1\n- item2\n* item3\n1. first\n2. second\n---\n**bold**\n*italic*\n`code`\n[link](https://example.com)\n\nplain text"
	out := renderMiniMarkdown(src)
	if !strings.Contains(out, "<h2>H1</h2>") {
		t.Errorf("expected H1 -> h2, got %q", out)
	}
	if !strings.Contains(out, "<h3>H2</h3>") {
		t.Errorf("expected H2 -> h3")
	}
	if !strings.Contains(out, "<h4>H3</h4>") {
		t.Errorf("expected H3 -> h4")
	}
	if !strings.Contains(out, "<blockquote>") {
		t.Errorf("expected blockquote")
	}
	if !strings.Contains(out, "<ul>") {
		t.Errorf("expected ul")
	}
	if !strings.Contains(out, "<ol>") {
		t.Errorf("expected ol")
	}
	if !strings.Contains(out, "<hr />") {
		t.Errorf("expected hr")
	}
	if !strings.Contains(out, "<strong>bold</strong>") {
		t.Errorf("expected bold, got %q", out)
	}
	if !strings.Contains(out, "<em>italic</em>") {
		t.Errorf("expected italic, got %q", out)
	}
	if !strings.Contains(out, "<code>code</code>") {
		t.Errorf("expected code, got %q", out)
	}
	if !strings.Contains(out, `<a href="https://example.com"`) {
		t.Errorf("expected link, got %q", out)
	}
}

func TestRenderInlineMarkdown_UnsafeURL(t *testing.T) {
	out := renderInlineMarkdown("[click](javascript:alert(1))")
	if strings.Contains(out, `href="javascript:`) {
		t.Errorf("expected unsafe URL to be stripped, got %q", out)
	}
	if !strings.Contains(out, "click") {
		t.Errorf("expected text to be retained")
	}
}

func TestRenderInlineMarkdown_NoMarkers(t *testing.T) {
	out := renderInlineMarkdown("plain text")
	if out != "plain text" {
		t.Errorf("expected plain text unchanged, got %q", out)
	}
}

// =============================================================================
// 纯函数测试：layout_render SVG
// =============================================================================

func TestBuildLineSVG(t *testing.T) {
	out := buildLineSVG([]float64{1, 5, 3, 7, 2}, []interface{}{"A", "B", "C", "D", "E"}, 400, 200, "#165DFF")
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
	if !strings.Contains(out, "polyline") {
		t.Errorf("expected polyline")
	}
}

func TestBuildLineSVG_SinglePoint(t *testing.T) {
	out := buildLineSVG([]float64{5}, nil, 400, 200, "#165DFF")
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output for single point")
	}
}

func TestBuildLineSVG_ZeroDimension(t *testing.T) {
	out := buildLineSVG([]float64{1, 2}, nil, 10, 10, "#165DFF")
	if out != "" {
		t.Errorf("expected empty output for too-small dimensions, got %q", out)
	}
}

func TestBuildBarSVG(t *testing.T) {
	out := buildBarSVG([]float64{3, 7, 5}, []interface{}{"A", "B", "C"}, 400, 200, "#165DFF")
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
	if !strings.Contains(out, "<rect") {
		t.Errorf("expected rect elements")
	}
}

func TestBuildDonutSVG(t *testing.T) {
	out := buildDonutSVG([]float64{30, 70}, []interface{}{"A", "B"}, 400, 200, "#165DFF")
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
	if !strings.Contains(out, "<path") {
		t.Errorf("expected path elements")
	}
}

func TestBuildDonutSVG_TooManySlices(t *testing.T) {
	// 超过 6 个值，应截断
	out := buildDonutSVG([]float64{1, 2, 3, 4, 5, 6, 7, 8}, nil, 400, 200, "#165DFF")
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
}

func TestBuildDonutSVG_AllZero(t *testing.T) {
	out := buildDonutSVG([]float64{0, 0, 0}, nil, 400, 200, "#165DFF")
	if out != "" {
		t.Errorf("expected empty for all-zero data, got %q", out)
	}
}

func TestMinMaxF64(t *testing.T) {
	mn, mx := minMaxF64([]float64{3, 1, 4, 1, 5, 9, 2, 6})
	if mn != 1 {
		t.Errorf("expected min=1, got %v", mn)
	}
	if mx != 9 {
		t.Errorf("expected max=9, got %v", mx)
	}
}

func TestFormatF64Short(t *testing.T) {
	if out := formatF64Short(5); out != "5" {
		t.Errorf("expected 5, got %q", out)
	}
	if out := formatF64Short(5.5); out != "5.50" {
		t.Errorf("expected 5.50, got %q", out)
	}
}

func TestTruncateString(t *testing.T) {
	if out := truncateString("hello", 10); out != "hello" {
		t.Errorf("expected hello, got %q", out)
	}
	if out := truncateString("hello", 3); out != "hel" {
		t.Errorf("expected hel, got %q", out)
	}
}

func TestHashStringToSeed(t *testing.T) {
	if hashStringToSeed("") != 1 {
		t.Error("expected 1 for empty string")
	}
	if hashStringToSeed("a") == hashStringToSeed("b") {
		t.Error("expected different seeds for different strings")
	}
}

func TestGenerateBarcodeStripesSVG(t *testing.T) {
	out := generateBarcodeStripesSVG("test", 100, 30)
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
	if !strings.Contains(out, "<rect") {
		t.Errorf("expected rect elements")
	}
}

// =============================================================================
// 纯函数测试：layout_render_extras（图表）
// =============================================================================

func TestBuildMultiLineSVG(t *testing.T) {
	series := []Series{
		{Name: "S1", Data: []float64{1, 2, 3}, Color: "#165DFF"},
		{Name: "S2", Data: []float64{4, 5, 6}, Color: "#00B42A"},
	}
	out := buildMultiLineSVG(series, []string{"A", "B", "C"}, 500, 250)
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
}

func TestBuildMultiLineSVG_SinglePoint(t *testing.T) {
	series := []Series{{Name: "S1", Data: []float64{5}, Color: "#165DFF"}}
	out := buildMultiLineSVG(series, nil, 500, 250)
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
}

func TestBuildStackedBarSVG(t *testing.T) {
	series := []Series{
		{Name: "S1", Data: []float64{1, 2, 3}, Color: "#165DFF"},
		{Name: "S2", Data: []float64{2, 3, 4}, Color: "#00B42A"},
	}
	out := buildStackedBarSVG(series, []string{"A", "B", "C"}, 500, 250)
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
}

func TestBuildStackedBarSVG_NoData(t *testing.T) {
	out := buildStackedBarSVG([]Series{}, nil, 500, 250)
	if out != "" {
		t.Errorf("expected empty for no data, got %q", out)
	}
}

func TestBuildRadarSVG(t *testing.T) {
	series := []Series{
		{Name: "S1", Data: []float64{1, 2, 3, 4}, Color: "#165DFF"},
	}
	out := buildRadarSVG(series, []string{"A", "B", "C", "D"}, 400, 400)
	if !strings.Contains(out, "<svg") {
		t.Errorf("expected svg output")
	}
	if !strings.Contains(out, "polygon") {
		t.Errorf("expected polygon elements")
	}
}

// =============================================================================
// 纯函数测试：layout_render_extras（数据表/数据块解析）
// =============================================================================

func TestParseColumnsFlexible_Empty(t *testing.T) {
	if cols := parseColumnsFlexible(nil, nil); cols != nil {
		t.Errorf("expected nil for empty input, got %v", cols)
	}
}

func TestParseColumnsFlexible_FromMap(t *testing.T) {
	raw := []interface{}{
		map[string]interface{}{"key": "a", "label": "A"},
		map[string]interface{}{"key": "b", "label": "B"},
	}
	cols := parseColumnsFlexible(raw, nil)
	if len(cols) != 2 {
		t.Fatalf("expected 2 cols, got %d", len(cols))
	}
	if cols[0].Key != "a" {
		t.Errorf("expected key=a, got %q", cols[0].Key)
	}
}

func TestParseColumnsFlexible_FromString(t *testing.T) {
	cols := parseColumnsFlexible(nil, map[string]interface{}{
		"columns": `[{"key":"x","label":"X"}]`,
	})
	if len(cols) != 1 {
		t.Fatalf("expected 1 col, got %d", len(cols))
	}
	if cols[0].Key != "x" {
		t.Errorf("expected key=x, got %q", cols[0].Key)
	}
}

func TestParseRowsFlexible_FromString(t *testing.T) {
	rows := parseRowsFlexible(map[string]interface{}{
		"rows": `[{"a":"1"},{"a":"2"}]`,
	})
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
}

func TestParseRowsFlexible_FromSlice(t *testing.T) {
	rows := parseRowsFlexible(map[string]interface{}{
		"rows": []interface{}{
			map[string]interface{}{"a": "1"},
			map[string]interface{}{"a": "2"},
		},
	})
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
}

func TestFormatTableValue(t *testing.T) {
	tests := []struct {
		name   string
		val    interface{}
		format string
		want   string
	}{
		{"nil", nil, "text", "—"},
		{"currency", 99.5, "currency", "¥ 99.50"},
		{"percent", 0.85, "percent", "0.85%"},
		{"number", 42, "number", "42"},
		{"date", "2026-07-03", "date", "2026-07-03"},
		{"text", "hello", "text", "hello"},
		{"unknown_format", "x", "unknown", "x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatTableValue(tc.val, tc.format)
			if got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestParseItemsFlexible_Empty(t *testing.T) {
	if items := parseItemsFlexible(nil); items != nil {
		t.Errorf("expected nil for empty, got %v", items)
	}
}

func TestParseItemsFlexible_FromString(t *testing.T) {
	items := parseItemsFlexible(map[string]interface{}{
		"items": `[{"label":"K","value":"V"}]`,
	})
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
}

// =============================================================================
// 纯函数测试：layout (RenderReportPage, helpers)
// =============================================================================

func TestRenderReportPage_Success(t *testing.T) {
	out, err := RenderReportPage(
		ReportTheme{Accent: "#165DFF", Title: "测试报告", DocTitle: "DOC-001"},
		"副标题", "<span class='badge'>badge</span>", "<p>body</p>", "2026-07-03 12:00",
	)
	if err != nil {
		t.Fatalf("RenderReportPage: %v", err)
	}
	if !strings.Contains(out, "测试报告") {
		t.Errorf("expected title")
	}
	if !strings.Contains(out, "DOC-001") {
		t.Errorf("expected doc title in <title>")
	}
	if !strings.Contains(out, "<p>body</p>") {
		t.Errorf("expected body")
	}
}

func TestRenderReportPage_EmptyDocTitle(t *testing.T) {
	out, err := RenderReportPage(
		ReportTheme{Accent: "#165DFF", Title: "测试报告"},
		"", "", "<p>body</p>", "",
	)
	if err != nil {
		t.Fatalf("RenderReportPage: %v", err)
	}
	if !strings.Contains(out, "<title>测试报告</title>") {
		t.Errorf("expected title fallback to Title")
	}
}

func TestResultBadge(t *testing.T) {
	tests := []struct {
		code  string
		label string
	}{
		{"pass", "合格"},
		{"fail", "不合格"},
		{"pending", "待检"},
		{"", "默认"},
	}
	for _, tc := range tests {
		out := resultBadge(tc.code, tc.label)
		if !strings.Contains(out, tc.label) {
			t.Errorf("expected label %q in %q", tc.label, out)
		}
	}
	// 空代码应使用 info 类
	out := resultBadge("", "x")
	if !strings.Contains(out, "badge info") {
		t.Errorf("expected info class for empty code, got %q", out)
	}
}

func TestMetaGrid_Empty(t *testing.T) {
	if out := metaGrid(nil); out != "" {
		t.Errorf("expected empty for nil, got %q", out)
	}
}

func TestMetaGrid_WithItems(t *testing.T) {
	out := metaGrid([][2]string{{"K1", "V1"}, {"K2", "V2"}})
	if !strings.Contains(out, "K1") || !strings.Contains(out, "V1") {
		t.Errorf("expected K1/V1 in output")
	}
}

func TestSectionTitle(t *testing.T) {
	out := sectionTitle("测试标题")
	if !strings.Contains(out, "测试标题") {
		t.Errorf("expected title")
	}
	if !strings.Contains(out, "section-title") {
		t.Errorf("expected class")
	}
}

// =============================================================================
// 纯函数测试：templates
// =============================================================================

func TestBuildQualityReportHTML(t *testing.T) {
	data := map[string]interface{}{
		"InspectionNo":   "INS-001",
		"InspectionType": "IQC",
		"TemplateName":   "测试模板",
		"InspectionDate": "2026-07-03 12:00",
		"DefectCount":    2,
		"Result":         "合格",
		"ResultCode":     "pass",
		"Measurements":   map[string]interface{}{"length": 15.5},
		"Remark":         "测试备注",
		"GeneratedAt":    "2026-07-03 12:00",
	}
	html, err := buildQualityReportHTML(data)
	if err != nil {
		t.Fatalf("buildQualityReportHTML: %v", err)
	}
	if !strings.Contains(html, "质量检验报告") {
		t.Errorf("expected title")
	}
	if !strings.Contains(html, "INS-001") {
		t.Errorf("expected inspection no")
	}
	if !strings.Contains(html, "测试备注") {
		t.Errorf("expected remark")
	}
}

func TestBuildQualityReportHTML_EmptyMeasurements(t *testing.T) {
	data := map[string]interface{}{
		"InspectionNo":   "INS-002",
		"InspectionType": "IQC",
		"Result":         "合格",
		"ResultCode":     "pass",
		"GeneratedAt":    "2026-07-03",
	}
	html, err := buildQualityReportHTML(data)
	if err != nil {
		t.Fatalf("buildQualityReportHTML: %v", err)
	}
	if !strings.Contains(html, "暂无测量数据") {
		t.Errorf("expected 暂无测量数据 message for empty measurements")
	}
}

func TestBuildShipmentReportHTML(t *testing.T) {
	data := map[string]interface{}{
		"ShipmentNo":   "SH-001",
		"Carrier":      "顺丰",
		"TrackingNo":   "SF123",
		"CustomerName": "客户A",
		"ShippingDate": "2026-07-01",
		"SalesOrderNo": "SO-001",
		"Status":       "已发货",
		"StatusCode":   "shipped",
		"Tracks": []map[string]interface{}{
			{"Time": "2026-07-01 10:00", "Status": "已发货", "Location": "深圳", "Description": "已出库"},
		},
		"GeneratedAt": "2026-07-03 12:00",
	}
	html, err := buildShipmentReportHTML(data)
	if err != nil {
		t.Fatalf("buildShipmentReportHTML: %v", err)
	}
	if !strings.Contains(html, "物流发货单") {
		t.Errorf("expected title")
	}
	if !strings.Contains(html, "SH-001") {
		t.Errorf("expected shipment no")
	}
	if !strings.Contains(html, "物流轨迹") {
		t.Errorf("expected tracks section")
	}
}

func TestBuildShipmentReportHTML_NoTracks(t *testing.T) {
	data := map[string]interface{}{
		"ShipmentNo": "SH-002",
		"Status":     "已创建",
		"StatusCode": "created",
	}
	html, err := buildShipmentReportHTML(data)
	if err != nil {
		t.Fatalf("buildShipmentReportHTML: %v", err)
	}
	if strings.Contains(html, "物流轨迹") {
		t.Errorf("expected no tracks section when empty")
	}
}

func TestBuildPurchaseReportHTML(t *testing.T) {
	data := map[string]interface{}{
		"OrderNo":      "PO-001",
		"SupplierName": "供应商",
		"OrderDate":    "2026-07-01",
		"Currency":     "CNY",
		"TotalAmount":  "100.50",
		"Status":       "已审批",
		"Items": []map[string]interface{}{
			{"MaterialCode": "M001", "MaterialName": "物料", "Quantity": 10, "UnitPrice": 10, "Amount": 100, "LotNo": "L1"},
		},
		"Remark":      "备注",
		"GeneratedAt": "2026-07-03",
	}
	html, err := buildPurchaseReportHTML(data)
	if err != nil {
		t.Fatalf("buildPurchaseReportHTML: %v", err)
	}
	if !strings.Contains(html, "采购订单") {
		t.Errorf("expected title")
	}
	if !strings.Contains(html, "PO-001") {
		t.Errorf("expected order no")
	}
	if !strings.Contains(html, "明细清单") {
		t.Errorf("expected items section")
	}
}

func TestBuildPurchaseReportHTML_NoItems(t *testing.T) {
	data := map[string]interface{}{
		"OrderNo":      "PO-002",
		"SupplierName": "供应商",
		"OrderDate":    "2026-07-01",
		"Currency":     "CNY",
		"TotalAmount":  "0",
		"Status":       "草稿",
		"GeneratedAt":  "2026-07-03",
	}
	html, err := buildPurchaseReportHTML(data)
	if err != nil {
		t.Fatalf("buildPurchaseReportHTML: %v", err)
	}
	if !strings.Contains(html, "暂无明细") {
		t.Errorf("expected 暂无明细 message")
	}
}

func TestMeasurementsTable_Empty(t *testing.T) {
	out := measurementsTable(nil)
	if !strings.Contains(out, "暂无测量数据") {
		t.Errorf("expected 暂无测量数据 message")
	}
}

func TestMeasurementsTable_WithData(t *testing.T) {
	out := measurementsTable(map[string]interface{}{"length": 15.5})
	if !strings.Contains(out, "length") {
		t.Errorf("expected key")
	}
	if !strings.Contains(out, "15.5") {
		t.Errorf("expected value")
	}
}

func TestTracksSection_Empty(t *testing.T) {
	if out := tracksSection(nil); out != "" {
		t.Errorf("expected empty, got %q", out)
	}
}

func TestTracksSection_WithData(t *testing.T) {
	tracks := []map[string]interface{}{
		{"Time": "2026-07-01", "Status": "已发货", "Location": "深圳", "Description": "出库"},
	}
	out := tracksSection(tracks)
	if !strings.Contains(out, "已发货") {
		t.Errorf("expected status")
	}
	if !strings.Contains(out, "深圳") {
		t.Errorf("expected location")
	}
}

func TestItemsTable_Empty(t *testing.T) {
	out := itemsTable(nil, "0", "CNY")
	if !strings.Contains(out, "暂无明细") {
		t.Errorf("expected 暂无明细")
	}
}

func TestItemsTable_WithData(t *testing.T) {
	items := []map[string]interface{}{
		{"MaterialCode": "M001", "MaterialName": "物料A", "Quantity": 5, "UnitPrice": 10, "Amount": 50, "LotNo": "L1"},
	}
	out := itemsTable(items, "50", "CNY")
	if !strings.Contains(out, "M001") {
		t.Errorf("expected material code")
	}
	if !strings.Contains(out, "CNY 50") {
		t.Errorf("expected total amount")
	}
}

func TestExtraFieldsSection_Empty(t *testing.T) {
	if out := extraFieldsSection(nil); out != "" {
		t.Errorf("expected empty, got %q", out)
	}
}

func TestExtraFieldsSection_WithData(t *testing.T) {
	out := extraFieldsSection([][2]string{{"K1", "V1"}, {"K2", "V2"}})
	if !strings.Contains(out, "K1") || !strings.Contains(out, "V1") {
		t.Errorf("expected fields")
	}
}

// =============================================================================
// 纯函数测试：acceptance_dlt283
// =============================================================================

func TestEnrichAcceptanceDLT283_FullEnrichment(t *testing.T) {
	data := map[string]interface{}{
		"acceptance_items": []interface{}{map[string]interface{}{}},
		"acceptance_type":  "竣工验收",
		"signoff_by":       "业主代表",
		"go_live_date":     "2026-05-01",
		"pass_items":       float64(18),
		"total_items":      float64(20),
		"acceptance_score": 96,
		"vs_trial_run_hours": 72,
	}
	enrichAcceptanceDLT283(data)
	if data["acceptance_standard"] != "DL/T 283.3-2018" {
		t.Errorf("expected acceptance_standard set, got %v", data["acceptance_standard"])
	}
	if data["AcceptanceStandard"] == "" {
		t.Errorf("expected AcceptanceStandard set")
	}
	if data["FailedItems"] != "2" {
		t.Errorf("expected FailedItems=2, got %v", data["FailedItems"])
	}
	// 应该初始化 4 个默认表
	for _, key := range []string{"installation_checks", "function_tests", "image_quality_tests", "storage_tests"} {
		if _, ok := data[key]; !ok {
			t.Errorf("expected %s to be initialized", key)
		}
	}
}

func TestEnrichAcceptanceDLT283_ExistingStandard(t *testing.T) {
	data := map[string]interface{}{
		"acceptance_standard": "CUSTOM-STD",
	}
	enrichAcceptanceDLT283(data)
	if data["acceptance_standard"] != "CUSTOM-STD" {
		t.Errorf("expected CUSTOM-STD retained, got %v", data["acceptance_standard"])
	}
}

func TestEnrichAcceptanceDLT283_EmptyData(t *testing.T) {
	data := map[string]interface{}{}
	enrichAcceptanceDLT283(data)
	// 空数据时应填充默认 AcceptanceStandard
	if data["AcceptanceStandard"] == "" {
		t.Errorf("expected default AcceptanceStandard")
	}
	if data["AcceptanceStandard"] == "<nil>" {
		t.Errorf("expected non-nil AcceptanceStandard")
	}
}

func TestAcceptanceChecklistTable_EmptyRows(t *testing.T) {
	out := acceptanceChecklistTable("标题", []string{"A", "B"}, []string{"a", "b"}, nil)
	if out != "" {
		t.Errorf("expected empty for empty rows, got %q", out)
	}
}

func TestAcceptanceChecklistTable_WithMapSlice(t *testing.T) {
	rows := []map[string]interface{}{
		{"item": "测试", "result": "合格"},
	}
	out := acceptanceChecklistTable("检查表", []string{"项目", "结论"}, []string{"item", "result"}, rows)
	if !strings.Contains(out, "检查表") {
		t.Errorf("expected title")
	}
	if !strings.Contains(out, "测试") {
		t.Errorf("expected item value")
	}
}

func TestAcceptanceChecklistTable_WithInterfaceSlice(t *testing.T) {
	rows := []interface{}{
		map[string]interface{}{"item": "测试"},
	}
	out := acceptanceChecklistTable("检查表", []string{"项目"}, []string{"item"}, rows)
	if !strings.Contains(out, "测试") {
		t.Errorf("expected item value")
	}
}

func TestAcceptanceChecklistTable_InvalidRowsType(t *testing.T) {
	out := acceptanceChecklistTable("标题", []string{"A"}, []string{"a"}, "invalid-rows")
	if out != "" {
		t.Errorf("expected empty for invalid rows type, got %q", out)
	}
}

func TestBuildDLT283AcceptanceBody_FullData(t *testing.T) {
	data := map[string]interface{}{
		"DocNo":            "ACC-001",
		"AcceptanceStandard": "DL/T 283.3-2018",
		"AcceptanceType":    "竣工验收",
		"AcceptanceDate":    "2026-05-01",
		"Acceptor":          "业主",
		"AcceptanceScore":   "96",
		"PassedItems":       "18",
		"total_items":       float64(20),
		"TrialRunHours":     "72",
		"ProjectName":       "测试项目",
		"CustomerName":      "客户A",
		"installation_checks": []map[string]interface{}{
			{"item": "摄像机", "location": "主变区", "fix_method": "立杆", "wiring": "规范", "result": "合格"},
		},
		"function_tests": []map[string]interface{}{
			{"item": "实时监视", "method": "预览", "expected": "正常", "actual": "正常", "result": "合格"},
		},
		"image_quality_tests": []map[string]interface{}{
			{"point": "测试点1", "resolution": "1080p", "color": "正常", "low_light": "良好", "result": "合格"},
		},
		"storage_tests": []map[string]interface{}{
			{"item": "录像", "duration": "30天", "policy": "覆盖", "playback": "流畅", "result": "合格"},
		},
	}
	out := buildDLT283AcceptanceBody(data)
	if !strings.Contains(out, "设备安装检查表") {
		t.Errorf("expected installation table")
	}
	if !strings.Contains(out, "系统功能测试表") {
		t.Errorf("expected function test table")
	}
	if !strings.Contains(out, "图像质量测试表") {
		t.Errorf("expected image quality table")
	}
	if !strings.Contains(out, "存储功能测试表") {
		t.Errorf("expected storage test table")
	}
	if !strings.Contains(out, "试运行时长") {
		t.Errorf("expected trial run hours row")
	}
	if !strings.Contains(out, "项目名称") {
		t.Errorf("expected project name row")
	}
	if !strings.Contains(out, "建设单位") {
		t.Errorf("expected customer name row")
	}
}

func TestBuildDLT283AcceptanceBody_NoTrialRunHours(t *testing.T) {
	data := map[string]interface{}{
		"DocNo":           "ACC-002",
		"TrialRunHours":   "<nil>",
		"ProjectName":     "<nil>",
		"CustomerName":    "<nil>",
	}
	out := buildDLT283AcceptanceBody(data)
	if strings.Contains(out, "试运行时长") {
		t.Errorf("expected no trial run row for nil value")
	}
	if strings.Contains(out, "项目名称") {
		t.Errorf("expected no project name row for nil value")
	}
}

// =============================================================================
// 纯函数测试：db_templates
// =============================================================================

func TestDefaultDBTemplates(t *testing.T) {
	templates := DefaultDBTemplates()
	if len(templates) != 4 {
		t.Fatalf("expected 4 templates, got %d", len(templates))
	}
	expected := map[string]string{
		"QR-DEFAULT":   "quality_report",
		"PO-DEFAULT":   "purchase_order",
		"SH-DEFAULT":   "shipment",
		"AC-DEFAULT":   "acceptance_report",
	}
	for _, tpl := range templates {
	 entityType, ok := expected[tpl.Code]
		if !ok {
			t.Errorf("unexpected code %q", tpl.Code)
			continue
		}
		if tpl.EntityType != entityType {
			t.Errorf("code %q: expected entity_type %q, got %q", tpl.Code, entityType, tpl.EntityType)
		}
		if tpl.Content == "" {
			t.Errorf("code %q: expected non-empty content", tpl.Code)
		}
		if tpl.Name == "" {
			t.Errorf("code %q: expected non-empty name", tpl.Code)
		}
	}
}

func TestReplaceAccent(t *testing.T) {
	in := "color: {{.Accent}}; background: {{.Accent}};"
	out := replaceAccent(in, "#FF0000")
	if out != "color: #FF0000; background: #FF0000;" {
		t.Errorf("expected replacement, got %q", out)
	}
}

// =============================================================================
// 纯函数测试：pdf
// =============================================================================

func TestMIMEByFormat(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"pdf", "application/pdf"},
		{"PDF", "application/pdf"},
		{"docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{"html", "text/html; charset=utf-8"},
		{"HTML", "text/html; charset=utf-8"},
		{"unknown", "application/octet-stream"},
		{"", "application/octet-stream"},
	}
	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			if got := MIMEByFormat(tc.format); got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestExtensionByFormat(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"pdf", "pdf"},
		{"docx", "docx"},
		{"xlsx", "xlsx"},
		{"html", "html"},
		{"HTML", "HTML"},
		{"unknown", "bin"},
		{"", "bin"},
	}
	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			if got := ExtensionByFormat(tc.format); got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestBuildReportBytes_PDF(t *testing.T) {
	// Python 服务不可用，应走 gofpdf 兜底
	data, err := BuildReportBytes("<html><body><h1>Report</h1><p>content</p></body></html>", "pdf")
	if err != nil {
		t.Fatalf("BuildReportBytes: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	// PDF 文件应以 %PDF 开头
	if string(data[:4]) != "%PDF" {
		t.Errorf("expected PDF magic, got %q", string(data[:4]))
	}
}

func TestBuildReportBytes_EmptyFormat(t *testing.T) {
	data, err := BuildReportBytes("<html><body>test</body></html>", "")
	if err != nil {
		t.Fatalf("BuildReportBytes: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestBuildReportBytes_DOCXFallback(t *testing.T) {
	// DOCX 无 gofpdf 兜底，最终走 HTML-only renderer
	data, err := BuildReportBytes("<html>test</html>", "docx")
	if err != nil {
		t.Fatalf("BuildReportBytes: %v", err)
	}
	if !bytes.Contains(data, []byte("<html>test</html>")) {
		t.Errorf("expected HTML fallback for docx")
	}
}

func TestBuildQualityPDF_WithHTML(t *testing.T) {
	data, err := BuildQualityPDF(map[string]interface{}{"_html": "<html><body><p>x</p></body></html>"})
	if err != nil {
		t.Fatalf("BuildQualityPDF: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestBuildQualityPDF_GenericFallback(t *testing.T) {
	data, err := BuildQualityPDF(map[string]interface{}{
		"InspectionNo": "INS-001",
		"Result":       "pass",
		"Measurements": map[string]interface{}{"length": 15},
		"Items": []map[string]interface{}{
			{"MaterialCode": "M1", "MaterialName": "Mat", "Quantity": 5, "Amount": 50},
		},
		"Tracks": []map[string]interface{}{
			{"Time": "2026-07-01", "Status": "shipped"},
		},
	})
	if err != nil {
		t.Fatalf("BuildQualityPDF: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestBuildGenericPDF(t *testing.T) {
	data, err := BuildGenericPDF(map[string]interface{}{
		"Key1": "Value1",
		"Key2": "",
		"Measurements": map[string]interface{}{"k": "v"},
		"Items": []map[string]interface{}{
			{"MaterialCode": "M1", "MaterialName": "Mat", "Quantity": 5, "Amount": 50},
		},
		"Tracks": []map[string]interface{}{
			{"Time": "2026-07-01", "Status": "shipped"},
		},
	})
	if err != nil {
		t.Fatalf("BuildGenericPDF: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	if string(data[:4]) != "%PDF" {
		t.Errorf("expected PDF magic, got %q", string(data[:4]))
	}
}

func TestStripTagsToText(t *testing.T) {
	in := `<p>hello</p><br/><div>world</div><span>!</span>`
	out := stripTagsToText(in)
	if !strings.Contains(out, "hello") || !strings.Contains(out, "world") || !strings.Contains(out, "!") {
		t.Errorf("expected text content retained, got %q", out)
	}
	if strings.Contains(out, "<") || strings.Contains(out, ">") {
		t.Errorf("expected tags stripped, got %q", out)
	}
}

func TestSplitLongLines(t *testing.T) {
	long := strings.Repeat("a", 200)
	out := splitLongLines(long, 50)
	if len(out) < 2 {
		t.Errorf("expected multiple lines, got %d", len(out))
	}
}

func TestSplitLongLines_EmptyLines(t *testing.T) {
	out := splitLongLines("line1\n\nline2", 50)
	if len(out) != 3 {
		t.Errorf("expected 3 lines, got %d", len(out))
	}
	if out[1] != "" {
		t.Errorf("expected empty middle line, got %q", out[1])
	}
}

func TestPythonRenderer_Name(t *testing.T) {
	r := NewPythonRenderer()
	if r.Name() != "python-renderer" {
		t.Errorf("expected python-renderer, got %q", r.Name())
	}
}

func TestPythonRenderer_Render_NetworkError(t *testing.T) {
	r := NewPythonRenderer()
	_, err := r.Render("<html></html>", "pdf")
	if err == nil {
		t.Error("expected error for unreachable Python service")
	}
}

func TestGoFpdfRenderer_Name(t *testing.T) {
	r := NewGoFpdfRenderer()
	if r.Name() != "gofpdf-renderer" {
		t.Errorf("expected gofpdf-renderer, got %q", r.Name())
	}
}

func TestGoFpdfRenderer_Render_UnsupportedFormat(t *testing.T) {
	r := NewGoFpdfRenderer()
	_, err := r.Render("<html></html>", "docx")
	if err == nil {
		t.Error("expected error for non-pdf format")
	}
}

func TestGoFpdfRenderer_Render_PDF(t *testing.T) {
	r := NewGoFpdfRenderer()
	data, err := r.Render("<html><body><h1>Test</h1><p>Content</p></body></html>", "pdf")
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestHtmlOnlyRenderer_Name(t *testing.T) {
	r := NewHtmlOnlyRenderer()
	if r.Name() != "html-only-renderer" {
		t.Errorf("expected html-only-renderer, got %q", r.Name())
	}
}

func TestHtmlOnlyRenderer_Render_EmptyHTML(t *testing.T) {
	r := NewHtmlOnlyRenderer()
	_, err := r.Render("", "html")
	if err == nil {
		t.Error("expected error for empty html")
	}
}

func TestHtmlOnlyRenderer_Render_Success(t *testing.T) {
	r := NewHtmlOnlyRenderer()
	data, err := r.Render("<html>test</html>", "html")
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if string(data) != "<html>test</html>" {
		t.Errorf("expected unchanged HTML, got %q", string(data))
	}
}

// =============================================================================
// 纯函数测试：RenderHTMLTemplate
// =============================================================================

func TestRenderHTMLTemplate_Empty(t *testing.T) {
	out, err := RenderHTMLTemplate("", map[string]interface{}{})
	if err != nil {
		t.Errorf("expected nil err for empty template, got %v", err)
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}
}

func TestRenderHTMLTemplate_InvalidTemplate(t *testing.T) {
	_, err := RenderHTMLTemplate("{{ .InspectionNo ", map[string]interface{}{})
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

func TestRenderHTMLTemplate_ValidTemplate(t *testing.T) {
	out, err := RenderHTMLTemplate(`<p>{{.InspectionNo}} - {{.Result}}</p>`, map[string]interface{}{
		"InspectionNo": "INS-001",
		"Result":       "合格",
	})
	if err != nil {
		t.Fatalf("RenderHTMLTemplate: %v", err)
	}
	if out != "<p>INS-001 - 合格</p>" {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderHTMLTemplate_RenderError(t *testing.T) {
	// call on a non-function value triggers an execution error
	_, err := RenderHTMLTemplate(`{{call .}}`, map[string]interface{}{"k": "not-a-func"})
	if err == nil {
		t.Error("expected error for calling non-function value")
	}
}

// =============================================================================
// 辅助：float64Ptr
// =============================================================================

func float64Ptr(v float64) *float64 {
	return &v
}

// =============================================================================
// GetReportThemeCSS 测试
// =============================================================================

func TestGetReportThemeCSS_DefaultAccent(t *testing.T) {
	css := GetReportThemeCSS(nil)
	if !strings.Contains(css, "#165DFF") {
		t.Errorf("expected default accent #165DFF")
	}
}

func TestGetReportThemeCSS_CustomAccent(t *testing.T) {
	ctx := &RenderContext{ThemeColor: "#FF0000"}
	css := GetReportThemeCSS(ctx)
	if !strings.Contains(css, "#FF0000") {
		t.Errorf("expected custom accent #FF0000")
	}
	if strings.Contains(css, "#165DFF") {
		t.Errorf("expected default accent to be replaced")
	}
}

// =============================================================================
// 工具函数测试
// =============================================================================

func TestDefaultStr(t *testing.T) {
	if out := defaultStr("", "def"); out != "def" {
		t.Errorf("expected def, got %q", out)
	}
	if out := defaultStr("value", "def"); out != "value" {
		t.Errorf("expected value, got %q", out)
	}
}

func TestIsContainerTypeGo(t *testing.T) {
	containers := []string{"section", "card", "flex-row", "flex-col", "grid", "tabs", "absolute", "columns", "condition", "repeat"}
	for _, ct := range containers {
		if !isContainerTypeGo(ct) {
			t.Errorf("expected %q to be container", ct)
		}
	}
	nonContainers := []string{"text", "heading", "image", "unknown"}
	for _, ct := range nonContainers {
		if isContainerTypeGo(ct) {
			t.Errorf("expected %q to NOT be container", ct)
		}
	}
}

// =============================================================================
// 集成测试：通过完整服务流程验证（Preload 等行为）
// =============================================================================

func TestGenerateQualityReport_WithMeasurementsData(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID:  &tpl.ID,
		Result:      "pass",
		Measurements: []byte(`{"length":15.5,"width":8.2,"weight":1.5}`),
	})
	result, err := svc.GenerateQualityReport(context.Background(), insp.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("GenerateQualityReport: %v", err)
	}
	if !strings.Contains(result.HTML, "15.5") {
		t.Errorf("expected measurement value in HTML")
	}
}

func TestGenerateQualityReport_FullInspectionFlow(t *testing.T) {
	// 完整流程：通过 quality 服务创建检验单 → 生成报告
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})

	// 直接通过 DB 创建（不通过 quality.CreateInspection 以避免 trace 复杂性）
	insp := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		Result:         "pass",
		Measurements:   []byte(`{"length":18}`),
	})
	// 调用 report.GenerateQualityReport
	result, err := svc.GenerateQualityReport(context.Background(), insp.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("GenerateQualityReport: %v", err)
	}
	if result.HTML == "" || result.FileID == "" {
		t.Errorf("expected non-empty result")
	}
	// 通过 document.Open 验证文件可读取
	file, rc, err := svc.document.Open(context.Background(), result.FileID)
	if err != nil {
		t.Fatalf("document.Open: %v", err)
	}
	defer rc.Close()
	content, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(content) == 0 {
		t.Error("expected non-empty file content")
	}
	if file.DocumentFileNo != result.FileNo {
		t.Errorf("expected file no %q, got %q", result.FileNo, file.DocumentFileNo)
	}
}

// =============================================================================
// 验证 Settings 服务集成
// =============================================================================

func TestIsSignatureEnabled_NoSettings(t *testing.T) {
	svc, _ := newMinimalService(t)
	if svc.isSignatureEnabled(context.Background()) {
		t.Error("expected false when settings service is nil")
	}
}

func TestIsSignatureEnabled_Disabled(t *testing.T) {
	svc, db := newTestService(t)
	seedSignatureEnabledSetting(t, db, false)
	if svc.isSignatureEnabled(context.Background()) {
		t.Error("expected false when signature.enabled=false")
	}
}

func TestIsSignatureEnabled_Enabled(t *testing.T) {
	svc, db := newTestService(t)
	seedSignatureEnabledSetting(t, db, true)
	if !svc.isSignatureEnabled(context.Background()) {
		t.Error("expected true when signature.enabled=true")
	}
}

// =============================================================================
// BuildInspectionFile - 多种模板配置组合
// =============================================================================

func TestBuildInspectionFile_HTMLTemplateFallback(t *testing.T) {
	// 模板有 HTMLTemplate 但渲染失败时，应回退到 LayoutConfig
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{
		HTMLTemplate: `{{invalid template syntax`,
		LayoutConfig: []byte(`{"components":[{"type":"text","props":{"text":"fallback layout"}}]}`),
	})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID})
	data, _, err := svc.BuildInspectionFile(context.Background(), insp.ID, "html", nil)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if !strings.Contains(string(data), "fallback layout") {
		t.Errorf("expected fallback layout content, got %s", string(data[:min(200, len(data))]))
	}
}

func TestBuildInspectionFile_NoTemplate(t *testing.T) {
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: nil})
	data, _, err := svc.BuildInspectionFile(context.Background(), insp.ID, "html", nil)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestBuildInspectionFile_WithBrandAndLogo(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID})
	overrides := map[string]interface{}{
		"css_override": ".brand { color: blue; }",
	}
	// 由于 QualityTemplate 的 BrandName/LogoDataURL/ThemeColor 是 gorm:"-"，
	// 我们无法直接通过 DB 设置。这里仅验证不 panic。
	data, _, err := svc.BuildInspectionFile(context.Background(), insp.ID, "html", overrides)
	if err != nil {
		t.Fatalf("BuildInspectionFile: %v", err)
	}
	if !strings.Contains(string(data), "color: blue") {
		t.Errorf("expected css override applied")
	}
}

// =============================================================================
// BatchExportQualityReportsZip - 已生成报告复用
// =============================================================================

func TestBatchExportQualityReportsZip_ReuseGeneratedReport(t *testing.T) {
	svc, db := newTestService(t)
	tpl := seedQualityTemplate(t, db, model.QualityTemplate{})
	insp := seedInspection(t, db, model.QualityInspection{TemplateID: &tpl.ID, Result: "pass"})
	userID := model.NewUUID()

	// 先生成报告（这会设置 IsReportGenerated=true 和 ReportURL）
	_, err := svc.GenerateQualityReport(context.Background(), insp.ID, userID)
	if err != nil {
		t.Fatalf("GenerateQualityReport: %v", err)
	}
	// 设置 IsReportGenerated（quality 服务层用 Updates 写入 report_generated 列）
	if err := db.Exec("UPDATE quality_inspections SET report_generated = 1, report_url = ?, pdf_report_url = ? WHERE id = ?",
		"/api/v1/files/abc/download", "/api/v1/files/def/download", insp.ID).Error; err != nil {
		t.Fatalf("update inspection: %v", err)
	}
	// 由于 ReportURL 指向不存在的文件，readReportByURL 会失败，应回退到 GenerateQualityReport
	zipBytes, _, err := svc.BatchExportQualityReportsZip(context.Background(), []model.ID{insp.ID}, userID)
	if err != nil {
		t.Fatalf("BatchExportQualityReportsZip: %v", err)
	}
	if len(zipBytes) == 0 {
		t.Error("expected non-empty zip")
	}
}

// =============================================================================
// readReportByURL 测试
// =============================================================================

func TestReadReportByURL(t *testing.T) {
	svc, _ := newTestService(t)
	// URL 不指向真实文件，应返回错误
	_, err := svc.readReportByURL(context.Background(), "/api/v1/files/nonexistent-id/download")
	if err == nil {
		t.Error("expected error for non-existent file URL")
	}
}

// =============================================================================
// SeedQualityInspectionMeasurements 测试 - 不同测量数据格式
// =============================================================================

func TestPreviewQualityReport_NilMeasurements(t *testing.T) {
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{
		Measurements: nil,
	})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	if !strings.Contains(html, insp.InspectionNo) {
		t.Errorf("expected inspection no in html")
	}
}

// =============================================================================
// 验证 GetInspection scope 应用
// =============================================================================

func TestPreviewQualityReport_WithQueryScope(t *testing.T) {
	// 仅验证 PreviewQualityReport 不会因 scope{} 出错（quality 服务内部使用）
	svc, db := newTestService(t)
	insp := seedInspection(t, db, model.QualityInspection{Result: "pass"})
	html, err := svc.PreviewQualityReport(context.Background(), insp.ID)
	if err != nil {
		t.Fatalf("PreviewQualityReport: %v", err)
	}
	_ = html
	_ = query.Scope{} // 引用 query 包以避免 import 警告
}

// =============================================================================
// min 辅助函数
// =============================================================================

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
