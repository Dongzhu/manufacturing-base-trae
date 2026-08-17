package main

import (
	"database/sql"
	"fmt"
	"regexp"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var badPattern = regexp.MustCompile(`^a[01]00000[01]-0000-0000-0000-0{12}[0-9]*$`)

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
		if badPattern.MatchString(id) {
			newID := fmt.Sprintf("PRJ%s%04d", time.Now().Format("060102"), fixed+1)
			fmt.Printf("%s -> %s\n", id, newID)
			db.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, id)
			db.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, id)
			db.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, id)
			fixed++
		}
	}

	fmt.Printf("\n修复了 %d 个项目ID\n", fixed)
}