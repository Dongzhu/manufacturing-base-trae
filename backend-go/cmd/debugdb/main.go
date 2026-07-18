package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("Open失败: %v\n", err)
		return
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Printf("Ping失败: %v\n", err)
		return
	}

	var dbName string
	err = db.QueryRow("SELECT DATABASE()").Scan(&dbName)
	if err != nil {
		fmt.Printf("查询数据库名失败: %v\n", err)
		return
	}
	fmt.Printf("当前数据库: %s\n", dbName)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&count)
	fmt.Printf("projects表总行数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id LIKE 'a0000001-%'").Scan(&count)
	fmt.Printf("a0000001-* 的数量: %d\n", count)

	result, err := db.Exec("UPDATE projects SET id = 'TEST123' WHERE id = 'a0000001-0000-0000-0000-000000000001'")
	if err != nil {
		fmt.Printf("更新失败: %v\n", err)
		return
	}
	rows, _ := result.RowsAffected()
	fmt.Printf("更新影响行数: %d\n", rows)

	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id = 'TEST123'").Scan(&count)
	fmt.Printf("TEST123 的数量: %d\n", count)
}