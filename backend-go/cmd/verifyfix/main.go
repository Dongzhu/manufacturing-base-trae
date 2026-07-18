package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer db.Close()

	var count int
	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id LIKE 'a0000001-%'").Scan(&count)
	fmt.Printf("a0000001-* 的数量: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id LIKE 'a1000001-%'").Scan(&count)
	fmt.Printf("a1000001-* 的数量: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id LIKE 'PRJ%'").Scan(&count)
	fmt.Printf("PRJ* 的数量: %d\n", count)

	var id string
	db.QueryRow("SELECT id FROM projects WHERE id LIKE 'a0000001-%' LIMIT 1").Scan(&id)
	fmt.Printf("第一个 a0000001- ID: %s\n", id)
}