package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	fmt.Println("=== 验证合同项目关联修复 ===")

	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接数据库失败: %v\n", err)
		return
	}
	defer db.Close()

	// 检查修复后的合同关联
	fmt.Println("\n=== 修复后的合同项目关联 ===")
	rows, err := db.Query(`
		SELECT c.id as contract_id, c.project_id, p.code as project_code, p.name as project_name 
		FROM contracts c 
		LEFT JOIN projects p ON c.project_id = p.id
	`)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var contractID, projectID, projectCode, projectName sql.NullString
		if err := rows.Scan(&contractID, &projectID, &projectCode, &projectName); err != nil {
			fmt.Printf("读取失败: %v\n", err)
			continue
		}
		if projectCode.Valid {
			fmt.Printf("✓ 合同 %s: project_id='%s' → 项目 %s (%s)\n", contractID.String, projectID.String, projectCode.String, projectName.String)
		} else {
			fmt.Printf("✗ 合同 %s: project_id='%s' → 未找到对应项目！\n", contractID.String, projectID.String)
		}
	}

	// 测试PRJ-2026-BJ03项目的合同数
	fmt.Println("\n=== PRJ-2026-BJ03项目的合同数 ===")
	rows, err = db.Query(`
		SELECT COUNT(*) FROM contracts WHERE project_id = 'PRJ260619801'
	`)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var count int
		rows.Scan(&count)
		fmt.Printf("PRJ-2026-BJ03 (PRJ260619801) 的合同数: %d\n", count)
	}

	fmt.Println("\n=== 检查完成 ===")
}
