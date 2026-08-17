package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4")
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer db.Close()

	// 将合同b2010103关联到PRJ-2026-BJ03
	_, err = db.Exec("UPDATE contracts SET project_id = 'PRJ260619801' WHERE id = 'b2010103-0000-4000-8000-000000000103'")
	if err != nil {
		fmt.Printf("更新失败: %v\n", err)
		return
	}
	fmt.Println("成功将合同b2010103关联到PRJ-2026-BJ03项目")

	// 验证
	rows, err := db.Query("SELECT COUNT(*) FROM contracts WHERE project_id = 'PRJ260619801'")
	if err != nil {
		fmt.Printf("验证失败: %v\n", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var count int
		rows.Scan(&count)
		fmt.Printf("PRJ-2026-BJ03 的合同数: %d\n", count)
	}
}