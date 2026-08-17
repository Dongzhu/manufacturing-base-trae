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

	rows, _ := db.Query("SELECT id FROM projects")
	defer func() { _ = rows.Close() }()

	fixed := 0
	for rows.Next() {
		var id string
		rows.Scan(&id)
		if strings.HasPrefix(id, "a0000001-") || strings.HasPrefix(id, "a1000001-") {
			newID := fmt.Sprintf("PRJ%s%03d", time.Now().Format("060102"), fixed+300)
			fmt.Printf("%s -> %s\n", id, newID)
			
			tx, _ := db.Begin()
			tx.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, id)
			tx.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, id)
			tx.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, id)
			tx.Commit()
			
			fixed++
		}
	}

	fmt.Printf("\n修复了 %d 个项目ID\n", fixed)
}