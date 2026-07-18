package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== field_documents 中的 asset 类型数据 ===")
	rows, _ := db.Query("SELECT id, module_type, field_doc_no, project_id, status FROM field_documents WHERE module_type = 'asset'")
	count := 0
	for rows.Next() {
		var id, moduleType, docNo, projectID, status string
		rows.Scan(&id, &moduleType, &docNo, &projectID, &status)
		fmt.Printf("%s | %s | %s | %s | %s\n", id, moduleType, docNo, projectID, status)
		count++
	}
	fmt.Printf("\n共 %d 条资产记录\n", count)

	fmt.Println("\n=== field_modules 配置 ===")
	rows, _ = db.Query("SELECT module_key, module_name, module_type, is_active FROM field_modules")
	for rows.Next() {
		var key, name, mtype string
		var active int
		rows.Scan(&key, &name, &mtype, &active)
		fmt.Printf("%-20s | %s | %s | %d\n", key, name, mtype, active)
	}
}