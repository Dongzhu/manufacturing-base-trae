package field_test

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/field"
	"github.com/manufacturing-base/backend-go/internal/service/project"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

func newSvc(t *testing.T) (*field.Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	projSvc := project.NewService(db, traceSvc, cache.New("", ""))
	return field.NewService(db, projSvc, nil, nil), db
}

func newSvcWithCache(t *testing.T) (*field.Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	projSvc := project.NewService(db, traceSvc, cache.New("", ""))
	return field.NewService(db, projSvc, nil, cache.New("", "")), db
}

func mkProject(t *testing.T, db *gorm.DB) (model.ID, model.ID) {
	t.Helper()
	projID := model.NewUUID()
	corrID := model.NewUUID()
	if err := db.Create(&model.Project{
		ID:                projID,
		Code:              "P001",
		Name:              "Project1",
		FlowLineID:        "standard",
		Status:            "active",
		CurrentStage:      "procurement",
		RootCorrelationID: corrID,
	}).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return projID, corrID
}

func mkBatch(t *testing.T, db *gorm.DB, projID model.ID) model.ID {
	t.Helper()
	batchID := model.NewUUID()
	if err := db.Create(&model.GoodsBatch{
		ID:            batchID,
		LotNo:         "LOT001",
		ProjectID:     projID,
		CorrelationID: model.NewUUID(),
		Quantity:      10,
		Unit:          "个",
		Lifecycle:     "active",
		CurrentStage:  "procurement",
	}).Error; err != nil {
		t.Fatalf("create batch: %v", err)
	}
	return batchID
}

func mkMaterialAndWarehouse(t *testing.T, db *gorm.DB) (model.ID, model.ID) {
	t.Helper()
	matID := model.NewUUID()
	if err := db.Create(&model.Material{ID: matID, Code: "M001", Name: "Material1"}).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	whID := model.NewUUID()
	if err := db.Create(&model.Warehouse{ID: whID, Code: "WH001", Name: "Warehouse1", Type: "raw"}).Error; err != nil {
		t.Fatalf("create warehouse: %v", err)
	}
	return matID, whID
}

func seedDoc(t *testing.T, db *gorm.DB, moduleType, docNo, status string, corrID model.ID) *model.FieldDocument {
	t.Helper()
	doc := &model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    moduleType,
		FieldDocNo:    docNo,
		CorrelationID: corrID,
		Status:        status,
		Base:          model.Base{CreatedAt: time.Now()},
	}
	if err := db.Create(doc).Error; err != nil {
		t.Fatalf("create doc: %v", err)
	}
	return doc
}

// ========== ListDocuments ==========

func TestListDocuments_Empty(t *testing.T) {
	svc, _ := newSvc(t)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 0 || len(result.Items) != 0 {
		t.Errorf("expected empty, got total=%d items=%d", result.Total, len(result.Items))
	}
}

func TestListDocuments_WithStatus(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	seedDoc(t, db, "delivery_receipt", "DR002", "confirmed", corrID)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20, Status: "draft"})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
	if result.Items[0].FieldDocNo != "DR001" {
		t.Errorf("doc_no = %s, want DR001", result.Items[0].FieldDocNo)
	}
}

func TestListDocuments_WithSearch(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	seedDoc(t, db, "delivery_receipt", "DR-SEARCH-001", "draft", corrID)
	seedDoc(t, db, "delivery_receipt", "DR-OTHER", "draft", corrID)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20, Search: "SEARCH"})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestListDocuments_WithExactSearch(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR-EXACT", "draft", corrID)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20, Search: doc.FieldDocNo, Exact: true})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestListDocuments_WithFuzzySearchRemark(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	d := &model.FieldDocument{
		ID: model.NewUUID(), ModuleType: "delivery_receipt", FieldDocNo: "DR001",
		CorrelationID: corrID, Status: "draft", Remark: "special-remark",
		Base: model.Base{CreatedAt: time.Now()},
	}
	if err := db.Create(d).Error; err != nil {
		t.Fatalf("create doc: %v", err)
	}
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20, Search: "special-remark", SearchField: "remark"})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestListDocuments_WithCorrelationIDScope(t *testing.T) {
	svc, db := newSvc(t)
	corr1 := model.NewUUID()
	corr2 := model.NewUUID()
	seedDoc(t, db, "delivery_receipt", "DR001", "draft", corr1)
	seedDoc(t, db, "delivery_receipt", "DR002", "draft", corr2)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20, CorrelationID: string(corr1)})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestListDocuments_Pagination(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	for i := 0; i < 5; i++ {
		seedDoc(t, db, "delivery_receipt", "DR00"+string(rune('1'+i)), "draft", corrID)
	}
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 0, PageSize: 0})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Page != 1 || result.PageSize != 20 {
		t.Errorf("page=%d pageSize=%d, want 1 and 20", result.Page, result.PageSize)
	}
	if result.Total != 5 {
		t.Errorf("total = %d, want 5", result.Total)
	}
}

func TestListDocuments_WithCache(t *testing.T) {
	svc, db := newSvcWithCache(t)
	corrID := model.NewUUID()
	seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	result, err := svc.ListDocuments(context.Background(), "delivery-receipts", query.Page{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

// ========== GetDocument ==========

func TestGetDocument_Success(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	got, err := svc.GetDocument(context.Background(), "delivery-receipts", doc.ID)
	if err != nil {
		t.Fatalf("GetDocument: %v", err)
	}
	if got.FieldDocNo != "DR001" {
		t.Errorf("doc_no = %s, want DR001", got.FieldDocNo)
	}
}

func TestGetDocument_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.GetDocument(context.Background(), "delivery-receipts", model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetDocument_WrongModule(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	_, err := svc.GetDocument(context.Background(), "installations", doc.ID)
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound (wrong module)", err)
	}
}

// ========== CreateDocument ==========

func TestCreateDocument_NoBatch(t *testing.T) {
	svc, _ := newSvc(t)
	doc, err := svc.CreateDocument(context.Background(), "delivery-receipts", field.UpsertDocumentInput{
		Remark: "test remark",
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	if doc.FieldDocNo == "" {
		t.Error("expected non-empty doc_no")
	}
	if doc.Status != "draft" {
		t.Errorf("status = %s, want draft", doc.Status)
	}
	if doc.ModuleType != "delivery_receipt" {
		t.Errorf("module_type = %s, want delivery_receipt", doc.ModuleType)
	}
	if doc.CorrelationID == "" {
		t.Error("expected non-empty correlation_id")
	}
}

func TestCreateDocument_WithBatch(t *testing.T) {
	svc, db := newSvc(t)
	projID, _ := mkProject(t, db)
	batchID := mkBatch(t, db, projID)
	doc, err := svc.CreateDocument(context.Background(), "delivery-receipts", field.UpsertDocumentInput{
		BatchID: &batchID,
		UserID:  model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	if doc.BatchID == nil || *doc.BatchID != batchID {
		t.Errorf("batch_id mismatch")
	}
}

func TestCreateDocument_WithCorrelationID(t *testing.T) {
	svc, _ := newSvc(t)
	corrID := model.NewUUID()
	doc, err := svc.CreateDocument(context.Background(), "installations", field.UpsertDocumentInput{
		CorrelationID: &corrID,
		UserID:        model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	if doc.CorrelationID != corrID {
		t.Errorf("correlation_id = %s, want %s", doc.CorrelationID, corrID)
	}
}

func TestCreateDocument_WithStatus(t *testing.T) {
	svc, _ := newSvc(t)
	doc, err := svc.CreateDocument(context.Background(), "acceptances", field.UpsertDocumentInput{
		Status: "pending",
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	if doc.Status != "pending" {
		t.Errorf("status = %s, want pending", doc.Status)
	}
}

func TestCreateDocument_WithExtra(t *testing.T) {
	svc, _ := newSvc(t)
	doc, err := svc.CreateDocument(context.Background(), "assets", field.UpsertDocumentInput{
		Extra:  map[string]interface{}{"location": "site-A"},
		UserID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	if len(doc.ExtData) == 0 {
		t.Error("expected non-empty ext_data")
	}
}

// ========== UpdateDocument ==========

func TestUpdateDocument_Success(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	updated, err := svc.UpdateDocument(context.Background(), "delivery-receipts", doc.ID, field.UpsertDocumentInput{
		Remark: "updated remark",
		Status: "pending",
	})
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}
	if updated.Remark != "updated remark" {
		t.Errorf("remark = %s, want updated remark", updated.Remark)
	}
	if updated.Status != "pending" {
		t.Errorf("status = %s, want pending", updated.Status)
	}
}

func TestUpdateDocument_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.UpdateDocument(context.Background(), "delivery-receipts", model.NewUUID(), field.UpsertDocumentInput{Remark: "x"})
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateDocument_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "confirmed", corrID)
	_, err := svc.UpdateDocument(context.Background(), "delivery-receipts", doc.ID, field.UpsertDocumentInput{Remark: "x"})
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

func TestUpdateDocument_WithExtra(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	updated, err := svc.UpdateDocument(context.Background(), "delivery-receipts", doc.ID, field.UpsertDocumentInput{
		Extra: map[string]interface{}{"key": "value"},
	})
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}
	if len(updated.ExtData) == 0 {
		t.Error("expected non-empty ext_data after extra update")
	}
}

func TestUpdateDocument_NoUpdates(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	updated, err := svc.UpdateDocument(context.Background(), "delivery-receipts", doc.ID, field.UpsertDocumentInput{})
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}
	if updated.ID != doc.ID {
		t.Errorf("id mismatch")
	}
}

// ========== DeleteDocument ==========

func TestDeleteDocument_Success(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	if err := svc.DeleteDocument(context.Background(), "delivery-receipts", doc.ID); err != nil {
		t.Fatalf("DeleteDocument: %v", err)
	}
}

func TestDeleteDocument_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	err := svc.DeleteDocument(context.Background(), "delivery-receipts", model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteDocument_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "received", corrID)
	err := svc.DeleteDocument(context.Background(), "delivery-receipts", doc.ID)
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

// ========== ConfirmDocument ==========

func TestConfirmDocument_DeliveryReceipt(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	confirmed, err := svc.ConfirmDocument(context.Background(), "delivery-receipts", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "received" {
		t.Errorf("status = %s, want received", confirmed.Status)
	}
}

func TestConfirmDocument_Installation(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "installation", "INS001", "draft", corrID)
	confirmed, err := svc.ConfirmDocument(context.Background(), "installations", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "completed" {
		t.Errorf("status = %s, want completed", confirmed.Status)
	}
}

func TestConfirmDocument_Acceptance(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "acceptance", "ACC001", "draft", corrID)
	confirmed, err := svc.ConfirmDocument(context.Background(), "acceptances", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "accepted" {
		t.Errorf("status = %s, want accepted", confirmed.Status)
	}
}

func TestConfirmDocument_Asset(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "asset", "AST001", "draft", corrID)
	confirmed, err := svc.ConfirmDocument(context.Background(), "assets", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "active" {
		t.Errorf("status = %s, want active", confirmed.Status)
	}
}

func TestConfirmDocument_OtherModule(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "custom_module", "CUS001", "draft", corrID)
	confirmed, err := svc.ConfirmDocument(context.Background(), "custom_module", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "completed" {
		t.Errorf("status = %s, want completed (default)", confirmed.Status)
	}
}

func TestConfirmDocument_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.ConfirmDocument(context.Background(), "delivery-receipts", model.NewUUID(), model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestConfirmDocument_WithBatch(t *testing.T) {
	svc, db := newSvc(t)
	projID, _ := mkProject(t, db)
	batchID := mkBatch(t, db, projID)
	doc := &model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    "delivery_receipt",
		FieldDocNo:    "DR001",
		BatchID:       &batchID,
		CorrelationID: model.NewUUID(),
		Status:        "draft",
		Base:          model.Base{CreatedAt: time.Now()},
	}
	if err := db.Create(doc).Error; err != nil {
		t.Fatalf("create doc: %v", err)
	}
	confirmed, err := svc.ConfirmDocument(context.Background(), "delivery-receipts", doc.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmDocument: %v", err)
	}
	if confirmed.Status != "received" {
		t.Errorf("status = %s, want received", confirmed.Status)
	}
}

// ========== ReviseDocument ==========

func TestReviseDocument_Success(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "received", corrID)
	revised, err := svc.ReviseDocument(context.Background(), "delivery-receipts", doc.ID, "wrong signature")
	if err != nil {
		t.Fatalf("ReviseDocument: %v", err)
	}
	if revised.Status != "draft" {
		t.Errorf("status = %s, want draft", revised.Status)
	}
	if revised.Remark == "" || revised.Remark == "wrong signature" {
		t.Errorf("remark should include reason, got %q", revised.Remark)
	}
}

func TestReviseDocument_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.ReviseDocument(context.Background(), "delivery-receipts", model.NewUUID(), "reason")
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestReviseDocument_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "draft", corrID)
	_, err := svc.ReviseDocument(context.Background(), "delivery-receipts", doc.ID, "reason")
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

func TestReviseDocument_NoReason(t *testing.T) {
	svc, db := newSvc(t)
	corrID := model.NewUUID()
	doc := seedDoc(t, db, "delivery_receipt", "DR001", "received", corrID)
	revised, err := svc.ReviseDocument(context.Background(), "delivery-receipts", doc.ID, "")
	if err != nil {
		t.Fatalf("ReviseDocument: %v", err)
	}
	if revised.Status != "draft" {
		t.Errorf("status = %s, want draft", revised.Status)
	}
}

// ========== ListOutbound ==========

func TestListOutbound_Empty(t *testing.T) {
	svc, _ := newSvc(t)
	result, err := svc.ListOutbound(context.Background(), query.Page{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListOutbound: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("expected empty, got total=%d", result.Total)
	}
}

func TestListOutbound_WithScope(t *testing.T) {
	svc, db := newSvc(t)
	corr1 := model.NewUUID()
	corr2 := model.NewUUID()
	matID, whID := mkMaterialAndWarehouse(t, db)
	for _, c := range []model.ID{corr1, corr2} {
		if err := db.Create(&model.OutboundOrder{
			ID: model.NewUUID(), OutboundOrderNo: "OB" + string(c)[:4],
			CorrelationID: c, MaterialID: matID, WarehouseID: whID,
			Quantity: 1, LotNo: "LOT", Status: "draft",
		}).Error; err != nil {
			t.Fatalf("create outbound: %v", err)
		}
	}
	result, err := svc.ListOutbound(context.Background(), query.Page{Page: 1, PageSize: 20, CorrelationID: string(corr1)})
	if err != nil {
		t.Fatalf("ListOutbound: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestListOutbound_WithCache(t *testing.T) {
	svc, db := newSvcWithCache(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	if err := db.Create(&model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 1, LotNo: "LOT", Status: "draft",
	}).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	result, err := svc.ListOutbound(context.Background(), query.Page{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListOutbound: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

// ========== CreateOutbound ==========

func TestCreateOutbound_NoBatch(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob, err := svc.CreateOutbound(context.Background(), field.CreateOutboundInput{
		MaterialID:  matID,
		WarehouseID: whID,
		Quantity:    5,
		LotNo:       "LOT001",
		UserID:      model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	if ob.OutboundOrderNo == "" {
		t.Error("expected non-empty outbound_order_no")
	}
	if ob.Status != "draft" {
		t.Errorf("status = %s, want draft", ob.Status)
	}
	if ob.LotNo != "LOT001" {
		t.Errorf("lot_no = %s, want LOT001", ob.LotNo)
	}
}

func TestCreateOutbound_WithBatch(t *testing.T) {
	svc, db := newSvc(t)
	projID, _ := mkProject(t, db)
	batchID := mkBatch(t, db, projID)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob, err := svc.CreateOutbound(context.Background(), field.CreateOutboundInput{
		BatchID:     &batchID,
		MaterialID:  matID,
		WarehouseID: whID,
		Quantity:    5,
		UserID:      model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	if ob.BatchID == nil || *ob.BatchID != batchID {
		t.Errorf("batch_id mismatch")
	}
	// lot_no should be derived from batch
	if ob.LotNo != "LOT001" {
		t.Errorf("lot_no = %s, want LOT001 (from batch)", ob.LotNo)
	}
}

func TestCreateOutbound_InvalidQuantity(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	_, err := svc.CreateOutbound(context.Background(), field.CreateOutboundInput{
		MaterialID:  matID,
		WarehouseID: whID,
		Quantity:    0,
		UserID:      model.NewUUID(),
	})
	if err != field.ErrInvalidInput {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}

func TestCreateOutbound_DefaultLot(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob, err := svc.CreateOutbound(context.Background(), field.CreateOutboundInput{
		MaterialID:  matID,
		WarehouseID: whID,
		Quantity:    5,
		UserID:      model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	if ob.LotNo != "LOT-DEFAULT" {
		t.Errorf("lot_no = %s, want LOT-DEFAULT", ob.LotNo)
	}
}

func TestCreateOutbound_WithCorrelationID(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	corrID := model.NewUUID()
	ob, err := svc.CreateOutbound(context.Background(), field.CreateOutboundInput{
		CorrelationID: &corrID,
		MaterialID:    matID,
		WarehouseID:   whID,
		Quantity:      5,
		UserID:        model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("CreateOutbound: %v", err)
	}
	if ob.CorrelationID != corrID {
		t.Errorf("correlation_id = %s, want %s", ob.CorrelationID, corrID)
	}
}

// ========== GetOutbound ==========

func TestGetOutbound_Success(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	got, err := svc.GetOutbound(context.Background(), ob.ID)
	if err != nil {
		t.Fatalf("GetOutbound: %v", err)
	}
	if got.OutboundOrderNo != "OB001" {
		t.Errorf("doc_no = %s, want OB001", got.OutboundOrderNo)
	}
	if got.Material == nil {
		t.Error("expected material preload")
	}
}

func TestGetOutbound_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.GetOutbound(context.Background(), model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// ========== UpdateOutbound ==========

func TestUpdateOutbound_Success(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	updated, err := svc.UpdateOutbound(context.Background(), ob.ID, field.UpdateOutboundInput{
		Quantity: 10, LotNo: "LOT002", Remark: "updated",
	})
	if err != nil {
		t.Fatalf("UpdateOutbound: %v", err)
	}
	if updated.Quantity != 10 {
		t.Errorf("quantity = %v, want 10", updated.Quantity)
	}
	if updated.LotNo != "LOT002" {
		t.Errorf("lot_no = %s, want LOT002", updated.LotNo)
	}
}

func TestUpdateOutbound_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.UpdateOutbound(context.Background(), model.NewUUID(), field.UpdateOutboundInput{Quantity: 10})
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateOutbound_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	_, err := svc.UpdateOutbound(context.Background(), ob.ID, field.UpdateOutboundInput{Quantity: 10})
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

func TestUpdateOutbound_NoUpdates(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	updated, err := svc.UpdateOutbound(context.Background(), ob.ID, field.UpdateOutboundInput{})
	if err != nil {
		t.Fatalf("UpdateOutbound: %v", err)
	}
	if updated.Quantity != 5 {
		t.Errorf("quantity = %v, want 5 (unchanged)", updated.Quantity)
	}
}

// ========== DeleteOutbound ==========

func TestDeleteOutbound_Success(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	if err := svc.DeleteOutbound(context.Background(), ob.ID); err != nil {
		t.Fatalf("DeleteOutbound: %v", err)
	}
}

func TestDeleteOutbound_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	err := svc.DeleteOutbound(context.Background(), model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteOutbound_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	err := svc.DeleteOutbound(context.Background(), ob.ID)
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

// ========== ConfirmOutbound ==========

func TestConfirmOutbound_Success(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	confirmed, err := svc.ConfirmOutbound(context.Background(), ob.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmOutbound: %v", err)
	}
	if confirmed.Status != "confirmed" {
		t.Errorf("status = %s, want confirmed", confirmed.Status)
	}
}

func TestConfirmOutbound_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.ConfirmOutbound(context.Background(), model.NewUUID(), model.NewUUID())
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestConfirmOutbound_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	_, err := svc.ConfirmOutbound(context.Background(), ob.ID, model.NewUUID())
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}

func TestConfirmOutbound_WithBatch(t *testing.T) {
	svc, db := newSvc(t)
	projID, _ := mkProject(t, db)
	batchID := mkBatch(t, db, projID)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		BatchID: &batchID, CorrelationID: model.NewUUID(),
		MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	confirmed, err := svc.ConfirmOutbound(context.Background(), ob.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ConfirmOutbound: %v", err)
	}
	if confirmed.Status != "confirmed" {
		t.Errorf("status = %s, want confirmed", confirmed.Status)
	}
}

// ========== ReviseOutbound ==========

func TestReviseOutbound_Success(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "confirmed",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	revised, err := svc.ReviseOutbound(context.Background(), ob.ID, "damage found")
	if err != nil {
		t.Fatalf("ReviseOutbound: %v", err)
	}
	if revised.Status != "draft" {
		t.Errorf("status = %s, want draft", revised.Status)
	}
}

func TestReviseOutbound_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	_, err := svc.ReviseOutbound(context.Background(), model.NewUUID(), "reason")
	if err != field.ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestReviseOutbound_InvalidState(t *testing.T) {
	svc, db := newSvc(t)
	matID, whID := mkMaterialAndWarehouse(t, db)
	ob := &model.OutboundOrder{
		ID: model.NewUUID(), OutboundOrderNo: "OB001",
		CorrelationID: model.NewUUID(), MaterialID: matID, WarehouseID: whID,
		Quantity: 5, LotNo: "LOT001", Status: "draft",
	}
	if err := db.Create(ob).Error; err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	_, err := svc.ReviseOutbound(context.Background(), ob.ID, "reason")
	if err != field.ErrInvalidState {
		t.Errorf("err = %v, want ErrInvalidState", err)
	}
}
