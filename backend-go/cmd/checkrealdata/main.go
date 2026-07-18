package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== 现有项目 ===")
	rows, err := db.Query("SELECT id, name FROM projects")
	if err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}
	for rows.Next() {
		var id, name string
		rows.Scan(&id, &name)
		fmt.Printf("%s | %s\n", id, name)
	}
	rows.Close()

	fmt.Println("\n=== 现有批次 ===")
	rows, err = db.Query("SELECT id, batch_no, project_id FROM goods_batches")
	if err != nil {
		fmt.Printf("查询批次失败: %v\n", err)
		return
	}
	for rows.Next() {
		var id, batchNo string
		var projectID sql.NullString
		rows.Scan(&id, &batchNo, &projectID)
		fmt.Printf("%s | %s | 项目: %s\n", id, batchNo, projectID.String)
	}
	rows.Close()

	fmt.Println("\n=== field_documents 统计 ===")
	types := []string{"delivery_receipt", "installation", "acceptance", "asset"}
	for _, t := range types {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = ?", t).Scan(&count)
		fmt.Printf("%s: %d 条\n", t, count)
	}
}