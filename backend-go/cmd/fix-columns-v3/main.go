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

	// 添加缺失列
	addColumns := []struct {
		table   string
		column  string
		colType string
		after   string
	}{
		// batch_lineage_events 缺少 stage 列
		{"batch_lineage_events", "stage", "varchar(30) NOT NULL DEFAULT 'processing'", "event_type"},
		// batch_lineage_events 缺少 operator_id 列
		{"batch_lineage_events", "operator_id", "varchar(36)", "stage"},
		// batch_lineage_events 缺少 operator_name 列
		{"batch_lineage_events", "operator_name", "varchar(100)", "operator_id"},
		// batch_lineage_events 缺少 remark 列
		{"batch_lineage_events", "remark", "text", "operator_name"},
		// batch_lineage_events 缺少 extra 列
		{"batch_lineage_events", "source_batch_ids", "json NULL", "source_ids"},
		// batch_lineage_events 缺少 extra 列
		{"batch_lineage_events", "extra", "json", "remark"},
		// bom_versions 缺少 changed_by_name 列
		{"bom_versions", "changed_by_name", "varchar(100)", "changed_by"},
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

	// 修改 output_item_id 为可空（如果不存在该列则添加）
	alterNullable := []struct {
		table   string
		column  string
		colType string
	}{
		{"bom_route_operations", "output_item_id", "varchar(36) NULL"},
		{"batch_lineage_events", "parent_batch_id", "varchar(36) NULL"},
		{"batch_lineage_events", "target_batch_id", "varchar(36) NULL"},
		{"batch_lineage_events", "source_ids", "json NULL"},
		{"batch_lineage_events", "source_batch_ids", "json NULL"},
		{"batch_lineage_events", "project_id", "varchar(36) NULL"},
	}

	for _, a := range alterNullable {
		sql := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` %s", a.table, a.column, a.colType)
		fmt.Printf("Executing: %s\n", sql)
		if err := database.Exec(sql).Error; err != nil {
			// 如果列不存在，尝试添加
			addSQL := fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s AFTER `inspection_criteria`", a.table, a.column, a.colType)
			log.Printf("  Retry ADD: %s", addSQL)
			if err2 := database.Exec(addSQL).Error; err2 != nil {
				log.Printf("  WARN: %v", err2)
			} else {
				fmt.Printf("  OK (added)\n")
			}
		} else {
			fmt.Printf("  OK\n")
		}
	}

	fmt.Println("\n=== Column fixes v3 complete ===")
}