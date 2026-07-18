package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	now := time.Now()

	// 获取实际用户ID
	var users []model.User
	database.Find(&users)
	var adminUserID string
	if len(users) > 0 {
		adminUserID = string(users[0].ID)
	}
	adminID := model.ID(adminUserID)

	// 获取实际发票模板ID
	var invTemplates []model.InvoiceTemplate
	database.Find(&invTemplates)

	log.Println("=== 开始修复种子数据 ===")

	fixEntityCapabilities(ctx, database, now)
	fixEntityLinks(ctx, database, now)
	fixImportExportTemplates(ctx, database, now)
	fixFieldModules(ctx, database, now)
	fixContractExtensions(ctx, database, now, adminID)
	fixInvoiceExtensions(ctx, database, now, invTemplates, adminID)
	fixInventoryTransactions(ctx, database, now, adminID)
	fixTransferOrders(ctx, database, now, adminID)
	fixAuditLogs(ctx, database, now, users)
	fixInvoiceDesigns(ctx, database, now, invTemplates, adminID)
	fixOtherTables(ctx, database, now, adminID)

	log.Println("=== 修复种子数据完成 ===")
}

// ==================== 实体能力 ====================
func fixEntityCapabilities(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EntityCapability{}).Count(&count)
	if count >= 5 {
		log.Printf("[SKIP] entity_capabilities: %d 条", count)
		return
	}

	caps := []model.EntityCapability{
		{ID: model.NewUUID(), EntityType: "project", CapabilityKey: "create", CapabilityName: "创建项目", CapabilityType: "action", SortOrder: 1, IsActive: true},
		{ID: model.NewUUID(), EntityType: "project", CapabilityKey: "edit", CapabilityName: "编辑项目", CapabilityType: "action", SortOrder: 2, IsActive: true},
		{ID: model.NewUUID(), EntityType: "project", CapabilityKey: "delete", CapabilityName: "删除项目", CapabilityType: "action", SortOrder: 3, IsActive: true},
		{ID: model.NewUUID(), EntityType: "contract", CapabilityKey: "sign", CapabilityName: "签署合同", CapabilityType: "action", SortOrder: 4, IsActive: true},
		{ID: model.NewUUID(), EntityType: "contract", CapabilityKey: "archive", CapabilityName: "归档合同", CapabilityType: "action", SortOrder: 5, IsActive: true},
		{ID: model.NewUUID(), EntityType: "invoice", CapabilityKey: "issue", CapabilityName: "开具发票", CapabilityType: "action", SortOrder: 6, IsActive: true},
		{ID: model.NewUUID(), EntityType: "invoice", CapabilityKey: "verify", CapabilityName: "验真发票", CapabilityType: "action", SortOrder: 7, IsActive: true},
		{ID: model.NewUUID(), EntityType: "shipment", CapabilityKey: "confirm", CapabilityName: "确认收货", CapabilityType: "action", SortOrder: 8, IsActive: true},
	}

	for _, c := range caps {
		c.CreatedAt = now
		c.UpdatedAt = now
		result := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "entity_type"}, {Name: "capability_key"}},
			DoNothing: true,
		}).Create(&c)
		if result.Error != nil {
			log.Printf("  entity_capability insert err: %v", result.Error)
		}
	}
	log.Printf("[OK] entity_capabilities: %d 条", countOrMore(db, &model.EntityCapability{}))
}

// ==================== 实体链接 ====================
func fixEntityLinks(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.EntityLink{}).Count(&count)
	if count >= 5 {
		log.Printf("[SKIP] entity_links: %d 条", count)
		return
	}

	links := []model.EntityLink{
		{ID: model.NewUUID(), SourceEntityType: "project", TargetEntityType: "contract", LinkType: "one_to_many", LinkName: "项目合同", DisplayOrder: 1, IsActive: true},
		{ID: model.NewUUID(), SourceEntityType: "contract", TargetEntityType: "invoice", LinkType: "one_to_many", LinkName: "合同发票", DisplayOrder: 2, IsActive: true},
		{ID: model.NewUUID(), SourceEntityType: "sales_order", TargetEntityType: "shipment", LinkType: "one_to_many", LinkName: "订单发货", DisplayOrder: 3, IsActive: true},
		{ID: model.NewUUID(), SourceEntityType: "shipment", TargetEntityType: "delivery_receipt", LinkType: "one_to_one", LinkName: "发货签收", DisplayOrder: 4, IsActive: true},
		{ID: model.NewUUID(), SourceEntityType: "purchase_order", TargetEntityType: "inventory", LinkType: "one_to_many", LinkName: "采购入库", DisplayOrder: 5, IsActive: true},
	}

	for _, l := range links {
		l.CreatedAt = now
		l.UpdatedAt = now
		result := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "source_entity_type"}, {Name: "target_entity_type"}},
			DoNothing: true,
		}).Create(&l)
		if result.Error != nil {
			log.Printf("  entity_link insert err: %v", result.Error)
		}
	}
	log.Printf("[OK] entity_links: %d 条", countOrMore(db, &model.EntityLink{}))
}

// ==================== 导入导出模板 ====================
func fixImportExportTemplates(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.ImportExportTemplate{}).Count(&count)
	if count > 0 {
		log.Printf("[SKIP] import_export_templates: %d 条", count)
		return
	}

	templates := []model.ImportExportTemplate{
		{ID: model.NewUUID(), TemplateKey: "import_project", TemplateName: "项目导入模板", EntityType: "project", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"项目编号","required":true},{"field":"name","label":"项目名称","required":true}]`, IsDefault: true, IsActive: true},
		{ID: model.NewUUID(), TemplateKey: "export_project", TemplateName: "项目导出模板", EntityType: "project", TemplateType: "export", ColumnConfig: `[{"field":"code","label":"项目编号"},{"field":"name","label":"项目名称"},{"field":"status","label":"状态"}]`, IsDefault: true, IsActive: true},
		{ID: model.NewUUID(), TemplateKey: "import_material", TemplateName: "物料导入模板", EntityType: "material", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"物料编码","required":true},{"field":"name","label":"物料名称","required":true}]`, IsDefault: true, IsActive: true},
		{ID: model.NewUUID(), TemplateKey: "export_invoice", TemplateName: "发票导出模板", EntityType: "invoice", TemplateType: "export", ColumnConfig: `[{"field":"invoice_no","label":"发票号"},{"field":"total_amount","label":"金额"}]`, IsDefault: true, IsActive: true},
		{ID: model.NewUUID(), TemplateKey: "import_customer", TemplateName: "客户导入模板", EntityType: "customer", TemplateType: "import", ColumnConfig: `[{"field":"code","label":"客户编码","required":true},{"field":"name","label":"客户名称","required":true}]`, IsDefault: true, IsActive: true},
	}

	for _, t := range templates {
		t.CreatedAt = now
		t.UpdatedAt = now
		if err := db.Create(&t).Error; err != nil {
			log.Printf("  import_export_template insert err: %v", err)
		}
	}
	log.Printf("[OK] import_export_templates: %d 条", countOrMore(db, &model.ImportExportTemplate{}))
}

// ==================== 现场模块 ====================
func fixFieldModules(ctx context.Context, db *gorm.DB, now time.Time) {
	var count int64
	db.Model(&model.FieldModule{}).Count(&count)
	if count > 0 {
		log.Printf("[SKIP] field_modules: %d 条", count)
		return
	}

	modules := []model.FieldModule{
		{ID: model.NewUUID(), ModuleKey: "delivery_receipt", ModuleName: "交付签收", ModuleType: "field", Icon: "delivery", SortOrder: 1, IsActive: true, SchemaDefinition: `{"fields":[{"key":"shipment_no","type":"string","label":"发货单号"}]}`},
		{ID: model.NewUUID(), ModuleKey: "installation", ModuleName: "安装调试", ModuleType: "field", Icon: "installation", SortOrder: 2, IsActive: true, SchemaDefinition: `{"fields":[{"key":"technician","type":"string","label":"工程师"}]}`},
		{ID: model.NewUUID(), ModuleKey: "acceptance", ModuleName: "验收上线", ModuleType: "field", Icon: "acceptance", SortOrder: 3, IsActive: true, SchemaDefinition: `{"fields":[{"key":"signoff_by","type":"string","label":"验收人"}]}`},
		{ID: model.NewUUID(), ModuleKey: "asset", ModuleName: "资产管理", ModuleType: "field", Icon: "asset", SortOrder: 4, IsActive: true, SchemaDefinition: `{"fields":[{"key":"asset_name","type":"string","label":"资产名称"}]}`},
	}

	for _, m := range modules {
		m.CreatedAt = now
		m.UpdatedAt = now
		if err := db.Create(&m).Error; err != nil {
			log.Printf("  field_module insert err: %v", err)
		}
	}
	log.Printf("[OK] field_modules: %d 条", countOrMore(db, &model.FieldModule{}))
}

// ==================== 合同扩展 ====================
func fixContractExtensions(ctx context.Context, db *gorm.DB, now time.Time, adminID model.ID) {
	var contracts []model.Contract
	db.Find(&contracts)
	if len(contracts) == 0 {
		log.Println("[SKIP] 无合同数据")
		return
	}

	// 签约方
	var partyCount int64
	db.Model(&model.ContractParty{}).Count(&partyCount)
	if partyCount == 0 {
		for _, c := range contracts {
			parties := []model.ContractParty{
				{ID: model.NewUUID(), ContractID: c.ID, PartyRole: "seller", PartyType: "organization", PartyName: "智造科技有限公司", TaxNo: "91310000MA1XXXXXX1", SignOrder: 1, SignStatus: "signed", SignedAt: &now},
				{ID: model.NewUUID(), ContractID: c.ID, PartyRole: "buyer", PartyType: "organization", PartyName: c.Title, SignOrder: 2, SignStatus: "signed", SignedAt: &now},
			}
			for _, p := range parties {
				p.CreatedAt = now
				p.UpdatedAt = now
				if err := db.Create(&p).Error; err != nil {
					log.Printf("  contract_party insert err: %v", err)
				}
			}
		}
		log.Printf("[OK] contract_parties: %d 条", countOrMore(db, &model.ContractParty{}))
	}

	// 标的清单
	var itemCount int64
	db.Model(&model.ContractItem{}).Count(&itemCount)
	if itemCount == 0 {
		for _, c := range contracts {
			items := []model.ContractItem{
				{ID: model.NewUUID(), ContractID: c.ID, LineNo: 1, ItemType: "goods", ItemName: "智能监控设备", SpecModel: "DH-IPC-HFW5449E", Unit: "台", Quantity: 10, UnitPrice: 5000, Amount: 50000, TaxRate: 0.13, TaxAmount: 6500, TotalAmount: 56500},
				{ID: model.NewUUID(), ContractID: c.ID, LineNo: 2, ItemType: "service", ItemName: "安装调试服务", Unit: "项", Quantity: 1, UnitPrice: 20000, Amount: 20000, TaxRate: 0.06, TaxAmount: 1200, TotalAmount: 21200},
			}
			for _, it := range items {
				it.CreatedAt = now
				it.UpdatedAt = now
				if err := db.Create(&it).Error; err != nil {
					log.Printf("  contract_item insert err: %v", err)
				}
			}
		}
		log.Printf("[OK] contract_items: %d 条", countOrMore(db, &model.ContractItem{}))
	}

	// 合同版本
	var verCount int64
	db.Model(&model.ContractVersion{}).Count(&verCount)
	if verCount == 0 {
		for _, c := range contracts {
			v := model.ContractVersion{
				ID: model.NewUUID(), ContractID: c.ID,
				VersionNumber: 1, VersionContent: fmt.Sprintf(`{"contract_no":"%s","title":"%s","total_amount":%.2f}`, c.ContractNo, c.Title, c.TotalAmount),
				ChangeSummary: "初始版本", ChangeType: "create", ChangedBy: adminID, ChangedAt: now, IsCurrent: true,
			}
			if err := db.Create(&v).Error; err != nil {
				log.Printf("  contract_version insert err: %v", err)
			}
		}
		log.Printf("[OK] contract_versions: %d 条", countOrMore(db, &model.ContractVersion{}))
	}

	// 合同签署
	var sigCount int64
	db.Model(&model.ContractSignature{}).Count(&sigCount)
	if sigCount == 0 {
		for _, c := range contracts {
			s := model.ContractSignature{
				ID: model.NewUUID(), ContractID: c.ID,
				SignRole: "seller", SignMethod: "electronic_reliable", SignService: "cfca",
				SignStatus: "signed", SignOrder: 1, SignedAt: &now, VerifyStatus: "verified",
			}
			s.CreatedAt = now
			s.UpdatedAt = now
			if err := db.Create(&s).Error; err != nil {
				log.Printf("  contract_signature insert err: %v", err)
			}
		}
		log.Printf("[OK] contract_signatures: %d 条", countOrMore(db, &model.ContractSignature{}))
	}
}

// ==================== 发票扩展 ====================
func fixInvoiceExtensions(ctx context.Context, db *gorm.DB, now time.Time, invTemplates []model.InvoiceTemplate, adminID model.ID) {
	var invoices []model.Invoice
	db.Find(&invoices)
	if len(invoices) == 0 {
		log.Println("[SKIP] 无发票数据")
		return
	}

	// 发票打印历史
	var printCount int64
	db.Model(&model.InvoicePrintHistory{}).Count(&printCount)
	if printCount == 0 {
		for _, inv := range invoices {
			ph := model.InvoicePrintHistory{
				ID: model.NewUUID(), InvoiceID: inv.ID,
				PrintTime: now, PrintCount: 1, PrintFormat: "pdf",
				FilePath: fmt.Sprintf("/storage/prints/%s.pdf", inv.InvoiceNo),
			}
			ph.CreatedAt = now
			if err := db.Create(&ph).Error; err != nil {
				log.Printf("  invoice_print_history insert err: %v", err)
			}
		}
		log.Printf("[OK] invoice_print_history: %d 条", countOrMore(db, &model.InvoicePrintHistory{}))
	}

	// 发票合规检查
	var compCount int64
	db.Model(&model.InvoiceComplianceCheck{}).Count(&compCount)
	if compCount == 0 {
		for _, inv := range invoices {
			cc := model.InvoiceComplianceCheck{
				ID: model.NewUUID(), InvoiceID: inv.ID,
				CheckType: "vat_format", CheckResult: "pass", CheckDetails: []byte(`{"checks":["format","tax_rate","required_fields"],"all_pass":true}`),
				CheckedAt: now,
			}
			if err := db.Create(&cc).Error; err != nil {
				log.Printf("  invoice_compliance_check insert err: %v", err)
			}
		}
		log.Printf("[OK] invoice_compliance_checks: %d 条", countOrMore(db, &model.InvoiceComplianceCheck{}))
	}

	// 发票验真
	var verifyCount int64
	db.Model(&model.InvoiceVerification{}).Count(&verifyCount)
	if verifyCount == 0 {
		for _, inv := range invoices {
			vv := model.InvoiceVerification{
				ID: model.NewUUID(), InvoiceID: inv.ID,
				VerifyChannel: "tax_platform", VerifyAt: now, VerifyResult: "valid",
			}
			vv.CreatedAt = now
			if err := db.Create(&vv).Error; err != nil {
				log.Printf("  invoice_verification insert err: %v", err)
			}
		}
		log.Printf("[OK] invoice_verifications: %d 条", countOrMore(db, &model.InvoiceVerification{}))
	}

	// 发票认证
	var certCount int64
	db.Model(&model.InvoiceCertification{}).Count(&certCount)
	if certCount == 0 {
		for _, inv := range invoices {
			cert := model.InvoiceCertification{
				ID: model.NewUUID(), InvoiceID: inv.ID,
				CertNo: fmt.Sprintf("CERT-%s", inv.InvoiceNo), SelectStatus: "selected", CertifyPeriod: "2026-07",
				CertifiedAt: &now, CertifyResult: "success", DeductibleAmount: inv.TaxAmount,
			}
			cert.CreatedAt = now
			cert.UpdatedAt = now
			if err := db.Create(&cert).Error; err != nil {
				log.Printf("  invoice_certification insert err: %v", err)
			}
		}
		log.Printf("[OK] invoice_certifications: %d 条", countOrMore(db, &model.InvoiceCertification{}))
	}
}

// ==================== 库存交易 ====================
func fixInventoryTransactions(ctx context.Context, db *gorm.DB, now time.Time, adminID model.ID) {
	var count int64
	db.Model(&model.InventoryTransaction{}).Count(&count)
	if count > 0 {
		log.Printf("[SKIP] inventory_transactions: %d 条", count)
		return
	}

	var materials []model.Material
	db.Limit(10).Find(&materials)
	var warehouses []model.Warehouse
	db.Limit(3).Find(&warehouses)
	if len(materials) == 0 || len(warehouses) == 0 {
		log.Println("[SKIP] 缺少物料或仓库数据")
		return
	}

	types := []string{"inbound", "outbound", "transfer_in", "transfer_out", "adjustment", "return"}
	for i := 0; i < 20; i++ {
		mat := materials[i%len(materials)]
		wh := warehouses[i%len(warehouses)]
		qty := float64(10 + i*5)
		tx := model.InventoryTransaction{
			ID: model.NewUUID(),
			TransactionNo: fmt.Sprintf("ITX-2026-%04d", i+1), MaterialID: mat.ID, WarehouseID: wh.ID,
			LotNo: fmt.Sprintf("LOT-%03d", i+1), TransactionType: types[i%len(types)],
			Quantity: qty, BeforeQty: qty + 100, AfterQty: 100,
			SourceType: "purchase_order", ReferenceNo: fmt.Sprintf("PO-2026-%03d", i+1),
			CreatedBy: &adminID,
		}
		tx.CreatedAt = now.Add(-time.Duration(i) * 24 * time.Hour)
		if err := db.Create(&tx).Error; err != nil {
			log.Printf("  inventory_transaction insert err: %v", err)
		}
	}
	log.Printf("[OK] inventory_transactions: %d 条", countOrMore(db, &model.InventoryTransaction{}))
}

// ==================== 调拨单 ====================
func fixTransferOrders(ctx context.Context, db *gorm.DB, now time.Time, adminID model.ID) {
	var count int64
	db.Model(&model.TransferOrder{}).Count(&count)
	if count > 0 {
		log.Printf("[SKIP] transfer_orders: %d 条", count)
		return
	}

	var projects []model.Project
	db.Limit(5).Find(&projects)
	var materials []model.Material
	db.Limit(5).Find(&materials)
	var warehouses []model.Warehouse
	db.Limit(2).Find(&warehouses)
	if len(projects) < 2 || len(materials) == 0 || len(warehouses) < 2 {
		log.Println("[SKIP] 缺少项目/物料/仓库数据")
		return
	}

	for i := 0; i < 10; i++ {
		to := model.TransferOrder{
			ID: model.NewUUID(),
			TransferNo: fmt.Sprintf("TO-2026-%04d", i+1),
			FromProjectID: projects[i%len(projects)].ID, ToProjectID: projects[(i+1)%len(projects)].ID,
			MaterialID: materials[i%len(materials)].ID, WarehouseID: warehouses[i%len(warehouses)].ID,
			Quantity: float64(5 + i*3), LotNo: fmt.Sprintf("LOT-%03d", i+1),
			Status: "completed", CreatedBy: &adminID,
		}
		to.CreatedAt = now.Add(-time.Duration(i) * 3 * 24 * time.Hour)
		if err := db.Create(&to).Error; err != nil {
			log.Printf("  transfer_order insert err: %v", err)
		}
	}
	log.Printf("[OK] transfer_orders: %d 条", countOrMore(db, &model.TransferOrder{}))
}

// ==================== 审计日志 ====================
func fixAuditLogs(ctx context.Context, db *gorm.DB, now time.Time, users []model.User) {
	var count int64
	db.Model(&model.AuditLog{}).Count(&count)
	if count >= 10 {
		log.Printf("[SKIP] audit_logs: %d 条", count)
		return
	}

	if len(users) == 0 {
		log.Println("[SKIP] 无用户数据")
		return
	}
	userID := string(users[0].ID)

	actions := []string{"create", "update", "delete", "login", "logout", "export", "import", "approve"}
	resourceTypes := []string{"project", "contract", "invoice", "shipment", "customer", "material", "user", "report"}

	for i := 0; i < 15; i++ {
		al := model.AuditLog{
			ID: uuidStr(),
			UserID: userID, Action: actions[i%len(actions)],
			ResourceType: resourceTypes[i%len(resourceTypes)],
			ResourceID: fmt.Sprintf("RES-%03d", i+1),
			IP: "192.168.1.100", UserAgent: "Mozilla/5.0",
			Method: "POST", Path: "/api/v1/" + resourceTypes[i%len(resourceTypes)],
			Result: "success",
		}
		al.CreatedAt = now.Add(-time.Duration(i) * 2 * time.Hour)
		if err := db.Create(&al).Error; err != nil {
			log.Printf("  audit_log insert err: %v", err)
		}
	}
	log.Printf("[OK] audit_logs: %d 条", countOrMore(db, &model.AuditLog{}))
}

// ==================== 发票设计 ====================
func fixInvoiceDesigns(ctx context.Context, db *gorm.DB, now time.Time, invTemplates []model.InvoiceTemplate, adminID model.ID) {
	var count int64
	db.Model(&model.InvoiceDesign{}).Count(&count)
	if count >= 3 {
		log.Printf("[SKIP] invoice_designs: %d 条", count)
		return
	}

	if len(invTemplates) == 0 {
		log.Println("[SKIP] 无发票模板数据")
		return
	}
	templateID := invTemplates[0].ID

	designs := []model.InvoiceDesign{
		{ID: model.NewUUID(), DesignNo: "INV-DESIGN-STANDARD-2", TemplateID: templateID, DesignData: []byte(`{"style":"standard","paper":"A4"}`), DesignStatus: "active", Version: 1},
		{ID: model.NewUUID(), DesignNo: "INV-DESIGN-COMPACT-2", TemplateID: templateID, DesignData: []byte(`{"style":"compact","paper":"A5"}`), DesignStatus: "active", Version: 1},
		{ID: model.NewUUID(), DesignNo: "INV-DESIGN-A4-2", TemplateID: templateID, DesignData: []byte(`{"style":"a4","paper":"A4"}`), DesignStatus: "draft", Version: 1},
	}

	for _, d := range designs {
		d.CreatedBy = &adminID
		d.CreatedAt = now
		d.UpdatedAt = now
		if err := db.Create(&d).Error; err != nil {
			log.Printf("  invoice_design insert err: %v", err)
		}
	}
	log.Printf("[OK] invoice_designs: %d 条", countOrMore(db, &model.InvoiceDesign{}))
}

// ==================== 其他空表 ====================
func fixOtherTables(ctx context.Context, db *gorm.DB, now time.Time, adminID model.ID) {
	// 项目关系
	var prCount int64
	db.Model(&model.ProjectRelation{}).Count(&prCount)
	if prCount == 0 {
		var projects []model.Project
		db.Limit(10).Find(&projects)
		for i := 0; i < len(projects)-1; i++ {
			pr := model.ProjectRelation{
				ID: model.NewUUID(), SourceProjectID: projects[i].ID, TargetProjectID: projects[i+1].ID,
				RelationType: "dependency", CreatedAt: now,
			}
			db.Create(&pr)
		}
		log.Printf("[OK] project_relations: %d 条", countOrMore(db, &model.ProjectRelation{}))
	}

	// 工单报工
	var wrCount int64
	db.Model(&model.WorkReport{}).Count(&wrCount)
	if wrCount == 0 {
		var orders []model.ProductionOrder
		db.Limit(10).Find(&orders)
		for i, o := range orders {
			wr := model.WorkReport{
				ID: model.NewUUID(), OrderID: o.ID, OperationSeq: 1, Qty: o.PlannedQty,
				Remark: "正常完成", ReportedBy: &adminID, ReportedAt: now.Add(-time.Duration(i) * 24 * time.Hour),
			}
			db.Create(&wr)
		}
		log.Printf("[OK] work_reports: %d 条", countOrMore(db, &model.WorkReport{}))
	}

	// 批次溯源事件
	var bleCount int64
	db.Model(&model.BatchLineageEvent{}).Count(&bleCount)
	if bleCount == 0 {
		var batches []model.GoodsBatch
		db.Limit(10).Find(&batches)
		eventTypes := []string{"split", "merge", "rework", "scrap", "transfer"}
		for i, b := range batches {
			ble := model.BatchLineageEvent{
				ID: model.NewUUID(), EventType: eventTypes[i%len(eventTypes)],
				Stage: "production", BatchID: b.ID,
				Remark: fmt.Sprintf("批次事件-%d", i+1),
			}
			ble.CreatedAt = now.Add(-time.Duration(i) * 24 * time.Hour)
			db.Create(&ble)
		}
		log.Printf("[OK] batch_lineage_events: %d 条", countOrMore(db, &model.BatchLineageEvent{}))
	}

	// SN过站记录
	var snpCount int64
	db.Model(&model.SNPassingRecord{}).Count(&snpCount)
	if snpCount == 0 {
		var sns []model.SerialNumber
		db.Limit(5).Find(&sns)
		for i, sn := range sns {
			rec := model.SNPassingRecord{
				ID: fmt.Sprintf("SNP-%06d", i+1), SNID: sn.ID, SNNo: sn.SNNo,
				ProductionOrderID: sn.ProductionOrderID, ProductionOrderNo: sn.ProductionOrderNo,
				OperationSeq: 1, OperationCode: "OP-001", OperationName: "来料检验",
				Workstation: "工位1", PassStatus: "pass", StartTime: &now,
				InputQty: 1, OutputQty: 1,
			}
			db.Create(&rec)
		}
		log.Printf("[OK] sn_passing_records: %d 条", countOrMore(db, &model.SNPassingRecord{}))
	}

	// 模板版本
	var tvCount int64
	db.Model(&model.TemplateVersion{}).Count(&tvCount)
	if tvCount == 0 {
		var templates []model.CustomTemplate
		db.Limit(5).Find(&templates)
		for i, t := range templates {
			tv := model.TemplateVersion{
				ID: model.NewUUID(), TemplateID: t.ID, TemplateSource: "custom",
				VersionNumber: t.Version, Snapshot: "{}",
				ChangeSummary: "初始版本", ChangeType: "create", ChangedBy: &adminID,
				IsCurrent: i == 0,
			}
			db.Create(&tv)
		}
		log.Printf("[OK] template_versions: %d 条", countOrMore(db, &model.TemplateVersion{}))
	}

	// 企业适配器
	var eaCount int64
	db.Model(&model.EnterpriseAdapter{}).Count(&eaCount)
	if eaCount == 0 {
		var projects []model.Project
		db.Limit(3).Find(&projects)
		for i, p := range projects {
			ea := model.EnterpriseAdapter{
				ID: idgen.GenerateByModule("enterprise"), EnterpriseID: string(p.ID),
				AdapterCode: fmt.Sprintf("ADP-%s-%d", p.Code, i+1), AdapterName: fmt.Sprintf("%s适配器", p.Name),
				BasedOnIndustryTemplate: "IND-POWER-001", Version: "1.0", Status: "active",
				Description: fmt.Sprintf("为项目%s定制的企业适配器", p.Name),
			}
			ea.CreatedAt = now
			ea.UpdatedAt = now
			db.Create(&ea)
		}
		log.Printf("[OK] enterprise_adapters: %d 条", countOrMore(db, &model.EnterpriseAdapter{}))
	}
}

// ==================== 辅助函数 ====================
func countOrMore(db *gorm.DB, model interface{}) int64 {
	var count int64
	db.Model(model).Count(&count)
	return count
}

func uuidStr() string {
	return idgen.ShortUUID()
}