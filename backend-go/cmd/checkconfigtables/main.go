package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	tables := []string{
		"navigation_menus",
		"field_modules",
		"process_flows",
		"state_machine_configs",
		"entity_capabilities",
		"entity_links",
		"dashboard_widgets",
	}

	fmt.Println("配置表数据统计:")
	for _, table := range tables {
		var count int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		fmt.Printf("%-25s: %d 条记录\n", table, count)
	}

	fmt.Println("\nnavigation_menus 内容预览:")
	rows, _ := db.Query("SELECT code, name, path FROM navigation_menus LIMIT 10")
	for rows.Next() {
		var code, name, path string
		rows.Scan(&code, &name, &path)
		fmt.Printf("  %-20s %s (%s)\n", code, name, path)
	}
}