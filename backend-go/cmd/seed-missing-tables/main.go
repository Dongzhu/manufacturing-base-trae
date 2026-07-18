package main

import (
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

func count(db *gorm.DB, m interface{}) int64 {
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

	adminID := model.NewID("USER-ADMIN")
	now := time.Now()

	// 目标: 每个表至少5条数据
	seedContractProjectRelations(database, now)
	seedBOMAssembliesMore(database, now)
	seedBOMGuardApprovalRequestsMore(database, adminID, now)
	seedBOMGuardSandboxSessionsMore(database, adminID, now)
	seedBOMSyncRulesMore(database, now)
	seedCashReceiptSummariesMore(database, now)
	seedInvoiceRedLettersMore(database, now)
	seedPermissionAuditLogs(database, adminID, now)

	log.Println("=== 缺失表数据补全完成 ===")
}

// ============================================================
// contract_project_relations (空表, 无Go模型, 用Raw SQL)
// ============================================================
func seedContractProjectRelations(db *gorm.DB, now time.Time) {
	var c int64
	db.Raw("SELECT count(*) FROM contract_project_relations").Scan(&c)
	if c >= 5 { log.Printf("contract_project_relations: %d 条，跳过", c); return }

	// 获取合同和项目ID
	var contracts []struct{ ID string }
	db.Raw("SELECT id FROM contracts LIMIT 10").Scan(&contracts)
	var projects []struct{ ID string }
	db.Raw("SELECT id FROM projects LIMIT 10").Scan(&projects)

	need := int(5 - c)
	inserted := 0
	for i := 0; inserted < need && i < len(contracts) && i < len(projects); i++ {
		contractID := contracts[i].ID
		projectID := projects[i].ID
		allocated := 50000.00 + float64(i*10000)
		ratio := 30.00 + float64(i*10)
		settled := allocated * ratio / 100.0

		db.Exec(`INSERT IGNORE INTO contract_project_relations 
			(id, contract_id, project_id, allocated_amount, settlement_ratio, settled_amount, remark, sort_order, created_at, updated_at) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("CPR-%03d", i+1), contractID, projectID,
			allocated, ratio, settled,
			fmt.Sprintf("合同项目关联-%d", i+1), i+1,
			now, now)
		inserted++
	}
	log.Printf("contract_project_relations: %d 条 (新增)", inserted)
}

// ============================================================
// bom_assemblies (2条→5条)
// ============================================================
func seedBOMAssembliesMore(db *gorm.DB, now time.Time) {
	c := count(db, &model.BOMAssembly{})
	if c >= 5 { log.Printf("bom_assemblies: %d 条，跳过", c); return }

	// 获取已有组合以避免唯一键冲突
	var existing []model.BOMAssembly
	db.Find(&existing)
	usedPairs := make(map[string]bool)
	for _, e := range existing {
		usedPairs[string(e.AssemblyBOMID)+":"+string(e.ComponentBOMID)] = true
	}

	// 获取更多BOM
	var boms []model.BOM
	db.Offset(int(c)).Limit(20).Find(&boms)
	need := int(5 - c)
	inserted := 0
	for i := 0; inserted < need && i+1 < len(boms); i += 2 {
		key := string(boms[i].ID) + ":" + string(boms[i+1].ID)
		if usedPairs[key] {
			continue
		}
		it := model.BOMAssembly{
			ID: model.NewID(fmt.Sprintf("ASM-M%03d", i+1)),
			AssemblyBOMID: boms[i].ID, ComponentBOMID: boms[i+1].ID,
			Quantity: 1, SortOrder: int(c) + inserted + 1,
			Remark: "补充组装关系", CreatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("bom_assemblies: %d 条 (新增 %d)", count(db, &model.BOMAssembly{}), inserted)
}

// ============================================================
// bom_guard_approval_requests (2条→5条)
// ============================================================
func seedBOMGuardApprovalRequestsMore(db *gorm.DB, adminID model.ID, now time.Time) {
	c := count(db, &model.BOMGuardApprovalRequest{})
	if c >= 5 { log.Printf("bom_guard_approval_requests: %d 条，跳过", c); return }

	var boms []model.BOM
	db.Limit(10).Find(&boms)
	need := int(5 - c)
	inserted := 0
	for i := 0; inserted < need && i < len(boms); i++ {
		it := model.BOMGuardApprovalRequest{
			ID: string(idgen.GenerateByModule("bom")),
			SessionID: string(idgen.GenerateByModule("bom")),
			BOMID: string(boms[i].ID), BOMScope: boms[i].BomScope,
			Action: "edit", RiskLevel: "low", Status: "pending",
			RequesterID: string(adminID), CurrentLevel: 1, RequiredLevels: 2,
			RequestReason: fmt.Sprintf("补充审批请求-%d", i+1),
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("bom_guard_approval_requests: %d 条 (新增 %d)", count(db, &model.BOMGuardApprovalRequest{}), inserted)
}

// ============================================================
// bom_guard_sandbox_sessions (2条→5条)
// ============================================================
func seedBOMGuardSandboxSessionsMore(db *gorm.DB, adminID model.ID, now time.Time) {
	c := count(db, &model.BOMGuardSandboxSession{})
	if c >= 5 { log.Printf("bom_guard_sandbox_sessions: %d 条，跳过", c); return }

	var boms []model.BOM
	db.Limit(10).Find(&boms)
	need := int(5 - c)
	inserted := 0
	for i := 0; inserted < need && i < len(boms); i++ {
		it := model.BOMGuardSandboxSession{
			ID: string(idgen.GenerateByModule("bom")),
			UserID: string(adminID), BOMID: string(boms[i].ID),
			BOMScope: boms[i].BomScope, Status: "editing",
			EditsJSON: `[{"op":"add","path":"/items/-","value":{"material_id":"test","qty":1}}]`,
			CreatedAt: now, UpdatedAt: now, ExpireAt: now.Add(24*time.Hour),
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("bom_guard_sandbox_sessions: %d 条 (新增 %d)", count(db, &model.BOMGuardSandboxSession{}), inserted)
}

// ============================================================
// bom_sync_rules (1条→5条)
// ============================================================
func seedBOMSyncRulesMore(db *gorm.DB, now time.Time) {
	c := count(db, &model.BOMSyncRule{})
	if c >= 5 { log.Printf("bom_sync_rules: %d 条，跳过", c); return }

	var projectBoms []model.BOM
	db.Where("bom_scope = ?", "project").Limit(5).Find(&projectBoms)
	var batchBoms []model.BOM
	db.Where("bom_scope = ?", "batch").Limit(5).Find(&batchBoms)
	var productBoms []model.BOM
	db.Where("bom_scope = ?", "product").Limit(5).Find(&productBoms)

	need := int(5 - c)
	inserted := 0
	// project → batch sync rules
	for i := 0; inserted < need && i < len(projectBoms) && i < len(batchBoms); i++ {
		it := model.BOMSyncRule{
			ID: model.NewID(fmt.Sprintf("SYNC-M%03d", i+1)),
			SourceBOMID: projectBoms[i].ID, SourceScope: "project",
			TargetBOMID: batchBoms[i].ID, TargetScope: "batch",
			SyncDirection: "downward", SyncStrategy: "incremental",
			ConflictRule: "source_wins", AutoNotify: true, IsActive: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	// batch → product sync rules
	for i := 0; inserted < need && i < len(batchBoms) && i < len(productBoms); i++ {
		it := model.BOMSyncRule{
			ID: model.NewID(fmt.Sprintf("SYNC-M%03d", i+1+len(projectBoms))),
			SourceBOMID: batchBoms[i].ID, SourceScope: "batch",
			TargetBOMID: productBoms[i].ID, TargetScope: "product",
			SyncDirection: "downward", SyncStrategy: "full",
			ConflictRule: "target_wins", AutoNotify: false, IsActive: true,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("bom_sync_rules: %d 条 (新增 %d)", count(db, &model.BOMSyncRule{}), inserted)
}

// ============================================================
// cash_receipt_summaries (2条→5条)
// ============================================================
func seedCashReceiptSummariesMore(db *gorm.DB, now time.Time) {
	c := count(db, &model.CashReceiptSummary{})
	if c >= 5 { log.Printf("cash_receipt_summaries: %d 条，跳过", c); return }

	entries := []struct {
		period, direction, fundType string
		totalCount int
		totalAmount, reconciled, pending float64
	}{
		{"2026-05", "receivable", "goods", 8, 400000, 250000, 150000},
		{"2026-05", "payable", "goods", 6, 300000, 200000, 100000},
		{"2026-06", "payable", "service", 5, 250000, 150000, 100000},
		{"2026-07", "receivable", "service", 12, 600000, 400000, 200000},
		{"2026-07", "payable", "goods", 7, 350000, 200000, 150000},
	}

	need := int(5 - c)
	inserted := 0
	for _, e := range entries {
		if inserted >= need {
			break
		}
		it := model.CashReceiptSummary{
			ID: fmt.Sprintf("CRS-M%03d", inserted+1),
			Period: e.period, Direction: model.CashReceiptDirection(e.direction),
			FundType: model.CashReceiptFundType(e.fundType),
			TotalCount: e.totalCount, TotalAmount: e.totalAmount,
			ReconciledAmount: e.reconciled, PendingAmount: e.pending,
			CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("cash_receipt_summaries: %d 条 (新增 %d)", count(db, &model.CashReceiptSummary{}), inserted)
}

// ============================================================
// invoice_red_letters (2条→5条)
// ============================================================
func seedInvoiceRedLettersMore(db *gorm.DB, now time.Time) {
	c := count(db, &model.InvoiceRedLetter{})
	if c >= 5 { log.Printf("invoice_red_letters: %d 条，跳过", c); return }

	var invoices []model.Invoice
	db.Limit(10).Find(&invoices)
	need := int(5 - c)
	inserted := 0
	reasons := []string{"退货", "折让", "开票错误", "发票作废", "退货"}
	for i := 0; inserted < need && i < len(invoices); i++ {
		it := model.InvoiceRedLetter{
			ID: model.NewID(fmt.Sprintf("IRL-M%03d", i+1)),
			InfoNo: fmt.Sprintf("RL-M%04d", i+1),
			OriginalInvoiceID: invoices[i].ID,
			Reason: reasons[i%len(reasons)],
			ApplyType: "buyer", TotalAmount: 1000, TaxAmount: 130,
			Status: "draft", CreatedAt: now, UpdatedAt: now,
		}
		db.Create(&it)
		inserted++
	}
	log.Printf("invoice_red_letters: %d 条 (新增 %d)", count(db, &model.InvoiceRedLetter{}), inserted)
}

// ============================================================
// permission_audit_logs (1条→5条, 无Go模型, 用Raw SQL)
// ============================================================
func seedPermissionAuditLogs(db *gorm.DB, adminID model.ID, now time.Time) {
	var c int64
	db.Raw("SELECT count(*) FROM permission_audit_logs").Scan(&c)
	if c >= 5 { log.Printf("permission_audit_logs: %d 条，跳过", c); return }

	// 获取用户ID
	var users []struct{ ID string }
	db.Raw("SELECT id FROM users LIMIT 3").Scan(&users)
	var roles []struct{ ID string }
	db.Raw("SELECT id FROM roles LIMIT 3").Scan(&roles)

	actions := []string{"grant_role", "revoke_role", "grant_permission", "revoke_permission", "update_role"}
	targetTypes := []string{"role", "permission", "role", "permission", "role"}
	details := []string{
		`{"role":"admin","granted_by":"system"}`,
		`{"role":"viewer","reason":"expired"}`,
		`{"permission":"bom:write","target":"project-001"}`,
		`{"permission":"contract:read","reason":"role_change"}`,
		`{"role":"operator","fields":["can_edit","can_view"]}`,
	}

	need := int(5 - c)
	inserted := 0
	for i := 0; inserted < need; i++ {
		actorID := string(adminID)
		if len(users) > 0 {
			actorID = users[i%len(users)].ID
		}
		targetID := "TARGET-001"
		if targetTypes[i] == "role" && len(roles) > 0 {
			targetID = roles[i%len(roles)].ID
		}

		db.Exec(`INSERT IGNORE INTO permission_audit_logs 
			(id, actor_id, action, target_type, target_id, target_label, detail, created_at) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("PAL-%03d", i+1), actorID, actions[i],
			targetTypes[i], targetID,
			fmt.Sprintf("权限审计日志-%d", i+1),
			details[i], now.Add(-time.Duration(5-i)*time.Hour))
		inserted++
	}
	log.Printf("permission_audit_logs: %d 条 (新增 %d)", int64(inserted)+c, inserted)
}