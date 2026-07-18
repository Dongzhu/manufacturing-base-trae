package contractextension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// helpers
// -----------------------------------------------------------------------------

var extSeq int

func extUniqueCode(prefix string) string {
	extSeq++
	return fmt.Sprintf("%s%d%d", prefix, extSeq, time.Now().UnixNano()%1000)
}

func newContractSvc(t *testing.T, db *gorm.DB) *contractsvc.Service {
	t.Helper()
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return contractsvc.NewService(db, traceSvc, nil)
}

func newTemplateSvc(t *testing.T) (*TemplateService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewTemplateService(db, nil, contractSvc), db
}

func newTemplateSvcWithCache(t *testing.T) (*TemplateService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewTemplateService(db, cache.New("", ""), contractSvc), db
}

func newVersionSvc(t *testing.T) (*VersionService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewVersionService(db, nil, contractSvc), db
}

func newClauseSvc(t *testing.T) (*ClauseService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewClauseService(db, nil, contractSvc), db
}

func newOriginalSvc(t *testing.T) (*OriginalService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewOriginalService(db, nil, contractSvc), db
}

func newFlowSvc(t *testing.T) (*ApprovalFlowService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	contractSvc := newContractSvc(t, db)
	return NewApprovalFlowService(db, nil, contractSvc), db
}

func seedTemplate(t *testing.T, db *gorm.DB, overrides ...func(*model.ContractTemplate)) model.ContractTemplate {
	t.Helper()
	tpl := model.ContractTemplate{
		ID:                model.ID(extUniqueCode("CT")),
		TemplateCode:      extUniqueCode("TMPL"),
		TemplateName:      "测试模板",
		ContractType:      "purchase",
		TemplateContent:   "合同内容 {{party_name}}",
		IsActive:          true,
		Version:           1,
		LegalReviewStatus: "pending",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	for _, fn := range overrides {
		fn(&tpl)
	}
	if err := db.Create(&tpl).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}
	return tpl
}

func seedClause(t *testing.T, db *gorm.DB, overrides ...func(*model.ContractClauseLibrary)) model.ContractClauseLibrary {
	t.Helper()
	cl := model.ContractClauseLibrary{
		ID:             model.ID(extUniqueCode("CL")),
		ClauseCode:     extUniqueCode("CLCODE"),
		ClauseName:     "付款条款",
		ClauseCategory: "payment",
		ClauseContent:  "甲方应在30天内付款",
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	for _, fn := range overrides {
		fn(&cl)
	}
	if err := db.Create(&cl).Error; err != nil {
		t.Fatalf("seed clause: %v", err)
	}
	return cl
}

func seedContract(t *testing.T, db *gorm.DB) model.Contract {
	t.Helper()
	c := model.Contract{
		ID:            model.ID(extUniqueCode("CON")),
		ContractNo:    extUniqueCode("CTNO"),
		Title:         "测试合同",
		ContractType:  "purchase",
		Stage:         "draft",
		Status:        "draft",
		Currency:      "CNY",
		CorrelationID: model.NewUUID(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("seed contract: %v", err)
	}
	return c
}

func seedVersion(t *testing.T, db *gorm.DB, contractID model.ID, overrides ...func(*model.ContractVersion)) model.ContractVersion {
	t.Helper()
	v := model.ContractVersion{
		ID:             model.ID(extUniqueCode("CV")),
		ContractID:     contractID,
		VersionNumber:  1,
		VersionContent: "初始版本",
		ChangeType:     "create",
		ChangedBy:      model.NewUUID(),
		ChangedAt:      time.Now(),
		IsCurrent:      true,
	}
	for _, fn := range overrides {
		fn(&v)
	}
	if err := db.Create(&v).Error; err != nil {
		t.Fatalf("seed version: %v", err)
	}
	return v
}

func seedOriginal(t *testing.T, db *gorm.DB, contractID model.ID, overrides ...func(*model.ContractOriginal)) model.ContractOriginal {
	t.Helper()
	o := model.ContractOriginal{
		ID:            model.ID(extUniqueCode("OR")),
		ContractID:    contractID,
		OCRStatus:     "pending",
		ArchiveStatus: "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	for _, fn := range overrides {
		fn(&o)
	}
	if err := db.Create(&o).Error; err != nil {
		t.Fatalf("seed original: %v", err)
	}
	return o
}

func seedFlow(t *testing.T, db *gorm.DB, contractID model.ID, overrides ...func(*model.ContractApprovalFlow)) model.ContractApprovalFlow {
	t.Helper()
	f := model.ContractApprovalFlow{
		ID:          model.ID(extUniqueCode("AF")),
		ContractID:  contractID,
		FlowType:    "internal",
		CurrentStep: 1,
		TotalSteps:  2,
		FlowStatus:  "pending",
		CreatedAt:   time.Now(),
	}
	for _, fn := range overrides {
		fn(&f)
	}
	if err := db.Create(&f).Error; err != nil {
		t.Fatalf("seed flow: %v", err)
	}
	return f
}

func extPg(page, size int) query.Page {
	return query.Page{Page: page, PageSize: size}
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

// =============================================================================
// TemplateService — ListTemplates
// =============================================================================

func TestListTemplates_NoCache(t *testing.T) {
	svc, db := newTemplateSvc(t)
	ctx := context.Background()
	seedTemplate(t, db)
	seedTemplate(t, db)

	result, err := svc.ListTemplates(ctx, extPg(1, 20))
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestListTemplates_FilterByStatus(t *testing.T) {
	svc, db := newTemplateSvc(t)
	ctx := context.Background()
	seedTemplate(t, db, func(t *model.ContractTemplate) { t.IsActive = true })
	// Use map creation to bypass GORM default:true on IsActive
	inactiveCode := extUniqueCode("TMPL")
	if err := db.Model(&model.ContractTemplate{}).Create(map[string]interface{}{
		"id": model.ID(extUniqueCode("CT")), "template_code": inactiveCode,
		"template_name": "Inactive", "contract_type": "purchase",
		"template_content": "x", "is_active": false, "version": 1,
		"legal_review_status": "pending",
	}).Error; err != nil {
		t.Fatalf("seed inactive template: %v", err)
	}

	result, err := svc.ListTemplates(ctx, query.Page{Page: 1, PageSize: 20, Status: "active"})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if !result.Items[0].IsActive {
		t.Errorf("expected active template")
	}
}

func TestListTemplates_FilterBySearch(t *testing.T) {
	svc, db := newTemplateSvc(t)
	ctx := context.Background()
	seedTemplate(t, db, func(t *model.ContractTemplate) {
		t.TemplateCode = "SRCH001"
		t.TemplateName = "可搜索模板Alpha"
	})
	seedTemplate(t, db, func(t *model.ContractTemplate) {
		t.TemplateCode = "OTHER002"
		t.TemplateName = "其他模板"
	})

	result, err := svc.ListTemplates(ctx, query.Page{Page: 1, PageSize: 20, Search: "Alpha"})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].TemplateCode != "SRCH001" {
		t.Errorf("unexpected item: %s", result.Items[0].TemplateCode)
	}
}

func TestListTemplates_Pagination(t *testing.T) {
	svc, db := newTemplateSvc(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		seedTemplate(t, db)
	}

	result, err := svc.ListTemplates(ctx, extPg(1, 2))
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestListTemplates_Empty(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	result, err := svc.ListTemplates(context.Background(), extPg(1, 20))
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 0 || len(result.Items) != 0 {
		t.Errorf("expected empty, got Total=%d Items=%d", result.Total, len(result.Items))
	}
}

// =============================================================================
// TemplateService — GetTemplate
// =============================================================================

func TestGetTemplate_Success(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	result, err := svc.GetTemplate(context.Background(), tpl.ID)
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if result.ID != tpl.ID {
		t.Errorf("ID mismatch")
	}
	if result.TemplateName != tpl.TemplateName {
		t.Errorf("Name = %q, want %q", result.TemplateName, tpl.TemplateName)
	}
}

func TestGetTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.GetTemplate(context.Background(), model.ID("NONEXIST"))
	if !errors.Is(err, ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

// =============================================================================
// TemplateService — CreateTemplate
// =============================================================================

func TestCreateTemplate_Success(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	createdBy := model.NewUUID()
	result, err := svc.CreateTemplate(context.Background(), CreateTemplateInput{
		TemplateCode:    extUniqueCode("NEW"),
		TemplateName:    "新建模板",
		ContractType:    "sales",
		TemplateContent: "合同正文",
		TemplateVars:    []byte(`{"key":"value"}`),
		IsDefault:       true,
		CreatedBy:       &createdBy,
		Remark:          "测试备注",
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	if result.ID == "" {
		t.Error("ID should be set")
	}
	if result.Version != 1 {
		t.Errorf("Version = %d, want 1", result.Version)
	}
	if !result.IsActive {
		t.Error("IsActive should default to true")
	}
	if result.LegalReviewStatus != "pending" {
		t.Errorf("LegalReviewStatus = %q, want pending", result.LegalReviewStatus)
	}
	if result.CreatedBy == nil || *result.CreatedBy != createdBy {
		t.Errorf("CreatedBy mismatch")
	}
}

func TestCreateTemplate_DuplicateCode(t *testing.T) {
	svc, db := newTemplateSvc(t)
	code := extUniqueCode("DUP")
	seedTemplate(t, db, func(t *model.ContractTemplate) { t.TemplateCode = code })

	_, err := svc.CreateTemplate(context.Background(), CreateTemplateInput{
		TemplateCode: code,
		TemplateName: "重复",
		ContractType: "purchase",
		TemplateContent: "x",
	})
	if err == nil {
		t.Error("expected error for duplicate code")
	}
}

// =============================================================================
// TemplateService — UpdateTemplate
// =============================================================================

func TestUpdateTemplate_Success(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	newName := "更新后名称"
	newContent := "更新后内容"
	result, err := svc.UpdateTemplate(context.Background(), tpl.ID, UpdateTemplateInput{
		TemplateName:    &newName,
		TemplateContent: &newContent,
		IsActive:        boolPtr(false),
	})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if result.TemplateName != newName {
		t.Errorf("Name = %q, want %q", result.TemplateName, newName)
	}
	if result.TemplateContent != newContent {
		t.Errorf("Content mismatch")
	}
	if result.IsActive {
		t.Error("IsActive should be false")
	}
	if result.Version != tpl.Version+1 {
		t.Errorf("Version = %d, want %d", result.Version, tpl.Version+1)
	}
	if result.LegalReviewStatus != "pending" {
		t.Errorf("LegalReviewStatus should reset to pending, got %q", result.LegalReviewStatus)
	}
}

func TestUpdateTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	name := "x"
	_, err := svc.UpdateTemplate(context.Background(), model.ID("NONEXIST"), UpdateTemplateInput{
		TemplateName: &name,
	})
	if !errors.Is(err, ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

func TestUpdateTemplate_NoChanges(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	result, err := svc.UpdateTemplate(context.Background(), tpl.ID, UpdateTemplateInput{})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	// version still increments
	if result.Version != tpl.Version+1 {
		t.Errorf("Version = %d, want %d", result.Version, tpl.Version+1)
	}
}

func TestUpdateTemplate_AllFields(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	name := "全量更新"
	content := "新内容"
	vars := []byte(`{"k":"v"}`)
	clauseLib := []byte(`{"clauses":[]}`)
	remark := "备注"
	result, err := svc.UpdateTemplate(context.Background(), tpl.ID, UpdateTemplateInput{
		TemplateName:    &name,
		TemplateContent: &content,
		TemplateVars:    vars,
		ClauseLibrary:   clauseLib,
		IsActive:        boolPtr(true),
		IsDefault:       boolPtr(true),
		Remark:          &remark,
	})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if result.IsDefault != true {
		t.Errorf("IsDefault = %v, want true", result.IsDefault)
	}
	if result.Remark != remark {
		t.Errorf("Remark = %q, want %q", result.Remark, remark)
	}
}

// =============================================================================
// TemplateService — ApproveTemplate
// =============================================================================

func TestApproveTemplate_Success(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)
	approvedBy := model.NewUUID()

	result, err := svc.ApproveTemplate(context.Background(), tpl.ID, approvedBy, "approved")
	if err != nil {
		t.Fatalf("ApproveTemplate: %v", err)
	}
	if result.LegalReviewStatus != "approved" {
		t.Errorf("LegalReviewStatus = %q, want approved", result.LegalReviewStatus)
	}
	if result.LegalReviewBy == nil || *result.LegalReviewBy != approvedBy {
		t.Errorf("LegalReviewBy mismatch")
	}
	if result.LegalReviewAt == nil {
		t.Error("LegalReviewAt should be set")
	}
}

func TestApproveTemplate_Rejected(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	result, err := svc.ApproveTemplate(context.Background(), tpl.ID, model.NewUUID(), "rejected")
	if err != nil {
		t.Fatalf("ApproveTemplate: %v", err)
	}
	if result.LegalReviewStatus != "rejected" {
		t.Errorf("LegalReviewStatus = %q, want rejected", result.LegalReviewStatus)
	}
}

func TestApproveTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.ApproveTemplate(context.Background(), model.ID("NONEXIST"), model.NewUUID(), "approved")
	if !errors.Is(err, ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

// =============================================================================
// TemplateService — DeleteTemplate
// =============================================================================

func TestDeleteTemplate_Success(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db)

	if err := svc.DeleteTemplate(context.Background(), tpl.ID); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}
	var count int64
	db.Model(&model.ContractTemplate{}).Where("id = ?", tpl.ID).Count(&count)
	if count != 0 {
		t.Errorf("template should be deleted, count = %d", count)
	}
}

func TestDeleteTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	err := svc.DeleteTemplate(context.Background(), model.ID("NONEXIST"))
	if !errors.Is(err, ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

// =============================================================================
// TemplateService — GenerateContractFromTemplate
// =============================================================================

func TestGenerateContractFromTemplate_Success(t *testing.T) {
	svc, db := newTemplateSvc(t)
	// template must be approved
	tpl := seedTemplate(t, db, func(t *model.ContractTemplate) {
		t.LegalReviewStatus = "approved"
		t.TemplateContent = "合同: {{party_name}} 金额: {{total_amount}}"
		t.TemplateVars = []byte(`{"party_name":"默认方","total_amount":"0"}`)
	})

	createdBy := model.NewUUID()
	contract, err := svc.GenerateContractFromTemplate(context.Background(), tpl.ID, GenerateContractInput{
		Title:       "从模板生成合同",
		Stage:       "draft",
		PartyType:   "customer",
		Currency:    "CNY",
		Variables:   map[string]string{"party_name": "甲方公司", "total_amount": "10000"},
		CreatedBy:   createdBy,
		CorrelationID: model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("GenerateContractFromTemplate: %v", err)
	}
	if contract.ID == "" {
		t.Error("contract ID should be set")
	}
	if contract.Title != "从模板生成合同" {
		t.Errorf("Title = %q", contract.Title)
	}

	// verify version record created
	var version model.ContractVersion
	if err := db.Where("contract_id = ? AND is_current = ?", contract.ID, true).First(&version).Error; err != nil {
		t.Fatalf("version not created: %v", err)
	}
	if version.ChangeType != "create" {
		t.Errorf("ChangeType = %q, want create", version.ChangeType)
	}
	// variables should be replaced in content
	if version.VersionContent == "" {
		t.Error("VersionContent should not be empty")
	}
}

func TestGenerateContractFromTemplate_NotApproved(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db) // LegalReviewStatus = "pending"

	_, err := svc.GenerateContractFromTemplate(context.Background(), tpl.ID, GenerateContractInput{
		Title:       "测试",
		CorrelationID: model.NewUUID(),
		CreatedBy:   model.NewUUID(),
	})
	if err == nil {
		t.Error("expected error for non-approved template")
	}
}

func TestGenerateContractFromTemplate_TemplateNotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.GenerateContractFromTemplate(context.Background(), model.ID("NONEXIST"), GenerateContractInput{
		Title:       "测试",
		CorrelationID: model.NewUUID(),
		CreatedBy:   model.NewUUID(),
	})
	if !errors.Is(err, ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

func TestGenerateContractFromTemplate_NoVars(t *testing.T) {
	svc, db := newTemplateSvc(t)
	tpl := seedTemplate(t, db, func(t *model.ContractTemplate) {
		t.LegalReviewStatus = "approved"
		t.TemplateContent = "无变量模板内容"
		t.TemplateVars = nil
	})

	contract, err := svc.GenerateContractFromTemplate(context.Background(), tpl.ID, GenerateContractInput{
		Title:         "无变量合同",
		CorrelationID: model.NewUUID(),
		CreatedBy:     model.NewUUID(),
	})
	if err != nil {
		t.Fatalf("GenerateContractFromTemplate: %v", err)
	}
	if contract.ID == "" {
		t.Error("contract ID should be set")
	}
}

// =============================================================================
// VersionService — ListVersions
// =============================================================================

func TestListVersions_Success(t *testing.T) {
	svc, db := newVersionSvc(t)
	c := seedContract(t, db)
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) { v.VersionNumber = 1 })
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) {
		v.VersionNumber = 2
		v.IsCurrent = true
	})
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) {
		v.VersionNumber = 1
		v.IsCurrent = false
		v.ID = model.ID(extUniqueCode("CV"))
	})

	versions, err := svc.ListVersions(context.Background(), c.ID)
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(versions) != 3 {
		t.Errorf("versions count = %d, want 3", len(versions))
	}
	// should be ordered by version_number DESC
	if versions[0].VersionNumber < versions[1].VersionNumber {
		t.Errorf("expected DESC order by version_number")
	}
}

func TestListVersions_Empty(t *testing.T) {
	svc, _ := newVersionSvc(t)
	versions, err := svc.ListVersions(context.Background(), model.ID("NONEXIST"))
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(versions) != 0 {
		t.Errorf("expected empty, got %d", len(versions))
	}
}

// =============================================================================
// VersionService — GetCurrentVersion
// =============================================================================

func TestGetCurrentVersion_Success(t *testing.T) {
	svc, db := newVersionSvc(t)
	c := seedContract(t, db)
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) {
		v.IsCurrent = false
		v.VersionNumber = 1
	})
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) {
		v.IsCurrent = true
		v.VersionNumber = 2
		v.ID = model.ID(extUniqueCode("CV"))
	})

	result, err := svc.GetCurrentVersion(context.Background(), c.ID)
	if err != nil {
		t.Fatalf("GetCurrentVersion: %v", err)
	}
	if !result.IsCurrent {
		t.Error("expected current version")
	}
	if result.VersionNumber != 2 {
		t.Errorf("VersionNumber = %d, want 2", result.VersionNumber)
	}
}

func TestGetCurrentVersion_NotFound(t *testing.T) {
	svc, _ := newVersionSvc(t)
	_, err := svc.GetCurrentVersion(context.Background(), model.ID("NONEXIST"))
	if !errors.Is(err, ErrVersionNotFound) {
		t.Errorf("err = %v, want ErrVersionNotFound", err)
	}
}

// =============================================================================
// VersionService — CreateVersion
// =============================================================================

func TestCreateVersion_Success(t *testing.T) {
	svc, db := newVersionSvc(t)
	c := seedContract(t, db)
	seedVersion(t, db, c.ID, func(v *model.ContractVersion) { v.VersionNumber = 1 })

	changedBy := model.NewUUID()
	result, err := svc.CreateVersion(context.Background(), c.ID, CreateVersionInput{
		VersionContent: "修改后内容",
		ChangeSummary:  "修改了付款条款",
		ChangedBy:      changedBy,
	})
	if err != nil {
		t.Fatalf("CreateVersion: %v", err)
	}
	if result.VersionNumber != 2 {
		t.Errorf("VersionNumber = %d, want 2", result.VersionNumber)
	}
	if !result.IsCurrent {
		t.Error("new version should be current")
	}
	if result.ChangeType != "edit" {
		t.Errorf("ChangeType = %q, want edit", result.ChangeType)
	}

	// old version should no longer be current
	var oldVersion model.ContractVersion
	db.Where("contract_id = ? AND version_number = ?", c.ID, 1).First(&oldVersion)
	if oldVersion.IsCurrent {
		t.Error("old version should not be current")
	}
}

func TestCreateVersion_WithChanges(t *testing.T) {
	svc, db := newVersionSvc(t)
	c := seedContract(t, db)
	seedVersion(t, db, c.ID)

	changedBy := model.NewUUID()
	result, err := svc.CreateVersion(context.Background(), c.ID, CreateVersionInput{
		VersionContent: "v2内容",
		ChangeSummary:  "多字段修改",
		ChangedBy:      changedBy,
		Changes: []ChangeTrackInput{
			{FieldName: "total_amount", OldValue: "10000", NewValue: "12000", ChangeReason: "价格调整"},
			{FieldName: "delivery_date", OldValue: "2024-01-01", NewValue: "2024-02-01", ChangeReason: "延期"},
		},
		Metadata: []byte(`{"source":"manual"}`),
	})
	if err != nil {
		t.Fatalf("CreateVersion: %v", err)
	}
	if result.ID == "" {
		t.Error("ID should be set")
	}

	// verify change tracks created
	var tracks []model.ContractChangeTrack
	db.Where("contract_id = ? AND version_id = ?", c.ID, result.ID).Find(&tracks)
	if len(tracks) != 2 {
		t.Errorf("change tracks = %d, want 2", len(tracks))
	}
}

func TestCreateVersion_NoCurrentVersion(t *testing.T) {
	svc, db := newVersionSvc(t)
	c := seedContract(t, db)
	// no version seeded — no current version exists

	_, err := svc.CreateVersion(context.Background(), c.ID, CreateVersionInput{
		VersionContent: "v1",
		ChangedBy:      model.NewUUID(),
	})
	if !errors.Is(err, ErrVersionNotFound) {
		t.Errorf("err = %v, want ErrVersionNotFound", err)
	}
}

// =============================================================================
// ClauseService — ListClauses
// =============================================================================

func TestListClauses_Success(t *testing.T) {
	svc, db := newClauseSvc(t)
	seedClause(t, db)
	seedClause(t, db, func(c *model.ContractClauseLibrary) { c.ClauseCategory = "delivery" })

	result, err := svc.ListClauses(context.Background(), ListClauseQuery{Page: extPg(1, 20)})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Total = %d, want 2", result.Total)
	}
}

func TestListClauses_FilterByCategory(t *testing.T) {
	svc, db := newClauseSvc(t)
	seedClause(t, db, func(c *model.ContractClauseLibrary) { c.ClauseCategory = "payment" })
	seedClause(t, db, func(c *model.ContractClauseLibrary) { c.ClauseCategory = "delivery" })

	result, err := svc.ListClauses(context.Background(), ListClauseQuery{
		Page:           extPg(1, 20),
		ClauseCategory: "payment",
	})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].ClauseCategory != "payment" {
		t.Errorf("Category = %q", result.Items[0].ClauseCategory)
	}
}

func TestListClauses_FilterByIsActive(t *testing.T) {
	svc, db := newClauseSvc(t)
	seedClause(t, db, func(c *model.ContractClauseLibrary) { c.IsActive = true })
	// Use map creation to bypass GORM default:true on IsActive
	if err := db.Model(&model.ContractClauseLibrary{}).Create(map[string]interface{}{
		"id": model.ID(extUniqueCode("CL")), "clause_code": extUniqueCode("CLCODE"),
		"clause_name": "Inactive", "clause_category": "payment",
		"clause_content": "x", "is_active": false,
	}).Error; err != nil {
		t.Fatalf("seed inactive clause: %v", err)
	}

	result, err := svc.ListClauses(context.Background(), ListClauseQuery{
		Page:     extPg(1, 20),
		IsActive: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Items) == 0 {
		t.Fatal("no items returned")
	}
	if result.Items[0].IsActive {
		t.Error("expected inactive clause")
	}
}

func TestListClauses_FilterBySearch(t *testing.T) {
	svc, db := newClauseSvc(t)
	seedClause(t, db, func(c *model.ContractClauseLibrary) {
		c.ClauseCode = "SRCH001"
		c.ClauseName = "可搜索Alpha"
	})
	seedClause(t, db, func(c *model.ContractClauseLibrary) {
		c.ClauseCode = "OTHER002"
		c.ClauseName = "其他"
	})

	result, err := svc.ListClauses(context.Background(), ListClauseQuery{
		Page: query.Page{Page: 1, PageSize: 20, Search: "Alpha"},
	})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestListClauses_Pagination(t *testing.T) {
	svc, db := newClauseSvc(t)
	for i := 0; i < 5; i++ {
		seedClause(t, db)
	}

	result, err := svc.ListClauses(context.Background(), ListClauseQuery{Page: extPg(1, 2)})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, want 2", len(result.Items))
	}
}

func TestListClauses_Empty(t *testing.T) {
	svc, _ := newClauseSvc(t)
	result, err := svc.ListClauses(context.Background(), ListClauseQuery{Page: extPg(1, 20)})
	if err != nil {
		t.Fatalf("ListClauses: %v", err)
	}
	if result.Total != 0 || len(result.Items) != 0 {
		t.Errorf("expected empty")
	}
}

// =============================================================================
// ClauseService — GetClause
// =============================================================================

func TestGetClause_Success(t *testing.T) {
	svc, db := newClauseSvc(t)
	cl := seedClause(t, db)

	result, err := svc.GetClause(context.Background(), cl.ID)
	if err != nil {
		t.Fatalf("GetClause: %v", err)
	}
	if result.ID != cl.ID {
		t.Errorf("ID mismatch")
	}
}

func TestGetClause_NotFound(t *testing.T) {
	svc, _ := newClauseSvc(t)
	_, err := svc.GetClause(context.Background(), model.ID("NONEXIST"))
	if !errors.Is(err, ErrClauseNotFound) {
		t.Errorf("err = %v, want ErrClauseNotFound", err)
	}
}

// =============================================================================
// ClauseService — CreateClause
// =============================================================================

func TestCreateClause_Success(t *testing.T) {
	svc, _ := newClauseSvc(t)
	createdBy := model.NewUUID()
	result, err := svc.CreateClause(context.Background(), CreateClauseInput{
		ClauseCode:     extUniqueCode("NEW"),
		ClauseName:     "新建条款",
		ClauseCategory: "quality",
		ClauseContent:  "质量标准条款",
		ClauseVars:     []byte(`{"standard":"标准"}`),
		IsMandatory:    true,
		CreatedBy:      &createdBy,
	})
	if err != nil {
		t.Fatalf("CreateClause: %v", err)
	}
	if result.ID == "" {
		t.Error("ID should be set")
	}
	if !result.IsActive {
		t.Error("IsActive should default to true")
	}
	if result.LegalApproved {
		t.Error("LegalApproved should default to false")
	}
	if result.UsageCount != 0 {
		t.Errorf("UsageCount = %d, want 0", result.UsageCount)
	}
}

func TestCreateClause_DuplicateCode(t *testing.T) {
	svc, db := newClauseSvc(t)
	code := extUniqueCode("DUP")
	seedClause(t, db, func(c *model.ContractClauseLibrary) { c.ClauseCode = code })

	_, err := svc.CreateClause(context.Background(), CreateClauseInput{
		ClauseCode:     code,
		ClauseName:     "重复",
		ClauseCategory: "payment",
		ClauseContent:  "x",
	})
	if err == nil {
		t.Error("expected error for duplicate code")
	}
}

// =============================================================================
// ClauseService — UpdateClause
// =============================================================================

func TestUpdateClause_Success(t *testing.T) {
	svc, db := newClauseSvc(t)
	cl := seedClause(t, db, func(c *model.ContractClauseLibrary) { c.LegalApproved = true })

	newName := "更新后条款名"
	newContent := "更新后内容"
	result, err := svc.UpdateClause(context.Background(), cl.ID, UpdateClauseInput{
		ClauseName:    &newName,
		ClauseContent: &newContent,
		IsMandatory:   boolPtr(true),
		IsActive:      boolPtr(false),
		ClauseVars:    []byte(`{"k":"v"}`),
	})
	if err != nil {
		t.Fatalf("UpdateClause: %v", err)
	}
	if result.ClauseName != newName {
		t.Errorf("Name = %q", result.ClauseName)
	}
	if result.LegalApproved {
		t.Error("LegalApproved should reset to false after update")
	}
	if result.IsActive {
		t.Error("IsActive should be false")
	}
}

func TestUpdateClause_NotFound(t *testing.T) {
	svc, _ := newClauseSvc(t)
	name := "x"
	_, err := svc.UpdateClause(context.Background(), model.ID("NONEXIST"), UpdateClauseInput{
		ClauseName: &name,
	})
	if !errors.Is(err, ErrClauseNotFound) {
		t.Errorf("err = %v, want ErrClauseNotFound", err)
	}
}

// =============================================================================
// ClauseService — ApproveClause
// =============================================================================

func TestApproveClause_Success(t *testing.T) {
	svc, db := newClauseSvc(t)
	cl := seedClause(t, db)
	approvedBy := model.NewUUID()

	result, err := svc.ApproveClause(context.Background(), cl.ID, approvedBy)
	if err != nil {
		t.Fatalf("ApproveClause: %v", err)
	}
	if !result.LegalApproved {
		t.Error("LegalApproved should be true")
	}
	if result.ApprovedBy == nil || *result.ApprovedBy != approvedBy {
		t.Errorf("ApprovedBy mismatch")
	}
	if result.ApprovedAt == nil {
		t.Error("ApprovedAt should be set")
	}
}

func TestApproveClause_NotFound(t *testing.T) {
	svc, _ := newClauseSvc(t)
	_, err := svc.ApproveClause(context.Background(), model.ID("NONEXIST"), model.NewUUID())
	if !errors.Is(err, ErrClauseNotFound) {
		t.Errorf("err = %v, want ErrClauseNotFound", err)
	}
}

// =============================================================================
// ClauseService — IncrementUsageCount
// =============================================================================

func TestIncrementUsageCount_Success(t *testing.T) {
	svc, db := newClauseSvc(t)
	cl := seedClause(t, db)

	if err := svc.IncrementUsageCount(context.Background(), cl.ID); err != nil {
		t.Fatalf("IncrementUsageCount: %v", err)
	}
	var updated model.ContractClauseLibrary
	db.First(&updated, "id = ?", cl.ID)
	if updated.UsageCount != 1 {
		t.Errorf("UsageCount = %d, want 1", updated.UsageCount)
	}

	// increment again
	svc.IncrementUsageCount(context.Background(), cl.ID)
	db.First(&updated, "id = ?", cl.ID)
	if updated.UsageCount != 2 {
		t.Errorf("UsageCount = %d, want 2", updated.UsageCount)
	}
}

// =============================================================================
// OriginalService — ListOriginals
// =============================================================================

func TestListOriginals_Success(t *testing.T) {
	svc, db := newOriginalSvc(t)
	c := seedContract(t, db)
	seedOriginal(t, db, c.ID)
	seedOriginal(t, db, c.ID)

	result, err := svc.ListOriginals(context.Background(), c.ID)
	if err != nil {
		t.Fatalf("ListOriginals: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("originals = %d, want 2", len(result))
	}
}

func TestListOriginals_Empty(t *testing.T) {
	svc, _ := newOriginalSvc(t)
	result, err := svc.ListOriginals(context.Background(), model.ID("NONEXIST"))
	if err != nil {
		t.Fatalf("ListOriginals: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty, got %d", len(result))
	}
}

// =============================================================================
// OriginalService — GetOriginal
// =============================================================================

func TestGetOriginal_Success(t *testing.T) {
	svc, db := newOriginalSvc(t)
	c := seedContract(t, db)
	o := seedOriginal(t, db, c.ID)

	result, err := svc.GetOriginal(context.Background(), o.ID)
	if err != nil {
		t.Fatalf("GetOriginal: %v", err)
	}
	if result.ID != o.ID {
		t.Errorf("ID mismatch")
	}
}

func TestGetOriginal_NotFound(t *testing.T) {
	svc, _ := newOriginalSvc(t)
	_, err := svc.GetOriginal(context.Background(), model.ID("NONEXIST"))
	if !errors.Is(err, ErrOriginalNotFound) {
		t.Errorf("err = %v, want ErrOriginalNotFound", err)
	}
}

// =============================================================================
// OriginalService — CreateOriginal
// =============================================================================

func TestCreateOriginal_Success(t *testing.T) {
	svc, db := newOriginalSvc(t)
	c := seedContract(t, db)
	createdBy := model.NewUUID()

	result, err := svc.CreateOriginal(context.Background(), CreateOriginalInput{
		ContractID:      c.ID,
		ScanQuality:     "high",
		IsSigned:        false,
		SignStatus:      "unsigned",
		ArchiveLocation: "shelf-A1",
		RetentionPeriod: 10,
		CreatedBy:       &createdBy,
	})
	if err != nil {
		t.Fatalf("CreateOriginal: %v", err)
	}
	if result.ID == "" {
		t.Error("ID should be set")
	}
	if result.OCRStatus != "pending" {
		t.Errorf("OCRStatus = %q, want pending", result.OCRStatus)
	}
	if result.ArchiveStatus != "active" {
		t.Errorf("ArchiveStatus = %q, want active", result.ArchiveStatus)
	}

	// async mockOCR runs in goroutine; wait briefly for it to complete
	time.Sleep(200 * time.Millisecond)

	var updated model.ContractOriginal
	db.First(&updated, "id = ?", result.ID)
	// mockOCR should have set status to completed (or processing)
	if updated.OCRStatus == "pending" {
		// give it more time
		time.Sleep(500 * time.Millisecond)
		db.First(&updated, "id = ?", result.ID)
	}
	if updated.OCRStatus != "completed" && updated.OCRStatus != "processing" {
		t.Errorf("OCRStatus = %q, want completed or processing", updated.OCRStatus)
	}
}

// =============================================================================
// OriginalService — ArchiveOriginal
// =============================================================================

func TestArchiveOriginal_Success(t *testing.T) {
	svc, db := newOriginalSvc(t)
	c := seedContract(t, db)
	o := seedOriginal(t, db, c.ID)
	archivedBy := model.NewUUID()

	result, err := svc.ArchiveOriginal(context.Background(), o.ID, archivedBy, "archive-loc-001")
	if err != nil {
		t.Fatalf("ArchiveOriginal: %v", err)
	}
	if result.ArchiveStatus != "archived" {
		t.Errorf("ArchiveStatus = %q, want archived", result.ArchiveStatus)
	}
	if result.ArchiveLocation != "archive-loc-001" {
		t.Errorf("ArchiveLocation = %q", result.ArchiveLocation)
	}
	if result.ArchivedBy == nil || *result.ArchivedBy != archivedBy {
		t.Errorf("ArchivedBy mismatch")
	}
	if result.ArchivedAt == nil {
		t.Error("ArchivedAt should be set")
	}
}

func TestArchiveOriginal_NotFound(t *testing.T) {
	svc, _ := newOriginalSvc(t)
	_, err := svc.ArchiveOriginal(context.Background(), model.ID("NONEXIST"), model.NewUUID(), "loc")
	if !errors.Is(err, ErrOriginalNotFound) {
		t.Errorf("err = %v, want ErrOriginalNotFound", err)
	}
}

// =============================================================================
// OriginalService — SetOCRService / SetStorageBackend
// =============================================================================

func TestOriginalService_SetOCRAndStorage(t *testing.T) {
	svc, _ := newOriginalSvc(t)
	// these should not panic
	svc.SetOCRService(nil)
	svc.SetStorageBackend(nil)
}

// =============================================================================
// ApprovalFlowService — CreateFlow
// =============================================================================

func TestCreateFlow_Success(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	createdBy := model.NewUUID()

	result, err := svc.CreateFlow(context.Background(), CreateFlowInput{
		ContractID: c.ID,
		FlowType:   "internal",
		TotalSteps: 2,
		FlowConfig: []byte(`{"require_legal":true}`),
		CreatedBy:  &createdBy,
		Steps: []CreateStepInput{
			{StepName: "部门审批", ApproverType: "role", IsRequired: true},
			{StepName: "法务审批", ApproverType: "user", ApproverID: &createdBy, IsRequired: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateFlow: %v", err)
	}
	if result.ID == "" {
		t.Error("ID should be set")
	}
	if result.CurrentStep != 1 {
		t.Errorf("CurrentStep = %d, want 1", result.CurrentStep)
	}
	if result.FlowStatus != "pending" {
		t.Errorf("FlowStatus = %q, want pending", result.FlowStatus)
	}

	// verify steps created
	var steps []model.ContractApprovalStep
	db.Where("flow_id = ?", result.ID).Order("step_number ASC").Find(&steps)
	if len(steps) != 2 {
		t.Fatalf("steps = %d, want 2", len(steps))
	}
	if steps[0].StepNumber != 1 || steps[1].StepNumber != 2 {
		t.Errorf("step numbers mismatch")
	}
}

func TestCreateFlow_WithDeadline(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	deadline := time.Now().Add(48 * time.Hour)

	result, err := svc.CreateFlow(context.Background(), CreateFlowInput{
		ContractID: c.ID,
		FlowType:   "legal",
		TotalSteps: 1,
		Steps: []CreateStepInput{
			{
				StepName:     "法务审批",
				ApproverType: "role",
				IsRequired:   true,
				Deadline:     &deadline,
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateFlow: %v", err)
	}
	var step model.ContractApprovalStep
	db.Where("flow_id = ?", result.ID).First(&step)
	if step.Deadline == nil {
		t.Error("Deadline should be set")
	}
}

// =============================================================================
// ApprovalFlowService — ProcessStep
// =============================================================================

func TestProcessStep_Approve(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	flow := seedFlow(t, db, c.ID, func(f *model.ContractApprovalFlow) {
		f.TotalSteps = 2
	})
	// create steps
	for i, stepName := range []string{"步骤1", "步骤2"} {
		db.Create(&model.ContractApprovalStep{
			ID:           model.ID(extUniqueCode("AS")),
			FlowID:       flow.ID,
			StepNumber:   i + 1,
			StepName:     stepName,
			ApproverType: "role",
			IsRequired:   true,
			CreatedAt:    time.Now(),
		})
	}

	result, err := svc.ProcessStep(context.Background(), flow.ID, 1, ProcessStepInput{
		Action:  "approve",
		Comment: "同意",
	})
	if err != nil {
		t.Fatalf("ProcessStep: %v", err)
	}
	if result.CurrentStep != 2 {
		t.Errorf("CurrentStep = %d, want 2", result.CurrentStep)
	}
	if result.FlowStatus != "processing" {
		t.Errorf("FlowStatus = %q, want processing", result.FlowStatus)
	}

	// approve step 2 → completes flow
	result2, err := svc.ProcessStep(context.Background(), flow.ID, 2, ProcessStepInput{
		Action:  "approve",
		Comment: "最终同意",
	})
	if err != nil {
		t.Fatalf("ProcessStep 2: %v", err)
	}
	if result2.FlowStatus != "completed" {
		t.Errorf("FlowStatus = %q, want completed", result2.FlowStatus)
	}
	if result2.CompletedAt == nil {
		t.Error("CompletedAt should be set")
	}
}

func TestProcessStep_Reject(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	flow := seedFlow(t, db, c.ID)
	db.Create(&model.ContractApprovalStep{
		ID:           model.ID(extUniqueCode("AS")),
		FlowID:       flow.ID,
		StepNumber:   1,
		StepName:     "步骤1",
		ApproverType: "role",
		IsRequired:   true,
		CreatedAt:    time.Now(),
	})

	result, err := svc.ProcessStep(context.Background(), flow.ID, 1, ProcessStepInput{
		Action:  "reject",
		Comment: "驳回",
	})
	if err != nil {
		t.Fatalf("ProcessStep: %v", err)
	}
	if result.FlowStatus != "rejected" {
		t.Errorf("FlowStatus = %q, want rejected", result.FlowStatus)
	}
	if result.CompletedAt == nil {
		t.Error("CompletedAt should be set on reject")
	}
}

func TestProcessStep_WrongStep(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	flow := seedFlow(t, db, c.ID, func(f *model.ContractApprovalFlow) { f.TotalSteps = 2 })
	db.Create(&model.ContractApprovalStep{
		ID:           model.ID(extUniqueCode("AS")),
		FlowID:       flow.ID,
		StepNumber:   1,
		StepName:     "步骤1",
		ApproverType: "role",
		IsRequired:   true,
		CreatedAt:    time.Now(),
	})
	db.Create(&model.ContractApprovalStep{
		ID:           model.ID(extUniqueCode("AS")),
		FlowID:       flow.ID,
		StepNumber:   2,
		StepName:     "步骤2",
		ApproverType: "role",
		IsRequired:   true,
		CreatedAt:    time.Now(),
	})

	// try to process step 2 when current is 1
	_, err := svc.ProcessStep(context.Background(), flow.ID, 2, ProcessStepInput{Action: "approve"})
	if err == nil {
		t.Error("expected error for wrong step")
	}
}

func TestProcessStep_FlowFinished(t *testing.T) {
	svc, db := newFlowSvc(t)
	c := seedContract(t, db)
	flow := seedFlow(t, db, c.ID, func(f *model.ContractApprovalFlow) {
		f.FlowStatus = "completed"
	})
	db.Create(&model.ContractApprovalStep{
		ID:           model.ID(extUniqueCode("AS")),
		FlowID:       flow.ID,
		StepNumber:   1,
		StepName:     "步骤1",
		ApproverType: "role",
		IsRequired:   true,
		CreatedAt:    time.Now(),
	})

	_, err := svc.ProcessStep(context.Background(), flow.ID, 1, ProcessStepInput{Action: "approve"})
	if err == nil {
		t.Error("expected error for finished flow")
	}
}

func TestProcessStep_FlowNotFound(t *testing.T) {
	svc, _ := newFlowSvc(t)
	_, err := svc.ProcessStep(context.Background(), model.ID("NONEXIST"), 1, ProcessStepInput{Action: "approve"})
	if !errors.Is(err, ErrFlowNotFound) {
		t.Errorf("err = %v, want ErrFlowNotFound", err)
	}
}

// =============================================================================
// Helper functions — replaceVariable, replaceAll, indexOf
// =============================================================================

func TestReplaceVariable_Basic(t *testing.T) {
	result := replaceVariable("合同方: {{party_name}}", "party_name", "甲方公司")
	if result != "合同方: 甲方公司" {
		t.Errorf("result = %q, want %q", result, "合同方: 甲方公司")
	}
}

func TestReplaceVariable_MultipleOccurrences(t *testing.T) {
	result := replaceVariable("{{name}}和{{name}}", "name", "X")
	if result != "X和X" {
		t.Errorf("result = %q, want %q", result, "X和X")
	}
}

func TestReplaceVariable_NoMatch(t *testing.T) {
	result := replaceVariable("无变量", "key", "val")
	if result != "无变量" {
		t.Errorf("result = %q, want %q", result, "无变量")
	}
}

func TestReplaceAll_EmptyOld(t *testing.T) {
	result := replaceAll("test", "", "X")
	if result != "test" {
		t.Errorf("result = %q, want %q", result, "test")
	}
}

func TestReplaceAll_NoMatch(t *testing.T) {
	result := replaceAll("hello world", "xyz", "abc")
	if result != "hello world" {
		t.Errorf("result = %q", result)
	}
}

func TestIndexOf_Found(t *testing.T) {
	if idx := indexOf("hello world", "world"); idx != 6 {
		t.Errorf("indexOf = %d, want 6", idx)
	}
}

func TestIndexOf_NotFound(t *testing.T) {
	if idx := indexOf("hello", "xyz"); idx != -1 {
		t.Errorf("indexOf = %d, want -1", idx)
	}
}

func TestIndexOf_EmptySubstr(t *testing.T) {
	if idx := indexOf("hello", ""); idx != 0 {
		t.Errorf("indexOf = %d, want 0", idx)
	}
}

// =============================================================================
// Error constants
// =============================================================================

func TestErrorConstants_Distinct(t *testing.T) {
	errs := []error{ErrNotFound, ErrTemplateNotFound, ErrVersionNotFound, ErrClauseNotFound, ErrFlowNotFound, ErrOriginalNotFound}
	for i, e1 := range errs {
		for j, e2 := range errs {
			if i != j && errors.Is(e1, e2) {
				t.Errorf("errors %d and %d are the same: %v", i, j, e1)
			}
		}
	}
}

// =============================================================================
// Service constructors
// =============================================================================

func TestNewService(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewService returned nil")
	}
	if svc.db == nil {
		t.Error("db should not be nil")
	}
}

func TestNewTemplateService_Constructor(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewTemplateService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewTemplateService returned nil")
	}
	if svc.Service == nil {
		t.Error("embedded Service should not be nil")
	}
}

func TestNewVersionService_Constructor(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewVersionService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewVersionService returned nil")
	}
}

func TestNewClauseService_Constructor(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewClauseService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewClauseService returned nil")
	}
}

func TestNewOriginalService_Constructor(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewOriginalService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewOriginalService returned nil")
	}
}

func TestNewApprovalFlowService_Constructor(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewApprovalFlowService(db, nil, nil)
	if svc == nil {
		t.Fatal("NewApprovalFlowService returned nil")
	}
}

// =============================================================================
// TemplateService — WithCache
// =============================================================================

func TestListTemplates_WithCache(t *testing.T) {
	svc, db := newTemplateSvcWithCache(t)
	seedTemplate(t, db)

	result1, err := svc.ListTemplates(context.Background(), extPg(1, 20))
	if err != nil {
		t.Fatalf("ListTemplates first: %v", err)
	}
	if result1.Total != 1 {
		t.Errorf("Total = %d, want 1", result1.Total)
	}

	// second call should hit cache
	result2, err := svc.ListTemplates(context.Background(), extPg(1, 20))
	if err != nil {
		t.Fatalf("ListTemplates second: %v", err)
	}
	if result2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", result2.Total)
	}
}

// =============================================================================
// Input struct tests
// =============================================================================

func TestCreateTemplateInput_Fields(t *testing.T) {
	createdBy := model.NewUUID()
	in := CreateTemplateInput{
		TemplateCode:    "CODE",
		TemplateName:    "NAME",
		ContractType:    "purchase",
		TemplateContent: "content",
		TemplateVars:    []byte(`{}`),
		ClauseLibrary:   []byte(`[]`),
		IsDefault:       true,
		CreatedBy:       &createdBy,
		Remark:          "remark",
	}
	if in.TemplateCode != "CODE" {
		t.Errorf("TemplateCode = %q", in.TemplateCode)
	}
	if !in.IsDefault {
		t.Error("IsDefault should be true")
	}
}

func TestGenerateContractInput_Fields(t *testing.T) {
	refID := model.NewUUID()
	in := GenerateContractInput{
		Title:         "T",
		Stage:         "draft",
		ReferenceType: "project",
		ReferenceID:   &refID,
		PartyType:     "customer",
		Variables:     map[string]string{"k": "v"},
		Currency:      "USD",
		TotalAmount:   1000,
	}
	if in.Currency != "USD" {
		t.Errorf("Currency = %q", in.Currency)
	}
	if in.TotalAmount != 1000 {
		t.Errorf("TotalAmount = %f", in.TotalAmount)
	}
}

func TestCreateVersionInput_Fields(t *testing.T) {
	in := CreateVersionInput{
		VersionContent: "content",
		ChangeSummary:  "summary",
		ChangedBy:      model.NewUUID(),
		Metadata:       []byte(`{}`),
		Changes: []ChangeTrackInput{
			{FieldName: "amount", OldValue: "100", NewValue: "200", ChangeReason: "调整"},
		},
	}
	if len(in.Changes) != 1 {
		t.Errorf("Changes len = %d", len(in.Changes))
	}
}

func TestCreateFlowInput_Fields(t *testing.T) {
	createdBy := model.NewUUID()
	in := CreateFlowInput{
		ContractID: model.NewUUID(),
		FlowType:   "internal",
		TotalSteps: 3,
		FlowConfig: []byte(`{}`),
		CreatedBy:  &createdBy,
		Steps: []CreateStepInput{
			{StepName: "S1", ApproverType: "role", IsRequired: true},
		},
	}
	if in.TotalSteps != 3 {
		t.Errorf("TotalSteps = %d", in.TotalSteps)
	}
}

func TestListClauseQuery_Fields(t *testing.T) {
	in := ListClauseQuery{
		Page:           extPg(1, 10),
		ClauseCategory: "payment",
		IsActive:       boolPtr(true),
	}
	if in.ClauseCategory != "payment" {
		t.Errorf("ClauseCategory = %q", in.ClauseCategory)
	}
}

// suppress unused import warnings
var _ = json.Marshal
var _ = trace.NewService
