package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== field_documents 所有数据 ===")
	rows, _ := db.Query("SELECT id, module_type, doc_no, project_id, status FROM field_documents")
	for rows.Next() {
		var id, moduleType, docNo, projectID, status string
		rows.Scan(&id, &moduleType, &docNo, &projectID, &status)
		fmt.Printf("%-15s | %-15s | %-25s | %-15s | %s\n", moduleType, status, docNo, projectID, id[:8]+"...")
	}

	fmt.Println("\n=== 按类型统计 ===")
	types := []string{"asset", "installation", "acceptance", "delivery_receipt", "delivery-receipts"}
	for _, t := range types {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = ?", t).Scan(&count)
		fmt.Printf("%-20s: %d 条\n", t, count)
	}
}