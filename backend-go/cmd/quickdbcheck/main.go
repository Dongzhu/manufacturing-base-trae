// Quick DB sanity check for the data integrity issue.
package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logfile := "d:/dev/manufacturing-base-trae/quickdbcheck.log"
	f, _ := os.Create(logfile)
	defer f.Close()
	out := func(format string, a ...interface{}) {
		s := fmt.Sprintf(format, a...)
		fmt.Print(s)
		fmt.Fprint(f, s)
	}

	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	tables := []string{
		"projects", "boms", "bom_items", "bom_inheritances", "bom_process_steps",
		"goods_batches", "products", "customers", "suppliers", "materials",
		"contracts", "sales_orders", "purchase_orders", "invoices",
		"production_orders", "inspections", "shipments", "inventory",
		"bom_guard_sandbox_sessions", "bom_guard_operation_logs",
		"bom_guard_risk_rules", "bom_guard_approval_requests",
		"industry_templates",
	}
	out("=== 表格记录数 ===\n")
	for _, t := range tables {
		var n int64
		if err := gdb.Table(t).Count(&n).Error; err != nil {
			out("  %-40s  ERR: %v\n", t, err)
		} else {
			out("  %-40s  %d\n", t, n)
		}
	}

	out("\n=== 当前数据库所有表 ===\n")
	var allTables []string
	if err := gdb.Raw("SHOW TABLES").Scan(&allTables).Error; err != nil {
		out("  列出表失败: %v\n", err)
	} else {
		out("  总表数: %d\n", len(allTables))
		for _, n := range allTables {
			out("    %s\n", n)
		}
	}

	out("\n=== 5个示例项目 ===\n")
	type Proj struct{ ID, Code, Name, Status string }
	var ps []Proj
	gdb.Table("projects").Select("id, code, name, status").Limit(5).Scan(&ps)
	for _, p := range ps {
		out("  [%s] %s | %s | %s\n", p.ID, p.Code, p.Name, p.Status)
	}

	out("\n=== BOM前5条 ===\n")
	type Bom struct{ ID, BomNo, Scope, Status string }
	var bs []Bom
	gdb.Table("boms").Select("id, bom_no, scope, status").Limit(5).Scan(&bs)
	for _, b := range bs {
		out("  %s | %s | %s | %s\n", b.ID, b.BomNo, b.Scope, b.Status)
	}

	os.Exit(0)
}
