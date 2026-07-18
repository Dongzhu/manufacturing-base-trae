package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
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

	// 扩宽 varchar(20) -> varchar(36)
	alters := []struct {
		table   string
		column  string
		newType string
	}{
		// 合同相关
		{"contract_versions", "id", "varchar(36)"},
		{"contract_versions", "contract_id", "varchar(36)"},
		{"contract_versions", "changed_by", "varchar(36)"},
		{"contract_change_tracks", "id", "varchar(36)"},
		{"contract_change_tracks", "contract_id", "varchar(36)"},
		{"contract_change_tracks", "changed_by", "varchar(36)"},
		{"contract_originals", "id", "varchar(36)"},
		{"contract_originals", "contract_id", "varchar(36)"},
		{"contract_approval_flows", "id", "varchar(36)"},
		{"contract_approval_flows", "contract_id", "varchar(36)"},
		{"contract_approval_steps", "id", "varchar(36)"},
		{"contract_approval_steps", "flow_id", "varchar(36)"},
		{"contract_related_documents", "id", "varchar(36)"},
		{"contract_related_documents", "contract_id", "varchar(36)"},
		{"contract_parties", "id", "varchar(36)"},
		{"contract_parties", "contract_id", "varchar(36)"},
		{"contract_items", "id", "varchar(36)"},
		{"contract_items", "contract_id", "varchar(36)"},
		{"contract_signatures", "id", "varchar(36)"},
		{"contract_signatures", "contract_id", "varchar(36)"},
		{"contract_archives", "id", "varchar(36)"},
		{"contract_archives", "contract_id", "varchar(36)"},
		{"contract_archive_files", "id", "varchar(36)"},
		{"contract_archive_files", "archive_id", "varchar(36)"},
		// 发票相关
		{"invoice_verifications", "id", "varchar(36)"},
		{"invoice_verifications", "invoice_id", "varchar(36)"},
		{"invoice_certifications", "id", "varchar(36)"},
		{"invoice_certifications", "invoice_id", "varchar(36)"},
		{"invoice_print_history", "id", "varchar(36)"},
		{"invoice_print_history", "invoice_id", "varchar(36)"},
		{"invoice_compliance_checks", "id", "varchar(36)"},
		{"invoice_compliance_checks", "invoice_id", "varchar(36)"},
		{"invoice_ocr_results", "id", "varchar(36)"},
		{"invoice_ocr_results", "invoice_id", "varchar(36)"},
		// 其他
		{"batch_lineage_events", "id", "varchar(36)"},
		{"batch_lineage_events", "batch_id", "varchar(36)"},
		{"batch_lineage_events", "parent_batch_id", "varchar(36)"},
		{"batch_lineage_events", "target_batch_id", "varchar(36)"},
		{"batch_lineage_events", "operator_id", "varchar(36)"},
		{"field_modules", "id", "varchar(36)"},
		{"import_export_templates", "id", "varchar(36)"},
		{"entity_capabilities", "id", "varchar(36)"},
		{"entity_links", "id", "varchar(36)"},
		{"transfer_orders", "id", "varchar(36)"},
		{"transfer_orders", "from_project_id", "varchar(36)"},
		{"transfer_orders", "to_project_id", "varchar(36)"},
		{"transfer_orders", "material_id", "varchar(36)"},
		{"transfer_orders", "warehouse_id", "varchar(36)"},
	}

	for _, a := range alters {
		sql := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s NOT NULL", a.table, a.column, a.newType)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			// Try without NOT NULL
			sql2 := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s", a.table, a.column, a.newType)
			log.Printf("  Retry: %s", sql2)
			if err2 := database.Exec(sql2).Error; err2 != nil {
				log.Printf("  WARN: %v", err2)
			} else {
				fmt.Printf("  OK (nullable)\n")
			}
		} else {
			fmt.Printf("  OK\n")
		}
	}

	// 添加缺失列
	addColumns := []struct {
		table   string
		column  string
		colType string
		after   string
	}{
		{"batch_lineage_events", "source_ids", "json", "target_batch_id"},
	}

	for _, a := range addColumns {
		sql := fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s AFTER `%s`", a.table, a.column, a.colType, a.after)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			log.Printf("  WARN (may already exist): %v", err)
		} else {
			fmt.Printf("  OK\n")
		}
	}

	fmt.Println("\n=== Column fixes v2 complete ===")
}