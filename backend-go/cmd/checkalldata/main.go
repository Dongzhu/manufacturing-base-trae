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
		"projects",
		"goods_batches",
		"field_documents",
		"production_orders",
		"outbound_orders",
		"materials",
		"equipment",
		"users",
		"navigation",
		"processes",
		"workflows",
	}

	fmt.Println("数据库表数据统计:")
	for _, table := range tables {
		var count int
		db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		fmt.Printf("%-20s: %d 条记录\n", table, count)
	}
}