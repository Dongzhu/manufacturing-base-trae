package project

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	domain "github.com/manufacturing-base/backend-go/internal/domain/project"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// helpers
// -----------------------------------------------------------------------------

var projectSeq int

func uniqueCode(prefix string) string {
	projectSeq++
	return fmt.Sprintf("%s%d%d", prefix, projectSeq, time.Now().UnixNano()%1000)
}

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, cache.New("", "")), db
}

func newTestServiceNoCache(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return NewService(db, traceSvc, nil), db
}

func newTestServiceNoTrace(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db, nil, nil), db
}

func seedProject(t *testing.T, db *gorm.DB, status string, overrides ...func(*model.Project)) model.Project {
	t.Helper()
	code := uniqueCode("PRJ")
	p := model.Project{
		ID:                model.NewID(idgen.ProjectID()),
		Code:              code,
		Name:              "项目-" + code,
		FlowLineID:        "standard",
		Status:            status,
		CurrentStage:      "procurement",
		RootCorrelationID: model.NewID(idgen.ShortUUID()),
	}
	for _, fn := range overrides {
		fn(&p)
	}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("seed project: %v", err)
	}
	return p
}

func seedBatch(t *testing.T, db *gorm.DB, projectID model.ID, lifecycle string, overrides ...func(*model.GoodsBatch)) model.GoodsBatch {
	t.Helper()
	lot := uniqueCode("LOT")
	b := model.GoodsBatch{
		ID:            model.NewID(idgen.BatchID()),
		LotNo:         lot,
		ProjectID:     projectID,
		Quantity:      100,
		Unit:          "pcs",
		FlowLineID:    "standard",
		Lifecycle:     lifecycle,
		CurrentStage:  "procurement",
		CorrelationID: model.NewID(idgen.ShortUUID()),
	}
	for _, fn := range overrides {
		fn(&b)
	}
	if err := db.Create(&b).Error; err != nil {
		t.Fatalf("seed batch: %v", err)
	}
	return b
}

func seedCustomer(t *testing.T, db *gorm.DB, name string) model.Customer {
	t.Helper()
	c := model.Customer{
		ID:   model.NewID(idgen.GenerateByModule("customer")),
		Code: uniqueCode("CUST"),
		Name: name,
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	return c
}

func pg(page, size int) query.Page {
	return query.Page{Page: page, PageSize: size}
}

// =============================================================================
// ListProjects
// =============================================================================

func TestListProjects_NoCache(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")
	seedProject(t, db, "executing")

	result, err := svc.ListProjects(ctx, pg(1, 20))
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestListProjects_WithCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	seedProject(t, db, "planning")

	result, err := svc.ListProjects(ctx, pg(1, 20))
	if err != nil {
		t.Fatalf("ListProjects first call: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// Second call should hit cache
	result2, err := svc.ListProjects(ctx, pg(1, 20))
	if err != nil {
		t.Fatalf("ListProjects second call: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListProjects_FilterByStatus(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")
	seedProject(t, db, "executing")
	seedProject(t, db, "planning")

	result, err := svc.ListProjects(ctx, query.Page{Page: 1, PageSize: 20, Status: "planning"})
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
	for _, p := range result.Items {
		if p.Status != "planning" {
			t.Errorf("Status = %q, want planning", p.Status)
		}
	}
}

func TestListProjects_Search(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) {
		p.Code = "SRCH001"
		p.Name = "可搜索项目Alpha"
	})
	seedProject(t, db, "planning", func(p *model.Project) {
		p.Code = "OTHER002"
		p.Name = "其他项目"
	})

	result, err := svc.ListProjects(ctx, query.Page{Page: 1, PageSize: 20, Search: "Alpha"})
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 || result.Items[0].Code != "SRCH001" {
		t.Errorf("unexpected items: %+v", result.Items)
	}
}

func TestListProjects_Pagination(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		seedProject(t, db, "planning")
	}

	result, err := svc.ListProjects(ctx, pg(1, 2))
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
	if result.Page != 1 || result.PageSize != 2 {
		t.Errorf("Page=%d PageSize=%d", result.Page, result.PageSize)
	}
}

func TestListProjects_DefaultPagination(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")

	result, err := svc.ListProjects(ctx, pg(0, 0))
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20", result.PageSize)
	}
}

func TestListProjects_Empty(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	result, err := svc.ListProjects(ctx, pg(1, 20))
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("Total = %d, want 0", result.Total)
	}
	if len(result.Items) != 0 {
		t.Errorf("Items = %d, want 0", len(result.Items))
	}
}

// =============================================================================
// GetProject
// =============================================================================

func TestGetProject_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")

	detail, err := svc.GetProject(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetProject error: %v", err)
	}
	if detail.ID != p.ID {
		t.Errorf("ID mismatch")
	}
	if len(detail.Batches) != 1 {
		t.Errorf("Batches = %d, want 1", len(detail.Batches))
	}
	if detail.Batches[0].ProjectName != p.Name {
		t.Errorf("batch ProjectName = %q, want %q", detail.Batches[0].ProjectName, p.Name)
	}
}

func TestGetProject_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.GetProject(ctx, model.NewID("PRJ000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetProject_WithParentAndChildren(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")
	child := seedProject(t, db, "planning", func(p *model.Project) {
		p.ParentProjectID = &parent.ID
	})

	detail, err := svc.GetProject(ctx, child.ID)
	if err != nil {
		t.Fatalf("GetProject error: %v", err)
	}
	if detail.ParentProject == nil || detail.ParentProject.ID != parent.ID {
		t.Errorf("ParentProject mismatch")
	}

	parentDetail, err := svc.GetProject(ctx, parent.ID)
	if err != nil {
		t.Fatalf("GetProject parent error: %v", err)
	}
	if len(parentDetail.ChildProjects) != 1 {
		t.Errorf("ChildProjects = %d, want 1", len(parentDetail.ChildProjects))
	}
}

func TestGetProject_WithRelations(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	_, err := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{
		TargetProjectID: p2.ID,
		RelationType:    "related",
	})
	if err != nil {
		t.Fatalf("AddProjectRelation: %v", err)
	}

	detail, err := svc.GetProject(ctx, p1.ID)
	if err != nil {
		t.Fatalf("GetProject error: %v", err)
	}
	if len(detail.Relations) != 1 {
		t.Errorf("Relations = %d, want 1", len(detail.Relations))
	}
	if detail.Relations[0].TargetProject.ID != p2.ID {
		t.Errorf("relation target mismatch")
	}
}

// =============================================================================
// CreateProject
// =============================================================================

func TestCreateProject_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	userID := model.NewID(idgen.ShortUUID())

	p, err := svc.CreateProject(ctx, CreateProjectInput{
		Code:       uniqueCode("NEW"),
		Name:       "新建项目",
		FlowLineID: "custom_flow",
		Remark:     "test remark",
		UserID:     userID,
	})
	if err != nil {
		t.Fatalf("CreateProject error: %v", err)
	}
	if p.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if p.Status != "planning" {
		t.Errorf("Status = %q, want planning", p.Status)
	}
	if p.CurrentStage != "procurement" {
		t.Errorf("CurrentStage = %q, want procurement", p.CurrentStage)
	}
	if p.FlowLineID != "custom_flow" {
		t.Errorf("FlowLineID = %q", p.FlowLineID)
	}
	if p.CreatedBy == nil || *p.CreatedBy != userID {
		t.Errorf("CreatedBy mismatch")
	}

	var found model.Project
	if err := db.First(&found, "id = ?", p.ID).Error; err != nil {
		t.Fatalf("query project: %v", err)
	}
	if found.Name != "新建项目" {
		t.Errorf("Name = %q", found.Name)
	}
}

func TestCreateProject_DefaultFlowLine(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	p, err := svc.CreateProject(ctx, CreateProjectInput{
		Code: uniqueCode("DF"),
		Name: "默认流程",
	})
	if err != nil {
		t.Fatalf("CreateProject error: %v", err)
	}
	if p.FlowLineID != "standard" {
		t.Errorf("FlowLineID = %q, want standard", p.FlowLineID)
	}
}

func TestCreateProject_InvalidInput(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.CreateProject(ctx, CreateProjectInput{Code: "", Name: "test"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty code: error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.CreateProject(ctx, CreateProjectInput{Code: "X", Name: ""})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty name: error = %v, want ErrInvalidInput", err)
	}
}

func TestCreateProject_Conflict(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	code := uniqueCode("DUP")
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = code })

	_, err := svc.CreateProject(ctx, CreateProjectInput{
		Code: code,
		Name: "duplicate",
	})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("error = %v, want ErrConflict", err)
	}
}

func TestCreateProject_WithParent(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")

	child, err := svc.CreateProject(ctx, CreateProjectInput{
		Code:            uniqueCode("CHILD"),
		Name:            "子项目",
		ParentProjectID: &parent.ID,
	})
	if err != nil {
		t.Fatalf("CreateProject with parent: %v", err)
	}
	if child.ParentProjectID == nil || *child.ParentProjectID != parent.ID {
		t.Errorf("ParentProjectID mismatch")
	}
}

func TestCreateProject_WithCustomer(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "客户甲")

	p, err := svc.CreateProject(ctx, CreateProjectInput{
		Code:     uniqueCode("CUST"),
		Name:     "客户项目",
		Customer: "客户甲",
	})
	if err != nil {
		t.Fatalf("CreateProject error: %v", err)
	}
	if p.CustomerID == nil || *p.CustomerID != cust.ID {
		t.Errorf("CustomerID mismatch")
	}
}

func TestCreateProject_WithTrace(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	p, err := svc.CreateProject(ctx, CreateProjectInput{
		Code: uniqueCode("TRC"),
		Name: "追溯项目",
	})
	if err != nil {
		t.Fatalf("CreateProject error: %v", err)
	}
	if p.RootCorrelationID == "" {
		t.Error("RootCorrelationID should be set")
	}

	var found model.Project
	db.First(&found, "id = ?", p.ID)
	if found.RootCorrelationID != p.RootCorrelationID {
		t.Errorf("RootCorrelationID mismatch")
	}
}

func TestCreateProject_ParentNotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	missingID := model.NewID("PRJ000000000")

	_, err := svc.CreateProject(ctx, CreateProjectInput{
		Code:            uniqueCode("PNF"),
		Name:            "parent not found",
		ParentProjectID: &missingID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCreateProject_SelfParent(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	selfID := model.NewID("PRJSELF00001")

	_, err := svc.CreateProject(ctx, CreateProjectInput{
		Code:            uniqueCode("SELF"),
		Name:            "self parent",
		ParentProjectID: &selfID,
	})
	// parent doesn't exist → ErrNotFound
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// UpdateProject
// =============================================================================

func TestUpdateProject_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	newName := "更新后名称"

	updated, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{
		Name:   &newName,
		Remark: strPtr("updated remark"),
	})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.Name != newName {
		t.Errorf("Name = %q, want %q", updated.Name, newName)
	}
}

func TestUpdateProject_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.UpdateProject(ctx, model.NewID("PRJ000000000"), UpdateProjectInput{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateProject_CurrentStage(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	stage := "production"
	updated, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{CurrentStage: &stage})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.CurrentStage != "production" {
		t.Errorf("CurrentStage = %q, want production", updated.CurrentStage)
	}
	if updated.Status != domain.DeriveProjectStatus("production") {
		t.Errorf("Status = %q, want %q", updated.Status, domain.DeriveProjectStatus("production"))
	}
}

func TestUpdateProject_ClearParent(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")
	child := seedProject(t, db, "planning", func(p *model.Project) {
		p.ParentProjectID = &parent.ID
	})

	updated, err := svc.UpdateProject(ctx, child.ID, UpdateProjectInput{ClearParent: true})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.ParentProjectID != nil {
		t.Errorf("ParentProjectID should be nil")
	}
}

func TestUpdateProject_SetParent(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")
	child := seedProject(t, db, "planning")

	updated, err := svc.UpdateProject(ctx, child.ID, UpdateProjectInput{ParentProjectID: &parent.ID})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.ParentProjectID == nil || *updated.ParentProjectID != parent.ID {
		t.Errorf("ParentProjectID mismatch")
	}
}

func TestUpdateProject_SetParentCircular(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")
	child := seedProject(t, db, "planning", func(p *model.Project) {
		p.ParentProjectID = &parent.ID
	})

	_, err := svc.UpdateProject(ctx, parent.ID, UpdateProjectInput{ParentProjectID: &child.ID})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestUpdateProject_Customer(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	cust := seedCustomer(t, db, "更新客户")
	p := seedProject(t, db, "planning")

	custName := "更新客户"
	updated, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{Customer: &custName})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.CustomerID == nil || *updated.CustomerID != cust.ID {
		t.Errorf("CustomerID mismatch")
	}
}

func TestUpdateProject_NoChanges(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	updated, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.Name != p.Name {
		t.Errorf("Name changed unexpectedly")
	}
}

func TestUpdateProject_FlowLineID(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	flow := "new_flow"
	updated, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{FlowLineID: &flow})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
	if updated.FlowLineID != "new_flow" {
		t.Errorf("FlowLineID = %q", updated.FlowLineID)
	}
}

// =============================================================================
// DeleteProject
// =============================================================================

func TestDeleteProject_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	err := svc.DeleteProject(ctx, p.ID)
	if err != nil {
		t.Fatalf("DeleteProject error: %v", err)
	}

	var count int64
	db.Model(&model.Project{}).Count(&count)
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestDeleteProject_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	err := svc.DeleteProject(ctx, model.NewID("PRJ000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteProject_ActiveBatches(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")

	err := svc.DeleteProject(ctx, p.ID)
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestDeleteProject_WithClosedBatches(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "closed")

	err := svc.DeleteProject(ctx, p.ID)
	if err != nil {
		t.Fatalf("DeleteProject with closed batches: %v", err)
	}
}

// =============================================================================
// ListBatches
// =============================================================================

func TestListBatches_NoCache(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")
	seedBatch(t, db, p.ID, "active")

	result, err := svc.ListBatches(ctx, pg(1, 20), p.ID.String(), "")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListBatches_WithCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")

	result, err := svc.ListBatches(ctx, pg(1, 20), p.ID.String(), "")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	// second call hits cache
	result2, _ := svc.ListBatches(ctx, pg(1, 20), p.ID.String(), "")
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

func TestListBatches_FilterByLifecycle(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")
	seedBatch(t, db, p.ID, "closed")

	result, err := svc.ListBatches(ctx, pg(1, 20), p.ID.String(), "active")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].Lifecycle != "active" {
		t.Errorf("Lifecycle = %q", result.Items[0].Lifecycle)
	}
}

func TestListBatches_AllProjects(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")
	seedBatch(t, db, p1.ID, "active")
	seedBatch(t, db, p2.ID, "active")

	result, err := svc.ListBatches(ctx, pg(1, 20), "", "")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListBatches_Pagination(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	for i := 0; i < 5; i++ {
		seedBatch(t, db, p.ID, "active")
	}

	result, err := svc.ListBatches(ctx, pg(1, 2), p.ID.String(), "")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestListBatches_FillProjectName(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")

	result, err := svc.ListBatches(ctx, pg(1, 20), p.ID.String(), "")
	if err != nil {
		t.Fatalf("ListBatches error: %v", err)
	}
	if result.Items[0].ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", result.Items[0].ProjectName, p.Name)
	}
}

// =============================================================================
// GetBatch
// =============================================================================

func TestGetBatch_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	detail, err := svc.GetBatch(ctx, b.ID)
	if err != nil {
		t.Fatalf("GetBatch error: %v", err)
	}
	if detail.ID != b.ID {
		t.Errorf("ID mismatch")
	}
	if detail.Project == nil || detail.Project.ID != p.ID {
		t.Errorf("Project mismatch")
	}
	if detail.ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", detail.ProjectName, p.Name)
	}
}

func TestGetBatch_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.GetBatch(ctx, model.NewID("BAT000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetBatch_WithChildren(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	parent := seedBatch(t, db, p.ID, "active")
	child := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) {
		b.ParentBatchID = &parent.ID
	})

	detail, err := svc.GetBatch(ctx, parent.ID)
	if err != nil {
		t.Fatalf("GetBatch error: %v", err)
	}
	if len(detail.Children) != 1 {
		t.Errorf("Children = %d, want 1", len(detail.Children))
	}
	if detail.Children[0].ID != child.ID {
		t.Errorf("child ID mismatch")
	}
}

// =============================================================================
// CreateBatch
// =============================================================================

func TestCreateBatch_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	b, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        uniqueCode("LOT"),
		MaterialName: "钢材",
		Quantity:     50,
		Unit:         "kg",
		UserID:       model.NewID(idgen.ShortUUID()),
	})
	if err != nil {
		t.Fatalf("CreateBatch error: %v", err)
	}
	if b.ID.IsEmpty() {
		t.Error("ID should be set")
	}
	if b.Lifecycle != "active" {
		t.Errorf("Lifecycle = %q, want active", b.Lifecycle)
	}
	if b.CurrentStage != "procurement" {
		t.Errorf("CurrentStage = %q, want procurement", b.CurrentStage)
	}
	if b.ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", b.ProjectName, p.Name)
	}

	var found model.GoodsBatch
	db.First(&found, "id = ?", b.ID)
	if found.LotNo != b.LotNo {
		t.Errorf("LotNo mismatch")
	}
}

func TestCreateBatch_DefaultFlowLine(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning", func(pr *model.Project) {
		pr.FlowLineID = "project_flow"
	})

	b, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        uniqueCode("LOT"),
		MaterialName: "物料",
		Quantity:     10,
	})
	if err != nil {
		t.Fatalf("CreateBatch error: %v", err)
	}
	if b.FlowLineID != "project_flow" {
		t.Errorf("FlowLineID = %q, want project_flow", b.FlowLineID)
	}
}

func TestCreateBatch_DefaultUnit(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	b, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        uniqueCode("LOT"),
		MaterialName: "物料",
		Quantity:     10,
	})
	if err != nil {
		t.Fatalf("CreateBatch error: %v", err)
	}
	if b.Unit != "pcs" {
		t.Errorf("Unit = %q, want pcs", b.Unit)
	}
}

func TestCreateBatch_InvalidInput(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	_, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        "",
		MaterialName: "物料",
		Quantity:     10,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty lot: error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        "X",
		MaterialName: "",
		Quantity:     10,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty material: error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        "X",
		MaterialName: "物料",
		Quantity:     0,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("zero qty: error = %v, want ErrInvalidInput", err)
	}
}

func TestCreateBatch_ProjectNotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    model.NewID("PRJ000000000"),
		LotNo:        "X",
		MaterialName: "物料",
		Quantity:     10,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCreateBatch_Conflict(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	lot := uniqueCode("DUP")
	seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.LotNo = lot })

	_, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        lot,
		MaterialName: "物料",
		Quantity:     10,
	})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("error = %v, want ErrConflict", err)
	}
}

// =============================================================================
// UpdateBatch
// =============================================================================

func TestUpdateBatch_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")
	newLot := uniqueCode("UPD")

	updated, err := svc.UpdateBatch(ctx, b.ID, UpdateBatchInput{
		LotNo:    &newLot,
		Quantity: floatPtr(200),
	})
	if err != nil {
		t.Fatalf("UpdateBatch error: %v", err)
	}
	if updated.LotNo != newLot {
		t.Errorf("LotNo = %q", updated.LotNo)
	}
	if updated.Quantity != 200 {
		t.Errorf("Quantity = %v", updated.Quantity)
	}
}

func TestUpdateBatch_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.UpdateBatch(ctx, model.NewID("BAT000000000"), UpdateBatchInput{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateBatch_NonActive(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "closed")

	_, err := svc.UpdateBatch(ctx, b.ID, UpdateBatchInput{Quantity: floatPtr(100)})
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestUpdateBatch_NoChanges(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	updated, err := svc.UpdateBatch(ctx, b.ID, UpdateBatchInput{})
	if err != nil {
		t.Fatalf("UpdateBatch error: %v", err)
	}
	if updated.LotNo != b.LotNo {
		t.Errorf("LotNo changed")
	}
}

func TestUpdateBatch_StageAndRemark(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	stage := "production"
	remark := "updated"
	updated, err := svc.UpdateBatch(ctx, b.ID, UpdateBatchInput{CurrentStage: &stage, Remark: &remark})
	if err != nil {
		t.Fatalf("UpdateBatch error: %v", err)
	}
	if updated.CurrentStage != "production" {
		t.Errorf("CurrentStage = %q", updated.CurrentStage)
	}
	if updated.Remark != "updated" {
		t.Errorf("Remark = %q", updated.Remark)
	}
}

// =============================================================================
// AdvanceBatchStage
// =============================================================================

func TestAdvanceBatchStage_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	updated, err := svc.AdvanceBatchStage(ctx, b.ID, "production", model.NewID(idgen.ShortUUID()))
	if err != nil {
		t.Fatalf("AdvanceBatchStage error: %v", err)
	}
	if updated.CurrentStage != "production" {
		t.Errorf("CurrentStage = %q, want production", updated.CurrentStage)
	}
}

func TestAdvanceBatchStage_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.AdvanceBatchStage(ctx, model.NewID("BAT000000000"), "production", model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestAdvanceBatchStage_EmptyStageInput(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	_, err := svc.AdvanceBatchStage(ctx, b.ID, "", model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestAdvanceBatchStage_NonActive(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "closed")

	_, err := svc.AdvanceBatchStage(ctx, b.ID, "production", model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

// =============================================================================
// SplitBatch
// =============================================================================

func TestSplitBatch_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.Quantity = 100 })

	result, err := svc.SplitBatch(ctx, b.ID, []SplitPart{
		{Quantity: 60, LotNo: uniqueCode("S1")},
		{Quantity: 40, LotNo: uniqueCode("S2")},
	}, model.NewID(idgen.ShortUUID()))
	if err != nil {
		t.Fatalf("SplitBatch error: %v", err)
	}
	if result.Parent.Lifecycle != "split" {
		t.Errorf("Parent Lifecycle = %q, want split", result.Parent.Lifecycle)
	}
	if len(result.Children) != 2 {
		t.Fatalf("Children = %d, want 2", len(result.Children))
	}
	if result.Children[0].Quantity != 60 {
		t.Errorf("child[0] Quantity = %v", result.Children[0].Quantity)
	}
	if result.Children[0].ParentBatchID == nil || *result.Children[0].ParentBatchID != b.ID {
		t.Errorf("child[0] ParentBatchID mismatch")
	}
}

func TestSplitBatch_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.SplitBatch(ctx, model.NewID("BAT000000000"), []SplitPart{
		{Quantity: 50}, {Quantity: 50},
	}, model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestSplitBatch_InvalidSplits(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	_, err := svc.SplitBatch(ctx, b.ID, []SplitPart{
		{Quantity: 100},
	}, model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("single split: error = %v, want ErrInvalidInput", err)
	}
}

func TestSplitBatch_QuantityMismatch(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.Quantity = 100 })

	_, err := svc.SplitBatch(ctx, b.ID, []SplitPart{
		{Quantity: 60},
		{Quantity: 50},
	}, model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestSplitBatch_NonActive(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "closed", func(b *model.GoodsBatch) { b.Quantity = 100 })

	_, err := svc.SplitBatch(ctx, b.ID, []SplitPart{
		{Quantity: 50}, {Quantity: 50},
	}, model.NewID(idgen.ShortUUID()))
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

func TestSplitBatch_AutoLotNo(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.Quantity = 100; b.LotNo = "AUTO" })

	result, err := svc.SplitBatch(ctx, b.ID, []SplitPart{
		{Quantity: 50},
		{Quantity: 50},
	}, model.NewID(idgen.ShortUUID()))
	if err != nil {
		t.Fatalf("SplitBatch error: %v", err)
	}
	if !strings.HasPrefix(result.Children[0].LotNo, "AUTO-1") {
		t.Errorf("child[0] LotNo = %q, want prefix AUTO-1", result.Children[0].LotNo)
	}
	if !strings.HasPrefix(result.Children[1].LotNo, "AUTO-2") {
		t.Errorf("child[1] LotNo = %q, want prefix AUTO-2", result.Children[1].LotNo)
	}
}

// =============================================================================
// MergeBatches
// =============================================================================

func TestMergeBatches_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b1 := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.Quantity = 30 })
	b2 := seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) { b.Quantity = 70 })

	result, err := svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{b1.ID, b2.ID},
		TargetProjectID: p.ID,
		LotNo:           uniqueCode("MRG"),
		MaterialName:    "合并物料",
		UserID:          model.NewID(idgen.ShortUUID()),
	})
	if err != nil {
		t.Fatalf("MergeBatches error: %v", err)
	}
	if result.Merged.Quantity != 100 {
		t.Errorf("Merged Quantity = %v, want 100", result.Merged.Quantity)
	}
	if result.Merged.Lifecycle != "active" {
		t.Errorf("Merged Lifecycle = %q", result.Merged.Lifecycle)
	}
	if len(result.Sources) != 2 {
		t.Errorf("Sources = %d, want 2", len(result.Sources))
	}
	for _, s := range result.Sources {
		if s.Lifecycle != "merged" {
			t.Errorf("source Lifecycle = %q, want merged", s.Lifecycle)
		}
	}
}

func TestMergeBatches_InvalidInput(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	_, err := svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{},
		TargetProjectID: p.ID,
		LotNo:           "X",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty sources: error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{model.NewID("BAT000000001")},
		TargetProjectID: p.ID,
		LotNo:           "",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty lot: error = %v, want ErrInvalidInput", err)
	}
}

func TestMergeBatches_ProjectNotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, err := svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{model.NewID("BAT000000001")},
		TargetProjectID: model.NewID("PRJ000000000"),
		LotNo:           "X",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestMergeBatches_SourceNotFound(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	_, err := svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{model.NewID("BAT000000000")},
		TargetProjectID: p.ID,
		LotNo:           "X",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestMergeBatches_NonActiveSource(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "closed")

	_, err := svc.MergeBatches(ctx, MergeInput{
		SourceBatchIDs:  []model.ID{b.ID},
		TargetProjectID: p.ID,
		LotNo:           "X",
	})
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

// =============================================================================
// DeleteBatch
// =============================================================================

func TestDeleteBatch_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "closed")

	err := svc.DeleteBatch(ctx, b.ID)
	if err != nil {
		t.Fatalf("DeleteBatch error: %v", err)
	}

	var count int64
	db.Model(&model.GoodsBatch{}).Count(&count)
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestDeleteBatch_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	err := svc.DeleteBatch(ctx, model.NewID("BAT000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteBatch_ActiveBatch(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	err := svc.DeleteBatch(ctx, b.ID)
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState", err)
	}
}

// =============================================================================
// ListProjectRelations
// =============================================================================

func TestListProjectRelations_Empty(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	rels, err := svc.ListProjectRelations(ctx, p.ID)
	if err != nil {
		t.Fatalf("ListProjectRelations error: %v", err)
	}
	if len(rels) != 0 {
		t.Errorf("Relations = %d, want 0", len(rels))
	}
}

func TestListProjectRelations_WithRelations(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")
	p3 := seedProject(t, db, "planning")

	svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p2.ID, RelationType: "related"})
	svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p3.ID, RelationType: "cross"})

	rels, err := svc.ListProjectRelations(ctx, p1.ID)
	if err != nil {
		t.Fatalf("ListProjectRelations error: %v", err)
	}
	if len(rels) != 2 {
		t.Errorf("Relations = %d, want 2", len(rels))
	}
}

// =============================================================================
// AddProjectRelation
// =============================================================================

func TestAddProjectRelation_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	rel, err := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{
		TargetProjectID: p2.ID,
		RelationType:    "related",
		Remark:          "test relation",
	})
	if err != nil {
		t.Fatalf("AddProjectRelation error: %v", err)
	}
	if rel.TargetProject.ID != p2.ID {
		t.Errorf("TargetProject mismatch")
	}
	if rel.RelationType != "related" {
		t.Errorf("RelationType = %q", rel.RelationType)
	}
}

func TestAddProjectRelation_DefaultType(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	rel, err := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{
		TargetProjectID: p2.ID,
	})
	if err != nil {
		t.Fatalf("AddProjectRelation error: %v", err)
	}
	if rel.RelationType != "related" {
		t.Errorf("RelationType = %q, want related", rel.RelationType)
	}
}

func TestAddProjectRelation_EmptyTarget(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	_, err := svc.AddProjectRelation(ctx, p.ID, AddRelationInput{
		TargetProjectID: model.ID(""),
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestAddProjectRelation_SelfReference(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	_, err := svc.AddProjectRelation(ctx, p.ID, AddRelationInput{
		TargetProjectID: p.ID,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestAddProjectRelation_SourceNotFound(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p2 := seedProject(t, db, "planning")

	_, err := svc.AddProjectRelation(ctx, model.NewID("PRJ000000000"), AddRelationInput{
		TargetProjectID: p2.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestAddProjectRelation_TargetNotFound(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")

	_, err := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{
		TargetProjectID: model.NewID("PRJ000000000"),
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestAddProjectRelation_Conflict(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p2.ID, RelationType: "related"})

	_, err := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p2.ID, RelationType: "related"})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("error = %v, want ErrConflict", err)
	}
}

// =============================================================================
// DeleteProjectRelation
// =============================================================================

func TestDeleteProjectRelation_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	rel, _ := svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p2.ID})

	err := svc.DeleteProjectRelation(ctx, p1.ID, rel.ID)
	if err != nil {
		t.Fatalf("DeleteProjectRelation error: %v", err)
	}

	rels, _ := svc.ListProjectRelations(ctx, p1.ID)
	if len(rels) != 0 {
		t.Errorf("Relations = %d, want 0", len(rels))
	}
}

func TestDeleteProjectRelation_NotFound(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	err := svc.DeleteProjectRelation(ctx, p.ID, model.NewID("REL000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// GetProjectTree
// =============================================================================

func TestGetProjectTree_Empty(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Limit: 10})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 0 {
		t.Errorf("nodes = %d, want 0", len(nodes))
	}
}

func TestGetProjectTree_Success(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active")

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Limit: 50})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(nodes))
	}
	if nodes[0].Type != NodeTypeProject {
		t.Errorf("Type = %q, want project", nodes[0].Type)
	}
	if nodes[0].ID != p.ID.String() {
		t.Errorf("ID mismatch")
	}
	// should have batch children
	if len(nodes[0].Children) < 1 {
		t.Errorf("Children = %d, want >= 1", len(nodes[0].Children))
	}
}

func TestGetProjectTree_WithSearch(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) {
		p.Code = "TREE001"
		p.Name = "树搜索项目"
	})
	seedProject(t, db, "planning", func(p *model.Project) {
		p.Code = "OTHER002"
		p.Name = "其他项目"
	})

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Search: "树搜索", Limit: 50})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 1 {
		t.Errorf("nodes = %d, want 1", len(nodes))
	}
	if nodes[0].Code != "TREE001" {
		t.Errorf("Code = %q, want TREE001", nodes[0].Code)
	}
}

func TestGetProjectTree_WithStatusFilter(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")
	seedProject(t, db, "executing")

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Status: "planning", Limit: 50})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 1 {
		t.Errorf("nodes = %d, want 1", len(nodes))
	}
	if nodes[0].Status != "planning" {
		t.Errorf("Status = %q", nodes[0].Status)
	}
}

func TestGetProjectTree_DefaultLimit(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Limit: 0})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 1 {
		t.Errorf("nodes = %d, want 1", len(nodes))
	}
}

func TestGetProjectTree_WithParentChild(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	parent := seedProject(t, db, "planning")
	child := seedProject(t, db, "planning", func(p *model.Project) {
		p.ParentProjectID = &parent.ID
	})

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Limit: 50})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("root nodes = %d, want 1 (parent only)", len(nodes))
	}
	if nodes[0].ID != parent.ID.String() {
		t.Errorf("root ID mismatch")
	}
	// should have child project as a child node
	found := false
	for _, c := range nodes[0].Children {
		if c.ID == child.ID.String() {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("child project not found in tree children")
	}
}

func TestGetProjectTree_WithRelations(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning")

	svc.AddProjectRelation(ctx, p1.ID, AddRelationInput{TargetProjectID: p2.ID, RelationType: "related"})

	nodes, err := svc.GetProjectTree(ctx, TreeQuery{Limit: 50})
	if err != nil {
		t.Fatalf("GetProjectTree error: %v", err)
	}
	// find p1 node and check for related group
	var pNode *ProjectTreeNode
	for i := range nodes {
		if nodes[i].ID == p1.ID.String() {
			pNode = &nodes[i]
			break
		}
	}
	if pNode == nil {
		t.Fatal("p1 node not found")
	}
	found := false
	for _, c := range pNode.Children {
		if c.Type == NodeTypeGroup && strings.Contains(c.Key, "group:related") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("related group not found in tree children")
	}
}

// =============================================================================
// SearchScope
// =============================================================================

func TestSearchScope_EmptyQuery(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	hits, err := svc.SearchScope(ctx, "", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("hits = %d, want 0", len(hits))
	}
}

func TestSearchScope_Projects(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) {
		p.Code = "SRCH01"
		p.Name = "搜索测试项目"
	})

	hits, err := svc.SearchScope(ctx, "SRCH01", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitProject && h.ID == "" {
			continue
		}
		if h.Kind == HitProject {
			found = true
			if h.ProjectID == "" {
				t.Errorf("ProjectID empty")
			}
			break
		}
	}
	if !found {
		t.Errorf("project hit not found")
	}
}

func TestSearchScope_Batches(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	seedBatch(t, db, p.ID, "active", func(b *model.GoodsBatch) {
		b.LotNo = "BATCHSRCH01"
	})

	hits, err := svc.SearchScope(ctx, "BATCHSRCH", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitBatch {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("batch hit not found")
	}
}

func TestSearchScope_PurchaseOrders(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	sup := model.Supplier{ID: model.NewID(idgen.GenerateByModule("supplier")), Code: uniqueCode("SUP"), Name: "供应商"}
	if err := db.Create(&sup).Error; err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	po := model.PurchaseOrder{
		ID:              model.NewID(idgen.GenerateByModule("purchase_order")),
		PurchaseOrderNo: "POSRCH001",
		SupplierID:      sup.ID,
		CorrelationID:   model.NewID(idgen.ShortUUID()),
		Status:          "draft",
		OrderDate:       time.Now(),
	}
	if err := db.Create(&po).Error; err != nil {
		t.Fatalf("create purchase order: %v", err)
	}

	hits, err := svc.SearchScope(ctx, "POSRCH", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitPurchaseOrder {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("purchase order hit not found")
	}
}

func TestSearchScope_ProductionOrders(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	prod := model.ProductionOrder{
		ID:                model.NewID(idgen.ProductionOrderID()),
		ProductionOrderNo: "PRODSRCH001",
		ProductID:         model.NewID(idgen.GenerateByModule("product")),
		CorrelationID:     model.NewID(idgen.ShortUUID()),
		Status:            "planned",
	}
	if err := db.Create(&prod).Error; err != nil {
		t.Fatalf("create production order: %v", err)
	}

	hits, err := svc.SearchScope(ctx, "PRODSRCH", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitProductionOrder {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("production order hit not found")
	}
}

func TestSearchScope_Shipments(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	sh := model.Shipment{
		ID:           model.NewID(idgen.GenerateByModule("shipment")),
		ShipmentNo:   "SHIPSRC001",
		CorrelationID: model.NewID(idgen.ShortUUID()),
		Status:       "created",
	}
	if err := db.Create(&sh).Error; err != nil {
		t.Fatalf("create shipment: %v", err)
	}

	hits, err := svc.SearchScope(ctx, "SHIPSRC", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitShipment {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("shipment hit not found")
	}
}

func TestSearchScope_Invoices(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	inv := model.Invoice{
		ID:         model.NewID(idgen.GenerateByModule("invoice")),
		InvoiceNo:  "INVSRC001",
		InvoiceType: "sales",
	}
	if err := db.Create(&inv).Error; err != nil {
		t.Fatalf("create invoice: %v", err)
	}

	hits, err := svc.SearchScope(ctx, "INVSRC", 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	found := false
	for _, h := range hits {
		if h.Kind == HitInvoice {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("invoice hit not found")
	}
}

func TestSearchScope_ByCorrelationID(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")
	corr := b.CorrelationID.String()

	hits, err := svc.SearchScope(ctx, corr, 10)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	if len(hits) == 0 {
		t.Errorf("expected at least 1 hit for correlation_id")
	}
}

func TestSearchScope_DefaultLimit(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	hits, err := svc.SearchScope(ctx, "nonexistent", 0)
	if err != nil {
		t.Fatalf("SearchScope error: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("hits = %d, want 0", len(hits))
	}
}

// =============================================================================
// Helper function tests
// =============================================================================

func TestStageTagLabel(t *testing.T) {
	tests := []struct {
		stage string
		want  string
	}{
		{"procurement", "【待采购】"},
		{"production", "【生产中】"},
		{"shipping", "【发货中】"},
		{"assets", "【已转资】"},
		{"unknown", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := stageTagLabel(tt.stage)
		if got != tt.want {
			t.Errorf("stageTagLabel(%q) = %q, want %q", tt.stage, got, tt.want)
		}
	}
}

func TestProjectLabel(t *testing.T) {
	p := model.Project{Code: "P001", Name: "测试", CurrentStage: "procurement"}
	label := projectLabel(p)
	if !strings.Contains(label, "P001") || !strings.Contains(label, "测试") || !strings.Contains(label, "【待采购】") {
		t.Errorf("projectLabel = %q", label)
	}
}

func TestVsProjectTag(t *testing.T) {
	tests := []struct {
		remark string
		want   string
	}{
		{"", ""},
		{"project_type=video_surveillance", "【监控】"},
		{"project_type=video_surveillance;vs_progress=50", "【监控·50%】"},
		{"project_type=other", ""},
	}
	for _, tt := range tests {
		got := vsProjectTag(tt.remark)
		if got != tt.want {
			t.Errorf("vsProjectTag(%q) = %q, want %q", tt.remark, got, tt.want)
		}
	}
}

func TestParseProjectRemark(t *testing.T) {
	pt, progress := parseProjectRemark("project_type=video_surveillance;vs_progress=75")
	if pt != "video_surveillance" {
		t.Errorf("projectType = %q", pt)
	}
	if progress != 75 {
		t.Errorf("vsProgress = %d, want 75", progress)
	}
}

func TestRelationLabel(t *testing.T) {
	tests := []struct {
		t    string
		want string
	}{
		{"child", "子"},
		{"cross", "交叉"},
		{"split_from", "拆分来源"},
		{"other", "关联"},
	}
	for _, tt := range tests {
		got := relationLabel(tt.t)
		if got != tt.want {
			t.Errorf("relationLabel(%q) = %q, want %q", tt.t, got, tt.want)
		}
	}
}

func TestMatchField(t *testing.T) {
	if got := matchField("alpha", "Alpha", "Beta"); got != "Alpha" {
		t.Errorf("matchField = %q, want Alpha", got)
	}
	if got := matchField("xyz", "Alpha", "Beta"); got != "" {
		t.Errorf("matchField = %q, want empty", got)
	}
}

func TestScopeFields(t *testing.T) {
	pid, bid, corr := scopeFields("P1", "B1", "C1")
	if pid != "P1" || bid != "B1" || corr != "C1" {
		t.Errorf("scopeFields = %q/%q/%q", pid, bid, corr)
	}

	pid, bid, corr = scopeFields(nil, nil, nil)
	if pid != "" || bid != "" || corr != "" {
		t.Errorf("scopeFields nil = %q/%q/%q", pid, bid, corr)
	}
}

func TestBuildProjectTree(t *testing.T) {
	p1 := model.Project{ID: model.ID("P1"), Code: "C1", Name: "N1", RootCorrelationID: model.ID("CORR1")}
	p2 := model.Project{ID: model.ID("P2"), Code: "C2", Name: "N2", ParentProjectID: &p1.ID, RootCorrelationID: model.ID("CORR2")}
	projects := []model.Project{p1, p2}
	batchesByProject := map[model.ID][]model.GoodsBatch{
		p1.ID: {{ID: model.ID("B1"), LotNo: "L1", ProjectID: p1.ID, CorrelationID: model.ID("CORR1")}},
	}
	projectMap := map[model.ID]model.Project{p1.ID: p1, p2.ID: p2}

	nodes := buildProjectTree(projects, batchesByProject, nil, projectMap)
	if len(nodes) != 1 {
		t.Fatalf("root nodes = %d, want 1", len(nodes))
	}
	if nodes[0].ID != "P1" {
		t.Errorf("root ID = %q, want P1", nodes[0].ID)
	}
	// should have child project + batch
	if len(nodes[0].Children) < 2 {
		t.Errorf("Children = %d, want >= 2", len(nodes[0].Children))
	}
}

func TestBuildBatchTree(t *testing.T) {
	parent := model.GoodsBatch{ID: model.ID("B1"), LotNo: "L1", ProjectID: model.ID("P1"), CorrelationID: model.ID("C1")}
	child := model.GoodsBatch{ID: model.ID("B2"), LotNo: "L2", ProjectID: model.ID("P1"), ParentBatchID: &parent.ID, CorrelationID: model.ID("C1")}
	batches := []model.GoodsBatch{parent, child}

	nodes := buildBatchTree(batches)
	if len(nodes) != 1 {
		t.Fatalf("root nodes = %d, want 1", len(nodes))
	}
	if nodes[0].ID != "B1" {
		t.Errorf("root ID = %q, want B1", nodes[0].ID)
	}
	if len(nodes[0].Children) != 1 {
		t.Errorf("Children = %d, want 1", len(nodes[0].Children))
	}
}

func TestBuildBatchTree_Empty(t *testing.T) {
	nodes := buildBatchTree(nil)
	if len(nodes) != 0 {
		t.Errorf("nodes = %d, want 0", len(nodes))
	}
}

func TestBatchToTreeNode_LifecycleTag(t *testing.T) {
	b := model.GoodsBatch{ID: model.ID("B1"), LotNo: "L1", ProjectID: model.ID("P1"), Lifecycle: "split", CurrentStage: "procurement", CorrelationID: model.ID("C1")}
	node := batchToTreeNode(b, nil)
	if !strings.Contains(node.Label, "[split]") {
		t.Errorf("Label = %q, should contain [split]", node.Label)
	}
	if !strings.Contains(node.Label, "【待采购】") {
		t.Errorf("Label = %q, should contain stage tag", node.Label)
	}
}

// =============================================================================
// applyProjectSearch tests
// =============================================================================

func TestApplyProjectSearch_Empty(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning")
	seedProject(t, db, "planning")

	dbq := svc.db.WithContext(ctx).Model(&model.Project{})
	dbq = svc.applyProjectSearch(dbq, "")

	var count int64
	dbq.Count(&count)
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
}

func TestApplyProjectSearch_Fuzzy(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "FUZZY001"; p.Name = "test" })
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "other"; p.Name = "other" })

	dbq := svc.db.WithContext(ctx).Model(&model.Project{})
	dbq = svc.applyProjectSearch(dbq, "FUZZY")

	var count int64
	dbq.Count(&count)
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestApplyProjectSearchAdvanced_Exact(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "EXACT001" })
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "EXACT002" })

	dbq := svc.db.WithContext(ctx).Model(&model.Project{})
	dbq = svc.applyProjectSearchAdvanced(dbq, "EXACT001", true, "code")

	var count int64
	dbq.Count(&count)
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestApplyProjectSearchAdvanced_Field(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "FLD001"; p.Name = "target" })
	seedProject(t, db, "planning", func(p *model.Project) { p.Code = "target"; p.Name = "other" })

	dbq := svc.db.WithContext(ctx).Model(&model.Project{})
	dbq = svc.applyProjectSearchAdvanced(dbq, "target", false, "name")

	var count int64
	dbq.Count(&count)
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

// =============================================================================
// invalidateProjectCache (exercised via cache-enabled tests above)
// =============================================================================

func TestInvalidateProjectCache_NilCache(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	// should not panic
	svc.invalidateProjectCache(ctx)
}

func TestInvalidateProjectCache_WithCache(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	// populate cache
	svc.ListProjects(ctx, pg(1, 20))
	// create a new project → should invalidate cache
	svc.CreateProject(ctx, CreateProjectInput{
		Code: uniqueCode("INV"),
		Name: "invalidate test",
	})

	// re-list → should reflect new project
	result, err := svc.ListProjects(ctx, pg(1, 20))
	if err != nil {
		t.Fatalf("ListProjects error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2 (cache should be invalidated)", result.Total)
	}
	_ = p
}

// =============================================================================
// fillPurchaseOrderProjectNames / fillProductionOrderProjectNames /
// fillShipmentProjectNames / fillInvoiceProjectNames
// =============================================================================

func TestFillPurchaseOrderProjectNames(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	pid := p.ID
	orders := []model.PurchaseOrder{
		{ID: model.NewID(idgen.GenerateByModule("purchase_order")), PurchaseOrderNo: "PO1", ProjectID: &pid},
	}
	svc.fillPurchaseOrderProjectNames(ctx, orders)
	if orders[0].ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", orders[0].ProjectName, p.Name)
	}
}

func TestFillPurchaseOrderProjectNames_Empty(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	// should not panic
	svc.fillPurchaseOrderProjectNames(ctx, nil)
}

func TestFillProductionOrderProjectNames(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	pid := p.ID
	orders := []model.ProductionOrder{
		{ID: model.NewID(idgen.ProductionOrderID()), ProductionOrderNo: "PO1", ProjectID: &pid},
	}
	svc.fillProductionOrderProjectNames(ctx, orders)
	if orders[0].ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", orders[0].ProjectName, p.Name)
	}
}

func TestFillShipmentProjectNames(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	pid := p.ID
	shipments := []model.Shipment{
		{ID: model.NewID(idgen.GenerateByModule("shipment")), ShipmentNo: "SH1", ProjectID: &pid},
	}
	svc.fillShipmentProjectNames(ctx, shipments)
	if shipments[0].ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", shipments[0].ProjectName, p.Name)
	}
}

func TestFillInvoiceProjectNames(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	pid := p.ID
	invoices := []model.Invoice{
		{ID: model.NewID(idgen.GenerateByModule("invoice")), InvoiceNo: "INV1", ProjectID: &pid},
	}
	svc.fillInvoiceProjectNames(ctx, invoices)
	if invoices[0].ProjectName != p.Name {
		t.Errorf("ProjectName = %q, want %q", invoices[0].ProjectName, p.Name)
	}
}

func TestFillInvoiceProjectNames_Empty(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	svc.fillInvoiceProjectNames(ctx, nil)
}

// =============================================================================
// validateParentProject
// =============================================================================

func TestValidateParentProject_Empty(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	err := svc.validateParentProject(ctx, model.ID(""), model.ID(""))
	if err != nil {
		t.Errorf("empty parent should be valid: %v", err)
	}
}

func TestValidateParentProject_Self(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()
	id := model.NewID("PRJ000000001")

	err := svc.validateParentProject(ctx, id, id)
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}

func TestValidateParentProject_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	err := svc.validateParentProject(ctx, model.ID(""), model.NewID("PRJ000000000"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestValidateParentPlugin_Circular(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p1 := seedProject(t, db, "planning")
	p2 := seedProject(t, db, "planning", func(p *model.Project) {
		p.ParentProjectID = &p1.ID
	})
	// p1 → p2 → p1 would be circular
	err := svc.validateParentProject(ctx, p1.ID, p2.ID)
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput (circular)", err)
	}
}

// =============================================================================
// findByCorrelation
// =============================================================================

func TestFindByCorrelation_Batch(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")
	corr := b.CorrelationID.String()

	pid, bid, corrStr, ok := svc.findByCorrelation(ctx, corr)
	if !ok {
		t.Fatal("expected to find batch by correlation_id")
	}
	if pid != p.ID.String() {
		t.Errorf("pid = %q", pid)
	}
	if bid != b.ID.String() {
		t.Errorf("bid = %q", bid)
	}
	if corrStr != corr {
		t.Errorf("corr = %q", corrStr)
	}
}

func TestFindByCorrelation_Project(t *testing.T) {
	svc, db := newTestServiceNoCache(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	corr := p.RootCorrelationID.String()

	pid, bid, corrStr, ok := svc.findByCorrelation(ctx, corr)
	if !ok {
		t.Fatal("expected to find project by correlation_id")
	}
	if pid != p.ID.String() {
		t.Errorf("pid = %q", pid)
	}
	if bid != "" {
		t.Errorf("bid = %q, want empty", bid)
	}
	if corrStr != corr {
		t.Errorf("corr = %q", corrStr)
	}
}

func TestFindByCorrelation_NotFound(t *testing.T) {
	svc, _ := newTestServiceNoCache(t)
	ctx := context.Background()

	_, _, _, ok := svc.findByCorrelation(ctx, "nonexistent-corr-id")
	if ok {
		t.Error("expected not found")
	}
}

// =============================================================================
// NoTrace service tests (trace == nil path)
// =============================================================================

func TestCreateProject_NoTrace(t *testing.T) {
	svc, db := newTestServiceNoTrace(t)
	ctx := context.Background()

	p, err := svc.CreateProject(ctx, CreateProjectInput{
		Code: uniqueCode("NT"),
		Name: "no trace project",
	})
	if err != nil {
		t.Fatalf("CreateProject error: %v", err)
	}
	if p.ID.IsEmpty() {
		t.Error("ID should be set")
	}

	var found model.Project
	db.First(&found, "id = ?", p.ID)
	if found.Code != p.Code {
		t.Errorf("Code mismatch")
	}
}

func TestCreateBatch_NoTrace(t *testing.T) {
	svc, db := newTestServiceNoTrace(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	b, err := svc.CreateBatch(ctx, CreateBatchInput{
		ProjectID:    p.ID,
		LotNo:        uniqueCode("LOT"),
		MaterialName: "物料",
		Quantity:     10,
	})
	if err != nil {
		t.Fatalf("CreateBatch error: %v", err)
	}
	if b.ID.IsEmpty() {
		t.Error("ID should be set")
	}
}

func TestUpdateProject_NoTrace(t *testing.T) {
	svc, db := newTestServiceNoTrace(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	newName := "updated"
	_, err := svc.UpdateProject(ctx, p.ID, UpdateProjectInput{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateProject error: %v", err)
	}
}

func TestDeleteProject_NoTrace(t *testing.T) {
	svc, db := newTestServiceNoTrace(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")

	err := svc.DeleteProject(ctx, p.ID)
	if err != nil {
		t.Fatalf("DeleteProject error: %v", err)
	}
}

func TestAdvanceBatchStage_NoTrace(t *testing.T) {
	svc, db := newTestServiceNoTrace(t)
	ctx := context.Background()
	p := seedProject(t, db, "planning")
	b := seedBatch(t, db, p.ID, "active")

	_, err := svc.AdvanceBatchStage(ctx, b.ID, "production", model.NewID(idgen.ShortUUID()))
	if err != nil {
		t.Fatalf("AdvanceBatchStage error: %v", err)
	}
}

// =============================================================================
// utility helpers
// =============================================================================

func strPtr(s string) *string { return &s }
func floatPtr(f float64) *float64 { return &f }
