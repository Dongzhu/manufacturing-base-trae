package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	rows, _ := db.Query("SHOW TABLES")
	defer func() { _ = rows.Close() }()

	fmt.Println("数据库中的表:")
	for rows.Next() {
		var tableName string
		rows.Scan(&tableName)
		fmt.Println(tableName)
	}
}