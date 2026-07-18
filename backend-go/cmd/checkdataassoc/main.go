package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== field_documents 详细数据 ===")
	rows, _ := db.Query(`
		SELECT fd.id, fd.module_type, fd.doc_no, fd.project_id, p.name as project_name, fd.status 
		FROM field_documents fd 
		LEFT JOIN projects p ON fd.project_id = p.id
		ORDER BY fd.module_type, fd.project_id
	`)
	for rows.Next() {
		var id, mt, docNo, projectID, projectName, status string
		rows.Scan(&id, &mt, &docNo, &projectID, &projectName, &status)
		fmt.Printf("%-15s | %-20s | %-25s | %-15s | %-30s | %s\n", mt, docNo, id, projectID, projectName, status)
	}
	rows.Close()

	fmt.Println("\n=== 检查项目ID是否匹配 ===")
	rows, _ = db.Query(`
		SELECT fd.project_id, p.id, p.name 
		FROM field_documents fd 
		LEFT JOIN projects p ON fd.project_id = p.id
		WHERE p.id IS NULL
	`)
	count := 0
	for rows.Next() {
		var fdProjectID, pID, pName sql.NullString
		rows.Scan(&fdProjectID, &pID, &pName)
		fmt.Printf("field_documents.project_id: %s (无匹配项目)\n", fdProjectID.String)
		count++
	}
	rows.Close()
	if count == 0 {
		fmt.Println("所有 field_documents 的 project_id 都有匹配的项目")
	}
}