// Quick migration: add project_id / request_id / method / path / http_status / result columns to audit_logs table
// 用于在已有表结构上追加通用审计日志模型的新增字段
// 幂等设计: 已存在的列/索引自动跳过
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// checkColumnExists 检查列是否存在
func checkColumnExists(gdb *gorm.DB, table, column string) bool {
	type ColInfo struct {
		Field string
	}
	var cols []ColInfo
	gdb.Raw(
		"SELECT COLUMN_NAME AS field FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?",
		table, column,
	).Scan(&cols)
	return len(cols) > 0
}

// checkIndexExists 检查索引是否存在
func checkIndexExists(gdb *gorm.DB, table, indexName string) bool {
	type IdxInfo struct {
		KeyName string
	}
	var idx []IdxInfo
	gdb.Raw(
		"SELECT INDEX_NAME AS key_name FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?",
		table, indexName,
	).Scan(&idx)
	return len(idx) > 0
}

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	type colDef struct {
		name string
		def  string
	}
	cols := []colDef{
		{"project_id", "varchar(36) DEFAULT NULL"},
		{"request_id", "varchar(64) DEFAULT NULL"},
		{"method", "varchar(10) DEFAULT NULL"},
		{"path", "varchar(500) DEFAULT NULL"},
		{"http_status", "int DEFAULT NULL"},
		{"result", "varchar(20) DEFAULT NULL"},
	}
	for _, c := range cols {
		if checkColumnExists(gdb, "audit_logs", c.name) {
			fmt.Printf("  [skip] 列 %s 已存在\n", c.name)
			continue
		}
		sql := fmt.Sprintf("ALTER TABLE audit_logs ADD COLUMN %s %s", c.name, c.def)
		if err := gdb.Exec(sql).Error; err != nil {
			fmt.Printf("  [fail] %s: %v\n", c.name, err)
		} else {
			fmt.Printf("  [ok]   添加列 %s\n", c.name)
		}
	}

	type idxDef struct {
		column string
		name   string
	}
	idxs := []idxDef{
		{"project_id", "idx_audit_logs_project_id"},
		{"request_id", "idx_audit_logs_request_id"},
		{"created_at", "idx_audit_logs_created_at"},
	}
	for _, i := range idxs {
		if checkIndexExists(gdb, "audit_logs", i.name) {
			fmt.Printf("  [skip] 索引 %s 已存在\n", i.name)
			continue
		}
		sql := fmt.Sprintf("CREATE INDEX %s ON audit_logs (%s)", i.name, i.column)
		if err := gdb.Exec(sql).Error; err != nil {
			fmt.Printf("  [fail] %s: %v\n", i.name, err)
		} else {
			fmt.Printf("  [ok]   创建索引 %s\n", i.name)
		}
	}

	fmt.Println("\n=== 迁移后 audit_logs 表结构 ===")
	type Col struct{ Field, Type, Null, Key, Default string }
	var schemaCols []Col
	gdb.Raw("DESCRIBE audit_logs").Scan(&schemaCols)
	for _, c := range schemaCols {
		fmt.Printf("  %-30s %-25s %-6s %-6s def=%s\n", c.Field, c.Type, c.Null, c.Key, c.Default)
	}

	// 索引列表
	fmt.Println("\n=== 索引列表 ===")
	type Idx struct {
		Name    string
		Column  string
		NonUniq int
	}
	var idxList []Idx
	gdb.Raw("SHOW INDEX FROM audit_logs").Scan(&idxList)
	idxNames := map[string]bool{}
	for _, i := range idxList {
		disp := i.Name
		if strings.HasPrefix(disp, "idx_") {
			disp = i.Column
		}
		if !idxNames[i.Name] {
			fmt.Printf("  %-40s 列=%s\n", i.Name, disp)
			idxNames[i.Name] = true
		}
	}

	os.Exit(0)
}
