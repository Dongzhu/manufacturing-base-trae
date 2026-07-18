package template

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	return NewService(testutil.NewTestDB(t))
}

// =============================================================================
// Create 测试
// =============================================================================

func TestCreate_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	tpl, err := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-001",
		TemplateName: "测试模板",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<h1>Hello</h1>",
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if tpl.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}
	if tpl.TemplateCode != "TPL-001" {
		t.Errorf("TemplateCode = %q, want %q", tpl.TemplateCode, "TPL-001")
	}
	if tpl.Version != 1 {
		t.Errorf("Version = %d, want 1", tpl.Version)
	}
	if tpl.Status != StatusDraft {
		t.Errorf("Status = %q, want %q", tpl.Status, StatusDraft)
	}
	if tpl.Category != "custom" {
		t.Errorf("Category = %q, want %q", tpl.Category, "custom")
	}
}

func TestCreate_DefaultStatus(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	tpl, err := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-002",
		TemplateName: "默认状态",
		EntityType:   "invoice",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if tpl.Status != StatusDraft {
		t.Errorf("Status = %q, want %q", tpl.Status, StatusDraft)
	}
}

func TestCreate_WithCustomStatus(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	tpl, err := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-003",
		TemplateName: "自定义状态",
		EntityType:   "report",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusActive,
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if tpl.Status != StatusActive {
		t.Errorf("Status = %q, want %q", tpl.Status, StatusActive)
	}
}

func TestCreate_AsDefault(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-DEF1",
		TemplateName: "默认1",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>1</p>",
		IsDefault:    true,
	})
	tpl2, err := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-DEF2",
		TemplateName: "默认2",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>2</p>",
		IsDefault:    true,
	})
	if err != nil {
		t.Fatalf("Create second default error: %v", err)
	}

	def, err := svc.GetDefault(ctx, "contract")
	if err != nil {
		t.Fatalf("GetDefault error: %v", err)
	}
	if def.ID != tpl2.ID {
		t.Errorf("default ID = %q, want %q", def.ID, tpl2.ID)
	}
}

// =============================================================================
// Get 测试
// =============================================================================

func TestGet_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-GET",
		TemplateName: "查询测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	found, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if found.TemplateCode != "TPL-GET" {
		t.Errorf("TemplateCode = %q, want %q", found.TemplateCode, "TPL-GET")
	}
}

func TestGet_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Get(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetDefault_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-GD",
		TemplateName: "默认模板",
		EntityType:   "invoice",
		TemplateType: "html",
		Content:      "<p>default</p>",
		IsDefault:    true,
		Status:       StatusActive,
	})

	found, err := svc.GetDefault(ctx, "invoice")
	if err != nil {
		t.Fatalf("GetDefault error: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("ID = %q, want %q", found.ID, created.ID)
	}
}

func TestGetDefault_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetDefault(ctx, "nonexistent")
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// List 测试
// =============================================================================

func TestList_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		svc.Create(ctx, UpsertInput{
			TemplateCode: "TPL-L" + string(rune('A'+i)),
			TemplateName: "模板" + string(rune('A'+i)),
			EntityType:   "contract",
			TemplateType: "html",
			Content:      "<p>test</p>",
		})
	}

	items, err := svc.List(ctx, "contract")
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 3 {
		t.Errorf("items count = %d, want 3", len(items))
	}
}

func TestList_Empty(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	items, err := svc.List(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("items count = %d, want 0", len(items))
	}
}

func TestListWithFilter_ByStatus(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-F1",
		TemplateName: "草稿",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>1</p>",
		Status:       StatusDraft,
	})
	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-F2",
		TemplateName: "已发布",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>2</p>",
		Status:       StatusActive,
	})

	items, err := svc.ListWithFilter(ctx, ListFilter{EntityType: "contract", Status: StatusActive})
	if err != nil {
		t.Fatalf("ListWithFilter error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Status != StatusActive {
		t.Errorf("Status = %q, want %q", items[0].Status, StatusActive)
	}
}

func TestListWithFilter_Search(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-SR1",
		TemplateName: "Alpha模板",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>1</p>",
	})
	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-SR2",
		TemplateName: "Beta模板",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>2</p>",
	})

	items, err := svc.ListWithFilter(ctx, ListFilter{Search: "Alpha"})
	if err != nil {
		t.Fatalf("ListWithFilter error: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("items = %d, want 1", len(items))
	}
}

func TestListWithFilter_ByCategory(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-C1",
		TemplateName: "分类1",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>1</p>",
		Category:     "preset",
	})
	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-C2",
		TemplateName: "分类2",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>2</p>",
		Category:     "custom",
	})

	items, err := svc.ListWithFilter(ctx, ListFilter{Category: "preset"})
	if err != nil {
		t.Fatalf("ListWithFilter error: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("items = %d, want 1", len(items))
	}
}

// =============================================================================
// Update 测试
// =============================================================================

func TestUpdate_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-UPD",
		TemplateName: "原名称",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>original</p>",
	})

	updated, err := svc.Update(ctx, created.ID, UpsertInput{
		TemplateName: "新名称",
		Description:  "更新描述",
		Content:      "<p>updated</p>",
		Category:     "custom",
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if updated.TemplateName != "新名称" {
		t.Errorf("TemplateName = %q, want %q", updated.TemplateName, "新名称")
	}
	if updated.Content != "<p>updated</p>" {
		t.Errorf("Content = %q, want %q", updated.Content, "<p>updated</p>")
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Update(ctx, model.NewUUID(), UpsertInput{
		TemplateName: "test",
	})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdate_ChangeStatus(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-US",
		TemplateName: "状态变更",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	updated, err := svc.Update(ctx, created.ID, UpsertInput{
		TemplateName: "状态变更",
		Content:      "<p>test</p>",
		Status:       StatusActive,
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if updated.Status != StatusActive {
		t.Errorf("Status = %q, want %q", updated.Status, StatusActive)
	}
}

// =============================================================================
// Delete 测试
// =============================================================================

func TestDelete_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-DEL",
		TemplateName: "删除测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	err := svc.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	_, err = svc.Get(ctx, created.ID)
	if err != ErrNotFound {
		t.Errorf("error after delete = %v, want ErrNotFound", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	err := svc.Delete(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Clone 测试
// =============================================================================

func TestClone_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-CLONE",
		TemplateName: "原始模板",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>clone me</p>",
	})

	clone, err := svc.Clone(ctx, created.ID, "TPL-CLONE-2", nil)
	if err != nil {
		t.Fatalf("Clone error: %v", err)
	}
	if clone.ID == created.ID {
		t.Error("clone ID should differ from original")
	}
	if clone.TemplateCode != "TPL-CLONE-2" {
		t.Errorf("TemplateCode = %q, want %q", clone.TemplateCode, "TPL-CLONE-2")
	}
	if clone.Content != "<p>clone me</p>" {
		t.Errorf("Content = %q, want %q", clone.Content, "<p>clone me</p>")
	}
	if clone.Status != StatusDraft {
		t.Errorf("Status = %q, want %q", clone.Status, StatusDraft)
	}
}

func TestClone_AutoCode(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-AC",
		TemplateName: "自动编码",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	clone, err := svc.Clone(ctx, created.ID, "", nil)
	if err != nil {
		t.Fatalf("Clone error: %v", err)
	}
	if clone.TemplateCode == "" {
		t.Error("auto-generated code should not be empty")
	}
	if clone.TemplateCode == "TPL-AC" {
		t.Error("clone code should differ from original")
	}
}

func TestClone_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Clone(ctx, model.NewUUID(), "X", nil)
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =============================================================================
// Publish / Deprecate / Archive 测试
// =============================================================================

func TestPublish_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-PUB",
		TemplateName: "发布测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	published, err := svc.Publish(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Publish error: %v", err)
	}
	if published.Status != StatusActive {
		t.Errorf("Status = %q, want %q", published.Status, StatusActive)
	}
	if published.LastPublishedAt == nil {
		t.Error("LastPublishedAt should not be nil")
	}
}

func TestPublish_Idempotent(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-PUB2",
		TemplateName: "幂等发布",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusActive,
	})

	result, err := svc.Publish(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Publish error: %v", err)
	}
	if result.Status != StatusActive {
		t.Errorf("Status = %q, want %q", result.Status, StatusActive)
	}
}

func TestPublish_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Publish(ctx, model.NewUUID(), nil)
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeprecate_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-DEP",
		TemplateName: "弃用测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusActive,
		IsDefault:    true,
	})

	deprecated, err := svc.Deprecate(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Deprecate error: %v", err)
	}
	if deprecated.Status != StatusDeprecated {
		t.Errorf("Status = %q, want %q", deprecated.Status, StatusDeprecated)
	}
	if deprecated.IsDefault {
		t.Error("IsDefault should be false after deprecate")
	}
}

func TestDeprecate_Idempotent(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-DEP2",
		TemplateName: "幂等弃用",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusDeprecated,
	})

	result, err := svc.Deprecate(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Deprecate error: %v", err)
	}
	if result.Status != StatusDeprecated {
		t.Errorf("Status = %q, want %q", result.Status, StatusDeprecated)
	}
}

func TestArchive_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-ARCH",
		TemplateName: "归档测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusActive,
		IsDefault:    true,
	})

	archived, err := svc.Archive(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Archive error: %v", err)
	}
	if archived.Status != StatusArchived {
		t.Errorf("Status = %q, want %q", archived.Status, StatusArchived)
	}
	if archived.IsDefault {
		t.Error("IsDefault should be false after archive")
	}
}

func TestArchive_Idempotent(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-ARCH2",
		TemplateName: "幂等归档",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
		Status:       StatusArchived,
	})

	result, err := svc.Archive(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("Archive error: %v", err)
	}
	if result.Status != StatusArchived {
		t.Errorf("Status = %q, want %q", result.Status, StatusArchived)
	}
}

// =============================================================================
// Version 测试
// =============================================================================

func TestListVersions_AfterCreate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-VER",
		TemplateName: "版本测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>v1</p>",
	})

	versions, err := svc.ListVersions(ctx, created.ID)
	if err != nil {
		t.Fatalf("ListVersions error: %v", err)
	}
	if len(versions) != 1 {
		t.Errorf("versions = %d, want 1", len(versions))
	}
	if versions[0].VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1", versions[0].VersionNumber)
	}
	if versions[0].ChangeType != "create" {
		t.Errorf("ChangeType = %q, want %q", versions[0].ChangeType, "create")
	}
}

func TestListVersions_AfterUpdate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-VER2",
		TemplateName: "版本更新",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>v1</p>",
	})
	svc.Update(ctx, created.ID, UpsertInput{
		TemplateName: "版本更新2",
		Content:      "<p>v2</p>",
	})

	versions, err := svc.ListVersions(ctx, created.ID)
	if err != nil {
		t.Fatalf("ListVersions error: %v", err)
	}
	if len(versions) != 2 {
		t.Errorf("versions = %d, want 2", len(versions))
	}
}

func TestListVersions_Empty(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	versions, err := svc.ListVersions(ctx, model.NewUUID())
	if err != nil {
		t.Fatalf("ListVersions error: %v", err)
	}
	if len(versions) != 0 {
		t.Errorf("versions = %d, want 0", len(versions))
	}
}

func TestGetVersion_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-GV",
		TemplateName: "获取版本",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>v1</p>",
	})

	v, err := svc.GetVersion(ctx, created.ID, 1)
	if err != nil {
		t.Fatalf("GetVersion error: %v", err)
	}
	if v.VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1", v.VersionNumber)
	}
}

func TestGetVersion_NotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-GV2",
		TemplateName: "获取版本2",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>v1</p>",
	})

	_, err := svc.GetVersion(ctx, created.ID, 999)
	if err != ErrVersionMissing {
		t.Errorf("error = %v, want ErrVersionMissing", err)
	}
}

func TestRollbackToVersion_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-RB",
		TemplateName: "原始名称",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>original</p>",
	})
	svc.Update(ctx, created.ID, UpsertInput{
		TemplateName: "更新后名称",
		Content:      "<p>updated</p>",
	})

	rolled, err := svc.RollbackToVersion(ctx, created.ID, 1, nil)
	if err != nil {
		t.Fatalf("RollbackToVersion error: %v", err)
	}
	if rolled.TemplateName != "原始名称" {
		t.Errorf("TemplateName = %q, want %q", rolled.TemplateName, "原始名称")
	}
	if rolled.Content != "<p>original</p>" {
		t.Errorf("Content = %q, want %q", rolled.Content, "<p>original</p>")
	}
	if rolled.Version != 3 {
		t.Errorf("Version = %d, want 3", rolled.Version)
	}
}

func TestRollbackToVersion_VersionNotFound(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, _ := svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-RB2",
		TemplateName: "回滚失败",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>test</p>",
	})

	_, err := svc.RollbackToVersion(ctx, created.ID, 999, nil)
	if err != ErrVersionMissing {
		t.Errorf("error = %v, want ErrVersionMissing", err)
	}
}

// =============================================================================
// Render 测试
// =============================================================================

func TestRender_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-RENDER",
		TemplateName: "渲染测试",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<h1>{{.title}}</h1><p>{{.body}}</p>",
		IsDefault:    true,
		Status:       StatusActive,
	})

	output, err := svc.Render(ctx, "contract", map[string]interface{}{
		"title": "测试标题",
		"body":  "测试内容",
	})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if output == "" {
		t.Error("output should not be empty")
	}
}

func TestRender_NoDefault(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Render(ctx, "nonexistent", map[string]interface{}{})
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}
