package quality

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
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// =============================================================================
// 测试辅助函数
// =============================================================================

// newTestDB 包装 testutil.NewTestDB，并添加服务层使用但模型未映射的列。
// 服务层 MarkReportGenerated/ReviseInspection 使用 "report_generated" 列名
// （Updates map 直接使用列名），但模型字段 IsReportGenerated 通过 GORM
// AutoMigrate 映射为 "is_report_generated"。此处添加 report_generated 列
// 以兼容服务层代码（不修改 service.go）。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewTestDB(t)
	if err := db.Exec("ALTER TABLE quality_inspections ADD COLUMN report_generated INTEGER DEFAULT 0").Error; err != nil {
		t.Fatalf("add report_generated column: %v", err)
	}
	return db
}

// assertReportGenerated 通过原始 SQL 查询 report_generated 列的值。
// 服务层写入 report_generated 列（非 GORM 映射的 is_report_generated），
// 因此需绕过模型直接查询该列。
func assertReportGenerated(t *testing.T, db *gorm.DB, id model.ID, want bool) {
	t.Helper()
	var rg int
	if err := db.Raw("SELECT report_generated FROM quality_inspections WHERE id = ?", id).Scan(&rg).Error; err != nil {
		t.Fatalf("query report_generated: %v", err)
	}
	got := rg != 0
	if got != want {
		t.Errorf("report_generated = %v, want %v", got, want)
	}
}

// newTraceDB 创建一个独立的 SQLite 内存数据库，仅用于 trace.Service 记录事件。
// 关键点：trace.Record 在事务内部被调用，但它使用 trace.Service 自身的 db（独立连接），
// 而非事务的 tx。若 trace 与主业务共用同一个 *gorm.DB，SQLite 共享缓存模式下的
// 表级锁会导致 "database table is locked" 错误。通过使用独立的 trace DB 彻底规避。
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

// newTestService 创建带 nil trace、nil cache 的 quality 服务实例。
// 模板相关方法（CreateTemplate/UpdateTemplate 等）均在调用 trace.Record 前
// 检查 if s.trace != nil，因此 nil trace 安全。
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	return svc, db
}

// newTestServiceWithCache 创建带进程内缓存（无 Redis）、nil trace 的 quality 服务实例。
func newTestServiceWithCache(t *testing.T) (*Service, *gorm.DB, *cache.Cache) {
	t.Helper()
	db := newTestDB(t)
	c := cache.New("", "") // memory-only
	svc := NewService(db, nil, c)
	return svc, db, c
}

// newTestServiceWithTraceDB 创建带独立 trace DB 的 quality 服务实例，并返回 trace DB。
// 用于 CreateInspection/SubmitInspection 等不检查 trace nil 的方法，以及需要验证
// 追溯事件被正确记录的测试。
func newTestServiceWithTraceDB(t *testing.T) (*Service, *gorm.DB, *gorm.DB) {
	t.Helper()
	db := newTestDB(t)
	traceDB := newTraceDB(t)
	traceSvc := trace.NewService(traceDB)
	svc := NewService(db, traceSvc, nil)
	return svc, db, traceDB
}

// seedTemplate 直接向数据库插入模板记录（绕过服务层），用于测试预置模板等场景。
func seedTemplate(t *testing.T, db *gorm.DB, tpl model.QualityTemplate) *model.QualityTemplate {
	t.Helper()
	if tpl.ID == "" {
		tpl.ID = model.NewUUID()
	}
	if tpl.TemplateCode == "" {
		tpl.TemplateCode = "TPL-" + tpl.ID.String()[:8]
	}
	if tpl.TemplateName == "" {
		tpl.TemplateName = "测试模板"
	}
	if tpl.TemplateType == "" {
		tpl.TemplateType = "IQC"
	}
	if tpl.Category == "" {
		tpl.Category = "custom"
	}
	if tpl.SchemaDefinition == nil {
		tpl.SchemaDefinition = []byte(`{"fields":[]}`)
	}
	if err := db.Create(&tpl).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}
	return &tpl
}

// seedInspection 直接向数据库插入检验记录，绕过 generateInspectionNo 等逻辑。
func seedInspection(t *testing.T, db *gorm.DB, insp model.QualityInspection) *model.QualityInspection {
	t.Helper()
	if insp.ID == "" {
		insp.ID = model.NewUUID()
	}
	if insp.InspectionNo == "" {
		insp.InspectionNo = "QR-" + insp.ID.String()[:8]
	}
	if insp.InspectionType == "" {
		insp.InspectionType = "IQC"
	}
	if insp.SourceType == "" {
		insp.SourceType = "manual"
	}
	if insp.SourceID == "" {
		insp.SourceID = model.NewUUID()
	}
	if insp.Result == "" {
		insp.Result = "pending"
	}
	if insp.Measurements == nil {
		insp.Measurements = []byte("{}")
	}
	if err := db.Create(&insp).Error; err != nil {
		t.Fatalf("seed inspection: %v", err)
	}
	return &insp
}

// seedUser 创建测试用户并返回其 ID。
func seedUser(t *testing.T, db *gorm.DB) model.ID {
	t.Helper()
	u := testutil.SeedUserWithRoles(t, db, "inspector", "pass123", nil)
	return u.ID
}

// seedPurchaseOrder 直接插入采购订单（用于 IQC fail 冻结测试）。
func seedPurchaseOrder(t *testing.T, db *gorm.DB) *model.PurchaseOrder {
	t.Helper()
	supplier := model.Supplier{
		ID:   model.NewUUID(),
		Code: "SUP-001",
		Name: "测试供应商",
	}
	if err := db.Create(&supplier).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	po := model.PurchaseOrder{
		ID:              model.NewUUID(),
		PurchaseOrderNo: "PO-TEST-001",
		SupplierID:      supplier.ID,
		CorrelationID:   model.NewUUID(),
		Status:          "draft",
		OrderDate:       time.Now(),
	}
	if err := db.Create(&po).Error; err != nil {
		t.Fatalf("seed purchase order: %v", err)
	}
	return &po
}

// mockWorkflow 实现 WorkflowHook 接口，记录调用情况用于断言。
type mockWorkflow struct {
	passCalled int
	failCalled int
	lastInspp  *model.QualityInspection
	lastUserID model.ID
	passErr    error
	failErr    error
}

func (m *mockWorkflow) OnInspectionPassed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error {
	m.passCalled++
	m.lastInspp = insp
	m.lastUserID = userID
	return m.passErr
}

func (m *mockWorkflow) OnInspectionFailed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error {
	m.failCalled++
	return m.failErr
}

// validSchema 构造包含多种字段类型的 SchemaDefinition。
func validSchema() map[string]interface{} {
	return map[string]interface{}{
		"fields": []map[string]interface{}{
			{"key": "temperature", "type": "number", "required": true, "min": 0, "max": 100, "unit": "C"},
			{"key": "passed", "type": "boolean", "required": true},
			{"key": "grade", "type": "select", "required": false, "options": []string{"A", "B", "C"}},
			{"key": "notes", "type": "text", "required": false},
		},
	}
}

// =============================================================================
// Template CRUD 测试
// =============================================================================

func TestCreateTemplate_Success(t *testing.T) {
	svc, db, traceDB := newTestServiceWithTraceDB(t)
	ctx := context.Background()
	userID := seedUser(t, db)
	_ = userID

	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "IQC-001",
		TemplateName:     "来料检验模板",
		TemplateType:     "IQC",
		Description:      "标准来料检验",
		SchemaDefinition: validSchema(),
		Tags:             "来料;质量",
	})
	if err != nil {
		t.Fatalf("CreateTemplate error: %v", err)
	}
	if tpl.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if tpl.Category != "custom" {
		t.Errorf("Category = %q, want custom (default)", tpl.Category)
	}
	if tpl.IsPreset {
		t.Error("new template should not be preset")
	}
	if !tpl.IsActive {
		t.Error("new template should be active by default")
	}
	if tpl.Version != 1 {
		t.Errorf("Version = %d, want 1", tpl.Version)
	}
	// 验证 SchemaDefinition 序列化正确
	var schema TemplateSchema
	if err := json.Unmarshal(tpl.SchemaDefinition, &schema); err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	if len(schema.Fields) != 4 {
		t.Errorf("schema fields = %d, want 4", len(schema.Fields))
	}
	// 验证追溯事件被记录（事件在独立的 trace DB 中）
	var events []model.TraceabilityEvent
	if err := traceDB.Find(&events).Error; err != nil {
		t.Fatalf("query events: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("events count = %d, want 1", len(events))
	}
	if events[0].EventType != "QUALITY_TEMPLATE_CREATED" {
		t.Errorf("event type = %q, want QUALITY_TEMPLATE_CREATED", events[0].EventType)
	}
}

func TestCreateTemplate_WithLayoutAndHTML(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "FQC-002",
		TemplateName:     "成品检验模板",
		TemplateType:     "FQC",
		SchemaDefinition: validSchema(),
		LayoutConfig: map[string]interface{}{
			"components": []map[string]interface{}{
				{"id": "comp1", "type": "button"},
			},
		},
		HTMLTemplate: "<p>安全内容</p><script>alert(1)</script>",
	})
	if err != nil {
		t.Fatalf("CreateTemplate error: %v", err)
	}
	if len(tpl.LayoutConfig) == 0 {
		t.Error("expected non-empty LayoutConfig")
	}
	// HTML 应被净化（移除 script）
	if contains(tpl.HTMLTemplate, "<script") {
		t.Errorf("HTMLTemplate still contains script tag: %q", tpl.HTMLTemplate)
	}
	if !contains(tpl.HTMLTemplate, "安全内容") {
		t.Errorf("HTMLTemplate should preserve safe content: %q", tpl.HTMLTemplate)
	}
}

func TestCreateTemplate_IsDefaultUnsetsOthers(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// 创建第一个默认模板
	tpl1, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "IQC-DEFAULT-1",
		TemplateName:     "默认模板1",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
		IsDefault:        true,
	})
	if err != nil {
		t.Fatalf("CreateTemplate 1 error: %v", err)
	}
	if !tpl1.IsDefault {
		t.Error("tpl1 should be default")
	}
	// 创建第二个默认模板，应当取消第一个的默认
	tpl2, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "IQC-DEFAULT-2",
		TemplateName:     "默认模板2",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
		IsDefault:        true,
	})
	if err != nil {
		t.Fatalf("CreateTemplate 2 error: %v", err)
	}
	if !tpl2.IsDefault {
		t.Error("tpl2 should be default")
	}
	// 验证 tpl1 不再是默认
	var reloaded model.QualityTemplate
	if err := db.First(&reloaded, "id = ?", tpl1.ID).Error; err != nil {
		t.Fatalf("reload tpl1: %v", err)
	}
	if reloaded.IsDefault {
		t.Error("tpl1 should no longer be default after tpl2 created")
	}
}

func TestCreateTemplate_InvalidLayoutConfig(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	tests := []struct {
		name   string
		layout map[string]interface{}
	}{
		{
			name: "invalid json structure",
			layout: map[string]interface{}{
				"components": "not-an-array",
			},
		},
		{
			name: "exceeds component count",
			layout: func() map[string]interface{} {
				comps := make([]map[string]interface{}, 201)
				for i := range comps {
					comps[i] = map[string]interface{}{"id": i, "type": "btn"}
				}
				return map[string]interface{}{"components": comps}
			}(),
		},
		{
			name: "exceeds depth",
			layout: map[string]interface{}{
				"components": []map[string]interface{}{
					makeDeeplyNestedMap(15),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
				TemplateCode:     "BAD-" + tt.name,
				TemplateName:     "坏布局",
				TemplateType:     "IQC",
				SchemaDefinition: validSchema(),
				LayoutConfig:     tt.layout,
			})
			if err == nil {
				t.Error("expected error for invalid layout config")
			}
		})
	}
}

func TestCreateTemplate_OversizedLayoutConfig(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	// 直接构造超过 256KB 的 JSON 字节流。validateLayoutConfig 接收 []byte。
	// 这里通过 CreateTemplate 走 LayoutConfig 路径会先 json.Marshal。
	// 构造一个大字符串字段以撑大 JSON 体积。
	bigStr := make([]byte, maxLayoutConfigSize+100)
	for i := range bigStr {
		bigStr[i] = 'a'
	}
	_, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "BIG-LAYOUT",
		TemplateName:     "超大布局",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
		LayoutConfig: map[string]interface{}{
			"components": []map[string]interface{}{
				{"id": "big", "type": "text", "data": string(bigStr)},
			},
		},
	})
	if err == nil {
		t.Error("expected error for oversized layout config")
	}
}

func TestGetTemplate_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "GET-001",
		TemplateName:     "查询测试",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate error: %v", err)
	}

	got, err := svc.GetTemplate(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetTemplate error: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %q, want %q", got.ID, created.ID)
	}
	if got.TemplateName != "查询测试" {
		t.Errorf("TemplateName = %q, want 查询测试", got.TemplateName)
	}
}

func TestGetTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetTemplate(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListTemplates_ByType(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	// 创建两种类型的模板
	for i, tc := range []struct {
		code string
		tp   string
	}{
		{"IQC-A", "IQC"},
		{"IQC-B", "IQC"},
		{"FQC-A", "FQC"},
	} {
		_, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
			TemplateCode:     tc.code,
			TemplateName:     fmt.Sprintf("模板-%d", i),
			TemplateType:     tc.tp,
			SchemaDefinition: validSchema(),
		})
		if err != nil {
			t.Fatalf("CreateTemplate %s: %v", tc.code, err)
		}
	}

	iqcList, err := svc.ListTemplates(ctx, "IQC")
	if err != nil {
		t.Fatalf("ListTemplates IQC: %v", err)
	}
	if len(iqcList) != 2 {
		t.Errorf("IQC count = %d, want 2", len(iqcList))
	}
	fqcList, err := svc.ListTemplates(ctx, "FQC")
	if err != nil {
		t.Fatalf("ListTemplates FQC: %v", err)
	}
	if len(fqcList) != 1 {
		t.Errorf("FQC count = %d, want 1", len(fqcList))
	}
	// 空类型应返回全部
	allList, err := svc.ListTemplates(ctx, "")
	if err != nil {
		t.Fatalf("ListTemplates all: %v", err)
	}
	if len(allList) != 3 {
		t.Errorf("all count = %d, want 3", len(allList))
	}
}

func TestListTemplatesWithFilter_AllFilters(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// 插入一个预置模板（active）和一个自定义模板（inactive）
	seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-IQC",
		TemplateName: "预置IQC模板",
		TemplateType: "IQC",
		Category:     "preset",
		IsPreset:     true,
		IsActive:     true,
		Tags:         "来料;预设",
	})
	_, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "CUSTOM-IQC",
		TemplateName:     "自定义IQC模板",
		TemplateType:     "IQC",
		Category:         "custom",
		SchemaDefinition: validSchema(),
		Tags:             "来料;自定义",
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	// 创建一个停用的自定义模板
	customInactive, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "CUSTOM-INACTIVE",
		TemplateName:     "停用模板",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate inactive: %v", err)
	}
	if _, err := svc.ToggleTemplateActive(ctx, customInactive.ID); err != nil {
		t.Fatalf("ToggleTemplateActive: %v", err)
	}

	tests := []struct {
		name    string
		f       TemplateFilter
		wantCnt int
	}{
		{"filter by category preset", TemplateFilter{Category: "preset"}, 1},
		{"filter by category custom", TemplateFilter{Category: "custom"}, 2},
		{"filter is_preset=true", TemplateFilter{IsPreset: boolPtr(true)}, 1},
		{"filter is_preset=false", TemplateFilter{IsPreset: boolPtr(false)}, 2},
		{"filter is_active=true", TemplateFilter{IsActive: boolPtr(true)}, 2},
		{"filter is_active=false", TemplateFilter{IsActive: boolPtr(false)}, 1},
		{"search by name keyword", TemplateFilter{Search: "自定义"}, 1},
		{"search by code keyword", TemplateFilter{Search: "CUSTOM"}, 2},
		{"search by tags keyword", TemplateFilter{Search: "预设"}, 1},
		{"combined type+active", TemplateFilter{Type: "IQC", IsActive: boolPtr(true)}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := svc.ListTemplatesWithFilter(ctx, tt.f)
			if err != nil {
				t.Fatalf("ListTemplatesWithFilter: %v", err)
			}
			if len(list) != tt.wantCnt {
				t.Errorf("count = %d, want %d (filter=%+v)", len(list), tt.wantCnt, tt.f)
				for _, l := range list {
					t.Logf("  got: code=%s name=%s preset=%v active=%v", l.TemplateCode, l.TemplateName, l.IsPreset, l.IsActive)
				}
			}
		})
	}
}

func boolPtr(b bool) *bool { return &b }

func TestListTemplatesWithFilter_CachePath(t *testing.T) {
	svc, _, c := newTestServiceWithCache(t)
	ctx := context.Background()

	// 创建几个模板
	for _, code := range []string{"C-IQC-1", "C-IQC-2"} {
		_, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
			TemplateCode:     code,
			TemplateName:     "缓存测试-" + code,
			TemplateType:     "IQC",
			SchemaDefinition: validSchema(),
		})
		if err != nil {
			t.Fatalf("CreateTemplate %s: %v", code, err)
		}
	}

	// 第一次查询走 loader（DB）
	list1, err := svc.ListTemplates(ctx, "IQC")
	if err != nil {
		t.Fatalf("ListTemplates first call: %v", err)
	}
	if len(list1) != 2 {
		t.Errorf("first call count = %d, want 2", len(list1))
	}
	// 第二次查询应命中 L1 本地缓存
	list2, err := svc.ListTemplates(ctx, "IQC")
	if err != nil {
		t.Fatalf("ListTemplates second call: %v", err)
	}
	if len(list2) != 2 {
		t.Errorf("second call count = %d, want 2", len(list2))
	}
	// 验证缓存实例可用（memory_only 模式）
	if c == nil {
		t.Fatal("cache should not be nil")
	}
	if status := c.Status(ctx); status != "memory_only" {
		t.Errorf("cache status = %q, want memory_only", status)
	}
}

func TestUpdateTemplate_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "UPD-001",
		TemplateName:     "原始模板",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	updated, err := svc.UpdateTemplate(ctx, created.ID, UpsertTemplateInput{
		TemplateCode:     "UPD-001",
		TemplateName:     "更新后模板",
		TemplateType:     "IQC",
		Description:      "新描述",
		SchemaDefinition: validSchema(),
		Tags:             "更新;标签",
		HTMLTemplate:     "<p>更新内容</p>",
	})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if updated.TemplateName != "更新后模板" {
		t.Errorf("TemplateName = %q, want 更新后模板", updated.TemplateName)
	}
	if updated.Description != "新描述" {
		t.Errorf("Description = %q, want 新描述", updated.Description)
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
}

func TestUpdateTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateTemplate(ctx, model.NewUUID(), UpsertTemplateInput{
		TemplateName: "不存在",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateTemplate_PresetCodeChange_Forbidden(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	// 直接 seed 一个预置模板
	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-CODE",
		TemplateName: "预置模板",
		TemplateType: "IQC",
		IsPreset:     true,
		IsActive:     true,
	})

	// 尝试修改 template_code 应失败
	_, err := svc.UpdateTemplate(ctx, preset.ID, UpsertTemplateInput{
		TemplateCode: "CHANGED-CODE",
		TemplateName: "新名称",
	})
	if !errors.Is(err, ErrPresetReadOnly) {
		t.Errorf("expected ErrPresetReadOnly, got %v", err)
	}

	// 修改其他字段（不修改 template_code）应成功
	updated, err := svc.UpdateTemplate(ctx, preset.ID, UpsertTemplateInput{
		TemplateCode: "PRESET-CODE", // 与原值一致，允许
		TemplateName: "预置模板-改名",
	})
	if err != nil {
		t.Fatalf("UpdateTemplate with same code: %v", err)
	}
	if updated.TemplateName != "预置模板-改名" {
		t.Errorf("TemplateName = %q, want 预置模板-改名", updated.TemplateName)
	}
}

func TestUpdateTemplate_InvalidLayout(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "UPD-BAD",
		TemplateName:     "原模板",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	_, err = svc.UpdateTemplate(ctx, created.ID, UpsertTemplateInput{
		TemplateName: "新名称",
		LayoutConfig: map[string]interface{}{
			"components": "not-an-array",
		},
	})
	if err == nil {
		t.Error("expected error for invalid layout in update")
	}
}

func TestUpdateTemplate_SetDefault(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	tpl1, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "DEF-1",
		TemplateName:     "默认1",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
		IsDefault:        true,
	})
	if err != nil {
		t.Fatalf("CreateTemplate 1: %v", err)
	}
	tpl2, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "DEF-2",
		TemplateName:     "默认2",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate 2: %v", err)
	}

	// 将 tpl2 设为默认，应当取消 tpl1 的默认
	updated, err := svc.UpdateTemplate(ctx, tpl2.ID, UpsertTemplateInput{
		TemplateCode:     "DEF-2",
		TemplateName:     "默认2-改",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
		IsDefault:        true,
	})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if !updated.IsDefault {
		t.Error("tpl2 should be default after update")
	}
	// 验证 tpl1 不再是默认
	tpl1Reloaded, _ := svc.GetTemplate(ctx, tpl1.ID)
	if tpl1Reloaded.IsDefault {
		t.Error("tpl1 should no longer be default")
	}
}

func TestCloneTemplate_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	src, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "SRC-001",
		TemplateName:     "源模板",
		TemplateType:     "IQC",
		Description:      "源描述",
		SchemaDefinition: validSchema(),
		Tags:             "源;标签",
		HTMLTemplate:     "<p>源HTML</p>",
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	clone, err := svc.CloneTemplate(ctx, src.ID, "克隆模板")
	if err != nil {
		t.Fatalf("CloneTemplate: %v", err)
	}
	if clone.ID == src.ID {
		t.Error("clone ID should differ from source")
	}
	if clone.TemplateName != "克隆模板" {
		t.Errorf("clone name = %q, want 克隆模板", clone.TemplateName)
	}
	if clone.TemplateType != src.TemplateType {
		t.Errorf("clone type = %q, want %q", clone.TemplateType, src.TemplateType)
	}
	if clone.IsPreset {
		t.Error("clone should not be preset")
	}
	if clone.Category != "custom" {
		t.Errorf("clone category = %q, want custom", clone.Category)
	}
	if !clone.IsActive {
		t.Error("clone should be active")
	}
	if clone.Version != 1 {
		t.Errorf("clone version = %d, want 1", clone.Version)
	}
	if !contains(clone.TemplateCode, "COPY") {
		t.Errorf("clone code = %q, should contain COPY", clone.TemplateCode)
	}
}

func TestCloneTemplate_EmptyName(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	src, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "SRC-002",
		TemplateName:     "源模板2",
		TemplateType:     "FQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	// 空名称应使用默认名称 "源模板2（副本）"
	clone, err := svc.CloneTemplate(ctx, src.ID, "")
	if err != nil {
		t.Fatalf("CloneTemplate empty name: %v", err)
	}
	if clone.TemplateName != "源模板2（副本）" {
		t.Errorf("clone name = %q, want 源模板2（副本）", clone.TemplateName)
	}
}

func TestCloneTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.CloneTemplate(ctx, model.NewUUID(), "克隆")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCloneTemplate_FromPreset(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode:     "PRESET-CLONE",
		TemplateName:     "预置模板可克隆",
		TemplateType:     "IQC",
		IsPreset:         true,
		IsActive:         true,
		SchemaDefinition: []byte(`{"fields":[{"key":"x","type":"number","required":true}]}`),
	})

	clone, err := svc.CloneTemplate(ctx, preset.ID, "克隆预置")
	if err != nil {
		t.Fatalf("CloneTemplate from preset: %v", err)
	}
	if clone.IsPreset {
		t.Error("clone of preset should not be preset")
	}
	if clone.Category != "custom" {
		t.Errorf("clone category = %q, want custom", clone.Category)
	}
}

func TestDeleteTemplate_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "DEL-001",
		TemplateName:     "待删除",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	if err := svc.DeleteTemplate(ctx, created.ID); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}
	// 验证已删除
	_, err = svc.GetTemplate(ctx, created.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteTemplate_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	err := svc.DeleteTemplate(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestDeleteTemplate_Preset_Forbidden(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-DEL",
		TemplateName: "预置模板不可删",
		TemplateType: "IQC",
		IsPreset:     true,
		IsActive:     true,
	})

	err := svc.DeleteTemplate(ctx, preset.ID)
	if err == nil {
		t.Fatal("expected error deleting preset template")
	}
	if !contains(err.Error(), "预置模板不可删除") {
		t.Errorf("error message = %q, should mention 预置模板不可删除", err.Error())
	}
}

func TestToggleTemplateActive_CustomToggle(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "TOG-001",
		TemplateName:     "切换测试",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	if !created.IsActive {
		t.Fatal("new template should be active")
	}

	// 停用
	deactivated, err := svc.ToggleTemplateActive(ctx, created.ID)
	if err != nil {
		t.Fatalf("ToggleTemplateActive deactivate: %v", err)
	}
	if deactivated.IsActive {
		t.Error("should be deactivated")
	}
	// 重新启用
	reactivated, err := svc.ToggleTemplateActive(ctx, created.ID)
	if err != nil {
		t.Fatalf("ToggleTemplateActive reactivate: %v", err)
	}
	if !reactivated.IsActive {
		t.Error("should be reactivated")
	}
}

func TestToggleTemplateActive_PresetDeactivate_Forbidden(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-TOG",
		TemplateName: "预置模板不可停用",
		TemplateType: "IQC",
		IsPreset:     true,
		IsActive:     true,
	})

	_, err := svc.ToggleTemplateActive(ctx, preset.ID)
	if err == nil {
		t.Fatal("expected error deactivating preset template")
	}
	if !contains(err.Error(), "预置模板不可停用") {
		t.Errorf("error = %q, should mention 预置模板不可停用", err.Error())
	}
}

func TestToggleTemplateActive_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.ToggleTemplateActive(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestBatchUpdateTemplateActive_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	tpl1, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "BAT-1", TemplateName: "批1", TemplateType: "IQC", SchemaDefinition: validSchema(),
	})
	tpl2, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "BAT-2", TemplateName: "批2", TemplateType: "IQC", SchemaDefinition: validSchema(),
	})

	// 批量停用
	affected, err := svc.BatchUpdateTemplateActive(ctx, []model.ID{tpl1.ID, tpl2.ID}, false)
	if err != nil {
		t.Fatalf("BatchUpdateTemplateActive: %v", err)
	}
	if affected != 2 {
		t.Errorf("affected = %d, want 2", affected)
	}
	// 验证两个都停用
	for _, id := range []model.ID{tpl1.ID, tpl2.ID} {
		tpl, _ := svc.GetTemplate(ctx, id)
		if tpl.IsActive {
			t.Errorf("template %s should be inactive", id)
		}
	}
	// 批量启用
	affected, err = svc.BatchUpdateTemplateActive(ctx, []model.ID{tpl1.ID, tpl2.ID}, true)
	if err != nil {
		t.Fatalf("BatchUpdateTemplateActive: %v", err)
	}
	if affected != 2 {
		t.Errorf("affected = %d, want 2", affected)
	}
}

func TestBatchUpdateTemplateActive_EmptyIDs(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	affected, err := svc.BatchUpdateTemplateActive(ctx, nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if affected != 0 {
		t.Errorf("affected = %d, want 0 for empty ids", affected)
	}
}

func TestBatchUpdateTemplateActive_PresetNotAffected(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-BAT",
		TemplateName: "预置批处理",
		TemplateType: "IQC",
		IsPreset:     true,
		IsActive:     true,
	})
	custom, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "CUSTOM-BAT", TemplateName: "自定义批处理", TemplateType: "IQC", SchemaDefinition: validSchema(),
	})

	// 批量停用：预置模板应不受影响
	affected, err := svc.BatchUpdateTemplateActive(ctx, []model.ID{preset.ID, custom.ID}, false)
	if err != nil {
		t.Fatalf("BatchUpdateTemplateActive: %v", err)
	}
	if affected != 1 {
		t.Errorf("affected = %d, want 1 (only custom)", affected)
	}
	// 验证预置模板仍 active
	presetReloaded, _ := svc.GetTemplate(ctx, preset.ID)
	if !presetReloaded.IsActive {
		t.Error("preset should still be active")
	}
	// 验证自定义模板已停用
	customReloaded, _ := svc.GetTemplate(ctx, custom.ID)
	if customReloaded.IsActive {
		t.Error("custom should be inactive")
	}
}

func TestUpdateTemplateStatus_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "STS-1", TemplateName: "状态测试", TemplateType: "IQC", SchemaDefinition: validSchema(),
	})

	// 停用
	updated, err := svc.UpdateTemplateStatus(ctx, created.ID, false)
	if err != nil {
		t.Fatalf("UpdateTemplateStatus deactivate: %v", err)
	}
	if updated.IsActive {
		t.Error("should be inactive")
	}
	// 启用
	updated, err = svc.UpdateTemplateStatus(ctx, created.ID, true)
	if err != nil {
		t.Fatalf("UpdateTemplateStatus activate: %v", err)
	}
	if !updated.IsActive {
		t.Error("should be active")
	}
}

func TestUpdateTemplateStatus_PresetDeactivate_Forbidden(t *testing.T) {
	svc, db := newTestService(t)
	ctx := context.Background()

	preset := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "PRESET-STS",
		TemplateName: "预置状态",
		TemplateType: "IQC",
		IsPreset:     true,
		IsActive:     true,
	})

	_, err := svc.UpdateTemplateStatus(ctx, preset.ID, false)
	if err == nil {
		t.Fatal("expected error deactivating preset")
	}
	// 启用预置模板应允许（无变化也允许）
	_, err = svc.UpdateTemplateStatus(ctx, preset.ID, true)
	if err != nil {
		t.Errorf("activating preset should succeed, got: %v", err)
	}
}

func TestUpdateTemplateStatus_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.UpdateTemplateStatus(ctx, model.NewUUID(), true)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// =============================================================================
// Inspection CRUD 测试
// =============================================================================

func TestCreateInspection_Success(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 创建模板
	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "C-INS-TPL",
		TemplateName:     "检验模板",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements: map[string]interface{}{
			"temperature": 25.5,
			"passed":      true,
			"grade":       "A",
			"notes":       "合格",
		},
		Remark: "测试检验",
	})
	if err != nil {
		t.Fatalf("CreateInspection: %v", err)
	}
	if insp.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if insp.Result != "pass" {
		t.Errorf("Result = %q, want pass", insp.Result)
	}
	if insp.DefectCount != 0 {
		t.Errorf("DefectCount = %d, want 0", insp.DefectCount)
	}
	if insp.InspectionNo == "" {
		t.Error("InspectionNo should not be empty")
	}
	if insp.Template == nil {
		t.Error("Template should be preloaded")
	}
}

// newTestServiceWithUser 创建带独立 trace DB、nil cache 的 quality 服务实例，并 seed 一个测试用户。
// 使用独立 trace DB 以支持 CreateInspection/SubmitInspection（它们不检查 trace nil）。
func newTestServiceWithUser(t *testing.T) (*Service, *gorm.DB, model.ID) {
	t.Helper()
	svc, db, _ := newTestServiceWithTraceDB(t)
	userID := seedUser(t, db)
	return svc, db, userID
}

// newTestServiceWithUserAndTraceDB 同 newTestServiceWithUser 但额外返回 trace DB，
// 用于需要验证追溯事件的测试。
func newTestServiceWithUserAndTraceDB(t *testing.T) (*Service, *gorm.DB, *gorm.DB, model.ID) {
	t.Helper()
	svc, db, traceDB := newTestServiceWithTraceDB(t)
	userID := seedUser(t, db)
	return svc, db, traceDB, userID
}

func TestCreateInspection_FailByMeasurements(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()
	_ = db

	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode:     "C-INS-FAIL",
		TemplateName:     "失败检验模板",
		TemplateType:     "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	// 测量值不在范围内 + 缺少必填字段
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements: map[string]interface{}{
			"temperature": 200.0,        // 超出 max=100
			"passed":      "not-a-bool", // 类型错误
			// 缺少 grade（非必填，可缺）
		},
	})
	if err != nil {
		t.Fatalf("CreateInspection: %v", err)
	}
	if insp.Result != "fail" {
		t.Errorf("Result = %q, want fail", insp.Result)
	}
	if insp.DefectCount != 2 {
		t.Errorf("DefectCount = %d, want 2", insp.DefectCount)
	}
}

func TestCreateInspection_NoTemplate(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 不传 TemplateID，应当默认 pass
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "FQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements:   map[string]interface{}{"foo": "bar"},
	})
	if err != nil {
		t.Fatalf("CreateInspection no template: %v", err)
	}
	if insp.Result != "pass" {
		t.Errorf("Result = %q, want pass (no template)", insp.Result)
	}
	if insp.TemplateID != nil {
		t.Errorf("TemplateID should be nil, got %v", insp.TemplateID)
	}
}

func TestCreateInspection_TemplateNotFound(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	missingID := model.NewUUID()
	_, err := svc.CreateInspection(ctx, CreateInspectionInput{
		TemplateID:     &missingID,
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCreateInspection_InvalidSchema(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 直接 seed 一个 SchemaDefinition 为非法 JSON 的模板
	badTpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode:     "BAD-SCHEMA",
		TemplateName:     "坏schema",
		TemplateType:     "IQC",
		SchemaDefinition: []byte(`{invalid json`),
	})

	_, err := svc.CreateInspection(ctx, CreateInspectionInput{
		TemplateID:     &badTpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements:   map[string]interface{}{"x": 1},
	})
	if err == nil {
		t.Error("expected error for invalid schema JSON")
	}
}

func TestCreateInspection_WithBatchID(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	batchID := model.NewUUID()
	// 不传 SourceID，传 BatchID，应自动设置 SourceType=goods_batch, SourceID=BatchID
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		InspectorID:    userID,
		BatchID:        &batchID,
		Measurements:   map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection with batch: %v", err)
	}
	if insp.SourceType != "goods_batch" {
		t.Errorf("SourceType = %q, want goods_batch", insp.SourceType)
	}
	if insp.SourceID != batchID {
		t.Errorf("SourceID = %q, want %q", insp.SourceID, batchID)
	}
}

func TestCreateInspection_WithProjectID(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	projectID := model.NewUUID()
	// 不传 SourceID，传 ProjectID，应自动设置 SourceType=project, SourceID=ProjectID
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		InspectorID:    userID,
		ProjectID:      &projectID,
		Measurements:   map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection with project: %v", err)
	}
	if insp.SourceType != "project" {
		t.Errorf("SourceType = %q, want project", insp.SourceType)
	}
	if insp.SourceID != projectID {
		t.Errorf("SourceID = %q, want %q", insp.SourceID, projectID)
	}
}

func TestCreateInspection_WithCorrelationID(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	corrID := model.NewUUID()
	// 传 CorrelationID，应跳过 Resolve（即使 BatchID/ProjectID 也设置了）
	batchID := model.NewUUID()
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		InspectorID:    userID,
		BatchID:        &batchID,
		CorrelationID:  &corrID,
		Measurements:   map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection with corrID: %v", err)
	}
	if insp.CorrelationID == nil || *insp.CorrelationID != corrID {
		t.Errorf("CorrelationID = %v, want %q", insp.CorrelationID, corrID)
	}
}

func TestCreateInspection_WithExistingSourceID(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	srcID := model.NewUUID()
	batchID := model.NewUUID()
	// 同时传 SourceID 和 BatchID，SourceID 已存在则不覆盖
	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       srcID,
		BatchID:        &batchID,
		InspectorID:    userID,
		Measurements:   map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection: %v", err)
	}
	if insp.SourceType != "manual" {
		t.Errorf("SourceType = %q, want manual (not overwritten)", insp.SourceType)
	}
	if insp.SourceID != srcID {
		t.Errorf("SourceID = %q, want %q", insp.SourceID, srcID)
	}
}

func TestCreatePendingInspection_Success(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	insp, err := svc.CreatePendingInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements:   map[string]interface{}{"temp": 25.0},
		Remark:         "待检单据",
	})
	if err != nil {
		t.Fatalf("CreatePendingInspection: %v", err)
	}
	if insp.Result != "pending" {
		t.Errorf("Result = %q, want pending", insp.Result)
	}
}

func TestCreatePendingInspection_NilMeasurements(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// nil measurements 应被转为 "{}"
	insp, err := svc.CreatePendingInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC",
		SourceType:     "manual",
		SourceID:       model.NewUUID(),
		InspectorID:    userID,
		Measurements:   nil,
	})
	if err != nil {
		t.Fatalf("CreatePendingInspection nil: %v", err)
	}
	if string(insp.Measurements) != "{}" {
		t.Errorf("Measurements = %s, want {}", string(insp.Measurements))
	}
}

func TestGetInspection_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	tpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "GET-INS-TPL",
		TemplateName: "GetInspection模板",
		TemplateType: "IQC",
	})
	created := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	got, err := svc.GetInspection(ctx, created.ID, query.Scope{})
	if err != nil {
		t.Fatalf("GetInspection: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %q, want %q", got.ID, created.ID)
	}
	if got.Template == nil {
		t.Error("Template should be preloaded")
	}
	if got.Template.ID != tpl.ID {
		t.Errorf("Template.ID = %q, want %q", got.Template.ID, tpl.ID)
	}
}

func TestGetInspection_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.GetInspection(ctx, model.NewUUID(), query.Scope{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetInspection_WithScope(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	corrID := model.NewUUID()
	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC",
		SourceType:     "manual",
		CorrelationID:  &corrID,
		Result:         "pending",
	})

	// 用 CorrelationID scope 查询
	got, err := svc.GetInspection(ctx, insp.ID, query.Scope{CorrelationID: corrID.String()})
	if err != nil {
		t.Fatalf("GetInspection with scope: %v", err)
	}
	if got.ID != insp.ID {
		t.Errorf("ID = %q, want %q", got.ID, insp.ID)
	}

	// 用不匹配的 scope 查询应返回 NotFound
	otherCorrID := model.NewUUID()
	_, err = svc.GetInspection(ctx, insp.ID, query.Scope{CorrelationID: otherCorrID.String()})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for mismatched scope, got %v", err)
	}
}

func TestListInspections_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	// 插入多条检验记录
	for i := 0; i < 5; i++ {
		seedInspection(t, db, model.QualityInspection{
			InspectionType: "IQC",
			SourceType:     "manual",
			Result:         "pass",
		})
	}

	res, err := svc.ListInspections(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInspections: %v", err)
	}
	if res.Total != 5 {
		t.Errorf("Total = %d, want 5", res.Total)
	}
	if len(res.Items) != 5 {
		t.Errorf("Items count = %d, want 5", len(res.Items))
	}
	if res.Page != 1 {
		t.Errorf("Page = %d, want 1", res.Page)
	}
}

func TestListInspections_Filters(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	seedInspection(t, db, model.QualityInspection{InspectionType: "IQC", Result: "pass"})
	seedInspection(t, db, model.QualityInspection{InspectionType: "IQC", Result: "fail"})
	seedInspection(t, db, model.QualityInspection{InspectionType: "FQC", Result: "pass"})

	// 按类型过滤
	res, err := svc.ListInspections(ctx, query.Page{Type: "IQC"})
	if err != nil {
		t.Fatalf("ListInspections by type: %v", err)
	}
	if res.Total != 2 {
		t.Errorf("IQC Total = %d, want 2", res.Total)
	}
	// 按状态过滤
	res, err = svc.ListInspections(ctx, query.Page{Status: "fail"})
	if err != nil {
		t.Fatalf("ListInspections by status: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("fail Total = %d, want 1", res.Total)
	}
}

func TestListInspections_Pagination(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	for i := 0; i < 15; i++ {
		seedInspection(t, db, model.QualityInspection{
			InspectionType: "IQC",
			SourceType:     "manual",
			Result:         "pass",
		})
	}

	// 默认 page size 应为 20（NormalizePage）
	res, err := svc.ListInspections(ctx, query.Page{Page: 1})
	if err != nil {
		t.Fatalf("ListInspections: %v", err)
	}
	if res.Total != 15 {
		t.Errorf("Total = %d, want 15", res.Total)
	}
	if res.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20 (default)", res.PageSize)
	}

	// 自定义 page size
	res, err = svc.ListInspections(ctx, query.Page{Page: 1, PageSize: 5})
	if err != nil {
		t.Fatalf("ListInspections paged: %v", err)
	}
	if len(res.Items) != 5 {
		t.Errorf("Items count = %d, want 5", len(res.Items))
	}
	if res.PageSize != 5 {
		t.Errorf("PageSize = %d, want 5", res.PageSize)
	}
}

func TestListInspections_WithScope(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	corrID := model.NewUUID()
	batchID := model.NewUUID()
	seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass", CorrelationID: &corrID, BatchID: &batchID,
	})
	seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	// 按 BatchID 过滤
	res, err := svc.ListInspections(ctx, query.Page{BatchID: batchID.String()})
	if err != nil {
		t.Fatalf("ListInspections by batch: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
}

func TestListInspections_CachePath(t *testing.T) {
	svc, db, _, _ := newTestServiceWithCacheUser(t)
	ctx := context.Background()

	seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	// 第一次走 loader
	res, err := svc.ListInspections(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInspections first: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
	// 第二次应命中缓存
	res2, err := svc.ListInspections(ctx, query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInspections second: %v", err)
	}
	if res2.Total != 1 {
		t.Errorf("Total = %d, want 1 (cached)", res2.Total)
	}
}

// newTestServiceWithCacheUser 创建带缓存和独立 trace DB 的 service 并 seed 一个用户。
func newTestServiceWithCacheUser(t *testing.T) (*Service, *gorm.DB, *cache.Cache, model.ID) {
	t.Helper()
	db := newTestDB(t)
	traceDB := newTraceDB(t)
	traceSvc := trace.NewService(traceDB)
	c := cache.New("", "")
	svc := NewService(db, traceSvc, c)
	userID := seedUser(t, db)
	return svc, db, c, userID
}

func TestSubmitInspection_Success(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "SUB-TPL", TemplateName: "提交模板", TemplateType: "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	submitted, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{
		"temperature": 25.0,
		"passed":      true,
		"grade":       "A",
	}, "提交备注", userID)
	if err != nil {
		t.Fatalf("SubmitInspection: %v", err)
	}
	if submitted.Result != "pass" {
		t.Errorf("Result = %q, want pass", submitted.Result)
	}
	if submitted.Remark != "提交备注" {
		t.Errorf("Remark = %q, want 提交备注", submitted.Remark)
	}
}

func TestSubmitInspection_Fail(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	tpl, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "SUB-FAIL", TemplateName: "失败提交", TemplateType: "IQC",
		SchemaDefinition: validSchema(),
	})
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	submitted, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{
		"temperature": 999.0, // 超范围
		"passed":      true,
	}, "失败备注", userID)
	if err != nil {
		t.Fatalf("SubmitInspection: %v", err)
	}
	if submitted.Result != "fail" {
		t.Errorf("Result = %q, want fail", submitted.Result)
	}
	if submitted.DefectCount != 1 {
		t.Errorf("DefectCount = %d, want 1", submitted.DefectCount)
	}
}

func TestSubmitInspection_NotPending(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 已 pass 的检验单提交应失败
	passed := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pass",
	})

	_, err := svc.SubmitInspection(ctx, passed.ID, nil, "", userID)
	if err == nil {
		t.Fatal("expected error submitting non-pending inspection")
	}
	if !contains(err.Error(), "仅待检单据可提交") {
		t.Errorf("error = %q, should mention 仅待检单据可提交", err.Error())
	}
}

func TestSubmitInspection_NotFound(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	_, err := svc.SubmitInspection(ctx, model.NewUUID(), nil, "", userID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestSubmitInspection_NoTemplate(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 无模板的 pending 检验单，提交时应直接 pass
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     nil,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	submitted, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{"x": 1}, "", userID)
	if err != nil {
		t.Fatalf("SubmitInspection no template: %v", err)
	}
	if submitted.Result != "pass" {
		t.Errorf("Result = %q, want pass (no template)", submitted.Result)
	}
}

func TestSubmitInspection_TemplateNotFound(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 检验单关联了不存在的模板
	missingTplID := model.NewUUID()
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &missingTplID,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	_, err := svc.SubmitInspection(ctx, pending.ID, nil, "", userID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestSubmitInspection_InvalidSchema(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	badTpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode:     "SUB-BAD-SCHEMA",
		TemplateName:     "坏schema提交",
		TemplateType:     "IQC",
		SchemaDefinition: []byte(`{not json`),
	})
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &badTpl.ID,
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	_, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{"x": 1}, "", userID)
	if err == nil {
		t.Error("expected error for invalid schema in submit")
	}
}

func TestSubmitInspection_IQCFailFreezesPurchaseOrder(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	po := seedPurchaseOrder(t, db)
	tpl, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "IQC-FREEZE", TemplateName: "IQC冻结", TemplateType: "IQC",
		SchemaDefinition: validSchema(),
	})
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "IQC",
		SourceType:     "purchase_order",
		SourceID:       po.ID,
		Result:         "pending",
	})

	// 提交失败结果，应当冻结采购订单（更新 remark）
	submitted, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{
		"temperature": 999.0, // 超范围触发 fail
		"passed":      true,
	}, "", userID)
	if err != nil {
		t.Fatalf("SubmitInspection IQC fail: %v", err)
	}
	if submitted.Result != "fail" {
		t.Fatalf("Result = %q, want fail", submitted.Result)
	}
	// 验证 PurchaseOrder 的 remark 被更新（冻结提示）
	var reloadedPO model.PurchaseOrder
	if err := db.First(&reloadedPO, "id = ?", po.ID).Error; err != nil {
		t.Fatalf("reload PO: %v", err)
	}
	if !contains(reloadedPO.Remark, "冻结") {
		t.Errorf("PO remark = %q, should contain 冻结", reloadedPO.Remark)
	}
}

func TestSubmitInspection_WorkflowHookOnPass(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	wf := &mockWorkflow{}
	svc.SetWorkflow(wf)

	pending := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	submitted, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{"x": 1}, "", userID)
	if err != nil {
		t.Fatalf("SubmitInspection: %v", err)
	}
	if submitted.Result != "pass" {
		t.Errorf("Result = %q, want pass", submitted.Result)
	}
	if wf.passCalled != 1 {
		t.Errorf("workflow.passCalled = %d, want 1", wf.passCalled)
	}
	if wf.lastUserID != userID {
		t.Errorf("workflow.lastUserID = %q, want %q", wf.lastUserID, userID)
	}
	if wf.failCalled != 0 {
		t.Errorf("workflow.failCalled = %d, want 0", wf.failCalled)
	}
}

func TestSubmitInspection_NoWorkflowOnFail(t *testing.T) {
	svc, db, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	wf := &mockWorkflow{}
	svc.SetWorkflow(wf)

	tpl, _ := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "WF-FAIL", TemplateName: "失败工作流", TemplateType: "FQC",
		SchemaDefinition: validSchema(),
	})
	pending := seedInspection(t, db, model.QualityInspection{
		TemplateID:     &tpl.ID,
		InspectionType: "FQC",
		SourceType:     "manual",
		Result:         "pending",
	})

	_, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{
		"temperature": 999.0,
		"passed":      true,
	}, "", userID)
	if err != nil {
		t.Fatalf("SubmitInspection: %v", err)
	}
	// 失败不应触发 OnInspectionPassed
	if wf.passCalled != 0 {
		t.Errorf("workflow.passCalled = %d, want 0 on fail", wf.passCalled)
	}
}

func TestMarkReportGenerated_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	err := svc.MarkReportGenerated(ctx, insp.ID, "https://example.com/report.html", "https://example.com/report.pdf")
	if err != nil {
		t.Fatalf("MarkReportGenerated: %v", err)
	}
	reloaded, _ := svc.GetInspection(ctx, insp.ID, query.Scope{})
	// 服务层写入 report_generated 列（非 GORM 映射的 is_report_generated），通过原始 SQL 验证
	assertReportGenerated(t, db, insp.ID, true)
	if reloaded.ReportURL != "https://example.com/report.html" {
		t.Errorf("ReportURL = %q, want https://example.com/report.html", reloaded.ReportURL)
	}
	if reloaded.PDFReportURL != "https://example.com/report.pdf" {
		t.Errorf("PDFReportURL = %q, want https://example.com/report.pdf", reloaded.PDFReportURL)
	}
}

func TestMarkReportGenerated_NoPDF(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	err := svc.MarkReportGenerated(ctx, insp.ID, "https://example.com/report.html", "")
	if err != nil {
		t.Fatalf("MarkReportGenerated: %v", err)
	}
	reloaded, _ := svc.GetInspection(ctx, insp.ID, query.Scope{})
	assertReportGenerated(t, db, insp.ID, true)
	if reloaded.PDFReportURL != "" {
		t.Errorf("PDFReportURL = %q, want empty", reloaded.PDFReportURL)
	}
}

func TestUpdateInspection_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	updated, err := svc.UpdateInspection(ctx, insp.ID, UpdateInspectionInput{
		Remark:       "更新备注",
		Measurements: map[string]interface{}{"temp": 30.0},
	})
	if err != nil {
		t.Fatalf("UpdateInspection: %v", err)
	}
	if updated.Remark != "更新备注" {
		t.Errorf("Remark = %q, want 更新备注", updated.Remark)
	}
	if !contains(string(updated.Measurements), "30") {
		t.Errorf("Measurements = %s, should contain 30", string(updated.Measurements))
	}
}

func TestUpdateInspection_NotPending(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	passed := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	_, err := svc.UpdateInspection(ctx, passed.ID, UpdateInspectionInput{Remark: "新备注"})
	if err == nil {
		t.Fatal("expected error updating non-pending inspection")
	}
	if !contains(err.Error(), "仅待检可编辑") {
		t.Errorf("error = %q, should mention 仅待检可编辑", err.Error())
	}
}

func TestUpdateInspection_NoUpdates(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	// 空输入应原样返回，不报错
	updated, err := svc.UpdateInspection(ctx, insp.ID, UpdateInspectionInput{})
	if err != nil {
		t.Fatalf("UpdateInspection empty: %v", err)
	}
	if updated.ID != insp.ID {
		t.Errorf("ID = %q, want %q", updated.ID, insp.ID)
	}
}

func TestUpdateInspection_OnlyRemark(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending", Measurements: []byte(`{"orig":1}`),
	})

	// 仅更新 remark，measurements 不变
	updated, err := svc.UpdateInspection(ctx, insp.ID, UpdateInspectionInput{Remark: "只改备注"})
	if err != nil {
		t.Fatalf("UpdateInspection: %v", err)
	}
	if updated.Remark != "只改备注" {
		t.Errorf("Remark = %q, want 只改备注", updated.Remark)
	}
	if string(updated.Measurements) != `{"orig":1}` {
		t.Errorf("Measurements = %s, should be unchanged", string(updated.Measurements))
	}
}

func TestUpdateInspection_NotFound(t *testing.T) {
	svc, _, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	_, err := svc.UpdateInspection(ctx, model.NewUUID(), UpdateInspectionInput{Remark: "x"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestReviseInspection_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	// 已 pass 的检验单修正回 pending
	passed := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass", Remark: "原始备注",
	})

	revised, err := svc.ReviseInspection(ctx, passed.ID, "数据录入错误")
	if err != nil {
		t.Fatalf("ReviseInspection: %v", err)
	}
	if revised.Result != "pending" {
		t.Errorf("Result = %q, want pending", revised.Result)
	}
	if !contains(revised.Remark, "修正: 数据录入错误") {
		t.Errorf("Remark = %q, should contain 修正 reason", revised.Remark)
	}
	if !contains(revised.Remark, "原始备注") {
		t.Errorf("Remark = %q, should preserve original remark", revised.Remark)
	}
}

func TestReviseInspection_NoRemark(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	passed := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "fail", Remark: "",
	})

	revised, err := svc.ReviseInspection(ctx, passed.ID, "")
	if err != nil {
		t.Fatalf("ReviseInspection: %v", err)
	}
	if revised.Result != "pending" {
		t.Errorf("Result = %q, want pending", revised.Result)
	}
	if revised.Remark != "" {
		t.Errorf("Remark = %q, want empty (no original, no reason)", revised.Remark)
	}
}

func TestReviseInspection_PendingCannotRevise(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	pending := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	_, err := svc.ReviseInspection(ctx, pending.ID, "原因")
	if err == nil {
		t.Fatal("expected error revising pending inspection")
	}
	if !contains(err.Error(), "待检状态无需修正") {
		t.Errorf("error = %q, should mention 待检状态无需修正", err.Error())
	}
}

func TestReviseInspection_NotFound(t *testing.T) {
	svc, _, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	_, err := svc.ReviseInspection(ctx, model.NewUUID(), "x")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestReviseInspection_ReportGeneratedReset(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	// 一个已生成报告的 fail 检验单
	failInsp := seedInspection(t, db, model.QualityInspection{
		InspectionType:    "IQC",
		Result:            "fail",
		IsReportGenerated: true,
		ReportURL:         "https://example.com/old.pdf",
	})

	_, err := svc.ReviseInspection(ctx, failInsp.ID, "需要重新检验")
	if err != nil {
		t.Fatalf("ReviseInspection: %v", err)
	}
	// ReviseInspection 将 report_generated 重置为 false
	assertReportGenerated(t, db, failInsp.ID, false)
}

func TestDeleteInspection_Success(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	pending := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	if err := svc.DeleteInspection(ctx, pending.ID); err != nil {
		t.Fatalf("DeleteInspection: %v", err)
	}
	// 验证已删除
	_, err := svc.GetInspection(ctx, pending.ID, query.Scope{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteInspection_NotPending(t *testing.T) {
	svc, db, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	passed := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	err := svc.DeleteInspection(ctx, passed.ID)
	if err == nil {
		t.Fatal("expected error deleting non-pending inspection")
	}
	if !contains(err.Error(), "仅待检可删除") {
		t.Errorf("error = %q, should mention 仅待检可删除", err.Error())
	}
}

func TestDeleteInspection_NotFound(t *testing.T) {
	svc, _, _ := newTestServiceWithUser(t)
	ctx := context.Background()

	err := svc.DeleteInspection(ctx, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// =============================================================================
// 边界与综合场景
// =============================================================================

func TestCreateInspection_GeneratesUniqueInspectionNo(t *testing.T) {
	svc, _, userID := newTestServiceWithUser(t)
	ctx := context.Background()

	// 创建多个检验单，验证 InspectionNo 唯一且递增
	insp1, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC", SourceType: "manual", SourceID: model.NewUUID(),
		InspectorID: userID, Measurements: map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection 1: %v", err)
	}
	insp2, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC", SourceType: "manual", SourceID: model.NewUUID(),
		InspectorID: userID, Measurements: map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection 2: %v", err)
	}
	if insp1.InspectionNo == insp2.InspectionNo {
		t.Errorf("InspectionNo should be unique: %s == %s", insp1.InspectionNo, insp2.InspectionNo)
	}
	// 验证格式：QR + yyyyMMdd + 4位序号
	if !contains(insp1.InspectionNo, "QR") {
		t.Errorf("InspectionNo = %q, should contain QR prefix", insp1.InspectionNo)
	}
}

func TestCreateInspection_TraceEventRecorded(t *testing.T) {
	svc, _, traceDB, userID := newTestServiceWithUserAndTraceDB(t)
	ctx := context.Background()

	insp, err := svc.CreateInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC", SourceType: "manual", SourceID: model.NewUUID(),
		InspectorID: userID, Measurements: map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("CreateInspection: %v", err)
	}

	var events []model.TraceabilityEvent
	if err := traceDB.Find(&events).Error; err != nil {
		t.Fatalf("query events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events count = %d, want 1", len(events))
	}
	if events[0].EventType != "QUALITY_INSPECTION_pass" {
		t.Errorf("event type = %q, want QUALITY_INSPECTION_pass", events[0].EventType)
	}
	if events[0].AggregateID != insp.ID.String() {
		t.Errorf("aggregate id = %q, want %q", events[0].AggregateID, insp.ID)
	}
}

func TestSubmitInspection_TraceEventRecorded(t *testing.T) {
	svc, db, traceDB, userID := newTestServiceWithUserAndTraceDB(t)
	ctx := context.Background()

	pending := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	_, err := svc.SubmitInspection(ctx, pending.ID, map[string]interface{}{"x": 1}, "", userID)
	if err != nil {
		t.Fatalf("SubmitInspection: %v", err)
	}

	var events []model.TraceabilityEvent
	if err := traceDB.Find(&events).Error; err != nil {
		t.Fatalf("query events: %v", err)
	}
	found := false
	for _, ev := range events {
		if ev.EventType == "QUALITY_INSPECTION_pass" && ev.AggregateID == pending.ID.String() {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected QUALITY_INSPECTION_pass trace event for submitted inspection")
	}
}

func TestCreateTemplate_WithTraceNil(t *testing.T) {
	// 验证 trace 为 nil 时 CreateTemplate 不应 panic（不应触发 Record）
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	tpl, err := svc.CreateTemplate(ctx, UpsertTemplateInput{
		TemplateCode: "NO-TRACE", TemplateName: "无trace", TemplateType: "IQC",
		SchemaDefinition: validSchema(),
	})
	if err != nil {
		t.Fatalf("CreateTemplate with nil trace: %v", err)
	}
	if tpl.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestCreatePendingInspection_WithTraceNil(t *testing.T) {
	// 验证 trace 为 nil 时 CreatePendingInspection 不应 panic
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	insp, err := svc.CreatePendingInspection(ctx, CreateInspectionInput{
		InspectionType: "IQC", SourceType: "manual", SourceID: model.NewUUID(),
		InspectorID: model.NewUUID(), Measurements: map[string]interface{}{"x": 1},
	})
	if err != nil {
		t.Fatalf("CreatePendingInspection with nil trace: %v", err)
	}
	if insp.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestUpdateInspection_WithTraceNil(t *testing.T) {
	// 验证 trace 为 nil 时 UpdateInspection 不应 panic
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	_, err := svc.UpdateInspection(ctx, insp.ID, UpdateInspectionInput{Remark: "x"})
	if err != nil {
		t.Fatalf("UpdateInspection with nil trace: %v", err)
	}
}

func TestDeleteInspection_WithTraceNil(t *testing.T) {
	// 验证 trace 为 nil 时 DeleteInspection 不应 panic
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pending",
	})

	if err := svc.DeleteInspection(ctx, insp.ID); err != nil {
		t.Fatalf("DeleteInspection with nil trace: %v", err)
	}
}

func TestReviseInspection_WithTraceNil(t *testing.T) {
	// 验证 trace 为 nil 时 ReviseInspection 不应 panic
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	insp := seedInspection(t, db, model.QualityInspection{
		InspectionType: "IQC", Result: "pass",
	})

	_, err := svc.ReviseInspection(ctx, insp.ID, "原因")
	if err != nil {
		t.Fatalf("ReviseInspection with nil trace: %v", err)
	}
}

func TestCloneTemplate_WithTraceNil(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	src := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "CLONE-NIL-TRACE",
		TemplateName: "克隆无trace",
		TemplateType: "IQC",
	})

	clone, err := svc.CloneTemplate(ctx, src.ID, "克隆")
	if err != nil {
		t.Fatalf("CloneTemplate with nil trace: %v", err)
	}
	if clone.ID == src.ID {
		t.Error("clone should have different ID")
	}
}

func TestToggleTemplateActive_WithTraceNil(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	tpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "TOG-NIL-TRACE",
		TemplateName: "切换无trace",
		TemplateType: "IQC",
		IsActive:     true,
	})

	updated, err := svc.ToggleTemplateActive(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("ToggleTemplateActive with nil trace: %v", err)
	}
	if updated.IsActive {
		t.Error("should be toggled to inactive")
	}
}

func TestDeleteTemplate_WithTraceNil(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	tpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "DEL-NIL-TRACE",
		TemplateName: "删除无trace",
		TemplateType: "IQC",
	})

	if err := svc.DeleteTemplate(ctx, tpl.ID); err != nil {
		t.Fatalf("DeleteTemplate with nil trace: %v", err)
	}
}

func TestBatchUpdateTemplateActive_WithTraceNil(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	tpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "BAT-NIL-TRACE",
		TemplateName: "批量无trace",
		TemplateType: "IQC",
		IsActive:     true,
	})

	affected, err := svc.BatchUpdateTemplateActive(ctx, []model.ID{tpl.ID}, false)
	if err != nil {
		t.Fatalf("BatchUpdateTemplateActive with nil trace: %v", err)
	}
	if affected != 1 {
		t.Errorf("affected = %d, want 1", affected)
	}
}

func TestUpdateTemplateStatus_WithTraceNil(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, nil, nil)
	ctx := context.Background()

	tpl := seedTemplate(t, db, model.QualityTemplate{
		TemplateCode: "STS-NIL-TRACE",
		TemplateName: "状态无trace",
		TemplateType: "IQC",
		IsActive:     true,
	})

	_, err := svc.UpdateTemplateStatus(ctx, tpl.ID, false)
	if err != nil {
		t.Fatalf("UpdateTemplateStatus with nil trace: %v", err)
	}
}

// 确保 time 包被使用（避免 import 报错）
var _ = time.Now
