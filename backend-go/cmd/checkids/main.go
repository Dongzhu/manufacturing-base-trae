package main

import (
	"database/sql"
	"fmt"
	"regexp"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	rows, _ := db.Query("SELECT id FROM projects")
	defer func() { _ = rows.Close() }()

	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^a0000001-`),
		regexp.MustCompile(`^a1000001-`),
		regexp.MustCompile(`0000-0000-0000-00000000`),
	}

	for rows.Next() {
		var id string
		rows.Scan(&id)
		fmt.Printf("ID: '%s' (长度: %d)\n", id, len(id))
		for _, p := range patterns {
			if p.MatchString(id) {
				fmt.Printf("  匹配模式: %s\n", p.String())
			}
		}
	}
}