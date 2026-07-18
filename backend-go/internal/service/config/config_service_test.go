package configservice

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) *ConfigService {
	t.Helper()
	db := testutil.NewTestDB(t)
	if err := db.AutoMigrate(
		&model.NavigationMenu{}, &model.FieldModule{}, &model.EntityCapability{},
		&model.EntityLink{}, &model.ProcessFlow{}, &model.DisplayLabel{},
		&model.ImportExportTemplate{}, &model.DashboardWidget{}, &model.StateMachineConfig{},
	); err != nil {
		t.Fatalf("migrate config models: %v", err)
	}
	return &ConfigService{db: db}
}

// ============================ NavigationMenus ============================

func TestNavigationMenus_Empty(t *testing.T) {
	svc := newTestService(t)
	menus, err := svc.GetNavigationMenus(context.Background())
	if err != nil {
		t.Fatalf("GetNavigationMenus: %v", err)
	}
	if len(menus) != 0 {
		t.Errorf("len(menus) = %d, want 0", len(menus))
	}
}

func TestNavigationMenus_TreeBuilding(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	rootID := model.NewUUID()
	child1ID := model.NewUUID()
	child2ID := model.NewUUID()
	grandchildID := model.NewUUID()

	menus := []model.NavigationMenu{
		{ID: rootID, Code: "root", Name: "Root", SortOrder: 1, IsActive: true},
		{ID: child1ID, ParentID: &rootID, Code: "c1", Name: "Child1", SortOrder: 1, IsActive: true},
		{ID: child2ID, ParentID: &rootID, Code: "c2", Name: "Child2", SortOrder: 2, IsActive: true},
		{ID: grandchildID, ParentID: &child1ID, Code: "gc1", Name: "Grandchild", SortOrder: 1, IsActive: true},
	}
	for _, m := range menus {
		if err := svc.db.Create(&m).Error; err != nil {
			t.Fatalf("create menu: %v", err)
		}
	}
	// Inactive menu - use map to bypass GORM default:true on IsActive
	inactiveParent := rootID
	if err := svc.db.Model(&model.NavigationMenu{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "parent_id": inactiveParent.String(), "code": "inactive",
		"name": "Inactive", "sort_order": 3, "is_active": false,
	}).Error; err != nil {
		t.Fatalf("create inactive menu: %v", err)
	}

	result, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("GetNavigationMenus: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("len(root) = %d, want 1", len(result))
	}
	if result[0].Code != "root" {
		t.Errorf("root code = %q", result[0].Code)
	}
	if len(result[0].Children) != 2 {
		t.Errorf("len(children) = %d, want 2", len(result[0].Children))
	}
	if len(result[0].Children[0].Children) != 1 {
		t.Errorf("len(grandchildren) = %d, want 1", len(result[0].Children[0].Children))
	}
}

func TestNavigationMenus_CacheHit(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	// Seed one menu
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m1", Name: "M1", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// First call - loads from DB and caches
	first, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	if len(first) != 1 {
		t.Fatalf("first len = %d, want 1", len(first))
	}
	// Add another menu (after cache populated)
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m2", Name: "M2", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Second call - should return cached result (still 1)
	second, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if len(second) != 1 {
		t.Errorf("cached len = %d, want 1 (cache hit)", len(second))
	}
}

// ============================ FieldModules ============================

func TestFieldModules_Empty(t *testing.T) {
	svc := newTestService(t)
	modules, err := svc.GetFieldModules(context.Background())
	if err != nil {
		t.Fatalf("GetFieldModules: %v", err)
	}
	if len(modules) != 0 {
		t.Errorf("len = %d, want 0", len(modules))
	}
}

func TestFieldModules_ListAndCache(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	m1 := model.FieldModule{ID: model.NewUUID(), ModuleKey: "k1", ModuleName: "M1", ModuleType: "field", SchemaDefinition: "{}", IsActive: true, SortOrder: 2}
	m2 := model.FieldModule{ID: model.NewUUID(), ModuleKey: "k2", ModuleName: "M2", ModuleType: "field", SchemaDefinition: "{}", IsActive: true, SortOrder: 1}
	if err := svc.db.Create(&m1).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&m2).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Inactive - use map to bypass GORM default:true
	if err := svc.db.Model(&model.FieldModule{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "module_key": "k3", "module_name": "M3",
		"module_type": "field", "schema_definition": "{}", "is_active": false,
	}).Error; err != nil {
		t.Fatalf("create inactive: %v", err)
	}

	result, err := svc.GetFieldModules(ctx)
	if err != nil {
		t.Fatalf("GetFieldModules: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("len = %d, want 2 (inactive excluded)", len(result))
	}
	// Should be sorted by sort_order ASC
	if result[0].ModuleKey != "k2" {
		t.Errorf("first key = %q, want k2", result[0].ModuleKey)
	}
}

func TestGetFieldModuleByKey_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.FieldModule{
		ID: model.NewUUID(), ModuleKey: "quality", ModuleName: "Quality",
		SchemaDefinition: "{}", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	m, err := svc.GetFieldModuleByKey(ctx, "quality")
	if err != nil {
		t.Fatalf("GetFieldModuleByKey: %v", err)
	}
	if m.ModuleName != "Quality" {
		t.Errorf("ModuleName = %q", m.ModuleName)
	}
}

func TestGetFieldModuleByKey_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetFieldModuleByKey(context.Background(), "nonexistent")
	if err == nil {
		t.Error("err = nil, want error")
	}
}

// ============================ EntityCapabilities ============================

func TestEntityCapabilities(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.EntityCapability{
		ID: model.NewUUID(), EntityType: "project", CapabilityKey: "edit",
		CapabilityName: "Edit", IsActive: true, SortOrder: 2,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.EntityCapability{
		ID: model.NewUUID(), EntityType: "project", CapabilityKey: "view",
		CapabilityName: "View", IsActive: true, SortOrder: 1,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.EntityCapability{
		ID: model.NewUUID(), EntityType: "task", CapabilityKey: "view",
		CapabilityName: "View", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Inactive - use map to bypass GORM default:true
	if err := svc.db.Model(&model.EntityCapability{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "entity_type": "project", "capability_key": "delete",
		"capability_name": "Delete", "is_active": false,
	}).Error; err != nil {
		t.Fatalf("create inactive: %v", err)
	}

	caps, err := svc.GetEntityCapabilities(ctx, "project")
	if err != nil {
		t.Fatalf("GetEntityCapabilities: %v", err)
	}
	if len(caps) != 2 {
		t.Fatalf("len = %d, want 2", len(caps))
	}
	if caps[0].CapabilityKey != "view" {
		t.Errorf("first key = %q, want view (sort_order ASC)", caps[0].CapabilityKey)
	}
}

func TestEntityCapabilities_Empty(t *testing.T) {
	svc := newTestService(t)
	caps, err := svc.GetEntityCapabilities(context.Background(), "unknown")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(caps) != 0 {
		t.Errorf("len = %d, want 0", len(caps))
	}
}

// ============================ EntityLinks ============================

func TestEntityLinks(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.EntityLink{
		ID: model.NewUUID(), SourceEntityType: "project", TargetEntityType: "batch",
		LinkType: "composition", LinkName: "Batches", IsActive: true, DisplayOrder: 2,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.EntityLink{
		ID: model.NewUUID(), SourceEntityType: "project", TargetEntityType: "contract",
		LinkType: "reference", LinkName: "Contract", IsActive: true, DisplayOrder: 1,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.EntityLink{
		ID: model.NewUUID(), SourceEntityType: "batch", TargetEntityType: "project",
		LinkType: "parent", LinkName: "Parent", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	links, err := svc.GetEntityLinks(ctx, "project")
	if err != nil {
		t.Fatalf("GetEntityLinks: %v", err)
	}
	if len(links) != 2 {
		t.Fatalf("len = %d, want 2", len(links))
	}
	if links[0].LinkName != "Contract" {
		t.Errorf("first link = %q, want Contract (display_order ASC)", links[0].LinkName)
	}
}

// ============================ ProcessFlows ============================

func TestProcessFlows(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.ProcessFlow{
		ID: model.NewUUID(), FlowKey: "f1", FlowName: "F1",
		Stages: "[]", IsActive: true, IsDefault: false,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.ProcessFlow{
		ID: model.NewUUID(), FlowKey: "default", FlowName: "Default",
		Stages: "[]", IsActive: true, IsDefault: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Inactive - use map to bypass GORM default:true
	if err := svc.db.Model(&model.ProcessFlow{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "flow_key": "inactive", "flow_name": "Inactive",
		"stages": "[]", "is_active": false,
	}).Error; err != nil {
		t.Fatalf("create inactive: %v", err)
	}

	flows, err := svc.GetProcessFlows(ctx)
	if err != nil {
		t.Fatalf("GetProcessFlows: %v", err)
	}
	if len(flows) != 2 {
		t.Fatalf("len = %d, want 2", len(flows))
	}
	// is_default DESC: default flow should be first
	if flows[0].FlowKey != "default" {
		t.Errorf("first flow = %q, want default (is_default DESC)", flows[0].FlowKey)
	}
}

func TestGetDefaultProcessFlow_ExplicitDefault(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.ProcessFlow{
		ID: model.NewUUID(), FlowKey: "default", FlowName: "Default",
		Stages: "[]", IsActive: true, IsDefault: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	flow, err := svc.GetDefaultProcessFlow(ctx)
	if err != nil {
		t.Fatalf("GetDefaultProcessFlow: %v", err)
	}
	if flow.FlowKey != "default" {
		t.Errorf("FlowKey = %q", flow.FlowKey)
	}
}

func TestGetDefaultProcessFlow_FallbackToFirst(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.ProcessFlow{
		ID: model.NewUUID(), FlowKey: "only", FlowName: "Only",
		Stages: "[]", IsActive: true, IsDefault: false,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	flow, err := svc.GetDefaultProcessFlow(ctx)
	if err != nil {
		t.Fatalf("GetDefaultProcessFlow: %v", err)
	}
	if flow.FlowKey != "only" {
		t.Errorf("FlowKey = %q, want only", flow.FlowKey)
	}
}

func TestGetDefaultProcessFlow_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetDefaultProcessFlow(context.Background())
	if err == nil {
		t.Error("err = nil, want error")
	}
}

// ============================ DisplayLabels ============================

func TestDisplayLabels(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.DisplayLabel{
		ID: model.NewUUID(), EntityType: "project", FieldName: "f1",
		LabelText: "F1", IsActive: true, DisplayOrder: 2,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.DisplayLabel{
		ID: model.NewUUID(), EntityType: "project", FieldName: "f2",
		LabelText: "F2", IsActive: true, DisplayOrder: 1,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.DisplayLabel{
		ID: model.NewUUID(), EntityType: "task", FieldName: "f1",
		LabelText: "F1", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	labels, err := svc.GetDisplayLabels(ctx, "project")
	if err != nil {
		t.Fatalf("GetDisplayLabels: %v", err)
	}
	if len(labels) != 2 {
		t.Fatalf("len = %d, want 2", len(labels))
	}
	if labels[0].FieldName != "f2" {
		t.Errorf("first field = %q, want f2", labels[0].FieldName)
	}
}

// ============================ ImportExportTemplates ============================

func TestImportExportTemplates(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.ImportExportTemplate{
		ID: model.NewUUID(), TemplateKey: "t1", TemplateName: "T1",
		EntityType: "project", TemplateType: "import",
		ColumnConfig: "[]", IsActive: true, IsDefault: false,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.ImportExportTemplate{
		ID: model.NewUUID(), TemplateKey: "t2", TemplateName: "T2",
		EntityType: "project", TemplateType: "export",
		ColumnConfig: "[]", IsActive: true, IsDefault: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.ImportExportTemplate{
		ID: model.NewUUID(), TemplateKey: "t3", TemplateName: "T3",
		EntityType: "task", TemplateType: "import",
		ColumnConfig: "[]", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	templates, err := svc.GetImportExportTemplates(ctx, "project")
	if err != nil {
		t.Fatalf("GetImportExportTemplates: %v", err)
	}
	if len(templates) != 2 {
		t.Fatalf("len = %d, want 2", len(templates))
	}
	// is_default DESC: t2 should be first
	if templates[0].TemplateKey != "t2" {
		t.Errorf("first key = %q, want t2", templates[0].TemplateKey)
	}
}

// ============================ DashboardWidgets ============================

func TestDashboardWidgets(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.DashboardWidget{
		ID: model.NewUUID(), WidgetKey: "w1", WidgetName: "W1",
		WidgetType: "chart", DataSource: "ds1",
		ConfigJSON: "{}", IsActive: true, SortOrder: 2,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.db.Create(&model.DashboardWidget{
		ID: model.NewUUID(), WidgetKey: "w2", WidgetName: "W2",
		WidgetType: "table", DataSource: "ds2",
		ConfigJSON: "{}", IsActive: true, SortOrder: 1,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Inactive - use map to bypass GORM default:true
	if err := svc.db.Model(&model.DashboardWidget{}).Create(map[string]interface{}{
		"id": model.NewUUID(), "widget_key": "w3", "widget_name": "W3",
		"widget_type": "chart", "data_source": "ds3",
		"config_json": "{}", "is_active": false,
	}).Error; err != nil {
		t.Fatalf("create inactive: %v", err)
	}

	widgets, err := svc.GetDashboardWidgets(ctx)
	if err != nil {
		t.Fatalf("GetDashboardWidgets: %v", err)
	}
	if len(widgets) != 2 {
		t.Fatalf("len = %d, want 2", len(widgets))
	}
	if widgets[0].WidgetKey != "w2" {
		t.Errorf("first key = %q, want w2 (sort_order ASC)", widgets[0].WidgetKey)
	}
}

// ============================ StateMachineConfig ============================

func TestGetStateMachineConfig_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	transitions := `{"draft":["submitted","cancelled"],"submitted":["approved","rejected"]}`
	if err := svc.db.Create(&model.StateMachineConfig{
		ID: model.NewUUID(), EntityType: "purchase_order",
		States: "[]", Transitions: transitions,
		InitialState: "draft", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	cfg, err := svc.GetStateMachineConfig(ctx, "purchase_order")
	if err != nil {
		t.Fatalf("GetStateMachineConfig: %v", err)
	}
	if cfg.InitialState != "draft" {
		t.Errorf("InitialState = %q", cfg.InitialState)
	}
}

func TestGetStateMachineConfig_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetStateMachineConfig(context.Background(), "unknown")
	if err == nil {
		t.Error("err = nil, want error")
	}
}

func TestCanTransition_Allowed(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	transitions := `{"draft":["submitted","cancelled"],"submitted":["approved","rejected"]}`
	if err := svc.db.Create(&model.StateMachineConfig{
		ID: model.NewUUID(), EntityType: "purchase_order",
		States: "[]", Transitions: transitions,
		InitialState: "draft", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	allowed, err := svc.CanTransition(ctx, "purchase_order", "draft", "submitted")
	if err != nil {
		t.Fatalf("CanTransition: %v", err)
	}
	if !allowed {
		t.Error("allowed = false, want true")
	}
}

func TestCanTransition_Denied(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	transitions := `{"draft":["submitted","cancelled"],"submitted":["approved","rejected"]}`
	if err := svc.db.Create(&model.StateMachineConfig{
		ID: model.NewUUID(), EntityType: "purchase_order",
		States: "[]", Transitions: transitions,
		InitialState: "draft", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	// draft -> approved is not in allowed list
	allowed, err := svc.CanTransition(ctx, "purchase_order", "draft", "approved")
	if err != nil {
		t.Fatalf("CanTransition: %v", err)
	}
	if allowed {
		t.Error("allowed = true, want false")
	}
}

func TestCanTransition_UnknownFromState(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	transitions := `{"draft":["submitted"]}`
	if err := svc.db.Create(&model.StateMachineConfig{
		ID: model.NewUUID(), EntityType: "purchase_order",
		States: "[]", Transitions: transitions,
		InitialState: "draft", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	allowed, err := svc.CanTransition(ctx, "purchase_order", "unknown_state", "draft")
	if err != nil {
		t.Fatalf("CanTransition: %v", err)
	}
	if allowed {
		t.Error("allowed = true, want false for unknown from_state")
	}
}

func TestCanTransition_ConfigNotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.CanTransition(context.Background(), "unknown", "a", "b")
	if err == nil {
		t.Error("err = nil, want error")
	}
}

func TestCanTransition_InvalidJSON(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.StateMachineConfig{
		ID: model.NewUUID(), EntityType: "purchase_order",
		States: "[]", Transitions: "invalid json",
		InitialState: "draft", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err := svc.CanTransition(ctx, "purchase_order", "draft", "submitted")
	if err == nil {
		t.Error("err = nil, want error for invalid JSON")
	}
}

// ============================ RefreshCache ============================

func TestRefreshCache(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	// Seed data
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m1", Name: "M1", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Load cache
	first, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if len(first) != 1 {
		t.Fatalf("first len = %d", len(first))
	}
	// Add another (after cache populated)
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m2", Name: "M2", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Refresh
	if err := svc.RefreshCache(ctx); err != nil {
		t.Fatalf("RefreshCache: %v", err)
	}
	// Now should see 2
	after, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("after: %v", err)
	}
	if len(after) != 2 {
		t.Errorf("after refresh len = %d, want 2", len(after))
	}
}

func TestRefreshNavigationMenus(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m1", Name: "M1", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Load cache
	_, _ = svc.GetNavigationMenus(ctx)
	// Add another
	if err := svc.db.Create(&model.NavigationMenu{
		ID: model.NewUUID(), Code: "m2", Name: "M2", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Refresh just nav menus
	if err := svc.RefreshNavigationMenus(ctx); err != nil {
		t.Fatalf("RefreshNavigationMenus: %v", err)
	}
	after, err := svc.GetNavigationMenus(ctx)
	if err != nil {
		t.Fatalf("after: %v", err)
	}
	if len(after) != 2 {
		t.Errorf("after refresh len = %d, want 2", len(after))
	}
}

// ============================ loadAllConfigs ============================

func TestLoadAllConfigs_NoError(t *testing.T) {
	svc := newTestService(t)
	// Should not panic/error on empty DB
	svc.loadAllConfigs(context.Background())
	// After load, calling getters should still work
	menus, err := svc.GetNavigationMenus(context.Background())
	if err != nil {
		t.Fatalf("GetNavigationMenus after loadAllConfigs: %v", err)
	}
	if len(menus) != 0 {
		t.Errorf("len = %d, want 0", len(menus))
	}
}

func TestLoadStateMachineConfigs_ContinuesOnError(t *testing.T) {
	svc := newTestService(t)
	// No state machine configs in DB - loadStateMachineConfigs should continue silently
	svc.loadStateMachineConfigs(context.Background())
	// Verify nothing panicked
}

// ============================ Stub loaders ============================

func TestLoadEntityCapabilities(t *testing.T) {
	svc := newTestService(t)
	// Stub function - just verifies it doesn't panic
	svc.loadEntityCapabilities(context.Background())
}

func TestLoadEntityLinks(t *testing.T) {
	svc := newTestService(t)
	svc.loadEntityLinks(context.Background())
}

func TestLoadDisplayLabels(t *testing.T) {
	svc := newTestService(t)
	svc.loadDisplayLabels(context.Background())
}

func TestLoadImportExportTemplates(t *testing.T) {
	svc := newTestService(t)
	svc.loadImportExportTemplates(context.Background())
}

func TestLoadFieldModules_WithData(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.FieldModule{
		ID: model.NewUUID(), ModuleKey: "k1", ModuleName: "M1",
		SchemaDefinition: "{}", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	svc.loadFieldModules(ctx)
}

func TestLoadProcessFlows_WithData(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.ProcessFlow{
		ID: model.NewUUID(), FlowKey: "f1", FlowName: "F1",
		Stages: "[]", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	svc.loadProcessFlows(ctx)
}

func TestLoadDashboardWidgets_WithData(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if err := svc.db.Create(&model.DashboardWidget{
		ID: model.NewUUID(), WidgetKey: "w1", WidgetName: "W1",
		WidgetType: "chart", DataSource: "ds1",
		ConfigJSON: "{}", IsActive: true,
	}).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	svc.loadDashboardWidgets(ctx)
}

// ============================ StartCacheRefresh ============================

func TestStartCacheRefresh(t *testing.T) {
	svc := newTestService(t)
	// Start with very short interval - should refresh without panic
	svc.StartCacheRefresh(50 * time.Millisecond)
	// Give it time to tick once
	time.Sleep(200 * time.Millisecond)
	// Verify cache still works
	_, err := svc.GetNavigationMenus(context.Background())
	if err != nil {
		t.Fatalf("GetNavigationMenus after StartCacheRefresh: %v", err)
	}
}

// ============================ GetConfigService (singleton) ============================

func TestGetConfigService_Singleton(t *testing.T) {
	db := testutil.NewTestDB(t)
	if err := db.AutoMigrate(
		&model.NavigationMenu{}, &model.FieldModule{}, &model.EntityCapability{},
		&model.EntityLink{}, &model.ProcessFlow{}, &model.DisplayLabel{},
		&model.ImportExportTemplate{}, &model.DashboardWidget{}, &model.StateMachineConfig{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	s1 := GetConfigService(db)
	s2 := GetConfigService(db)
	if s1 != s2 {
		t.Error("GetConfigService returned different instances")
	}
}
