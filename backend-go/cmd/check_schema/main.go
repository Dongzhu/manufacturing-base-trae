package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/manufacturing?parseTime=true&loc=Local")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queries := []string{
		"SELECT COLUMN_NAME, COLUMN_TYPE, CHARACTER_MAXIMUM_LENGTH FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='manufacturing' AND TABLE_NAME='materials' AND COLUMN_NAME='id'",
		"SELECT id, code, name FROM materials LIMIT 3",
		"SELECT * FROM material_favorites LIMIT 3",
		"SELECT * FROM material_recents LIMIT 3",
	}
	for i, q := range queries {
		fmt.Printf("\n=== Query %d ===\n", i+1)
		rows, err := db.Query(q)
		if err != nil {
			log.Printf("失败: %v", err)
			continue
		}
		cols, _ := rows.Columns()
		fmt.Printf("Columns: %v\n", cols)
		for rows.Next() {
			raw := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
			for j := range raw {
				ptrs[j] = &raw[j]
			}
			rows.Scan(ptrs...)
			fmt.Printf("  %v\n", raw)
		}
		rows.Close()
	}
	os.Exit(0)
}
