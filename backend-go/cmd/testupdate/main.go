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

	tx, err := db.Begin()
	if err != nil {
		fmt.Printf("Begin失败: %v\n", err)
		return
	}

	_, err = tx.Exec("SET FOREIGN_KEY_CHECKS = 0")
	if err != nil {
		fmt.Printf("禁用外键失败: %v\n", err)
		tx.Rollback()
		return
	}

	_, err = tx.Exec("UPDATE projects SET id = 'PRJTEST001' WHERE id = 'a0000001-0000-0000-0000-000000000001'")
	if err != nil {
		fmt.Printf("更新失败: %v\n", err)
		tx.Rollback()
		return
	}

	_, err = tx.Exec("SET FOREIGN_KEY_CHECKS = 1")
	if err != nil {
		fmt.Printf("启用外键失败: %v\n", err)
		tx.Rollback()
		return
	}

	err = tx.Commit()
	if err != nil {
		fmt.Printf("提交失败: %v\n", err)
		return
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM projects WHERE id = 'PRJTEST001'").Scan(&count)
	fmt.Printf("PRJTEST001 的数量: %d\n", count)
}