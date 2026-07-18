package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	tables := []string{"navigation", "processes", "workflows", "equipment"}

	for _, table := range tables {
		fmt.Printf("表 %s 的外键约束:\n", table)
		rows, _ := db.Query(`
			SELECT COLUMN_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME, ON_UPDATE, ON_DELETE
			FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
			WHERE TABLE_NAME = ? AND REFERENCED_TABLE_NAME IS NOT NULL
		`, table)
		
		found := false
		for rows.Next() {
			var col, refTable, refCol, onUpdate, onDelete string
			rows.Scan(&col, &refTable, &refCol, &onUpdate, &onDelete)
			fmt.Printf("  %s -> %s.%s (ON UPDATE: %s, ON DELETE: %s)\n", col, refTable, refCol, onUpdate, onDelete)
			found = true
		}
		
		if !found {
			fmt.Println("  无外键约束")
		}
		fmt.Println()
	}
}