package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Printf("Ping失败: %v\n", err)
		return
	}

	rows, err := db.Query("SELECT id FROM projects")
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}
	defer func() { _ = rows.Close() }()

	fixed := 0
	for rows.Next() {
		var id string
		err := rows.Scan(&id)
		if err != nil {
			fmt.Printf("扫描失败: %v\n", err)
			continue
		}
		
		if strings.HasPrefix(id, "a0000001-") || strings.HasPrefix(id, "a1000001-") {
			newID := fmt.Sprintf("PRJ%s%03d", time.Now().Format("060102"), fixed+500)
			fmt.Printf("更新: %s -> %s\n", id, newID)
			
			result, err := db.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, id)
			if err != nil {
				fmt.Printf("更新失败: %v\n", err)
				continue
			}
			
			rowsAffected, _ := result.RowsAffected()
			fmt.Printf("  影响行数: %d\n", rowsAffected)
			
			db.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, id)
			db.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, id)
			
			fixed++
		}
	}

	fmt.Printf("\n修复了 %d 个项目ID\n", fixed)
}