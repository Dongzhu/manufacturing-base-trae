package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("=== 数据总览 ===")
	fmt.Println("\n项目列表（PRJ开头的真实项目）：")
	rows, _ := db.Query("SELECT id, name FROM projects WHERE id LIKE 'PRJ%'")
	for rows.Next() {
		var id, name string
		rows.Scan(&id, &name)
		fmt.Printf("  %s | %s\n", id, name)
	}
	rows.Close()

	fmt.Println("\n各项目的 field_documents 数据分布：")
	rows, _ = db.Query(`
		SELECT p.id, p.name, fd.module_type, COUNT(*) as cnt 
		FROM field_documents fd 
		JOIN projects p ON fd.project_id = p.id 
		WHERE p.id LIKE 'PRJ%'
		GROUP BY p.id, p.name, fd.module_type
		ORDER BY p.name, fd.module_type
	`)
	for rows.Next() {
		var pid, pname, mt string
		var cnt int
		rows.Scan(&pid, &pname, &mt, &cnt)
		fmt.Printf("  %-30s | %-20s | %d 条\n", pname, mt, cnt)
	}
	rows.Close()

	fmt.Println("\n=== 验证数据完整性 ===")
	var total int
	db.QueryRow("SELECT COUNT(*) FROM field_documents").Scan(&total)
	fmt.Printf("field_documents 总记录数: %d\n", total)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE project_id LIKE 'PRJ%'").Scan(&total)
	fmt.Printf("关联到真实项目的记录数: %d\n", total)
}