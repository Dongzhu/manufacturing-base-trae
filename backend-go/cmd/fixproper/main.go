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

	fixed := 0
	for rows.Next() {
		var id string
		rows.Scan(&id)
		
		if strings.HasPrefix(id, "a0000001-") || strings.HasPrefix(id, "a1000001-") {
			newID := fmt.Sprintf("PRJ%s%03d", time.Now().Format("060102"), fixed+600)
			fmt.Printf("%s -> %s\n", id, newID)
			
			db.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, id)
			db.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, id)
			db.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, id)
			
			fixed++
		}
	}

	fmt.Printf("\n修复了 %d 个项目ID\n", fixed)
}