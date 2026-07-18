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

func countOrMore(db *gorm.DB, m interface{}) int64 {
	var c int64
	db.Model(m).Count(&c)
	return c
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

	// ===== BOM 安全与沙箱 =====
	seedBOMScopePasswords(database, adminID, now)
	seedBOMSandboxSessions(database, adminID, now)
	seedBOMApprovalRequests(database, adminID, now)
	seedBOMOperationBackups(database, adminID, now)
	seedBOMGuardPreSnapshots(database, adminID, now)
	seedBOMGuardOperationLogs(database, adminID, now)
	seedBOMGuardApprovalRequests(database, adminID, now)
	seedBOMGuardSandboxSessions(database, adminID, now)

	// ===== BOM 深化设计 =====
	seedBOMRoutes(database, adminID, now)
	seedBOMRouteOperations(database, adminID, now)
	seedBOMOperationMaterials(database, adminID, now)
	seedBOMChanges(database, adminID, now)
	seedBOMChangeItems(database, adminID, now)
	seedBOMInstallationPoints(database, adminID, now)
	seedBOMPointDevices(database, adminID, now)
	seedBOMWhereUsed(database, adminID, now)
	seedBOMCostBreakdown(database, adminID, now)

	// ===== BOM 版本与同步 =====
	seedBOMVersions(database, adminID, now)
	seedBOMSyncRules(database, adminID, now)
	seedBOMChangeNotifications(database, adminID, now)
	seedBOMConfigTemplates(database, adminID, now)
	seedBOMConfigRules(database, adminID, now)
	seedBOMBatchOperations(database, adminID, now)

	// ===== BOM 关系与组件 =====
	seedBOMAssemblies(database, adminID, now)
	seedBOMOverrides(database, adminID, now)
	seedBOMAuditLogs(database, adminID, now)

	// ===== BOM Studio =====
	seedBOMItemModels(database, adminID, now)
	seedBOMItemSubstitutes(database, adminID, now)
	seedBOMItemProcesses(database, adminID, now)
	seedBOMProcessSteps(database, adminID, now)
	seedBOM3DEditorStates(database, adminID, now)
	seedBOMFeederConfigs(database, adminID, now)

	// ===== 合同扩展 =====
	seedContractVersions(database, adminID, now)
	seedContractChangeTracks(database, adminID, now)
	seedContractOriginals(database, adminID, now)
	seedContractClauseLibrary(database, adminID, now)
	seedContractApprovalFlows(database, adminID, now)
	seedContractApprovalSteps(database, adminID, now)
	seedContractRelatedDocuments(database, adminID, now)
	seedContractTemplateVars(database, adminID, now)
	seedContractParties(database, adminID, now)
	seedContractItems(database, adminID, now)
	seedContractSignatures(database, adminID, now)
	seedContractOCRResults(database, adminID, now)
	seedContractArchives(database, adminID, now)
	seedContractArchiveFiles(database, adminID, now)

	// ===== 发票扩展 =====
	seedInvoiceVerifications(database, adminID, now)
	seedInvoiceCertifications(database, adminID, now)
	seedInvoiceOCRResults_(database, adminID, now)
	seedInvoicePrintHistory(database, adminID, now)
	seedInvoiceComplianceChecks(database, adminID, now)
	seedInvoiceRedLetters(database, adminID, now)
	seedInvoiceDesigns(database, adminID, now)

	// ===== 资金与海关 =====
	seedCashReceiptWriteOffs(database, adminID, now)
	seedCashReceiptSummaries(database, adminID, now)
	seedCustomsPaymentCertificates(database, adminID, now)

	// ===== 其他业务表 =====
	seedBatchLineageEvents(database, adminID, now)
	seedDataOperations(database, adminID, now)
	seedFieldModules(database, adminID, now)
	seedImportExportTemplates(database, adminID, now)
	seedMaterialFavorites(database, adminID, now)
	seedMaterialFeedingRecords(database, adminID, now)
	seedTransferOrders(database, adminID, now)

	// ===== 报告模板 =====
	seedReportTemplateFields(database, adminID, now)
	seedReportFieldBindings(database, adminID, now)
	seedReportSampleRevisions(database, adminID, now)

	// ===== BOM Guard 审批步骤 =====
	seedBOMGuardApprovalSteps(database, adminID, now)

	// ===== 数据不足增强 =====
	seedMoreEntityCapabilities(database, now)
	seedMoreEntityLinks(database, now)
	seedMoreEquipmentRecords(database, now)
	seedMoreInvoiceDesigns(database, adminID, now)

	_ = ctx
	log.Println("=== V3 综合种子数据创建完成 ===")
}

// ============================================================
// BOM 安全与沙箱
// ============================================================

func seedBOMScopePasswords(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMScopePassword{}).Count(&c)
	if c > 0 { log.Printf("bom_scope_passwords: %d 条，跳过", c); return }
	items := []model.BOMScopePassword{
		{ID: string(idgen.GenerateByModule("bom")), Scope: "project", ScopeRefID: "global", PasswordHash: "$2a$10$dummyhash1234567890123456789012345678901234567890123", SetBy: string(adminID), SetAt: now, IsActive: true},
		{ID: string(idgen.GenerateByModule("bom")), Scope: "batch", ScopeRefID: "global", PasswordHash: "$2a$10$dummyhash1234567890123456789012345678901234567890123", SetBy: string(adminID), SetAt: now, IsActive: true},
		{ID: string(idgen.GenerateByModule("bom")), Scope: "product", ScopeRefID: "global", PasswordHash: "$2a$10$dummyhash1234567890123456789012345678901234567890123", SetBy: string(adminID), SetAt: now, IsActive: true},
	}
	for _, it := range items { db.Create(&it) }
	log.Printf("bom_scope_passwords: %d 条", countOrMore(db, &model.BOMScopePassword{}))
}

func seedBOMSandboxSessions(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMSandboxSession{}).Count(&c)
	if c > 0 { log.Printf("bom_sandbox_sessions: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i, bom := range boms {
		exp := now.Add(24 * time.Hour)
		it := model.BOMSandboxSession{
			ID: string(idgen.GenerateByModule("bom")), BOMID: string(bom.ID), Scope: bom.BomScope,
			UserID: string(adminID), Status: "active", CreatedAt: now, ExpiresAt: exp,
		}
		db.Create(&it)
		_ = i
	}
	log.Printf("bom_sandbox_sessions: %d 条", countOrMore(db, &model.BOMSandboxSession{}))
}

func seedBOMApprovalRequests(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMApprovalRequest{}).Count(&c)
	if c > 0 { log.Printf("bom_approval_requests: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for _, bom := range boms {
		payload, _ := json.Marshal(map[string]string{"reason": "测试审批"})
		it := model.BOMApprovalRequest{
			ID: string(idgen.GenerateByModule("bom")), OpType: "delete_items", Scope: bom.BomScope,
			TargetBOMID: string(bom.ID), Payload: string(payload), RequesterID: string(adminID),
			Status: "pending", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_approval_requests: %d 条", countOrMore(db, &model.BOMApprovalRequest{}))
}

func seedBOMOperationBackups(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMOperationBackup{}).Count(&c)
	if c > 0 { log.Printf("bom_operation_backups: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for _, bom := range boms {
		it := model.BOMOperationBackup{
			ID: string(idgen.GenerateByModule("bom")), OperationID: string(idgen.GenerateByModule("bom")),
			BOMID: string(bom.ID), Scope: bom.BomScope, OpType: "edit_item",
			Table: "bom_items", RowID: string(idgen.GenerateByModule("bom")), Action: "update",
			CreatedAt: now, CreatedBy: string(adminID), Status: "active",
		}
		db.Create(&it)
	}
	log.Printf("bom_operation_backups: %d 条", countOrMore(db, &model.BOMOperationBackup{}))
}

func seedBOMGuardPreSnapshots(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMGuardPreSnapshot{}).Count(&c)
	if c > 0 { log.Printf("bom_guard_pre_snapshots: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for _, bom := range boms {
		it := model.BOMGuardPreSnapshot{
			ID: string(idgen.GenerateByModule("bom")), SessionID: string(idgen.GenerateByModule("bom")),
			BOMID: string(bom.ID), BOMScope: bom.BomScope, Table: "bom_items",
			RowCount: 10, PayloadJSON: `{"items":[]}`, PayloadHash: "abc123",
			CreatedBy: string(adminID), CreatedAt: now, ExpireAt: now.Add(7*24*time.Hour),
		}
		db.Create(&it)
	}
	log.Printf("bom_guard_pre_snapshots: %d 条", countOrMore(db, &model.BOMGuardPreSnapshot{}))
}

func seedBOMGuardOperationLogs(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMGuardOperationLog{}).Count(&c)
	if c > 0 { log.Printf("bom_guard_operation_logs: %d 条，跳过", c); return }
	actions := []string{"read", "sandbox_edit", "validate", "commit", "session_open"}
	for i, a := range actions {
		it := model.BOMGuardOperationLog{
			ID: string(idgen.GenerateByModule("bom")), ActorID: string(adminID),
			Action: a, EntityType: "bom_item", Result: "success",
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
		}
		db.Create(&it)
	}
	log.Printf("bom_guard_operation_logs: %d 条", countOrMore(db, &model.BOMGuardOperationLog{}))
}

func seedBOMGuardApprovalRequests(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMGuardApprovalRequest{}).Count(&c)
	if c > 0 { log.Printf("bom_guard_approval_requests: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(2).Find(&boms)
	for _, bom := range boms {
		it := model.BOMGuardApprovalRequest{
			ID: string(idgen.GenerateByModule("bom")), SessionID: string(idgen.GenerateByModule("bom")),
			BOMID: string(bom.ID), BOMScope: bom.BomScope, Action: "edit",
			RiskLevel: "low", Status: "pending", RequesterID: string(adminID),
			CurrentLevel: 1, RequiredLevels: 2, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_guard_approval_requests: %d 条", countOrMore(db, &model.BOMGuardApprovalRequest{}))
}

func seedBOMGuardApprovalSteps(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMGuardApprovalStep{}).Count(&c)
	if c > 0 { log.Printf("bom_guard_approval_steps: %d 条，跳过", c); return }
	var requests []model.BOMGuardApprovalRequest
	db.Limit(3).Find(&requests)
	stepRoles := []string{"bom_reviewer", "bom_approver", "bom_admin"}
	for _, req := range requests {
		for j, role := range stepRoles {
			it := model.BOMGuardApprovalStep{
				ID: string(idgen.GenerateByModule("bom")), RequestID: req.ID,
				Level: j + 1, RoleRequired: role, PasswordRequired: j >= 1,
				Status: "pending",
			}
			db.Create(&it)
		}
	}
	log.Printf("bom_guard_approval_steps: %d 条", countOrMore(db, &model.BOMGuardApprovalStep{}))
}

func seedBOMGuardSandboxSessions(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMGuardSandboxSession{}).Count(&c)
	if c > 0 { log.Printf("bom_guard_sandbox_sessions: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(2).Find(&boms)
	for _, bom := range boms {
		it := model.BOMGuardSandboxSession{
			ID: string(idgen.GenerateByModule("bom")), UserID: string(adminID),
			BOMID: string(bom.ID), BOMScope: bom.BomScope, Status: "editing",
			EditsJSON: `[]`, CreatedAt: now, UpdatedAt: now, ExpireAt: now.Add(24*time.Hour),
		}
		db.Create(&it)
	}
	log.Printf("bom_guard_sandbox_sessions: %d 条", countOrMore(db, &model.BOMGuardSandboxSession{}))
}

// ============================================================
// BOM 深化设计
// ============================================================

func seedBOMRoutes(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMRoute{}).Count(&c)
	if c > 0 { log.Printf("bom_routes: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(5).Find(&boms)
	for i, bom := range boms {
		it := model.BOMRoute{
			ID: model.NewID(fmt.Sprintf("RT-%03d", i+1)), BOMID: bom.ID,
			RouteCode: fmt.Sprintf("RT-%03d", i+1), RouteName: fmt.Sprintf("工艺路线-%d", i+1),
			RouteVersion: "1.0", Status: "draft", DefaultWorkstation: "WS-001",
			TotalLaborMinutes: 120, TotalSetupMinutes: 30, Remark: "测试工艺路线",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_routes: %d 条", countOrMore(db, &model.BOMRoute{}))
}

func seedBOMRouteOperations(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMRouteOperation{}).Count(&c)
	if c > 0 { log.Printf("bom_route_operations: %d 条，跳过", c); return }
	var routes []model.BOMRoute
	db.Limit(5).Find(&routes)
	opTypes := []string{"assembly", "test", "inspection", "packaging", "aging"}
	for i, r := range routes {
		it := model.BOMRouteOperation{
			ID: model.NewID(fmt.Sprintf("ROP-%03d", i+1)), RouteID: r.ID, BOMID: r.BOMID,
			OperationSeq: 10, OperationCode: fmt.Sprintf("OP-%03d", i+1),
			OperationName: fmt.Sprintf("工序-%s", opTypes[i%len(opTypes)]),
			OperationType: opTypes[i%len(opTypes)],
			Workstation: "WS-001", SetupMinutes: 10, RunMinutes: 30,
			TotalLaborMinutes: 40, RequiredSkill: "中级",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_route_operations: %d 条", countOrMore(db, &model.BOMRouteOperation{}))
}

func seedBOMOperationMaterials(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMOperationMaterial{}).Count(&c)
	if c > 0 { log.Printf("bom_operation_materials: %d 条，跳过", c); return }
	var ops []model.BOMRouteOperation
	db.Limit(5).Find(&ops)
	var items []model.BOMItem
	db.Limit(5).Find(&items)
	for i, op := range ops {
		if i >= len(items) { break }
		it := model.BOMOperationMaterial{
			ID: model.NewID(fmt.Sprintf("OPM-%03d", i+1)), OperationID: op.ID,
			BOMItemID: items[i].ID, BOMID: op.BOMID,
			QuantityPer: 1, MaterialRole: "input", FeedType: "backflush",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_operation_materials: %d 条", countOrMore(db, &model.BOMOperationMaterial{}))
}

func seedBOMChanges(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMChange{}).Count(&c)
	if c > 0 { log.Printf("bom_changes: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i, bom := range boms {
		it := model.BOMChange{
			ID: model.NewID(fmt.Sprintf("CHG-%03d", i+1)), ChangeNo: fmt.Sprintf("ECO-%04d", i+1),
			BOMID: bom.ID, ChangeType: "eco", Title: fmt.Sprintf("工程变更-%d", i+1),
			Description: "测试变更", Reason: "设计优化", Status: "draft", Priority: "normal",
			FromVersion: "1.0", ToVersion: "1.1", DispositionInventory: "use_up",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_changes: %d 条", countOrMore(db, &model.BOMChange{}))
}

func seedBOMChangeItems(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMChangeItem{}).Count(&c)
	if c > 0 { log.Printf("bom_change_items: %d 条，跳过", c); return }
	var changes []model.BOMChange
	db.Limit(3).Find(&changes)
	for i, ch := range changes {
		it := model.BOMChangeItem{
			ID: model.NewID(fmt.Sprintf("CHI-%03d", i+1)), ChangeID: ch.ID,
			ChangeAction: "modify", Reason: "测试变更行",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_change_items: %d 条", countOrMore(db, &model.BOMChangeItem{}))
}

func seedBOMInstallationPoints(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMInstallationPoint{}).Count(&c)
	if c > 0 { log.Printf("bom_installation_points: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(5).Find(&boms)
	pointTypes := []string{"camera", "sensor", "controller", "display", "gateway"}
	for i, bom := range boms {
		it := model.BOMInstallationPoint{
			ID: model.NewID(fmt.Sprintf("IPT-%03d", i+1)), BOMID: bom.ID,
			PointCode: fmt.Sprintf("PT-%03d", i+1), PointName: fmt.Sprintf("安装点位-%d", i+1),
			PointType: pointTypes[i%len(pointTypes)], Zone: "A区", Building: "1号楼",
			Floor: "3F", NetworkType: "wired", PowerSource: "POE",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_installation_points: %d 条", countOrMore(db, &model.BOMInstallationPoint{}))
}

func seedBOMPointDevices(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMPointDevice{}).Count(&c)
	if c > 0 { log.Printf("bom_point_devices: %d 条，跳过", c); return }
	var points []model.BOMInstallationPoint
	db.Limit(5).Find(&points)
	var items []model.BOMItem
	db.Limit(5).Find(&items)
	for i, pt := range points {
		if i >= len(items) { break }
		it := model.BOMPointDevice{
			ID: model.NewID(fmt.Sprintf("PDV-%03d", i+1)), PointID: pt.ID,
			BOMItemID: items[i].ID, BOMID: pt.BOMID,
			DeviceRole: "main", Quantity: 1, InstallationNotes: "测试安装",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_point_devices: %d 条", countOrMore(db, &model.BOMPointDevice{}))
}

func seedBOMWhereUsed(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMWhereUsed{}).Count(&c)
	if c > 0 { log.Printf("bom_where_used: %d 条，跳过", c); return }
	var materials []model.Material
	db.Limit(5).Find(&materials)
	var boms []model.BOM
	db.Limit(5).Find(&boms)
	var items []model.BOMItem
	db.Limit(5).Find(&items)
	for i := 0; i < 5 && i < len(materials) && i < len(boms) && i < len(items); i++ {
		it := model.BOMWhereUsed{
			ID: model.NewID(fmt.Sprintf("WU-%03d", i+1)), MaterialID: materials[i].ID,
			BOMID: boms[i].ID, BOMItemID: items[i].ID, BOMType: "mbom",
			Quantity: 1, Level: 1, IsDirect: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_where_used: %d 条", countOrMore(db, &model.BOMWhereUsed{}))
}

func seedBOMCostBreakdown(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMCostBreakdown{}).Count(&c)
	if c > 0 { log.Printf("bom_cost_breakdown: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	costTypes := []string{"material", "labor", "overhead"}
	for i, bom := range boms {
		for j, ct := range costTypes {
			it := model.BOMCostBreakdown{
				ID: model.NewID(fmt.Sprintf("COST-%d-%d", i+1, j+1)), BOMID: bom.ID,
				CostType: ct, CostCategory: fmt.Sprintf("分类-%s", ct),
				Amount: float64(1000 * (i+1)), Percentage: float64(33.33),
				CalculationBasis: "标准成本", CalculatedAt: now,
			}
			db.Create(&it)
		}
	}
	log.Printf("bom_cost_breakdown: %d 条", countOrMore(db, &model.BOMCostBreakdown{}))
}

// ============================================================
// BOM 版本与同步
// ============================================================

func seedBOMVersions(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMVersion{}).Count(&c)
	if c > 0 { log.Printf("bom_versions: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i, bom := range boms {
		snapshot, _ := json.Marshal(map[string]string{"version": fmt.Sprintf("%d.0", i+1)})
		it := model.BOMVersion{
			ID: model.NewID(fmt.Sprintf("BV-%03d", i+1)), BOMID: bom.ID,
			Version: fmt.Sprintf("%d.0", i+1), Snapshot: snapshot,
			ChangeNote: "初始版本", ChangedByName: "管理员",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_versions: %d 条", countOrMore(db, &model.BOMVersion{}))
}

func seedBOMSyncRules(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMSyncRule{}).Count(&c)
	if c > 0 { log.Printf("bom_sync_rules: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Where("bom_scope = ?", "project").Limit(1).Find(&boms)
	var childBoms []model.BOM
	db.Where("bom_scope = ?", "batch").Limit(1).Find(&childBoms)
	if len(boms) > 0 && len(childBoms) > 0 {
		it := model.BOMSyncRule{
			ID: model.NewID("SYNC-001"), SourceBOMID: boms[0].ID, SourceScope: "project",
			TargetBOMID: childBoms[0].ID, TargetScope: "batch",
			SyncDirection: "downward", SyncStrategy: "incremental",
			ConflictRule: "source_wins", AutoNotify: true, IsActive: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_sync_rules: %d 条", countOrMore(db, &model.BOMSyncRule{}))
}

func seedBOMChangeNotifications(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMChangeNotification{}).Count(&c)
	if c > 0 { log.Printf("bom_change_notifications: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i, bom := range boms {
		affected, _ := json.Marshal([]string{"item-1", "item-2"})
		it := model.BOMChangeNotification{
			ID: model.NewID(fmt.Sprintf("CN-%03d", i+1)), BOMID: bom.ID, BOMScope: bom.BomScope,
			ChangeType: "update", AffectedItems: affected, Severity: "info",
			Status: "pending", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_change_notifications: %d 条", countOrMore(db, &model.BOMChangeNotification{}))
}

func seedBOMConfigTemplates(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMConfigTemplate{}).Count(&c)
	if c > 0 { log.Printf("bom_config_templates: %d 条，跳过", c); return }
	tmplData, _ := json.Marshal(map[string]interface{}{"items": []string{}})
	for i := 1; i <= 3; i++ {
		it := model.BOMConfigTemplate{
			ID: model.NewID(fmt.Sprintf("CFG-%03d", i)), Name: fmt.Sprintf("组态模板-%d", i),
			Code: fmt.Sprintf("CFG-TPL-%03d", i), Description: "测试组态模板",
			IndustryType: "manufacturing", Scope: "product", TemplateData: tmplData,
			IsActive: true, Version: "1.0", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_config_templates: %d 条", countOrMore(db, &model.BOMConfigTemplate{}))
}

func seedBOMConfigRules(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMConfigRule{}).Count(&c)
	if c > 0 { log.Printf("bom_config_rules: %d 条，跳过", c); return }
	var tmpls []model.BOMConfigTemplate
	db.Limit(3).Find(&tmpls)
	for i, t := range tmpls {
		cond, _ := json.Marshal(map[string]interface{}{"field": "qty", "op": ">", "value": 10})
		action, _ := json.Marshal(map[string]interface{}{"type": "add_item", "material": "MAT-001"})
		it := model.BOMConfigRule{
			ID: model.NewID(fmt.Sprintf("CFR-%03d", i+1)), TemplateID: t.ID,
			Name: fmt.Sprintf("规则-%d", i+1), RuleType: "condition", Priority: i+1,
			Condition: cond, Action: action, IsActive: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_config_rules: %d 条", countOrMore(db, &model.BOMConfigRule{}))
}

func seedBOMBatchOperations(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMBatchOperation{}).Count(&c)
	if c > 0 { log.Printf("bom_batch_operations: %d 条，跳过", c); return }
	payload, _ := json.Marshal([]map[string]string{{"bom_id": "test"}})
	for i := 1; i <= 3; i++ {
		it := model.BOMBatchOperation{
			ID: model.NewID(fmt.Sprintf("BOP-%03d", i)), OperationType: "batch_import",
			TargetType: "bom_item", TotalCount: 100, SuccessCount: 95, FailedCount: 5,
			Payload: payload, Status: "success", DurationMs: 1500, CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_batch_operations: %d 条", countOrMore(db, &model.BOMBatchOperation{}))
}

// ============================================================
// BOM 关系与组件
// ============================================================

func seedBOMAssemblies(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMAssembly{}).Count(&c)
	if c > 0 { log.Printf("bom_assemblies: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(4).Find(&boms)
	for i := 0; i < len(boms)-1; i += 2 {
		it := model.BOMAssembly{
			ID: model.NewID(fmt.Sprintf("ASM-%03d", i+1)), AssemblyBOMID: boms[i].ID,
			ComponentBOMID: boms[i+1].ID, Quantity: 1, SortOrder: i+1,
			Remark: "测试组装关系", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_assemblies: %d 条", countOrMore(db, &model.BOMAssembly{}))
}

func seedBOMOverrides(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMOverride{}).Count(&c)
	if c > 0 { log.Printf("bom_overrides: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	var items []model.BOMItem
	db.Limit(3).Find(&items)
	for i := 0; i < 3 && i < len(boms) && i < len(items); i++ {
		it := model.BOMOverride{
			ID: model.NewID(fmt.Sprintf("OVR-%03d", i+1)), ChildBOMID: boms[i].ID,
			ParentItemID: items[i].ID, OverrideType: "modify",
			Reason: "测试覆盖", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_overrides: %d 条", countOrMore(db, &model.BOMOverride{}))
}

func seedBOMAuditLogs(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMAuditLog{}).Count(&c)
	if c > 0 { log.Printf("bom_audit_logs: %d 条，跳过", c); return }
	var items []model.BOMItem
	db.Limit(5).Find(&items)
	for i, item := range items {
		it := model.BOMAuditLog{
			ID: model.NewID(fmt.Sprintf("BAL-%03d", i+1)), EntityType: "bom_item",
			EntityID: item.ID, Action: "update", FieldName: "quantity",
			OldValue: "1.000", NewValue: "2.000", ChangedAt: now,
			ChangeReason: "测试审计", BomScope: "product",
		}
		db.Create(&it)
	}
	log.Printf("bom_audit_logs: %d 条", countOrMore(db, &model.BOMAuditLog{}))
}

// ============================================================
// BOM Studio
// ============================================================

func seedBOMItemModels(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMItemModel{}).Count(&c)
	if c > 0 { log.Printf("bom_item_models: %d 条，跳过", c); return }
	var items []model.BOMItem
	db.Limit(3).Find(&items)
	var assets []model.ModelAsset
	db.Limit(3).Find(&assets)
	for i := 0; i < 3 && i < len(items) && i < len(assets); i++ {
		pos, _ := json.Marshal(map[string]float64{"x": 0, "y": 0, "z": float64(i)})
		rot, _ := json.Marshal(map[string]float64{"x": 0, "y": 0, "z": 0})
		sc, _ := json.Marshal(map[string]float64{"x": 1, "y": 1, "z": 1})
		it := model.BOMItemModel{
			ID: model.NewID(fmt.Sprintf("BIM-%03d", i+1)), BOMItemID: items[i].ID,
			ModelAssetID: assets[i].ID, Version: 1, Position: pos, Rotation: rot, Scale: sc,
			IsActive: true, BindNote: "测试绑定", BoundAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_item_models: %d 条", countOrMore(db, &model.BOMItemModel{}))
}

func seedBOMItemSubstitutes(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMItemSubstitute{}).Count(&c)
	if c > 0 { log.Printf("bom_item_substitutes: %d 条，跳过", c); return }
	var items []model.BOMItem
	db.Limit(3).Find(&items)
	var materials []model.Material
	db.Limit(5).Find(&materials)
	for i := 0; i < 3 && i < len(items) && i+1 < len(materials); i++ {
		it := model.BOMItemSubstitute{
			ID: model.NewID(fmt.Sprintf("BIS-%03d", i+1)), BOMItemID: items[i].ID,
			MaterialID: materials[i+1].ID, Priority: i+1, Remark: "替代物料",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_item_substitutes: %d 条", countOrMore(db, &model.BOMItemSubstitute{}))
}

func seedBOMItemProcesses(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMItemProcess{}).Count(&c)
	if c > 0 { log.Printf("bom_item_processes: %d 条，跳过", c); return }
	var items []model.BOMItem
	db.Limit(3).Find(&items)
	for i, item := range items {
		it := model.BOMItemProcess{
			ID: model.NewID(fmt.Sprintf("BIP-%03d", i+1)), BOMItemID: item.ID,
			ProcessCode: fmt.Sprintf("OP-%03d", i+1), Sequence: i+1,
			LaborMinutes: 30, Workstation: "WS-001", Remark: "测试工序",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_item_processes: %d 条", countOrMore(db, &model.BOMItemProcess{}))
}

func seedBOMProcessSteps(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMProcessStep{}).Count(&c)
	if c > 0 { log.Printf("bom_process_steps: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	stepNames := []string{"SMT贴片", "波峰焊", "ICT测试", "FCT测试", "组装", "老化", "包装"}
	for i, bom := range boms {
		for j := 0; j < 3 && j < len(stepNames); j++ {
			it := model.BOMProcessStep{
				ID: model.NewID(fmt.Sprintf("BPS-%d-%d", i+1, j+1)), BOMID: bom.ID,
				StepNo: j + 1, Code: fmt.Sprintf("STEP-%03d", i*3+j+1),
				Name: stepNames[(i*3+j)%len(stepNames)], Workstation: "WS-001",
				SetupMinutes: 5, RunMinutes: 15, DurationMin: 20,
				SortOrder: j + 1, CreatedAt: now, UpdatedAt: now,
			}
			db.Create(&it)
		}
	}
	log.Printf("bom_process_steps: %d 条", countOrMore(db, &model.BOMProcessStep{}))
}

func seedBOM3DEditorStates(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOM3DEditorState{}).Count(&c)
	if c > 0 { log.Printf("bom_3d_editor_states: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i, bom := range boms {
		sceneState, _ := json.Marshal(map[string]interface{}{
			"camera": map[string]float64{"x": 0, "y": 5, "z": 10},
			"target": map[string]float64{"x": 0, "y": 0, "z": 0},
			"decompose": 0.5,
		})
		it := model.BOM3DEditorState{
			ID: model.NewID(fmt.Sprintf("3DS-%03d", i+1)), BOMID: bom.ID,
			SceneState: string(sceneState), CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_3d_editor_states: %d 条", countOrMore(db, &model.BOM3DEditorState{}))
}

func seedBOMFeederConfigs(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BOMFeederConfig{}).Count(&c)
	if c > 0 { log.Printf("bom_feeder_configs: %d 条，跳过", c); return }
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	var materials []model.Material
	db.Limit(3).Find(&materials)
	for i := 0; i < 3 && i < len(boms) && i < len(materials); i++ {
		it := model.BOMFeederConfig{
			ID: string(idgen.GenerateByModule("bom")), BOMID: string(boms[i].ID),
			ProductionLineID: "PL-001", StationCode: fmt.Sprintf("ST-%03d", i+1),
			FeederSlot: fmt.Sprintf("SLOT-%d", i+1), MaterialID: string(materials[i].ID),
			MaterialCode: string(materials[i].Code), MaterialName: string(materials[i].Name),
			QuantityPerPanel: 1, PanelSize: 1, FeedType: "tape",
			ScanRequired: true, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("bom_feeder_configs: %d 条", countOrMore(db, &model.BOMFeederConfig{}))
}

// ============================================================
// 合同扩展
// ============================================================

func getAdminIDStr() string { return "USER-ADMIN" }

func seedContractVersions(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractVersion{}).Count(&c)
	if c > 0 { log.Printf("contract_versions: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(5).Find(&contracts)
	for i, ct := range contracts {
		vc, _ := json.Marshal(map[string]string{"contract_no": ct.ContractNo, "title": ct.Title})
		it := model.ContractVersion{
			ID: model.NewID(fmt.Sprintf("CTV-%03d", i+1)), ContractID: ct.ID,
			VersionNumber: 1, VersionContent: string(vc),
			ChangeType: "create", ChangedBy: adminID, ChangedAt: now,
			IsCurrent: true,
		}
		db.Create(&it)
	}
	log.Printf("contract_versions: %d 条", countOrMore(db, &model.ContractVersion{}))
}

func seedContractChangeTracks(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractChangeTrack{}).Count(&c)
	if c > 0 { log.Printf("contract_change_tracks: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractChangeTrack{
			ID: model.NewID(fmt.Sprintf("CCT-%03d", i+1)), ContractID: ct.ID,
			FieldName: "total_amount", OldValue: "100000.00", NewValue: "120000.00",
			ChangeReason: "价格调整", ChangedBy: adminID, ChangedAt: now,
			ApprovalStatus: "approved",
		}
		db.Create(&it)
	}
	log.Printf("contract_change_tracks: %d 条", countOrMore(db, &model.ContractChangeTrack{}))
}

func seedContractOriginals(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractOriginal{}).Count(&c)
	if c > 0 { log.Printf("contract_originals: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractOriginal{
			ID: model.NewID(fmt.Sprintf("COR-%03d", i+1)), ContractID: ct.ID,
			OCRStatus: "completed", OCRConfidence: 95.5, ScanQuality: "high",
			IsSigned: true, SignStatus: "complete", ArchiveStatus: "active",
			RetentionPeriod: 10, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_originals: %d 条", countOrMore(db, &model.ContractOriginal{}))
}

func seedContractClauseLibrary(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractClauseLibrary{}).Count(&c)
	if c > 0 { log.Printf("contract_clause_library: %d 条，跳过", c); return }
	categories := []string{"payment", "delivery", "quality", "liability", "termination"}
	for i, cat := range categories {
		it := model.ContractClauseLibrary{
			ID: model.NewID(fmt.Sprintf("CCL-%03d", i+1)), ClauseCode: fmt.Sprintf("CLS-%03d", i+1),
			ClauseName: fmt.Sprintf("%s条款", cat), ClauseCategory: cat,
			ClauseContent: fmt.Sprintf("这是关于%s的标准条款内容。", cat),
			IsMandatory: i == 0, IsActive: true, LegalApproved: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_clause_library: %d 条", countOrMore(db, &model.ContractClauseLibrary{}))
}

func seedContractApprovalFlows(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractApprovalFlow{}).Count(&c)
	if c > 0 { log.Printf("contract_approval_flows: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractApprovalFlow{
			ID: model.NewID(fmt.Sprintf("CAF-%03d", i+1)), ContractID: ct.ID,
			FlowType: "internal", CurrentStep: 1, TotalSteps: 3,
			FlowStatus: "processing", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_approval_flows: %d 条", countOrMore(db, &model.ContractApprovalFlow{}))
}

func seedContractApprovalSteps(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractApprovalStep{}).Count(&c)
	if c > 0 { log.Printf("contract_approval_steps: %d 条，跳过", c); return }
	var flows []model.ContractApprovalFlow
	db.Limit(3).Find(&flows)
	stepNames := []string{"法务审核", "财务审核", "领导审批"}
	for _, f := range flows {
		for j, sn := range stepNames {
			it := model.ContractApprovalStep{
				ID: model.NewID(fmt.Sprintf("CAS-%s-%d", f.ID[len(f.ID)-3:], j+1)),
				FlowID: f.ID, StepNumber: j + 1, StepName: sn,
				ApproverType: "role", IsRequired: true, CreatedAt: now,
			}
			db.Create(&it)
		}
	}
	log.Printf("contract_approval_steps: %d 条", countOrMore(db, &model.ContractApprovalStep{}))
}

func seedContractRelatedDocuments(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractRelatedDocument{}).Count(&c)
	if c > 0 { log.Printf("contract_related_documents: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractRelatedDocument{
			ID: model.NewID(fmt.Sprintf("CRD-%03d", i+1)), ContractID: ct.ID,
			DocumentType: "attachment", DocumentName: fmt.Sprintf("附件-%d.pdf", i+1),
			DocumentDesc: "测试附件", UploadAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_related_documents: %d 条", countOrMore(db, &model.ContractRelatedDocument{}))
}

func seedContractTemplateVars(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractTemplateVar{}).Count(&c)
	if c > 0 { log.Printf("contract_template_vars: %d 条，跳过", c); return }
	var tmpls []model.ContractTemplate
	db.Limit(3).Find(&tmpls)
	varGroups := []string{"主体", "价款", "履约", "违约"}
	for i, t := range tmpls {
		for j, vg := range varGroups {
			it := model.ContractTemplateVar{
				ID: model.NewID(fmt.Sprintf("CTVAR-%d-%d", i+1, j+1)), TemplateID: t.ID,
				VarKey: fmt.Sprintf("custom.%s.%d", vg, j+1), VarLabel: fmt.Sprintf("%s变量-%d", vg, j+1),
				VarType: "string", VarGroup: vg, SortOrder: j + 1,
				CreatedAt: now,
			}
			db.Create(&it)
		}
	}
	log.Printf("contract_template_vars: %d 条", countOrMore(db, &model.ContractTemplateVar{}))
}

func seedContractParties(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractParty{}).Count(&c)
	if c > 0 { log.Printf("contract_parties: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(5).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractParty{
			ID: model.NewID(fmt.Sprintf("CPTY-%03d", i+1)), ContractID: ct.ID,
			PartyRole: "seller", PartyType: "organization", PartyName: ct.Title,
			SignOrder: 1, SignStatus: "signed", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_parties: %d 条", countOrMore(db, &model.ContractParty{}))
}

func seedContractItems(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractItem{}).Count(&c)
	if c > 0 { log.Printf("contract_items: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(5).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractItem{
			ID: model.NewID(fmt.Sprintf("CITM-%03d", i+1)), ContractID: ct.ID,
			LineNo: 1, ItemType: "goods", ItemName: fmt.Sprintf("合同标的-%d", i+1),
			SpecModel: fmt.Sprintf("规格-%d", i+1), Unit: "套",
			Quantity: 1, UnitPrice: 10000, Amount: 10000,
			TaxRate: 0.13, TaxAmount: 1300, TotalAmount: 11300,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_items: %d 条", countOrMore(db, &model.ContractItem{}))
}

func seedContractSignatures(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractSignature{}).Count(&c)
	if c > 0 { log.Printf("contract_signatures: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractSignature{
			ID: model.NewID(fmt.Sprintf("CSIG-%03d", i+1)), ContractID: ct.ID,
			SignRole: "seller", SignMethod: "electronic_reliable",
			SignService: "cfca", SignStatus: "signed", SignOrder: 1,
			VerifyStatus: "verified", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_signatures: %d 条", countOrMore(db, &model.ContractSignature{}))
}

func seedContractOCRResults(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractOCRResult{}).Count(&c)
	if c > 0 { log.Printf("contract_ocr_results: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractOCRResult{
			ID: model.NewID(fmt.Sprintf("COCR-%03d", i+1)), ContractID: ct.ID,
			OCRSource: "python", OCRStatus: "completed", Confidence: 92.5,
			RawText: "OCR识别文本内容", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_ocr_results: %d 条", countOrMore(db, &model.ContractOCRResult{}))
}

func seedContractArchives(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractArchive{}).Count(&c)
	if c > 0 { log.Printf("contract_archives: %d 条，跳过", c); return }
	var contracts []model.Contract
	db.Limit(3).Find(&contracts)
	for i, ct := range contracts {
		it := model.ContractArchive{
			ID: model.NewID(fmt.Sprintf("CARC-%03d", i+1)), ContractID: ct.ID,
			ArchiveNo: fmt.Sprintf("ARC-%04d", i+1), FondCode: "F001",
			CategoryCode: "C01", Year: 2026, SequenceNo: i+1,
			ArchiveFormat: "ofd", IntegrityHash: "abc123def456",
			RetentionPeriod: 10, ArchiveStatus: "archived",
			ArchivedAt: now, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_archives: %d 条", countOrMore(db, &model.ContractArchive{}))
}

func seedContractArchiveFiles(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ContractArchiveFile{}).Count(&c)
	if c > 0 { log.Printf("contract_archive_files: %d 条，跳过", c); return }
	var archives []model.ContractArchive
	db.Limit(3).Find(&archives)
	for i, a := range archives {
		it := model.ContractArchiveFile{
			ID: model.NewID(fmt.Sprintf("CARF-%03d", i+1)), ArchiveID: a.ID,
			FileName: fmt.Sprintf("归档文件-%d.ofd", i+1), FileType: "main_body",
			FileURL: fmt.Sprintf("/storage/archive/%d.ofd", i+1),
			FileHash: "abc123", FileSize: 102400, FileFormat: "ofd",
			SortOrder: 1, CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("contract_archive_files: %d 条", countOrMore(db, &model.ContractArchiveFile{}))
}

// ============================================================
// 发票扩展
// ============================================================

func seedInvoiceVerifications(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceVerification{}).Count(&c)
	if c > 0 { log.Printf("invoice_verifications: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		it := model.InvoiceVerification{
			ID: model.NewID(fmt.Sprintf("IVR-%03d", i+1)), InvoiceID: inv.ID,
			VerifyChannel: "国家税务总局", VerifyAt: now,
			VerifyResult: "pass", PlatformData: "{}", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_verifications: %d 条", countOrMore(db, &model.InvoiceVerification{}))
}

func seedInvoiceCertifications(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceCertification{}).Count(&c)
	if c > 0 { log.Printf("invoice_certifications: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		it := model.InvoiceCertification{
			ID: model.NewID(fmt.Sprintf("ICR-%03d", i+1)), InvoiceID: inv.ID,
			CertNo: fmt.Sprintf("CERT-%04d", i+1), SelectStatus: "selected",
			CertifyPeriod: "2026-07", CertifyResult: "pass",
			PlatformResponse: "{}", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_certifications: %d 条", countOrMore(db, &model.InvoiceCertification{}))
}

func seedInvoiceOCRResults_(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceOCRResult{}).Count(&c)
	if c > 0 { log.Printf("invoice_ocr_results: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		it := model.InvoiceOCRResult{
			ID: model.NewID(fmt.Sprintf("IOCR-%03d", i+1)), InvoiceID: inv.ID,
			OCRSource: "python", OCRStatus: "completed", Confidence: 95.0,
			StructuredData: "{}", CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_ocr_results: %d 条", countOrMore(db, &model.InvoiceOCRResult{}))
}

func seedInvoicePrintHistory(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoicePrintHistory{}).Count(&c)
	if c > 0 { log.Printf("invoice_print_history: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		it := model.InvoicePrintHistory{
			ID: model.NewID(fmt.Sprintf("IPH-%03d", i+1)), InvoiceID: inv.ID,
			PrintTime: now, PrintCount: 1, PrintFormat: "pdf",
			FilePath: fmt.Sprintf("/storage/print/invoice-%d.pdf", i+1),
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_print_history: %d 条", countOrMore(db, &model.InvoicePrintHistory{}))
}

func seedInvoiceComplianceChecks(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceComplianceCheck{}).Count(&c)
	if c > 0 { log.Printf("invoice_compliance_checks: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		details, _ := json.Marshal([]map[string]string{{"rule": "tax_rate", "result": "pass"}})
		it := model.InvoiceComplianceCheck{
			ID: model.NewID(fmt.Sprintf("ICC-%03d", i+1)), InvoiceID: inv.ID,
			CheckType: "vat_format", CheckResult: "pass", CheckDetails: details,
			CheckedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_compliance_checks: %d 条", countOrMore(db, &model.InvoiceComplianceCheck{}))
}

func seedInvoiceRedLetters(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceRedLetter{}).Count(&c)
	if c > 0 { log.Printf("invoice_red_letters: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(2).Find(&invoices)
	for i, inv := range invoices {
		it := model.InvoiceRedLetter{
			ID: model.NewID(fmt.Sprintf("IRL-%03d", i+1)), InfoNo: fmt.Sprintf("RL-%04d", i+1),
			OriginalInvoiceID: inv.ID, Reason: "退货", ApplyType: "buyer",
			TotalAmount: 1000, TaxAmount: 130, Status: "draft",
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_red_letters: %d 条", countOrMore(db, &model.InvoiceRedLetter{}))
}

func seedInvoiceDesigns(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceDesign{}).Count(&c)
	if c >= 3 { log.Printf("invoice_designs: %d 条，跳过", c); return }
	var tmpls []model.InvoiceTemplate
	db.Limit(3).Find(&tmpls)
	for i, t := range tmpls {
		designData, _ := json.Marshal(map[string]string{"style": "standard", "paper": "A4"})
		it := model.InvoiceDesign{
			ID: model.NewID(fmt.Sprintf("IDSN-%03d", i+1)), DesignNo: fmt.Sprintf("DSN-%04d", i+1),
			TemplateID: t.ID, DesignData: designData, DesignStatus: "active",
			Version: 1, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_designs: %d 条", countOrMore(db, &model.InvoiceDesign{}))
}

// ============================================================
// 资金与海关
// ============================================================

func seedCashReceiptWriteOffs(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.CashReceiptWriteOff{}).Count(&c)
	if c > 0 { log.Printf("cash_receipt_write_offs: %d 条，跳过", c); return }
	var receipts []model.CashReceipt
	db.Limit(3).Find(&receipts)
	for i, r := range receipts {
		it := model.CashReceiptWriteOff{
			ID: model.NewID(fmt.Sprintf("CRWO-%03d", i+1)), ReceiptID: r.ID,
			ReferenceType: "invoice", WriteOffAmount: r.Amount * 0.5,
			WriteOffDate: now.Format("2006-01-02"), Remark: "测试核销",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("cash_receipt_write_offs: %d 条", countOrMore(db, &model.CashReceiptWriteOff{}))
}

func seedCashReceiptSummaries(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.CashReceiptSummary{}).Count(&c)
	if c > 0 { log.Printf("cash_receipt_summaries: %d 条，跳过", c); return }
	periods := []string{"2026-06", "2026-07"}
	for i, p := range periods {
		it := model.CashReceiptSummary{
			ID: fmt.Sprintf("CRS-%03d", i+1), Period: p,
			Direction: "receivable", FundType: "goods",
			TotalCount: 10, TotalAmount: 500000,
			ReconciledAmount: 300000, PendingAmount: 200000,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("cash_receipt_summaries: %d 条", countOrMore(db, &model.CashReceiptSummary{}))
}

func seedCustomsPaymentCertificates(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.CustomsPaymentCertificate{}).Count(&c)
	if c > 0 { log.Printf("customs_payment_certificates: %d 条，跳过", c); return }
	var invoices []model.Invoice
	db.Limit(3).Find(&invoices)
	for i, inv := range invoices {
		it := model.CustomsPaymentCertificate{
			ID: model.NewID(fmt.Sprintf("CPC-%03d", i+1)), InvoiceID: inv.ID,
			PaymentNo: fmt.Sprintf("PAY-%04d", i+1), CustomsDeclarationNo: fmt.Sprintf("CD-%04d", i+1),
			ImportPort: "上海港", CustomsCode: "0100", GoodsName: "电子元器件",
			DutiableValue: 100000, CustomsDuty: 5000, ImportVAT: 13000,
			DeductibleStatus: "pending", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("customs_payment_certificates: %d 条", countOrMore(db, &model.CustomsPaymentCertificate{}))
}

// ============================================================
// 其他业务表
// ============================================================

func seedBatchLineageEvents(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.BatchLineageEvent{}).Count(&c)
	if c > 0 { log.Printf("batch_lineage_events: %d 条，跳过", c); return }
	var batches []model.GoodsBatch
	db.Limit(5).Find(&batches)
	eventTypes := []string{"split", "merge", "transfer", "create", "complete"}
	for i, b := range batches {
		// 使用相邻批次作为 parent/target 避免外键约束
		var parentID, targetID *model.ID
		if i > 0 {
			pid := batches[i-1].ID
			parentID = &pid
		}
		if i+1 < len(batches) {
			tid := batches[i+1].ID
			targetID = &tid
		}
		// 如果没有前后批次，使用自身
		if parentID == nil {
			parentID = &b.ID
		}
		if targetID == nil {
			targetID = &b.ID
		}
		it := model.BatchLineageEvent{
			ID: model.NewID(fmt.Sprintf("BLE-%03d", i+1)), BatchID: b.ID,
			ParentBatchID: parentID, TargetBatchID: targetID,
			EventType: eventTypes[i%len(eventTypes)], Stage: "processing",
			OperatorName: "管理员", Remark: "测试事件", 
			SourceIDsRaw: []byte("[]"), Extra: []byte("{}"),
			CreatedAt: now,
		}
		// 使用Raw SQL设置project_id（模型中无此字段但是DB有NOT NULL + FK约束）
		db.Exec(`INSERT INTO batch_lineage_events (id, batch_id, parent_batch_id, target_batch_id, source_ids, event_type, stage, operator_name, remark, extra, project_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.ID, it.BatchID, it.ParentBatchID, it.TargetBatchID, "[]", it.EventType, it.Stage, it.OperatorName, it.Remark, "{}", b.ProjectID, now)
	}
	log.Printf("batch_lineage_events: %d 条", countOrMore(db, &model.BatchLineageEvent{}))
}

func seedDataOperations(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.DataOperation{}).Count(&c)
	if c > 0 { log.Printf("data_operations: %d 条，跳过", c); return }
	opTypes := []string{"import", "export", "sync"}
	for i, ot := range opTypes {
		it := model.DataOperation{
			ID: model.NewID(fmt.Sprintf("DOP-%03d", i+1)), OperationNo: fmt.Sprintf("OP-%04d", i+1),
			OperationType: ot, EntityType: "project", FileName: fmt.Sprintf("data-%d.xlsx", i+1),
			TotalRows: 100, SuccessRows: 95, FailedRows: 5, Status: "completed",
			CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("data_operations: %d 条", countOrMore(db, &model.DataOperation{}))
}

func seedFieldModules(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.FieldModule{}).Count(&c)
	if c > 0 { log.Printf("field_modules: %d 条，跳过", c); return }
	modules := []struct{ key, name, mtype string }{
		{"delivery", "交付签收", "field"}, {"installation", "安装调试", "field"},
		{"acceptance", "验收上线", "field"}, {"asset", "资产管理", "field"},
		{"maintenance", "运维服务", "field"},
	}
	for i, m := range modules {
		schema, _ := json.Marshal(map[string]interface{}{"fields": []string{"status", "date", "remark"}})
		it := model.FieldModule{
			ID: model.NewID(fmt.Sprintf("FM-%03d", i+1)), ModuleKey: m.key,
			ModuleName: m.name, ModuleType: m.mtype, Icon: "field",
			SortOrder: i + 1, IsActive: true, SchemaDefinition: string(schema),
			WorkflowConfig: "{}", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("field_modules: %d 条", countOrMore(db, &model.FieldModule{}))
}

func seedImportExportTemplates(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ImportExportTemplate{}).Count(&c)
	if c > 0 { log.Printf("import_export_templates: %d 条，跳过", c); return }
	entities := []string{"project", "contract", "material", "product", "customer"}
	for i, e := range entities {
		colConfig, _ := json.Marshal([]map[string]string{{"field": "name", "label": "名称"}})
		it := model.ImportExportTemplate{
			ID: model.NewID(fmt.Sprintf("IET-%03d", i+1)), TemplateKey: fmt.Sprintf("TPL-%s", e),
			TemplateName: fmt.Sprintf("%s导入模板", e), EntityType: e,
			TemplateType: "import", ColumnConfig: string(colConfig),
			ValidationRules: "{}", DefaultValues: "{}",
			IsDefault: i == 0, IsActive: true, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("import_export_templates: %d 条", countOrMore(db, &model.ImportExportTemplate{}))
}

func seedMaterialFavorites(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.MaterialFavorite{}).Count(&c)
	if c > 0 { log.Printf("material_favorites: %d 条，跳过", c); return }
	var materials []model.Material
	db.Limit(5).Find(&materials)
	for i, m := range materials {
		it := model.MaterialFavorite{
			ID: model.NewID(fmt.Sprintf("MFV-%03d", i+1)), UserID: adminID,
			MaterialID: m.ID, CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("material_favorites: %d 条", countOrMore(db, &model.MaterialFavorite{}))
}

func seedMaterialFeedingRecords(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.MaterialFeedingRecord{}).Count(&c)
	if c > 0 { log.Printf("material_feeding_records: %d 条，跳过", c); return }
	var orders []model.ProductionOrder
	db.Limit(3).Find(&orders)
	var materials []model.Material
	db.Limit(3).Find(&materials)
	var boms []model.BOM
	db.Limit(3).Find(&boms)
	for i := 0; i < 3 && i < len(orders) && i < len(materials) && i < len(boms); i++ {
		it := model.MaterialFeedingRecord{
			ID: string(idgen.GenerateByModule("material")), FeedNo: fmt.Sprintf("FEED-%04d", i+1),
			ProductionOrderID: string(orders[i].ID), ProductionOrderNo: string(orders[i].ProductionOrderNo),
			BOMID: string(boms[i].ID), LineCode: "PL-001", StationCode: "ST-001",
			FeederSlot: "SLOT-1", MaterialID: string(materials[i].ID),
			MaterialCode: string(materials[i].Code), MaterialBatchNo: fmt.Sprintf("B-%04d", i+1),
			FeedType: "first_load", VerifyResult: "pass", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("material_feeding_records: %d 条", countOrMore(db, &model.MaterialFeedingRecord{}))
}

func seedTransferOrders(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.TransferOrder{}).Count(&c)
	if c > 0 { log.Printf("transfer_orders: %d 条，跳过", c); return }
	var projects []model.Project
	db.Limit(2).Find(&projects)
	var materials []model.Material
	db.Limit(3).Find(&materials)
	var whs []model.Warehouse
	db.Limit(1).Find(&whs)
	if len(projects) >= 2 && len(materials) > 0 && len(whs) > 0 {
		for i := 0; i < 3 && i < len(materials); i++ {
			it := model.TransferOrder{
				ID: model.NewID(fmt.Sprintf("TRF-%03d", i+1)), TransferNo: fmt.Sprintf("TRF-%04d", i+1),
				FromProjectID: projects[0].ID, ToProjectID: projects[1].ID,
				MaterialID: materials[i].ID, WarehouseID: whs[0].ID,
				Quantity: 10, LotNo: fmt.Sprintf("LOT-%03d", i+1),
				Status: "completed", CreatedAt: now,
			}
			db.Create(&it)
		}
	}
	log.Printf("transfer_orders: %d 条", countOrMore(db, &model.TransferOrder{}))
}

// ============================================================
// 报告模板
// ============================================================

func seedReportTemplateFields(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ReportTemplateField{}).Count(&c)
	if c > 0 { log.Printf("report_template_fields: %d 条，跳过", c); return }
	var samples []model.ReportTemplateSample
	db.Limit(3).Find(&samples)
	for i, s := range samples {
		sid := s.ID
		it := model.ReportTemplateField{
			ID: fmt.Sprintf("RTF-%03d", i+1), SampleID: &sid,
			FieldKey: fmt.Sprintf("field_%d", i+1), FieldLabel: fmt.Sprintf("字段-%d", i+1),
			FieldType: "string", IsCustom: true, SortOrder: i + 1,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("report_template_fields: %d 条", countOrMore(db, &model.ReportTemplateField{}))
}

func seedReportFieldBindings(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ReportFieldBinding{}).Count(&c)
	if c > 0 { log.Printf("report_field_bindings: %d 条，跳过", c); return }
	var fields []model.ReportTemplateField
	db.Limit(3).Find(&fields)
	var sources []model.ReportFieldDataSource
	db.Limit(3).Find(&sources)
	for i := 0; i < 3 && i < len(fields) && i < len(sources); i++ {
		it := model.ReportFieldBinding{
			ID: fmt.Sprintf("RFB-%03d", i+1), FieldID: fields[i].ID,
			DataSourceID: sources[i].ID, BindingType: "direct",
			SourcePath: "$.data", TargetPath: "$.value",
			Priority: i + 1, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("report_field_bindings: %d 条", countOrMore(db, &model.ReportFieldBinding{}))
}

func seedReportSampleRevisions(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.ReportSampleRevision{}).Count(&c)
	if c >= 3 { log.Printf("report_sample_revisions: %d 条，跳过", c); return }
	var samples []model.ReportTemplateSample
	db.Limit(3).Find(&samples)
	for i, s := range samples {
		it := model.ReportSampleRevision{
			ID: fmt.Sprintf("RSR-%03d", i+1), SampleID: s.ID, Revision: 1,
			ChangeSummary: "初始版本", ChangeType: "create",
			ChangedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("report_sample_revisions: %d 条", countOrMore(db, &model.ReportSampleRevision{}))
}

// ============================================================
// 数据不足增强
// ============================================================

func seedMoreEntityCapabilities(db *gorm.DB, now time.Time) {
	var c int64
	db.Model(&model.EntityCapability{}).Count(&c)
	if c >= 5 { log.Printf("entity_capabilities: %d 条，跳过增强", c); return }
	caps := []model.EntityCapability{
		{ID: model.NewID("EC-010"), EntityType: "purchase_order", CapabilityKey: "create", CapabilityName: "创建采购订单", CapabilityType: "action", ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EC-011"), EntityType: "purchase_order", CapabilityKey: "approve", CapabilityName: "审批采购订单", CapabilityType: "action", ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EC-012"), EntityType: "sales_order", CapabilityKey: "create", CapabilityName: "创建销售订单", CapabilityType: "action", ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EC-013"), EntityType: "shipment", CapabilityKey: "track", CapabilityName: "物流追踪", CapabilityType: "action", ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EC-014"), EntityType: "material", CapabilityKey: "search", CapabilityName: "物料搜索", CapabilityType: "action", ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
	}
	for _, c := range caps {
		db.Where("entity_type = ? AND capability_key = ?", c.EntityType, c.CapabilityKey).FirstOrCreate(&c)
	}
	log.Printf("entity_capabilities: %d 条", countOrMore(db, &model.EntityCapability{}))
}

func seedMoreEntityLinks(db *gorm.DB, now time.Time) {
	var c int64
	db.Model(&model.EntityLink{}).Count(&c)
	if c >= 5 { log.Printf("entity_links: %d 条，跳过增强", c); return }
	links := []model.EntityLink{
		{ID: model.NewID("EL-010"), SourceEntityType: "project", TargetEntityType: "purchase_order", LinkType: "one_to_many", LinkName: "项目采购", DisplayOrder: 6, ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EL-011"), SourceEntityType: "project", TargetEntityType: "sales_order", LinkType: "one_to_many", LinkName: "项目销售", DisplayOrder: 7, ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EL-012"), SourceEntityType: "project", TargetEntityType: "shipment", LinkType: "one_to_many", LinkName: "项目发货", DisplayOrder: 8, ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: model.NewID("EL-013"), SourceEntityType: "invoice", TargetEntityType: "payment", LinkType: "one_to_many", LinkName: "发票收款", DisplayOrder: 9, ConfigJSON: "{}", IsActive: true, CreatedAt: now, UpdatedAt: now},
	}
	for _, l := range links {
		db.Where("source_entity_type = ? AND target_entity_type = ?", l.SourceEntityType, l.TargetEntityType).FirstOrCreate(&l)
	}
	log.Printf("entity_links: %d 条", countOrMore(db, &model.EntityLink{}))
}

func seedMoreEquipmentRecords(db *gorm.DB, now time.Time) {
	var c int64
	db.Model(&model.EquipmentRecord{}).Count(&c)
	if c >= 5 { log.Printf("equipment_records: %d 条，跳过增强", c); return }
	for i := 1; i <= 3; i++ {
		it := model.EquipmentRecord{
			ID: string(idgen.GenerateByModule("equipment")), EquipmentID: fmt.Sprintf("EQ-%04d", i),
			EquipmentName: fmt.Sprintf("设备-%d", i), EquipmentType: "smt",
			Status: "running", CollectedAt: now, CreatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("equipment_records: %d 条", countOrMore(db, &model.EquipmentRecord{}))
}

func seedMoreInvoiceDesigns(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Model(&model.InvoiceDesign{}).Count(&c)
	if c >= 3 { log.Printf("invoice_designs: %d 条，跳过增强", c); return }
	var tmpls []model.InvoiceTemplate
	db.Limit(2).Find(&tmpls)
	for i, t := range tmpls {
		designData, _ := json.Marshal(map[string]string{"style": "standard", "paper": "A4"})
		it := model.InvoiceDesign{
			ID: model.NewID(fmt.Sprintf("IDSN-%03d", i+10)), DesignNo: fmt.Sprintf("DSN-%04d", i+10),
			TemplateID: t.ID, DesignData: designData, DesignStatus: "draft",
			Version: 1, CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
	}
	log.Printf("invoice_designs: %d 条", countOrMore(db, &model.InvoiceDesign{}))
}

// permission_audit_logs: 使用 AuditLog 模型，resource_type = "permission" 可区分
// 注意: permission_audit_logs 表结构可能与 audit_logs 一致，无独立模型