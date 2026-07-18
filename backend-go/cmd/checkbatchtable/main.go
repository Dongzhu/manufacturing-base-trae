package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== goods_batches 表结构 ===")
	rows, _ := db.Query("SHOW COLUMNS FROM goods_batches")
	for rows.Next() {
		var field, ftype, null, key, def, extra string
		rows.Scan(&field, &ftype, &null, &key, &def, &extra)
		fmt.Printf("%-20s %s\n", field, ftype)
	}
	rows.Close()

	fmt.Println("\n=== goods_batches 数据 ===")
	rows, _ = db.Query("SELECT id, name, project_id FROM goods_batches LIMIT 10")
	for rows.Next() {
		var id, name string
		var projectID sql.NullString
		rows.Scan(&id, &name, &projectID)
		fmt.Printf("%s | %s | 项目: %s\n", id, name, projectID.String)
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