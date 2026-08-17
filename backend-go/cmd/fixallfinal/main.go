package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	rows, _ := db.Query("SELECT id FROM projects")
	defer func() { _ = rows.Close() }()

	badIDs := []string{}
	for rows.Next() {
		var id string
		rows.Scan(&id)
		if strings.HasPrefix(id, "a0000001-") || strings.HasPrefix(id, "a1000001-") {
			badIDs = append(badIDs, id)
		}
	}

	fmt.Printf("找到 %d 个坏ID\n", len(badIDs))

	for i, id := range badIDs {
		tx, _ := db.Begin()
		tx.Exec("SET FOREIGN_KEY_CHECKS = 0")
		
		newID := fmt.Sprintf("PRJ%s%03d", time.Now().Format("060102"), i+800)
		fmt.Printf("%s -> %s\n", id, newID)
		
		tx.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, id)
		tx.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, id)
		tx.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, id)
		
		tx.Exec("SET FOREIGN_KEY_CHECKS = 1")
		tx.Commit()
	}

	fmt.Printf("\n修复完成\n")
}