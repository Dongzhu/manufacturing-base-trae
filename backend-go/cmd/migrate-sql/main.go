package main

import (
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	fmt.Printf("目标数据库: %s\n\n", dsn.MustDBName(dsnStr))
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	fmt.Println("=== 执行数据库字段重命名迁移 ===")

	migrations := []struct {
		table    string
		oldField string
		newField string
		isUnique bool
	}{
		{"purchase_orders", "order_no", "purchase_order_no", true},
		{"production_orders", "order_no", "production_order_no", true},
		{"sales_orders", "order_no", "sales_order_no", true},
		{"field_documents", "doc_no", "field_doc_no", true},
		{"outbound_orders", "doc_no", "outbound_order_no", true},
		{"document_files", "file_no", "document_file_no", true},
	}

	for _, m := range migrations {
		fmt.Printf("处理表 %s: %s -> %s\n", m.table, m.oldField, m.newField)
		var exists int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?", m.table, m.newField).Scan(&exists)
		if exists > 0 {
			fmt.Printf("  字段 %s 已存在，跳过\n", m.newField)
			continue
		}
		var oldExists int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?", m.table, m.oldField).Scan(&oldExists)
		if oldExists == 0 {
			fmt.Printf("  旧字段 %s 不存在，跳过\n", m.oldField)
			continue
		}
		if err := db.Exec("ALTER TABLE " + m.table + " ADD COLUMN " + m.newField + " VARCHAR(50)").Error; err != nil {
			fmt.Printf("  ✗ 添加字段失败: %v\n", err)
			continue
		}
		if err := db.Exec("UPDATE " + m.table + " SET " + m.newField + " = " + m.oldField).Error; err != nil {
			fmt.Printf("  ✗ 更新数据失败: %v\n", err)
			continue
		}
		if err := db.Exec("ALTER TABLE " + m.table + " DROP COLUMN " + m.oldField).Error; err != nil {
			fmt.Printf("  ✗ 删除旧字段失败: %v\n", err)
			continue
		}
		constraint := "NOT NULL"
		if m.isUnique {
			constraint += " UNIQUE"
		}
		if err := db.Exec("ALTER TABLE " + m.table + " MODIFY COLUMN " + m.newField + " VARCHAR(50) " + constraint).Error; err != nil {
			fmt.Printf("  ✗ 设置约束失败: %v\n", err)
			continue
		}
		fmt.Printf("  ✓ %s -> %s\n", m.oldField, m.newField)
	}

	fmt.Println("\n=== 重命名布尔字段 ===")
	var hasReportGen int64
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quality_inspections' AND column_name = 'report_generated'").Scan(&hasReportGen)
	if hasReportGen > 0 {
		if err := db.Exec("ALTER TABLE quality_inspections CHANGE report_generated is_report_generated TINYINT(1) DEFAULT 0").Error; err != nil {
			fmt.Printf("✗ 重命名 report_generated 失败: %v\n", err)
		} else {
			fmt.Println("✓ quality_inspections.report_generated -> is_report_generated")
		}
	} else {
		fmt.Println("  report_generated 已迁移，跳过")
	}

	fmt.Println("\n=== 重命名 system_settings 列 (000020) ===")
	var hasSettingKey int64
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_settings' AND column_name = 'setting_key'").Scan(&hasSettingKey)
	if hasSettingKey == 0 {
		var tableExists int64
		db.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'system_settings'").Scan(&tableExists)
		if tableExists > 0 {
			var hasKey int64
			db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_settings' AND column_name = 'key'").Scan(&hasKey)
			if hasKey > 0 {
				if err := db.Exec("ALTER TABLE system_settings CHANGE COLUMN `key` setting_key VARCHAR(100) NOT NULL, CHANGE COLUMN `value` setting_value TEXT NOT NULL").Error; err != nil {
					fmt.Printf("✗ 重命名 system_settings 列失败: %v\n", err)
				} else {
					fmt.Println("✓ system_settings.key/value -> setting_key/setting_value")
				}
			}
		}
	} else {
		fmt.Println("  setting_key 列已存在，跳过")
	}

	fmt.Println("\n=== 升级 batch_lineage_events 表结构 (000023) ===")
	lineageCols := []struct {
		name string
		def  string
	}{
		{"batch_id", "VARCHAR(20) NULL"},
		{"parent_batch_id", "VARCHAR(20) NULL"},
		{"source_ids", "JSON NULL"},
		{"stage", "VARCHAR(30) NOT NULL DEFAULT ''"},
		{"operator_id", "VARCHAR(36) NULL"},
		{"operator_name", "VARCHAR(100) NULL"},
		{"extra", "JSON NULL"},
	}
	for _, col := range lineageCols {
		var cnt int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'batch_lineage_events' AND column_name = ?", col.name).Scan(&cnt)
		if cnt > 0 {
			continue
		}
		if err := db.Exec("ALTER TABLE batch_lineage_events ADD COLUMN " + col.name + " " + col.def).Error; err != nil {
			fmt.Printf("  ✗ 添加 %s 失败: %v\n", col.name, err)
		} else {
			fmt.Printf("  ✓ 添加 %s\n", col.name)
		}
	}
	db.Exec("UPDATE batch_lineage_events SET batch_id = target_batch_id WHERE batch_id IS NULL AND target_batch_id IS NOT NULL")
	var hasSourceBatchIDs int64
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'batch_lineage_events' AND column_name = 'source_batch_ids'").Scan(&hasSourceBatchIDs)
	if hasSourceBatchIDs > 0 {
		db.Exec("UPDATE batch_lineage_events SET source_ids = source_batch_ids WHERE source_ids IS NULL AND source_batch_ids IS NOT NULL")
	}
	for _, legacy := range []string{"project_id", "quantity", "created_by", "source_batch_ids"} {
		var cnt int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'batch_lineage_events' AND column_name = ?", legacy).Scan(&cnt)
		if cnt == 0 {
			continue
		}
		_ = db.Exec("ALTER TABLE batch_lineage_events DROP FOREIGN KEY fk_lineage_project").Error
		if err := db.Exec("ALTER TABLE batch_lineage_events DROP COLUMN `" + legacy + "`").Error; err != nil {
			fmt.Printf("  ⚠ 删除遗留列 %s 失败: %v\n", legacy, err)
		} else {
			fmt.Printf("  ✓ 删除遗留列 %s\n", legacy)
		}
	}

	fmt.Println("\n=== 补全 scope 与 PWR 所需列 ===")
	scopeMigrations := []struct{ table, col, def string }{
		{"sales_orders", "project_id", "CHAR(36) NULL"},
		{"sales_orders", "batch_id", "CHAR(36) NULL"},
		{"quality_inspections", "pdf_report_url", "TEXT NULL"},
	}
	for _, m := range scopeMigrations {
		var cnt int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?", m.table, m.col).Scan(&cnt)
		if cnt > 0 {
			fmt.Printf("  %s.%s 已存在，跳过\n", m.table, m.col)
			continue
		}
		if err := db.Exec("ALTER TABLE " + m.table + " ADD COLUMN " + m.col + " " + m.def).Error; err != nil {
			fmt.Printf("  ✗ 添加 %s.%s 失败: %v\n", m.table, m.col, err)
		} else {
			fmt.Printf("  ✓ 添加 %s.%s\n", m.table, m.col)
		}
	}

	fmt.Println("\n=== 数据库迁移完成 ===")
}
