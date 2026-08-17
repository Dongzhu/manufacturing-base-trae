package contract

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// pg builds a query.Page inline.
func pg(page, size int) query.Page {
	return query.Page{Page: page, PageSize: size}
}

// newTestService builds a contract Service with a fresh sqlite DB and a trace
// service backed by a SEPARATE in-memory DB (contract calls trace.Record via
// s.db inside goroutines/after writes; a separate trace DB avoids lock churn).
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, cache.New("", "")), db
}

// newTestServiceNoCache builds a service with no cache (forces summaryDB path).
func newTestServiceNoCache(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil), db
}

// seedContract inserts a contract directly and returns it.
func seedContract(t *testing.T, db *gorm.DB, status, contractType string, overrides ...func(*model.Contract)) model.Contract {
	t.Helper()
	c := model.Contract{
		ID:            model.NewUUID(),
		ContractNo:    "CT-SEED-" + model.NewUUID().String()[:8],
		Title:         "Seeded Contract",
		ContractType:  contractType,
		Stage:         "procurement",
		CorrelationID: model.NewUUID(),
		Currency:      "CNY",
		Status:        status,
		SignMethod:    SignMethodElectronicReliable,
		ArchiveStatus: "active",
		Version:       1,
	}
	for _, o := range overrides {
		o(&c)
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("seed contract: %v", err)
	}
	return c
}

// =============================================================================
// Create / Get / List
// =============================================================================

func TestCreate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	uid := model.NewUUID()

	c, err := svc.Create(ctx, CreateInput{
		Title:         "采购合同一",
		ContractType:  "purchase",
		Stage:         "procurement",
		TotalAmount:   10000.0,
		CorrelationID: model.NewUUID(),
		UserID:        uid,
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if c.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if c.ContractNo == "" {
		t.Error("ContractNo should be generated")
	}
	if c.Status != "draft" {
		t.Errorf("Status = %q, want draft", c.Status)
	}
	if c.Currency != "CNY" {
		t.Errorf("Currency = %q, want CNY", c.Currency)
	}
	if c.CreatedBy == nil || *c.CreatedBy != uid {
		t.Errorf("CreatedBy mismatch")
	}

	var found model.Contract
	if err := db.First(&found, "id = ?", c.ID).Error; err != nil {
		t.Fatalf("query contract: %v", err)
	}
	if found.Title != "采购合同一" {
		t.Errorf("Title = %q", found.Title)
	}
}

func TestCreate_DefaultCurrency(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	c, err := svc.Create(ctx, CreateInput{
		Title:         "No Currency",
		ContractType:  "sales",
		CorrelationID: model.NewUUID(),
		UserID:        model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if c.Currency != "CNY" {
		t.Errorf("Currency = %q, want CNY", c.Currency)
	}
}

func TestCreate_WithReferences(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	projID := model.NewUUID()
	matID := model.NewUUID()
	corr := model.NewUUID()

	c, err := svc.Create(ctx, CreateInput{
		Title:         "Ref Contract",
		ContractType:  "purchase",
		ReferenceType: "purchase_order",
		ReferenceID:   &matID,
		MaterialID:    &matID,
		ProjectID:     &projID,
		CorrelationID: corr,
		UserID:        model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if c.ReferenceType != "purchase_order" {
		t.Errorf("ReferenceType = %q", c.ReferenceType)
	}
	if c.ProjectID == nil || *c.ProjectID != projID {
		t.Errorf("ProjectID mismatch")
	}
	if c.CorrelationID != corr {
		t.Errorf("CorrelationID mismatch")
	}
}

func TestGet_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	got, err := svc.Get(ctx, c.ID)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if got.ID != c.ID {
		t.Errorf("ID = %q, want %q", got.ID, c.ID)
	}
	if got.Title != c.Title {
		t.Errorf("Title = %q, want %q", got.Title, c.Title)
	}
}

func TestGet_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.Get(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestList_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase")
	seedContract(t, db, "signed", "sales")

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestList_FilterByStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase")
	seedContract(t, db, "signed", "sales")

	result, err := svc.List(ctx, ListQuery{Page: query.Page{Page: 1, PageSize: 20, Status: "signed"}})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].Status != "signed" {
		t.Errorf("Status = %q", result.Items[0].Status)
	}
}

func TestList_FilterByType(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase")
	seedContract(t, db, "draft", "sales")

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20), ContractType: "sales"})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].ContractType != "sales" {
		t.Errorf("ContractType = %q", result.Items[0].ContractType)
	}
}

func TestList_FilterByStage(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.Stage = "procurement" })
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.Stage = "shipping" })

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20), Stage: "shipping"})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_Pagination(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		seedContract(t, db, "draft", "purchase")
	}

	result, err := svc.List(ctx, ListQuery{Page: query.Page{Page: 2, PageSize: 2}})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
	if result.Page != 2 {
		t.Errorf("Page = %d, want 2", result.Page)
	}
}

func TestList_Search_Fuzzy(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.Title = "AlphaSpecial" })
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.Title = "BetaRegular" })

	result, err := svc.List(ctx, ListQuery{Page: query.Page{Page: 1, PageSize: 20, Search: "Alpha"}})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_Search_Exact(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.ContractNo = "EXACT001" })

	result, err := svc.List(ctx, ListQuery{
		Page: query.Page{Page: 1, PageSize: 20, Search: "EXACT001", Exact: true},
	})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_Search_Field(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) {
		c.Title = "FieldTitleUnique"
		c.ContractNo = "FT-001"
	})

	result, err := svc.List(ctx, ListQuery{
		Page: query.Page{Page: 1, PageSize: 20, Search: "FieldTitle", SearchField: "title"},
	})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_ViewFilter_Finance(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase") // included (purchase in finance view)
	seedContract(t, db, "draft", "service")  // excluded (service not in finance view)

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20), View: "finance"})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_ViewFilter_Goods(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	matID := model.NewUUID()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.MaterialID = &matID })
	seedContract(t, db, "draft", "purchase")

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20), View: "goods"})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_ViewFilter_Project(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	projID := model.NewUUID()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.ProjectID = &projID })
	seedContract(t, db, "draft", "purchase")

	result, err := svc.List(ctx, ListQuery{Page: pg(1, 20), View: "project"})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestList_ScopeByCorrelation(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	corr := model.NewUUID()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.CorrelationID = corr })
	seedContract(t, db, "draft", "purchase")

	result, err := svc.List(ctx, ListQuery{Page: query.Page{Page: 1, PageSize: 20, CorrelationID: corr.String()}})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

// =============================================================================
// Update / Delete
// =============================================================================

func TestUpdate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	title := "Updated Title"
	amount := 5000.0
	remark := "new remark"
	updated, err := svc.Update(ctx, c.ID, UpdateInput{
		Title:       &title,
		TotalAmount: &amount,
		Remark:      &remark,
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if updated.Title != "Updated Title" {
		t.Errorf("Title = %q", updated.Title)
	}
	if updated.TotalAmount != 5000.0 {
		t.Errorf("TotalAmount = %v", updated.TotalAmount)
	}
	if updated.Remark != "new remark" {
		t.Errorf("Remark = %q", updated.Remark)
	}
}

func TestUpdate_PendingStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase")

	title := "Pending Update"
	_, err := svc.Update(ctx, c.ID, UpdateInput{Title: &title})
	if err != nil {
		t.Fatalf("Update on pending should succeed: %v", err)
	}
}

func TestUpdate_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase")

	title := "try"
	_, err := svc.Update(ctx, c.ID, UpdateInput{Title: &title})
	if err == nil {
		t.Error("expected error for signed status")
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	title := "x"
	_, err := svc.Update(ctx, model.NewUUID(), UpdateInput{Title: &title})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdate_EmptyInput(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	updated, err := svc.Update(ctx, c.ID, UpdateInput{})
	if err != nil {
		t.Fatalf("Update empty error: %v", err)
	}
	if updated.Title != c.Title {
		t.Errorf("Title changed unexpectedly")
	}
}

func TestDelete_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	if err := svc.Delete(ctx, c.ID); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	var count int64
	db.Model(&model.Contract{}).Count(&count)
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestDelete_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase")

	err := svc.Delete(ctx, c.ID)
	if err == nil {
		t.Error("expected error for signed status")
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	err := svc.Delete(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Transition (state machine)
// =============================================================================

func TestTransition_Submit(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	updated, err := svc.Transition(ctx, c.ID, "submit", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "pending" {
		t.Errorf("Status = %q, want pending", updated.Status)
	}
}

func TestTransition_Sign(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase")

	updated, err := svc.Transition(ctx, c.ID, "sign", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "signed" {
		t.Errorf("Status = %q, want signed", updated.Status)
	}
	if updated.SignDate == nil {
		t.Error("SignDate should be set on signed")
	}
}

func TestTransition_Execute(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase")

	updated, err := svc.Transition(ctx, c.ID, "execute", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "executing" {
		t.Errorf("Status = %q, want executing", updated.Status)
	}
}

func TestTransition_Complete(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "executing", "purchase")

	updated, err := svc.Transition(ctx, c.ID, "complete", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "completed" {
		t.Errorf("Status = %q, want completed", updated.Status)
	}
}

func TestTransition_Terminate(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	updated, err := svc.Transition(ctx, c.ID, "terminate", model.NewUUID())
	if err != nil {
		t.Fatalf("Transition error: %v", err)
	}
	if updated.Status != "terminated" {
		t.Errorf("Status = %q, want terminated", updated.Status)
	}
}

func TestTransition_InvalidAction(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.Transition(ctx, c.ID, "bogus", model.NewUUID())
	if err == nil {
		t.Error("expected error for unknown action")
	}
}

func TestTransition_InvalidTransition(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.Transition(ctx, c.ID, "execute", model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid transition draft->executing")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("error = %v, want ErrInvalidTransition", err)
	}
}

func TestTransition_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.Transition(ctx, model.NewUUID(), "submit", model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Summary
// =============================================================================

func TestSummary_NoCache(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.TotalAmount = 1000 })
	seedContract(t, db, "signed", "sales", func(c *model.Contract) { c.TotalAmount = 2000 })

	summary, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary error: %v", err)
	}
	if summary.Total != 2 {
		t.Errorf("Total = %d, want 2", summary.Total)
	}
	if summary.ByStatus["draft"] != 1 {
		t.Errorf("ByStatus[draft] = %d, want 1", summary.ByStatus["draft"])
	}
	if summary.ByType["purchase"] != 1 {
		t.Errorf("ByType[purchase] = %d, want 1", summary.ByType["purchase"])
	}
	if _, ok := summary.Dimensions["finance"]; !ok {
		t.Error("finance dimension missing")
	}
	if _, ok := summary.Dimensions["stage"]; !ok {
		t.Error("stage dimension missing")
	}
}

func TestSummary_WithCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase")

	summary1, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary error: %v", err)
	}
	if summary1.Total != 1 {
		t.Errorf("Total = %d, want 1", summary1.Total)
	}
	// second call should hit cache
	summary2, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary cache error: %v", err)
	}
	if summary2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", summary2.Total)
	}
}

func TestSummary_Dimensions_Project(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	projID := model.NewUUID()
	// seed a project so name resolution works
	proj := model.Project{ID: projID, Code: "P-DIM", Name: "DimProject", RootCorrelationID: model.NewUUID()}
	if err := db.Create(&proj).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.ProjectID = &projID })

	summary, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary error: %v", err)
	}
	items := summary.Dimensions["project"]
	if len(items) != 1 {
		t.Fatalf("project dimension items = %d, want 1", len(items))
	}
	if items[0].Label != "DimProject" {
		t.Errorf("Label = %q, want DimProject", items[0].Label)
	}
}

func TestSummary_Dimensions_Goods(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	matID := model.NewUUID()
	mat := model.Material{ID: matID, Code: "MAT-G", Name: "GoodsMat", Unit: "pcs"}
	if err := db.Create(&mat).Error; err != nil {
		t.Fatalf("create material: %v", err)
	}
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.MaterialID = &matID })

	summary, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary error: %v", err)
	}
	items := summary.Dimensions["goods"]
	if len(items) != 1 {
		t.Fatalf("goods dimension items = %d, want 1", len(items))
	}
	if items[0].Label != "GoodsMat" {
		t.Errorf("Label = %q, want GoodsMat", items[0].Label)
	}
}

func TestSummary_Dimensions_Finance(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedContract(t, db, "draft", "purchase", func(c *model.Contract) { c.TotalAmount = 500 })
	seedContract(t, db, "draft", "sales", func(c *model.Contract) { c.TotalAmount = 800 })

	summary, err := svc.Summary(ctx, ListQuery{Page: pg(1, 20)})
	if err != nil {
		t.Fatalf("Summary error: %v", err)
	}
	items := summary.Dimensions["finance"]
	if len(items) != 2 {
		t.Fatalf("finance dimension items = %d, want 2", len(items))
	}
}

// =============================================================================
// EnsureFrom* helpers
// =============================================================================

func TestEnsureFromPurchaseOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supID := model.NewUUID()
	sup := model.Supplier{ID: supID, Code: "SUP-ENS", Name: "EnsureSup"}
	db.Create(&sup)
	matID := model.NewUUID()
	mat := model.Material{ID: matID, Code: "MAT-ENS", Name: "EnsureMat", Unit: "pcs"}
	db.Create(&mat)

	order := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-ENS-1",
		SupplierID:      supID,
		CorrelationID:   model.NewUUID(),
		Status:          "approved",
		TotalAmount:     3000,
		Currency:        "CNY",
		Items: []model.PurchaseOrderItem{
			{ID: model.NewUUID(), OrderID: model.NewUUID(), MaterialID: matID, Quantity: 10, UnitPrice: 300, Amount: 3000},
		},
	}
	order.Items[0].OrderID = order.ID
	if err := db.Create(&order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}
	for i := range order.Items {
		order.Items[i].OrderID = order.ID
	}
	db.Create(&order.Items[0])

	err := svc.EnsureFromPurchaseOrder(ctx, &order, model.NewUUID())
	if err != nil {
		t.Fatalf("EnsureFromPurchaseOrder error: %v", err)
	}
	var contracts []model.Contract
	db.Where("reference_type = ? AND reference_id = ?", "purchase_order", order.ID).Find(&contracts)
	if len(contracts) != 1 {
		t.Errorf("contracts = %d, want 1", len(contracts))
	}
	if contracts[0].ContractType != "purchase" {
		t.Errorf("ContractType = %q", contracts[0].ContractType)
	}
}

func TestEnsureFromPurchaseOrder_Nil(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	err := svc.EnsureFromPurchaseOrder(ctx, nil, model.NewUUID())
	if err != nil {
		t.Errorf("nil order should return nil, got %v", err)
	}
}

func TestEnsureFromPurchaseOrder_AlreadyExists(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	supID := model.NewUUID()
	sup := model.Supplier{ID: supID, Code: "SUP-ENS2", Name: "EnsureSup2"}
	db.Create(&sup)

	order := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-ENS-2",
		SupplierID:      supID,
		CorrelationID:   model.NewUUID(),
		Status:          "approved",
	}
	db.Create(&order)

	// first call creates
	if err := svc.EnsureFromPurchaseOrder(ctx, &order, model.NewUUID()); err != nil {
		t.Fatalf("first call: %v", err)
	}
	// second call should be no-op
	if err := svc.EnsureFromPurchaseOrder(ctx, &order, model.NewUUID()); err != nil {
		t.Fatalf("second call: %v", err)
	}
	var count int64
	db.Model(&model.Contract{}).Where("reference_id = ?", order.ID).Count(&count)
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestEnsureFromSalesOrder_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	custID := model.NewUUID()
	cust := model.Customer{ID: custID, Code: "CUST-ENS", Name: "EnsureCust"}
	db.Create(&cust)

	order := model.SalesOrder{
		ID:            model.NewUUID(),
		SalesOrderNo:  "SO-ENS-1",
		CustomerID:    custID,
		CorrelationID: model.NewUUID(),
		Status:        "confirmed",
		TotalAmount:   5000,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatalf("create sales order: %v", err)
	}
	err := svc.EnsureFromSalesOrder(ctx, &order, model.NewUUID())
	if err != nil {
		t.Fatalf("EnsureFromSalesOrder error: %v", err)
	}
	var c model.Contract
	db.Where("reference_type = ? AND reference_id = ?", "sales_order", order.ID).First(&c)
	if c.ContractType != "sales" {
		t.Errorf("ContractType = %q, want sales", c.ContractType)
	}
}

func TestEnsureFromSalesOrder_Nil(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if err := svc.EnsureFromSalesOrder(ctx, nil, model.NewUUID()); err != nil {
		t.Errorf("nil should return nil, got %v", err)
	}
}

func TestEnsureFromFieldDocument_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	doc := model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    "installation",
		FieldDocNo:    "FD-INS-1",
		CorrelationID: model.NewUUID(),
		Status:        "confirmed",
	}
	if err := db.Create(&doc).Error; err != nil {
		t.Fatalf("create field doc: %v", err)
	}
	err := svc.EnsureFromFieldDocument(ctx, &doc, model.NewUUID())
	if err != nil {
		t.Fatalf("EnsureFromFieldDocument error: %v", err)
	}
	var c model.Contract
	db.Where("reference_type = ? AND reference_id = ?", "field_document", doc.ID).First(&c)
	if c.ContractType != "installation" {
		t.Errorf("ContractType = %q, want installation", c.ContractType)
	}
}

func TestEnsureFromFieldDocument_Acceptance(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	doc := model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    "acceptance",
		FieldDocNo:    "FD-ACC-1",
		CorrelationID: model.NewUUID(),
		Status:        "confirmed",
	}
	db.Create(&doc)
	if err := svc.EnsureFromFieldDocument(ctx, &doc, model.NewUUID()); err != nil {
		t.Fatalf("error: %v", err)
	}
	var c model.Contract
	db.Where("reference_id = ?", doc.ID).First(&c)
	if c.ContractType != "acceptance" {
		t.Errorf("ContractType = %q, want acceptance", c.ContractType)
	}
}

func TestEnsureFromFieldDocument_DeliveryReceipt(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	doc := model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    "delivery_receipt",
		FieldDocNo:    "FD-DR-1",
		CorrelationID: model.NewUUID(),
		Status:        "confirmed",
	}
	db.Create(&doc)
	if err := svc.EnsureFromFieldDocument(ctx, &doc, model.NewUUID()); err != nil {
		t.Fatalf("error: %v", err)
	}
	var c model.Contract
	db.Where("reference_id = ?", doc.ID).First(&c)
	if c.Stage != "delivery-receipt" {
		t.Errorf("Stage = %q, want delivery-receipt", c.Stage)
	}
}

func TestEnsureFromFieldDocument_WithBatch(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	matID := model.NewUUID()
	mat := model.Material{ID: matID, Code: "MAT-FD", Name: "FdMat", Unit: "pcs"}
	db.Create(&mat)
	projID := model.NewUUID()
	batch := model.GoodsBatch{
		ID:            model.NewUUID(),
		LotNo:         "LOT-FD",
		ProjectID:     projID,
		MaterialID:    &matID,
		CorrelationID: model.NewUUID(),
	}
	db.Create(&batch)
	doc := model.FieldDocument{
		ID:            model.NewUUID(),
		ModuleType:    "installation",
		FieldDocNo:    "FD-BATCH-1",
		BatchID:       &batch.ID,
		CorrelationID: model.NewUUID(),
		Status:        "confirmed",
	}
	db.Create(&doc)
	if err := svc.EnsureFromFieldDocument(ctx, &doc, model.NewUUID()); err != nil {
		t.Fatalf("error: %v", err)
	}
	var c model.Contract
	db.Where("reference_id = ?", doc.ID).First(&c)
	if c.MaterialID == nil || *c.MaterialID != matID {
		t.Errorf("MaterialID should be resolved from batch")
	}
}

func TestEnsureFromFieldDocument_Nil(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if err := svc.EnsureFromFieldDocument(ctx, nil, model.NewUUID()); err != nil {
		t.Errorf("nil should return nil, got %v", err)
	}
}

func TestEnsureFromInvoice_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	custID := model.NewUUID()
	cust := model.Customer{ID: custID, Code: "CUST-INV", Name: "InvCust"}
	db.Create(&cust)
	corr := model.NewUUID()
	inv := model.Invoice{
		ID:              model.NewUUID(),
		InvoiceNo:       "INV-ENS-1",
		CustomerID:      &custID,
		CorrelationID:   &corr,
		InvoiceDirection: "sales",
		TotalAmount:     7000,
	}
	if err := db.Create(&inv).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	err := svc.EnsureFromInvoice(ctx, &inv, model.NewUUID())
	if err != nil {
		t.Fatalf("EnsureFromInvoice error: %v", err)
	}
	var c model.Contract
	db.Where("reference_type = ? AND reference_id = ?", "invoice", inv.ID).First(&c)
	if c.ContractType != "finance" {
		t.Errorf("ContractType = %q, want finance", c.ContractType)
	}
	if c.Stage != "sales" {
		t.Errorf("Stage = %q, want sales", c.Stage)
	}
}

func TestEnsureFromInvoice_PurchaseDirection(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	custID := model.NewUUID()
	cust := model.Customer{ID: custID, Code: "CUST-INV2", Name: "InvCust2"}
	db.Create(&cust)
	inv := model.Invoice{
		ID:              model.NewUUID(),
		InvoiceNo:       "INV-ENS-2",
		CustomerID:      &custID,
		InvoiceDirection: "purchase",
		TotalAmount:     9000,
	}
	db.Create(&inv)
	if err := svc.EnsureFromInvoice(ctx, &inv, model.NewUUID()); err != nil {
		t.Fatalf("error: %v", err)
	}
	var c model.Contract
	db.Where("reference_id = ?", inv.ID).First(&c)
	if c.Stage != "procurement" {
		t.Errorf("Stage = %q, want procurement", c.Stage)
	}
}

func TestEnsureFromInvoice_Nil(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	if err := svc.EnsureFromInvoice(ctx, nil, model.NewUUID()); err != nil {
		t.Errorf("nil should return nil, got %v", err)
	}
}

// =============================================================================
// Parties CRUD
// =============================================================================

func TestAddParty_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	party, err := svc.AddParty(ctx, c.ID, PartyInput{
		PartyRole: "buyer",
		PartyName: "买方公司",
		TaxNo:     "91110000XXXXXXXX",
		SignOrder: 1,
	})
	if err != nil {
		t.Fatalf("AddParty error: %v", err)
	}
	if party.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if party.SignStatus != PartySignPending {
		t.Errorf("SignStatus = %q, want %q", party.SignStatus, PartySignPending)
	}
	if party.PartyType != "organization" {
		t.Errorf("PartyType = %q, want organization", party.PartyType)
	}
}

func TestAddParty_MissingName(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer"})
	if err == nil {
		t.Error("expected error for missing name")
	}
}

func TestAddParty_MissingRole(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.AddParty(ctx, c.ID, PartyInput{PartyName: "x"})
	if err == nil {
		t.Error("expected error for missing role")
	}
}

func TestAddParty_DefaultSignOrder(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	party, err := svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "seller", PartyName: "卖方"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if party.SignOrder != 1 {
		t.Errorf("SignOrder = %d, want 1", party.SignOrder)
	}
}

func TestListParties(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "A", SignOrder: 2})
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "seller", PartyName: "B", SignOrder: 1})

	parties, err := svc.ListParties(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListParties error: %v", err)
	}
	if len(parties) != 2 {
		t.Fatalf("count = %d, want 2", len(parties))
	}
	// ordered by sign_order ASC
	if parties[0].PartyName != "B" {
		t.Errorf("first party = %q, want B", parties[0].PartyName)
	}
}

func TestUpdateParty_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	party, _ := svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "Old"})

	updated, err := svc.UpdateParty(ctx, c.ID, party.ID, PartyInput{
		PartyRole: "seller",
		PartyName: "New",
		TaxNo:     "T123",
		SignOrder: 2,
	})
	if err != nil {
		t.Fatalf("UpdateParty error: %v", err)
	}
	if updated.PartyName != "New" {
		t.Errorf("PartyName = %q", updated.PartyName)
	}
}

func TestUpdateParty_NotFound(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.UpdateParty(ctx, c.ID, model.NewUUID(), PartyInput{PartyRole: "buyer", PartyName: "x"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteParty_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	party, _ := svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "del"})

	if err := svc.DeleteParty(ctx, c.ID, party.ID); err != nil {
		t.Fatalf("DeleteParty error: %v", err)
	}
	var count int64
	db.Model(&model.ContractParty{}).Count(&count)
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestDeleteParty_NotFound(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	err := svc.DeleteParty(ctx, c.ID, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Items CRUD
// =============================================================================

func TestAddItem_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	item, err := svc.AddItem(ctx, c.ID, ItemInput{
		ItemName:  "钢材",
		SpecModel: "Q235",
		Unit:      "吨",
		Quantity:  10,
		UnitPrice: 5000,
		TaxRate:   0.13,
	})
	if err != nil {
		t.Fatalf("AddItem error: %v", err)
	}
	if item.LineNo != 1 {
		t.Errorf("LineNo = %d, want 1", item.LineNo)
	}
	if item.Amount != 50000 {
		t.Errorf("Amount = %v, want 50000", item.Amount)
	}
	if item.TaxAmount != 6500 {
		t.Errorf("TaxAmount = %v, want 6500", item.TaxAmount)
	}
	if item.TotalAmount != 56500 {
		t.Errorf("TotalAmount = %v, want 56500", item.TotalAmount)
	}

	// contract total should be recalculated
	var contract model.Contract
	db.First(&contract, "id = ?", c.ID)
	if contract.TotalAmount != 56500 {
		t.Errorf("contract TotalAmount = %v, want 56500", contract.TotalAmount)
	}
}

func TestAddItem_LineNoIncrement(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	svc.AddItem(ctx, c.ID, ItemInput{ItemName: "A", Quantity: 1, UnitPrice: 10})
	item2, err := svc.AddItem(ctx, c.ID, ItemInput{ItemName: "B", Quantity: 2, UnitPrice: 20})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if item2.LineNo != 2 {
		t.Errorf("LineNo = %d, want 2", item2.LineNo)
	}
}

func TestAddItem_MissingName(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.AddItem(ctx, c.ID, ItemInput{Quantity: 1, UnitPrice: 10})
	if err == nil {
		t.Error("expected error for missing name")
	}
}

func TestAddItem_DefaultType(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	item, _ := svc.AddItem(ctx, c.ID, ItemInput{ItemName: "x"})
	if item.ItemType != "goods" {
		t.Errorf("ItemType = %q, want goods", item.ItemType)
	}
}

func TestListItems(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	svc.AddItem(ctx, c.ID, ItemInput{ItemName: "A", Quantity: 1, UnitPrice: 10})
	svc.AddItem(ctx, c.ID, ItemInput{ItemName: "B", Quantity: 2, UnitPrice: 20})

	items, err := svc.ListItems(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListItems error: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("count = %d, want 2", len(items))
	}
	if items[0].LineNo != 1 {
		t.Errorf("first LineNo = %d, want 1", items[0].LineNo)
	}
}

func TestUpdateItem_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	item, _ := svc.AddItem(ctx, c.ID, ItemInput{ItemName: "A", Quantity: 1, UnitPrice: 10})

	updated, err := svc.UpdateItem(ctx, c.ID, item.ID, ItemInput{
		ItemName:  "A2",
		Quantity:  5,
		UnitPrice: 100,
		TaxRate:   0.1,
	})
	if err != nil {
		t.Fatalf("UpdateItem error: %v", err)
	}
	if updated.ItemName != "A2" {
		t.Errorf("ItemName = %q", updated.ItemName)
	}
	if updated.Amount != 500 {
		t.Errorf("Amount = %v, want 500", updated.Amount)
	}
}

func TestUpdateItem_NotFound(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.UpdateItem(ctx, c.ID, model.NewUUID(), ItemInput{ItemName: "x"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteItem_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	item, _ := svc.AddItem(ctx, c.ID, ItemInput{ItemName: "A", Quantity: 1, UnitPrice: 10})

	if err := svc.DeleteItem(ctx, c.ID, item.ID); err != nil {
		t.Fatalf("DeleteItem error: %v", err)
	}
	var count int64
	db.Model(&model.ContractItem{}).Count(&count)
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
	// contract total should be recalculated to 0
	var contract model.Contract
	db.First(&contract, "id = ?", c.ID)
	if contract.TotalAmount != 0 {
		t.Errorf("contract TotalAmount = %v, want 0", contract.TotalAmount)
	}
}

func TestDeleteItem_NotFound(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	err := svc.DeleteItem(ctx, c.ID, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Body / Detail / Signatures
// =============================================================================

func TestUpdateBody_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	updated, err := svc.UpdateBody(ctx, c.ID, "<html>body</html>", "合同标的")
	if err != nil {
		t.Fatalf("UpdateBody error: %v", err)
	}
	if updated.BodyHTML != "<html>body</html>" {
		t.Errorf("BodyHTML = %q", updated.BodyHTML)
	}
	if updated.Subject != "合同标的" {
		t.Errorf("Subject = %q", updated.Subject)
	}
	if len(updated.Parties) != 0 {
		// preloaded
	}
}

func TestGetDetail_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "P1"})
	svc.AddItem(ctx, c.ID, ItemInput{ItemName: "I1", Quantity: 1, UnitPrice: 10})

	detail, err := svc.GetDetail(ctx, c.ID)
	if err != nil {
		t.Fatalf("GetDetail error: %v", err)
	}
	if len(detail.Parties) != 1 {
		t.Errorf("Parties = %d, want 1", len(detail.Parties))
	}
	if len(detail.Items) != 1 {
		t.Errorf("Items = %d, want 1", len(detail.Items))
	}
}

func TestGetDetail_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.GetDetail(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListSignatures_Empty(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	sigs, err := svc.ListSignatures(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListSignatures error: %v", err)
	}
	if len(sigs) != 0 {
		t.Errorf("count = %d, want 0", len(sigs))
	}
}

// =============================================================================
// Template vars / publish / deprecate / render
// =============================================================================

func seedTemplate(t *testing.T, db *gorm.DB, status, contractType string) model.ContractTemplate {
	t.Helper()
	tpl := model.ContractTemplate{
		ID:              model.NewUUID(),
		TemplateCode:    "TPL-" + model.NewUUID().String()[:8],
		TemplateName:    "Test Template",
		ContractType:    contractType,
		TemplateContent: "<html>{{custom.name}}</html>",
		BodyHTML:        "<div>{{custom.name}} {{system.date.today}}</div>",
		Status:          status,
		Version:         1,
		IsActive:        true,
	}
	if err := db.Create(&tpl).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}
	return tpl
}

func TestListTemplateVars(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{
		VarKey: "custom.name", VarLabel: "名称", VarType: "string", VarGroup: "object", SortOrder: 2,
	})
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{
		VarKey: "custom.qty", VarLabel: "数量", VarType: "number", VarGroup: "object", SortOrder: 1,
	})

	vars, err := svc.ListTemplateVars(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("ListTemplateVars error: %v", err)
	}
	if len(vars) != 2 {
		t.Fatalf("count = %d, want 2", len(vars))
	}
	if vars[0].VarKey != "custom.qty" {
		t.Errorf("first var = %q, want custom.qty (sort_order ASC)", vars[0].VarKey)
	}
}

func TestAddTemplateVar_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	v, err := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{
		VarKey: "custom.price", VarLabel: "价格", VarType: "number", VarGroup: "price",
	})
	if err != nil {
		t.Fatalf("AddTemplateVar error: %v", err)
	}
	if v.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if v.VarType != "number" {
		t.Errorf("VarType = %q", v.VarType)
	}
}

func TestAddTemplateVar_MissingKey(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	_, err := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarLabel: "x"})
	if err == nil {
		t.Error("expected error for missing key")
	}
}

func TestAddTemplateVar_MissingLabel(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	_, err := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.x"})
	if err == nil {
		t.Error("expected error for missing label")
	}
}

func TestAddTemplateVar_InvalidKey(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	_, err := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "badkey", VarLabel: "x"})
	if err == nil {
		t.Error("expected error for invalid key")
	}
}

func TestAddTemplateVar_Defaults(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	v, err := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.d", VarLabel: "D"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if v.VarType != VarTypeString {
		t.Errorf("VarType = %q, want string", v.VarType)
	}
	if v.VarGroup != VarGroupOther {
		t.Errorf("VarGroup = %q, want other", v.VarGroup)
	}
}

func TestDeleteTemplateVar_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")
	v, _ := svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.del", VarLabel: "D"})

	if err := svc.DeleteTemplateVar(ctx, tpl.ID, v.ID); err != nil {
		t.Fatalf("DeleteTemplateVar error: %v", err)
	}
	vars, _ := svc.ListTemplateVars(ctx, tpl.ID)
	if len(vars) != 0 {
		t.Errorf("count = %d, want 0", len(vars))
	}
}

func TestDeleteTemplateVar_NotFound(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	err := svc.DeleteTemplateVar(ctx, tpl.ID, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestPublishTemplate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	published, err := svc.PublishTemplate(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("PublishTemplate error: %v", err)
	}
	if published.Status != TemplateStatusActive {
		t.Errorf("Status = %q, want active", published.Status)
	}
}

func TestPublishTemplate_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "active", "purchase")

	_, err := svc.PublishTemplate(ctx, tpl.ID)
	if err == nil {
		t.Error("expected error for active status")
	}
}

func TestPublishTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.PublishTemplate(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeprecateTemplate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "active", "purchase")

	deprecated, err := svc.DeprecateTemplate(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("DeprecateTemplate error: %v", err)
	}
	if deprecated.Status != TemplateStatusDeprecated {
		t.Errorf("Status = %q, want deprecated", deprecated.Status)
	}
}

func TestDeprecateTemplate_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")

	_, err := svc.DeprecateTemplate(ctx, tpl.ID)
	if err == nil {
		t.Error("expected error for draft status")
	}
}

func TestDeprecateTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.DeprecateTemplate(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestRenderTemplate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "active", "purchase")
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.name", VarLabel: "名称", DefaultValue: "默认名"})
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "system.date.today", VarLabel: "今日", VarType: "date"})

	result, err := svc.RenderTemplate(ctx, RenderInput{
		TemplateID: tpl.ID,
		Variables:  map[string]string{"custom.name": "实际名"},
	})
	if err != nil {
		t.Fatalf("RenderTemplate error: %v", err)
	}
	if result.VarCount != 2 {
		t.Errorf("VarCount = %d, want 2", result.VarCount)
	}
	if result.Replaced < 1 {
		t.Errorf("Replaced = %d, want >= 1", result.Replaced)
	}
	if result.HTML == "" {
		t.Error("HTML should not be empty")
	}
}

func TestRenderTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.RenderTemplate(ctx, RenderInput{TemplateID: model.NewUUID()})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestRenderTemplate_Unresolved(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "active", "purchase")
	// template body has {{custom.name}} and {{custom.missing}} but only define custom.name
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.name", VarLabel: "名称"})

	result, err := svc.RenderTemplate(ctx, RenderInput{
		TemplateID: tpl.ID,
		Variables:  map[string]string{"custom.name": "OK"},
	})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	// custom.name replaced; system.date.today not in vars definition so unresolved
	if result.Replaced < 1 {
		t.Errorf("Replaced = %d, want >= 1", result.Replaced)
	}
}

func TestCreateFromTemplate_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "active", "purchase")

	c, err := svc.CreateFromTemplate(ctx, tpl.ID, map[string]string{"custom.name": "FromTpl"}, model.NewUUID())
	if err != nil {
		t.Fatalf("CreateFromTemplate error: %v", err)
	}
	if c.Status != "draft" {
		t.Errorf("Status = %q, want draft", c.Status)
	}
	if c.ContractType != "purchase" {
		t.Errorf("ContractType = %q", c.ContractType)
	}
	if c.TemplateID == nil || *c.TemplateID != tpl.ID {
		t.Errorf("TemplateID mismatch")
	}
	if c.BodyHTML == "" {
		t.Error("BodyHTML should be rendered")
	}
}

func TestCreateFromTemplate_TemplateNotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.CreateFromTemplate(ctx, model.NewUUID(), nil, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateTemplateVars_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.old", VarLabel: "旧"})

	err := svc.UpdateTemplateVars(ctx, tpl.ID, []TemplateVarInput{
		{VarKey: "custom.a", VarLabel: "A", SortOrder: 1},
		{VarKey: "custom.b", VarLabel: "B", SortOrder: 2},
		{VarKey: "invalid", VarLabel: "Skip"}, // should be skipped
	})
	if err != nil {
		t.Fatalf("UpdateTemplateVars error: %v", err)
	}
	vars, _ := svc.ListTemplateVars(ctx, tpl.ID)
	if len(vars) != 2 {
		t.Errorf("count = %d, want 2 (invalid skipped)", len(vars))
	}
}

func TestGetTemplateWithVars_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	tpl := seedTemplate(t, db, "draft", "purchase")
	svc.AddTemplateVar(ctx, tpl.ID, TemplateVarInput{VarKey: "custom.x", VarLabel: "X"})

	got, err := svc.GetTemplateWithVars(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("GetTemplateWithVars error: %v", err)
	}
	if len(got.Vars) != 1 {
		t.Errorf("Vars = %d, want 1", len(got.Vars))
	}
}

func TestGetTemplateWithVars_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.GetTemplateWithVars(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListActiveTemplates(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedTemplate(t, db, "active", "purchase")
	seedTemplate(t, db, "draft", "purchase")
	seedTemplate(t, db, "active", "sales")

	// all active
	all, err := svc.ListActiveTemplates(ctx, "")
	if err != nil {
		t.Fatalf("ListActiveTemplates error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("all active = %d, want 2", len(all))
	}
	// filtered by type
	purchase, err := svc.ListActiveTemplates(ctx, "purchase")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(purchase) != 1 {
		t.Errorf("purchase active = %d, want 1", len(purchase))
	}
}

func TestParseVarOptionsJSON(t *testing.T) {
	out, err := ParseVarOptionsJSON(`["a","b"]`)
	if err != nil {
		t.Fatalf("ParseVarOptionsJSON error: %v", err)
	}
	if string(out) != `["a","b"]` {
		t.Errorf("out = %q", string(out))
	}

	out2, err := ParseVarOptionsJSON("")
	if err != nil {
		t.Fatalf("empty should not error: %v", err)
	}
	if out2 != nil {
		t.Errorf("empty out should be nil")
	}

	_, err = ParseVarOptionsJSON("{invalid")
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

// =============================================================================
// OCR Scan
// =============================================================================

func TestScanUpload_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	result, err := svc.ScanUpload(ctx, ScanUploadInput{
		ContractID: c.ID,
		FileName:   "scan.pdf",
		MimeType:   "application/pdf",
		Content:    []byte("fake pdf content"),
		UserID:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("ScanUpload error: %v", err)
	}
	if result.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if result.OCRStatus != OCRStatusPending {
		t.Errorf("OCRStatus = %q, want pending", result.OCRStatus)
	}
	if result.FileHash == "" {
		t.Error("FileHash should be computed")
	}
	if result.OCRSource != OCRSourcePython {
		t.Errorf("OCRSource = %q", result.OCRSource)
	}

	// Wait briefly for the async processContractOCR goroutine to finish writing
	// (it updates ocr_status; since ocrSvc is nil it calls markOCRFailed).
	// Without this wait the goroutine may access the DB after the test ends,
	// causing flaky SQLite lock errors under parallel test execution.
	time.Sleep(200 * time.Millisecond)

	var found model.ContractOCRResult
	if err := db.First(&found, "id = ?", result.ID).Error; err != nil {
		t.Fatalf("query OCR result: %v", err)
	}
	if found.FileHash != result.FileHash {
		t.Errorf("persisted FileHash mismatch")
	}
}

func TestScanUpload_MissingContractID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.ScanUpload(ctx, ScanUploadInput{
		Content: []byte("x"),
	})
	if err == nil {
		t.Error("expected error for missing contract id")
	}
}

func TestScanUpload_EmptyContent(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.ScanUpload(ctx, ScanUploadInput{
		ContractID: c.ID,
	})
	if err == nil {
		t.Error("expected error for empty content")
	}
}

func TestListOCRResults(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	svc.ScanUpload(ctx, ScanUploadInput{ContractID: c.ID, Content: []byte("a"), FileName: "f1.pdf"})
	svc.ScanUpload(ctx, ScanUploadInput{ContractID: c.ID, Content: []byte("b"), FileName: "f2.pdf"})

	// Wait for async processContractOCR goroutines to finish writing
	time.Sleep(200 * time.Millisecond)

	results, err := svc.ListOCRResults(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListOCRResults error: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("count = %d, want 2", len(results))
	}
}

func TestGetOCRResult_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	r, _ := svc.ScanUpload(ctx, ScanUploadInput{ContractID: c.ID, Content: []byte("x")})

	// Wait for async processContractOCR goroutine to finish writing
	time.Sleep(200 * time.Millisecond)

	got, err := svc.GetOCRResult(ctx, r.ID)
	if err != nil {
		t.Fatalf("GetOCRResult error: %v", err)
	}
	if got.ID != r.ID {
		t.Errorf("ID mismatch")
	}
}

func TestGetOCRResult_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.GetOCRResult(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestApplyOCRResult_NotCompleted(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")
	r, _ := svc.ScanUpload(ctx, ScanUploadInput{ContractID: c.ID, Content: []byte("x")})
	// Wait for async processContractOCR goroutine to finish writing
	time.Sleep(200 * time.Millisecond)
	// status is pending or failed (ocrSvc is nil so goroutine marks it failed)

	_, err := svc.ApplyOCRResult(ctx, r.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error for non-completed OCR")
	}
}

func TestApplyOCRResult_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase", func(c *model.Contract) {
		c.Title = "" // so OCR title gets applied; ContractNo is kept by not modifying it
	})
	db.Save(&c)

	// directly insert a completed OCR result with structured data
	fields := ContractStructuredFields{
		Title:        "OCR Title",
		ContractType: "sales",
		TotalAmount:  9999,
		Currency:     "CNY",
		SignDate:     "2024-01-15",
		Parties: []ExtractedParty{
			{Role: "buyer", Name: "买方甲", TaxNo: "T1"},
			{Role: "seller", Name: "卖方乙", TaxNo: "T2"},
		},
		Items: []ExtractedItem{
			{Name: "货物A", Quantity: 10, UnitPrice: 100, Amount: 1000},
		},
	}
	fieldsJSON, _ := json.Marshal(fields)
	now := time.Now()
	ocrResult := model.ContractOCRResult{
		ID:             model.NewUUID(),
		ContractID:     c.ID,
		OCRStatus:      OCRStatusCompleted,
		StructuredData: fieldsJSON,
		RawText:        "raw",
		Confidence:     95.0,
		ProcessedAt:    &now,
	}
	if err := db.Create(&ocrResult).Error; err != nil {
		t.Fatalf("create ocr result: %v", err)
	}

	contract, err := svc.ApplyOCRResult(ctx, ocrResult.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("ApplyOCRResult error: %v", err)
	}
	if contract.Title != "OCR Title" {
		t.Errorf("Title = %q, want OCR Title", contract.Title)
	}
	if contract.TotalAmount != 9999 {
		t.Errorf("TotalAmount = %v, want 9999", contract.TotalAmount)
	}

	var parties []model.ContractParty
	db.Where("contract_id = ?", c.ID).Find(&parties)
	if len(parties) != 2 {
		t.Errorf("parties = %d, want 2", len(parties))
	}
	var items []model.ContractItem
	db.Where("contract_id = ?", c.ID).Find(&items)
	if len(items) != 1 {
		t.Errorf("items = %d, want 1", len(items))
	}
	if items[0].ItemName != "货物A" {
		t.Errorf("item name = %q", items[0].ItemName)
	}
}

func TestApplyOCRResult_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.ApplyOCRResult(ctx, model.NewUUID(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Archive
// =============================================================================

func TestArchive_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) {
		c.BodyHTML = "<html>正文</html>"
		c.Subject = "标的"
	})
	// add parties and signatures so four-property check has data
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "B1", SignOrder: 1})
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "seller", PartyName: "S1", SignOrder: 2})
	svc.AddItem(ctx, c.ID, ItemInput{ItemName: "Item1", Quantity: 1, UnitPrice: 100})
	// add a verified signature directly
	sig := model.ContractSignature{
		ID:           model.NewUUID(),
		ContractID:   c.ID,
		SignRole:     "buyer",
		SignMethod:   SignMethodElectronicReliable,
		SignStatus:   SignStatusSigned,
		VerifyStatus: VerifyStatusVerified,
		SignOrder:    1,
	}
	db.Create(&sig)

	archive, err := svc.Archive(ctx, ArchiveInput{
		ContractID:      c.ID,
		FondCode:        "QZ001",
		CategoryCode:    "HT",
		RetentionPeriod: 5,
		ArchiveFormat:   "pdf",
		UserID:          model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("Archive error: %v", err)
	}
	if archive.ArchiveNo == "" {
		t.Error("ArchiveNo should be generated")
	}
	if archive.ArchiveStatus != ArchiveStatusArchived {
		t.Errorf("ArchiveStatus = %q", archive.ArchiveStatus)
	}
	if archive.IntegrityHash == "" {
		t.Error("IntegrityHash should be computed")
	}
	if !archive.AuthenticityVerified {
		t.Error("AuthenticityVerified should be true (verified sig exists)")
	}
	if !archive.IntegrityVerified {
		t.Error("IntegrityVerified should be true (body+2 parties+items)")
	}
	if !archive.UsabilityVerified {
		t.Error("UsabilityVerified should be true")
	}
	if !archive.SecurityVerified {
		t.Error("SecurityVerified should be true")
	}
	if len(archive.Files) != 1 {
		t.Errorf("Files = %d, want 1", len(archive.Files))
	}

	// contract archive_status updated
	var contract model.Contract
	db.First(&contract, "id = ?", c.ID)
	if contract.ArchiveStatus != "archived" {
		t.Errorf("contract ArchiveStatus = %q, want archived", contract.ArchiveStatus)
	}
}

func TestArchive_Defaults(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) {
		c.BodyHTML = "<html>x</html>"
	})

	archive, err := svc.Archive(ctx, ArchiveInput{ContractID: c.ID, UserID: model.NewUUID()})
	if err != nil {
		t.Fatalf("Archive error: %v", err)
	}
	if archive.FondCode != "QZ001" {
		t.Errorf("FondCode = %q, want QZ001", archive.FondCode)
	}
	if archive.CategoryCode != "HT" {
		t.Errorf("CategoryCode = %q, want HT", archive.CategoryCode)
	}
	if archive.RetentionPeriod != 10 {
		t.Errorf("RetentionPeriod = %d, want 10", archive.RetentionPeriod)
	}
	if archive.ArchiveFormat != ArchiveFormatOFD {
		t.Errorf("ArchiveFormat = %q, want ofd", archive.ArchiveFormat)
	}
}

func TestArchive_AlreadyArchived(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) {
		c.BodyHTML = "x"
		c.ArchiveStatus = "archived"
	})
	db.Save(&c)

	_, err := svc.Archive(ctx, ArchiveInput{ContractID: c.ID, UserID: model.NewUUID()})
	if err == nil {
		t.Error("expected error for already archived")
	}
}

func TestArchive_EmptyContractID(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.Archive(ctx, ArchiveInput{UserID: model.NewUUID()})
	if err == nil {
		t.Error("expected error for empty contract id")
	}
}

func TestArchive_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.Archive(ctx, ArchiveInput{ContractID: model.NewUUID(), UserID: model.NewUUID()})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestArchive_SequenceIncrement(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c1 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	c2 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "y" })

	a1, err := svc.Archive(ctx, ArchiveInput{ContractID: c1.ID, UserID: model.NewUUID()})
	if err != nil {
		t.Fatalf("first archive: %v", err)
	}
	a2, err := svc.Archive(ctx, ArchiveInput{ContractID: c2.ID, UserID: model.NewUUID()})
	if err != nil {
		t.Fatalf("second archive: %v", err)
	}
	if a2.SequenceNo != a1.SequenceNo+1 {
		t.Errorf("SequenceNo = %d, want %d", a2.SequenceNo, a1.SequenceNo+1)
	}
}

func TestGetArchive_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	archive, _ := svc.Archive(ctx, ArchiveInput{ContractID: c.ID, UserID: model.NewUUID()})

	got, err := svc.GetArchive(ctx, c.ID)
	if err != nil {
		t.Fatalf("GetArchive error: %v", err)
	}
	if got.ID != archive.ID {
		t.Errorf("ID mismatch")
	}
	if len(got.Files) != 1 {
		t.Errorf("Files = %d, want 1", len(got.Files))
	}
}

func TestGetArchive_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.GetArchive(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListArchives(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c1 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	c2 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "y" })
	svc.Archive(ctx, ArchiveInput{ContractID: c1.ID, UserID: model.NewUUID(), FondCode: "QZ001"})
	svc.Archive(ctx, ArchiveInput{ContractID: c2.ID, UserID: model.NewUUID(), FondCode: "QZ002"})

	all, err := svc.ListArchives(ctx, 0, "")
	if err != nil {
		t.Fatalf("ListArchives error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("all = %d, want 2", len(all))
	}
	filtered, err := svc.ListArchives(ctx, 0, "QZ001")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(filtered) != 1 {
		t.Errorf("filtered = %d, want 1", len(filtered))
	}
}

func TestDestroyArchive_NotExpired(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	archive, _ := svc.Archive(ctx, ArchiveInput{ContractID: c.ID, UserID: model.NewUUID(), RetentionPeriod: 10})

	_, err := svc.DestroyArchive(ctx, archive.ID, "cleanup", model.NewUUID())
	if err == nil {
		t.Error("expected error for not-expired archive")
	}
}

func TestDestroyArchive_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	// archive with retention already expired
	archive, _ := svc.Archive(ctx, ArchiveInput{ContractID: c.ID, UserID: model.NewUUID(), RetentionPeriod: 1})
	// manually expire it
	past := time.Now().AddDate(-2, 0, 0)
	db.Model(&model.ContractArchive{}).Where("id = ?", archive.ID).Update("retention_until", past)

	destroyed, err := svc.DestroyArchive(ctx, archive.ID, "expired", model.NewUUID())
	if err != nil {
		t.Fatalf("DestroyArchive error: %v", err)
	}
	if destroyed.ArchiveStatus != ArchiveStatusDestroyed {
		t.Errorf("ArchiveStatus = %q, want destroyed", destroyed.ArchiveStatus)
	}
}

func TestDestroyArchive_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.DestroyArchive(ctx, model.NewUUID(), "x", model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDestroyArchive_InvalidStatus(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	// insert an archive already destroyed
	archive := model.ContractArchive{
		ID:            model.NewUUID(),
		ContractID:    model.NewUUID(),
		ArchiveNo:     "ARC-D-1",
		FondCode:      "QZ001",
		CategoryCode:  "HT",
		Year:          2024,
		SequenceNo:    1,
		ArchiveFormat: "ofd",
		IntegrityHash: "hash",
		ArchiveStatus: ArchiveStatusDestroyed,
		ArchivedAt:    time.Now(),
	}
	db.Create(&archive)
	past := time.Now().AddDate(-2, 0, 0)
	archive.RetentionUntil = &past
	db.Save(&archive)

	_, err := svc.DestroyArchive(ctx, archive.ID, "x", model.NewUUID())
	if err == nil {
		t.Error("expected error for already destroyed")
	}
}

func TestGetArchiveStats(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c1 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	c2 := seedContract(t, db, "signed", "purchase", func(c *model.Contract) { c.BodyHTML = "y" })
	svc.Archive(ctx, ArchiveInput{ContractID: c1.ID, UserID: model.NewUUID(), RetentionPeriod: 5})
	// second one, then destroy it
	a2, _ := svc.Archive(ctx, ArchiveInput{ContractID: c2.ID, UserID: model.NewUUID(), RetentionPeriod: 3})
	past := time.Now().AddDate(-2, 0, 0)
	db.Model(&model.ContractArchive{}).Where("id = ?", a2.ID).Update("retention_until", past)
	svc.DestroyArchive(ctx, a2.ID, "done", model.NewUUID())

	stats, err := svc.GetArchiveStats(ctx)
	if err != nil {
		t.Fatalf("GetArchiveStats error: %v", err)
	}
	if stats.TotalCount != 2 {
		t.Errorf("TotalCount = %d, want 2", stats.TotalCount)
	}
	if stats.ArchivedCount != 1 {
		t.Errorf("ArchivedCount = %d, want 1", stats.ArchivedCount)
	}
	if stats.DestroyedCount != 1 {
		t.Errorf("DestroyedCount = %d, want 1", stats.DestroyedCount)
	}
}

// =============================================================================
// Signing flow
// =============================================================================

func TestStartSign_NoAdapter(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase")

	_, err := svc.StartSign(ctx, c.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error for no adapter")
	}
}

func TestStartSign_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase", func(c *model.Contract) {
		c.BodyHTML = "<html>合同正文</html>"
	})
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "买方", SignOrder: 1})
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "seller", PartyName: "卖方", SignOrder: 2})
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())

	updated, err := svc.StartSign(ctx, c.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("StartSign error: %v", err)
	}
	if updated.Status != "signing" {
		t.Errorf("Status = %q, want signing", updated.Status)
	}
	if len(updated.Signatures) != 2 {
		t.Errorf("Signatures = %d, want 2", len(updated.Signatures))
	}
	// parties should be in signing state
	for _, p := range updated.Parties {
		if p.SignStatus != PartySignSigning {
			t.Errorf("party %s SignStatus = %q, want signing", p.PartyName, p.SignStatus)
		}
	}
}

func TestStartSign_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())
	_, err := svc.StartSign(ctx, model.NewUUID(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestStartSign_InvalidState(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase") // draft -> signing not allowed
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())
	_, err := svc.StartSign(ctx, c.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid state")
	}
}

func TestStartSign_NoParties(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase")
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())
	_, err := svc.StartSign(ctx, c.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error for no parties")
	}
}

func TestGetSignStatus_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "B", SignOrder: 1})
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())
	svc.StartSign(ctx, c.ID, model.NewUUID())

	status, err := svc.GetSignStatus(ctx, c.ID)
	if err != nil {
		t.Fatalf("GetSignStatus error: %v", err)
	}
	if status.FlowID == "" {
		t.Error("FlowID should be set")
	}
	if len(status.Parties) != 1 {
		t.Errorf("Parties = %d, want 1", len(status.Parties))
	}
}

func TestGetSignStatus_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.GetSignStatus(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetSignStatus_NoSignatures(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.GetSignStatus(ctx, c.ID)
	if err == nil {
		t.Error("expected error for no signatures")
	}
}

func TestGetSignStatus_AllSigned(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signing", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	// directly insert a signed signature
	now := time.Now()
	sig := model.ContractSignature{
		ID:          model.NewUUID(),
		ContractID:  c.ID,
		SignRole:    "buyer",
		SignStatus:  SignStatusSigned,
		SignOrder:   1,
		SignedAt:    &now,
	}
	db.Create(&sig)

	status, err := svc.GetSignStatus(ctx, c.ID)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if status.FlowStatus != "completed" {
		t.Errorf("FlowStatus = %q, want completed", status.FlowStatus)
	}
}

func TestFinishSign_Success(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "pending", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	svc.AddParty(ctx, c.ID, PartyInput{PartyRole: "buyer", PartyName: "B", SignOrder: 1})
	svc.SetSignAdapter(NewSelfBuiltSignAdapter())
	svc.StartSign(ctx, c.ID, model.NewUUID())

	updated, err := svc.FinishSign(ctx, c.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("FinishSign error: %v", err)
	}
	if updated.Status != "signed" {
		t.Errorf("Status = %q, want signed", updated.Status)
	}
	if updated.SignDate == nil {
		t.Error("SignDate should be set")
	}
	for _, sig := range updated.Signatures {
		if sig.SignStatus != SignStatusSigned {
			t.Errorf("sig SignStatus = %q, want signed", sig.SignStatus)
		}
		if sig.VerifyStatus != VerifyStatusVerified {
			t.Errorf("sig VerifyStatus = %q, want verified", sig.VerifyStatus)
		}
		if sig.CertSerial == "" {
			t.Error("CertSerial should be set by adapter")
		}
	}
	for _, p := range updated.Parties {
		if p.SignStatus != PartySignSigned {
			t.Errorf("party SignStatus = %q, want signed", p.SignStatus)
		}
	}
}

func TestFinishSign_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.FinishSign(ctx, model.NewUUID(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFinishSign_InvalidState(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "draft", "purchase")

	_, err := svc.FinishSign(ctx, c.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error for invalid state")
	}
}

func TestFinishSign_WithoutAdapter(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	c := seedContract(t, db, "signing", "purchase", func(c *model.Contract) { c.BodyHTML = "x" })
	// insert a signature record manually (no adapter set)
	sig := model.ContractSignature{
		ID:         model.NewUUID(),
		ContractID: c.ID,
		SignRole:   "buyer",
		SignStatus: SignStatusSigning,
		SignOrder:  1,
	}
	db.Create(&sig)

	updated, err := svc.FinishSign(ctx, c.ID, model.NewUUID())
	if err != nil {
		t.Fatalf("FinishSign without adapter error: %v", err)
	}
	if updated.Status != "signed" {
		t.Errorf("Status = %q, want signed", updated.Status)
	}
}

// =============================================================================
// SelfBuiltSignAdapter
// =============================================================================

func TestSelfBuiltSignAdapter_CreateSignFlow(t *testing.T) {
	a := NewSelfBuiltSignAdapter()
	flowID, err := a.CreateSignFlow(model.NewUUID(), "body", []SignParty{{PartyName: "x"}})
	if err != nil {
		t.Fatalf("CreateSignFlow error: %v", err)
	}
	if flowID == "" {
		t.Error("flowID should not be empty")
	}
}

func TestSelfBuiltSignAdapter_CreateSignFlow_EmptyParties(t *testing.T) {
	a := NewSelfBuiltSignAdapter()
	_, err := a.CreateSignFlow(model.NewUUID(), "body", nil)
	if err == nil {
		t.Error("expected error for empty parties")
	}
}

func TestSelfBuiltSignAdapter_GetSignStatus(t *testing.T) {
	a := NewSelfBuiltSignAdapter()
	status, err := a.GetSignStatus("SF-123")
	if err != nil {
		t.Fatalf("GetSignStatus error: %v", err)
	}
	if status.FlowID != "SF-123" {
		t.Errorf("FlowID = %q", status.FlowID)
	}
	if status.FlowStatus != "signing" {
		t.Errorf("FlowStatus = %q", status.FlowStatus)
	}
}

func TestSelfBuiltSignAdapter_DownloadSignedFile(t *testing.T) {
	a := NewSelfBuiltSignAdapter()
	content, fileType, err := a.DownloadSignedFile("SF-1")
	if err != nil {
		t.Fatalf("DownloadSignedFile error: %v", err)
	}
	if len(content) == 0 {
		t.Error("content should not be empty")
	}
	if fileType != "html" {
		t.Errorf("fileType = %q, want html", fileType)
	}
}

func TestSelfBuiltSignAdapter_VerifySeal(t *testing.T) {
	a := NewSelfBuiltSignAdapter()
	result, err := a.VerifySeal("SF-1", model.NewUUID())
	if err != nil {
		t.Fatalf("VerifySeal error: %v", err)
	}
	if result.CertSerial == "" {
		t.Error("CertSerial should not be empty")
	}
	if !result.IsValid {
		t.Error("IsValid should be true")
	}
}

// =============================================================================
// extractContractFields (pure function via OCR service)
// =============================================================================

func TestExtractContractFields(t *testing.T) {
	result := &ocr.ExtractResult{
		RawText: "采购合同\n合同编号：HT-2024-001\n签订日期：2024年03月15日\n合同金额：￥100,000元\n甲方：北京科技公司\n乙方：上海贸易公司\n付款方式：货到付款30天内\n违约责任：按合同总额5%赔偿\n1. 钢材 Q235 10 吨 5000 50000",
		LayoutHints: []ocr.LayoutBlock{
			{Label: "合同名称", Value: "钢材采购合同"},
			{Label: "合同编号", Value: "HT-2024-001"},
			{Label: "甲方", Value: "北京科技公司"},
			{Label: "乙方", Value: "上海贸易公司"},
		},
		Confidence: 0.95,
	}
	fields := extractContractFields(result)
	if fields.Title != "钢材采购合同" {
		t.Errorf("Title = %q", fields.Title)
	}
	if fields.ContractNo != "HT-2024-001" {
		t.Errorf("ContractNo = %q", fields.ContractNo)
	}
	if fields.ContractType != "purchase" {
		t.Errorf("ContractType = %q, want purchase", fields.ContractType)
	}
	if fields.TotalAmount != 100000 {
		t.Errorf("TotalAmount = %v, want 100000", fields.TotalAmount)
	}
	if fields.Currency != "CNY" {
		t.Errorf("Currency = %q", fields.Currency)
	}
	if fields.SignDate != "2024年03月15日" {
		t.Errorf("SignDate = %q", fields.SignDate)
	}
	if len(fields.Parties) < 2 {
		t.Errorf("Parties = %d, want >= 2", len(fields.Parties))
	}
	if fields.PaymentTerms == "" {
		t.Error("PaymentTerms should be extracted")
	}
	if fields.BreachClause == "" {
		t.Error("BreachClause should be extracted")
	}
}

func TestExtractContractFields_Empty(t *testing.T) {
	result := &ocr.ExtractResult{RawText: ""}
	fields := extractContractFields(result)
	if fields.Title != "" {
		t.Errorf("Title should be empty")
	}
	if fields.ContractType != "" {
		t.Errorf("ContractType should be empty")
	}
}

func TestParseDate(t *testing.T) {
	cases := []struct {
		in    string
		valid bool
	}{
		{"2024年03月15日", true},
		{"2024-03-15", true},
		{"2024/03/15", true},
		{"2024.03.15", true},
		{"invalid", false},
	}
	for _, tc := range cases {
		_, err := parseDate(tc.in)
		if (err == nil) != tc.valid {
			t.Errorf("parseDate(%q) valid = %v, want %v", tc.in, err == nil, tc.valid)
		}
	}
}

func TestDetectContractType(t *testing.T) {
	cases := map[string]string{
		"采购合同":   "purchase",
		"销售合同":   "sales",
		"服务合同":   "service",
		"安装合同":   "installation",
		"验收合同":   "acceptance",
		"框架协议":   "framework",
		"财务合同":   "finance",
		"未知":     "",
	}
	for text, want := range cases {
		got := detectContractType(text)
		if got != want {
			t.Errorf("detectContractType(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestDetectCurrency(t *testing.T) {
	if detectCurrency("人民币100元") != "CNY" {
		t.Error("CNY detection failed")
	}
	if detectCurrency("$100") != "USD" {
		t.Error("USD detection failed")
	}
	if detectCurrency("€100") != "EUR" {
		t.Error("EUR detection failed")
	}
	if detectCurrency("100") != "CNY" {
		t.Error("default should be CNY")
	}
}
