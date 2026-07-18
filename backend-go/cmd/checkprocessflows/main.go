package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("流程配置:")
	rows, _ := db.Query("SELECT flow_key, flow_name, flow_type, stages FROM process_flows")
	for rows.Next() {
		var key, name, ftype, stages string
		rows.Scan(&key, &name, &ftype, &stages)
		fmt.Printf("%s - %s (%s)\n  环节: %s\n", key, name, ftype, stages)
	}

	fmt.Println("\n缺失的数据表:")
	tables := []string{"entity_capabilities", "entity_links"}
	for _, table := range tables {
		var count int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		if count == 0 {
			fmt.Printf("  %s: 空表\n", table)
		}
	}
}