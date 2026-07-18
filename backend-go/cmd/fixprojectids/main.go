package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	fmt.Println("=== 修复发货单的project_id关联 ===")

	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接数据库失败: %v\n", err)
		return
	}
	defer db.Close()

	// 查询所有项目
	fmt.Println("\n=== 项目信息 ===")
	rows, err := db.Query("SELECT id, code, root_correlation_id FROM projects")
	if err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}

	projects := make(map[string]string)
	for rows.Next() {
		var id, code, rootCorrelationID string
		if err := rows.Scan(&id, &code, &rootCorrelationID); err != nil {
			fmt.Printf("读取项目失败: %v\n", err)
			continue
		}
		if len(rootCorrelationID) >= 12 {
			suffix := rootCorrelationID[len(rootCorrelationID)-12:]
			projects[suffix] = id
			fmt.Printf("项目 %s: suffix='%s' → project_id='%s'\n", code, suffix, id)
		}
	}
	rows.Close()

	// 查询所有发货单及其project_id
	fmt.Println("\n=== 当前发货单project_id ===")
	rows, err = db.Query("SELECT id, project_id FROM shipments")
	if err != nil {
		fmt.Printf("查询发货单失败: %v\n", err)
		return
	}

	updatedCount := 0
	for rows.Next() {
		var id string
		var projectID sql.NullString
		if err := rows.Scan(&id, &projectID); err != nil {
			fmt.Printf("读取发货单失败: %v\n", err)
			continue
		}
		if !projectID.Valid {
			fmt.Printf("发货单 %s: project_id=NULL\n", id)
			continue
		}
		fmt.Printf("发货单 %s: project_id='%s'\n", id, projectID.String)

		// 尝试更新
		suffix := ""
		if len(projectID.String) >= 12 {
			suffix = projectID.String[len(projectID.String)-12:]
		}
		if newProjectID, ok := projects[suffix]; ok {
			fmt.Printf("  → 更新为 '%s'\n", newProjectID)
			_, err := db.Exec("UPDATE shipments SET project_id = ? WHERE id = ?", newProjectID, id)
			if err != nil {
				fmt.Printf("  更新失败: %v\n", err)
			} else {
				updatedCount++
			}
		}
	}
	rows.Close()

	fmt.Printf("\n=== 修复完成，共更新 %d 个发货单 ===\n", updatedCount)
}
