package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	fmt.Println("=== Suppliers表数据详情 ===")
	rows, err := db.Query("SELECT id, code, name, contact_name, contact_phone, deleted_at IS NOT NULL as is_deleted FROM suppliers ORDER BY id")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id, code, name, contact, phone string
		var isDeleted bool
		rows.Scan(&id, &code, &name, &contact, &phone, &isDeleted)
		delMark := ""
		if isDeleted {
			delMark = " [DELETED]"
		}
		fmt.Printf("ID=%-42s Code=%-15s Name=%-30s Contact=%-10s%s\n", id, code, name, contact, delMark)
		count++
	}
	fmt.Printf("\n总计: %d 条记录\n\n", count)

	// 检查重复ID（包含已软删除的）
	fmt.Println("=== 重复ID检查（含软删除）===")
	rows2, err := db.Query("SELECT id, COUNT(*) as cnt FROM suppliers GROUP BY id HAVING COUNT(*) > 1")
	if err != nil {
		panic(err)
	}
	defer rows2.Close()
	dupCount := 0
	for rows2.Next() {
		var id string
		var cnt int
		rows2.Scan(&id, &cnt)
		fmt.Printf("重复ID: %s 出现 %d 次\n", id, cnt)
		dupCount++
	}
	if dupCount == 0 {
		fmt.Println("无重复ID")
	}

	// 检查表结构
	fmt.Println("\n=== Suppliers表结构 ===")
	rows3, err := db.Query("DESCRIBE suppliers")
	if err != nil {
		panic(err)
	}
	defer rows3.Close()
	for rows3.Next() {
		var field, colType, null, key string
		var def sql.NullString
		var extra string
		rows3.Scan(&field, &colType, &null, &key, &def, &extra)
		fmt.Printf("%-20s %-20s %-5s %-5s\n", field, colType, null, key)
	}
}
