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

	fmt.Println("=== goods_batches 数据 ===")
	rows, err := db.Query("SELECT id, lot_no, material_name, project_id FROM goods_batches LIMIT 10")
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	for rows.Next() {
		var id, lotNo, matName string
		var projectID sql.NullString
		rows.Scan(&id, &lotNo, &matName, &projectID)
		fmt.Printf("%s | %s | %s | 项目: %s\n", id, lotNo, matName, projectID.String)
	}
	rows.Close()

	fmt.Println("\n=== field_documents 统计 ===")
	types := []string{"delivery_receipt", "installation", "acceptance", "asset"}
	for _, t := range types {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = ?", t).Scan(&count)
		fmt.Printf("%s: %d 条\n", t, count)
	}

	fmt.Println("\n=== field_documents 按项目统计 ===")
	rows, err = db.Query(`
		SELECT p.name, fd.module_type, COUNT(*) as cnt 
		FROM field_documents fd 
		LEFT JOIN projects p ON fd.project_id = p.id 
		GROUP BY p.name, fd.module_type
	`)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	for rows.Next() {
		var name, mt string
		var cnt int
		rows.Scan(&name, &mt, &cnt)
		fmt.Printf("%-30s | %-20s | %d\n", name, mt, cnt)
	}
	rows.Close()
}