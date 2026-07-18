package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"gorm.io/gorm"
)

func init() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
}

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()
	adminID := model.NewID("USER-ADMIN")
	now := time.Now()

	seedOrganizations(ctx, database, now)
	seedWarehouses(ctx, database, now)
	seedEntityTypes(ctx, database, now)
	seedEntityCapabilities(ctx, database, now)
	seedEntityLinks(ctx, database, now)
	seedProcessFlows(ctx, database, now)
	seedDashboardWidgets(ctx, database, now)
	seedDisplayLabels(ctx, database, now)
	seedImportExportTemplates(ctx, database, now)
	seedFieldModules(ctx, database, now)
	seedContractExtensions(ctx, database, adminID, now)
	seedInvoiceExtensions(ctx, database, now)
	seedDeliveryExtensions(ctx, database, now)
	seedEquipmentRecords(ctx, database, now)
	seedInventoryTransactions(ctx, database, adminID, now)
	seedTransferOrders(ctx, database, adminID, now)
	seedBusinessObjectReports(ctx, database, adminID, now)
	seedTemplateBindings(ctx, database, adminID, now)
	seedAuditLogs(ctx, database, adminID, now)
	seedTestLogs(ctx, database, now)
	seedMoreTemplates(ctx, database, adminID, now)
	seedMoreInvoiceData(ctx, database, adminID, now)
	seedMoreSignatureData(ctx, database, adminID, now)

	log.Println("=== 综合种子数据创建完成 ===")
}

// ==================== 1. 组织架构 ====================
func seedOrganizations(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.Organization{}).Count(&count)
	if count >= 5 { log.Printf("organizations: %d 条，跳过", count); return }

	orgs := []model.Organization{
		{ID: model.NewID("ORG-001"), Code: "ORG-HQ", Name: "智造集团总部", IsActive: true},
		{ID: model.NewID("ORG-002"), Code: "ORG-EP", Name: "电力事业部", IsActive: true},
		{ID: model.NewID("ORG-003"), Code: "ORG-MFG", Name: "智能制造事业部", IsActive: true},
		{ID: model.NewID("ORG-004"), Code: "ORG-RD", Name: "研发中心", IsActive: true},
		{ID: model.NewID("ORG-005"), Code: "ORG-SVC", Name: "运维服务中心", IsActive: true},
		{ID: model.NewID("ORG-006"), Code: "ORG-QC", Name: "质量管理部", IsActive: true},
	}
	for _, org := range orgs {
		org.CreatedAt = now; org.UpdatedAt = now
		db.Where("code = ?", org.Code).FirstOrCreate(&org)
	}
	log.Printf("organizations: %d 条", countOrMore(db, &model.Organization{}))
}

// ==================== 2. 仓库 ====================
func seedWarehouses(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.Warehouse{}).Count(&count)
	if count >= 5 { log.Printf("warehouses: %d 条，跳过", count); return }

	whs := []model.Warehouse{
		{ID: model.NewID("WH-001"), Code: "WH-MAIN", Name: "主仓库", Type: "main", IsActive: true},
		{ID: model.NewID("WH-002"), Code: "WH-RAW", Name: "原材料仓库", Type: "raw", IsActive: true},
		{ID: model.NewID("WH-003"), Code: "WH-FG", Name: "成品仓库", Type: "finished", IsActive: true},
		{ID: model.NewID("WH-004"), Code: "WH-SPARE", Name: "备品备件库", Type: "spare", IsActive: true},
		{ID: model.NewID("WH-005"), Code: "WH-RETURN", Name: "退货/报废仓库", Type: "return", IsActive: true},
	}
	for _, wh := range whs {
		wh.CreatedAt = now; wh.UpdatedAt = now
		db.Where("code = ?", wh.Code).FirstOrCreate(&wh)
	}
	log.Printf("warehouses: %d 条", countOrMore(db, &model.Warehouse{}))
}

// ==================== 3. 实体类型字典 ====================
func seedEntityTypes(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EntityType{}).Count(&count)
	if count > 0 { log.Printf("entity_types: %d 条，跳过", count); return }

	types := []model.EntityType{
		{ID: model.NewID("ET-001"), EntityKey: "project", Label: "项目", Category: "core", TableRef: "projects", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: true, Icon: "project", SortOrder: 1},
		{ID: model.NewID("ET-002"), EntityKey: "contract", Label: "合同", Category: "business", TableRef: "contracts", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: true, Icon: "contract", SortOrder: 2},
		{ID: model.NewID("ET-003"), EntityKey: "purchase_order", Label: "采购订单", Category: "business", TableRef: "purchase_orders", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: true, Icon: "purchase", SortOrder: 3},
		{ID: model.NewID("ET-004"), EntityKey: "sales_order", Label: "销售订单", Category: "business", TableRef: "sales_orders", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: true, Icon: "sales", SortOrder: 4},
		{ID: model.NewID("ET-005"), EntityKey: "invoice", Label: "发票", Category: "finance", TableRef: "invoices", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "invoice", SortOrder: 5},
		{ID: model.NewID("ET-006"), EntityKey: "shipment", Label: "发货单", Category: "logistics", TableRef: "shipments", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "shipment", SortOrder: 6},
		{ID: model.NewID("ET-007"), EntityKey: "customer", Label: "客户", Category: "crm", TableRef: "customers", PKColumn: "id", HasReport: true, HasTemplate: false, HasProcess: false, Icon: "customer", SortOrder: 7},
		{ID: model.NewID("ET-008"), EntityKey: "supplier", Label: "供应商", Category: "crm", TableRef: "suppliers", PKColumn: "id", HasReport: true, HasTemplate: false, HasProcess: false, Icon: "supplier", SortOrder: 8},
		{ID: model.NewID("ET-009"), EntityKey: "material", Label: "物料", Category: "catalog", TableRef: "materials", PKColumn: "id", HasReport: true, HasTemplate: false, HasProcess: false, Icon: "material", SortOrder: 9},
		{ID: model.NewID("ET-010"), EntityKey: "production_order", Label: "生产订单", Category: "production", TableRef: "production_orders", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: true, Icon: "production", SortOrder: 10},
		{ID: model.NewID("ET-011"), EntityKey: "quality_inspection", Label: "质检报告", Category: "quality", TableRef: "quality_inspections", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "quality", SortOrder: 11},
		{ID: model.NewID("ET-012"), EntityKey: "delivery_receipt", Label: "交付签收单", Category: "field", TableRef: "delivery_receipts", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "delivery", SortOrder: 12},
		{ID: model.NewID("ET-013"), EntityKey: "field_document", Label: "现场文档", Category: "field", TableRef: "field_documents", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "field", SortOrder: 13},
		{ID: model.NewID("ET-014"), EntityKey: "asset", Label: "资产", Category: "finance", TableRef: "assets", PKColumn: "id", HasReport: true, HasTemplate: true, HasProcess: false, Icon: "asset", SortOrder: 14},
		{ID: model.NewID("ET-015"), EntityKey: "bom", Label: "BOM", Category: "engineering", TableRef: "boms", PKColumn: "id", HasReport: true, HasTemplate: false, HasProcess: false, Icon: "bom", SortOrder: 15},
	}
	for _, et := range types {
		et.CreatedAt = now; et.UpdatedAt = now
		db.Where("entity_key = ?", et.EntityKey).FirstOrCreate(&et)
	}
	log.Printf("entity_types: %d 条", countOrMore(db, &model.EntityType{}))
}

// ==================== 4. 实体能力 ====================
func seedEntityCapabilities(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EntityCapability{}).Count(&count)
	if count >= 5 { log.Printf("entity_capabilities: %d 条，跳过", count); return }

	caps := []model.EntityCapability{
		{ID: model.NewID("EC-001"), EntityType: "project", CapabilityKey: "create", CapabilityName: "创建项目", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-002"), EntityType: "project", CapabilityKey: "edit", CapabilityName: "编辑项目", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-003"), EntityType: "project", CapabilityKey: "delete", CapabilityName: "删除项目", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-004"), EntityType: "contract", CapabilityKey: "sign", CapabilityName: "签署合同", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-005"), EntityType: "contract", CapabilityKey: "archive", CapabilityName: "归档合同", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-006"), EntityType: "invoice", CapabilityKey: "issue", CapabilityName: "开具发票", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-007"), EntityType: "invoice", CapabilityKey: "verify", CapabilityName: "验真发票", CapabilityType: "action", IsActive: true},
		{ID: model.NewID("EC-008"), EntityType: "shipment", CapabilityKey: "confirm", CapabilityName: "确认收货", CapabilityType: "action", IsActive: true},
	}
	for _, c := range caps {
		c.CreatedAt = now; c.UpdatedAt = now
		db.Where("entity_type = ? AND capability_key = ?", c.EntityType, c.CapabilityKey).FirstOrCreate(&c)
	}
	log.Printf("entity_capabilities: %d 条", countOrMore(db, &model.EntityCapability{}))
}

// ==================== 5. 实体链接 ====================
func seedEntityLinks(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EntityLink{}).Count(&count)
	if count >= 5 { log.Printf("entity_links: %d 条，跳过", count); return }

	links := []model.EntityLink{
		{ID: model.NewID("EL-001"), SourceEntityType: "project", TargetEntityType: "contract", LinkType: "one_to_many", LinkName: "项目合同", DisplayOrder: 1, IsActive: true},
		{ID: model.NewID("EL-002"), SourceEntityType: "contract", TargetEntityType: "invoice", LinkType: "one_to_many", LinkName: "合同发票", DisplayOrder: 2, IsActive: true},
		{ID: model.NewID("EL-003"), SourceEntityType: "sales_order", TargetEntityType: "shipment", LinkType: "one_to_many", LinkName: "订单发货", DisplayOrder: 3, IsActive: true},
		{ID: model.NewID("EL-004"), SourceEntityType: "shipment", TargetEntityType: "delivery_receipt", LinkType: "one_to_one", LinkName: "发货签收", DisplayOrder: 4, IsActive: true},
		{ID: model.NewID("EL-005"), SourceEntityType: "purchase_order", TargetEntityType: "inventory", LinkType: "one_to_many", LinkName: "采购入库", DisplayOrder: 5, IsActive: true},
	}
	for _, l := range links {
		l.CreatedAt = now; l.UpdatedAt = now
		db.Where("source_entity_type = ? AND target_entity_type = ?", l.SourceEntityType, l.TargetEntityType).FirstOrCreate(&l)
	}
	log.Printf("entity_links: %d 条", countOrMore(db, &model.EntityLink{}))
}

// ==================== 6. 流程定义 ====================
func seedProcessFlows(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.ProcessFlow{}).Count(&count)
	if count >= 5 { log.Printf("process_flows: %d 条，跳过", count); return }

	stages := func(s ...string) string { b, _ := json.Marshal(s); return string(b) }
	transitions := func(t map[string]string) string { b, _ := json.Marshal(t); return string(b) }

	flows := []model.ProcessFlow{
		{ID: model.NewID("PF-001"), FlowKey: "project_lifecycle", FlowName: "项目全生命周期", FlowType: "project", Stages: stages("立项", "执行", "验收", "结项"), Transitions: transitions(map[string]string{"立项": "执行", "执行": "验收", "验收": "结项"}), IsDefault: true, IsActive: true},
		{ID: model.NewID("PF-002"), FlowKey: "contract_approval", FlowName: "合同审批流程", FlowType: "approval", Stages: stages("草拟", "法务审核", "财务审核", "领导审批", "签署", "归档"), Transitions: transitions(map[string]string{"草拟": "法务审核", "法务审核": "财务审核", "财务审核": "领导审批", "领导审批": "签署", "签署": "归档"}), IsDefault: true, IsActive: true},
		{ID: model.NewID("PF-003"), FlowKey: "invoice_cycle", FlowName: "发票全生命周期", FlowType: "finance", Stages: stages("开票申请", "开具", "交付", "签收", "归档"), Transitions: transitions(map[string]string{"开票申请": "开具", "开具": "交付", "交付": "签收", "签收": "归档"}), IsDefault: false, IsActive: true},
		{ID: model.NewID("PF-004"), FlowKey: "purchase_procurement", FlowName: "采购到付款流程", FlowType: "procurement", Stages: stages("需求", "询价", "下单", "收货", "付款"), Transitions: transitions(map[string]string{"需求": "询价", "询价": "下单", "下单": "收货", "收货": "付款"}), IsDefault: false, IsActive: true},
		{ID: model.NewID("PF-005"), FlowKey: "production_planning", FlowName: "生产计划流程", FlowType: "production", Stages: stages("计划", "排产", "执行", "质检", "入库"), Transitions: transitions(map[string]string{"计划": "排产", "排产": "执行", "执行": "质检", "质检": "入库"}), IsDefault: false, IsActive: true},
	}
	for _, f := range flows {
		f.CreatedAt = now; f.UpdatedAt = now
		db.Where("flow_key = ?", f.FlowKey).FirstOrCreate(&f)
	}
	log.Printf("process_flows: %d 条", countOrMore(db, &model.ProcessFlow{}))
}

// ==================== 7. 仪表盘组件 ====================
func seedDashboardWidgets(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.DashboardWidget{}).Count(&count)
	if count > 0 { log.Printf("dashboard_widgets: %d 条，跳过", count); return }

	widgets := []model.DashboardWidget{
		{ID: model.NewID("DW-001"), WidgetKey: "project_overview", WidgetName: "项目概览", WidgetType: "stats_card", DataSource: "projects", ConfigJSON: `{"title":"项目概览","metrics":["total","active","completed"]}`, RefreshInterval: 60, SortOrder: 1, IsActive: true},
		{ID: model.NewID("DW-002"), WidgetKey: "revenue_chart", WidgetName: "收入趋势", WidgetType: "line_chart", DataSource: "invoices", ConfigJSON: `{"title":"月度收入趋势"}`, RefreshInterval: 300, SortOrder: 2, IsActive: true},
		{ID: model.NewID("DW-003"), WidgetKey: "contract_status", WidgetName: "合同状态分布", WidgetType: "pie_chart", DataSource: "contracts", ConfigJSON: `{"title":"合同状态分布"}`, RefreshInterval: 120, SortOrder: 3, IsActive: true},
		{ID: model.NewID("DW-004"), WidgetKey: "pending_tasks", WidgetName: "待办事项", WidgetType: "todo_list", DataSource: "approval_records", ConfigJSON: `{"title":"待办事项","limit":10}`, RefreshInterval: 30, SortOrder: 4, IsActive: true},
		{ID: model.NewID("DW-005"), WidgetKey: "inventory_alert", WidgetName: "库存预警", WidgetType: "alert_list", DataSource: "inventory", ConfigJSON: `{"title":"库存预警"}`, RefreshInterval: 60, SortOrder: 5, IsActive: true},
		{ID: model.NewID("DW-006"), WidgetKey: "production_status", WidgetName: "生产状态", WidgetType: "gantt_chart", DataSource: "production_orders", ConfigJSON: `{"title":"生产进度"}`, RefreshInterval: 120, SortOrder: 6, IsActive: true},
	}
	for _, w := range widgets {
		w.CreatedAt = now; w.UpdatedAt = now
		db.Where("widget_key = ?", w.WidgetKey).FirstOrCreate(&w)
	}
	log.Printf("dashboard_widgets: %d 条", countOrMore(db, &model.DashboardWidget{}))
}

// ==================== 8. 显示标签 ====================
func seedDisplayLabels(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.DisplayLabel{}).Count(&count)
	if count > 0 { log.Printf("display_labels: %d 条，跳过", count); return }

	labels := []model.DisplayLabel{
		{ID: model.NewID("DL-001"), EntityType: "project", FieldName: "code", LabelText: "项目编号", LabelType: "field", DisplayOrder: 1, IsActive: true},
		{ID: model.NewID("DL-002"), EntityType: "project", FieldName: "name", LabelText: "项目名称", LabelType: "field", DisplayOrder: 2, IsActive: true},
		{ID: model.NewID("DL-003"), EntityType: "project", FieldName: "status", LabelText: "项目状态", LabelType: "field", DisplayOrder: 3, IsActive: true},
		{ID: model.NewID("DL-004"), EntityType: "contract", FieldName: "contract_no", LabelText: "合同编号", LabelType: "field", DisplayOrder: 1, IsActive: true},
		{ID: model.NewID("DL-005"), EntityType: "contract", FieldName: "contract_name", LabelText: "合同名称", LabelType: "field", DisplayOrder: 2, IsActive: true},
		{ID: model.NewID("DL-006"), EntityType: "contract", FieldName: "total_amount", LabelText: "合同金额", LabelType: "field", DisplayOrder: 3, IsActive: true},
		{ID: model.NewID("DL-007"), EntityType: "invoice", FieldName: "invoice_no", LabelText: "发票号码", LabelType: "field", DisplayOrder: 1, IsActive: true},
		{ID: model.NewID("DL-008"), EntityType: "invoice", FieldName: "total_amount", LabelText: "发票金额", LabelType: "field", DisplayOrder: 2, IsActive: true},
		{ID: model.NewID("DL-009"), EntityType: "customer", FieldName: "name", LabelText: "客户名称", LabelType: "field", DisplayOrder: 1, IsActive: true},
		{ID: model.NewID("DL-010"), EntityType: "supplier", FieldName: "name", LabelText: "供应商名称", LabelType: "field", DisplayOrder: 1, IsActive: true},
	}
	for _, l := range labels {
		l.CreatedAt = now; l.UpdatedAt = now
		db.Where("entity_type = ? AND field_name = ?", l.EntityType, l.FieldName).FirstOrCreate(&l)
	}
	log.Printf("display_labels: %d 条", countOrMore(db, &model.DisplayLabel{}))
}

// ==================== 9. 导入导出模板 ====================
func seedImportExportTemplates(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.ImportExportTemplate{}).Count(&count)
	if count > 0 { log.Printf("import_export_templates: %d 条，跳过", count); return }

	templates := []model.ImportExportTemplate{
		{ID: model.NewID("IET-001"), TemplateKey: "import_project", TemplateName: "项目导入模板", EntityType: "project", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"项目编号","required":true},{"field":"name","label":"项目名称","required":true}]`, IsDefault: true, IsActive: true},
		{ID: model.NewID("IET-002"), TemplateKey: "export_project", TemplateName: "项目导出模板", EntityType: "project", TemplateType: "export", ColumnConfig: `[{"field":"code","label":"项目编号"},{"field":"name","label":"项目名称"},{"field":"status","label":"状态"}]`, IsDefault: true, IsActive: true},
		{ID: model.NewID("IET-003"), TemplateKey: "import_material", TemplateName: "物料导入模板", EntityType: "material", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"物料编码","required":true},{"field":"name","label":"物料名称","required":true}]`, IsDefault: true, IsActive: true},
		{ID: model.NewID("IET-004"), TemplateKey: "export_invoice", TemplateName: "发票导出模板", EntityType: "invoice", TemplateType: "export", ColumnConfig: `[{"field":"invoice_no","label":"发票号"},{"field":"total_amount","label":"金额"}]`, IsDefault: true, IsActive: true},
		{ID: model.NewID("IET-005"), TemplateKey: "import_customer", TemplateName: "客户导入模板", EntityType: "customer", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"客户编码","required":true},{"field":"name","label":"客户名称","required":true}]`, IsDefault: true, IsActive: true},
	}
	for _, t := range templates {
		t.CreatedAt = now; t.UpdatedAt = now
		db.Where("template_key = ?", t.TemplateKey).FirstOrCreate(&t)
	}
	log.Printf("import_export_templates: %d 条", countOrMore(db, &model.ImportExportTemplate{}))
}

// ==================== 10. 现场模块 ====================
func seedFieldModules(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.FieldModule{}).Count(&count)
	if count > 0 { log.Printf("field_modules: %d 条，跳过", count); return }

	modules := []model.FieldModule{
		{ID: model.NewID("FM-001"), ModuleKey: "delivery_receipt", ModuleName: "交付签收", ModuleType: "field", Icon: "delivery", SortOrder: 1, IsActive: true, SchemaDefinition: `{"fields":[{"key":"shipment_no","type":"string","label":"发货单号"}]}`},
		{ID: model.NewID("FM-002"), ModuleKey: "installation", ModuleName: "安装调试", ModuleType: "field", Icon: "installation", SortOrder: 2, IsActive: true, SchemaDefinition: `{"fields":[{"key":"technician","type":"string","label":"工程师"}]}`},
		{ID: model.NewID("FM-003"), ModuleKey: "acceptance", ModuleName: "验收上线", ModuleType: "field", Icon: "acceptance", SortOrder: 3, IsActive: true, SchemaDefinition: `{"fields":[{"key":"signoff_by","type":"string","label":"验收人"}]}`},
		{ID: model.NewID("FM-004"), ModuleKey: "asset", ModuleName: "资产管理", ModuleType: "field", Icon: "asset", SortOrder: 4, IsActive: true, SchemaDefinition: `{"fields":[{"key":"asset_name","type":"string","label":"资产名称"}]}`},
	}
	for _, m := range modules {
		m.CreatedAt = now; m.UpdatedAt = now
		db.Where("module_key = ?", m.ModuleKey).FirstOrCreate(&m)
	}
	log.Printf("field_modules: %d 条", countOrMore(db, &model.FieldModule{}))
}

// ==================== 11. 合同扩展 ====================
func seedContractExtensions(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var contracts []model.Contract
	db.Find(&contracts)
	if len(contracts) == 0 { log.Println("无合同数据，跳过合同扩展"); return }

	// 签约方
	var partyCount int64
	db.Model(&model.ContractParty{}).Count(&partyCount)
	if partyCount == 0 {
		for _, c := range contracts {
			parties := []model.ContractParty{
				{ID: model.NewID(idgen.GenerateByModule("contract_party")), ContractID: c.ID, PartyRole: "seller", PartyType: "organization", PartyName: "智造科技有限公司", TaxNo: "91310000MA1XXXXXX1", SignOrder: 1, SignStatus: "signed", SignedAt: &now},
				{ID: model.NewID(idgen.GenerateByModule("contract_party")), ContractID: c.ID, PartyRole: "buyer", PartyType: "organization", PartyName: c.Title, SignOrder: 2, SignStatus: "signed", SignedAt: &now},
			}
			for _, p := range parties {
				p.CreatedAt = now; p.UpdatedAt = now
				db.Create(&p)
			}
		}
		log.Printf("contract_parties: %d 条", countOrMore(db, &model.ContractParty{}))
	}

	// 标的清单
	var itemCount int64
	db.Model(&model.ContractItem{}).Count(&itemCount)
	if itemCount == 0 {
		for _, c := range contracts {
			items := []model.ContractItem{
				{ID: model.NewID(idgen.GenerateByModule("contract_item")), ContractID: c.ID, LineNo: 1, ItemType: "goods", ItemName: "智能监控设备", SpecModel: "DH-IPC-HFW5449E", Unit: "台", Quantity: 10, UnitPrice: 5000, Amount: 50000, TaxRate: 0.13, TaxAmount: 6500, TotalAmount: 56500},
				{ID: model.NewID(idgen.GenerateByModule("contract_item")), ContractID: c.ID, LineNo: 2, ItemType: "service", ItemName: "安装调试服务", Unit: "项", Quantity: 1, UnitPrice: 20000, Amount: 20000, TaxRate: 0.06, TaxAmount: 1200, TotalAmount: 21200},
			}
			for _, it := range items {
				it.CreatedAt = now; it.UpdatedAt = now
				db.Create(&it)
			}
		}
		log.Printf("contract_items: %d 条", countOrMore(db, &model.ContractItem{}))
	}

	// 合同版本
	var verCount int64
	db.Model(&model.ContractVersion{}).Count(&verCount)
	if verCount == 0 {
		for _, c := range contracts {
			v := model.ContractVersion{
				ID: model.NewID(idgen.GenerateByModule("contract_version")), ContractID: c.ID,
				VersionNumber: 1, VersionContent: fmt.Sprintf(`{"contract_no":"%s","contract_name":"%s","total_amount":%.2f}`, c.ContractNo, c.Title, c.TotalAmount),
				ChangeSummary: "初始版本", ChangeType: "create", ChangedBy: adminID, ChangedAt: now, IsCurrent: true,
			}
			db.Create(&v)
		}
		log.Printf("contract_versions: %d 条", countOrMore(db, &model.ContractVersion{}))
	}

	// 合同签署
	var sigCount int64
	db.Model(&model.ContractSignature{}).Count(&sigCount)
	if sigCount == 0 {
		for _, c := range contracts {
			s := model.ContractSignature{
				ID: model.NewID(idgen.GenerateByModule("contract_signature")), ContractID: c.ID,
				SignRole: "seller", SignMethod: "electronic_reliable", SignService: "cfca",
				SignStatus: "signed", SignOrder: 1, SignedAt: &now, VerifyStatus: "verified",
			}
			s.CreatedAt = now; s.UpdatedAt = now
			db.Create(&s)
		}
		log.Printf("contract_signatures: %d 条", countOrMore(db, &model.ContractSignature{}))
	}
}

// ==================== 12. 发票扩展 ====================
func seedInvoiceExtensions(ctx context.Context, db *gorm.DB, now time.Time) {
	var invoices []model.Invoice
	db.Find(&invoices)
	if len(invoices) == 0 { log.Println("无发票数据，跳过发票扩展"); return }

	// 发票明细行
	var itemCount int64
	db.Model(&model.InvoiceItem{}).Count(&itemCount)
	if itemCount == 0 {
		for _, inv := range invoices {
			item := model.InvoiceItem{
				ID: model.NewID(idgen.GenerateByModule("invoice_item")), InvoiceID: inv.ID, LineNo: 1,
				GoodsName: "智能监控设备", SpecModel: "DH-IPC-HFW5449E", Unit: "台",
				Quantity: 10, UnitPrice: 5000, Amount: 50000, TaxRate: 0.13, TaxAmount: 6500,
			}
			item.CreatedAt = now
			db.Create(&item)
		}
		log.Printf("invoice_items: %d 条", countOrMore(db, &model.InvoiceItem{}))
	}

	// 发票字段映射
	var mappingCount int64
	db.Model(&model.InvoiceFieldMapping{}).Count(&mappingCount)
	if mappingCount == 0 {
		var templates []model.InvoiceTemplate
		db.Find(&templates)
		for _, t := range templates {
			mappings := []model.InvoiceFieldMapping{
				{ID: model.NewID(idgen.GenerateByModule("invoice_field_mapping")), TemplateID: t.ID, SourceField: "invoice_no", TargetField: "发票号码", IsRequired: true, SortOrder: 1},
				{ID: model.NewID(idgen.GenerateByModule("invoice_field_mapping")), TemplateID: t.ID, SourceField: "total_amount", TargetField: "合计金额", IsRequired: true, SortOrder: 2},
				{ID: model.NewID(idgen.GenerateByModule("invoice_field_mapping")), TemplateID: t.ID, SourceField: "issue_date", TargetField: "开票日期", IsRequired: true, SortOrder: 3},
			}
			for _, m := range mappings {
				m.CreatedAt = now
				db.Create(&m)
			}
		}
		log.Printf("invoice_field_mappings: %d 条", countOrMore(db, &model.InvoiceFieldMapping{}))
	}

	// 发票附件
	var attCount int64
	db.Model(&model.InvoiceAttachment{}).Count(&attCount)
	if attCount == 0 {
		for i, inv := range invoices {
			att := model.InvoiceAttachment{
				ID: model.NewID(idgen.GenerateByModule("invoice_attachment")), InvoiceID: inv.ID,
				FileKind: "pdf", FileURL: fmt.Sprintf("/storage/invoices/%s.pdf", inv.InvoiceNo),
				FileHash: fmt.Sprintf("sha256-hash-%d", i), IsLongTermArchive: 1,
			}
			att.CreatedAt = now
			db.Create(&att)
		}
		log.Printf("invoice_attachments: %d 条", countOrMore(db, &model.InvoiceAttachment{}))
	}

	// 发票打印历史
	var printCount int64
	db.Model(&model.InvoicePrintHistory{}).Count(&printCount)
	if printCount == 0 {
		for _, inv := range invoices {
			ph := model.InvoicePrintHistory{
				ID: model.NewID(idgen.GenerateByModule("invoice_print_history")), InvoiceID: inv.ID,
				PrintTime: now, PrintCount: 1, PrintFormat: "pdf",
				FilePath: fmt.Sprintf("/storage/prints/%s.pdf", inv.InvoiceNo),
			}
			ph.CreatedAt = now
			db.Create(&ph)
		}
		log.Printf("invoice_print_history: %d 条", countOrMore(db, &model.InvoicePrintHistory{}))
	}

	// 发票合规检查
	var compCount int64
	db.Model(&model.InvoiceComplianceCheck{}).Count(&compCount)
	if compCount == 0 {
		for _, inv := range invoices {
			cc := model.InvoiceComplianceCheck{
				ID: model.NewID(idgen.GenerateByModule("invoice_compliance_check")), InvoiceID: inv.ID,
				CheckType: "vat_format", CheckResult: "pass", CheckDetails: []byte(`{"checks":["format","tax_rate","required_fields"],"all_pass":true}`),
				CheckedAt: now,
			}
			db.Create(&cc)
		}
		log.Printf("invoice_compliance_checks: %d 条", countOrMore(db, &model.InvoiceComplianceCheck{}))
	}

	// 发票验真
	var verifyCount int64
	db.Model(&model.InvoiceVerification{}).Count(&verifyCount)
	if verifyCount == 0 {
		for _, inv := range invoices {
			vv := model.InvoiceVerification{
				ID: model.NewID(idgen.GenerateByModule("invoice_verification")), InvoiceID: inv.ID,
				VerifyChannel: "tax_platform", VerifyAt: now, VerifyResult: "valid",
			}
			vv.CreatedAt = now
			db.Create(&vv)
		}
		log.Printf("invoice_verifications: %d 条", countOrMore(db, &model.InvoiceVerification{}))
	}

	// 发票认证
	var certCount int64
	db.Model(&model.InvoiceCertification{}).Count(&certCount)
	if certCount == 0 {
		for _, inv := range invoices {
			cert := model.InvoiceCertification{
				ID: model.NewID(idgen.GenerateByModule("invoice_certification")), InvoiceID: inv.ID,
				CertNo: fmt.Sprintf("CERT-%s", inv.InvoiceNo), SelectStatus: "selected", CertifyPeriod: "2026-07",
				CertifiedAt: &now, CertifyResult: "success", DeductibleAmount: inv.TaxAmount,
			}
			cert.CreatedAt = now; cert.UpdatedAt = now
			db.Create(&cert)
		}
		log.Printf("invoice_certifications: %d 条", countOrMore(db, &model.InvoiceCertification{}))
	}
}

// ==================== 13. 交付扩展 ====================
func seedDeliveryExtensions(ctx context.Context, db *gorm.DB, now time.Time) {
	var shipments []model.Shipment
	db.Find(&shipments)
	if len(shipments) == 0 { log.Println("无发货单数据，跳过交付扩展"); return }

	var confirmCount int64
	db.Model(&model.DeliveryConfirmation{}).Count(&confirmCount)
	if confirmCount == 0 {
		for i, s := range shipments {
			if i >= 30 { break }
			dc := model.DeliveryConfirmation{
				ID: model.NewID(idgen.GenerateByModule("delivery_confirmation")), ShipmentID: s.ID,
				SignerName: "客户签收人", SignedAt: now.Add(-time.Duration(i) * 24 * time.Hour),
				Remark: "货物完好，签收确认", CreatedAt: now,
			}
			db.Create(&dc)
		}
		log.Printf("delivery_confirmations: %d 条", countOrMore(db, &model.DeliveryConfirmation{}))
	}
}

// ==================== 14. 设备记录 ====================
func seedEquipmentRecords(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EquipmentRecord{}).Count(&count)
	if count > 0 { log.Printf("equipment_records: %d 条，跳过", count); return }

	var lines []model.ProductionLine
	db.Find(&lines)

	equipments := []struct{ eqID, name, eqType string }{
		{"EQ-001", "CNC数控加工中心", "cnc"},
		{"EQ-002", "三坐标测量仪", "measurement"},
		{"EQ-003", "自动化组装线", "assembly"},
		{"EQ-004", "激光切割机", "cutting"},
		{"EQ-005", "工业机器人", "robot"},
		{"EQ-006", "SMT贴片机", "smt"},
		{"EQ-007", "回流焊炉", "reflow"},
		{"EQ-008", "AOI检测机", "inspection"},
	}

	for i, eq := range equipments {
		lineID := "LINE-001"
		if i < len(lines) { lineID = string(lines[i%len(lines)].ID) }
		rec := model.EquipmentRecord{
			ID: string(model.NewID(idgen.GenerateByModule("equipment_record"))), EquipmentID: eq.eqID,
			EquipmentName: eq.name, EquipmentType: eq.eqType, ProductionLineID: lineID,
			Workstation: fmt.Sprintf("工位%d", i+1), Status: "running", RunningDurationSec: 3600 + i*7200,
			Params: model.JSONMap{"temperature": 25.5 + float64(i), "pressure": 1.0},
			Counters: model.JSONMap{"total": 10000 + i*5000, "today": 100 + i*20},
			CollectedAt: now, CreatedAt: now,
		}
		db.Create(&rec)
	}
	log.Printf("equipment_records: %d 条", countOrMore(db, &model.EquipmentRecord{}))
}

// ==================== 15. 库存交易 ====================
func seedInventoryTransactions(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var count int64
	db.Model(&model.InventoryTransaction{}).Count(&count)
	if count > 0 { log.Printf("inventory_transactions: %d 条，跳过", count); return }

	var materials []model.Material
	db.Limit(10).Find(&materials)
	var warehouses []model.Warehouse
	db.Limit(3).Find(&warehouses)
	if len(materials) == 0 || len(warehouses) == 0 { log.Println("缺少物料或仓库数据，跳过库存交易"); return }

	types := []string{"inbound", "outbound", "transfer_in", "transfer_out", "adjustment", "return"}
	for i := 0; i < 20; i++ {
		mat := materials[i%len(materials)]
		wh := warehouses[i%len(warehouses)]
		qty := float64(10 + i*5)
		tx := model.InventoryTransaction{
			ID: model.NewID(idgen.GenerateByModule("inventory_transaction")),
			TransactionNo: fmt.Sprintf("ITX-2026-%04d", i+1), MaterialID: mat.ID, WarehouseID: wh.ID,
			LotNo: fmt.Sprintf("LOT-%03d", i+1), TransactionType: types[i%len(types)],
			Quantity: qty, BeforeQty: qty + 100, AfterQty: 100,
			SourceType: "purchase_order", ReferenceNo: fmt.Sprintf("PO-2026-%03d", i+1),
			CreatedBy: &adminID,
		}
		tx.CreatedAt = now.Add(-time.Duration(i) * 24 * time.Hour)
		db.Create(&tx)
	}
	log.Printf("inventory_transactions: %d 条", countOrMore(db, &model.InventoryTransaction{}))
}

// ==================== 16. 调拨单 ====================
func seedTransferOrders(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var count int64
	db.Model(&model.TransferOrder{}).Count(&count)
	if count > 0 { log.Printf("transfer_orders: %d 条，跳过", count); return }

	var projects []model.Project
	db.Limit(5).Find(&projects)
	var materials []model.Material
	db.Limit(5).Find(&materials)
	var warehouses []model.Warehouse
	db.Limit(2).Find(&warehouses)
	if len(projects) < 2 || len(materials) == 0 || len(warehouses) < 2 { log.Println("缺少项目/物料/仓库数据，跳过调拨单"); return }

	for i := 0; i < 10; i++ {
		to := model.TransferOrder{
			ID: model.NewID(idgen.GenerateByModule("transfer_order")),
			TransferNo: fmt.Sprintf("TO-2026-%04d", i+1),
			FromProjectID: projects[i%len(projects)].ID, ToProjectID: projects[(i+1)%len(projects)].ID,
			MaterialID: materials[i%len(materials)].ID, WarehouseID: warehouses[i%len(warehouses)].ID,
			Quantity: float64(5 + i*3), LotNo: fmt.Sprintf("LOT-%03d", i+1),
			Status: "completed", CreatedBy: &adminID,
		}
		to.CreatedAt = now.Add(-time.Duration(i) * 3 * 24 * time.Hour)
		db.Create(&to)
	}
	log.Printf("transfer_orders: %d 条", countOrMore(db, &model.TransferOrder{}))
}

// ==================== 17. 业务对象报告 ====================
func seedBusinessObjectReports(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var count int64
	db.Model(&model.BusinessObjectReport{}).Count(&count)
	if count > 0 { log.Printf("business_object_reports: %d 条，跳过", count); return }

	var templates []model.CustomTemplate
	db.Where("status = ?", "active").Limit(5).Find(&templates)
	var projects []model.Project
	db.Limit(5).Find(&projects)

	reports := []model.BusinessObjectReport{
		{ID: model.NewID("BOR-001"), EntityType: "project", EntityID: model.NewID("PRJ-001"), Format: "html", ReportURL: "/reports/project-001.html", GeneratedBy: &adminID},
		{ID: model.NewID("BOR-002"), EntityType: "contract", EntityID: model.NewID("CTR-001"), Format: "pdf", PDFReportURL: "/reports/contract-001.pdf", GeneratedBy: &adminID},
		{ID: model.NewID("BOR-003"), EntityType: "invoice", EntityID: model.NewID("INV-001"), Format: "html", ReportURL: "/reports/invoice-001.html", GeneratedBy: &adminID},
		{ID: model.NewID("BOR-004"), EntityType: "purchase_order", EntityID: model.NewID("PO-001"), Format: "html", ReportURL: "/reports/po-001.html", GeneratedBy: &adminID},
		{ID: model.NewID("BOR-005"), EntityType: "production_order", EntityID: model.NewID("PROD-001"), Format: "pdf", PDFReportURL: "/reports/prod-001.pdf", GeneratedBy: &adminID},
	}
	if len(projects) > 0 { reports[0].EntityID = projects[0].ID }
	if len(templates) > 0 {
		for i := range reports {
			reports[i].TemplateID = &templates[i%len(templates)].ID
			reports[i].TemplateSource = "custom"
		}
	}
	for _, r := range reports {
		r.GeneratedAt = now
		db.Create(&r)
	}
	log.Printf("business_object_reports: %d 条", countOrMore(db, &model.BusinessObjectReport{}))
}

// ==================== 18. 模板绑定 ====================
func seedTemplateBindings(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var bindCount int64
	db.Model(&model.TemplateBinding{}).Count(&bindCount)
	if bindCount > 0 { log.Printf("template_bindings: %d 条，跳过", bindCount); return }

	var templates []model.CustomTemplate
	db.Limit(5).Find(&templates)
	if len(templates) == 0 { log.Println("无模板数据，跳过模板绑定"); return }

	entityTypes := []string{"project", "contract", "invoice", "purchase_order", "production_order"}
	for i, et := range entityTypes {
		tb := model.TemplateBinding{
			ID: model.NewID(idgen.GenerateByModule("template_binding")), EntityType: et,
			BindingScope: "default", TemplateID: templates[i%len(templates)].ID, TemplateSource: "custom",
			Priority: 100, IsActive: true, CreatedBy: &adminID,
		}
		tb.CreatedAt = now; tb.UpdatedAt = now
		db.Create(&tb)
	}
	log.Printf("template_bindings: %d 条", countOrMore(db, &model.TemplateBinding{}))

	// 模板必填字段
	var rfCount int64
	db.Model(&model.TemplateRequiredField{}).Count(&rfCount)
	if rfCount == 0 {
		fields := []struct{ tid, fk, fl string }{
			{string(templates[0].ID), "project_code", "项目编号"},
			{string(templates[0].ID), "project_name", "项目名称"},
			{string(templates[1].ID), "contract_no", "合同编号"},
			{string(templates[1].ID), "contract_amount", "合同金额"},
			{string(templates[2].ID), "invoice_no", "发票号码"},
		}
		for _, f := range fields {
			tid := model.ID(f.tid)
			rf := model.TemplateRequiredField{
				ID: model.NewID(idgen.GenerateByModule("template_required_field")), TemplateID: tid,
				TemplateSource: "custom", FieldKey: f.fk, FieldLabel: f.fl, IsRequired: true, SortOrder: 1,
			}
			db.Create(&rf)
		}
		log.Printf("template_required_fields: %d 条", countOrMore(db, &model.TemplateRequiredField{}))
	}
}

// ==================== 19. 审计日志 ====================
func seedAuditLogs(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	var count int64
	db.Model(&model.AuditLog{}).Count(&count)
	if count >= 10 { log.Printf("audit_logs: %d 条，跳过", count); return }

	actions := []string{"create", "update", "delete", "login", "logout", "export", "import", "approve"}
	resourceTypes := []string{"project", "contract", "invoice", "shipment", "customer", "material", "user", "report"}

	for i := 0; i < 15; i++ {
		al := model.AuditLog{
			ID: string(model.NewID(idgen.GenerateByModule("audit_log"))),
			UserID: string(adminID), Action: actions[i%len(actions)],
			ResourceType: resourceTypes[i%len(resourceTypes)],
			ResourceID: fmt.Sprintf("RES-%03d", i+1),
			IP: "192.168.1.100", UserAgent: "Mozilla/5.0",
			Method: "POST", Path: "/api/v1/" + resourceTypes[i%len(resourceTypes)],
			Result: "success",
		}
		al.CreatedAt = now.Add(-time.Duration(i) * 2 * time.Hour)
		db.Create(&al)
	}
	log.Printf("audit_logs: %d 条", countOrMore(db, &model.AuditLog{}))
}

// ==================== 20. 测试日志 ====================
func seedTestLogs(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.TestLog{}).Count(&count)
	if count >= 5 { log.Printf("test_logs: %d 条，跳过", count); return }

	testTypes := []string{"iqc", "aoi", "ict", "fct", "final"}
	testResults := []string{"pass", "pass", "pass", "fail", "pass"}

	for i := 0; i < 5; i++ {
		tl := model.TestLog{
			ID: string(model.NewID(idgen.GenerateByModule("test_log"))),
			TestNo: fmt.Sprintf("TEST-2026-%04d", i+1),
			TestType: testTypes[i%len(testTypes)],
			Workstation: fmt.Sprintf("工位%d", i+1),
			StartTime: now.Add(-time.Duration(i) * time.Hour),
			TestResult: testResults[i%len(testResults)],
		}
		tl.CreatedAt = now.Add(-time.Duration(i) * time.Hour)
		db.Create(&tl)
	}
	log.Printf("test_logs: %d 条", countOrMore(db, &model.TestLog{}))
}

// ==================== 21. 补充模板数据 ====================
func seedMoreTemplates(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	// 行业模板
	var itCount int64
	db.Model(&model.IndustryTemplate{}).Count(&itCount)
	if itCount < 3 {
		industryTemplates := []model.IndustryTemplate{
			{ID: "IT-001", TemplateCode: "IND-POWER-001", TemplateName: "电力行业标准模板", IndustryCategory: "power", Description: "适用于电力行业的项目管理和交付标准", IsActive: true, Version: "1.0"},
			{ID: "IT-002", TemplateCode: "IND-MFG-001", TemplateName: "智能制造行业模板", IndustryCategory: "manufacturing", Description: "适用于智能制造领域的生产管理模板", IsActive: true, Version: "1.0"},
			{ID: "IT-003", TemplateCode: "IND-RAIL-001", TemplateName: "轨道交通行业模板", IndustryCategory: "railway", Description: "适用于轨道交通项目的工程管理模板", IsActive: true, Version: "1.0"},
		}
		for _, t := range industryTemplates {
			t.CreatedAt = now; t.UpdatedAt = now
			db.Where("template_code = ?", t.TemplateCode).FirstOrCreate(&t)
		}
		log.Printf("industry_templates: %d 条", countOrMore(db, &model.IndustryTemplate{}))
	}

	// 质检模板
	var qtCount int64
	db.Model(&model.QualityTemplate{}).Count(&qtCount)
	if qtCount < 3 {
		qualityTemplates := []model.QualityTemplate{
			{ID: model.NewID("QT-001"), TemplateCode: "QC-INCOMING", TemplateName: "来料检验模板", TemplateType: "incoming", Description: "原材料入库检验标准", Category: "incoming", IsActive: true, IsPreset: true, Version: 1, SchemaDefinition: []byte(`{"items":[]}`)},
			{ID: model.NewID("QT-002"), TemplateCode: "QC-PROCESS", TemplateName: "过程检验模板", TemplateType: "process", Description: "生产过程巡检标准", Category: "process", IsActive: true, IsPreset: true, Version: 1, SchemaDefinition: []byte(`{"items":[]}`)},
			{ID: model.NewID("QT-003"), TemplateCode: "QC-FINAL", TemplateName: "成品检验模板", TemplateType: "final", Description: "成品出厂检验标准", Category: "final", IsActive: true, IsPreset: true, Version: 1, SchemaDefinition: []byte(`{"items":[]}`)},
		}
		for _, t := range qualityTemplates {
			t.CreatedAt = now; t.UpdatedAt = now
			db.Where("template_code = ?", t.TemplateCode).FirstOrCreate(&t)
		}
		log.Printf("quality_templates: %d 条", countOrMore(db, &model.QualityTemplate{}))
	}

	// 合同模板
	var ctCount int64
	db.Model(&model.ContractTemplate{}).Count(&ctCount)
	if ctCount < 3 {
		contractTemplates := []model.ContractTemplate{
			{ID: model.NewID("CTMPL-001"), TemplateCode: "CTR-SALES", TemplateName: "销售合同模板", ContractType: "sales", TemplateContent: "<h1>销售合同</h1><p>合同编号: {{contract_no}}</p>", IsActive: true, IsDefault: true, Version: 1, LegalReviewStatus: "approved"},
			{ID: model.NewID("CTMPL-002"), TemplateCode: "CTR-PURCHASE", TemplateName: "采购合同模板", ContractType: "purchase", TemplateContent: "<h1>采购合同</h1><p>合同编号: {{contract_no}}</p>", IsActive: true, Version: 1, LegalReviewStatus: "pending"},
			{ID: model.NewID("CTMPL-003"), TemplateCode: "CTR-SERVICE", TemplateName: "服务合同模板", ContractType: "service", TemplateContent: "<h1>服务合同</h1><p>合同编号: {{contract_no}}</p>", IsActive: true, Version: 1, LegalReviewStatus: "pending"},
		}
		for _, t := range contractTemplates {
			t.CreatedBy = &adminID
			t.CreatedAt = now; t.UpdatedAt = now
			db.Where("template_code = ?", t.TemplateCode).FirstOrCreate(&t)
		}
		log.Printf("contract_templates: %d 条", countOrMore(db, &model.ContractTemplate{}))
	}
}

// ==================== 22. 补充发票设计/模板 ====================
func seedMoreInvoiceData(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	// 发票设计
	var designCount int64
	db.Model(&model.InvoiceDesign{}).Count(&designCount)
	if designCount < 3 {
		designs := []model.InvoiceDesign{
			{ID: model.NewID("IDES-001"), DesignNo: "INV-DESIGN-STANDARD", TemplateID: model.NewID("INVTPL-001"), DesignData: []byte(`{"style":"standard","paper":"A4"}`), DesignStatus: "active", Version: 1},
			{ID: model.NewID("IDES-002"), DesignNo: "INV-DESIGN-COMPACT", TemplateID: model.NewID("INVTPL-001"), DesignData: []byte(`{"style":"compact","paper":"A5"}`), DesignStatus: "active", Version: 1},
			{ID: model.NewID("IDES-003"), DesignNo: "INV-DESIGN-A4", TemplateID: model.NewID("INVTPL-001"), DesignData: []byte(`{"style":"a4","paper":"A4"}`), DesignStatus: "draft", Version: 1},
		}
		for _, d := range designs {
			d.CreatedBy = &adminID
			d.CreatedAt = now; d.UpdatedAt = now
			db.Where("design_no = ?", d.DesignNo).FirstOrCreate(&d)
		}
		log.Printf("invoice_designs: %d 条", countOrMore(db, &model.InvoiceDesign{}))
	}

	// 发票模板
	var invTplCount int64
	db.Model(&model.InvoiceTemplate{}).Count(&invTplCount)
	if invTplCount < 3 {
		invTemplates := []model.InvoiceTemplate{
			{ID: model.NewID("INVTPL-001"), TemplateCode: "INV-TPL-STD", TemplateName: "增值税专用发票模板", TemplateType: "china_vat_special", IsDefault: true, IsActive: true, Version: 1, TemplateSchema: []byte(`{"fields":[]}`)},
			{ID: model.NewID("INVTPL-002"), TemplateCode: "INV-TPL-NORMAL", TemplateName: "增值税普通发票模板", TemplateType: "china_vat_normal", IsActive: true, Version: 1, TemplateSchema: []byte(`{"fields":[]}`)},
			{ID: model.NewID("INVTPL-003"), TemplateCode: "INV-TPL-ELEC", TemplateName: "电子发票模板", TemplateType: "china_vat_special", IsActive: true, Version: 1, TemplateSchema: []byte(`{"fields":[]}`)},
		}
		for _, t := range invTemplates {
			t.CreatedBy = &adminID
			t.CreatedAt = now; t.UpdatedAt = now
			db.Where("template_code = ?", t.TemplateCode).FirstOrCreate(&t)
		}
		log.Printf("invoice_templates: %d 条", countOrMore(db, &model.InvoiceTemplate{}))
	}
}

// ==================== 23. 补充签章/签名 ====================
func seedMoreSignatureData(ctx context.Context, db *gorm.DB, adminID model.ID, now time.Time) {
	// 印章
	var sealCount int64
	db.Model(&model.Seal{}).Count(&sealCount)
	if sealCount < 3 {
		seals := []model.Seal{
			{ID: model.NewID("SEAL-002"), SealName: "合同专用章", SealType: "department", ImageURL: "/storage/seals/contract.png", MimeType: "image/png", FileSize: 1024, Width: 100, Height: 100, IsActive: true, IsDefault: false, PositionX: 500, PositionY: 700, Opacity: 1.0},
			{ID: model.NewID("SEAL-003"), SealName: "财务专用章", SealType: "department", ImageURL: "/storage/seals/finance.png", MimeType: "image/png", FileSize: 1024, Width: 100, Height: 100, IsActive: true, IsDefault: false, PositionX: 500, PositionY: 700, Opacity: 1.0},
		}
		for _, s := range seals {
			s.CreatedBy = &adminID
			s.CreatedAt = now; s.UpdatedAt = now
			db.Where("seal_name = ?", s.SealName).FirstOrCreate(&s)
		}
		log.Printf("seals: %d 条", countOrMore(db, &model.Seal{}))
	}

	// 签名
	var sigCount int64
	db.Model(&model.Signature{}).Count(&sigCount)
	if sigCount < 3 {
		signatures := []model.Signature{
			{ID: model.NewID("SIG-002"), SignatureName: "总经理签名", SignerName: "张总", SignerTitle: "总经理", ImageURL: "/storage/signatures/manager.png", MimeType: "image/png", FileSize: 512, Width: 150, Height: 60, IsActive: true, IsDefault: false, PositionX: 50, PositionY: 700},
			{ID: model.NewID("SIG-003"), SignatureName: "总监签名", SignerName: "李总", SignerTitle: "总监", ImageURL: "/storage/signatures/director.png", MimeType: "image/png", FileSize: 512, Width: 150, Height: 60, IsActive: true, IsDefault: false, PositionX: 50, PositionY: 700},
		}
		for _, s := range signatures {
			s.CreatedBy = &adminID
			s.CreatedAt = now; s.UpdatedAt = now
			db.Where("signature_name = ?", s.SignatureName).FirstOrCreate(&s)
		}
		log.Printf("signatures: %d 条", countOrMore(db, &model.Signature{}))
	}

	// 签章位置
	var posCount int64
	db.Model(&model.SignaturePosition{}).Count(&posCount)
	if posCount < 3 {
		positions := []model.SignaturePosition{
			{ID: model.NewID("SP-002"), EntityType: "contract", DocumentType: "report", PositionX: 500, PositionY: 750, PageNumber: 1, Sequence: 1, IsEnabled: true},
			{ID: model.NewID("SP-003"), EntityType: "invoice", DocumentType: "report", PositionX: 450, PositionY: 50, PageNumber: 1, Sequence: 1, IsEnabled: true},
		}
		for _, p := range positions {
			p.CreatedAt = now; p.UpdatedAt = now
			db.Create(&p)
		}
		log.Printf("signature_positions: %d 条", countOrMore(db, &model.SignaturePosition{}))
	}
}

// ==================== 辅助函数 ====================
func countOrMore(db *gorm.DB, model interface{}) int64 {
	var count int64
	db.Model(model).Count(&count)
	return count
}