package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer db.Close()

	fmt.Println("=== field_documents 表结构 ===")
	rows, err := db.Query("DESCRIBE field_documents")
	if err != nil {
		fmt.Printf("查询表结构失败: %v\n", err)
		return
	}
	for rows.Next() {
		var field, ftype, null, key, defaultVal, extra string
		rows.Scan(&field, &ftype, &null, &key, &defaultVal, &extra)
		fmt.Printf("%-20s | %-20s | %s\n", field, ftype, null)
	}
	rows.Close()

	fmt.Println("\n=== field_documents 数据统计 ===")
	var count int
	db.QueryRow("SELECT COUNT(*) FROM field_documents").Scan(&count)
	fmt.Printf("总记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'asset'").Scan(&count)
	fmt.Printf("asset类型记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'installation'").Scan(&count)
	fmt.Printf("installation类型记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'acceptance'").Scan(&count)
	fmt.Printf("acceptance类型记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'delivery_receipt'").Scan(&count)
	fmt.Printf("delivery_receipt类型记录数: %d\n", count)
}