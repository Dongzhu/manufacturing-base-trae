package invoicedesign_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/invoicedesign"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// helpers
// -----------------------------------------------------------------------------

var invSeq int64

func invUniqueCode(prefix string) string {
	n := atomic.AddInt64(&invSeq, 1)
	return fmt.Sprintf("%s%d%d", prefix, n, time.Now().UnixNano()%10000)
}

func newTemplateSvc(t *testing.T) (*invoicedesign.TemplateService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return invoicedesign.NewTemplateService(db, cache.New("", "")), db
}

func newDesignSvc(t *testing.T) (*invoicedesign.DesignService, *invoicedesign.TemplateService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	tmplSvc := invoicedesign.NewTemplateService(db, cache.New("", ""))
	designSvc := invoicedesign.NewDesignService(db, cache.New("", ""), tmplSvc)
	return designSvc, tmplSvc, db
}

func validTemplateSchema() []byte {
	schema, _ := json.Marshal(map[string]interface{}{
		"required_fields": []string{"invoice_number"},
		"optional_fields": []string{"remark"},
	})
	return schema
}

func validLayoutConfig() []byte {
	cfg, _ := json.Marshal(map[string]interface{}{
		"orientation": "portrait",
		"page_size":   "A4",
	})
	return cfg
}

func validChinaVATDesignData() []byte {
	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"buyer_name":     "购买方公司",
		"seller_name":    "销售方公司",
		"buyer_tax_id":   "1234567890123456",
		"seller_tax_id":  "9876543210987654",
		"total_amount":   10000.00,
		"tax_amount":     1300.00,
	})
	return data
}

func createTemplate(t *testing.T, svc *invoicedesign.TemplateService, templateType string) *model.InvoiceTemplate {
	t.Helper()
	tmpl, err := svc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
		TemplateCode:   invUniqueCode("TMPL"),
		TemplateName:   "测试模板",
		TemplateType:   templateType,
		CountryCode:    "CN",
		TemplateSchema: validTemplateSchema(),
		LayoutConfig:   validLayoutConfig(),
		IsDefault:      false,
		Remark:         "测试",
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	return tmpl
}

// -----------------------------------------------------------------------------
// TemplateService tests
// -----------------------------------------------------------------------------

func TestCreateTemplate_Success(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	tmpl, err := svc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
		TemplateCode:   invUniqueCode("TMPL"),
		TemplateName:   "增值税普通发票模板",
		TemplateType:   "china_vat_normal",
		CountryCode:    "CN",
		TemplateSchema: validTemplateSchema(),
		LayoutConfig:   validLayoutConfig(),
		IsDefault:      true,
		Remark:         "默认模板",
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	if tmpl.ID == "" {
		t.Error("ID should not be empty")
	}
	if tmpl.TemplateCode == "" {
		t.Error("TemplateCode should not be empty")
	}
	if !tmpl.IsActive {
		t.Error("IsActive should be true by default")
	}
	if !tmpl.IsDefault {
		t.Error("IsDefault should be true")
	}
	if tmpl.Version != 1 {
		t.Errorf("Version = %d, want 1", tmpl.Version)
	}
}

func TestCreateTemplate_InvalidType(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
		TemplateCode:   invUniqueCode("TMPL"),
		TemplateName:   "无效模板",
		TemplateType:   "invalid_type",
		TemplateSchema: validTemplateSchema(),
	})
	if !errors.Is(err, invoicedesign.ErrInvalidTemplateType) {
		t.Errorf("err = %v, want ErrInvalidTemplateType", err)
	}
}

func TestListTemplates_Empty(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	result, err := svc.ListTemplates(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("Total = %d, want 0", result.Total)
	}
	if len(result.Items) != 0 {
		t.Errorf("Items len = %d, want 0", len(result.Items))
	}
}

func TestListTemplates_Pagination(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	for i := 0; i < 5; i++ {
		createTemplate(t, svc, "china_vat_normal")
	}
	result, err := svc.ListTemplates(context.Background(), query.Page{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 5 {
		t.Errorf("Total = %d, want 5", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items len = %d, want 2", len(result.Items))
	}
}

func TestListTemplates_FilterByStatus(t *testing.T) {
	svc, db := newTemplateSvc(t)
	createTemplate(t, svc, "china_vat_normal")
	// create an inactive template via map to bypass GORM default:true
	if err := db.Model(&model.InvoiceTemplate{}).Create(map[string]interface{}{
		"id":             "INV_TMPL_INACT1",
		"template_code":  invUniqueCode("TMPL"),
		"template_name":  "Inactive",
		"template_type":  "china_vat_normal",
		"country_code":   "CN",
		"template_schema": json.RawMessage(`{}`),
		"layout_config":  json.RawMessage(`{}`),
		"is_active":      false,
		"is_default":     false,
		"version":        1,
		"created_at":     time.Now(),
		"updated_at":     time.Now(),
	}).Error; err != nil {
		t.Fatalf("create inactive template: %v", err)
	}

	// filter active
	result, err := svc.ListTemplates(context.Background(), query.Page{Page: 1, PageSize: 10, Status: "active"})
	if err != nil {
		t.Fatalf("ListTemplates active: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("active Total = %d, want 1", result.Total)
	}

	// filter inactive
	result, err = svc.ListTemplates(context.Background(), query.Page{Page: 1, PageSize: 10, Status: "inactive"})
	if err != nil {
		t.Fatalf("ListTemplates inactive: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("inactive Total = %d, want 1", result.Total)
	}
}

func TestListTemplates_Search(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
		TemplateCode:   "SEARCH001",
		TemplateName:   "可搜索模板ABC",
		TemplateType:   "china_vat_normal",
		TemplateSchema: validTemplateSchema(),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	createTemplate(t, svc, "foreign")

	result, err := svc.ListTemplates(context.Background(), query.Page{Page: 1, PageSize: 10, Search: "ABC"})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if result.Items[0].TemplateName != "可搜索模板ABC" {
		t.Errorf("TemplateName = %s", result.Items[0].TemplateName)
	}
}

func TestGetTemplate_Success(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	created := createTemplate(t, svc, "china_vat_normal")

	got, err := svc.GetTemplate(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %s, want %s", got.ID, created.ID)
	}
	if got.TemplateName != created.TemplateName {
		t.Errorf("TemplateName = %s, want %s", got.TemplateName, created.TemplateName)
	}
}

func TestGetTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.GetTemplate(context.Background(), "NONEXISTENT")
	if !errors.Is(err, invoicedesign.ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

func TestUpdateTemplate_Success(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	created := createTemplate(t, svc, "china_vat_normal")

	newName := "更新后的模板名"
	isActive := false
	isDefault := true
	remark := "更新备注"
	updated, err := svc.UpdateTemplate(context.Background(), created.ID, invoicedesign.UpdateTemplateInput{
		TemplateName:   &newName,
		IsActive:       &isActive,
		IsDefault:      &isDefault,
		Remark:         &remark,
		TemplateSchema: json.RawMessage(`{"updated":true}`),
	})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if updated.TemplateName != newName {
		t.Errorf("TemplateName = %s, want %s", updated.TemplateName, newName)
	}
	if updated.IsActive {
		t.Error("IsActive should be false")
	}
	if !updated.IsDefault {
		t.Error("IsDefault should be true")
	}
	if updated.Remark != remark {
		t.Errorf("Remark = %s, want %s", updated.Remark, remark)
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
}

func TestUpdateTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	_, err := svc.UpdateTemplate(context.Background(), "NONEXISTENT", invoicedesign.UpdateTemplateInput{})
	if !errors.Is(err, invoicedesign.ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

func TestDeleteTemplate_Success(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	created := createTemplate(t, svc, "china_vat_normal")

	if err := svc.DeleteTemplate(context.Background(), created.ID); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}

	_, err := svc.GetTemplate(context.Background(), created.ID)
	if !errors.Is(err, invoicedesign.ErrTemplateNotFound) {
		t.Errorf("after delete, err = %v, want ErrTemplateNotFound", err)
	}
}

func TestDeleteTemplate_NotFound(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	err := svc.DeleteTemplate(context.Background(), "NONEXISTENT")
	if !errors.Is(err, invoicedesign.ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

// -----------------------------------------------------------------------------
// DesignService tests
// -----------------------------------------------------------------------------

func TestCreateDesign_ChinaVAT_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	design, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("CreateDesign: %v", err)
	}
	if design.ID == "" {
		t.Error("ID should not be empty")
	}
	if design.DesignNo == "" {
		t.Error("DesignNo should not be empty")
	}
	if design.TemplateID != tmpl.ID {
		t.Errorf("TemplateID = %s, want %s", design.TemplateID, tmpl.ID)
	}
	if design.DesignStatus != "draft" {
		t.Errorf("DesignStatus = %s, want draft", design.DesignStatus)
	}
	if design.Version != 1 {
		t.Errorf("Version = %d, want 1", design.Version)
	}
}

func TestCreateDesign_TemplateNotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: "NONEXISTENT",
		DesignData: validChinaVATDesignData(),
	})
	if !errors.Is(err, invoicedesign.ErrTemplateNotFound) {
		t.Errorf("err = %v, want ErrTemplateNotFound", err)
	}
}

func TestCreateDesign_ComplianceCheckFail_MissingRequiredField(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	// template with required_fields
	schema, _ := json.Marshal(map[string]interface{}{
		"required_fields": []string{"missing_field"},
	})
	tmpl, err := tmplSvc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
		TemplateCode:   invUniqueCode("TMPL"),
		TemplateName:   "带必填字段模板",
		TemplateType:   "foreign",
		TemplateSchema: schema,
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	_, err = designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: json.RawMessage(`{"invoice_number":"001"}`),
	})
	if err == nil {
		t.Error("expected compliance check error for missing required field")
	}
}

func TestCreateDesign_ComplianceCheckFail_ChinaVATMissingBuyer(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	// missing buyer_name
	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"seller_name":    "销售方公司",
		"buyer_tax_id":   "1234567890123456",
		"seller_tax_id":  "9876543210987654",
		"total_amount":   10000.00,
		"tax_amount":     1300.00,
	})

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err == nil {
		t.Error("expected compliance check error for missing buyer_name")
	}
}

func TestCreateDesign_ComplianceCheckFail_ChinaVATMissingSellerTaxID(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_special")

	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"buyer_name":     "购买方",
		"seller_name":    "销售方",
		"buyer_tax_id":   "1234567890123456",
		"total_amount":   10000.00,
		"tax_amount":     1300.00,
	})

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err == nil {
		t.Error("expected compliance check error for missing seller_tax_id")
	}
}

func TestCreateDesign_ForeignTemplate_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "foreign")

	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV002",
		"invoice_number": "US001",
	})
	design, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err != nil {
		t.Fatalf("CreateDesign foreign: %v", err)
	}
	if design.DesignStatus != "draft" {
		t.Errorf("DesignStatus = %s, want draft", design.DesignStatus)
	}
}

func TestCreateDesign_InvalidDesignData(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "foreign")

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: json.RawMessage(`{invalid json`),
	})
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestCreateDesign_InvalidTemplateSchema(t *testing.T) {
	designSvc, _, db := newDesignSvc(t)
	// create template with invalid schema via map
	tmplID := "INV_TMPL_BADSCHEMA"
	if err := db.Model(&model.InvoiceTemplate{}).Create(map[string]interface{}{
		"id":              tmplID,
		"template_code":   invUniqueCode("TMPL"),
		"template_name":   "BadSchema",
		"template_type":   "foreign",
		"country_code":    "US",
		"template_schema": json.RawMessage(`{invalid`),
		"layout_config":   json.RawMessage(`{}`),
		"is_active":       true,
		"is_default":      false,
		"version":         1,
		"created_at":      time.Now(),
		"updated_at":      time.Now(),
	}).Error; err != nil {
		t.Fatalf("create template: %v", err)
	}

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: model.ID(tmplID),
		DesignData: json.RawMessage(`{}`),
	})
	if err == nil {
		t.Error("expected error for invalid template schema JSON")
	}
}

func TestListDesigns_Empty(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	result, err := designSvc.ListDesigns(context.Background(), invoicedesign.ListDesignQuery{
		Page: query.Page{Page: 1, PageSize: 10},
	})
	if err != nil {
		t.Fatalf("ListDesigns: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("Total = %d, want 0", result.Total)
	}
}

func TestListDesigns_WithFilter(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl1 := createTemplate(t, tmplSvc, "china_vat_normal")
	tmpl2 := createTemplate(t, tmplSvc, "foreign")

	// create designs for tmpl1
	if _, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl1.ID,
		DesignData: validChinaVATDesignData(),
	}); err != nil {
		t.Fatalf("create design 1: %v", err)
	}
	// create design for tmpl2
	foreignData, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV002",
		"invoice_number": "US001",
	})
	if _, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl2.ID,
		DesignData: foreignData,
	}); err != nil {
		t.Fatalf("create design 2: %v", err)
	}

	// filter by template
	result, err := designSvc.ListDesigns(context.Background(), invoicedesign.ListDesignQuery{
		Page:       query.Page{Page: 1, PageSize: 10},
		TemplateID: string(tmpl1.ID),
	})
	if err != nil {
		t.Fatalf("ListDesigns by template: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}

func TestListDesigns_FilterByStatus(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	design, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// approve the design
	if _, err := designSvc.ApproveDesign(context.Background(), design.ID, model.NewUUID()); err != nil {
		t.Fatalf("approve design: %v", err)
	}

	// filter by draft
	result, err := designSvc.ListDesigns(context.Background(), invoicedesign.ListDesignQuery{
		Page:        query.Page{Page: 1, PageSize: 10},
		DesignStatus: "draft",
	})
	if err != nil {
		t.Fatalf("ListDesigns draft: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("draft Total = %d, want 0", result.Total)
	}

	// filter by approved
	result, err = designSvc.ListDesigns(context.Background(), invoicedesign.ListDesignQuery{
		Page:        query.Page{Page: 1, PageSize: 10},
		DesignStatus: "approved",
	})
	if err != nil {
		t.Fatalf("ListDesigns approved: %v", err)
	}
	if result.Total != 1 {
		t.Errorf("approved Total = %d, want 1", result.Total)
	}
}

func TestGetDesign_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	got, err := designSvc.GetDesign(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetDesign: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %s, want %s", got.ID, created.ID)
	}
	if got.Template == nil {
		t.Error("Template should be preloaded")
	}
	if got.Template.ID != tmpl.ID {
		t.Errorf("Template.ID = %s, want %s", got.Template.ID, tmpl.ID)
	}
}

func TestGetDesign_NotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	_, err := designSvc.GetDesign(context.Background(), "NONEXISTENT")
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("err = %v, want ErrDesignNotFound", err)
	}
}

func TestUpdateDesign_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	newData, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601002",
		"buyer_name":     "更新购买方",
		"seller_name":    "更新销售方",
		"buyer_tax_id":   "1234567890123456",
		"seller_tax_id":  "9876543210987654",
		"total_amount":   20000.00,
		"tax_amount":     2600.00,
	})

	updated, err := designSvc.UpdateDesign(context.Background(), created.ID, invoicedesign.UpdateDesignInput{
		DesignData: newData,
	})
	if err != nil {
		t.Fatalf("UpdateDesign: %v", err)
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
}

func TestUpdateDesign_NotDraft(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// approve first
	if _, err := designSvc.ApproveDesign(context.Background(), created.ID, model.NewUUID()); err != nil {
		t.Fatalf("approve: %v", err)
	}

	// try to update approved design
	newData := validChinaVATDesignData()
	_, err = designSvc.UpdateDesign(context.Background(), created.ID, invoicedesign.UpdateDesignInput{
		DesignData: newData,
	})
	if err == nil {
		t.Error("expected error when updating non-draft design")
	}
}

func TestUpdateDesign_NotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	_, err := designSvc.UpdateDesign(context.Background(), "NONEXISTENT", invoicedesign.UpdateDesignInput{})
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("err = %v, want ErrDesignNotFound", err)
	}
}

func TestApproveDesign_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	approvedBy := model.NewUUID()
	approved, err := designSvc.ApproveDesign(context.Background(), created.ID, approvedBy)
	if err != nil {
		t.Fatalf("ApproveDesign: %v", err)
	}
	if approved.DesignStatus != "approved" {
		t.Errorf("DesignStatus = %s, want approved", approved.DesignStatus)
	}
	if approved.ApprovedBy == nil || *approved.ApprovedBy != approvedBy {
		t.Error("ApprovedBy mismatch")
	}
	if approved.ApprovedAt == nil {
		t.Error("ApprovedAt should not be nil")
	}
}

func TestApproveDesign_NotDraft(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// approve first
	if _, err := designSvc.ApproveDesign(context.Background(), created.ID, model.NewUUID()); err != nil {
		t.Fatalf("first approve: %v", err)
	}

	// try to approve again
	_, err = designSvc.ApproveDesign(context.Background(), created.ID, model.NewUUID())
	if err == nil {
		t.Error("expected error when approving non-draft design")
	}
}

func TestApproveDesign_NotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	_, err := designSvc.ApproveDesign(context.Background(), "NONEXISTENT", model.NewUUID())
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("err = %v, want ErrDesignNotFound", err)
	}
}

func TestArchiveDesign_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// must approve first
	if _, err := designSvc.ApproveDesign(context.Background(), created.ID, model.NewUUID()); err != nil {
		t.Fatalf("approve: %v", err)
	}

	archived, err := designSvc.ArchiveDesign(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("ArchiveDesign: %v", err)
	}
	if archived.DesignStatus != "archived" {
		t.Errorf("DesignStatus = %s, want archived", archived.DesignStatus)
	}
}

func TestArchiveDesign_NotApproved(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// try to archive draft
	_, err = designSvc.ArchiveDesign(context.Background(), created.ID)
	if err == nil {
		t.Error("expected error when archiving non-approved design")
	}
}

func TestArchiveDesign_NotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	_, err := designSvc.ArchiveDesign(context.Background(), "NONEXISTENT")
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("err = %v, want ErrDesignNotFound", err)
	}
}

func TestDeleteDesign_Success(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	if err := designSvc.DeleteDesign(context.Background(), created.ID); err != nil {
		t.Fatalf("DeleteDesign: %v", err)
	}

	_, err = designSvc.GetDesign(context.Background(), created.ID)
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("after delete, err = %v, want ErrDesignNotFound", err)
	}
}

func TestDeleteDesign_NotDraft(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// approve first
	if _, err := designSvc.ApproveDesign(context.Background(), created.ID, model.NewUUID()); err != nil {
		t.Fatalf("approve: %v", err)
	}

	// try to delete approved design
	err = designSvc.DeleteDesign(context.Background(), created.ID)
	if err == nil {
		t.Error("expected error when deleting non-draft design")
	}
}

func TestDeleteDesign_NotFound(t *testing.T) {
	designSvc, _, _ := newDesignSvc(t)
	err := designSvc.DeleteDesign(context.Background(), "NONEXISTENT")
	if !errors.Is(err, invoicedesign.ErrDesignNotFound) {
		t.Errorf("err = %v, want ErrDesignNotFound", err)
	}
}

func TestCreateDesign_ComplianceCheckCreatesRecord(t *testing.T) {
	designSvc, tmplSvc, db := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("CreateDesign: %v", err)
	}

	// verify compliance check record was created
	var count int64
	if err := db.Model(&model.InvoiceComplianceCheck{}).Count(&count).Error; err != nil {
		t.Fatalf("count compliance checks: %v", err)
	}
	if count != 1 {
		t.Errorf("compliance check count = %d, want 1", count)
	}
}

func TestCreateDesign_ChinaVATMissingTotalAmount(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"buyer_name":     "购买方",
		"seller_name":    "销售方",
		"buyer_tax_id":   "1234567890123456",
		"seller_tax_id":  "9876543210987654",
		"tax_amount":     1300.00,
	})

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err == nil {
		t.Error("expected compliance check error for missing total_amount")
	}
}

func TestCreateDesign_ChinaVATMissingTaxAmount(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"buyer_name":     "购买方",
		"seller_name":    "销售方",
		"buyer_tax_id":   "1234567890123456",
		"seller_tax_id":  "9876543210987654",
		"total_amount":   10000.00,
	})

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err == nil {
		t.Error("expected compliance check error for missing tax_amount")
	}
}

func TestCreateDesign_ChinaVATMissingBuyerTaxID(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	data, _ := json.Marshal(map[string]interface{}{
		"invoice_id":     "INV001",
		"invoice_number": "CN202601001",
		"buyer_name":     "购买方",
		"seller_name":    "销售方",
		"seller_tax_id":  "9876543210987654",
		"total_amount":   10000.00,
		"tax_amount":     1300.00,
	})

	_, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: data,
	})
	if err == nil {
		t.Error("expected compliance check error for missing buyer_tax_id")
	}
}

func TestUpdateDesign_ComplianceCheckFail(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")
	created, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
		TemplateID: tmpl.ID,
		DesignData: validChinaVATDesignData(),
	})
	if err != nil {
		t.Fatalf("create design: %v", err)
	}

	// update with invalid data (missing required fields for china_vat)
	badData, _ := json.Marshal(map[string]interface{}{
		"invoice_number": "CN202601002",
	})

	_, err = designSvc.UpdateDesign(context.Background(), created.ID, invoicedesign.UpdateDesignInput{
		DesignData: badData,
	})
	if err == nil {
		t.Error("expected compliance check error on update")
	}
}

func TestListDesigns_Pagination(t *testing.T) {
	designSvc, tmplSvc, _ := newDesignSvc(t)
	tmpl := createTemplate(t, tmplSvc, "china_vat_normal")

	for i := 0; i < 3; i++ {
		data, _ := json.Marshal(map[string]interface{}{
			"invoice_id":     fmt.Sprintf("INV%03d", i+1),
			"invoice_number": fmt.Sprintf("CN%03d", i+1),
			"buyer_name":     "购买方",
			"seller_name":    "销售方",
			"buyer_tax_id":   "1234567890123456",
			"seller_tax_id":  "9876543210987654",
			"total_amount":   10000.00,
			"tax_amount":     1300.00,
		})
		if _, err := designSvc.CreateDesign(context.Background(), invoicedesign.CreateDesignInput{
			TemplateID: tmpl.ID,
			DesignData: data,
		}); err != nil {
			t.Fatalf("create design %d: %v", i, err)
		}
	}

	result, err := designSvc.ListDesigns(context.Background(), invoicedesign.ListDesignQuery{
		Page: query.Page{Page: 1, PageSize: 2},
	})
	if err != nil {
		t.Fatalf("ListDesigns: %v", err)
	}
	if result.Total != 3 {
		t.Errorf("Total = %d, want 3", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items len = %d, want 2", len(result.Items))
	}
}

func TestCreateTemplate_AllTypes(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	types := []string{"china_vat_normal", "china_vat_special", "foreign"}
	for _, tt := range types {
		_, err := svc.CreateTemplate(context.Background(), invoicedesign.CreateTemplateInput{
			TemplateCode:   invUniqueCode("TMPL"),
			TemplateName:   "模板-" + tt,
			TemplateType:   tt,
			TemplateSchema: validTemplateSchema(),
		})
		if err != nil {
			t.Errorf("CreateTemplate(%s): %v", tt, err)
		}
	}
}

func TestListTemplates_PageNormalization(t *testing.T) {
	svc, _ := newTemplateSvc(t)
	createTemplate(t, svc, "china_vat_normal")

	// page 0 should be normalized to 1
	result, err := svc.ListTemplates(context.Background(), query.Page{Page: 0, PageSize: 0})
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize < 1 {
		t.Errorf("PageSize = %d, should be >= 1", result.PageSize)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
}
